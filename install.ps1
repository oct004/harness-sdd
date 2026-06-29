# flow installer — Windows (PowerShell)
#
# One-liner:
#   iwr -useb https://raw.githubusercontent.com/oct004/harness-sdd/main/install.ps1 | iex
#
# Installs the flow CLI via `go install` and ensures $GOPATH/bin is in PATH.
# Requires Go 1.21+ already installed.

$ErrorActionPreference = "Stop"
$module = "github.com/oct004/harness-sdd/cmd/flow@latest"

Write-Host ""
Write-Host "══ flow installer ══" -ForegroundColor Cyan
Write-Host ""

# 1. Check Go
$go = Get-Command go -ErrorAction SilentlyContinue
if (-not $go) {
    Write-Host "[FAIL] Go is not installed." -ForegroundColor Red
    Write-Host "       Install Go from https://go.dev/dl/ and try again."
    exit 1
}
$goVer = & go version 2>&1
Write-Host "[OK]   $goVer" -ForegroundColor Green

# 2. go install
Write-Host "[...]  go install $module" -ForegroundColor Yellow
$result = & go install $module 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Host "[FAIL] go install failed:" -ForegroundColor Red
    Write-Host "       $result"
    exit 1
}
Write-Host "[OK]   go install completed" -ForegroundColor Green

# 3. Ensure $GOPATH/bin is in PATH
$gopath = & go env GOPATH 2>&1 | Out-String
$gopath = $gopath.Trim()
$binPath = Join-Path $gopath "bin"
if ($env:PATH -notlike "*$binPath*") {
    Write-Host "[...]  adding $binPath to PATH" -ForegroundColor Yellow
    [Environment]::SetEnvironmentVariable(
        "PATH", "$env:PATH;$binPath",
        [EnvironmentVariableTarget]::User
    )
    $env:PATH = "$env:PATH;$binPath"
    Write-Host "[OK]   added to user PATH" -ForegroundColor Green
} else {
    Write-Host "[OK]   $binPath already in PATH" -ForegroundColor Green
}

# 4. Verify
$flow = Get-Command flow -ErrorAction SilentlyContinue
if ($flow) {
    Write-Host "[OK]   flow installed at $($flow.Source)" -ForegroundColor Green
    & flow --version 2>&1 | ForEach-Object { Write-Host "       $_" -ForegroundColor Gray }
} else {
    Write-Host "[WARN] flow not found in PATH — restart your terminal" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "══ done — run 'flow --help' to start ══" -ForegroundColor Cyan
Write-Host ""
