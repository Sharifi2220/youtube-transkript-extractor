import tempfile
import unittest
from pathlib import Path
from transcript_core import (Cue, CaptionOption, make_srt, make_vtt, parse_subtitles,
                             load_subtitle_file_with_encoding, render_ai_txt, TranscriptError, list_caption_options)
from windows_context_menu import shortcut_action

SAMPLES = {
    'de':'Grüße aus Wien', 'en':'Hello world', 'fa':'سلام دنیا', 'ar':'مرحباً بالعالم',
    'he':'שלום עולם', 'ru':'Привет мир', 'uk':'Привіт світе', 'el':'Γεια σου κόσμε',
    'zh':'你好世界', 'ja':'こんにちは世界', 'ko':'안녕하세요 세계', 'hi':'नमस्ते दुनिया',
    'bn':'হ্যালো বিশ্ব', 'ur':'سلام دنیا', 'es':'¡Hola mundo!', 'fr':'Bonjour à tous',
    'it':'Ciao mondo', 'pt':'Olá mundo', 'tr':'Merhaba dünya', 'th':'สวัสดีโลก',
    'vi':'Xin chào thế giới', 'id':'Halo dunia', 'pl':'Cześć świecie', 'ta':'வணக்கம் உலகம்',
    'te':'హలో ప్రపంచం', 'sw':'Habari dunia', 'nl':'Hallo wereld', 'emoji':'🙂 𐐷 & <C>'}

class MultilingualTests(unittest.TestCase):
    def test_roundtrip(self):
        for lang,text in SAMPLES.items():
            with self.subTest(lang=lang):
                cues=[Cue(0,1234,text),Cue(60000,61234,text)]
                self.assertEqual(parse_subtitles(make_srt(cues)),cues)
                self.assertEqual(parse_subtitles(make_vtt(cues)),cues)
                self.assertEqual(render_ai_txt(cues).count(text),2)

    def test_legacy_encodings(self):
        for enc,lang in [('cp1256','fa'),('cp1256','ar'),('cp1251','ru'),('cp1253','el'),('cp1254','tr'),('cp1255','he'),('gb18030','zh'),('big5','zh'),('shift_jis','ja'),('cp949','ko'),('cp874','th'),('utf-32','hi'),('utf-16','bn'),('utf-8','ta')]:
            # Some legacy charsets lack certain marks or simplified ideographs.
            text={'ar':'مرحبا بالعالم','fa':'سلام دنيا','zh':'你好世界'}.get(lang,SAMPLES[lang])
            with self.subTest(enc=enc,lang=lang), tempfile.TemporaryDirectory() as d:
                p=Path(d)/'sub.srt';p.write_bytes(make_srt([Cue(0,1234,text)]).encode(enc))
                result,_=load_subtitle_file_with_encoding(p,encoding=enc)
                self.assertEqual(result,[Cue(0,1234,text)])

    def test_utf32_autodetect_before_utf16(self):
        with tempfile.TemporaryDirectory() as d:
            p=Path(d)/'sub.srt';p.write_bytes(make_srt([Cue(0,1234,SAMPLES['ja'])]).encode('utf-32'))
            self.assertEqual(load_subtitle_file_with_encoding(p)[0][0].text,SAMPLES['ja'])

    def test_bad_encoding_reports(self):
        with tempfile.TemporaryDirectory() as d:
            p=Path(d)/'sub.srt';p.write_bytes(b'\xff')
            with self.assertRaises(TranscriptError):load_subtitle_file_with_encoding(p,encoding='utf-8')
            with self.assertRaises(TranscriptError):load_subtitle_file_with_encoding(p,encoding='not-real')

    def test_manual_repeated_text_not_removed(self):
        c=[Cue(0,1000,'Hello world'),Cue(500,1500,'Hello world')]
        self.assertEqual(render_ai_txt(c,option=CaptionOption('en','manual')).count('Hello world'),2)

    def test_all_language_tracks_and_invalid_metadata(self):
        languages = {code:[{"ext":"vtt"}] for code in SAMPLES if code != "emoji"}
        languages.update({"zh-Hans":[{"ext":"vtt"}], "../bad":[{"ext":"srt"}], "en*foo":[{"ext":"vtt"}]})
        result=list_caption_options({"subtitles":languages})
        self.assertEqual({x.language for x in result}, (set(SAMPLES)-{"emoji"}) | {"zh-Hans"})

    def test_windows_shortcut_logic(self):
        for k,v in [(65,'a'),(67,'c'),(86,'v'),(88,'x')]:
            self.assertEqual(shortcut_action('Arabic_unknown',k,4,True),v)
        self.assertEqual(shortcut_action('C',67,5,True),'c')
        self.assertIsNone(shortcut_action('c',67,0,True))
        self.assertIsNone(shortcut_action('c',67,0x20004,True))
        self.assertIsNone(shortcut_action('c',67,0xC,True))
        self.assertIsNone(shortcut_action('Arabic_unknown',67,4,False))
