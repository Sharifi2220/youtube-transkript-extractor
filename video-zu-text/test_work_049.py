"""Offline regression and real loopback integration. No private media or model download."""
import base64, io, json, os, sys, tempfile, threading, unittest, zipfile
from pathlib import Path
from urllib.request import Request, urlopen
from urllib.error import HTTPError
from unittest.mock import patch
sys.path.insert(0,str(Path(__file__).parent/'app'))
import transcript_core as core, local_documents as docs, local_translate as lt, local_asr as asr, modern_app, speech_setup, worker

class Regression(unittest.TestCase):
    def test_duplicate_empty_video_id(self):
        for query in ['v=abcdefghijk&v=', 'v=&v=abcdefghijk']:
            with self.assertRaises(core.TranscriptError): core.normalize_youtube_url('https://youtube.com/watch?'+query)
    def test_srt_empty_cue_does_not_consume_next_number(self):
        raw='1\n00:00:00,000 --> 00:00:01,000\n\n2\n00:00:02,000 --> 00:00:03,000\nسلام\n'
        self.assertEqual([x.text for x in core.parse_subtitles(raw)],['سلام'])
    def test_vtt_empty_cue_does_not_consume_next_id(self):
        raw='WEBVTT\n\n00:00:00.000 --> 00:00:01.000\n\nnext-id\n00:00:02.000 --> 00:00:03.000\nHello\n'
        self.assertEqual([x.text for x in core.parse_subtitles(raw)],['Hello'])
    def test_youtube_empty_first_payload_preserved(self):
        self.assertEqual(core.parse_subtitles('WEBVTT\n\n00:00:00.000 --> 00:00:02.000\n\nسلام\n')[0].text,'سلام')
    def test_subtitle_literal_roundtrip(self):
        cues=[core.Cue(0,1000,'سلام <b> & 🌍'),core.Cue(2000,3000,'Repeat repeat')]
        for export in (core.make_srt,core.make_vtt): self.assertEqual(core.parse_subtitles(export(cues)),cues)
    def test_docx_tabs_and_breaks(self):
        xml='''<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>سلام</w:t><w:tab/><w:t>Welt</w:t><w:br/><w:t>🌍</w:t></w:r></w:p></w:body></w:document>'''
        b=io.BytesIO()
        with zipfile.ZipFile(b,'w') as z:z.writestr('word/document.xml',xml)
        self.assertEqual(docs.extract({'name':'test.docx','encoded':base64.b64encode(b.getvalue()).decode()})['text'],'سلام\tWelt\n🌍')
    def test_language_contract_croatian(self):
        lt.validate('hr','en','Dobar dan')
    def test_segment_order(self):
        with self.assertRaises(asr.AsrError): asr._cues_from_segments([{'start':2,'end':3,'text':'one'},{'start':1,'end':2,'text':'two'}])
    def test_segment_nontext(self):
        with self.assertRaises(asr.AsrError): asr._cues_from_segments([{'start':0,'end':1,'text':['bad']}])
    def test_repeated_words_preserved(self):
        c=asr._cues_from_segments([{'start':0,'end':1,'text':'yes yes'},{'start':1,'end':2,'text':'yes yes please'}])
        self.assertIn('yes yes yes yes please',core.render_ai_txt(list(c)))
    def test_runtime_lock_reusable_and_separate(self):
        with tempfile.TemporaryDirectory() as d:
            p=Path(d)
            with speech_setup.exclusive(p,'translation.lock'):
                with self.assertRaises(asr.AsrError):
                    with speech_setup.exclusive(p,'translation.lock'): pass
                with speech_setup.exclusive(p,'speech.lock'): pass
            with speech_setup.exclusive(p,'translation.lock'): pass

class Loopback(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.server=modern_app.Server();cls.thread=threading.Thread(target=cls.server.serve_forever,daemon=True);cls.thread.start()
    @classmethod
    def tearDownClass(cls): cls.server.shutdown();cls.server.server_close();cls.thread.join()
    def post(self,path,body,token=True):
        req=Request(self.server.origin+'/api/'+path,data=json.dumps(body).encode(),headers={'Origin':self.server.origin,'Content-Type':'application/json','X-Session':self.server.token if token else 'invalid'})
        try:
            with urlopen(req,timeout=10) as r:return r.status,json.load(r)
        except HTTPError as e:return e.code,json.load(e)
    def test_actual_subtitle_worker_and_exports(self):
        code,d=self.post('run',{'kind':'subtitle','name':'آزمایش.vtt','raw':'WEBVTT\n\n00:00:00.000 --> 00:00:01.000\nسلام 🌍\n','job_id':'t1'})
        self.assertEqual(code,200);self.assertIn('سلام 🌍',d['content']);self.assertEqual(core.parse_subtitles(d['srt']),core.parse_subtitles(d['vtt']))
    def test_actual_document_worker(self):
        code,d=self.post('run',{'kind':'document','name':'test.txt','raw':'سلام\n\nHallo 🌍','job_id':'t2'});self.assertEqual(code,200);self.assertEqual(d['content'],'سلام\n\nHallo 🌍');self.assertEqual(d['srt'],'')
    def test_invalid_token(self):self.assertEqual(self.post('run',{'kind':'media'},False)[0],403)
    def test_invalid_request_and_recovery(self):
        self.assertEqual(self.post('run',{'kind':'youtube','url':'https://example.com','job_id':'bad'})[0],400)
        self.assertEqual(self.post('run',{'kind':'document','name':'ok.txt','raw':'OK','job_id':'ok'})[1]['text'],'OK')
    def test_missing_job_id_rejected(self):
        self.assertEqual(self.post('run',{'kind':'document','name':'test.txt','raw':'OK'})[0],400)
    def test_invalid_cancel_id_rejected(self):self.assertEqual(self.post('cancel',{})[0],400)
    def test_invalid_progress_id_rejected(self):self.assertEqual(self.post('progress',{})[0],400)

if __name__=='__main__':unittest.main(verbosity=2)
