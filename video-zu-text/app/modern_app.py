"""Local-only UI bridge. No public listener, no external scripts, no file-path API."""
import os, sys, json, secrets, time, threading, subprocess, webbrowser, shutil, importlib.metadata, tempfile
from pathlib import Path
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import urlsplit
BASE=Path(__file__).resolve().parent
sys.path.insert(0,str(BASE))
VERSION='0.5.0-beta'
MAX=52*1024*1024
STATIC={'/':('index.html','text/html; charset=utf-8'),'/ui.js':('ui.js','text/javascript; charset=utf-8'),'/creator.js':('creator.js','text/javascript; charset=utf-8'),'/creator_ui.js':('creator_ui.js','text/javascript; charset=utf-8'),'/i18n.js':('i18n.js','text/javascript; charset=utf-8'),'/locales.json':('locales.json','application/json; charset=utf-8'),'/style.css':('style.css','text/css; charset=utf-8'),'/graetzl-logo.svg':('graetzl-logo.svg','image/svg+xml'),'/graetzl-logo-print.svg':('graetzl-logo-print.svg','image/svg+xml'),'/graetzl-signet.svg':('graetzl-signet.svg','image/svg+xml'),'/transcriptflow.ico':('transcriptflow.ico','image/x-icon')}

def diagnostic():
    from transcript_core import _ydl_params
    def version(name):
        try:return importlib.metadata.version(name)
        except importlib.metadata.PackageNotFoundError:return 'fehlt'
    deno=_ydl_params().get('js_runtimes',{}).get('deno',{}).get('path')
    dv='nicht gefunden'
    if deno:
        try:dv=subprocess.check_output([deno,'--version'],timeout=5,text=True,errors='replace',creationflags=getattr(subprocess,'CREATE_NO_WINDOW',0)).splitlines()[0]
        except Exception:dv='gefunden, Start fehlgeschlagen'
    from component_update import active_version
    return {'version':VERSION,'yt_dlp':active_version(),'ejs':version('yt-dlp-ejs'),'deno':dv}

class Server(ThreadingHTTPServer):
    daemon_threads=True
    def __init__(self):
        super().__init__(('127.0.0.1',0),Handler);self.token=secrets.token_urlsafe(32);self.origin=f'http://127.0.0.1:{self.server_port}';self.busy=threading.Lock();self.last=time.monotonic();self.job_lock=threading.Lock();self.job=None;self.cancelled=False;self.job_id=None;self.youtube_pause_until=0;self.progress_path=None;self.closed=None
    def idle(self,now):
        """End after the window was closed (a reload or second window reports again) or after ten quiet minutes."""
        if self.busy.locked():return False
        return (self.closed is not None and self.last<=self.closed and now-self.closed>75) or now-self.last>600
