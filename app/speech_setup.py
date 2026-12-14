"""Opt-in per-user Faster-Whisper runtime, separate from core and translation.
No network media upload; only explicit user-selected files and pinned model revision.
"""
from __future__ import annotations
import contextlib, json, os, shutil, subprocess, sys, tempfile
from pathlib import Path
BASE=Path(__file__).resolve().parent
sys.path.insert(0,str(BASE))
from local_asr import verify_source,hash_file,_cues_from_segments,AsrTranscript,ai_text,AsrError
VERSION='1.2.1'; AV_VERSION='18.1.1'
REPO='Systran/faster-whisper-base'; REV='ebe41f70d5b6dfa9166e2c581c45c9c0cfc57b66'
MODEL_FILES=('config.json','model.bin','tokenizer.json','vocabulary.txt')
MODEL_SHA256='d01c3014881c9c6f3133c182f3d2887eb6ca1c789a7538c5c007196857a0a6a9'
class SetupProcessError(AsrError): pass
FLAGS=getattr(subprocess,'CREATE_NO_WINDOW',0)


def progress(message):
    name=os.environ.get('TF_PROGRESS_FILE')
    if name:
        try:
            path=Path(name);tmp=path.with_suffix('.tmp');tmp.write_text(message,encoding='utf-8');os.replace(tmp,path)
        except OSError:pass


def paths():
    storage=Path(os.environ['LOCALAPPDATA'])/'TranscriptFlow' if os.name=='nt' and os.environ.get('LOCALAPPDATA') else BASE/'optional-data'
    parent=storage/'SpeechRuntime'; root=parent/f'fw-{VERSION}-av-{AV_VERSION}-py{sys.version_info.major}.{sys.version_info.minor}'
    models=storage/'SpeechModels'; model=models/REV
    for p in (storage,parent,root,models,model):
        try:
            if p.is_symlink() or getattr(p.lstat(),'st_file_attributes',0)&0x400:raise AsrError('Unsicherer Speicherordner für Spracherkennung.')
        except FileNotFoundError:pass
    return storage,root,model

@contextlib.contextmanager
def exclusive(storage):
    storage.mkdir(parents=True,exist_ok=True)
    lock=storage/'speech.lock'
    if lock.is_symlink():raise AsrError('Unsicherer Sperrpfad.')
    with lock.open('a+b') as f:
        f.seek(0,2)
        if f.tell()==0:f.write(b'0');f.flush()
        f.seek(0)
        try:
            if os.name=='nt':
                import msvcrt;msvcrt.locking(f.fileno(),msvcrt.LK_NBLCK,1)
            else:
                import fcntl;fcntl.flock(f,fcntl.LOCK_EX|fcntl.LOCK_NB)
        except OSError as e:raise AsrError('Spracherkennung läuft bereits in einem anderen Fenster.') from e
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


def ask_setup():
    import tkinter as tk
    from tkinter import messagebox
    from ui_preferences import native_text as tr
    root=tk.Tk();root.withdraw();root.attributes('-topmost',True)
    try:return messagebox.askyesno('TranscriptFlow – '+tr('Spracherkennung'),'\n\n'.join(tr(x) for x in ('Spracherkennung einmalig einrichten?','Das kostenlose mehrsprachige Modell wird aus der offiziellen Modellquelle geladen (rund 148 MB). Weitere Programmkomponenten benötigen zusätzlichen Speicher. Mindestens 2 GB freier Speicher werden geprüft.','Internet ist nur für die Einrichtung nötig. Deine Aufnahme bleibt auf diesem Computer.','Nach der Einrichtung wird deine gewählte Datei automatisch verarbeitet.')),parent=root,icon='question')
    finally:root.destroy()


def ready(python,model):
    if not python.is_file() or not all((model/n).is_file() and (model/n).stat().st_size>0 for n in MODEL_FILES):return False
    try:
        marker=json.loads((model/'TF_READY.json').read_text())
        if marker.get('revision')!=REV or marker.get('runtime')!=VERSION or marker.get('av')!=AV_VERSION:return False
        # Verify model files still match the completed download.
        if marker['sha256']['model.bin']!=MODEL_SHA256 or any(hash_file(model/n)!=marker['sha256'][n] for n in MODEL_FILES):return False
        run([python,'-I','-c',f'import importlib.metadata as m; import faster_whisper,av; assert m.version("faster-whisper")=="{VERSION}" and m.version("av")=="{AV_VERSION}"'],45,offline=True)
        return True
    except (OSError,ValueError,KeyError,AsrError,subprocess.SubprocessError):return False


