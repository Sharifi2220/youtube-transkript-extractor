import tempfile
import unittest
from pathlib import Path
from setup_windows import FILES, VERSION, install_path, copy_payload

class SetupTests(unittest.TestCase):
    def test_isolated_versioned_path(self):
        self.assertEqual(install_path('test').name,VERSION)
        self.assertEqual(install_path('test').parent.name,'TranscriptFlow')
    def test_only_allowlisted_files_and_no_overwrite(self):
        with tempfile.TemporaryDirectory() as d:
            source=Path(d)/'src';source.mkdir();dest=Path(d)/'dest'
            for f in FILES:(source/f).write_text(f)
            (source/'secret.txt').write_text('private')
            copy_payload(source,dest)
            self.assertEqual({p.name for p in dest.iterdir()},set(FILES))
            with self.assertRaises(FileExistsError):copy_payload(source,dest)
    def test_missing_source_leaves_no_folder(self):
        with tempfile.TemporaryDirectory() as d:
            root=Path(d);dest=root/'dest'
            with self.assertRaises(RuntimeError):copy_payload(root,dest)
            self.assertFalse(dest.exists())
