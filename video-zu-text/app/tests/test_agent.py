import json, subprocess, sys, tempfile, unittest
from pathlib import Path
import agent
APP = Path(agent.__file__).parent
CUES = ''.join(f'00:{t//60:02}:{t%60:02}.000 --> 00:{(t+5)//60:02}:{(t+5)%60:02}.000\n{x}\n\n' for t, x in zip(range(0, 90, 5), [
    'Die Heizung wird im Herbst geprüft.', 'Eine Heizung braucht Wartung.', 'Warum wird der Heizkörper kalt?', 'Luft im Heizkörper stört.', 'Heizkörper entlüften spart Energie.', 'Der Druck der Heizung zählt.',
    'Jetzt kommen wir zur Klimaanlage.', 'Eine Klimaanlage braucht saubere Filter.', 'Filter der Klimaanlage reinigen.', 'Klimaanlage und Strom.', 'Der Filter kostet 20 Euro.', 'Klimaanlage richtig einstellen.',
    'Zum Schluss das Bad.', 'Im Bad tropft der Wasserhahn.', 'Wasserhahn reparieren.', 'Dichtung im Wasserhahn tauschen.', 'Das Bad bleibt trocken.', 'Danke & bis bald.']))


class AgentTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(); self.addCleanup(self.tmp.cleanup)
        self.file = Path(self.tmp.name) / 'فیلم من.vtt'; self.file.write_text('WEBVTT\n\n' + CUES, encoding='utf-8'); agent.CACHE.clear()

    def ok(self, name, **a):
        r, failed = agent.call(name, a); self.assertFalse(failed, r); return r

    def code(self, name, **a):
        r, failed = agent.call(name, a); self.assertTrue(failed, r); return r['error']['code']

    def test_transcript_paging_and_id_reuse(self):
        r = self.ok('get_transcript', source=str(self.file), limit=500); self.assertEqual(r['duration_s'], 90)
        text = r['text']
        while 'next_offset' in r:
            r = self.ok('get_transcript', source=r['transcript_id'], offset=r['next_offset'], limit=500); text += r['text']
        self.assertEqual(text, agent.CACHE[r['transcript_id']]['content'])
        seg = self.ok('get_transcript', source=r['transcript_id'], format='segments', start=60, end=65)
        self.assertEqual(json.loads(seg['text'].splitlines()[0])[2], 'Zum Schluss das Bad.')

    def test_search_across_captions(self):
        r = self.ok('search_transcript', source=str(self.file), query='WARTUNG. warum')
        self.assertEqual((r['total'], r['hits'][0]['start_s']), (1, 5.0))

    def test_analysis_matches_topics(self):
        r = self.ok('analyze_for_publishing', source=str(self.file), chapters=3, clip_min_seconds=10, clip_max_seconds=30)
        self.assertEqual([c['start'] for c in r['chapters']], [0, 30, 60]); self.assertTrue(r['clips'])
        self.assertTrue(self.ok('export_markers', markers=r['chapters'], duration=90)['valid'])

    def test_export_and_no_overwrite(self):
        out = Path(self.tmp.name) / 'aus.srt'
        r = self.ok('export_captions', source=str(self.file), preset='shorts', replacements={'Wasserhahn': 'Hahn'}, output_path=str(out))
        self.assertEqual(r['replaced'], {'Wasserhahn': 3}); s = out.read_text(encoding='utf-8'); self.assertIn('Danke &\n', s); self.assertNotIn('Wasserhahn', s)
        self.assertEqual(self.code('export_captions', source=str(self.file), output_path=str(out)), 'file_exists')
        self.assertEqual(self.code('export_captions', source=str(self.file), output_path=str(out.with_suffix('.exe'))), 'invalid_output_path')

    def test_errors_are_actionable(self):
        self.assertEqual(self.code('get_transcript', source='t-000000000000'), 'unknown_transcript_id')
        self.assertEqual(self.code('get_transcript', source='/nix/da.srt'), 'file_not_found')
        self.assertEqual(self.code('get_transcript'), 'invalid_arguments'); self.assertEqual(self.code('get_transcript', source='x', foo=1), 'invalid_arguments')
        self.assertEqual(self.code('nope'), 'unknown_tool')
        media = Path(self.tmp.name) / 'a.wav'; media.write_bytes(b'RIFF')
        from unittest.mock import patch
        with patch('speech_setup.ready', return_value=False), patch('speech_setup.run') as run:
            self.assertEqual(self.code('get_transcript', source=str(media)), 'speech_setup_required'); run.assert_not_called()

    def test_real_stdio_session(self):
        msgs = [{'id': 1, 'method': 'initialize', 'params': {'protocolVersion': '2025-06-18'}}, {'method': 'notifications/initialized'}, {'id': 2, 'method': 'tools/list'},
                {'id': 3, 'method': 'tools/call', 'params': {'name': 'get_transcript', 'arguments': {'source': str(self.file)}}}, {'id': 4, 'method': 'x'}]
        p = subprocess.run([sys.executable, '-I', '-X', 'utf8', str(APP / 'agent.py')], input=''.join(json.dumps({'jsonrpc': '2.0', **m}) + '\n' for m in msgs).encode() + b'{bad\n', capture_output=True, timeout=30)
        r = [json.loads(x) for x in p.stdout.decode('utf-8').splitlines()]
        self.assertEqual([x['id'] for x in r], [1, 2, 3, 4, None], p.stderr.decode()); self.assertEqual(r[0]['result']['protocolVersion'], '2025-06-18')
        self.assertEqual(len(r[1]['result']['tools']), 5); self.assertFalse(r[2]['result']['isError']); self.assertEqual(r[3]['error']['code'], -32601)
