"""Per-user installation, verified shortcuts and conservative old-version cleanup."""
from __future__ import annotations
import os
import shutil
import subprocess
import sys
from pathlib import Path
import venv
import re
import uuid
import json
import base64
import traceback
from dataclasses import dataclass

VERSION = '0.4.6-dev'
# Explicit trusted extracted source, required with Python -I.
sys.path.insert(0, str(Path(__file__).resolve().parent))
APP = 'TranscriptFlow'
FILES = ('setup_windows.py','modern_app.py','worker.py','transcript_core.py','local_asr.py','local_translate.py','speech_setup.py','local_documents.py',
         'requirements.txt','LICENSE','THIRD_PARTY_NOTICES.md','README.md','WINDOWS_SETUP.md',
         'beispiel_OFFLINE_SYNTHETISCH.vtt','index.html','ui.js','i18n.js','locales.json','ui_preferences.py','style.css','transcriptflow.ico',
         'graetzl-logo.svg','graetzl-signet.svg','graetzl-logo-print.svg')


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
    kwargs.setdefault("creationflags", getattr(subprocess, "CREATE_NO_WINDOW", 0))
    cmd = [str(x) for x in argv]
    if kwargs.get('capture_output') or 'stdout' in kwargs or 'stderr' in kwargs:
        return subprocess.run(cmd,check=True,**kwargs)
    # Child output needs an explicit pipe for a GUI executable without a console.
    completed = subprocess.run(cmd,check=False,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,encoding='utf-8',errors='replace',**kwargs)
    if completed.stdout: print(completed.stdout,flush=True)
    completed.check_returncode()
    return completed

def progress(n, message):
    print(f"TF_PROGRESS:{n}:{message}", flush=True)


# Only known installation roots and versions created by our previous setup programs.
OLD_FILES = set(FILES) | {'app.py','windows_context_menu.py','theme.py','transcriptflow.png',
    'transcriptflow.svg','INSTALL_OK.txt','GO-SETUP-LICENSE.txt'}


def reparse(path):
    try:
        st=path.lstat()
        return path.is_symlink() or bool(getattr(st,'st_file_attributes',0) & 0x400)
    except FileNotFoundError:
        return False


def recognized_version(path):
    name=path.name
    if path.parent.name == APP:
        m=re.fullmatch(r'(0\.(?:2\.0|3\.[012]|4\.[0123456])-dev)(?:-reinstall-[0-9a-f]{12})?',name)
    elif path.parent.name=='YouTube-Transkript-Extractor':
        m=re.fullmatch(r'(0\.1\.7-dev)',name)
    else:
        return False
    if not m or not path.is_dir() or reparse(path) or reparse(path.parent): return False
    try:
        marker=path/'INSTALL_OK.txt'
        return (not reparse(marker) and marker.read_text(encoding='utf-8').strip()==m.group(1)
                and (path/'requirements.txt').is_file()
                and ((path/'app.py').is_file() or (path/'modern_app.py').is_file()))
    except (OSError,UnicodeError): return False


def old_installations(base, target):
    programs=Path(base)/'Programs'
    if reparse(programs): return []
    found=[]
    for name in (APP,'YouTube-Transkript-Extractor'):
        root=programs/name
        if root.is_dir() and not reparse(root):
            found.extend(p for p in root.iterdir() if p!=target and recognized_version(p))
    return sorted(found)


def fresh_path(base):
    target=install_path(base)
    if target.exists() or reparse(target):
        target=target.with_name(VERSION+'-reinstall-'+uuid.uuid4().hex[:12])
    return target


