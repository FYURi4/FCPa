param(
    [string]$Output = "FCPa.exe"
)

$ErrorActionPreference = "Stop"

Write-Host "Building FCPa for Windows..." -ForegroundColor Cyan

go build -tags "desktop,production" -ldflags "-s -w -H windowsgui" -o $Output .

if ($LASTEXITCODE -ne 0) {
    throw "Go build failed with exit code $LASTEXITCODE"
}

Write-Host "Build completed: $Output" -ForegroundColor Green
