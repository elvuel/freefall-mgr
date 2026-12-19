# Prepare Windows for freefall-mgr. Idempotent; safe to re-run.
$ErrorActionPreference = "Stop"

Write-Host "arch:    $([Environment]::Is64BitOperatingSystem)"
if (-not (Get-Command go -ErrorAction SilentlyContinue)) { Write-Host "缺 go：先装 Go 工具链"; exit 1 }
Write-Host "go:      $(go version)"
if (-not (Get-Command python -ErrorAction SilentlyContinue)) { Write-Host "缺 python"; exit 1 }
Write-Host "python:  $(python --version)"

# freefall on Windows ships freefall-brain.cmd + freefall-windows.exe under the
# install dir; FindBin looks there. Nothing to build here unless you want a checkout.
$install = @("$env:ProgramFiles\Freefall", "${env:ProgramFiles(x86)}\Freefall", "$env:LOCALAPPDATA\Freefall")
$found = $install | Where-Object { Test-Path (Join-Path $_ "freefall-brain.cmd") }
if ($found) { Write-Host "freefall:  $found" } else { Write-Host "freefall:  未安装（brain/client 需 -brain/-client 指路径）" }

Write-Host "OK"