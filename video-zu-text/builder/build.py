"""Assemble the offline bundle from verified packages and compile the installer (Linux or Windows with NSIS 3).

Usage: python builder/build.py --python python.3.14.11.nupkg --wheels DIR --out DIR
"""
import argparse, hashlib, json, os, re, shutil, subprocess, sys, zipfile
from pathlib import Path
ROOT = Path(__file__).resolve().parent.parent
PYTHON_SHA256 = '8a4fa1ea5416120d30b6488ac4757cd0ccca3f132e3b7da22d696ccad30090ae'  # matches the SHA-512 published by nuget.org
APP = ['modern_app.py', 'worker.py', 'agent.py', 'transcript_core.py', 'local_asr.py', 'local_translate.py', 'local_documents.py', 'speech_setup.py', 'component_update.py', 'native_dialogs.py', 'shortcuts.py', 'ui_preferences.py',
       'index.html', 'ui.js', 'i18n.js', 'creator.js', 'creator_ui.js', 'style.css', 'locales.json', 'transcriptflow.ico', 'graetzl-logo.svg', 'graetzl-logo-print.svg', 'graetzl-signet.svg', 'README.md', 'LICENSE', 'THIRD_PARTY_NOTICES.md']
sha = lambda p: hashlib.sha256(Path(p).read_bytes()).hexdigest()
a = argparse.ArgumentParser(); a.add_argument('--python', required=True); a.add_argument('--wheels', required=True); a.add_argument('--out', required=True); a = a.parse_args()
version = re.search(r"^VERSION='([^']+)'", (ROOT/'app/modern_app.py').read_text(), re.M).group(1)
out = Path(a.out).resolve(); stage = out/'stage'; shutil.rmtree(stage, ignore_errors=True); stage.mkdir(parents=True)
assert sha(a.python) == PYTHON_SHA256, 'Python package checksum'
runtime = stage/'runtime'
with zipfile.ZipFile(a.python) as z:
    for n in z.namelist():
        parts = n.split('/')
        if parts[0] != 'tools' or n.endswith('/') or '..' in parts or parts[1] in ('include', 'libs'):
            continue
        if n.startswith(('tools/Lib/idlelib', 'tools/Lib/turtledemo')):
            continue
        t = runtime/Path(*parts[1:]); t.parent.mkdir(parents=True, exist_ok=True); t.write_bytes(z.read(n))
components = [{'name': 'python', 'version': '3.14.11', 'file': Path(a.python).name, 'sha256': PYTHON_SHA256, 'source': 'nuget.org'}]
site = runtime/'Lib/site-packages'
for w in sorted(Path(a.wheels).glob('*.whl')):
    name, ver = w.name.split('-')[:2]
    components.append({'name': name, 'version': ver, 'file': w.name, 'sha256': sha(w), 'source': 'pypi.org'})
    with zipfile.ZipFile(w) as z:
        for n in z.namelist():
            if n.endswith('/') or '..' in n.split('/') or n.startswith('/'):
                continue
            m = re.fullmatch(r'[^/]+\.data/(?:scripts|data)/(?:.*/)?deno\.exe', n)
            if name == 'deno' and (m or n.endswith('/deno.exe')):
                (stage/'deno.exe').write_bytes(z.read(n)); continue
            if name == 'deno' and '.dist-info/' not in n:
                continue
            if '.data/' in n:
                continue  # manual pages and shell completions
            t = site/n; t.parent.mkdir(parents=True, exist_ok=True); t.write_bytes(z.read(n))
assert (stage/'deno.exe').is_file()
for n in APP:
    shutil.copyfile(ROOT/'app'/n, stage/n)
(stage/'COMPONENTS.json').write_text(json.dumps({'transcriptflow': version, 'components': components}, indent=1), encoding='utf-8')
for p in stage.rglob('*'):
    os.utime(p, (1766448000, 1766448000))
exe = out/f'TranscriptFlow-Setup-{version}-x64.exe'
v4 = re.match(r'\d+\.\d+\.\d+', version).group(0) + '.0'
subprocess.run(['makensis', '-V2', '-WX', '-INPUTCHARSET', 'UTF8', f'-DVERSION={version}', f'-DVERSION4={v4}', f'-DSTAGE={stage}', f'-DART={ROOT/"builder/art"}', f'-DOUT={exe}', str(ROOT/'builder/setup.nsi')], check=True, env={**os.environ, 'SOURCE_DATE_EPOCH': '1766448000'})
print(exe.name, exe.stat().st_size, sha(exe)); print('installed MB', sum(p.stat().st_size for p in stage.rglob('*') if p.is_file())//1048576)
