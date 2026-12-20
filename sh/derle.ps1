# RiaBrowser-go — Taşınabilir Tek EXE Derleme Betiği (CGO_ENABLED=0)
$ErrorActionPreference = "Stop"

$env:PATH = "C:\Program Files\Go\bin;$env:USERPROFILE\go\bin;C:\Users\user\go\bin;C:\myapps\antigravity\profile\go\bin;$env:PATH"
$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location -LiteralPath $root

Write-Host "[1/4] Birim testleri calistiriliyor..." -ForegroundColor Cyan
go test -v ./...
if ($LASTEXITCODE -ne 0) { throw "go test basarisiz" }

Write-Host "[2/4] Windows ikon ve surum bilgisi (.syso) gomuluyor..." -ForegroundColor Cyan
if ((Test-Path "build\windows\icon.ico") -and (Test-Path "build\windows\riabrowser.exe.manifest")) {
    wails3 generate syso -arch amd64 -icon build/windows/icon.ico -manifest build/windows/riabrowser.exe.manifest -info build/windows/info.json -out rsrc_windows_amd64.syso
    if ($LASTEXITCODE -ne 0) { throw "wails3 generate syso basarisiz" }
}

Write-Host "[3/4] bin\RiaBrowser.exe derleniyor (CGO_ENABLED=0)..." -ForegroundColor Cyan
New-Item -ItemType Directory -Path "bin" -Force | Out-Null
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
try {
    go build -trimpath -buildvcs=false -ldflags="-w -s -H windowsgui" -o bin\RiaBrowser.exe .
    if ($LASTEXITCODE -ne 0) { throw "go build basarisiz" }
} finally {
    if (Test-Path "rsrc_windows_amd64.syso") { Remove-Item -Force "rsrc_windows_amd64.syso" }
}

Write-Host "[4/4] Cikti kontrol ediliyor..." -ForegroundColor Cyan
$exe = Get-Item "bin\RiaBrowser.exe"
$sizeMB = [math]::Round($exe.Length / 1MB, 2)
Write-Host "Tamamlandi: $($exe.FullName) ($sizeMB MB)" -ForegroundColor Green
