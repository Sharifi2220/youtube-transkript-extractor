"""Explicit, per-user source installation; never overwrite another version."""
from __future__ import annotations
import os
import shutil
import subprocess
import sys
from pathlib import Path
import venv

VERSION = '0.2.0-dev'
APP = 'TranscriptFlow'
FILES = ('app.py','transcript_core.py','windows_context_menu.py','local_asr.py',
         'requirements.txt','LICENSE','THIRD_PARTY_NOTICES.md','README.md',
         'WINDOWS_SETUP.md','beispiel_OFFLINE_SYNTHETISCH.vtt','theme.py','transcriptflow.ico','transcriptflow.png','transcriptflow.svg')


def install_path(local_app_data):
    return Path(local_app_data) / 'Programs' / APP / VERSION


def copy_payload(source, target):
    # Validate all sources before touching disk. Copy only explicitly listed files.
    if not all((source/f).is_file() for f in FILES):
        raise RuntimeError('Source package incomplete. Extract the entire ZIP.')
    target.mkdir(parents=True, exist_ok=False)
    for name in FILES:
        shutil.copy2(source/name,target/name)


def run(argv, **kwargs):
    return subprocess.run([str(x) for x in argv],check=True,**kwargs)


def create_shortcuts(target):
    # Pass paths in environment variables, never concatenate into executable PS.
    env={**os.environ,'YTX_HOME':str(target),'YTX_SHORTCUT':f'{APP} {VERSION}.lnk'}
    script=r'''
$ErrorActionPreference = 'Stop'
$ws = New-Object -ComObject WScript.Shell
foreach ($dest in @([Environment]::GetFolderPath('DesktopDirectory'), [Environment]::GetFolderPath('Programs'))) {
  if ([String]::IsNullOrWhiteSpace($dest)) { throw 'Shortcut directory unavailable' }
  $link = Join-Path $dest $env:YTX_SHORTCUT
  if (Test-Path -LiteralPath $link) { Write-Warning "Existing shortcut preserved: $link"; continue }
  $s = $ws.CreateShortcut($link)
  $s.TargetPath = Join-Path $env:YTX_HOME '.venv\Scripts\pythonw.exe'
  $s.Arguments = '"' + (Join-Path $env:YTX_HOME 'app.py') + '"'
  $s.WorkingDirectory = $env:YTX_HOME
  $s.Description = 'TranscriptFlow - Video and audio as text'
  $s.IconLocation = (Join-Path $env:YTX_HOME 'transcriptflow.ico') + ',0'
  $s.Save()
}
'''
    run(['powershell.exe','-NoProfile','-NonInteractive','-Command',script],env=env)


def main():
    if os.name!='nt' or sys.version_info < (3,11):
        print('Windows with Python 3.11+ is required.');return 2
    import tkinter
    source=Path(__file__).resolve().parent
    base=os.environ.get('LOCALAPPDATA')
    if not base: print('LOCALAPPDATA unavailable.');return 2
    target=install_path(base)
    if target.exists():
        print(f'Existing folder preserved: {target}\nUse the existing installation or rename the folder yourself before retrying.');return 2
    print(f'Install {APP} {VERSION} in {target}\nInternet is needed for pinned yt-dlp dependencies. No administrator access needed.')
    if input('Continue? [y/N]: ').strip().lower() not in ('y','yes','j','ja'):
        print('Cancelled.');return 0
    try:
        copy_payload(source,target)
        venv.EnvBuilder(with_pip=True).create(target/'.venv')
        python=target/'.venv'/'Scripts'/'python.exe'
        run([python,'-m','pip','install','--disable-pip-version-check','-r',target/'requirements.txt'])
        run([python,'-m','pip','check'])
        run([python,'-c','import tkinter, yt_dlp; r=tkinter.Tk(); r.withdraw(); r.destroy()'])
        if (source/'deno.exe').is_file():
            print('Optional Deno executable found in source folder; it is NOT automatically copied or executed.')
        if not shutil.which('deno'):
            print('Deno not on PATH. YouTube subtitle access may need it.')
            if shutil.which('winget') and input('Install Deno via Windows Package Manager? [y/N]: ').strip().lower() in ('y','yes','j','ja'):
                try:
                    run(['winget','install','--id','DenoLand.Deno','--exact','--scope','user','--source','winget','--interactive'])
                    print('Deno installation returned success. Sign out/in or restart the launcher if PATH is not refreshed.')
                except subprocess.CalledProcessError:
                    print('Optional Deno installation failed. See WINDOWS_SETUP.md; local subtitle functions remain available.')
            else:
                print('See WINDOWS_SETUP.md to install Deno later.')
        create_shortcuts(target)
        (target/'INSTALL_OK.txt').write_text(VERSION+'\n',encoding='utf-8')
        print('Installed. Desktop and Start Menu shortcuts created. No previous version changed.')
        return 0
    except (OSError,RuntimeError,subprocess.CalledProcessError) as exc:
        print(f'Setup failed: {exc}\nPartial installation (if any) remains at {target}. Previous versions are untouched.')
        return 1


if __name__=='__main__': raise SystemExit(main())
