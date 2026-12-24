"""Offline subtitle parsing and conservative yt-dlp subtitle-only adapter.

Only an explicit user click may trigger network access. Never downloads audio/video.
"""
from __future__ import annotations

from dataclasses import dataclass, field, replace
from html import unescape, escape
from pathlib import Path
import re
import codecs
import sys
import os
import shutil
from tempfile import TemporaryDirectory
from urllib.parse import parse_qs, urlsplit

VIDEO_ID = re.compile(r"^[A-Za-z0-9_-]{11}$")
LANGUAGE_CODE = re.compile(r"[A-Za-z0-9][A-Za-z0-9._-]{0,63}")
TIME = r"(?:\d{1,}:)?\d{2}:\d{2}[.,]\d{3}"
CUE_TIME = re.compile(rf"^\s*({TIME})\s+-->\s+({TIME})(?:\s+.*)?$")
INLINE_SPLIT = re.compile(r"<((?:\d{1,}:)?\d{2}:\d{2}\.\d{3})>")
INLINE_TIME = re.compile(r"<(?:\d{1,}:)?\d{2}:\d{2}\.\d{3}>")
# Strip VTT/SRT formatting tags, but do not destroy literal terms like <C>.
CAPTION_TAG = re.compile(r"</?(?:c(?:\.[^>]*)?|v(?:\s[^>]*)?|lang(?:\s[^>]*)?|ruby|rt|b|i|u|font(?:\s[^>]*)?)>")
SPACE = re.compile(r"\s+")


class TranscriptError(Exception):
    """An actionable error presented to the user."""


@dataclass(frozen=True)
class CaptionOption:
    language: str
    kind: str  # 'manual' or 'auto'
    translated: bool = False

    @property
    def label(self) -> str:
        base = f"{self.language} – {'Manuell' if self.kind == 'manual' else 'Automatisch'}"
        if self.translated:
            return base + " (maschinell übersetzt)"
        if self.language.lower().endswith("-orig"):
            return base + " (Original)"
        return base


@dataclass(frozen=True)
class VideoInfo:
    video_id: str
    title: str
    captions: tuple[CaptionOption, ...]
    warning: str = ""
    # Direct caption addresses from the same extraction: one page request instead of two.
    urls: dict = field(default_factory=dict, compare=False, repr=False, hash=False)


@dataclass(frozen=True)
class Cue:
    start_ms: int
    end_ms: int
    text: str
    # Real per-word start times (ms) where the source provides them; never invented.
    word_ms: tuple = field(default=(), compare=False, repr=False)


def normalize_youtube_url(source: str) -> str:
    raw = source.strip()
    if not raw or len(raw) > 2048 or any(c in raw for c in "\r\n\t\\"):
        raise TranscriptError("Bitte einen gültigen YouTube-Videolink einfügen.")
    if not re.match(r"^https?://", raw, re.I):
        raw = "https://" + raw
    try:
        parsed = urlsplit(raw)
        hostname = (parsed.hostname or "").lower().rstrip(".")
        if parsed.scheme not in ("http", "https") or parsed.username or parsed.password or parsed.port not in (None, 80, 443):
            raise ValueError()
    except (ValueError, TypeError):
        raise TranscriptError("Ungültiger YouTube-Link.") from None
    if hostname not in {"youtube.com", "www.youtube.com", "m.youtube.com", "youtu.be", "www.youtu.be", "youtube-nocookie.com", "www.youtube-nocookie.com"}:
        raise TranscriptError("Nur direkte YouTube-Videolinks sind erlaubt.")
    path = parsed.path.rstrip("/")
    if hostname in {"youtu.be", "www.youtu.be"}:
        parts = path.split("/")
        vid = parts[1] if len(parts) == 2 and parts[0] == "" else ""
    elif path == "/watch":
        vids = parse_qs(parsed.query, keep_blank_values=True).get("v", [])
        vid = vids[0] if len(vids) == 1 else ""
    else:
        parts = path.split("/")
        vid = parts[2] if len(parts) == 3 and parts[1] in {"shorts", "live", "embed"} else ""
    if not VIDEO_ID.fullmatch(vid):
        raise TranscriptError("Der Link muss ein einzelnes YouTube-Video enthalten.")
    return f"https://www.youtube.com/watch?v={vid}"


