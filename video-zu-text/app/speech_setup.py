"""Opt-in per-user Faster-Whisper runtime, separate from core and translation.
No network media upload; only explicit user-selected files and pinned model revision.
"""
from __future__ import annotations
import contextlib, json, os, shutil, subprocess, sys, tempfile
from pathlib import Path
from dataclasses import dataclass
BASE=Path(__file__).resolve().parent
sys.path.insert(0,str(BASE))
from local_asr import verify_source,hash_file,_cues_from_segments,AsrTranscript,ai_text,AsrError
VERSION='1.2.1'; AV_VERSION='18.1.1'
@dataclass(frozen=True)
class Model:
    """Pinned publisher revision and model checksum; no floating downloads."""
    name:str; repo:str; rev:str; files:tuple; sha256:str; megabytes:int; free_gb:int
MODELS={m.name:m for m in (
    Model('base','Systran/faster-whisper-base','ebe41f70d5b6dfa9166e2c581c45c9c0cfc57b66',('config.json','model.bin','tokenizer.json','vocabulary.txt'),'d01c3014881c9c6f3133c182f3d2887eb6ca1c789a7538c5c007196857a0a6a9',148,2),
    Model('small','Systran/faster-whisper-small','536b0662742c02347bc0e980a01041f333bce120',('config.json','model.bin','tokenizer.json','vocabulary.txt'),'3e305921506d8872816023e4c273e75d2419fb89b24da97b4fe7bce14170d671',486,3),
    Model('turbo','mobiuslabsgmbh/faster-whisper-large-v3-turbo','0a363e9161cbc7ed1431c9597a8ceaf0c4f78fcf',('config.json','model.bin','preprocessor_config.json','tokenizer.json','vocabulary.json'),'e76620f83d5f5b69efd3d87e3dc180c1bd21df9fbebacfd4335e5e1efcc018da',1622,5))}
SPEECH_LANGUAGES=frozenset('de en fa ar tr fr es it pt ru uk zh ja ko hi ur bn pl ro nl el sv cs hu hr he id vi th sw ta te az bg ca da et eu fi gl lt lv ms no sk sl sq'.split())
class SetupProcessError(AsrError): pass
FLAGS=getattr(subprocess,'CREATE_NO_WINDOW',0)


def progress(message):
    name=os.environ.get('TF_PROGRESS_FILE')
    if name:
        try:
            path=Path(name);tmp=path.with_suffix('.tmp');tmp.write_text(message,encoding='utf-8');os.replace(tmp,path)
        except OSError:pass


def paths(spec=MODELS["base"]):
    storage=Path(os.environ['LOCALAPPDATA'])/'TranscriptFlow' if os.name=='nt' and os.environ.get('LOCALAPPDATA') else BASE/'optional-data'
    parent=storage/'SpeechRuntime'; root=parent/f'fw-{VERSION}-av-{AV_VERSION}-py{sys.version_info.major}.{sys.version_info.minor}'
    models=storage/'SpeechModels'; model=models/spec.rev
    for p in (storage,parent,root,models,model):
        try:
            if p.is_symlink() or getattr(p.lstat(),'st_file_attributes',0)&0x400:raise AsrError('Unsicherer Speicherordner für Spracherkennung.')
        except FileNotFoundError:pass
    return storage,root,model

@contextlib.contextmanager
def exclusive(storage, lock_name="speech.lock"):
    storage.mkdir(parents=True,exist_ok=True)
    lock=storage/lock_name
    if lock.is_symlink() or (lock.exists() and getattr(lock.lstat(),'st_file_attributes',0)&0x400):raise AsrError('Unsicherer Sperrpfad.')
    with lock.open('a+b') as f:
        f.seek(0,2)
        if f.tell()==0:f.write(b'0');f.flush()
        f.seek(0)
        try:
            if os.name=='nt':
                import msvcrt;msvcrt.locking(f.fileno(),msvcrt.LK_NBLCK,1)
            else:
                import fcntl;fcntl.flock(f,fcntl.LOCK_EX|fcntl.LOCK_NB)
        except OSError as e:raise AsrError('Die lokale Modellverarbeitung läuft bereits in einem anderen Fenster.') from e
        try:yield
        finally:
            if os.name=='nt':
                f.seek(0);msvcrt.locking(f.fileno(),msvcrt.LK_UNLCK,1)
            else:fcntl.flock(f,fcntl.LOCK_UN)