class Handler(BaseHTTPRequestHandler):
    timeout=15
    def log_message(self,*a):pass
    def send(self,status,data,mime):
        self.send_response(status);self.send_header('Content-Type',mime);self.send_header('Content-Length',str(len(data)));self.send_header('Cache-Control','no-store');self.send_header('X-Content-Type-Options','nosniff');self.send_header('Referrer-Policy','no-referrer');self.send_header('Content-Security-Policy',"default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'");self.end_headers()
        try:self.wfile.write(data)
        except (BrokenPipeError,ConnectionResetError):pass
    def js(self,status,data):self.send(status,json.dumps(data,ensure_ascii=True).encode(),'application/json')
    def host_ok(self):return self.headers.get('Host')==f'127.0.0.1:{self.server.server_port}'
    def do_GET(self):
        if not self.host_ok():return self.js(403,{'error':'Forbidden'})
        file=STATIC.get(urlsplit(self.path).path)
        if not file:return self.js(404,{'error':'Not found'})
        self.send(200,(BASE/file[0]).read_bytes(),file[1])
    def do_POST(self):
        if not self.host_ok() or self.headers.get('Origin')!=self.server.origin or not secrets.compare_digest(self.headers.get('X-Session',''),self.server.token):return self.js(403,{'error':'Forbidden'})
        self.server.last=time.monotonic()
        if self.path=='/api/ping':return self.js(200,{'ok':True})
        if self.path=='/api/closed':
            self.server.closed=self.server.last;return self.js(200,{'ok':True})
        if self.path=='/api/ui-language':
            from ui_preferences import read_language,save_language
            try:
                n=int(self.headers.get('Content-Length','0'))
                if not 0<n<=256 or self.headers.get('Content-Type')!='application/json':raise ValueError()
                req=json.loads(self.rfile.read(n))
                if not isinstance(req,dict) or set(req)-{'language'}:raise ValueError()
                if 'language' in req:save_language(req['language'])
                return self.js(200,{'language':read_language()})
            except (ValueError,TypeError):return self.js(400,{'error':'Invalid interface language'})
            except OSError:return self.js(500,{'error':'Language preference could not be saved.'})
        if self.path=='/api/settings':
            from ui_preferences import read_settings,save_setting
            try:
                n=int(self.headers.get('Content-Length','0'))
                if not 0<n<=256 or self.headers.get('Content-Type')!='application/json':raise ValueError()
                req=json.loads(self.rfile.read(n))
                if not isinstance(req,dict) or set(req) not in (set(),{'name','value'}):raise ValueError()
                if req:save_setting(req['name'],req['value'])
                return self.js(200,read_settings())
            except (ValueError,TypeError):return self.js(400,{'error':'Invalid setting'})
            except OSError:return self.js(500,{'error':'Setting could not be saved.'})
        if self.path=='/api/diagnostic':return self.js(200,diagnostic())
        if self.path=='/api/progress':
            try:
                n=int(self.headers.get('Content-Length','0'))
                if not 0<n<=1024:raise ValueError()
                job_id=json.loads(self.rfile.read(n)).get('job_id')
                if not isinstance(job_id,str) or not 1<=len(job_id)<=80:raise ValueError()
            except (ValueError,TypeError,AttributeError):return self.js(400,{'error':'Ungültige Statusanfrage.'})
            with self.server.job_lock:
                path=self.server.progress_path if self.server.job_id==job_id else None
                try:message=path.read_text(encoding='utf-8')[:300] if path else ''
                except OSError:message=''
            return self.js(200,{'message':message})
        if self.path=='/api/cancel':
            try:
                n=int(self.headers.get('Content-Length','0'))
                if not 0<n<=1024: raise ValueError()
                job_id=json.loads(self.rfile.read(n)).get('job_id')
                if not isinstance(job_id,str) or not 1<=len(job_id)<=80:raise ValueError()
            except (ValueError,TypeError,AttributeError):return self.js(400,{'error':'Ungültige Abbruchanfrage.'})
            with self.server.job_lock:
                if not self.server.busy.locked() or self.server.job_id!=job_id: return self.js(200,{'ok':False})
                self.server.cancelled=True
                if self.server.job is not None: stop_job(self.server.job)
            return self.js(200,{'ok':True})
        if self.path=='/api/quit':
            if self.server.busy.locked():return self.js(409,{'error':'Verarbeitung läuft noch.'})
            self.js(200,{'ok':True});threading.Thread(target=self.server.shutdown,daemon=True).start();return
        if self.path!='/api/run':return self.js(404,{'error':'Not found'})
        try:
            n=int(self.headers.get('Content-Length','0'));
            if not 0<n<=MAX or self.headers.get('Content-Type')!='application/json': raise ValueError('Ungültige Anfrage.')
            req=json.loads(self.rfile.read(n))
            if not isinstance(req,dict) or req.get('kind') not in ('youtube','subtitle','media','translate','document','repair_shortcuts','update_youtube'): raise ValueError('Ungültige Aktion.')
            job_id=req.get('job_id')
            if not isinstance(job_id,str) or not 1<=len(job_id)<=80:raise ValueError('Ungültige Auftragskennung.')
            if req['kind']=='youtube':
                from transcript_core import normalize_youtube_url
                req['url']=normalize_youtube_url(req['url'])
                if not (req.get('track') is None or (isinstance(req['track'],list) and len(req['track'])==2 and all(isinstance(s,str) and len(s)<=64 for s in req['track']))): raise ValueError('Ungültige Untertitelspur.')
            elif req['kind']=='media':
                from speech_setup import MODELS,SPEECH_LANGUAGES
                if req.get('model','base') not in MODELS or (req.get('language') or 'de') not in SPEECH_LANGUAGES:raise ValueError('Ungültige Spracheinstellung.')
            elif req['kind']=='translate':
                from local_translate import validate
                validate(req.get('source_language'),req.get('target_language'),req.get('text'))
                if 'allow_download' in req and type(req['allow_download']) is not bool:raise ValueError('Ungültige Einrichtungsfreigabe.')
            elif req['kind']=='document':
                if not isinstance(req.get('name'),str) or not 1<=len(req['name'])<=255:raise ValueError('Ungültiger Dateiname.')
                if not ((isinstance(req.get('raw'),str) and len(req['raw'])<=8*1024*1024) or (isinstance(req.get('encoded'),str) and len(req['encoded'])<=12*1024*1024)):raise ValueError('Ungültige Dokumentdatei.')
            elif req['kind']=='subtitle':
                if not (isinstance(req['raw'],str) and len(req['raw'])<=8*1024*1024 and isinstance(req['name'],str) and len(req['name'])<=255): raise ValueError('Ungültige Untertiteldatei.')
        except Exception as e:return self.js(400,{'error':str(e) or 'Ungültige Eingabe.'})
        with self.server.job_lock:
            if req['kind']=='youtube' and time.monotonic()<self.server.youtube_pause_until:
                remaining=max(1,int(self.server.youtube_pause_until-time.monotonic()+1))
                return self.js(200,{'error':'YouTube hat eine Wartezeit angefordert. Bitte später erneut versuchen. Lokale Übersetzung bleibt verfügbar.','error_code':'rate_limit','retry_after':remaining})
            if not self.server.busy.acquire(False):return self.js(409,{'error':'Eine Verarbeitung läuft bereits.'})
            self.server.cancelled=False;self.server.job_id=job_id
        data={'error':'Verarbeitung konnte nicht abgeschlossen werden. Bitte Diagnose prüfen.'}
        work=None
        try:
            python=Path(sys.executable)
            if os.name=='nt' and python.name.lower()=='pythonw.exe':python=python.with_name('python.exe')
            flags=subprocess.CREATE_NO_WINDOW if os.name=='nt' else 0
            extra={}
            if req['kind'] in ('media','translate'):
                from ui_preferences import LANGUAGES
                lang=req.get('ui_language','de')
                if not isinstance(lang,str) or lang not in LANGUAGES:lang='en'
                work=tempfile.TemporaryDirectory(prefix='TranscriptFlow-job-')
                path=Path(work.name)/'progress.txt'
                extra['env']={**os.environ,'TF_PROGRESS_FILE':str(path),'TF_UI_LANG':lang}
            with self.server.job_lock:
                if work:self.server.progress_path=path
                if self.server.cancelled:p=None
                else:
                    p=subprocess.Popen([str(python),'-I','-X','utf8',str(BASE/'worker.py')],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE,cwd=BASE,creationflags=flags,start_new_session=os.name!='nt',**extra)
                    self.server.job=p
            if p is None:data={'cancelled':True}
            else:
                try:
                    out,err=p.communicate(json.dumps(req,ensure_ascii=False).encode(),timeout={'media':28800,'translate':3600,'update_youtube':720}.get(req['kind'],150))
                except subprocess.TimeoutExpired:
                    stop_job(p);p.communicate(timeout=10);raise
                if p.returncode and not self.server.cancelled:raise RuntimeError('Verarbeitung fehlgeschlagen (Code '+str(p.returncode)+'). '+err.decode('utf-8','replace')[-800:])
                if not self.server.cancelled:data=json.loads(out.decode('utf-8').splitlines()[-1])
        except subprocess.TimeoutExpired:data={'error':'Zeitlimit erreicht. Bitte erneut versuchen oder lokale Untertitel öffnen.'}
        except Exception as exc:data={'error':'Verarbeitung konnte nicht abgeschlossen werden. Bitte Diagnose prüfen.','detail':str(exc)[:800]}
        finally:
            with self.server.job_lock:
                if self.server.cancelled:data={'cancelled':True}
                if req['kind']=='youtube' and data.get('error_code')=='rate_limit' and isinstance(data.get('retry_after'),int) and data['retry_after']>0:
                    self.server.youtube_pause_until=time.monotonic()+data['retry_after']
                self.server.job=None;self.server.job_id=None;self.server.progress_path=None;self.server.busy.release();self.server.last=time.monotonic()
            if work:
                try:work.cleanup()
                except OSError:pass
        # Release the busy gate before replying so the next source can start immediately.
        self.js(200,data)