def _supported(formats: list) -> bool:
    return any(isinstance(f, dict) and f.get("ext") in {"vtt", "srt"} for f in formats)


def _is_translation(language: str, formats: list, kind: str) -> bool:
    if kind != "auto" or language.lower().endswith("-orig"):
        return False
    # yt-dlp advertises translated YouTube auto captions with tlang= in their URL.
    return any(isinstance(f, dict) and "tlang=" in str(f.get("url", "")).lower() for f in formats)


def list_caption_options(metadata: dict) -> tuple[CaptionOption, ...]:
    found: list[CaptionOption] = []
    for key, kind in (("subtitles", "manual"), ("automatic_captions", "auto")):
        for language, formats in (metadata.get(key) or {}).items():
            if not isinstance(language, str) or not LANGUAGE_CODE.fullmatch(language) or "live_chat" in language or not isinstance(formats, list):
                continue
            if _supported(formats):
                found.append(CaptionOption(language, kind, _is_translation(language, formats, kind)))

    def priority(c: CaptionOption):
        language = c.language.lower()
        original = language.endswith("-orig")
        # Original is preferred, before human/manual native tracks and unverified auto.
        group = 0 if original else (2 if c.translated else 1)
        preference = 0 if language in ("de", "de-orig") else (1 if language.startswith("de-") else (2 if language in ("en", "en-orig") else (3 if language.startswith("en-") else 4)))
        return group, preference, 0 if c.kind == "manual" else 1, language
    return tuple(sorted(found, key=priority))


def _caption_urls(metadata: dict) -> dict:
    out = {}
    for key, kind in (("subtitles", "manual"), ("automatic_captions", "auto")):
        for language, formats in (metadata.get(key) or {}).items():
            for f in formats if isinstance(formats, list) else ():
                url = f.get("url") if isinstance(f, dict) and f.get("ext") == "vtt" else None
                host = (urlsplit(url).hostname or "") if isinstance(url, str) and url.startswith("https://") else ""
                if host == "youtube.com" or host.endswith(".youtube.com"):
                    out[(language, kind)] = url
    return out


def _fetch_direct(url: str) -> list[Cue] | None:
    """Read one caption file. None means: use the complete yt-dlp download path instead."""
    YoutubeDL = load_ytdlp()
    try:
        with YoutubeDL({**_ydl_params(), "logger": _Warnings()}) as ydl:
            data = ydl.urlopen(url).read(8 * 1024 * 1024 + 1)
    except Exception as exc:
        if re.search(r"\b429\b|Too Many Requests", str(exc)):
            # A second attempt would only prolong the limit.
            raise TranscriptError(f"Untertitel konnten nicht geladen werden: {str(exc)[:220]}") from exc
        return None
    if len(data) > 8 * 1024 * 1024:
        raise TranscriptError("Die Untertiteldatei ist zu groß (maximal 8 MB).")
    try:
        text = data.decode("utf-8-sig")
        return parse_subtitles(text) if text.lstrip().startswith("WEBVTT") else None
    except (UnicodeError, TranscriptError):
        return None


