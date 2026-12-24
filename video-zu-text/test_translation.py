"""Targeted regression tests. No network/model download; provider interfaces are mocked."""
import contextlib
import importlib.util
import json
import os
import sys
import tempfile
import unittest
from pathlib import Path
from types import ModuleType, SimpleNamespace
from unittest.mock import patch

APP = Path(__file__).parent / 'app'
sys.path.insert(0,str(APP))
import local_translate as lt

class TranslationRegression(unittest.TestCase):
    def test_exact_argos_index_url(self):
        # Upstream Argos 1.11.0 settings.py: remote_package_index = package_index + "index.json"
        self.assertEqual(lt.ARGOS_INDEX_BASE + 'index.json', 'https://raw.githubusercontent.com/argosopentech/argospm-index/main/index.json')

    def fake_engine(self, installed=(), available=(), translator=None):
        pkg=ModuleType('argostranslate.package'); tr=ModuleType('argostranslate.translate'); parent=ModuleType('argostranslate');parent.__path__=[]
        calls=[]; packages=[SimpleNamespace(from_code=a,to_code=b,type='translate') for a,b in installed]
        offers=[]
        for a,b in available:
            p=SimpleNamespace(from_code=a,to_code=b,type='translate');p.download=lambda a=a,b=b: calls.append(('download',a,b)) or (a,b);offers.append(p)
        pkg.get_installed_packages=lambda:packages
        pkg.update_package_index=lambda:calls.append(('index',))
        pkg.get_available_packages=lambda:offers
        pkg.install_from_path=lambda p:calls.append(('install',*p)) or packages.append(SimpleNamespace(from_code=p[0],to_code=p[1],type='translate'))
        tr.translate=translator or (lambda text,a,b: calls.append(('translate',a,b,text)) or text+'|'+b)
        parent.package=pkg;parent.translate=tr
        return patch.dict(sys.modules,{'argostranslate':parent,'argostranslate.package':pkg,'argostranslate.translate':tr}),calls

    def run_engine(self,src='fa',dst='de',text='سلام دنیا',allow=False,**kw):
        mock,calls=self.fake_engine(**kw)
        with mock, tempfile.TemporaryDirectory() as d:
            path=Path(d)/'progress.txt'
            with patch.dict(os.environ,{'TF_PROGRESS_FILE':str(path)}):
                result=lt.engine(dict(source_language=src,target_language=dst,text=text,allow_download=allow))
            progress=path.read_text() if path.exists() else ''
        return result,calls,progress

    def test_first_use_without_consent(self):
        result,calls,_=self.run_engine(available=[('fa','en'),('en','de')]);self.assertEqual(result['error_code'],'translation_setup');self.assertEqual(calls,[])

    def test_first_use_download_and_pivot(self):
        result,calls,progress=self.run_engine(available=[('fa','en'),('en','de')],allow=True)
        self.assertEqual(result['text'],'سلام دنیا|en|de');self.assertEqual(result['language'],'de')
        self.assertIn(('download','fa','en'),calls);self.assertIn(('install','en','de'),calls);self.assertIn('1 / 1',progress)

    def test_installed_direct_no_network(self):
        result,calls,_=self.run_engine(dst='en',installed=[('fa','en')]);self.assertEqual(result['text'],'سلام دنیا|en');self.assertFalse(any(c[0] in ('index','download','install') for c in calls))

    def test_installed_pivot_no_network(self):
        result,calls,_=self.run_engine(installed=[('fa','en'),('en','de')]);self.assertEqual(result['text'],'سلام دنیا|en|de');self.assertFalse(any(c[0] in ('index','download','install') for c in calls))

    def test_6989_words_preserved(self):
        text='[00:00:00]\n\n'+' '.join(['سلام']*6989)+'\n\n[00:45:00]\n\nپایان'
        result,calls,progress=self.run_engine(dst='en',installed=[('fa','en')],text=text,translator=lambda t,a,b:t)
        self.assertEqual(result['text'].count('سلام'),6989);self.assertTrue(result['text'].startswith('[00:00:00]'));self.assertTrue(result['text'].endswith('پایان'));self.assertIn('[00:45:00]',result['text'])
        total=sum(k=='text' for k,_ in lt.chunks(text));self.assertIn(f'{total} / {total}',progress)

    def test_unavailable_pair(self):
        result,calls,_=self.run_engine(allow=True,available=[('en','fa')]);self.assertIn('kein lokales Sprachpaket',result['error']);self.assertEqual(calls,[('index',)])

    def test_empty_model_output(self):
        with self.assertRaises(RuntimeError): self.run_engine(dst='en',installed=[('fa','en')],translator=lambda *args:' ')

    def test_invalid_request(self):
        for src,dst,text in [('fa','fa','x'),('fa','en',''),('xx','en','x'),('fa','en','x'*500001)]:
            with self.assertRaises(ValueError):lt.validate(src,dst,text)

    def test_progress_atomic_and_no_transcript(self):
        with tempfile.TemporaryDirectory() as d:
            p=Path(d)/'progress.txt'
            with patch.dict(os.environ,{'TF_PROGRESS_FILE':str(p)}):
                lt.progress('0 / 5');lt.progress('5 / 5')
            self.assertEqual(p.read_text(),'5 / 5');self.assertFalse(p.with_suffix('.tmp').exists())

if __name__=='__main__':unittest.main(verbosity=2)
