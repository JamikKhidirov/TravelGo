# Registers a Windows logon task that starts Docker Desktop and the GoTravel
# stack, then prints the phone URL. Run once as Administrator.
$ErrorActionPreference = "Stop"

$repo = Split-Path -Parent $PSScriptRoot
$taskName = "GoTravel Stack"
$current = [Security.Principal.WindowsIdentity]::GetCurrent().Name

$action = New-ScheduledTaskAction `
    -Execute "powershell.exe" `
    -Argument "-NoProfile -WindowStyle Hidden -ExecutionPolicy Bypass -File `"$repo\scripts\start-stack.ps1`"" `
    -WorkingDirectory $repo

$trigger = New-ScheduledTaskTrigger -AtLogOn -User $current

$principal = New-ScheduledTaskPrincipal `
    -UserId $current -LogonType Interactive -RunLevel Highest

$settings = New-ScheduledTaskSettingsSet `
    -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -StartWhenAvailable `
    -ExecutionTimeLimit (New-TimeSpan -Minutes 15) `
    -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1)

Register-ScheduledTask `
    -TaskName $taskName `
    -Action $action `
    -Trigger $trigger `
    -Principal $principal `
    -Settings $settings `
    -Description "Start Docker Desktop and the GoTravel stack at logon, expose API on Wi-Fi." `
    -Force | Out-Null

Write-Host "Task '$taskName' registered for $current" -ForegroundColor Green
Write-Host "It will run at the next logon. To run it now:"
Write-Host "  Start-ScheduledTask -TaskName '$taskName'"
Write-Host "To remove it:"
Write-Host "  Unregister-ScheduledTask -TaskName '$taskName' -Confirm:`$false"
