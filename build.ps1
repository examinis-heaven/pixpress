$ErrorActionPreference = "Stop"

Write-Host "==> Memeriksa compiler Go..." -ForegroundColor Cyan
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    $defaultGoBin = "C:\Program Files\Go\bin"
    if (Test-Path (Join-Path $defaultGoBin "go.exe")) {
        $env:Path = "$defaultGoBin;$env:Path"
    } else {
        Write-Host "Compiler Go belum terpasang. Install terlebih dahulu dengan:" -ForegroundColor Red
        Write-Host "  winget install GoLang.Go" -ForegroundColor Yellow
        exit 1
    }
}

$env:CGO_ENABLED = "0"
New-Item -ItemType Directory -Force -Path "dist" | Out-Null

Write-Host "==> Mengunduh dependency (go mod tidy)..." -ForegroundColor Cyan
go mod tidy
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "==> Build Versi CLI (dist\pixpress-cli.exe)..." -ForegroundColor Cyan
go build -ldflags="-s -w" -o "dist\pixpress-cli.exe" ./cmd/cli
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "==> Build Versi GUI (dist\pixpress-gui.exe)..." -ForegroundColor Cyan
go build -ldflags="-s -w -H windowsgui" -o "dist\pixpress-gui.exe" ./cmd/gui
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host ""
Write-Host "Build selesai! Kedua binary standalone tersedia di folder dist\:" -ForegroundColor Green
Get-ChildItem "dist\*.exe" | Format-Table Name, @{Label="Size (MB)"; Expression={[math]::Round($_.Length / 1MB, 2)}} -AutoSize