def remove_old(path):
    """Delete only app-owned files, leave all other files and user data in place."""
    if not recognized_version(path): return False
    # Skip a directory if runtime or app files are reparse points. Never follow them.
    runtime=path/'.venv'
    if reparse(runtime) or any(reparse(path/n) for n in OLD_FILES): return False
    if runtime.exists() and not (runtime/'pyvenv.cfg').is_file(): return False
    try:
        if runtime.is_dir(): shutil.rmtree(runtime)
        cache=path/'__pycache__'
        if cache.is_dir() and not reparse(cache):
            # Only known Python-generated caches, not arbitrary files.
            for f in cache.iterdir():
                if f.is_file() and not reparse(f) and f.suffix=='.pyc' and f.name.split('.')[0]+'.py' in OLD_FILES: f.unlink()
            if not any(cache.iterdir()):cache.rmdir()
        for name in OLD_FILES-{'INSTALL_OK.txt'}:
            f=path/name
            if f.is_file():f.unlink()
        (path/'INSTALL_OK.txt').unlink()
        if not any(path.iterdir()):path.rmdir()
        else:print(f'User files preserved in {path}')
        return True
    except OSError as exc:
        print(f'Old version cleanup incomplete: {path}: {exc}');return False


# Each shell operation is isolated, time-limited, and reports its own outcome.
# EncodedCommand avoids Windows native -Command quoting and UTF-16 issues.
SHORTCUT_SCRIPT = r'''
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
$ws = New-Object -ComObject WScript.Shell
$old = ConvertFrom-Json -InputObject $env:YTX_OLD
$roots = @($env:YTX_HOME)
foreach ($r in $old) { if ($r -is [string] -and $r) { $roots += $r } }
$expectedTarget = Join-Path $env:YTX_HOME '.venv\Scripts\pythonw.exe'
$expectedArgs = '"' + (Join-Path $env:YTX_HOME 'modern_app.py') + '"'
$expectedIcon = Join-Path $env:YTX_HOME 'transcriptflow.ico'
if (!(Test-Path -LiteralPath $expectedTarget -PathType Leaf) -or !(Test-Path -LiteralPath (Join-Path $env:YTX_HOME 'modern_app.py') -PathType Leaf)) { throw 'Startziel fehlt' }
function IsOwned($shortcut) {
  foreach ($installRoot in $roots) {
    if ($shortcut.TargetPath -eq (Join-Path $installRoot '.venv\Scripts\pythonw.exe') -and ($shortcut.Arguments -eq ('"' + (Join-Path $installRoot 'modern_app.py') + '"') -or $shortcut.Arguments -eq ('"' + (Join-Path $installRoot 'app.py') + '"'))) { return $true }
  }
  # Old incomplete versions may leave a broken link; accept only our exact app path and arguments.
  $t = $shortcut.TargetPath
  $appRoot = Split-Path $env:YTX_HOME -Parent
  if ($t -and $t.StartsWith($appRoot + '\',[StringComparison]::OrdinalIgnoreCase)) {
    $relative = $t.Substring($appRoot.Length + 1)
    if ($relative -match '^0\.(?:2\.0|3\.[012]|4\.[0123456])-dev(?:-reinstall-[0-9a-f]{12})?\\\.venv\\Scripts\\pythonw\.exe$') {
      $r = Split-Path (Split-Path (Split-Path $t -Parent) -Parent) -Parent
      if ($shortcut.Arguments -eq ('"' + (Join-Path $r 'modern_app.py') + '"') -or $shortcut.Arguments -eq ('"' + (Join-Path $r 'app.py') + '"')) { return $true }
    }
  }
  return $false
}
function IsExpected($shortcut) {
  # WScript.Shell may normalize the comma/space in IconLocation.
  $icon = $shortcut.IconLocation -replace ',\s*0$',''
  return ($shortcut.TargetPath -eq $expectedTarget -and $shortcut.Arguments -eq $expectedArgs -and $shortcut.WorkingDirectory -eq $env:YTX_HOME -and $icon -eq $expectedIcon)
}
function CreateIn($dest, [bool]$alternate = $false) {
  $link = Join-Path $dest 'TranscriptFlow.lnk'
  $canonical = $true
  if ($alternate) {
    $canonical = $false
    $link = Join-Path $dest ('TranscriptFlow ' + [Guid]::NewGuid().ToString('N') + '.lnk')
  } elseif (Test-Path -LiteralPath $link) {
    try { $owned = IsOwned ($ws.CreateShortcut($link)) } catch { $owned = $false }
    if (!$owned) {
      # An unknown or damaged link is never overwritten.
      $canonical = $false
      $link = Join-Path $dest ('TranscriptFlow ' + (Split-Path $env:YTX_HOME -Leaf) + '.lnk')
      if (Test-Path -LiteralPath $link) {
        $link = Join-Path $dest ('TranscriptFlow ' + [Guid]::NewGuid().ToString('N') + '.lnk')
      }
    }
  }
  $temp = Join-Path $dest ('TranscriptFlow-tmp-' + [Guid]::NewGuid().ToString('N') + '.lnk')
  $backup = $null
  try {
    $s = $ws.CreateShortcut($temp)
    $s.TargetPath = $expectedTarget
    $s.Arguments = $expectedArgs
    $s.WorkingDirectory = $env:YTX_HOME
    $s.Description = 'TranscriptFlow - Graetzl Smart Tools'
    $s.IconLocation = $expectedIcon + ',0'
    $s.Save()
    if (!(Test-Path -LiteralPath $temp) -or !(IsExpected ($ws.CreateShortcut($temp)))) { throw 'Shortcut verification failed (temporary link)' }
    if (Test-Path -LiteralPath $link) {
      if (!$canonical -or !(IsOwned ($ws.CreateShortcut($link)))) { throw 'Shortcut changed during installation; preserved' }
      # Atomic replacement; retain original as a recovery link. If the file system
      # cannot replace atomically, do not delete the original.
      $backup = Join-Path $dest ('TranscriptFlow vorherige Version ' + [Guid]::NewGuid().ToString('N') + '.lnk.bak')
      [System.IO.File]::Replace($temp,$link,$backup)
    } else {
      [System.IO.File]::Move($temp,$link)
    }
    if (!(Test-Path -LiteralPath $link) -or !(IsExpected ($ws.CreateShortcut($link)))) { throw 'Shortcut verification failed (final link)' }
    if ($canonical) { Write-Output ('TF_LINK_CANONICAL:' + $link) } else { Write-Output ('TF_LINK_FALLBACK:' + $link) }
  } finally {
    if (Test-Path -LiteralPath $temp) { Remove-Item -LiteralPath $temp -Force -ErrorAction SilentlyContinue }
  }
}
$dirs = @()
if ($env:YTX_ROLE -eq 'start') {
  $dirs = @([Environment]::GetFolderPath('Programs'))
} else {
  $dirs = @([Environment]::GetFolderPath('DesktopDirectory'))
  try { $dirs += $ws.SpecialFolders.Item('Desktop') } catch { Write-Output ('Desktop lookup: ' + $_.Exception.Message) }
}
$dirs = @($dirs | Where-Object { $_ -and (Test-Path -LiteralPath $_ -PathType Container) } | Select-Object -Unique)
if (!$dirs) { throw 'Windows shortcut destination unavailable' }
$success = $false
foreach ($dest in $dirs) {
  try { CreateIn $dest; $success = $true }
  catch {
    Write-Output ('Shortcut error: ' + $dest + ': ' + $_.Exception.Message)
    try { CreateIn $dest $true; $success = $true }
    catch { Write-Output ('Alternate shortcut error: ' + $dest + ': ' + $_.Exception.Message) }
  }
}
if (!$success) { exit 1 }
'''

