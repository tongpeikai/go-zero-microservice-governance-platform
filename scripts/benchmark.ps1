$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$go = (Get-Command go.exe -ErrorAction Stop).Source
Set-Location $root
& $go test ./internal/ratelimit -run '^$' -bench . -benchmem -count=1
