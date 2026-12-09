# Starts Docker Desktop (if needed), brings up the GoTravel stack and makes
# sure the LAN firewall rule exists. Designed to run at user logon.
$ErrorActionPreference = "Continue"

$repo = Split-Path -Parent $PSScriptRoot
$logDir = Join-Path $env:LOCALAPPDATA "GoTravel"
New-Item -ItemType Directory -Force -Path $logDir | Out-Null
$logFile = Join-Path $logDir "startup.log"

function Log([string]$Message) {
    $line = "$(Get-Date -Format o) $Message"
    Write-Host $line
    Add-Content -Path $logFile -Value $line -Encoding UTF8
}

Log "GoTravel startup: begin"

# 1. Start Docker Desktop when it is not running.
$docker = Get-Process "Docker Desktop" -ErrorAction SilentlyContinue
if (-not $docker) {
    $candidates = @(
        (Join-Path $env:LOCALAPPDATA "Programs\DockerDesktop\Docker Desktop.exe"),
        "C:\Program Files\Docker\Docker\Docker Desktop.exe"
    )
    $exe = $candidates | Where-Object { Test-Path $_ } | Select-Object -First 1
    if (-not $exe) {
        Log "ERROR: Docker Desktop.exe was not found"
        exit 1
    }
    Log "starting Docker Desktop: $exe"
    Start-Process -FilePath $exe
} else {
    Log "Docker Desktop is already running"
}

# 2. Wait until the Docker engine answers.
$deadline = (Get-Date).AddSeconds(240)
$ready = $false
while ((Get-Date) -lt $deadline) {
    docker info *> $null
    if ($LASTEXITCODE -eq 0) {
        $ready = $true
        break
    }
    Start-Sleep -Seconds 5
}
if (-not $ready) {
    Log "ERROR: Docker engine did not become ready in 240 seconds"
    exit 1
}
Log "Docker engine is ready"

# 3. Bring up the stack (idempotent).
Set-Location $repo
# cmd /c avoids PowerShell turning docker's progress output on stderr into
# NativeCommandError records.
$compose = cmd /c "docker compose up -d 2>&1"
$composeExit = $LASTEXITCODE
Add-Content -Path $logFile -Value $compose -Encoding UTF8
if ($composeExit -ne 0) {
    Log "ERROR: docker compose up failed with exit code $composeExit"
    exit 1
}
Log "stack started"

# 4. Wait for the API healthcheck.
$deadline = (Get-Date).AddSeconds(180)
$healthy = $false
while ((Get-Date) -lt $deadline) {
    try {
        $r = Invoke-WebRequest -Uri "http://127.0.0.1:8080/health" -UseBasicParsing -TimeoutSec 5
        if ($r.StatusCode -eq 200) {
            $healthy = $true
            break
        }
    } catch {
        # service is still starting
    }
    Start-Sleep -Seconds 5
}
if ($healthy) {
    Log "API is healthy"
} else {
    Log "WARNING: API did not report healthy in 180 seconds"
}

# 5. Ensure the LAN firewall rule and print the phone URL.
& (Join-Path $PSScriptRoot "enable-lan.ps1")
Log "GoTravel startup: done"
