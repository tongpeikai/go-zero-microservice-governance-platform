$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$go = (Get-Command go.exe -ErrorAction Stop).Source
Set-Location $root
& $go mod verify
& $go vet ./...
& $go test ./...
if ($LASTEXITCODE -ne 0) { throw 'Test suite failed.' }
