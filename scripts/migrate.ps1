param([string]$DatabaseUrl = $env:GZMP_DATABASE_URL)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
if (-not $DatabaseUrl) { throw 'GZMP_DATABASE_URL is required; no database changes were made.' }
$psql = Get-Command psql.exe -ErrorAction SilentlyContinue
if (-not $psql) { throw 'psql.exe was not found. Install/use an approved PostgreSQL client; no migration was run.' }
Get-Content (Join-Path $root 'migrations/001_initial.sql') | & $psql.Source $DatabaseUrl
if ($LASTEXITCODE -ne 0) { throw "Migration failed with exit code $LASTEXITCODE." }
Write-Host 'Migration completed.'