@dataclass(frozen=True)
class ShortcutResult:
    start: bool = False
    desktop: bool = False
    canonical: bool = False


def run_powershell(script, env, timeout=60):
    encoded = base64.b64encode(script.encode('utf-16-le')).decode('ascii')
    # Capture both streams explicitly; the graphical parent otherwise loses native stderr.
    return run(['powershell.exe','-NoProfile','-NonInteractive','-EncodedCommand',encoded],
               env=env, timeout=timeout, capture_output=True, encoding='utf-8', errors='replace')


def create_shortcuts(target, old=(), desktop=True):
    env={**os.environ,'YTX_HOME':str(target),'YTX_OLD':json.dumps([str(p) for p in old]),'YTX_DESKTOP':'1' if desktop else '0'}
    results = {}
    canonical = True
    for role in (('start','desktop') if desktop else ('start',)):
        ok = False
        try:
            out = run_powershell(SHORTCUT_SCRIPT,{**env,'YTX_ROLE':role})
            lines = (out.stdout or '').splitlines()
            for line in lines:
                print(line, flush=True)
                if line.startswith(('TF_LINK_CANONICAL:', 'TF_LINK_FALLBACK:')):
                    ok = True
                    if line.startswith('TF_LINK_FALLBACK:'): canonical = False
                    if role == 'desktop': print('TF_DESKTOP:'+line.split(':',1)[1],flush=True)
                    else: print('TF_STARTMENU:'+line.split(':',1)[1],flush=True)
                elif line.startswith('Shortcut error:'): canonical = False
            if out.stderr: print(out.stderr,flush=True)
        except (OSError,subprocess.SubprocessError) as exc:
            # Never include the complete embedded command in the error message.
            print(f'Shortcut {role}: {type(exc).__name__}',flush=True)
            for stream in (getattr(exc,'stdout',None),getattr(exc,'stderr',None)):
                if stream: print(stream.decode('utf-8',errors='replace') if isinstance(stream,bytes) else stream,flush=True)
        if not ok:
            canonical = False
            where = 'Startmenü' if role == 'start' else 'Desktop'
            print(f'TF_WARNING:{where}-Verknüpfung nicht erstellt. Programm über Öffnen starten.',flush=True)
        results[role] = ok
    if not canonical and all(results.values()):
        print('TF_WARNING:Vorhandene Verknüpfung geschützt; ggf. neuen Versionslink verwenden.',flush=True)
    return ShortcutResult(results.get('start',False),results.get('desktop',False),canonical)