def stop_job(p):
    if p.poll() is not None:return
    if os.name=='nt':
        try:subprocess.run(['taskkill.exe','/PID',str(p.pid),'/T','/F'],capture_output=True,timeout=8,creationflags=subprocess.CREATE_NO_WINDOW)
        except (OSError,subprocess.SubprocessError):pass
    else:
        import signal
        try:os.killpg(p.pid,signal.SIGKILL)
        except ProcessLookupError:pass
    if p.poll() is None:
        try:p.kill()
        except OSError:pass

def launch(server):
    url=server.origin+'/#'+server.token
    if os.name=='nt':
        for folder in (os.getenv('ProgramFiles(x86)'),os.getenv('ProgramFiles'),os.getenv('LOCALAPPDATA')):
            if folder:
                for name in ('Microsoft/Edge/Application/msedge.exe','Google/Chrome/Application/chrome.exe'):
                    p=Path(folder)/name
                    if p.is_file():
                        try:
                            subprocess.Popen([str(p),'--app='+url]);return
                        except OSError:pass
    webbrowser.open(url)

def main():
    s=Server();threading.Thread(target=launch,args=(s,),daemon=True).start()
    def watch():
        while True:
            time.sleep(5)
            if s.idle(time.monotonic()):s.shutdown();break
    threading.Thread(target=watch,daemon=True).start()
    try:s.serve_forever()
    finally:s.server_close()
def self_test():
    """Runs with the installed runtime before an installation becomes active."""
    for name in {file for file,_ in STATIC.values()}:
        if not (BASE/name).is_file():raise RuntimeError('Missing file: '+name)
    from worker import perform
    data=perform({'kind':'subtitle','name':'self-test.vtt','raw':'WEBVTT\n\n00:00:00.000 --> 00:00:02.000\nTranscriptFlow test\n'})
    if 'TranscriptFlow test' not in data['text']:raise RuntimeError('Self-test failed')
    from local_documents import extract
    if extract({'name':'test.txt','raw':'TranscriptFlow test'})['text']!='TranscriptFlow test':raise RuntimeError('Document self-test failed')
    import pypdf, ssl, venv, ensurepip, ctypes
    from transcript_core import load_ytdlp
    load_ytdlp()({'quiet':True})
    import yt_dlp_ejs
    if '--bundle' in sys.argv:
        d=diagnostic()
        if not d['deno'].startswith('deno 2'):raise RuntimeError('Deno missing: '+d['deno'])
    print('TranscriptFlow',VERSION,'self-test PASS')
if __name__=='__main__':
    if '--self-test' in sys.argv:self_test()
    else:main()