def deno_candidates(runtime_dir=None, env=None, windows=None):
    """Find standard install locations even when the inherited PATH is stale."""
    env = os.environ if env is None else env
    windows = os.name == 'nt' if windows is None else windows
    root = Path(runtime_dir or Path(__file__).resolve().parent)
    exe = 'deno.exe' if windows else 'deno'
    candidates = [root / exe]
    path = shutil.which(exe)
    if path:
        candidates.append(Path(path))
    if windows:
        base = env.get('LOCALAPPDATA')
        if base:
            winget = Path(base) / 'Microsoft' / 'WinGet'
            candidates += [winget/'Links'/exe, Path(base)/'Programs'/'Deno'/exe]
            candidates += sorted((winget/'Packages').glob('DenoLand.Deno_*/*deno.exe'))
            candidates += sorted((winget/'Packages').glob('DenoLand.Deno_*/*/deno.exe'))
        for key in ('ProgramFiles','ProgramFiles(x86)'):
            if env.get(key):
                d = Path(env[key]); candidates += [d/'Deno'/exe,d/'WinGet'/'Links'/exe]
                candidates += sorted((d/'WinGet'/'Packages').glob('DenoLand.Deno_*/*deno.exe'))
        if env.get('USERPROFILE'):
            candidates.append(Path(env['USERPROFILE'])/'.deno'/'bin'/exe)
        if env.get('DENO_INSTALL'):
            candidates.append(Path(env['DENO_INSTALL'])/'bin'/exe)
        # WinGet may have updated the persistent PATH but not this process.
        try:
            import winreg
            for hive, key in ((winreg.HKEY_CURRENT_USER,'Environment'),(winreg.HKEY_LOCAL_MACHINE,r'SYSTEM\CurrentControlSet\Control\Session Manager\Environment')):
                try:
                    with winreg.OpenKey(hive,key) as k:
                        value=winreg.QueryValueEx(k,'Path')[0]
                    candidates += [Path(os.path.expandvars(d.strip('" ')))/exe for d in value.split(';') if d.strip('" ')]
                except OSError: pass
        except ImportError: pass
    return list(dict.fromkeys(candidates))


def deno_version(candidate):
    import subprocess
    try:
        result=subprocess.run([str(candidate),'--version'],capture_output=True,text=True,errors='replace',timeout=5,check=True,creationflags=getattr(subprocess,'CREATE_NO_WINDOW',0))
        match=re.search(r'^deno (\d+)\.(\d+)\.(\d+)',result.stdout,re.M)
        return tuple(map(int,match.groups())) if match else None
    except (OSError,subprocess.SubprocessError): return None


def find_deno():
    for candidate in deno_candidates():
        if candidate.is_file():
            version=deno_version(candidate)
            if version and version >= (2,3,0): return candidate
    return None


def _ydl_params() -> dict:
    params = {"skip_download": True, "noplaylist": True, "quiet": True, "no_warnings": False,
              "cachedir": False, "ignoreerrors": False, "ignore_no_formats_error": True,
              "remote_components": [], "socket_timeout": 20, "retries": 0, "extractor_retries": 0, "sleep_interval_requests": 1, "sleep_interval_subtitles": 2}
    deno = find_deno()
    if deno:
        params["js_runtimes"] = {"deno": {"path": str(deno)}}
    return params


def load_ytdlp():
    """Import yt-dlp, preferring a user-installed update over the bundled copy."""
    try:
        from component_update import activate
        activate()
    except Exception:
        pass  # A damaged update must never disable the bundled version.
    from yt_dlp import YoutubeDL
    return YoutubeDL


class _Warnings:
    def __init__(self): self.values: list[str] = []
    def debug(self, msg): pass
    def warning(self, msg): self.values.append(str(msg))
    def error(self, msg): self.values.append(str(msg))