def running_old_paths(old):
    """If process inspection fails, skip cleanup rather than risk a live install."""
    if not old:return set()
    try:
        out=run(['powershell.exe','-NoProfile','-NonInteractive','-Command',
          '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new(); Get-CimInstance Win32_Process -ErrorAction Stop | Select-Object ExecutablePath,CommandLine | ConvertTo-Json -Compress'],capture_output=True,encoding='utf-8',errors='replace')
        if '\ufffd' in out.stdout:return set(old)
        rows=json.loads(out.stdout)
        if isinstance(rows,dict):rows=[rows]
        if not isinstance(rows,list) or any(not isinstance(r,dict) for r in rows):return set(old)
        return {p for p in old if any(str(p).casefold()+'\\' in (str(r.get('ExecutablePath',''))+' '+str(r.get('CommandLine',''))).casefold() for r in rows)}
    except (OSError,ValueError,subprocess.CalledProcessError):return set(old)


def cleanup_selected(old):
    """Explicit opt-in only; skip unknown, linked or running versions."""
    running=running_old_paths(old)
    removed=[]
    for path in old:
        if path in running: print(f'Running or unverifiable version retained: {path}'); continue
        # Guard descendants as well as root; do not recurse through junctions.
        try:
            runtime=path/'.venv'
            if runtime.is_dir() and not reparse(runtime):
                unsafe=False
                for root,dirs,files in os.walk(runtime,followlinks=False):
                    if any(reparse(Path(root)/name) for name in dirs+files): unsafe=True;break
                if unsafe: print(f'Linked runtime retained: {path}');continue
            if remove_old(path): removed.append(path)
        except OSError as exc: print(f'Previous version retained: {path}: {exc}')
    if removed:
        # Remove only shortcuts we created which point to an actually removed app.
        env={**os.environ,'YTX_REMOVED':json.dumps([str(p) for p in removed])}
        script=r"""
$ErrorActionPreference='Stop'
$ws=New-Object -ComObject WScript.Shell
$roots=ConvertFrom-Json -InputObject $env:YTX_REMOVED
$dirs=@([Environment]::GetFolderPath('Programs'),[Environment]::GetFolderPath('DesktopDirectory'),$ws.SpecialFolders.Item('Desktop')) | Where-Object { $_ -and (Test-Path -LiteralPath $_ -PathType Container) } | Select-Object -Unique
foreach($dir in $dirs){
  foreach($link in @(Get-ChildItem -LiteralPath $dir -Filter 'TranscriptFlow*.lnk' -File -ErrorAction Stop)){
    $s=$ws.CreateShortcut($link.FullName)
    foreach($root in $roots){
      if ($s.TargetPath -eq (Join-Path $root '.venv\Scripts\pythonw.exe') -and ($s.Arguments -eq ('"'+(Join-Path $root 'modern_app.py')+'"') -or $s.Arguments -eq ('"'+(Join-Path $root 'app.py')+'"'))){ Remove-Item -LiteralPath $link.FullName -ErrorAction Stop;break }
    }
  }
}
"""
        try: run_powershell(script,env)
        except (OSError,subprocess.SubprocessError): print('TF_WARNING:Einige alte Verknüpfungen konnten nicht entfernt werden.',flush=True)
    return removed


