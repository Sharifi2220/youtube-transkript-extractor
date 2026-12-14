"""Exercise the whole installer control flow with simulated Windows-specific operations."""
import contextlib, io, os, sys, tempfile, types, unittest, subprocess
from pathlib import Path
from unittest.mock import patch
import setup_windows as s

class SetupRecovery(unittest.TestCase):
 def setUp(self):
  self.t=tempfile.TemporaryDirectory();self.addCleanup(self.t.cleanup);self.base=Path(self.t.name);self.target=s.install_path(self.base)
  self.reserve=self.base/'Programs'/'TranscriptFlow'/'0.4.0-dev';self.reserve.mkdir(parents=True);(self.reserve/'INSTALL_OK.txt').write_text('0.4.0-dev');(self.reserve/'modern_app.py').write_text('app');(self.reserve/'requirements.txt').write_text('deps')
  self.older=self.base/'Programs'/'TranscriptFlow'/'0.3.2-dev';self.older.mkdir();(self.older/'INSTALL_OK.txt').write_text('0.3.2-dev');(self.older/'modern_app.py').write_text('app');(self.older/'requirements.txt').write_text('deps')
 def execute(self,links,fail=False,desktop=True,deno=True):
  fakeos=types.SimpleNamespace(**vars(os));fakeos.name='nt';fakeos.environ={**os.environ,'LOCALAPPDATA':str(self.base)}
  def fake_run(argv,**kw):
   if 'venv' in argv:
    dest=Path(argv[-1])/'Scripts';dest.mkdir(parents=True);(dest/'python.exe').touch();(dest/'pythonw.exe').touch()
   if fail and 'pip' in argv: raise subprocess.CalledProcessError(1,'pip',stderr='Simulated dependency error')
   return subprocess.CompletedProcess(argv,0,'','')
  flags=['setup_windows.py','--approved','--remove-old']+([] if desktop else ['--no-desktop'])
  log=io.StringIO()
  with patch.object(s,'os',fakeos),patch.object(sys,'argv',flags),patch.object(s,'run',side_effect=fake_run),patch.object(s,'ensure_deno',return_value=deno),patch.object(s,'create_shortcuts',return_value=links),patch.object(s,'cleanup_selected',return_value=[self.older]) as cleanup,contextlib.redirect_stdout(log):
   result=s.main()
  return result,log.getvalue(),cleanup
 def test_all_links_fail_core_still_installed(self):
  result,log,cleanup=self.execute(s.ShortcutResult());self.assertEqual(result,0);self.assertEqual((self.target/'INSTALL_OK.txt').read_text().strip(),s.VERSION);self.assertIn('TF_INSTALLED:',log);cleanup.assert_not_called();self.assertTrue(self.reserve.exists())
 def test_partial_links_protect_old(self):
  result,log,cleanup=self.execute(s.ShortcutResult(True,False,False));self.assertEqual(result,0);cleanup.assert_not_called();self.assertIn('Alte Versionen wegen Verknüpfungshinweis',log)
 def test_successful_links_keep_one_reserve(self):
  result,log,cleanup=self.execute(s.ShortcutResult(True,True,True));self.assertEqual(result,0);cleanup.assert_called_once_with([self.older]);self.assertIn('Recovery version retained',log)
 def test_no_desktop_is_valid(self):
  result,log,cleanup=self.execute(s.ShortcutResult(True,False,True),desktop=False);self.assertEqual(result,0);cleanup.assert_called_once_with([self.older])
 def test_dependencies_fail_no_success_or_cleanup(self):
  result,log,cleanup=self.execute(s.ShortcutResult(True,True,True),fail=True);self.assertEqual(result,1);self.assertNotIn('TF_INSTALLED:',log);self.assertFalse((self.target/'INSTALL_OK.txt').exists());self.assertIn('Simulated dependency error',log);cleanup.assert_not_called()
 def test_deno_missing_keeps_local_app(self):
  result,log,cleanup=self.execute(s.ShortcutResult(True,True,True),deno=False);self.assertEqual(result,0);self.assertIn('Deno fehlt',log)
