# Expose the GoTravel API to phones and other devices on the same Wi-Fi.
# Run this script as Administrator (right click -> Run with PowerShell as admin).
$ErrorActionPreference = "Stop"

$RuleName = "GoTravel API (TCP 8080)"
$Port = 8080

Write-Host "GoTravel LAN setup" -ForegroundColor Cyan

# 1. Find the active LAN address (ignore WSL, Docker and loopback adapters).
$cfg = Get-NetIPConfiguration |
    Where-Object { $_.IPv4DefaultGateway -and $_.IPv4Address } |
    Select-Object -First 1
if (-not $cfg) {
    throw "No active network connection with a default gateway was found."
}
$ip = ($cfg.IPv4Address | Where-Object { $_.IPAddress -notlike "169.254.*" } |
    Select-Object -First 1).IPAddress

Write-Host "LAN address     : $ip"

# 2. Allow inbound TCP 8080 only from the local subnet.
$admin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
if (-not $admin) {
    Write-Warning "Not running as Administrator: the firewall rule was not changed."
    Write-Warning "Open PowerShell as Administrator and run this script again."
} else {
    $rule = Get-NetFirewallRule -DisplayName $RuleName -ErrorAction SilentlyContinue
    if ($rule) {
        Set-NetFirewallRule -DisplayName $RuleName -Enabled True -Action Allow -Profile Any
        Set-NetFirewallRule -DisplayName $RuleName -RemoteAddress LocalSubnet
        Write-Host "Firewall rule    : updated" -ForegroundColor Green
    } else {
        New-NetFirewallRule -DisplayName $RuleName -Direction Inbound -Action Allow `
            -Protocol TCP -LocalPort $Port -Profile Any -RemoteAddress LocalSubnet | Out-Null
        Write-Host "Firewall rule    : created" -ForegroundColor Green
    }
}

# 3. Make sure Docker published the port on all interfaces.
$listener = Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue |
    Where-Object { $_.LocalAddress -eq "0.0.0.0" -or $_.LocalAddress -eq "::" }
if (-not $listener) {
    Write-Warning "Nothing is listening on 0.0.0.0:$Port."
    Write-Warning "Start the stack with: docker compose up -d"
} else {
    Write-Host "Listener         : 0.0.0.0:$Port" -ForegroundColor Green
}

# 4. Check the API through the LAN address.
try {
    $health = Invoke-WebRequest -Uri "http://${ip}:${Port}/health" -UseBasicParsing -TimeoutSec 5
    Write-Host "Health check     : HTTP $($health.StatusCode)" -ForegroundColor Green
} catch {
    Write-Warning "Health check failed: $($_.Exception.Message)"
}

Write-Host ""
Write-Host "Open on your phone (same Wi-Fi):" -ForegroundColor Cyan
Write-Host "  API      http://${ip}:${Port}"
Write-Host "  Swagger  http://${ip}:${Port}/swagger/index.html"
Write-Host "  WebSocket ws://${ip}:${Port}/ws?room=global&name=Phone"
Write-Host ""
Write-Host "If the phone still cannot connect:"
Write-Host "  - phone and PC must be on the same Wi-Fi (not mobile data/VPN)"
Write-Host "  - allow the connection in Windows Firewall when prompted"
Write-Host "  - set the Wi-Fi network profile to Private (optional, extra safety)"
