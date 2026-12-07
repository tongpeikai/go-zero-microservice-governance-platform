param([int]$Port = 8080)
$ErrorActionPreference = 'Stop'
$tcp = Test-NetConnection -ComputerName 127.0.0.1 -Port $Port -WarningAction SilentlyContinue
if (-not $tcp.TcpTestSucceeded) { throw "Gateway port $Port is not accepting connections." }
$response = Invoke-WebRequest -Uri "http://127.0.0.1:$Port/healthz" -UseBasicParsing
Write-Host "Gateway health: HTTP $($response.StatusCode)"
