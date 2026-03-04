#Requires -RunAsAdministrator
# syncthat-agent Windows installer
# Generated per-agent by syncthat-admin with embedded certs and config.

param(
    [string]$InstallDir = "C:\Program Files\syncthat",
    [string]$ConfigDir = "C:\ProgramData\syncthat",
    [string]$ServiceName = "syncthat-agent"
)

$ErrorActionPreference = "Stop"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path

Write-Host "=== syncthat-agent Windows installer ===" -ForegroundColor Cyan

# Create directories
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
New-Item -ItemType Directory -Force -Path $ConfigDir | Out-Null
New-Item -ItemType Directory -Force -Path "$ConfigDir\state" | Out-Null

# Install binary
Write-Host "Installing agent binary..."
Copy-Item "$ScriptDir\syncthat-agent.exe" "$InstallDir\syncthat-agent.exe" -Force

# Install certificates
Write-Host "Installing certificates..."
Copy-Item "$ScriptDir\swarm_ca.crt" "$ConfigDir\swarm_ca.crt" -Force
Copy-Item "$ScriptDir\agent.crt" "$ConfigDir\agent.crt" -Force
Copy-Item "$ScriptDir\agent.key" "$ConfigDir\agent.key" -Force

# Restrict key file permissions
$acl = Get-Acl "$ConfigDir\agent.key"
$acl.SetAccessRuleProtection($true, $false)
$rule = New-Object System.Security.AccessControl.FileSystemAccessRule("SYSTEM", "FullControl", "Allow")
$acl.SetAccessRule($rule)
$adminRule = New-Object System.Security.AccessControl.FileSystemAccessRule("Administrators", "FullControl", "Allow")
$acl.SetAccessRule($adminRule)
Set-Acl "$ConfigDir\agent.key" $acl

# Install config
Write-Host "Installing configuration..."
Copy-Item "$ScriptDir\agent.yaml" "$ConfigDir\agent.yaml" -Force

# Install as Windows service
Write-Host "Installing Windows service..."
$existingService = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
if ($existingService) {
    Stop-Service -Name $ServiceName -Force
    & sc.exe delete $ServiceName
    Start-Sleep -Seconds 2
}

& sc.exe create $ServiceName `
    binpath= "`"$InstallDir\syncthat-agent.exe`" --config `"$ConfigDir\agent.yaml`"" `
    start= auto `
    DisplayName= "syncthat File Sync Agent"

& sc.exe description $ServiceName "Decentralized encrypted file sync agent"
& sc.exe failure $ServiceName reset= 86400 actions= restart/5000/restart/10000/restart/30000

Start-Service -Name $ServiceName

Write-Host "=== Installation complete ===" -ForegroundColor Green
Write-Host "Service: Get-Service $ServiceName"
Write-Host "Config: $ConfigDir\agent.yaml"
Write-Host "Logs: Get-WinEvent -LogName Application -FilterXPath '*[System[Provider[@Name=""$ServiceName""]]]'"
