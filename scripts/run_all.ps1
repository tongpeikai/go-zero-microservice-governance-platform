$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$go = (Get-Command go.exe -ErrorAction Stop).Source
if (-not $env:GZMP_JWT_SECRET) { throw 'GZMP_JWT_SECRET must be set.' }
$pidFile = Join-Path $root '.gzmp-pids.json'
$p = Start-Process -FilePath $go -ArgumentList 'run','.\cmd\gateway' -WorkingDirectory $root -PassThru
@{ gateway = $p.Id } | ConvertTo-Json | Set-Content $pidFile
Write-Host "Gateway started with PID $($p.Id). Use stop_all.ps1 to stop only this recorded process."
