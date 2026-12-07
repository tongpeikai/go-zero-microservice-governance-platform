$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$go = (Get-Command go.exe -ErrorAction SilentlyContinue).Source
if (-not $go -and (Test-Path 'C:\Program Files\Go\bin\go.exe')) { $go = 'C:\Program Files\Go\bin\go.exe' }
if (-not $go) { throw 'Go 1.27.4 is required but go.exe was not found.' }
$version = (& $go version)
if ($version -notmatch 'go1\.27\.4') { Write-Warning "Detected $version; project was prepared with Go 1.27.4." }
if (-not (Test-Path (Join-Path $root 'configs/gateway.yaml'))) { throw 'configs/gateway.yaml is missing.' }
if (-not (Test-Path (Join-Path $root '.env'))) { Write-Warning 'No .env found; copy .env.example and set secrets locally.' }
Write-Host "Go: $version"
Write-Host "Project: $root"
& $go env GOMODCACHE GOPATH GOTOOLCHAIN
