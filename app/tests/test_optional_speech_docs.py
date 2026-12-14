import unittest,tempfile,io,base64,json,zipfile,subprocess,sys,types
from pathlib import Path
from unittest.mock import patch,Mock
import speech_setup as s
from local_documents import extract
from worker import perform

class SpeechSetupTests(unittest.TestCase):
 def setUp(self):
  self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup);self.root=Path(self.tmp.name);self.media=self.root/'Aufnahme فارسی.wav';self.media.write_bytes(b'local audio');self.storage=self.root/'storage';self.runtime=self.storage/'runtime';self.model=self.storage/'model'
  self.addCleanup(patch.stopall);patch.object(s,'paths',return_value=(self.storage,self.runtime,self.model)).start()
 def test_no_consent_no_network_or_install(self):
  with patch.object(s,'ready',return_value=False),patch.object(s,'run') as run:
   self.assertEqual(s.transcribe_selected(self.media,lambda:False),{'cancelled':True});run.assert_not_called()
 def test_ready_inference_offline_no_download(self):
  with patch.object(s,'ready',return_value=True),patch.object(s,'run',return_value='{"text":"lokal"}') as run:
   confirm=Mock(side_effect=AssertionError('unexpected prompt'));self.assertEqual(s.transcribe_selected(self.media,confirm)['text'],'lokal');confirm.assert_not_called();run.assert_called_once();self.assertTrue(run.call_args.kwargs['offline']);self.assertEqual(run.call_args.args[2]['source'],str(self.media))
 def test_first_use_install_then_transcribe_same_file(self):
  with patch.object(s,'ready',side_effect=[False,True]),patch.object(s,'run',return_value='{"text":"lokal"}') as run,patch.object(s.shutil,'disk_usage',return_value=types.SimpleNamespace(free=3*1024**3)):
   consent=Mock(return_value=True);self.assertEqual(s.transcribe_selected(self.media,consent)['text'],'lokal');consent.assert_called_once();calls=run.call_args_list;self.assertEqual(len(calls),5);self.assertIn('faster-whisper==1.2.1',calls[1].args[0]);self.assertIn('av==18.1.1',calls[1].args[0]);self.assertEqual(calls[3].args[2]['action'],'setup');self.assertEqual(calls[4].args[2]['source'],str(self.media));self.assertTrue(calls[4].kwargs['offline'])
 def test_disk_space_before_download(self):
  with patch.object(s,'ready',return_value=False),patch.object(s,'run') as run,patch.object(s.shutil,'disk_usage',return_value=types.SimpleNamespace(free=100)):
   with self.assertRaisesRegex(s.AsrError,'Speicher'):s.transcribe_selected(self.media,lambda:True)
   run.assert_not_called()
 def test_install_failure_no_inference(self):
  with patch.object(s,'ready',return_value=False),patch.object(s,'run',side_effect=s.SetupProcessError('pip failed')) as run,patch.object(s.shutil,'disk_usage',return_value=types.SimpleNamespace(free=3*1024**3)):
   with self.assertRaises(s.SetupProcessError):s.transcribe_selected(self.media,lambda:True)
   run.assert_called_once()
 def test_bad_ready_marker(self):
  p=self.runtime/'python';p.parent.mkdir(parents=True);p.touch();self.model.mkdir(parents=True)
  for n in s.MODEL_FILES:(self.model/n).write_bytes(b'test')
  (self.model/'TF_READY.json').write_text(json.dumps({'revision':s.REV,'runtime':s.VERSION,'av':s.AV_VERSION,'sha256':{n:s.hash_file(self.model/n) for n in s.MODEL_FILES}}));self.assertFalse(s.ready(p,self.model))
 def test_lock_released_after_exception(self):
  with self.assertRaises(RuntimeError):
   with s.exclusive(self.storage):raise RuntimeError('fail')
  with s.exclusive(self.storage):pass
 def test_worker_select_once(self):
  with patch('worker.pick_file',return_value=str(self.media)) as pick,patch('speech_setup.transcribe_selected',return_value={'text':'ok'}) as asr:
   self.assertEqual(perform({'kind':'media'})['text'],'ok');pick.assert_called_once_with();asr.assert_called_once_with(str(self.media))
 def test_worker_cancelled_file(self):
  with patch('worker.pick_file',return_value=''),patch('speech_setup.transcribe_selected') as asr:
   self.assertEqual(perform({'kind':'media'}),{'cancelled':True});asr.assert_not_called()

class Documents(unittest.TestCase):
 def test_txt_persian_no_timecodes(self):
  d=extract({'name':'test.txt','raw':'سلام دنیا\nGuten Tag'});self.assertEqual(d['content'],'سلام دنیا\nGuten Tag');self.assertEqual(d['srt'],'');self.assertEqual(d['vtt'],'')
 def test_empty(self):
  with self.assertRaisesRegex(ValueError,'lesbaren Text'):extract({'name':'test.txt','raw':' '})
 def test_docx(self):
  z=io.BytesIO()
  with zipfile.ZipFile(z,'w') as f:f.writestr('word/document.xml','<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>Grätzl فارسی</w:t></w:r></w:p></w:body></w:document>')
  d=extract({'name':'x.docx','encoded':base64.b64encode(z.getvalue()).decode()});self.assertEqual(d['text'],'Grätzl فارسی')
 def test_docx_rejects_entities(self):
  z=io.BytesIO()
  with zipfile.ZipFile(z,'w') as f:f.writestr('word/document.xml','<!DOCTYPE x [<!ENTITY x "boom">]><x>&x;</x>')
  with self.assertRaisesRegex(ValueError,'XML'):extract({'name':'x.docx','encoded':base64.b64encode(z.getvalue()).decode()})
 def test_pdf_text(self):
  # Construct an actual text PDF with pypdf's public primitives (no external tool).
  from pypdf import PdfWriter
  from pypdf.generic import DictionaryObject,NameObject,DecodedStreamObject
  w=PdfWriter();page=w.add_blank_page(width=200,height=200);font=DictionaryObject({NameObject('/Type'):NameObject('/Font'),NameObject('/Subtype'):NameObject('/Type1'),NameObject('/BaseFont'):NameObject('/Helvetica')});page[NameObject('/Resources')]=DictionaryObject({NameObject('/Font'):DictionaryObject({NameObject('/F1'):font})});stream=DecodedStreamObject();stream.set_data(b'BT /F1 12 Tf 10 100 Td (Hallo Gratzl) Tj ET');page[NameObject('/Contents')]=w._add_object(stream);b=io.BytesIO();w.write(b)
  d=extract({'name':'x.pdf','encoded':base64.b64encode(b.getvalue()).decode()});self.assertIn('Hallo Gratzl',d['text'])
 def test_scanned_or_blank_pdf_no_false_success(self):
  from pypdf import PdfWriter
  w=PdfWriter();w.add_blank_page(width=100,height=100);b=io.BytesIO();w.write(b)
  with self.assertRaisesRegex(ValueError,'OCR'):extract({'name':'x.pdf','encoded':base64.b64encode(b.getvalue()).decode()})
 def test_unsupported(self):
  with self.assertRaises(ValueError):extract({'name':'x.exe','raw':'abc'})
