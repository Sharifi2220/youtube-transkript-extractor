"""Repair the Desktop and Start menu links of this installation. Foreign links stay untouched."""
from __future__ import annotations
import base64, os, subprocess
from pathlib import Path

SCRIPT = r'''
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
$ws = New-Object -ComObject WScript.Shell
$app = $env:TF_HOME
$root = (Split-Path $app -Parent) + '\'
$target = Join-Path $app 'runtime\pythonw.exe'
$arguments = '"' + (Join-Path $app 'modern_app.py') + '"'
$failed = $false
foreach ($dir in @([Environment]::GetFolderPath('Programs'), [Environment]::GetFolderPath('DesktopDirectory'))) {
  try {
    if (!$dir -or !(Test-Path -LiteralPath $dir -PathType Container)) { throw 'Ordner nicht erreichbar' }
    $link = Join-Path $dir 'TranscriptFlow.lnk'
    if (Test-Path -LiteralPath $link) {
      $old = $ws.CreateShortcut($link).TargetPath
      if ($old -and !$old.StartsWith($root, [StringComparison]::OrdinalIgnoreCase)) { $link = Join-Path $dir 'TranscriptFlow (Grätzl).lnk' }
    }
    $s = $ws.CreateShortcut($link)
    $s.TargetPath = $target; $s.Arguments = $arguments; $s.WorkingDirectory = $app
    $s.IconLocation = (Join-Path $app 'transcriptflow.ico') + ',0'
    $s.Description = 'TranscriptFlow - Graetzl Smart Tools'
    $s.Save()
    if ($ws.CreateShortcut($link).TargetPath -ne $target) { throw 'Verknüpfung nicht bestätigt' }
    Write-Output ('OK ' + $link)
  } catch { $failed = $true; Write-Output ('FEHLER ' + $dir + ': ' + $_.Exception.Message) }
}
if ($failed) { exit 1 }
'''


def repair(app: Path) -> dict:
    if os.name != 'nt':
        return {'error': 'Verknüpfungen können nur unter Windows repariert werden.'}
    if not (app / 'runtime' / 'pythonw.exe').is_file():
        return {'error': 'Installationsordner nicht bestätigt.'}
    encoded = base64.b64encode(SCRIPT.encode('utf-16-le')).decode('ascii')
    try:
        p = subprocess.run(['powershell.exe', '-NoProfile', '-NonInteractive', '-EncodedCommand', encoded], capture_output=True,
                           timeout=60, env={**os.environ, 'TF_HOME': str(app)}, creationflags=subprocess.CREATE_NO_WINDOW)
    except (OSError, subprocess.SubprocessError) as exc:
        return {'error': 'Reparatur nicht möglich.', 'detail': type(exc).__name__}
    detail = p.stdout.decode('utf-8', 'replace')[-3000:]
    if p.returncode:
        return {'ok': False, 'message': 'Ein bestehender Link konnte nicht ersetzt werden. Startmenü verwenden; Details in der Diagnose.', 'detail': detail}
    return {'ok': True, 'message': 'Desktop-Verknüpfung aktualisiert.', 'detail': detail}
