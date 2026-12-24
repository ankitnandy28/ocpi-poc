# Starts PostgreSQL (unless -SkipDocker is supplied), launches both Go servers
# in separate PowerShell windows, waits for registration, and runs a Locations smoke test.
[CmdletBinding()]
param(
    [switch]$SkipDocker,
    [int]$StartupTimeoutSeconds = 45
)

$ErrorActionPreference = 'Stop'
$projectRoot = $PSScriptRoot

# Quote a value safely before embedding it in the child PowerShell command line.
function ConvertTo-PowerShellLiteral {
    param([Parameter(Mandatory = $true)][string]$Value)
    return "'" + $Value.Replace("'", "''") + "'"
}

# Detect an already occupied application port before opening another server window.
function Test-TcpPort {
    param([string]$HostName, [int]$Port)
    $client = New-Object System.Net.Sockets.TcpClient
    try {
        $async = $client.BeginConnect($HostName, $Port, $null, $null)
        if (-not $async.AsyncWaitHandle.WaitOne(500)) { return $false }
        $client.EndConnect($async)
        return $true
    }
    catch {
        return $false
    }
    finally {
        $client.Dispose()
    }
}

# Poll a health/discovery URL until Echo is ready or the startup deadline expires.
function Wait-ForHttp {
    param(
        [Parameter(Mandatory = $true)][string]$Uri,
        [int]$TimeoutSeconds = 45,
        [switch]$ReturnResponse
    )
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    do {
        try {
            $response = Invoke-WebRequest -Uri $Uri -Method Get -UseBasicParsing -TimeoutSec 3
            if ($ReturnResponse) { return $response }
            return $true
        }
        catch {
            Start-Sleep -Seconds 1
        }
    } while ((Get-Date) -lt $deadline)
    throw "Timed out waiting for $Uri"
}

if (-not (Test-Path (Join-Path $projectRoot 'go.mod'))) {
    throw 'Run this script from the extracted ocpi-poc project root.'
}

# Verify the Go toolchain before creating child windows; their commands use the same PATH.
$goVersion = (& go version 2>&1 | Out-String).Trim()
if ($LASTEXITCODE -ne 0) { throw 'Go is not installed or is not on PATH.' }
Write-Host "Go toolchain: $goVersion" -ForegroundColor Cyan

if (-not $SkipDocker -and -not (Get-Command docker -ErrorAction SilentlyContinue)) {
    throw 'Docker CLI was not found. Install/start Docker Desktop, or rerun with -SkipDocker when PostgreSQL is already running.'
}

$databaseUrl = $env:DATABASE_URL
if ([string]::IsNullOrWhiteSpace($databaseUrl)) {
    $databaseUrl = 'postgres://ocpi_user:ocpi_demo_password@localhost:5432/ocpi_poc?sslmode=disable'
}

# Reuse the previously provisioned key. A different key would make persisted token
# ciphertext unreadable, so the launcher validates it but never creates a new one.
$encryptionKey = $env:OCPI_ENCRYPTION_KEY
if ([string]::IsNullOrWhiteSpace($encryptionKey)) {
    $encryptionKey = [Environment]::GetEnvironmentVariable('OCPI_ENCRYPTION_KEY', 'User')
}
if ([string]::IsNullOrWhiteSpace($encryptionKey)) {
    throw 'OCPI_ENCRYPTION_KEY is missing. Set the same previously generated key; this script will not generate a replacement because that could make stored tokens unreadable.'
}
try {
    $decodedKey = [Convert]::FromBase64String($encryptionKey)
    if ($decodedKey.Length -ne 32) { throw 'wrong key length' }
}
catch {
    throw 'OCPI_ENCRYPTION_KEY must be the existing Base64-encoded 32-byte key used when the database tokens were encrypted.'
}
finally {
    if ($decodedKey) { [Array]::Clear($decodedKey, 0, $decodedKey.Length) }
}

# Keep the normal demonstration direction deterministic: the eMSP initiates.
$env:DATABASE_URL = $databaseUrl
$env:OCPI_ENCRYPTION_KEY = $encryptionKey
$env:EMSP_AUTO_REGISTER = 'true'
$env:CPO_AUTO_REGISTER = 'false'

