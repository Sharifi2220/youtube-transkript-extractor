import json,tempfile,unittest,subprocess,base64
from pathlib import Path
from unittest.mock import patch
from setup_windows import recognized_version, old_installations, fresh_path, remove_old, running_old_paths, create_shortcuts, VERSION

class UpgradeTests(unittest.TestCase):
 def setUp(self):
  self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup);self.base=Path(self.tmp.name)
 def install(self,version='0.3.0-dev',root='TranscriptFlow',marker=True):
  p=self.base/'Programs'/root/version;p.mkdir(parents=True)
  if marker:(p/'INSTALL_OK.txt').write_text(version.split('-reinstall-')[0]+'\n')
  (p/'modern_app.py').write_text('app');(p/'requirements.txt').write_text('deps');(p/'.venv').mkdir();(p/'.venv'/'pyvenv.cfg').write_text('home = python')
  return p
 def test_known_old_and_legacy(self):
  a=self.install();b=self.install('0.1.7-dev','YouTube-Transkript-Extractor');self.install('0.3.1-dev',marker=False);self.install('0.9.9-dev')
  self.assertEqual(set(old_installations(self.base,fresh_path(self.base))),{a,b})
 def test_reinstall_fresh_path(self):
  a=self.install(VERSION);b=fresh_path(self.base);self.assertNotEqual(a,b);self.assertTrue(b.name.startswith(VERSION+'-reinstall-'));self.assertEqual(old_installations(self.base,b),[a])
 def test_preserves_transcripts_and_unknown(self):
  a=self.install();(a/'my-transcript.txt').write_text('mine');(a/'TRANSKRIPTE_TESTAUSGABEN').mkdir();(a/'TRANSKRIPTE_TESTAUSGABEN'/'audio.txt').write_text('speech')
  self.assertTrue(remove_old(a));self.assertFalse((a/'.venv').exists());self.assertFalse((a/'modern_app.py').exists());self.assertEqual((a/'my-transcript.txt').read_text(),'mine');self.assertEqual((a/'TRANSKRIPTE_TESTAUSGABEN'/'audio.txt').read_text(),'speech')
 def test_empty_old_root_removed(self):
  a=self.install();self.assertTrue(remove_old(a));self.assertFalse(a.exists())
 def test_unrecognized_untouched(self):
  a=self.install('0.9.9-dev');self.assertFalse(remove_old(a));self.assertTrue((a/'modern_app.py').exists())
 def test_incomplete_untouched(self):
  a=self.install(marker=False);self.assertFalse(remove_old(a));self.assertTrue((a/'.venv').exists())
 def test_symlink_runtime_not_followed(self):
  a=self.install();(a/'.venv'/'pyvenv.cfg').unlink();(a/'.venv').rmdir();outside=self.base/'outside';outside.mkdir();(outside/'keep.txt').write_text('keep')
  try:(a/'.venv').symlink_to(outside,target_is_directory=True)
  except OSError:self.skipTest('symlink not available')
  self.assertFalse(remove_old(a));self.assertTrue((outside/'keep.txt').exists())
 def test_active_process_protected(self):
  a=self.install();b=self.install('0.3.1-dev');out=json.dumps([{'ExecutablePath':str(a)+'\\.venv\\Scripts\\pythonw.exe','CommandLine':''}]);
  with patch('setup_windows.run',return_value=subprocess.CompletedProcess([],0,out,'')):self.assertEqual(running_old_paths([a,b]),{a})
 def test_failed_process_check_protects_all(self):
  a=self.install()
  with patch('setup_windows.run',side_effect=subprocess.CalledProcessError(1,'powershell')):self.assertEqual(running_old_paths([a]),{a})
 def test_shortcut_script_paths_and_logo(self):
  a=self.install();b=fresh_path(self.base)
  with patch('setup_windows.run',return_value=subprocess.CompletedProcess([],0,'TF_LINK_CANONICAL:link\n','')) as r:
   result=create_shortcuts(b,[a]);cmd=r.call_args.args[0][-1];env=r.call_args.kwargs['env'];script=base64.b64decode(cmd).decode('utf-16-le');self.assertIn('TranscriptFlow.lnk',script);self.assertIn('DesktopDirectory',script);self.assertIn('SpecialFolders',script);self.assertIn('transcriptflow.ico',script);self.assertIn('Shortcut verification failed',script);self.assertEqual(json.loads(env['YTX_OLD']),[str(a)]);self.assertNotIn('foreach ($home ',script);self.assertTrue(result.start and result.desktop and result.canonical);self.assertIn('-EncodedCommand',r.call_args.args[0])
 def test_no_desktop_choice(self):
  with patch('setup_windows.run',return_value=subprocess.CompletedProcess([],0,'TF_LINK_CANONICAL:link\n','')) as r:
   result=create_shortcuts(fresh_path(self.base),[],desktop=False);self.assertEqual(r.call_count,1);self.assertEqual(r.call_args.kwargs['env']['YTX_ROLE'],'start');self.assertTrue(result.start);self.assertFalse(result.desktop)
 def test_desktop_choice(self):
  with patch('setup_windows.run',return_value=subprocess.CompletedProcess([],0,'TF_LINK_CANONICAL:link\n','')) as r:
   create_shortcuts(fresh_path(self.base),[],desktop=True);self.assertEqual([x.kwargs['env']['YTX_ROLE'] for x in r.call_args_list],['start','desktop'])
 def test_start_failure_desktop_still_attempted(self):
  with patch('setup_windows.run_powershell',side_effect=[subprocess.CalledProcessError(1,'PS',stderr='COM failed'),subprocess.CompletedProcess([],0,'TF_LINK_CANONICAL:desktop\n','')]):
   result=create_shortcuts(fresh_path(self.base));self.assertFalse(result.start);self.assertTrue(result.desktop);self.assertFalse(result.canonical)
 def test_desktop_denied_keeps_start(self):
  with patch('setup_windows.run_powershell',side_effect=[subprocess.CompletedProcess([],0,'TF_LINK_CANONICAL:start\n',''),PermissionError('Denied')]):
   result=create_shortcuts(fresh_path(self.base));self.assertTrue(result.start);self.assertFalse(result.desktop);self.assertFalse(result.canonical)
 def test_both_fail_without_throw(self):
  with patch('setup_windows.run_powershell',side_effect=subprocess.TimeoutExpired('PS',60)):
   result=create_shortcuts(fresh_path(self.base));self.assertFalse(result.start or result.desktop or result.canonical)
 def test_unknown_link_fallback_disables_cleanup(self):
  with patch('setup_windows.run_powershell',return_value=subprocess.CompletedProcess([],0,'TF_LINK_FALLBACK:versioned\n','')):
   result=create_shortcuts(fresh_path(self.base));self.assertTrue(result.start and result.desktop);self.assertFalse(result.canonical)
 def test_zero_exit_without_verified_marker_not_success(self):
  with patch('setup_windows.run_powershell',return_value=subprocess.CompletedProcess([],0,'not a marker','')):
   result=create_shortcuts(fresh_path(self.base));self.assertFalse(result.start or result.desktop)
 def test_unicode_and_multiple_old_roots_transport(self):
  a=self.install();b=self.install('0.4.0-dev');target=fresh_path(self.base)
  with patch('setup_windows.run',return_value=subprocess.CompletedProcess([],0,'TF_LINK_CANONICAL:link\n','')) as r:
   create_shortcuts(target,[a,b,Path('C:/Benutzer/ä/سلام')]);self.assertEqual(json.loads(r.call_args.kwargs['env']['YTX_OLD'])[-1],'C:/Benutzer/ä/سلام');self.assertEqual(r.call_args.kwargs['timeout'],60)
 def test_cleanup_selected_active_protection(self):
  from setup_windows import cleanup_selected
  a=self.install()
  with patch('setup_windows.running_old_paths',return_value={a}),patch('setup_windows.remove_old') as remove:
   self.assertEqual(cleanup_selected([a]),[]);remove.assert_not_called()

 def test_repair_only_recognizes_exact_version_path(self):
  from setup_windows import SHORTCUT_SCRIPT
  self.assertIn("4\\.[0123456]",SHORTCUT_SCRIPT);self.assertIn("StartsWith($appRoot",SHORTCUT_SCRIPT);self.assertIn("$shortcut.Arguments -eq",SHORTCUT_SCRIPT);self.assertIn(".lnk.bak",SHORTCUT_SCRIPT);self.assertIn("Startziel fehlt",SHORTCUT_SCRIPT)
