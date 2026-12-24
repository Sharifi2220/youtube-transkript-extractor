"""0.5.0: rolling YouTube captions, real word times, settings, component update, speech models."""
import json, os, sys, tempfile, unittest
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import patch
import transcript_core as core, speech_setup, component_update, ui_preferences, worker
ROLL = '''WEBVTT
Kind: captions

00:00:00.000 --> 00:00:02.000 align:start position:0%
 
hallo<00:00:00.500><c> liebe</c><00:00:01.000><c> leute</c>

00:00:02.000 --> 00:00:02.010 align:start position:0%
hallo liebe leute
 

00:00:02.010 --> 00:00:04.000 align:start position:0%
hallo liebe leute
heute

00:00:04.000 --> 00:00:04.010 align:start position:0%
heute
 

00:00:04.010 --> 00:00:06.000 align:start position:0%
heute
ja<00:00:04.500><c> ja</c><00:00:05.000><c> Q&amp;A</c>
'''


class RollingTests(unittest.TestCase):
    def test_every_word_once_with_real_times(self):
        cues = core.parse_subtitles(ROLL); self.assertTrue(core.is_rolling(cues)); out = core.clean_cues(cues, True)
        self.assertEqual([(c.start_ms, c.end_ms, c.text) for c in out], [(0, 2000, 'hallo liebe leute'), (2010, 4000, 'heute'), (4010, 6000, 'ja ja Q&A')])
        self.assertEqual(out[0].word_ms, (0, 500, 1000)); self.assertEqual(out[2].word_ms, (4010, 4500, 5000))
        self.assertIn('hallo liebe leute heute ja ja Q&A', core.render_ai_txt(cues, option=core.CaptionOption('de', 'auto')))

    def test_imported_auto_file_is_cleaned(self):
        d = worker.perform({'kind': 'subtitle', 'name': 'a.vtt', 'raw': ROLL}); self.assertEqual(d['srt'].count('hallo'), 1); self.assertEqual(len(d['cues']), 3)

    def test_manual_repeats_stay(self):
        raw = 'WEBVTT\n\n' + ''.join(f'00:00:0{i}.000 --> 00:00:0{i+1}.000\nla la la\n\n' for i in range(4))
        cues = core.parse_subtitles(raw); self.assertFalse(core.is_rolling(cues)); self.assertEqual(core.clean_cues(cues, False), cues)

    def test_srt_plain_ampersand_and_protected_markup(self):
        self.assertIn('\nQ&A &amp;amp; &lt;b>\n', core.make_srt([core.Cue(0, 1, 'Q&A &amp; <b>')]))


class DirectFetchTests(unittest.TestCase):
    META = {'automatic_captions': {'de-orig': [{'ext': 'json3', 'url': 'https://www.youtube.com/a'}, {'ext': 'vtt', 'url': 'https://www.youtube.com/api/timedtext?x=1'}], 'xx': [{'ext': 'vtt', 'url': 'https://evil.example/x'}]}}

    def info(self): return core.VideoInfo('abcdefghijk', 'T', (core.CaptionOption('de-orig', 'auto'),), '', core._caption_urls(self.META))

    def ydl(self, result):
        class Y:
            calls = []
            def __init__(s, p): pass
            def __enter__(s): return s
            def __exit__(s, *a): return False
            def urlopen(s, u):
                Y.calls.append(u)
                if isinstance(result, Exception): raise result
                return SimpleNamespace(read=lambda n: result)
            def download(s, u): Y.calls.append('full'); return 1
        return Y

    def test_only_youtube_addresses(self): self.assertEqual(list(self.info().urls), [('de-orig', 'auto')])

    def test_one_request_and_fallbacks(self):
        i = self.info()
        for result, calls in ((ROLL.encode(), 1), (b'<html>', 2), (OSError('reset'), 2), (OSError('HTTP Error 429'), 1)):
            Y = self.ydl(result); Y.calls = []
            with patch.object(core, 'load_ytdlp', return_value=Y):
                if result == ROLL.encode(): self.assertEqual(len(core.fetch_subtitles(i, i.captions[0])), 5)
                else:
                    with self.assertRaises(core.TranscriptError): core.fetch_subtitles(i, i.captions[0])
            self.assertEqual(len(Y.calls), calls, result)