def run(argv,timeout,req=None,offline=False):
    env={**os.environ,'PYTHONUTF8':'1','HF_HUB_DISABLE_TELEMETRY':'1','HF_HUB_DISABLE_IMPLICIT_TOKEN':'1'}
    if offline:env['HF_HUB_OFFLINE']='1'
    else:env.pop('HF_HUB_OFFLINE',None)
    p=subprocess.run([str(x) for x in argv],input=None if req is None else json.dumps(req,ensure_ascii=False).encode(),capture_output=True,timeout=timeout,creationflags=FLAGS,env=env)
    if p.returncode:raise SetupProcessError('Spracherkennung: '+(p.stderr.decode('utf-8','replace')[-600:] or f'Fehler {p.returncode}'))
    return p.stdout.decode('utf-8','replace')


def ask_setup(spec=MODELS['base']):
    from native_dialogs import ask_yes_no
    from ui_preferences import native_text as tr
    parts=[tr(x) for x in ('Spracherkennung einmalig einrichten?','Das kostenlose mehrsprachige Modell wird aus der offiziellen Modellquelle geladen (rund 148 MB). Weitere Programmkomponenten benötigen zusätzlichen Speicher. Mindestens 2 GB freier Speicher werden geprüft.','Internet ist nur für die Einrichtung nötig. Deine Aufnahme bleibt auf diesem Computer.','Nach der Einrichtung wird deine gewählte Datei automatisch verarbeitet.')]
    parts[1]=sized(parts[1],spec)
    return ask_yes_no('TranscriptFlow – '+tr('Spracherkennung'),'\n\n'.join(parts))


def sized(text,spec):
    """Put the real size of the chosen model into the translated sentence."""
    persian=str.maketrans('0123456789','۰۱۲۳۴۵۶۷۸۹')
    for old,new in (('148',str(spec.megabytes)),('2 G',f'{spec.free_gb} G'),('2 Г',f'{spec.free_gb} Г')):
        text=text.replace(old,new)
    return text.replace('۱۴۸',str(spec.megabytes).translate(persian)).replace('۲ گ',str(spec.free_gb).translate(persian)+' گ')


def ready(python,model,spec=MODELS['base']):
    if not python.is_file() or not all((model/n).is_file() and (model/n).stat().st_size>0 for n in spec.files):return False
    try:
        marker=json.loads((model/'TF_READY.json').read_text())
        if marker.get('revision')!=spec.rev or marker.get('runtime')!=VERSION or marker.get('av')!=AV_VERSION:return False
        # Verify model files still match the completed download.
        if marker['sha256']['model.bin']!=spec.sha256 or any(hash_file(model/n)!=marker['sha256'][n] for n in spec.files):return False
        run([python,'-I','-c',f'import importlib.metadata as m; import faster_whisper,av; assert m.version("faster-whisper")=="{VERSION}" and m.version("av")=="{AV_VERSION}"'],60,offline=True)
        return True
    except (OSError,ValueError,KeyError,AsrError,subprocess.SubprocessError):return False


def transcribe_selected(source,confirm=ask_setup,model_name='base',language=None):
    if model_name not in MODELS:raise AsrError('Unbekanntes Sprachmodell.')
    if language is not None and language not in SPEECH_LANGUAGES:raise AsrError('Unbekannte Aufnahmesprache.')
    spec=MODELS[model_name]
    progress("Spracherkennung wird geprüft …")
    source=verify_source(source)
    storage,root,model=paths(spec)
    python=root/('Scripts/python.exe' if os.name=='nt' else 'bin/python')
    with exclusive(storage):
        if not ready(python,model,spec):
            progress("Einrichtung bestätigen …")
            if not confirm(spec):return {'cancelled':True}
            if shutil.disk_usage(storage).free<spec.free_gb*1024**3:raise AsrError('Zu wenig freier Speicher für Spracherkennung (mindestens 2 GB).')
            progress("Programmkomponenten werden eingerichtet …")
            if python.is_file() and not works(python):shutil.rmtree(root,ignore_errors=True)
            if not python.is_file():
                root.parent.mkdir(parents=True,exist_ok=True)
                run([sys.executable,'-I','-m','venv',root],240)
            run([python,'-I','-m','pip','--isolated','install','--disable-pip-version-check','--no-input','--index-url','https://pypi.org/simple','--only-binary=:all:',f'faster-whisper=={VERSION}',f'av=={AV_VERSION}'],1800)
            run([python,'-I','-m','pip','check'],60)
            progress("Sprachmodell wird geladen und geprüft …")
            model.mkdir(parents=True,exist_ok=True)
            run([python,'-I','-X','utf8',__file__,'--engine'],3600,{'action':'setup','model':str(model),'model_name':model_name})
            if not ready(python,model,spec):raise AsrError('Spracherkennung konnte nicht vollständig geprüft werden. Erneut versuchen.')
        progress("Aufnahme wird lokal in Text umgewandelt …")
        out=run([python,'-I','-X','utf8',__file__,'--engine'],21600,{'action':'transcribe','model':str(model),'model_name':model_name,'language':language,'source':str(source)},offline=True)
        return json.loads(out.splitlines()[-1])