# Start the compose database and wait for PostgreSQL's own readiness probe.
if (-not $SkipDocker) {
    Write-Host 'Starting PostgreSQL with Docker Compose...' -ForegroundColor Cyan
    & docker compose up -d postgres
    if ($LASTEXITCODE -ne 0) { throw 'docker compose up failed. Check Docker Desktop.' }

    $databaseReady = $false
    for ($attempt = 0; $attempt -lt $StartupTimeoutSeconds; $attempt++) {
        & docker compose exec -T postgres pg_isready -U ocpi_user -d ocpi_poc *> $null
        if ($LASTEXITCODE -eq 0) { $databaseReady = $true; break }
        Start-Sleep -Seconds 1
    }
    if (-not $databaseReady) { throw 'PostgreSQL did not become healthy before the timeout.' }
}

foreach ($port in @(8081, 8083)) {
    if (Test-TcpPort -HostName '127.0.0.1' -Port $port) {
        throw "Port $port is already in use. Stop the existing Mock application before running demo.ps1."
    }
}

$rootLiteral = ConvertTo-PowerShellLiteral $projectRoot
$dbLiteral = ConvertTo-PowerShellLiteral $databaseUrl
$keyLiteral = ConvertTo-PowerShellLiteral $encryptionKey

# Pass the same database URL, encryption key, and deterministic registration direction
# into each child process. The demo uses eMSP-initiated registration by default.
$cpoCommand = "`$ErrorActionPreference='Stop'; Set-Location -LiteralPath $rootLiteral; `$env:DATABASE_URL=$dbLiteral; `$env:OCPI_ENCRYPTION_KEY=$keyLiteral; `$env:EMSP_AUTO_REGISTER='true'; `$env:CPO_AUTO_REGISTER='false'; go run .\cmd\mock-cpo"
$emspCommand = "`$ErrorActionPreference='Stop'; Set-Location -LiteralPath $rootLiteral; `$env:DATABASE_URL=$dbLiteral; `$env:OCPI_ENCRYPTION_KEY=$keyLiteral; `$env:EMSP_AUTO_REGISTER='true'; `$env:CPO_AUTO_REGISTER='false'; go run .\cmd\mock-emsp"

Write-Host 'Starting Mock CPO in a new PowerShell window...' -ForegroundColor Cyan
$cpoArguments = "-NoExit -ExecutionPolicy Bypass -Command `"$cpoCommand`""
Start-Process -FilePath 'powershell.exe' -ArgumentList $cpoArguments | Out-Null
Wait-ForHttp -Uri 'http://localhost:8081/' -TimeoutSeconds $StartupTimeoutSeconds | Out-Null

Write-Host 'Starting Mock eMSP in a new PowerShell window...' -ForegroundColor Cyan
$emspArguments = "-NoExit -ExecutionPolicy Bypass -Command `"$emspCommand`""
Start-Process -FilePath 'powershell.exe' -ArgumentList $emspArguments | Out-Null
Wait-ForHttp -Uri 'http://localhost:8083/' -TimeoutSeconds $StartupTimeoutSeconds | Out-Null

# Registration runs asynchronously after the listeners start. Poll the eMSP's
# non-secret state endpoint until it publishes the CPO Locations URL.
Write-Host 'Waiting for eMSP registration discovery...' -ForegroundColor Cyan
$registeredState = $null
$deadline = (Get-Date).AddSeconds($StartupTimeoutSeconds)
do {
    try {
        $state = Invoke-RestMethod -Uri 'http://localhost:8083/emsp/state' -TimeoutSec 3
        if (-not [string]::IsNullOrWhiteSpace($state.locations_url)) {
            $registeredState = $state
            break
        }
    }
    catch { }
    Start-Sleep -Seconds 1
} while ((Get-Date) -lt $deadline)

if ($null -eq $registeredState) {
    throw 'The eMSP did not complete/restore registration. Inspect both application windows for the underlying error.'
}

Write-Host "eMSP is registered. CPO Locations endpoint: $($registeredState.locations_url)" -ForegroundColor Green
# The final smoke test exercises the real eMSP-to-CPO data path, not just port health.
Write-Host 'Retrieving CPO Locations through the eMSP...' -ForegroundColor Cyan
$locations = Invoke-RestMethod -Uri 'http://localhost:8083/emsp/locations' -TimeoutSec 20
if ($locations.location_count -lt 1) {
    throw 'The eMSP did not receive any charging Locations.'
}

Write-Host ''
Write-Host 'OCPI demo smoke test passed.' -ForegroundColor Green
Write-Host "Locations received: $($locations.location_count)" -ForegroundColor Green
Write-Host "CPO Swagger:  http://localhost:8081/swagger/index.html"
Write-Host "eMSP Swagger: http://localhost:8083/swagger/index.html"
Write-Host 'The two application windows have been left open for the live demonstration.'