def ensure_deno(base):
    from transcript_core import find_deno
    found=find_deno()
    if found:
        print(f'Deno ready: {found}'); return True
    print('Deno 2.3+ not found. Checking official WinGet package automatically.')
    if shutil.which('winget'):
        try:
            run(['winget','install','--id','DenoLand.Deno','--exact','--scope','user','--source','winget','--silent','--disable-interactivity'],timeout=300)
        except (OSError,subprocess.SubprocessError) as exc:
            print(f'WinGet returned {exc}; checking existing installation again.')
    found=find_deno()
    if found:
        print(f'Deno ready: {found}'); return True
    print('Deno still unavailable. Local functions work; YouTube may fail. See Diagnose and WINDOWS_SETUP.md.')
    return False

def main():
    if os.name!='nt' or sys.version_info < (3,11):
        print('Windows with Python 3.11+ is required.');return 2
    import tkinter
    source=Path(__file__).resolve().parent
    base=os.environ.get('LOCALAPPDATA')
    if not base: print('LOCALAPPDATA unavailable.');return 2
    if '--repair-shortcuts' in sys.argv:
        if not recognized_version(source):return 2
        links=create_shortcuts(source,old_installations(base,source),desktop='--no-desktop' not in sys.argv)
        return 0 if links.start and (links.desktop or '--no-desktop' in sys.argv) else 1
    target=fresh_path(base)
    if reparse(target.parent) or reparse(target.parent.parent):
        print('Unsafe installation directory.');return 2
    inventory_ok=True
    try: old=old_installations(base,target)
    except OSError as exc:
        inventory_ok=False;old=[]
        print(f'TF_WARNING:Alte Installationen nicht vollständig prüfbar; bleiben erhalten. {exc}',flush=True)
    print(f'Install {APP} {VERSION} in {target}\nInternet is needed for pinned yt-dlp dependencies. No administrator access needed.')
    if '--approved' not in sys.argv and input('Continue? [y/N]: ').strip().lower() not in ('y','yes','j','ja'):
        print('Cancelled.');return 0
    try:
        copy_payload(source,target)
        progress(2, "Programmdateien vorbereitet. Python-Umgebung wird eingerichtet …")
        run([sys.executable,"-I","-m","venv",target/".venv"],timeout=180)
        progress(3, "Python-Umgebung fertig. Komponenten werden geladen …")
        python=target/'.venv'/'Scripts'/'python.exe'
        run([python,'-I','-m','pip','--isolated','install','--disable-pip-version-check','--no-input','--index-url','https://pypi.org/simple','-r',target/'requirements.txt'],timeout=900)
        progress(4, 'Komponenten installiert. Funktion wird geprüft …')
        run([python,'-I','-m','pip','check'],timeout=60)
        run([python,'-I','-c','import tkinter, yt_dlp; r=tkinter.Tk(); r.withdraw(); r.destroy()'],timeout=30)
        run([python,'-I',target/'modern_app.py','--self-test'],timeout=60)
        progress(5, 'Funktionstest abgeschlossen. YouTube-Voraussetzungen werden geprüft …')
        if (source/'deno.exe').is_file():
            print('Optional Deno executable found in source folder; it is NOT automatically copied or executed.')
        deno_ok=ensure_deno(base)
        progress(6, "YouTube-Voraussetzungen geprüft. Verknüpfungen werden erstellt …")
        if (source/'GO-SETUP-LICENSE.txt').is_file():shutil.copy2(source/'GO-SETUP-LICENSE.txt',target/'GO-SETUP-LICENSE.txt')
        # Keep a versioned recovery shortcut before switching the main shortcut.
        desktop = '--no-desktop' not in sys.argv
        links=create_shortcuts(target,old,desktop=desktop)
        progress(7, 'Programmstart vorbereitet. Installation wird abgeschlossen …')
        if not (target/'.venv'/'Scripts'/'pythonw.exe').is_file():
            raise RuntimeError('Python-Startdatei fehlt.')
        (target/'INSTALL_OK.txt').write_text(VERSION+'\n',encoding='utf-8')
        # User must explicitly select cleanup. Only after new install and shortcuts are verified.
        if '--remove-old' in sys.argv and inventory_ok and links.start and (links.desktop or not desktop) and links.canonical:
            try:
                reserve=max(old,key=lambda p: (tuple(map(int,re.match(r'([0-9]+)\.([0-9]+)\.([0-9]+)',p.name).groups())), (p/'INSTALL_OK.txt').stat().st_mtime)) if old else None
                candidates=[p for p in old if p != reserve]
                if reserve: print(f'Recovery version retained: {reserve}',flush=True)
                removed=cleanup_selected(candidates)
                print(f'Old versions removed: {len(removed)}; retained: {len(old)-len(removed)}')
                if len(candidates)>len(removed):print('TF_WARNING:Einige alte Versionen bleiben erhalten.',flush=True)
            except (OSError,RuntimeError,subprocess.SubprocessError) as exc: print(f'TF_WARNING:Alte Versionen teilweise erhalten: {exc}',flush=True)
        else:
            if '--remove-old' in sys.argv and old:
                print('TF_WARNING:Alte Versionen wegen Verknüpfungshinweis beibehalten.',flush=True)
            for path in old: print(f'Previous version retained for rollback: {path}')
        print(f'Program installed. Start menu verified: {links.start}; desktop verified: {links.desktop}.')
        if not deno_ok: print('TF_WARNING:Deno fehlt. YouTube-Abruf kann eingeschränkt sein.', flush=True)
        print(f'TF_INSTALLED:{target}', flush=True)
        return 0
    except Exception as exc:
        print(f'Setup failed: {type(exc).__name__}: {exc if not isinstance(exc,subprocess.SubprocessError) else getattr(exc,"returncode","timeout")}\nPartial installation (if any) remains at {target}. No old version is removed before the new shortcuts are verified.',flush=True)
        for stream in (getattr(exc,'stdout',None),getattr(exc,'stderr',None)):
            if stream: print(stream.decode('utf-8',errors='replace') if isinstance(stream,bytes) else stream,flush=True)
        traceback.print_exc(file=sys.stdout)
        return 1


if __name__=='__main__': raise SystemExit(main())
