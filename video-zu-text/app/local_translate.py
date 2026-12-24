"""Optional Argos local translation. Separate environment; explicit model-download consent.
No transcript is sent to a translation service. Official index and PyPI only.
"""
from __future__ import annotations
import json, os, re, subprocess, sys, shutil
from pathlib import Path
BASE=Path(__file__).resolve().parent
ARGOS_VERSION='1.11.0'
# Argos 1.11.0 concatenates this value and 'index.json' directly.
ARGOS_INDEX_BASE='https://raw.githubusercontent.com/argosopentech/argospm-index/main/'
# Supported UI candidates; actual direct or English-pivot models checked against official index.
LANGUAGES=frozenset('ar az bg bn ca cs da de el en es et eu fa fi fr ga gl he hi hr hu id it ja ko ky lt lv ms nl no pl pt ro ru sk sl sq sv sw ta te th tr uk ur vi zh'.split())

def progress(message):
    """Server-owned progress file; never contains transcript content."""
    path = os.environ.get('TF_PROGRESS_FILE')
    if path:
        try:
            p = Path(path)
            tmp = p.with_suffix('.tmp')
            tmp.write_text(message, encoding='utf-8')
            os.replace(tmp, p)
        except OSError:
            pass


def chunks(text, limit=900):
    """Keep paragraph/time boundaries and never silently truncate a long transcript."""
    for paragraph in text.split('\n\n'):
        if not paragraph.strip():
            yield ('literal',paragraph);continue
        if re.fullmatch(r'\[\d+:\d{2}:\d{2}\]',paragraph.strip()):
            yield ('literal',paragraph);continue
        remainder=paragraph
        while len(remainder)>limit:
            i=remainder.rfind(' ',0,limit+1)
            if i<1:i=limit
            yield ('text',remainder[:i]);remainder=remainder[i:].lstrip(' ')
        if remainder:yield ('text',remainder)

def validate(src,dst,text):
    if not isinstance(src,str) or not isinstance(dst,str) or src not in LANGUAGES or dst not in LANGUAGES:
        raise ValueError('Diese Sprachkombination wird von der lokalen Testfunktion nicht unterstützt.')
    if src==dst:raise ValueError('Bitte eine andere Zielsprache wählen.')
    if not isinstance(text,str) or not text.strip() or len(text)>500_000:raise ValueError('Kein Text oder Text zu lang (maximal 500.000 Zeichen pro lokaler Übersetzung).')

def choose_path(pairs,src,dst):
    if (src,dst) in pairs:return [(src,dst)]
    if src!='en' and dst!='en' and (src,'en') in pairs and ('en',dst) in pairs:return [(src,'en'),('en',dst)]
    return []

