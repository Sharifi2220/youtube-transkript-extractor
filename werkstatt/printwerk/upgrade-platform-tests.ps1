$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
$root = Join-Path ([IO.Path]::GetTempPath()) ('upgrade-fixture-' + [Guid]::NewGuid().ToString('N'))
[void][IO.Directory]::CreateDirectory($root)
$passed = 0
function Check([bool]$condition,[string]$name) {
 if(-not $condition){throw "FAIL: $name"}
 $script:passed++
 Write-Output "PASS: $name"
}
try {
 $old=Join-Path $root 'old-test'
 $new=Join-Path $root 'new-test'
 $backup=Join-Path $root 'rollback'
 foreach($d in @($old,$new,$backup)){[void][IO.Directory]::CreateDirectory($d)}
 $fixture=Join-Path $old ([string][char]0x00E4+' sample.txt')
 [IO.File]::WriteAllText($fixture,'synthetic user content')
 $hash=(Get-FileHash -LiteralPath $fixture -Algorithm SHA256).Hash
 $marker=Join-Path $new 'ready.json'
 Check ((Test-Path -LiteralPath $old) -and -not (Test-Path -LiteralPath $marker)) 'previous folder remains before readiness'
 [IO.File]::WriteAllText($marker,'{"ready":true}')
 $dest=Join-Path $backup 'old-test'
 [IO.Directory]::Move($old,$dest)
 $saved=Join-Path $dest ([IO.Path]::GetFileName($fixture))
 Check ((Test-Path -LiteralPath $saved) -and -not (Test-Path -LiteralPath $old)) 'move nonempty folder out of active location'
 Check ((Get-FileHash -LiteralPath $saved -Algorithm SHA256).Hash -eq $hash) 'user fixture and Unicode path preserved'
 Check (Test-Path -LiteralPath $marker) 'new folder unaffected'
 [void][IO.Directory]::CreateDirectory($old)
 [IO.File]::WriteAllText((Join-Path $old 'other.txt'),'other')
 $blocked=$false
 try{[IO.Directory]::Move($old,$dest)}catch [IO.IOException]{$blocked=$true}
 Check ($blocked -and (Test-Path -LiteralPath (Join-Path $old 'other.txt'))) 'destination collision preserves source'
 Check ((Get-FileHash -LiteralPath $saved -Algorithm SHA256).Hash -eq $hash) 'destination collision preserves backup'
 Write-Output "Synthetic upgrade platform checks passed: $passed"
}finally{[IO.Directory]::Delete($root,$true)}
