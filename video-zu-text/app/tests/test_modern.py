import json,threading,unittest,urllib.request,urllib.error
from modern_app import Server
from worker import perform
class ModernTests(unittest.TestCase):
 @classmethod
 def setUpClass(cls):
  cls.s=Server();cls.t=threading.Thread(target=cls.s.serve_forever,daemon=True);cls.t.start()
 @classmethod
 def tearDownClass(cls):cls.s.shutdown();cls.s.server_close();cls.t.join()
 def post(self,path,body={},auth=True,origin=None):
  if path=='run' and 'job_id' not in body: body={**body,'job_id':'test-job'}
  req=urllib.request.Request(self.s.origin+'/api/'+path,data=json.dumps(body).encode(),headers={'Content-Type':'application/json','Origin':origin or self.s.origin,'X-Session':self.s.token if auth else 'wrong'})
  try:
   with urllib.request.urlopen(req,timeout=10) as r:return r.status,json.load(r)
  except urllib.error.HTTPError as e:return e.code,json.load(e)
 def test_no_token(self):self.assertEqual(self.post('ping',auth=False)[0],403)
 def test_cross_origin(self):self.assertEqual(self.post('ping',origin='https://example.com')[0],403)
 def test_ping(self):self.assertEqual(self.post('ping'),(200,{'ok':True}))
 def test_local_unicode(self):
  code,d=self.post('run',{'kind':'subtitle','name':'test.vtt','raw':'WEBVTT\n\n00:00:00.000 --> 00:00:03.000\nسلام دنیا\n'});self.assertEqual(code,200);self.assertIn('سلام دنیا',d['text']);self.assertIn('سلام دنیا',d['srt']);self.assertIn('سلام دنیا',d['vtt'])
 def test_document_api(self):
  code,d=self.post('run',{'kind':'document','name':'test.txt','raw':'Hallo فارسی'});self.assertEqual(code,200);self.assertEqual(d['content'],'Hallo فارسی');self.assertEqual(d['srt'],'')
 def test_progress_auth_and_job_identity(self):
  import tempfile
  from pathlib import Path
  with tempfile.TemporaryDirectory() as tmp:
   p=Path(tmp)/'progress.txt';p.write_text('Sprachmodell wird geladen',encoding='utf-8');self.s.job_id='current';self.s.progress_path=p
   try:
    self.assertEqual(self.post('progress',{'job_id':'current'})[1]['message'],'Sprachmodell wird geladen');self.assertEqual(self.post('progress',{'job_id':'old'})[1]['message'],'');self.assertEqual(self.post('progress',{'job_id':'current'},auth=False)[0],403)
   finally:self.s.job_id=None;self.s.progress_path=None
 def test_server_ends_soon_after_window_closed(self):
  self.post('closed');now=self.s.closed
  self.assertFalse(self.s.idle(now+60));self.assertTrue(self.s.idle(now+76))
  self.s.busy.acquire()
  try:self.assertFalse(self.s.idle(now+9999))
  finally:self.s.busy.release()
  self.post('ping');self.assertFalse(self.s.idle(self.s.last+76));self.assertTrue(self.s.idle(self.s.last+601))
 def test_untrusted_url(self):self.assertEqual(self.post('run',{'kind':'youtube','url':'http://127.0.0.1:8080/'})[0],400)
 def test_static(self):
  with urllib.request.urlopen(self.s.origin+'/') as r:self.assertIn(b'TranscriptFlow',r.read());self.assertIn("frame-ancestors 'none'",r.headers['Content-Security-Policy'])
 def test_diagnostics(self):self.assertEqual(self.post('diagnostic')[1]['version'],'0.5.0-beta')

 def test_two_sequential_real_local_imports(self):
  for n in range(2):
   text='New text '+str(n)
   code,d=self.post('run',{'kind':'subtitle','job_id':str(n),'name':str(n)+'.vtt','raw':'WEBVTT\n\n00:00:00.000 --> 00:00:03.000\n'+text+'\n'})
   self.assertEqual(code,200);self.assertIn(text,d['text']);self.assertFalse(self.s.busy.locked())
 def test_stale_cancel_does_not_cancel_new_job(self):
  self.s.busy.acquire();self.s.job_id='current';self.s.cancelled=False
  try:
   self.assertEqual(self.post('cancel',{'job_id':'old'})[1],{'ok':False});self.assertFalse(self.s.cancelled)
   self.assertEqual(self.post('cancel',{'job_id':'current'})[1],{'ok':True});self.assertTrue(self.s.cancelled)
  finally:self.s.busy.release();self.s.job_id=None;self.s.cancelled=False