def get_video_info(url: str) -> VideoInfo:
    normalized = normalize_youtube_url(url)
    try:
        YoutubeDL = load_ytdlp()
    except ImportError as exc:
        raise TranscriptError('yt-dlp fehlt. Bitte TranscriptFlow neu installieren.') from exc
    logger = _Warnings()
    try:
        with YoutubeDL({**_ydl_params(), "logger": logger}) as ydl:
            info = ydl.extract_info(normalized, download=False)
    except Exception as exc:
        raise TranscriptError(f"YouTube-Metadaten konnten nicht abgerufen werden: {str(exc)[:220]}") from exc
    if not isinstance(info, dict) or not VIDEO_ID.fullmatch(str(info.get("id", ""))):
        raise TranscriptError("Keine gültigen Video-Metadaten erhalten.")
    if str(info["id"]) != parse_qs(urlsplit(normalized).query)["v"][0]:
        raise TranscriptError("YouTube leitete auf ein anderes Video um; Abruf abgebrochen.")
    warning = "Deno/JavaScript-Laufzeit prüfen." if any("javascript" in s.lower() or "runtime" in s.lower() for s in logger.values) else ""
    return VideoInfo(str(info["id"]), str(info.get("title") or "Unbenanntes Video"), list_caption_options(info), warning, _caption_urls(info))


def _milliseconds(value: str) -> int:
    parts = value.replace(",", ".").split(":")
    try:
        if len(parts) == 3:
            hours, minutes, seconds = parts
        elif len(parts) == 2:
            hours, minutes, seconds = "0", *parts
        else:
            raise ValueError()
        sec, milli = seconds.split(".")
        if int(minutes) > 59 or int(sec) > 59:
            raise ValueError()
        return (int(hours) * 3600 + int(minutes) * 60 + int(sec)) * 1000 + int(milli)
    except ValueError:
        raise TranscriptError("Ungültiger Zeitstempel in den Untertiteln.") from None


def _line_word_times(line: str, start: int) -> list:
    """YouTube auto-VTT marks every word after the first with an inline time tag."""
    parts = INLINE_SPLIT.split(line)
    if len(parts) < 3:
        return []
    out = []
    moment = start
    for i, part in enumerate(parts):
        if i % 2:
            moment = _milliseconds(part)
            continue
        for word in SPACE.sub(" ", unescape(CAPTION_TAG.sub("", part))).split():
            out.append(moment)
    return out


def parse_subtitles(raw: str) -> list[Cue]:
    lines = raw.lstrip("\ufeff").replace("\r\n", "\n").replace("\r", "\n").split("\n")
    cues: list[Cue] = []
    i = 0
    while i < len(lines):
        if lines[i].strip() in {"STYLE", "REGION"} or re.match(r"^NOTE(?:\s|$)", lines[i].strip()):
            i += 1
            while i < len(lines) and lines[i].strip(): i += 1
            continue
        matched = CUE_TIME.match(lines[i])
        if not matched:
            i += 1
            continue
        start, end = _milliseconds(matched.group(1)), _milliseconds(matched.group(2))
        i += 1
        content: list[str] = []
        moments: list = []
        while i < len(lines) and not CUE_TIME.match(lines[i]):
            # Some YouTube auto-VTT cues include an empty first payload line.
            if not lines[i].strip():
                if not content and i + 1 < len(lines) and lines[i + 1].strip() and not CUE_TIME.match(lines[i + 1]) and not (i + 2 < len(lines) and CUE_TIME.match(lines[i + 2])):
                    i += 1
                    continue
                break
            # SRT permits missing blank separators. Do not append the next cue index.
            if lines[i].strip().isdigit() and i + 1 < len(lines) and CUE_TIME.match(lines[i + 1]):
                break
            timed = _line_word_times(lines[i], start)
            line = INLINE_TIME.sub("", lines[i])
            line = CAPTION_TAG.sub("", line)
            line = SPACE.sub(" ", unescape(line)).strip()
            if line:
                content.append(line)
                count = len(line.split())
                moments += timed if len(timed) == count else [None] * count
            i += 1
        text = "\n".join(content).strip()
        if text:
            if end < start:
                raise TranscriptError("Untertiteldatei enthält einen rückwärts laufenden Zeitcode.")
            # A zero-duration cue contains words. Retain it with a minimal 1 ms range.
            cues.append(Cue(start, max(start + 1, end), text, tuple(moments) if any(m is not None for m in moments) else ()))
    if not cues:
        raise TranscriptError("Keine auswertbaren Zeitstempel in der Untertiteldatei gefunden (VTT/SRT benötigt).")
    return cues


