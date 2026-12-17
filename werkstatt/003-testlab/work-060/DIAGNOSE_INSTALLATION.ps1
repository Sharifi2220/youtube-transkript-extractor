# TestLab installation diagnosis. Read only: changes nothing.
# Agent: set $Name to the program (part of its name is enough), '' = everything.
$Name = ''
$Days = 7
$ErrorActionPreference = 'SilentlyContinue'
$since = (Get-Date).AddDays(-$Days)
$like = "*$Name*"
function Section($t) { "`n=== $t ===" }
function Cut($s) { $s = "$s" -replace '\s+', ' '; if ($s.Length -gt 300) { $s.Substring(0, 300) } else { $s } }

Section 'SYSTEM'
$os = Get-CimInstance Win32_OperatingSystem
"$($os.Caption) $($os.Version), PowerShell $($PSVersionTable.PSVersion)"
"Administrator: " + ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole('Administrators')
Get-PSDrive -PSProvider FileSystem | Where-Object Free | ForEach-Object { "Drive $($_.Name): {0:N1} GB free" -f ($_.Free / 1GB) }
"Restart pending: " + ((Test-Path 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending') -or (Test-Path 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired'))

Section 'INSTALLED (registry)'
$keys = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*',
    'HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*',
    'HKCU:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*'
$apps = @(Get-ItemProperty $keys | Where-Object { $_.DisplayName -like $like } | Sort-Object InstallDate -Descending)
"Matches: $($apps.Count)"
$apps | Select-Object -First 25 | ForEach-Object {
    "* $($_.DisplayName) | version $($_.DisplayVersion) | date $($_.InstallDate)"
    if ($_.InstallLocation) { "  folder: $($_.InstallLocation) (exists: $(Test-Path $_.InstallLocation.Trim('"')))" }
    if ($Name) { "  uninstall: $(Cut $_.UninstallString)"; "  key: $($_.PSChildName)" }
}

if ($Name) {
    Section 'FOLDERS'
    $roots = $env:ProgramFiles, ${env:ProgramFiles(x86)}, "$env:LOCALAPPDATA\Programs", $env:LOCALAPPDATA, $env:APPDATA, $env:ProgramData
    foreach ($root in $roots) {
        Get-ChildItem $root -Directory -Filter $like | Select-Object -First 5 | ForEach-Object {
            "$($_.FullName) (changed $($_.LastWriteTime.ToString('yyyy-MM-dd HH:mm')))"
            Get-ChildItem $_.FullName -Filter *.exe -Recurse -Depth 2 | Select-Object -First 8 | ForEach-Object { "    $($_.FullName)" }
        }
    }
    Section 'COMMAND, SERVICES, PATH'
    Get-Command $like -CommandType Application | Select-Object -First 5 | ForEach-Object { "command: $($_.Source)" }
    Get-Service | Where-Object { $_.Name -like $like -or $_.DisplayName -like $like } | Select-Object -First 8 | ForEach-Object { "service: $($_.Name) $($_.Status)" }
    $env:Path -split ';' | Where-Object { $_ -like $like } | Select-Object -First 8 | ForEach-Object { "path: $_" }
}

Section 'INSTALLER EVENTS'
Get-WinEvent -FilterHashtable @{LogName = 'Application'; ProviderName = 'MsiInstaller'; Id = 1033, 1034, 11707, 11708, 11724, 11725; StartTime = $since } |
    Where-Object { $_.Message -like $like } | Select-Object -First 20 |
    ForEach-Object { "$($_.TimeCreated.ToString('MM-dd HH:mm')) id $($_.Id): $(Cut $_.Message)" }

Section 'CRASHES AND ERRORS'
Get-WinEvent -FilterHashtable @{LogName = 'Application'; ProviderName = 'Application Error', 'Application Hang', '.NET Runtime', 'SideBySide'; StartTime = $since } |
    Where-Object { $_.LevelDisplayName -ne 'Information' -and $_.Message -like $like } | Select-Object -First 8 |
    ForEach-Object { "$($_.TimeCreated.ToString('MM-dd HH:mm')) $($_.ProviderName): $(Cut $_.Message)" }

Section 'INSTALLER LOG FILES'
$dirs = $env:TEMP, "$env:windir\Temp", "$env:LOCALAPPDATA\Packages\Microsoft.DesktopAppInstaller_8wekyb3d8bbwe\LocalState\DiagOutputDir"
$logs = Get-ChildItem $dirs -File | Where-Object { $_.Extension -in '.log', '.txt' -and $_.LastWriteTime -gt $since -and ($_.Name -match 'msi|setup|install|winget|^dd_' -or $_.Name -like $like) -and ($_.Name -notlike 'PS_*') } |
    Sort-Object LastWriteTime -Descending | Select-Object -First 6
foreach ($log in $logs) {
    "--- $($log.FullName) ($($log.LastWriteTime.ToString('MM-dd HH:mm')), $($log.Length) bytes)"
    $hit = Select-String -Path $log.FullName -Pattern 'Return value 3|Error \d{4}|\bfailed\b|0x8[0-9a-f]{7}|exit code' -Context 3, 0 | Select-Object -Last 4
    if ($hit) { $hit | ForEach-Object { $_.Context.PreContext | ForEach-Object { "  " + (Cut $_) }; "> " + (Cut $_.Line) } }
    else { Get-Content $log.FullName -Tail 3 | ForEach-Object { "  " + (Cut $_) } }
}

Section 'WINGET'
if (Get-Command winget) {
    if ($Name) { winget list --name $Name --source winget --disable-interactivity | Where-Object { $_ -match '\w' -and $_ -notmatch '[\u2580-\u259F]' } | Select-Object -First 15 }
    else { "winget $(winget --version)" }
} else { 'winget not found' }
Section 'END'
exit 0
