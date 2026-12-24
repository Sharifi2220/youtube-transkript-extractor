import json, tempfile, unittest, os
from pathlib import Path
from unittest.mock import patch
from ui_preferences import read_language, save_language, native_text, LANGUAGES, catalog
class InterfaceLocaleTests(unittest.TestCase):
 def test_all_languages(self):
  self.assertEqual(len(LANGUAGES),15)
  for key in ('Text abrufen','Oberflächensprache','Original','Kopieren','Spracherkennung einmalig einrichten?'):
   self.assertEqual(set(catalog()[key]),LANGUAGES-{'de'})
 def test_persistence(self):
  with tempfile.TemporaryDirectory() as d,patch.dict(os.environ,{'XDG_CONFIG_HOME':d,'LOCALAPPDATA':d}):
   self.assertIsNone(read_language());save_language('fa');self.assertEqual(read_language(),'fa');save_language('ar');self.assertEqual(read_language(),'ar')
   with self.assertRaises(ValueError):save_language('../bad')
   self.assertEqual(read_language(),'ar')
 def test_native_fallback(self):
  with patch.dict(os.environ,{'TF_UI_LANG':'fa'}):self.assertEqual(native_text('Kopieren'),'کپی')
  with patch.dict(os.environ,{'TF_UI_LANG':'es'}):self.assertEqual(native_text('Anfrage fehlgeschlagen.'),'Request failed.')
  with patch.dict(os.environ,{'TF_UI_LANG':'de'}):self.assertEqual(native_text('Kopieren'),'Kopieren')
