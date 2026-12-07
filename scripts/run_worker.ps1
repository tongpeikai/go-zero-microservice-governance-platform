$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$worker = Join-Path $root 'cmd/worker'
if (-not (Test-Path $worker)) { throw 'cmd/worker is not implemented yet; no worker process was started.' }
$go = (Get-Command go.exe -ErrorAction Stop).Source
Set-Location $root
& $go run .\cmd\worker