def clean_cues(cues: list[Cue], rolling: bool) -> list[Cue]:
    """Cues for editing and SRT/VTT export.

    YouTube auto captions repeat every line two or three times (rolling display). The
    raw cues are unusable as a subtitle file; keep each spoken word exactly once.
    Manual captions, ASR and local imports are returned unchanged.
    """
    if not rolling:
        return list(cues)
    out: list[Cue] = []
    emitted: list[str] = []
    previous: Cue | None = None
    for cue in cues:
        words = cue.text.split()
        times = list(cue.word_ms) if len(cue.word_ms) == len(words) else [None] * len(words)
        if previous is not None and words:
            gap = cue.start_ms - previous.end_ms
            if -1500 <= gap <= 250:
                overlap = 0
                for n in range(min(len(emitted), len(words), 100), 0, -1):
                    # A single equal word is only trusted as a repeat for complete or continued rolling lines.
                    if emitted[-n:] == words[:n] and (n > 1 or cue.end_ms - cue.start_ms <= 150 or "\n" in cue.text):
                        overlap = n
                        break
                if overlap and (overlap < len(words) or gap < 0 or cue.end_ms - cue.start_ms <= 150):
                    words, times = words[overlap:], times[overlap:]
        if words:
            begin = next((t for t in times[:1] if t is not None), cue.start_ms)
            begin = max(begin, cue.start_ms)
            real = tuple(begin if i == 0 else t for i, t in enumerate(times))
            out.append(Cue(begin, max(begin + 1, cue.end_ms), " ".join(words), real if all(t is not None for t in real) else ()))
            emitted.extend(words)
        previous = cue
    # Visible until the next line starts; no overlaps, as subtitle editors expect.
    return [replace(c, end_ms=max(c.start_ms + 1, min(c.end_ms, out[i + 1].start_ms))) if i + 1 < len(out) else c for i, c in enumerate(out)]


