"""User-triggered update of the YouTube component (yt-dlp) from the official PyPI index.

YouTube changes often; the bundled copy ages. The update lives in the user's data
folder, is import-tested before use and never modifies the installed program.
"""
from __future__ import annotations
import importlib.metadata, json, os, re, shutil, subprocess, sys, uuid
from pathlib import Path

BASE = Path(__file__).resolve().parent
NAME = re.compile(r'v-[0-9a-f]{12}')


def root():
    if os.name == 'nt' and os.environ.get('LOCALAPPDATA'):
        return Path(os.environ['LOCALAPPDATA']) / 'TranscriptFlow' / 'YouTubeComponent'
    return Path(os.environ.get('XDG_CONFIG_HOME') or (Path.home() / '.config')) / 'TranscriptFlow' / 'YouTubeComponent'


def _key(version):
    return tuple(int(x) for x in re.findall(r'\d+', version or '')[:4])


def _linked(path):
    try:
        st = path.lstat()
        return path.is_symlink() or bool(getattr(st, 'st_file_attributes', 0) & 0x400)
    except FileNotFoundError:
        return False


def bundled_version():
    for dist in importlib.metadata.distributions(name='yt-dlp'):
        if not str(getattr(dist, '_path', '')).startswith(str(root())):
            return dist.version
    return ''


def installed_update():
    """(folder, version) of a complete newer update, else None."""
    base = root()
    try:
        record = json.loads((base / 'current.json').read_text(encoding='utf-8'))
        folder, version = base / record['folder'], record['version']
        if not NAME.fullmatch(record['folder']) or _linked(base) or _linked(folder) or not (folder / 'yt_dlp' / '__init__.py').is_file():
            return None
        return (folder, version) if _key(version) > _key(bundled_version()) else None
    except (OSError, ValueError, KeyError, TypeError):
        return None


def activate():
    found = installed_update()
    if found and str(found[0]) not in sys.path:
        sys.path.insert(0, str(found[0]))


def active_version():
    found = installed_update()
    return found[1] if found else (bundled_version() or 'fehlt')


def _pip(target, *packages):
    flags = getattr(subprocess, 'CREATE_NO_WINDOW', 0)
    return subprocess.run([sys.executable, '-I', '-m', 'pip', '--isolated', 'install', '--disable-pip-version-check', '--no-input',
                           '--index-url', 'https://pypi.org/simple', '--only-binary=:all:', '--no-deps', '--no-compile',
                           '--target', str(target), *packages], capture_output=True, timeout=300, creationflags=flags)


def update():
    base = root()
    before = active_version()
    failed = {'error': 'YouTube-Modul konnte nicht aktualisiert werden. Internetverbindung prüfen; die bisherige Version bleibt aktiv.'}
    if _linked(base):
        return {'error': 'Unsicherer Speicherordner. Keine Änderung durchgeführt.'}
    base.mkdir(parents=True, exist_ok=True)
    folder = base / ('v-' + uuid.uuid4().hex[:12])
    try:
        p = _pip(folder, 'yt-dlp')
        if p.returncode:
            return {**failed, 'detail': p.stderr.decode('utf-8', 'replace')[-800:]}
        dist = next(iter(importlib.metadata.distributions(name='yt-dlp', path=[str(folder)])))
        version = dist.version
        if _key(version) <= _key(before):
            shutil.rmtree(folder, ignore_errors=True)
            return {'ok': True, 'message': 'YouTube-Modul ist bereits aktuell.', 'version': before}
        # yt-dlp pins the matching solver component; install exactly that release.
        pin = next((m.group(1) for r in dist.requires or [] if (m := re.match(r'yt-dlp-ejs\s*\(?==\s*([0-9.]+)', r))), None)
        p = _pip(folder, 'yt-dlp-ejs' + ('==' + pin if pin else ''))
        if p.returncode:
            return {**failed, 'detail': p.stderr.decode('utf-8', 'replace')[-800:]}
        check = subprocess.run([sys.executable, '-I', '-c', 'import sys;sys.path.insert(0,sys.argv[1]);import yt_dlp,yt_dlp_ejs;yt_dlp.YoutubeDL({"quiet":True});print(yt_dlp.__file__)', str(folder)],
                               capture_output=True, timeout=60, creationflags=getattr(subprocess, 'CREATE_NO_WINDOW', 0))
        if check.returncode or folder.name not in check.stdout.decode('utf-8', 'replace'):
            return {**failed, 'detail': check.stderr.decode('utf-8', 'replace')[-800:]}
        tmp = base / 'current.tmp'
        tmp.write_text(json.dumps({'folder': folder.name, 'version': version}), encoding='utf-8')
        os.replace(tmp, base / 'current.json')
        for old in base.iterdir():
            if old.is_dir() and NAME.fullmatch(old.name) and old != folder and not _linked(old):
                shutil.rmtree(old, ignore_errors=True)
        return {'ok': True, 'message': 'YouTube-Modul aktualisiert.', 'version': version}
    except (OSError, StopIteration, subprocess.SubprocessError) as exc:
        return {**failed, 'detail': f'{type(exc).__name__}: {exc}'[:800]}
    finally:
        record = installed_update()
        if folder.exists() and (record is None or record[0] != folder):
            shutil.rmtree(folder, ignore_errors=True)
