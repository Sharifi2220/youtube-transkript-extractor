"""One operation per subprocess; no network media downloads."""
import json, sys, os, subprocess, re
from pathlib import Path
sys.path.insert(0,str(Path(__file__).resolve().parent))
from transcript_core import (get_video_info, fetch_subtitles, render_ai_txt, make_srt, make_vtt, parse_subtitles, TranscriptError, VideoInfo, CaptionOption, _ydl_params)

def error_result(exc):
    detail=str(exc)[:800] or type(exc).__name__
    if re.search(r"(?:HTTP(?: Error)?\s*429|Too Many Requests)", detail, re.I):
        # Use an actual Retry-After header when exposed by the upstream exception.
        retry=None; cause=exc; seen=set()
        while cause is not None and id(cause) not in seen:
            seen.add(id(cause)); headers=getattr(cause,'headers',None) or getattr(getattr(cause,'response',None),'headers',None)
            if headers:
                value=headers.get('Retry-After')
                if value:
                    try:retry=max(0,int(value))
                    except (ValueError,TypeError):
                        try:
                            from email.utils import parsedate_to_datetime
                            import time
                            retry=max(0,int(parsedate_to_datetime(value).timestamp()-time.time()+1))
                        except (ValueError,TypeError,OverflowError):pass
                    if retry is not None:break
            cause=getattr(cause,'__cause__',None) or getattr(cause,'__context__',None)
        out=dict(error="YouTube begrenzt den Abruf. Bitte später erneut versuchen. Lokale Funktionen bleiben verfügbar.",error_code="rate_limit",detail=detail)
        if retry is not None:out['retry_after']=retry
        return out
    return dict(error=detail)

def result(cues, text, title, source, tracks=(), selected=0):
    if not cues or not text.strip(): raise TranscriptError('Keine lesbaren Untertitel gefunden.')
    return dict(text=text, content=text.split("\n\n",1)[-1], srt=make_srt(list(cues)), vtt=make_vtt(list(cues)), title=title, source=source, tracks=list(tracks), selected=selected)

def pick_file():
    import tkinter as tk
    from tkinter import filedialog
    from ui_preferences import native_text
    root=tk.Tk(); root.withdraw(); root.attributes('-topmost',True)
    try:
        return filedialog.askopenfilename(parent=root,title=native_text('Audio oder Video wählen'),filetypes=[('Audio/Video','*.mp3 *.wav *.mp4 *.m4a *.webm *.flac *.ogg *.opus *.aac *.wma *.mkv *.mov')])
    finally: root.destroy()

def perform(req):
    kind=req['kind']
    if kind=='translate':
        from local_translate import run_local
        return run_local(req)
    if kind=='youtube':
        info=get_video_info(req['url'])
        if not info.captions: raise TranscriptError('Keine zugänglichen Untertitel. '+info.warning+' Prüfe Deno und ob das Video Untertitel anbietet.')
        sel=req.get('track')
        choice=next((x for x in info.captions if [x.language,x.kind]==sel),None) if sel is not None else next((x for x in info.captions if not x.translated),None)
        if choice is None: raise TranscriptError('Keine Originalspur verfügbar. Die gewählte Spur ist nicht mehr verfügbar.')
        tracks=[dict(language=x.language,kind=x.kind,label=x.label,translated=x.translated) for x in info.captions]
        try: cues=fetch_subtitles(info,choice)
        except TranscriptError as e:
            return dict(**error_result(e),tracks=tracks,selected=info.captions.index(choice))
        return dict(**result(cues,render_ai_txt(cues,info,choice),info.title,choice.label,tracks,info.captions.index(choice)), language=choice.language, engine="YouTube", video_id=info.video_id)
    if kind=='subtitle':
        cues=parse_subtitles(req['raw'])
        return result(cues,render_ai_txt(cues,local_name=req['name']),req['name'],'Lokale Untertitel')
    if kind=='document':
        from local_documents import extract
        return extract(req)
    if kind=='repair_shortcuts':
        if os.name!='nt':return {'error':'Verknüpfungen können nur unter Windows repariert werden.'}
        from setup_windows import recognized_version,old_installations,create_shortcuts
        import contextlib,io
        target=Path(__file__).resolve().parent
        if not recognized_version(target):return {'error':'Installationsordner nicht bestätigt.'}
        with contextlib.redirect_stdout(io.StringIO()) as log:
            links=create_shortcuts(target,old_installations(os.environ['LOCALAPPDATA'],target),desktop=True)
        return {'ok':links.start and links.desktop and links.canonical,'message':'Desktop-Verknüpfung aktualisiert.' if links.start and links.desktop and links.canonical else 'Ein bestehender Link konnte nicht ersetzt werden. Startmenü verwenden; Details in der Diagnose.','detail':log.getvalue()[-4000:]}
    if kind=='media':
        from speech_setup import progress,transcribe_selected,SetupProcessError
        progress('Audio- oder Videodatei auswählen …')
        path=pick_file()
        if not path:return dict(cancelled=True)
        try:return transcribe_selected(path)
        except SetupProcessError as e:return {'error':'Spracherkennung konnte nicht abgeschlossen werden. Bitte erneut versuchen; Einzelheiten in Diagnose.','detail':str(e)}
        except subprocess.TimeoutExpired:return {'error':'Einrichtung oder Verarbeitung dauerte zu lange. Bitte erneut versuchen.'}
    raise TranscriptError('Unbekannte Aktion.')
if __name__=='__main__':
    try: output=perform(json.loads(sys.stdin.buffer.read().decode('utf-8')))
    except Exception as e:output=error_result(e)
    print(json.dumps(output,ensure_ascii=True))
