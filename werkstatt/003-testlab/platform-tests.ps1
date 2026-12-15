$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
$root = Join-Path ([IO.Path]::GetTempPath()) ('workshop-' + [Guid]::NewGuid().ToString('N'))
[void][IO.Directory]::CreateDirectory($root)
$passed = 0
function Check([bool]$condition, [string]$name) {
    if (-not $condition) { throw "FAIL: $name" }
    $script:passed++
    Write-Output "PASS: $name"
}
try {
    Check ($PSVersionTable.PSVersion.Major -eq 5) 'Windows PowerShell 5.x'
    $utf8 = New-Object Text.UTF8Encoding($false)
    $sub = Join-Path $root ([string][char]0x00E4 + ' space ' + [char]0x0627)
    [void][IO.Directory]::CreateDirectory($sub)
    $source = Join-Path $sub 'fixture.txt'
    [IO.File]::WriteAllText($source, 'abc', $utf8)
    $expected = 'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad'
    Check ((Get-FileHash -LiteralPath $source -Algorithm SHA256).Hash -ieq $expected) 'exact SHA-256 and Unicode path'
    [IO.File]::AppendAllText($source, 'x', $utf8)
    Check ((Get-FileHash -LiteralPath $source -Algorithm SHA256).Hash -ine $expected) 'changed bytes rejected'
    $tmp = Join-Path $root 'temporary.json'
    $target = Join-Path $root 'result.json'
    [IO.File]::WriteAllText($tmp, '{"status":"synthetic"}', $utf8)
    [IO.File]::Move($tmp,$target)
    Check (([IO.File]::ReadAllText($target) | ConvertFrom-Json).status -eq 'synthetic') 'publish and read complete JSON'
    [IO.File]::WriteAllText($tmp, 'replacement', $utf8)
    $blocked = $false
    try { [IO.File]::Move($tmp,$target) } catch [IO.IOException] { $blocked = $true }
    Check ($blocked -and ([IO.File]::ReadAllText($target) | ConvertFrom-Json).status -eq 'synthetic') 'existing result preserved'
    $malformed = $false
    try { $null = '{"status":' | ConvertFrom-Json -ErrorAction Stop } catch { $malformed = $true }
    Check $malformed 'incomplete JSON rejected'
    $exe = Join-Path $PSHOME 'powershell.exe'
    $p = Start-Process -FilePath $exe -ArgumentList '-NoLogo -NoProfile -NonInteractive -Command "exit 17"' -PassThru
    try {
        $done = $p.WaitForExit(15000)
        Check ($done -and $p.ExitCode -eq 17) 'actual child exit code preserved'
    } finally { if (-not $p.HasExited) { $p.Kill(); $p.WaitForExit() }; $p.Dispose() }
    $p = Start-Process -FilePath $exe -ArgumentList '-NoLogo -NoProfile -NonInteractive -Command "Start-Sleep -Seconds 30"' -PassThru
    try {
        $done = $p.WaitForExit(250)
        Check (-not $done) 'timeout detected'
        $p.Kill()
        Check ($p.WaitForExit(5000) -and $p.HasExited) 'direct child stopped'
    } finally { if (-not $p.HasExited) { $p.Kill(); $p.WaitForExit() }; $p.Dispose() }
    Write-Output "Synthetic platform checks passed: $passed"
} finally {
    [IO.Directory]::Delete($root, $true)
}
