import tempfile,unittest,subprocess
from pathlib import Path
from unittest.mock import patch
from transcript_core import deno_candidates,find_deno
from setup_windows import ensure_deno

class OneClickTests(unittest.TestCase):
 def test_winget_package_without_path(self):
  with tempfile.TemporaryDirectory() as d:
   p=Path(d)/'Microsoft/WinGet/Packages/DenoLand.Deno_test/deno.exe';p.parent.mkdir(parents=True);p.touch()
   self.assertIn(p,deno_candidates(runtime_dir=d,env={'LOCALAPPDATA':d},windows=True))
 def test_old_version_skipped(self):
  with tempfile.TemporaryDirectory() as d:
   a,b=Path(d)/'a',Path(d)/'b';a.touch();b.touch()
   with patch('transcript_core.deno_candidates',return_value=[a,b]),patch('transcript_core.deno_version',side_effect=[(2,2,0),(2,3,0)]):self.assertEqual(find_deno(),b)
 def test_existing_no_install(self):
  with patch('transcript_core.find_deno',return_value=Path('deno.exe')),patch('setup_windows.run') as run:
   self.assertTrue(ensure_deno('unused'));run.assert_not_called()
 def test_already_installed_error_recheck(self):
  with patch('transcript_core.find_deno',side_effect=[None,Path('deno.exe')]),patch('setup_windows.shutil.which',return_value='winget'),patch('setup_windows.run',side_effect=subprocess.CalledProcessError(1,'winget')) as run:
   self.assertTrue(ensure_deno('unused'));self.assertIn('--disable-interactivity',run.call_args.args[0]);self.assertNotIn('--accept-package-agreements',run.call_args.args[0])
 def test_optional_failure(self):
  with patch('transcript_core.find_deno',return_value=None),patch('setup_windows.shutil.which',return_value=None):self.assertFalse(ensure_deno('unused'))
