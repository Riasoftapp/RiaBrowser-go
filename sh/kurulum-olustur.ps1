# RiaBrowser-go — WinRAR SFX Kurulum (Setup) ve Taşınabilir ZIP Üretim Betiği
param(
    [string]$Version = "1.2.2",
    [switch]$SkipBuild
)

$ErrorActionPreference = "Stop"

$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location -LiteralPath $root

$winrar = "C:\Program Files\WinRAR\WinRAR.exe"
$commentFile = Join-Path $root "build\setup\sfx-comment.txt"
$iconFile = Join-Path $root "build\windows\icon.ico"

if (-not (Test-Path -LiteralPath $winrar)) { throw "WinRAR bulunamadi: $winrar" }

if (-not $SkipBuild) {
    Write-Host "[1/4] Guncel bin\RiaBrowser.exe derleniyor..." -ForegroundColor Cyan
    powershell -ExecutionPolicy Bypass -File (Join-Path $root "sh\derle.ps1")
    if ($LASTEXITCODE -ne 0) { throw "derle.ps1 basarisiz" }
}

$exePath = Join-Path $root "bin\RiaBrowser.exe"
if (-not (Test-Path -LiteralPath $exePath)) { throw "bin\RiaBrowser.exe bulunamadi" }

Write-Host "[2/4] Temiz paket klasoru hazirlaniyor..." -ForegroundColor Cyan
$stageDir = Join-Path $env:TEMP ("riabrowser_stage_" + [guid]::NewGuid().ToString("N").Substring(0, 8))
New-Item -ItemType Directory -Path $stageDir -Force | Out-Null

$distDir = Join-Path $root "dist"
New-Item -ItemType Directory -Path $distDir -Force | Out-Null

$setupOut = Join-Path $distDir ("RiaBrowser-v" + $Version + "-Setup.exe")
$zipOut   = Join-Path $distDir ("RiaBrowser-v" + $Version + "-portable.zip")
if (Test-Path -LiteralPath $setupOut) { Remove-Item -LiteralPath $setupOut -Force }
if (Test-Path -LiteralPath $zipOut)   { Remove-Item -LiteralPath $zipOut -Force }

try {
    # Yalniz uygulama ve dokumanlar paketlenir; mevcut RiaBrowser.ini / RiaBrowser.vault ezilmez.
    Copy-Item -LiteralPath $exePath -Destination $stageDir
    if (Test-Path -LiteralPath (Join-Path $root "README_TR.md")) {
        Copy-Item -LiteralPath (Join-Path $root "README_TR.md") -Destination $stageDir
    }
    if (Test-Path -LiteralPath (Join-Path $root "README_EN.md")) {
        Copy-Item -LiteralPath (Join-Path $root "README_EN.md") -Destination $stageDir
    }
    if (Test-Path -LiteralPath (Join-Path $root "LICENSE")) {
        Copy-Item -LiteralPath (Join-Path $root "LICENSE") -Destination $stageDir
    }

    Write-Host "[3/4] Tasinabilir ZIP olusturuluyor..." -ForegroundColor Cyan
    Compress-Archive -Path (Join-Path $stageDir "*") -DestinationPath $zipOut -CompressionLevel Optimal -Force

    Write-Host "[4/4] WinRAR SFX Kurulum (Setup) olusturuluyor..." -ForegroundColor Cyan
    $argLine = 'a -ep1 -m5 -y -ibck -scfc -sfxDefault.SFX'
    if (Test-Path -LiteralPath $iconFile) {
        $argLine += (' "-iicon' + $iconFile + '"')
    }
    $argLine += (' "-z' + $commentFile + '"')
    $argLine += (' "' + $setupOut + '"')
    $argLine += (' "' + (Join-Path $stageDir "*") + '"')

    $proc = Start-Process -FilePath $winrar -ArgumentList $argLine -Wait -PassThru
    if ($proc.ExitCode -ne 0) {
        throw "WinRAR SFX olusturma basarisiz (cikis kodu: $($proc.ExitCode))"
    }
} finally {
    if (Test-Path -LiteralPath $stageDir) {
        Remove-Item -LiteralPath $stageDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}

$sItem = Get-Item -LiteralPath $setupOut
$zItem = Get-Item -LiteralPath $zipOut
Write-Host ("Setup EXE : {0} ({1} MB)" -f $sItem.FullName, [math]::Round($sItem.Length / 1MB, 2)) -ForegroundColor Green
Write-Host ("Portable  : {0} ({1} MB)" -f $zItem.FullName, [math]::Round($zItem.Length / 1MB, 2)) -ForegroundColor Green