def is_rolling(cues: list[Cue]) -> bool:
    """Imported files: recognise YouTube auto-VTT by its inline word times plus repeats."""
    if sum(bool(c.word_ms) for c in cues) < max(1, len(cues) // 5):
        return False
    repeats = sum(b.text.split("\n")[0] == a.text.split("\n")[-1] for a, b in zip(cues, cues[1:]))
    return repeats >= max(1, len(cues) // 4)


def cue_payload(cues: list[Cue]) -> list[list]:
    """Compact JSON form for the interface: [start, end, text, word starts or 0]."""
    return [[c.start_ms, c.end_ms, c.text, list(c.word_ms) if len(c.word_ms) == len(c.text.split()) else 0] for c in cues]


def plain_text(cues: list[Cue]) -> str:
    return " ".join(c.text.replace("\n", " ") for c in clean_cues(cues, is_rolling(cues))) + "\n" if cues else ""


LOCAL_ENCODINGS = ("utf-8", "utf-16", "utf-16-le", "utf-16-be", "utf-32", "cp1252", "cp1256", "cp1251", "cp1253", "cp1254", "cp1255", "cp1258", "cp874", "gb18030", "big5", "shift_jis", "cp949", "iso8859-15")

def _read_subtitle(path: Path, encoding: str = "auto") -> tuple[str, str]:
    if path.stat().st_size > 8 * 1024 * 1024:
        raise TranscriptError("Untertiteldatei zu groß (maximal 8 MB).")
    data = path.read_bytes()
    if encoding != "auto":
        if encoding not in LOCAL_ENCODINGS:
            raise TranscriptError("Nicht unterstützte Zeichencodierung.")
        try: return data.decode(encoding).lstrip("\ufeff"), encoding
        except UnicodeError as exc: raise TranscriptError("Datei passt nicht zur gewählten Zeichencodierung.") from exc
    if data.startswith((codecs.BOM_UTF32_LE, codecs.BOM_UTF32_BE)):
        try: return data.decode("utf-32"), "UTF-32"
        except UnicodeError as exc: raise TranscriptError("Ungültige UTF-32-Datei.") from exc
    if data.startswith((b"\xff\xfe", b"\xfe\xff")):
        try: return data.decode("utf-16"), "UTF-16"
        except UnicodeError as exc: raise TranscriptError("Ungültige UTF-16-Untertiteldatei.") from exc
    try: return data.decode("utf-8-sig"), "UTF-8"
    except UnicodeError:
        # Only for explicit user-selected local files; never silently reinterpret online bytes.
        try: return data.decode("cp1252"), "Windows-1252 (Fallback; bitte prüfen oder Encoding wählen)"
        except UnicodeError as exc: raise TranscriptError("Zeichencodierung bitte manuell wählen.") from exc


def load_subtitle_file_with_encoding(path: str | Path, *, encoding: str = "auto") -> tuple[list[Cue], str]:
    target = Path(path)
    if target.suffix.lower() not in {".srt", ".vtt"}:
        raise TranscriptError("Bitte eine SRT- oder VTT-Datei wählen.")
    try:
        raw, encoding = _read_subtitle(target, encoding)
    except OSError as exc:
        raise TranscriptError(f"Datei kann nicht gelesen werden: {exc}") from exc
    return parse_subtitles(raw), encoding


def load_subtitle_file(path: str | Path) -> list[Cue]:
    return load_subtitle_file_with_encoding(path)[0]


def _time(ms: int, comma: bool = False) -> str:
    hh, rem = divmod(ms, 3600000)
    mm, rem = divmod(rem, 60000)
    ss, msec = divmod(rem, 1000)
    return f"{hh:02}:{mm:02}:{ss:02}{',' if comma else '.'}{msec:03}"


def _srt_text(text: str) -> str:
    """SRT knows no HTML entities: "Q&A" stays "Q&A". Only text that would be read as markup is protected."""
    text = re.sub(r"&(?=(?:[A-Za-z][A-Za-z0-9]*|#\d+|#x[0-9A-Fa-f]+);)", "&amp;", text)
    return re.sub(r"<(?=/?(?:c|v|lang|ruby|rt|b|i|u|font)\b[^>]*>)", "&lt;", text)


def make_srt(cues: list[Cue]) -> str:
    return "\n".join(f"{i}\n{_time(c.start_ms, True)} --> {_time(c.end_ms, True)}\n{_srt_text(c.text)}\n"
                     for i, c in enumerate(cues, 1))


def make_vtt(cues: list[Cue]) -> str:
    return "WEBVTT\n\n" + "\n".join(f"{_time(c.start_ms)} --> {_time(c.end_ms)}\n{escape(c.text, quote=False)}\n" for c in cues)


def render_ai_txt(cues: list[Cue], info: VideoInfo | None = None,
                  option: CaptionOption | None = None, local_name: str = "") -> str:
    """Readable transcript with provenance and minute anchors, not a verbatim speech guarantee."""
    header = ["TRANSKRIPT"]
    if info:
        header += ["Titel: " + SPACE.sub(" ", info.title),
                   "Quelle: https://www.youtube.com/watch?v=" + info.video_id]
    elif local_name:
        header += ["Lokale Untertiteldatei: " + local_name]
    if option:
        header += ["Sprache: " + option.language,
                   "Spurtyp: " + ("automatische Untertitel" if option.kind == "auto" else "manuelle Untertitel") +
                   ("; maschinelle Übersetzung" if option.translated else "")]
    header += ["Hinweis: Untertitel können unvollständig oder fehlerhaft sein; Zeitmarken sind ungefähre Cue-Anfänge."]
    # Never remove repetitions from manual captions or ASR/local imports.
    shown = clean_cues(cues, bool(option and option.kind == "auto"))
    pieces = [(c.start_ms, c.text.replace("\n", " ")) for c in shown]
    blocks: list[str] = []
    current: list[str] = []
    last_bucket: int | None = None
    length = 0
    for start, fragment in pieces:
        bucket = start // 60000
        if bucket != last_bucket:
            if current:
                blocks.append(" ".join(current)); current = []; length = 0
            hh, mm, ss = int(start // 3600000), int((start % 3600000) // 60000), 0
            blocks.append(f"[{hh:02}:{mm:02}:{ss:02}]")
            last_bucket = bucket
        if length + len(fragment) > 700 and current:
            blocks.append(" ".join(current)); current = []; length = 0
        current.append(fragment)
        length += len(fragment) + 1
    if current: blocks.append(" ".join(current))
    return "\n".join(header) + "\n\n" + "\n\n".join(blocks) + "\n"


def fetch_subtitles(video: VideoInfo, option: CaptionOption) -> list[Cue]:
    if option not in video.captions or not LANGUAGE_CODE.fullmatch(option.language) or not VIDEO_ID.fullmatch(video.video_id) or option.kind not in {"manual", "auto"}:
        raise TranscriptError("Untertitelspur ist nicht in der geprüften Videoauswahl.")
    try:
        YoutubeDL = load_ytdlp()
    except ImportError as exc:
        raise TranscriptError('yt-dlp fehlt. Bitte TranscriptFlow neu installieren.') from exc
    url = video.urls.get((option.language, option.kind))
    if url:
        cues = _fetch_direct(url)
        if cues:
            return cues
    with TemporaryDirectory(prefix="transkript_yt_") as directory:
        output = Path(directory)
        params = {**_ydl_params(), "overwrites": True,
                  "writesubtitles": option.kind == "manual", "writeautomaticsub": option.kind == "auto",
                  "subtitleslangs": ["^" + re.escape(option.language) + "$"], "subtitlesformat": "vtt/srt",
                  "outtmpl": str(output / "untertitel.%(ext)s")}
        try:
            with YoutubeDL(params) as ydl:
                rc = ydl.download([f"https://www.youtube.com/watch?v={video.video_id}"])
            if rc not in (None, 0):
                raise TranscriptError("Der Untertitelabruf wurde von YouTube abgewiesen.")
        except TranscriptError:
            raise
        except Exception as exc:
            raise TranscriptError(f"Untertitel konnten nicht geladen werden: {str(exc)[:220]}") from exc
        matches = sorted(p for p in output.iterdir() if p.is_file() and p.suffix.lower() in {".srt", ".vtt"})
        if not matches:
            raise TranscriptError("Keine Untertiteldatei erhalten. Sprache möglicherweise nicht verfügbar oder Zugriff blockiert.")
        selected = next((p for p in matches if p.name == f"untertitel.{option.language}{p.suffix}"), None)
        if selected is None:
            raise TranscriptError("Die gewählte Untertitelsprache wurde nicht als SRT/VTT gespeichert.")
        if selected.stat().st_size > 8 * 1024 * 1024:
            raise TranscriptError("Die Untertiteldatei ist zu groß (maximal 8 MB).")
        try:
            raw = selected.read_text(encoding="utf-8-sig")
        except UnicodeError as exc:
            raise TranscriptError("Ungültige UTF-8-Zeichen in der Online-Untertiteldatei.") from exc
        return parse_subtitles(raw)


def retrieve_best(url: str) -> tuple[VideoInfo, CaptionOption, list[Cue]]:
    info = get_video_info(url)
    if not info.captions:
        raise TranscriptError("Keine zugänglichen SRT/VTT-Untertitel für dieses Video gefunden.")
    # No silent switching to other languages on failed download.
    choice = info.captions[0]
    return info, choice, fetch_subtitles(info, choice)
