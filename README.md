<p align="center">
  <img src="ui/icon.png" alt="RiaBrowser Logo" width="96" height="96">
</p>

<h1 align="center">RiaBrowser-go</h1>

<p align="center">
  <strong>100% Portable, Zero-Cache, Multi-Tab Windows WebView2 Browser &amp; Local App Launcher</strong><br>
  <em>Windows için Go, HTML/CSS/JS ve Microsoft Edge WebView2 ile geliştirilmiş %100 taşınabilir, sıfır önbellekli masaüstü tarayıcı</em>
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-GPLv3-blue.svg" alt="License: GPL v3"></a>
  <a href="https://github.com/Riasoftapp/RiaBrowser-go/releases"><img src="https://img.shields.io/github/v/release/Riasoftapp/RiaBrowser-go" alt="GitHub Release"></a>
  <img src="https://img.shields.io/badge/Platform-Windows%2010%2F11%20x64-0078D6.svg" alt="Windows 10/11 x64">
  <img src="https://img.shields.io/badge/Go-CGO__ENABLED%3D0-00ADD8.svg" alt="Go CGO_ENABLED=0">
</p>

---

- **English Documentation:** [README_EN.md](README_EN.md)
- **Türkçe Dokümantasyon:** [README_TR.md](README_TR.md)
- **Changelog:** [CHANGELOG.md](CHANGELOG.md)
- **Contributing:** [CONTRIBUTING.md](CONTRIBUTING.md)
- **License:** [GNU General Public License v3.0 (GPL-3.0)](LICENSE)

## Why RiaBrowser? / Neden RiaBrowser?

RiaBrowser is built for developers, intranet portals, and local web testing workflows where heavyweight browsers get in the way:

- **Single Portable Executable (`~3.8 MB`):** Pure Go (`CGO_ENABLED=0`) + embedded HTML/CSS/JS UI + native Microsoft Edge WebView2. No third-party DLLs, no Windows Registry writes, no `AppData` clutter.
- **Zero-Cache by Design:** Launches with an isolated `%TEMP%\RiaBrowser_<pid>_<ts>` profile and wipes it completely on exit (plus on-demand *Tools → Clear Cache Now*).
- **Hybrid Two-Layer Window:** Classic Win32 menu bar + modern HTML/CSS/JS chrome + separate real WebView2 controller per tab (no `iframe` limitations).
- **Portable Encrypted Password Vault (`RiaVault`):** Credentials are isolated by exact `origin + path` (so multiple `localhost` apps never collide), encrypted with **PBKDF2-HMAC-SHA256 (200k iterations) + AES-256-GCM** plus optional local Windows DPAPI auto-unlock. Includes a multi-account **Account Picker** with badge counter for sites with multiple users.
- **Dev & Test Friendly:**
  - Optional silent self-signed HTTPS bypass (`IgnoreCertificateErrors`, `ShowCertificateWarning`).
  - Suppresses Edge's built-in password prompts (`BrowserPasswordManager = 0`) and page translation popups (`DisableTranslate = 1`).
  - `window.runApp(path, args)` JS-to-Go bridge to launch local Windows applications from trusted dashboards.
- **Multi-Language (`TR` / `EN` + extensible `lang\*.ini`):** Switch live without restarting.

## Screenshots / Ekran Görüntüleri

**Main Window & Multi-Tab Toolbar (with RiaVault 3-account badge)**
![RiaBrowser Main Window](docs/screenshots/riabrowser-main.png)

**RiaVault — Multi-Account Picker**
![RiaBrowser RiaVault Account Picker](docs/screenshots/riabrowser-vault-picker.png)

## Download / İndirme

Download the latest release binaries from **GitHub Releases**:

- **Latest Release (Setup EXE + Portable ZIP):** [GitHub Releases → v1.3.0](https://github.com/Riasoftapp/RiaBrowser-go/releases/latest)
  - `RiaBrowser-v1.3.0-Setup.exe` — WinRAR SFX installer (folder picker + Desktop & Start Menu shortcuts; preserves existing `RiaBrowser.ini` & `RiaBrowser.vault`)
  - `RiaBrowser-v1.3.0-portable.zip` — Extract and run anywhere (also used by built-in auto-updater)

## Quick Build / Hızlı Derleme

```powershell
# Build bin\RiaBrowser.exe
powershell -ExecutionPolicy Bypass -File .\sh\derle.ps1

# Run unit tests
go test -v ./...

# Run live end-to-end WebView2 tests
go test -tags e2e -v -timeout 60s -run TestBrowserEndToEnd .
```

## Requirements / Gereksinimler

- Windows 10 / 11 (64-bit)
- [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/en-us/microsoft-edge/webview2/#download) (pre-installed on modern Windows 10/11)

## License / Lisans

Copyright © 2026 **RiaSoft**.
This project is free software licensed under the **GNU General Public License v3.0** — see [LICENSE](LICENSE) for full terms.