def transcribe_selected(source,confirm=ask_setup):
    progress("Spracherkennung wird geprüft …")
    source=verify_source(source)
    storage,root,model=paths()
    python=root/('Scripts/python.exe' if os.name=='nt' else 'bin/python')
    with exclusive(storage):
        if not ready(python,model):
            progress("Einrichtung bestätigen …")
            if not confirm():return {'cancelled':True}
            if shutil.disk_usage(storage).free<2*1024**3:raise AsrError('Zu wenig freier Speicher für Spracherkennung (mindestens 2 GB).')
            progress("Programmkomponenten werden eingerichtet …")
            if not python.is_file():
                root.parent.mkdir(parents=True,exist_ok=True)
                run([sys.executable,'-I','-m','venv',root],180)
            run([python,'-I','-m','pip','--isolated','install','--disable-pip-version-check','--no-input','--index-url','https://pypi.org/simple','--only-binary=:all:',f'faster-whisper=={VERSION}',f'av=={AV_VERSION}'],1200)
            run([python,'-I','-m','pip','check'],60)
            progress("Sprachmodell wird geladen und geprüft …")
            model.mkdir(parents=True,exist_ok=True)
            run([python,'-I','-X','utf8',__file__,'--engine'],1200,{'action':'setup','model':str(model)})
            if not ready(python,model):raise AsrError('Spracherkennung konnte nicht vollständig geprüft werden. Erneut versuchen.')
        progress("Aufnahme wird lokal in Text umgewandelt …")
        out=run([python,'-I','-X','utf8',__file__,'--engine'],3400,{'action':'transcribe','model':str(model),'source':str(source)},offline=True)
        return json.loads(out.splitlines()[-1])


def engine(req):
    from faster_whisper import WhisperModel
    model=Path(req['model'])
    if req['action']=='setup':
        from huggingface_hub import snapshot_download
        force=(model/'model.bin').is_file() and hash_file(model/'model.bin')!=MODEL_SHA256
        snapshot_download(repo_id=REPO,revision=REV,allow_patterns=list(MODEL_FILES),local_dir=str(model),token=False,force_download=force)
        if not (model/'model.bin').is_file() or hash_file(model/'model.bin')!=MODEL_SHA256:raise AsrError('Prüfsumme des Sprachmodells stimmt nicht.')
        if not all((model/n).is_file() and (model/n).stat().st_size>0 for n in MODEL_FILES):raise AsrError('Modelldownload unvollständig.')
        # Actual load and decoder/inference smoke test before marking the setup ready.
        import wave
        w=WhisperModel(str(model),device='cpu',compute_type='int8',local_files_only=True)
        with tempfile.TemporaryDirectory() as t:
            test=Path(t)/'check.wav'
            with wave.open(str(test),'wb') as f:f.setnchannels(1);f.setsampwidth(2);f.setframerate(16000);f.writeframes(b'\x00\x00'*16000)
            segments,_=w.transcribe(str(test),language='de',vad_filter=True,beam_size=1);list(segments)
        marker={'revision':REV,'runtime':VERSION,'av':AV_VERSION,'sha256':{n:hash_file(model/n) for n in MODEL_FILES}}
        tmp=model/'TF_READY.tmp';tmp.write_text(json.dumps(marker));os.replace(tmp,model/'TF_READY.json')
        return {'ok':True}
    source=verify_source(req['source']);before=hash_file(source)
    import time
    start=time.monotonic();w=WhisperModel(str(model),device='cpu',compute_type='int8',local_files_only=True)
    segments,info=w.transcribe(str(source),beam_size=5,vad_filter=True,condition_on_previous_text=False)
    cues=_cues_from_segments([{'start':s.start,'end':s.end,'text':s.text} for s in segments])
    if before!=hash_file(source):raise AsrError('Datei wurde während der Verarbeitung geändert. Bitte erneut auswählen.')
    r=AsrTranscript(source.name,before,info.language,'base','CPU',round(time.monotonic()-start,3),cues)
    from worker import result
    return dict(**result(cues,ai_text(r),source.name,'Spracherkennung · lokal'),language=info.language,engine='Faster-Whisper · lokal')

if __name__=='__main__':
    try:print(json.dumps(engine(json.loads(sys.stdin.buffer.read().decode('utf-8'))),ensure_ascii=True))
    except Exception as e:print(str(e),file=sys.stderr);sys.exit(2)
