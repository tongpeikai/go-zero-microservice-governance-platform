$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$go = (Get-Command go.exe -ErrorAction Stop).Source
if (-not $env:GZMP_JWT_SECRET) { throw 'GZMP_JWT_SECRET must be set; refusing to start with an implicit secret.' }
Set-Location $root
& $go run .\cmd\gateway
