$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$pidFile = Join-Path $root '.gzmp-pids.json'
if (-not (Test-Path $pidFile)) { Write-Host 'No recorded project processes.'; exit 0 }
$pids = Get-Content $pidFile -Raw | ConvertFrom-Json
foreach ($id in @($pids.gateway,$pids.worker)) { if ($id) { $p = Get-Process -Id $id -ErrorAction SilentlyContinue; if ($p) { Stop-Process -Id $id -ErrorAction Stop; Write-Host "Stopped recorded PID $id." } } }
Remove-Item $pidFile -Force
