# RiaBrowser-go — Taşınabilir Tek EXE Derleme Betiği (CGO_ENABLED=0)
$ErrorActionPreference = "Stop"

$env:PATH = "C:\Program Files\Go\bin;$env:USERPROFILE\go\bin;$env:PATH"
$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location -LiteralPath $root

Write-Host "[1/3] Birim testleri calistiriliyor..." -ForegroundColor Cyan
go test -v ./...
if ($LASTEXITCODE -ne 0) { throw "go test basarisiz" }

Write-Host "[2/3] bin\RiaBrowser.exe derleniyor (CGO_ENABLED=0)..." -ForegroundColor Cyan
New-Item -ItemType Directory -Path "bin" -Force | Out-Null
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build -trimpath -buildvcs=false -ldflags="-w -s -H windowsgui" -o bin\RiaBrowser.exe .
if ($LASTEXITCODE -ne 0) { throw "go build basarisiz" }

Write-Host "[3/3] Cikti kontrol ediliyor..." -ForegroundColor Cyan
$exe = Get-Item "bin\RiaBrowser.exe"
$sizeMB = [math]::Round($exe.Length / 1MB, 2)
Write-Host "Tamamlandi: $($exe.FullName) ($sizeMB MB)" -ForegroundColor Green
