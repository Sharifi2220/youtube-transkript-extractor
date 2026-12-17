# Read-only candidate inventory for Gratzl projects. Windows PowerShell 5.1.
# No installation, repair, registry writes, deletion or network requests.
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false)
$familyPattern = '(?i)gr[ae\u00e4]tzl|graetzl|print[ _-]*werk|pilot[ _-]*diagnostic|transcri[pb]|transkript|youtube[ _-]*trans|erbflow|brand[ _-]*studio'
$records = New-Object 'System.Collections.Generic.List[object]'
$issues = New-Object 'System.Collections.Generic.List[string]'
function Add-Candidate($source, $name, $version, $location, $kind) {
    if ($records.Count -ge 120) { return }
    $records.Add([pscustomobject]@{source=$source; name=[string]$name; version=[string]$version; location=[string]$location; kind=$kind})
}
$registryRoots = @(
    @{label='HKCU'; path='HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall'},
    @{label='HKLM64'; path='HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall'},
    @{label='HKLM32'; path='HKLM:\Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall'},
    @{label='HKCU32'; path='HKCU:\Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall'}
)
foreach ($r in $registryRoots) {
    try {
        if (-not (Test-Path -LiteralPath $r.path)) { continue }
        foreach ($k in @(Get-ChildItem -LiteralPath $r.path)) {
            try {
                $p = Get-ItemProperty -LiteralPath $k.PSPath
                if ([string]$p.DisplayName -match $familyPattern) {
                    Add-Candidate $r.label $p.DisplayName $p.DisplayVersion '' 'registry_entry'
                }
            } catch { $issues.Add($r.label + ': entry unreadable') }
        }
    } catch { $issues.Add($r.label + ': registry unreadable') }
}
$roots = @(
    @{label='LOCALAPPDATA/Programs'; path=(Join-Path $env:LOCALAPPDATA 'Programs')},
    @{label='LOCALAPPDATA'; path=$env:LOCALAPPDATA},
    @{label='ProgramFiles'; path=$env:ProgramFiles},
    @{label='ProgramFiles(x86)'; path=${env:ProgramFiles(x86)}}
)
$seen = @{}
function Scan-ProjectFolder($dir, $rootLabel, $relative, $depth) {
    if ($depth -gt 3 -or $records.Count -ge 120) { return }
    if ($dir.Attributes -band [IO.FileAttributes]::ReparsePoint) { $issues.Add($rootLabel + ': linked directory skipped'); return }
    if ($seen.ContainsKey($dir.FullName)) { return }; $seen[$dir.FullName]=$true
    try {
        $files = @(Get-ChildItem -LiteralPath $dir.FullName -File -Filter '*.exe' -ErrorAction Stop | Select-Object -First 100)
        $appFiles = @($files | Where-Object { $_.Name -match $familyPattern -and $_.Name -notmatch '(?i)setup|unins|uninstall|installer' -and -not ($_.Attributes -band [IO.FileAttributes]::ReparsePoint) })
        if ($appFiles.Count -gt 0) {
            foreach ($f in $appFiles) {
                $v = [string]$f.VersionInfo.ProductVersion
                if ($relative -match '(?i)(?:^|[\\/])v?(\d+\.\d+(?:\.\d+){0,2}(?:[-_][a-z0-9._-]+)?)(?:$|[\\/])') { $folderVersion=$Matches[1] } else { $folderVersion='' }
                if ([string]::IsNullOrWhiteSpace($v) -or $v -eq '0.0.0.0') { $v=$folderVersion }
                Add-Candidate $rootLabel $f.Name $v $relative 'executable_candidate'
            }
        } elseif ($relative -match '(?i)(?:^|[\\/])v?\d+\.\d+') {
            Add-Candidate $rootLabel $dir.Name '' $relative 'version_folder_unconfirmed'
        }
        if ($depth -lt 3) {
            foreach ($child in @(Get-ChildItem -LiteralPath $dir.FullName -Directory -ErrorAction Stop | Select-Object -First 100)) {
                if ($child.Name -match '(?i)^(?:v?\d|bin$|app$|release|work|graetzl|gr[ae\u00e4]tzl|pilot|print|transcri|transkript|erbflow|brand)') {
                    Scan-ProjectFolder $child $rootLabel ($relative + '/' + $child.Name) ($depth+1)
                }
            }
        }
    } catch { $issues.Add($rootLabel + ': project folder unreadable') }
}
foreach ($r in $roots) {
    try {
        if (-not $r.path -or -not (Test-Path -LiteralPath $r.path -PathType Container)) { continue }
        $root = Get-Item -LiteralPath $r.path
        if ($root.Attributes -band [IO.FileAttributes]::ReparsePoint) { $issues.Add($r.label + ': linked root skipped'); continue }
        foreach ($d in @(Get-ChildItem -LiteralPath $r.path -Directory -ErrorAction Stop)) {
            if ($d.Name -match $familyPattern) { Scan-ProjectFolder $d $r.label $d.Name 0 }
        }
    } catch { $issues.Add($r.label + ': root unreadable') }
}
[pscustomobject]@{scope='project candidates only; not a complete PC inventory'; limit_reached=($records.Count -ge 120); records=@($records.ToArray()); warnings=@($issues.ToArray() | Sort-Object -Unique)} | ConvertTo-Json -Depth 5
