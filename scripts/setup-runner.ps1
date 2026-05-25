#Requires -Version 5.1
<#
.SYNOPSIS
  Register this Windows machine as a GitHub Actions self-hosted runner for wardengate/cli.

.EXAMPLE
  .\scripts\setup-runner.ps1

.EXAMPLE
  .\scripts\setup-runner.ps1 -InstallService
#>
param(
    [string]$Repo = "wardengate/cli",
    [string]$RunnerName = "$env:COMPUTERNAME-wg",
    [string]$Labels = "self-hosted,Windows,X64,wg-build",
    [string]$RunnerDir = "$env:USERPROFILE\actions-runner-wg",
    [switch]$InstallService,
    [switch]$ConfigureOnly
)

$ErrorActionPreference = "Stop"

function Require-Command($name) {
    if (-not (Get-Command $name -ErrorAction SilentlyContinue)) {
        throw "Required command not found: $name"
    }
}

Require-Command gh

Write-Host "==> Fetching runner registration token for $Repo"
$token = gh api "repos/$Repo/actions/runners/registration-token" -X POST --jq .token
if (-not $token) {
    throw "Failed to obtain registration token. Are you logged in? Run: gh auth login"
}

Write-Host "==> Resolving latest actions runner version"
$latest = Invoke-RestMethod -Uri "https://api.github.com/repos/actions/runner/releases/latest"
$asset = $latest.assets | Where-Object { $_.name -eq "actions-runner-win-x64-$($latest.tag_name -replace '^v','').zip" } | Select-Object -First 1
if (-not $asset) {
    throw "Could not find Windows runner asset in latest release"
}

New-Item -ItemType Directory -Force -Path $RunnerDir | Out-Null
$zip = Join-Path $env:TEMP "actions-runner-win-x64.zip"

Write-Host "==> Downloading $($asset.name)"
Invoke-WebRequest -Uri $asset.browser_download_url -OutFile $zip

Write-Host "==> Extracting to $RunnerDir"
Expand-Archive -Path $zip -DestinationPath $RunnerDir -Force

Push-Location $RunnerDir
try {
    Write-Host "==> Configuring runner '$RunnerName' with labels: $Labels"
    & .\config.cmd `
        --url "https://github.com/$Repo" `
        --token $token `
        --name $RunnerName `
        --labels $Labels `
        --unattended `
        --replace

    if ($InstallService -and (Test-Path ".\svc.cmd")) {
        Write-Host "==> Installing and starting Windows service"
        & .\svc.cmd install
        & .\svc.cmd start
        Write-Host "Runner service installed. It will start automatically on boot."
    } elseif ($InstallService) {
        Write-Host "==> svc.cmd not found in this runner version; starting interactively instead"
        Write-Host "==> For persistence, run in a dedicated terminal or use Task Scheduler"
        & .\run.cmd
    } elseif ($ConfigureOnly) {
        Write-Host "==> Runner configured. Start with: cd $RunnerDir; .\run.cmd"
        Write-Host "==> Or install service: cd $RunnerDir; .\svc.cmd install; .\svc.cmd start"
    } else {
        Write-Host "==> Starting runner in interactive mode (Ctrl+C to stop)"
        Write-Host "Tip: re-run with -InstallService to run as a Windows service"
        & .\run.cmd
    }
}
finally {
    Pop-Location
}
