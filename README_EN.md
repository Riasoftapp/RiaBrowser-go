# RiaBrowser (Go + HTML/CSS + WebView2)

`RiaBrowser` is a **100% portable**, **zero-cache**, multi-tab Windows web browser and local web application launcher built with **Go**, **HTML/CSS/JS**, and **Microsoft Edge WebView2**.

It compiles into a single standalone `RiaBrowser.exe` with no external third-party DLL dependencies.

## Prerequisites
- Windows 10 / 11 (64-bit)
- **Microsoft Edge WebView2 Runtime**
  - Official download page: https://developer.microsoft.com/en-us/microsoft-edge/webview2/#download
  - Direct Evergreen Bootstrapper: https://go.microsoft.com/fwlink/p/?LinkId=2124703

If WebView2 Runtime is missing, RiaBrowser shows a localized error dialog with the official download links.

## Portable Folder Layout
RiaBrowser never writes to the Windows Registry or `AppData`. All settings and language files stay next to `RiaBrowser.exe`:

```text
RiaBrowser\
├── RiaBrowser.exe      # Single portable executable
├── RiaBrowser.ini      # Auto-generated on first run
└── lang\
    ├── en.ini          # English language file (auto-generated)
    └── tr.ini          # Turkish language file (auto-generated)
```

## Build from Source
With Go installed, run from the project root:

```powershell
powershell -ExecutionPolicy Bypass -File .\sh\derle.ps1
```

Output: `bin\RiaBrowser.exe`

## Features & Shortcuts
- **Classic Windows Menu Bar:** File, View, Starred Sites, Tools, Help
- **Navigation & Address Bar:** Startup Page, Back, Forward, Reload, Address Bar (Enter to navigate), Go, RiaVault Key button (with multi-account count badge + **Account Picker** modal), Quick Star (`★`)
- **Smart Tabs:** Each tab runs its own native WebView2 instance (no `iframe` blocking). Close tabs via the `×` button, middle-click, or tab right-click menu. Closing the last tab resets it to `StartUrl` instead of exiting.
- **Keyboard Shortcuts:**
  - `F5`: Reload active tab
  - `F11`: Toggle borderless fullscreen
  - `Ctrl+T`: New tab
  - `Ctrl+W`: Close active tab
  - `Ctrl+L`: Focus address bar
- **Zero-Cache Mechanism:** Creates a unique `%TEMP%\RiaBrowser_<pid>_<timestamp>` user data directory on startup. *Tools → Clear Cache Now* clears browsing data on demand, and exiting cleanly closes all WebView2 instances and wipes the temporary directory from disk.
- **Command-Line URL:** Launch with `RiaBrowser.exe http://localhost:8080` to open a specific initial URL.

## `RiaBrowser.ini` Reference
```ini
[General]
StartUrl = http://localhost/index.html
SingleTabMode = 1
Language = en
AllowRunApp = 1
IgnoreCertificateErrors = 1
ShowCertificateWarning = 0
DisableTranslate = 1
BrowserPasswordManager = 0
EnableRiaVault = 1
ShowAddressBar = 1
ShowNavigationBar = 1

[Window]
X = 120
Y = 80
Width = 1120
Height = 740
Maximized = 0

[StarredSites]
Site1 = Local Dashboard|http://localhost/index.html
Site2 = Riasoft|https://riasoft.net
Site3 = Paylas24|https://paylas24.com
```

- `SingleTabMode = 1`: Focuses the existing tab if a Starred Site URL is already open (`0` always opens a new tab).
- `AllowRunApp = 1`: Enables the `window.runApp()` local application launcher bridge.
- `IgnoreCertificateErrors = 1`: Bypasses self-signed HTTPS certificate errors without blocking the page.
- `ShowCertificateWarning = 0`: Controls whether a warning banner is shown when a certificate error is bypassed (`0` silent, `1` show warning).
- `DisableTranslate = 1`: Suppresses page translation prompts.
- `BrowserPasswordManager = 0`: Toggles WebView2/Edge built-in password autosave and autofill.
- `EnableRiaVault = 1`: Enables the exact-path portable `RiaBrowser.vault` password vault encrypted with Master Password (`PBKDF2-SHA256` + `AES-256-GCM`) and optional local DPAPI auto-unlock (silent on your PC, unlocks once with Master Password on another Windows PC).

## Multi-Language Customization
Add any new language by placing `<code >.ini` (e.g., `de.ini`) inside `\lang\` with a `[Strings]` section. The Language dropdown in **Tools → Settings (Setup)** automatically discovers all `.ini` files in `\lang\`.

## JavaScript-to-Go Bridge (`window.runApp`)
Every tab automatically exposes `window.runApp(path, optionalArgs)`:

```html
<button onclick="window.runApp('notepad.exe', 'C:\\notes\\demo.txt')">
  Open in Notepad
</button>
<button onclick="window.runApp('C:\\Windows\\System32\\calc.exe', '')">
  Calculator
</button>
```

## License
This project is licensed under the **GNU General Public License v3.0 (GPL-3.0)**. See [LICENSE](LICENSE) for details.