class SpeechTests(unittest.TestCase):
    def test_word_starts_follow_text(self):
        w = lambda t, s: SimpleNamespace(word=t, start=s)
        s = SimpleNamespace(start=0, end=2, text=' Grüß Gott , Wien.', words=[w(' Grüß', 0), w(' Gott', .5), w(' ,', .8), w(' Wien', 1), w('.', 1.5)])
        from local_asr import _cues_from_segments
        self.assertEqual(_cues_from_segments([speech_setup.segment_dict(s)])[0].word_ms, (0, 500, 800, 1000))

    def test_models_are_pinned(self):
        for m in speech_setup.MODELS.values(): self.assertRegex(m.rev, r'^[0-9a-f]{40}$'); self.assertRegex(m.sha256, r'^[0-9a-f]{64}$')

    def test_setup_text_shows_chosen_size(self):
        from ui_preferences import catalog
        row = next(v for k, v in catalog().items() if '148 MB' in k)
        for lang, text in row.items():
            t = speech_setup.sized(text, speech_setup.MODELS['turbo']); self.assertTrue('1622' in t or '۱۶۲۲' in t, lang); self.assertTrue('5' in t or '۵' in t, lang)

    def test_unknown_model_rejected(self):
        with self.assertRaises(speech_setup.AsrError): speech_setup.transcribe_selected('x', model_name='../x')


class SettingsTests(unittest.TestCase):
    def test_whitelist(self):
        with tempfile.TemporaryDirectory() as d, patch.dict(os.environ, {'XDG_CONFIG_HOME': d, 'LOCALAPPDATA': d}):
            ui_preferences.save_setting('theme', 'dark'); ui_preferences.save_setting('caption_preset', 'shorts')
            self.assertEqual(ui_preferences.read_settings(), {'theme': 'dark', 'caption_preset': 'shorts'})
            for bad in (('theme', 'x'), ('path', 'dark'), ('theme', 1)):
                with self.assertRaises(ValueError): ui_preferences.save_setting(*bad)


class UpdateTests(unittest.TestCase):
    def setUp(self):
        t = tempfile.TemporaryDirectory(); self.addCleanup(t.cleanup); self.root = Path(t.name) / 'YouTubeComponent'
        p = patch.object(component_update, 'root', return_value=self.root); p.start(); self.addCleanup(p.stop)

    def put(self, version, folder='v-0123456789ab'):
        (self.root / folder / 'yt_dlp').mkdir(parents=True); (self.root / folder / 'yt_dlp' / '__init__.py').write_text('')
        (self.root / 'current.json').write_text(json.dumps({'folder': folder, 'version': version}))

    def test_only_newer_and_complete_updates(self):
        with patch.object(component_update, 'bundled_version', return_value='2026.12.12'):
            self.assertIsNone(component_update.installed_update()); self.put('2026.12.9'); self.assertIsNone(component_update.installed_update())
            self.put('2027.1.3', 'v-aaaaaaaaaaaa'); self.assertEqual(component_update.active_version(), '2027.1.3')
            (self.root / 'v-aaaaaaaaaaaa' / 'yt_dlp' / '__init__.py').unlink(); self.assertEqual(component_update.active_version(), '2026.12.12')

    def test_path_escape_and_failed_install(self):
        self.root.mkdir(); (self.root / 'current.json').write_text('{"folder":"../..","version":"9999.1"}'); self.assertIsNone(component_update.installed_update())
        with patch.object(component_update, '_pip', return_value=SimpleNamespace(returncode=1, stderr=b'offline')):
            d = component_update.update(); self.assertIn('bisherige Version bleibt aktiv', d['error']); self.assertEqual(list(self.root.glob('v-*')), [])