def run_local(req):
    src,dst,text=req['source_language'],req['target_language'],req['text']
    validate(src,dst,text)
    setup=req.get('allow_download') is True
    # Keep the optional runtime/models outside versioned app installs on Windows.
    storage=Path(os.environ['LOCALAPPDATA'])/'TranscriptFlow' if os.name=='nt' and os.environ.get('LOCALAPPDATA') else BASE
    runtime_dir=storage/'TranslationRuntime'
    root=runtime_dir/f'argos-{ARGOS_VERSION}-py{sys.version_info.major}.{sys.version_info.minor}'
    models=storage/'TranslationModels'
    def unsafe(p):
        try:
            st=p.lstat();return p.is_symlink() or bool(getattr(st,'st_file_attributes',0)&0x400)
        except FileNotFoundError:return False
    if any(unsafe(p) for p in (storage,runtime_dir,root,models)):
        return {'error':'Unsicherer Ordner für lokale Übersetzung. Keine Änderung durchgeführt.'}
    python=root/('Scripts/python.exe' if os.name=='nt' else 'bin/python')
    flags=getattr(subprocess,'CREATE_NO_WINDOW',0)
    env={k:v for k,v in os.environ.items() if not k.startswith('ARGOS_')}
    env.update(ARGOS_MODEL_PROVIDER='OPENNMT',ARGOS_PACKAGE_INDEX=ARGOS_INDEX_BASE,ARGOS_DEVICE_TYPE='cpu',ARGOS_PACKAGES_DIR=str(models))
    def run(args, timeout):
        return subprocess.run([str(x) for x in args],capture_output=True,timeout=timeout,creationflags=flags,env=env)
    def ready():
        try:
            return python.is_file() and run([python,'-I','-c','import argostranslate.package, argostranslate.translate'],30).returncode==0
        except (OSError,subprocess.TimeoutExpired):
            return False
    from local_asr import AsrError
    try:
        from speech_setup import exclusive
        with exclusive(storage, "translation.lock"):
            progress("Lokale Übersetzungsumgebung wird geprüft …")
            if not ready():
                if not setup:return {'error_code':'translation_setup','error':'Lokale Übersetzung muss einmal eingerichtet werden.'}
                if shutil.disk_usage(storage if storage.exists() else storage.parent).free<2*1024**3:raise RuntimeError('Für die Einrichtung werden mindestens 2 GB freier Speicher benötigt.')
                if not python.is_file():
                    progress("Lokale Python-Umgebung wird erstellt …")
                    runtime_dir.mkdir(parents=True,exist_ok=True)
                    p=run([sys.executable,'-I','-m','venv',root],180)
                    if p.returncode:raise RuntimeError('Übersetzungsumgebung konnte nicht erstellt werden.')
                progress('Übersetzungskomponenten werden installiert …')
                p=run([python,'-I','-m','pip','--isolated','install','--disable-pip-version-check','--no-input','--index-url','https://pypi.org/simple','--only-binary=:all:','argostranslate=='+ARGOS_VERSION],900)
                if p.returncode:return {'error':'Lokale Übersetzung konnte nicht eingerichtet werden. Das Original bleibt verfügbar.','detail':p.stderr.decode('utf-8','replace')[-800:]}
            # The trusted local module is explicitly selected under isolated Python.
            p=subprocess.run([str(python),'-I','-X','utf8',str(Path(__file__).resolve()),'--engine'],input=json.dumps(req,ensure_ascii=False).encode(),capture_output=True,timeout=1500,creationflags=flags,env=env)
            if p.returncode:return {'error':'Lokale Übersetzung fehlgeschlagen. Bitte Diagnose prüfen.','detail':p.stderr.decode('utf-8','replace')[-800:]}
            return json.loads(p.stdout.decode('utf-8').splitlines()[-1])
    except subprocess.TimeoutExpired:return {'error':'Die lokale Übersetzung oder Einrichtung dauerte zu lange. Bitte erneut versuchen.'}
    except (OSError,ValueError,RuntimeError,AsrError) as e:return {'error':str(e)[:800]}

def engine(req):
    src,dst,text=req['source_language'],req['target_language'],req['text'];validate(src,dst,text)
    import argostranslate.package as pkg
    import argostranslate.translate as tr
    installed={(p.from_code,p.to_code):p for p in pkg.get_installed_packages() if getattr(p,'type','translate')=='translate'}
    route=choose_path(installed,src,dst)
    if not route:
        if req.get('allow_download') is not True:return {'error_code':'translation_setup','error':'Für diese Sprache fehlt noch ein lokales Sprachpaket.'}
        progress("Verfügbare Sprachmodelle werden geprüft …")
        pkg.update_package_index()
        available={(p.from_code,p.to_code):p for p in pkg.get_available_packages() if getattr(p,'type','translate')=='translate'}
        route=choose_path({**available,**installed},src,dst)
        if not route:return {'error':'Für diese Sprachkombination ist kein lokales Sprachpaket verfügbar.'}
        for pair in route:
            if pair not in installed:
                progress(f'Sprachmodell {pair[0]} → {pair[1]} wird heruntergeladen und installiert …')
                pkg.install_from_path(available[pair].download())
    output=[]
    parts=list(chunks(text))
    total=sum(typ=="text" for typ,_ in parts)
    done=0
    progress(f"Übersetzung: 0 / {total} Textabschnitte")
    for typ,part in parts:
        if typ=='literal':output.append(part);continue
        value=part
        for a,b in route:
            value=tr.translate(value,a,b)
            if not isinstance(value,str) or not value.strip():raise RuntimeError('Sprachmodell lieferte keinen Text.')
        output.append(value)
        done+=1
        progress(f"Übersetzung: {done} / {total} Textabschnitte")
    return {'text':'\n\n'.join(output),'language':dst,'engine':'Argos · lokal'+(' · über Englisch' if len(route)==2 else '')}

if __name__=='__main__':
    try:out=engine(json.loads(sys.stdin.buffer.read().decode('utf-8')))
    except Exception as e:out={'error':('Lokale Übersetzung nicht möglich: '+str(e))[:800]}
    print(json.dumps(out,ensure_ascii=True))