def works(python):
    """A venv breaks when its base Python was removed; rebuild it instead of failing forever."""
    try:return subprocess.run([str(python),'-I','-c','import pip'],capture_output=True,timeout=60,creationflags=FLAGS).returncode==0
    except (OSError,subprocess.SubprocessError):return False


def threads():
    return max(2,min(8,(os.cpu_count() or 4)//2))


def segment_dict(s):
    """Whisper words carry their own start time; keep them only if they match the text exactly."""
    words=[w for w in (getattr(s,'words',None) or ()) if w.word.strip()]
    starts=[]
    for w in words:
        if starts and not w.word[:1].isspace():continue  # continuation such as punctuation or hyphen part
        starts.append(w.start)
    return {'start':s.start,'end':s.end,'text':s.text,'words':starts}


def engine(req):
    from faster_whisper import WhisperModel
    spec=MODELS[req.get('model_name','base')]
    model=Path(req['model'])
    if req['action']=='setup':
        from huggingface_hub import snapshot_download
        force=(model/'model.bin').is_file() and hash_file(model/'model.bin')!=spec.sha256
        snapshot_download(repo_id=spec.repo,revision=spec.rev,allow_patterns=list(spec.files),local_dir=str(model),token=False,force_download=force)
        if not (model/'model.bin').is_file() or hash_file(model/'model.bin')!=spec.sha256:raise AsrError('Prüfsumme des Sprachmodells stimmt nicht.')
        if not all((model/n).is_file() and (model/n).stat().st_size>0 for n in spec.files):raise AsrError('Modelldownload unvollständig.')
        # Actual load and decoder/inference smoke test before marking the setup ready.
        import wave
        w=WhisperModel(str(model),device='cpu',compute_type='int8',cpu_threads=threads(),local_files_only=True)
        with tempfile.TemporaryDirectory() as t:
            test=Path(t)/'check.wav'
            with wave.open(str(test),'wb') as f:f.setnchannels(1);f.setsampwidth(2);f.setframerate(16000);f.writeframes(b'\x00\x00'*16000)
            segments,_=w.transcribe(str(test),language='de',vad_filter=True,beam_size=1);list(segments)
        marker={'revision':spec.rev,'runtime':VERSION,'av':AV_VERSION,'sha256':{n:hash_file(model/n) for n in spec.files}}
        tmp=model/'TF_READY.tmp';tmp.write_text(json.dumps(marker));os.replace(tmp,model/'TF_READY.json')
        return {'ok':True}
    source=verify_source(req['source']);before=hash_file(source)
    import time
    start=time.monotonic();w=WhisperModel(str(model),device='cpu',compute_type='int8',cpu_threads=threads(),local_files_only=True)
    segments,info=w.transcribe(str(source),language=req.get('language'),beam_size=5,vad_filter=True,condition_on_previous_text=False,word_timestamps=True)
    rows=[];shown=-1
    for s in segments:
        rows.append(segment_dict(s))
        percent=min(99,int(100*s.end/info.duration)) if info.duration else 0
        if percent>shown:
            shown=percent;progress(f'Aufnahme wird lokal in Text umgewandelt … {percent} %')
    cues=_cues_from_segments(rows)
    if before!=hash_file(source):raise AsrError('Datei wurde während der Verarbeitung geändert. Bitte erneut auswählen.')
    r=AsrTranscript(source.name,before,info.language,spec.name,'CPU',round(time.monotonic()-start,3),cues)
    from worker import result
    return dict(**result(cues,ai_text(r),source.name,'Spracherkennung · lokal'),language=info.language,engine='Faster-Whisper · lokal')

if __name__=='__main__':
    try:print(json.dumps(engine(json.loads(sys.stdin.buffer.read().decode('utf-8'))),ensure_ascii=True))
    except Exception as e:print(str(e),file=sys.stderr);sys.exit(2)
