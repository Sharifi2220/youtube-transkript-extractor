import json,unittest,threading,urllib.request,urllib.error,subprocess,sys,types
from unittest.mock import patch,MagicMock
from local_translate import chunks,validate,choose_path,engine,run_local
from worker import error_result,perform
from transcript_core import TranscriptError, VideoInfo, CaptionOption, Cue
from modern_app import Server
class TranslationTests(unittest.TestCase):
 def test_valid_farsi_and_pivot(self):
  validate('de','fa','Hallo');self.assertEqual(choose_path({('de','en'),('en','fa')},'de','fa'),[('de','en'),('en','fa')]);self.assertEqual(choose_path({('de','fa'),('de','en'),('en','fa')},'de','fa'),[('de','fa')]);self.assertEqual(choose_path({('de','en')},'de','fa'),[])
 def test_invalid_args(self):
  for args in [('x','fa','abc'),('de','de','abc'),('de','fa',''),('de','fa','a'*500001)]:
   with self.assertRaises(ValueError):validate(*args)
 def test_chunks_preserve_anchors_and_all_text(self):
  text='[00:00:00]\n\n'+('سلام دنیا '*400).strip()+'\n\n[00:10:00]\n\nآخر'
  parts=list(chunks(text));self.assertEqual(parts[0],('literal','[00:00:00]'));self.assertIn(('literal','[00:10:00]'),parts);self.assertEqual(''.join(''.join(v.split()) for k,v in parts),''.join(text.split()));self.assertTrue(all(len(v)<=900 for k,v in parts if k=='text'))
 def test_argos_engine_mocked_pivot(self):
  a=types.SimpleNamespace(from_code='de',to_code='en',type='translate');b=types.SimpleNamespace(from_code='en',to_code='fa',type='translate');package=types.ModuleType('argostranslate.package');tr=types.ModuleType('argostranslate.translate');parent=types.ModuleType('argostranslate');parent.__path__=[];parent.package=package;parent.translate=tr
  package.get_installed_packages=MagicMock(return_value=[a,b]);package.update_package_index=MagicMock();tr.translate=MagicMock(side_effect=['Hello','سلام'])
  with patch.dict(sys.modules,{'argostranslate':parent,'argostranslate.package':package,'argostranslate.translate':tr}):
   d=engine({'source_language':'de','target_language':'fa','text':'[00:00:00]\n\nHallo','allow_download':False})
  self.assertEqual(d['text'],'[00:00:00]\n\nسلام');self.assertEqual(d['language'],'fa');self.assertIn('über Englisch',d['engine']);package.update_package_index.assert_not_called();self.assertEqual(tr.translate.call_count,2)
 def test_missing_model_needs_consent(self):
  package=types.ModuleType('argostranslate.package');tr=types.ModuleType('argostranslate.translate');parent=types.ModuleType('argostranslate');parent.__path__=[];parent.package=package;parent.translate=tr;package.get_installed_packages=MagicMock(return_value=[]);package.update_package_index=MagicMock();tr.translate=MagicMock()
  with patch.dict(sys.modules,{'argostranslate':parent,'argostranslate.package':package,'argostranslate.translate':tr}):
   d=engine({'source_language':'de','target_language':'fa','text':'Hallo','allow_download':False})
  self.assertEqual(d['error_code'],'translation_setup');package.update_package_index.assert_not_called();tr.translate.assert_not_called()
 def test_unknown_retry_after_no_artificial_pause(self):
  d=error_result(TranscriptError('HTTP Error 429: Too Many Requests'));self.assertEqual(d['error_code'],'rate_limit');self.assertNotIn('retry_after',d)
 def test_retry_after_upstream_header(self):
  e=RuntimeError('HTTP Error 429');e.headers={'Retry-After':'22'};self.assertEqual(error_result(e)['retry_after'],22)
 def test_original_only(self):
  info=VideoInfo('abcdefghijk','Test',(CaptionOption('fa','auto',True),CaptionOption('de-orig','auto',False)))
  with patch('worker.get_video_info',return_value=info),patch('worker.fetch_subtitles',return_value=[Cue(0,1000,'Hallo')]) as f:
   d=perform({'kind':'youtube','url':'https://youtu.be/abcdefghijk'});self.assertEqual(d['language'],'de-orig');self.assertEqual(f.call_args.args[1],info.captions[1]);self.assertNotIn('TRANSKRIPT',d['content'])
 def test_translation_only_is_not_original(self):
  info=VideoInfo('abcdefghijk','Test',(CaptionOption('fa','auto',True),))
  with patch('worker.get_video_info',return_value=info),patch('worker.fetch_subtitles') as f:
   with self.assertRaisesRegex(TranscriptError,'Originalspur'):perform({'kind':'youtube','url':'https://youtu.be/abcdefghijk'});f.assert_not_called()
 def test_worker_translation_dispatch(self):
  with patch('local_translate.run_local',return_value={'text':'سلام','language':'fa'}) as r:
   d=perform({'kind':'translate','source_language':'de','target_language':'fa','text':'Hallo'});self.assertEqual(d['text'],'سلام');r.assert_called_once()
class TranslationAPITests(unittest.TestCase):
 def setUp(self):self.server=Server();self.thread=threading.Thread(target=self.server.serve_forever,daemon=True);self.thread.start()
 def tearDown(self):self.server.shutdown();self.server.server_close();self.thread.join()
 def post(self,req):
  r=urllib.request.Request(self.server.origin+'/api/run',data=json.dumps(req).encode(),headers={'Content-Type':'application/json','Origin':self.server.origin,'X-Session':self.server.token})
  try:
   with urllib.request.urlopen(r,timeout=10) as f:return f.status,json.load(f)
  except urllib.error.HTTPError as e:return e.code,json.load(e)
 def test_unknown_retry_after_no_backend_timer(self):
  req={'kind':'youtube','url':'https://youtu.be/abcdefghijk'};fake=MagicMock();fake.communicate.return_value=(b'{"error":"limited","error_code":"rate_limit"}',b'');fake.returncode=0
  with patch('modern_app.subprocess.Popen',return_value=fake) as run:
   self.assertEqual(self.post(req)[1]['error_code'],'rate_limit');self.assertEqual(self.server.youtube_pause_until,0);self.assertEqual(self.post(req)[1]['error_code'],'rate_limit');self.assertEqual(run.call_count,2)
 def test_real_worker_local_setup_not_silent(self):
  status,d=self.post({'kind':'translate','source_language':'de','target_language':'fa','text':'Hallo','allow_download':False});self.assertEqual(status,200);self.assertEqual(d['error_code'],'translation_setup')
 def test_invalid_translation_request(self):
  for req in [{'kind':'translate','source_language':'de','target_language':'fa','text':'Hallo','allow_download':'true'},{'kind':'translate','source_language':'de','target_language':'../../fa','text':'Hallo'},{'kind':'translate','source_language':'de','target_language':'de','text':'Hallo'}]:
   self.assertEqual(self.post(req)[0],400)