class WorkerTests(unittest.TestCase):
 def test_youtube_success_and_track(self):
  from unittest.mock import patch
  from transcript_core import VideoInfo, CaptionOption, Cue
  info=VideoInfo('abcdefghijk','Test video',(CaptionOption('de','manual'),CaptionOption('fa','manual')))
  with patch('worker.get_video_info',return_value=info),patch('worker.fetch_subtitles',return_value=[Cue(0,1000,'سلام')]) as fetch:
   result=perform({'kind':'youtube','url':'https://youtu.be/abcdefghijk','track':['fa','manual']})
   self.assertEqual(fetch.call_args.args[1],info.captions[1]);self.assertEqual(result['selected'],1);self.assertIn('سلام',result['text'])
 def test_no_captions(self):
  from unittest.mock import patch
  from transcript_core import VideoInfo,TranscriptError
  with patch('worker.get_video_info',return_value=VideoInfo('abcdefghijk','Test',(),'Deno prüfen.')):
   with self.assertRaisesRegex(TranscriptError,'Keine zugänglichen Untertitel'):perform({'kind':'youtube','url':'https://youtu.be/abcdefghijk'})
 def test_fetch_error_retains_tracks(self):
  from unittest.mock import patch
  from transcript_core import VideoInfo,CaptionOption,TranscriptError
  info=VideoInfo('abcdefghijk','Test',(CaptionOption('de','manual'),))
  with patch('worker.get_video_info',return_value=info),patch('worker.fetch_subtitles',side_effect=TranscriptError('Testfehler')):
   result=perform({'kind':'youtube','url':'https://youtu.be/abcdefghijk'});self.assertEqual(result['error'],'Testfehler');self.assertEqual(result['tracks'][0]['language'],'de')

class RevisionRegressionTests(unittest.TestCase):
 def test_isolated_application_self_test(self):
  import subprocess,sys
  from pathlib import Path
  p=subprocess.run([sys.executable,'-I',str(Path(__file__).resolve().parent.parent/'modern_app.py'),'--self-test'],capture_output=True,text=True,timeout=10)
  self.assertEqual(p.returncode,0,p.stderr)

class RateLimitTests(unittest.TestCase):
 def test_worker_translation_rate_limit(self):
  from unittest.mock import patch
  from transcript_core import VideoInfo, CaptionOption, TranscriptError
  info=VideoInfo('abcdefghijk','Test',(CaptionOption('de-orig','auto'),CaptionOption('fa','auto',True)))
  with patch('worker.get_video_info',return_value=info),patch('worker.fetch_subtitles',side_effect=TranscriptError('HTTP Error 429: Too Many Requests')) as fetch:
   d=perform({'kind':'youtube','url':'https://youtu.be/abcdefghijk','track':['fa','auto']})
   self.assertEqual(d['error_code'],'rate_limit');self.assertNotIn('retry_after',d);self.assertIn('429',d['detail']);self.assertTrue(d['tracks'][1]['translated']);fetch.assert_called_once()
 def test_error_classification(self):
  from worker import error_result
  self.assertEqual(error_result(Exception('HTTP Error 429'))['error_code'],'rate_limit')
  self.assertNotIn('error_code',error_result(Exception('HTTP Error 403')))
 def test_server_honors_real_retry_after_without_network(self):
  import time
  from unittest.mock import patch,MagicMock
  server=Server();thread=threading.Thread(target=server.serve_forever,daemon=True);thread.start()
  def post(req):
   r=urllib.request.Request(server.origin+'/api/run',data=json.dumps({'job_id':'test-job',**req}).encode(),headers={'Content-Type':'application/json','Origin':server.origin,'X-Session':server.token})
   with urllib.request.urlopen(r,timeout=10) as f:return json.load(f)
  req={'kind':'youtube','url':'https://youtu.be/abcdefghijk'}
  try:
   fake=MagicMock();fake.communicate.return_value=(b'{"error":"limited","error_code":"rate_limit","retry_after":30}',b'');fake.returncode=0
   with patch('modern_app.subprocess.Popen',return_value=fake) as run:
    self.assertEqual(post(req)['error_code'],'rate_limit')
    self.assertGreater(server.youtube_pause_until,time.monotonic())
    self.assertEqual(post(req)['error_code'],'rate_limit');run.assert_called_once()
   self.assertIn('Hallo',post({'kind':'subtitle','name':'test.vtt','raw':'WEBVTT\n\n00:00:00.000 --> 00:00:01.000\nHallo\n'})['text'])
  finally:server.shutdown();server.server_close();thread.join()
