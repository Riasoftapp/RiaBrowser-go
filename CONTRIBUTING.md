# Contributing to RiaBrowser-go / RiaBrowser-go'ya Katkı Sağlama

Thank you for your interest in contributing to **RiaBrowser-go**!

## Development Prerequisites
- Windows 10 / 11 (64-bit)
- Go 1.24+ (`CGO_ENABLED=0`)
- [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/en-us/microsoft-edge/webview2/#download)
- Optional: `wails3` CLI (only needed when regenerating Windows `.syso` icon/version resources) and WinRAR (only needed for building the SFX installer via `sh\kurulum-olustur.ps1`)

## Building and Testing
```powershell
# Build portable executable (bin\RiaBrowser.exe)
powershell -ExecutionPolicy Bypass -File .\sh\derle.ps1

# Run unit tests
go test -v ./...

# Run live end-to-end WebView2 test suite
go test -tags e2e -v -timeout 60s -run TestBrowserEndToEnd .
```

## Coding Guidelines
- Keep all Go identifiers, comments, and `RiaBrowser.ini` keys in English.
- Place user-facing UI strings in `lang.go` (`lang\tr.ini` and `lang\en.ini`).
- Preserve the **100% portable** and **zero-cache** principles (no Registry writes, no `AppData` writes, clean `%TEMP%\RiaBrowser_*` removal on exit).
- Never commit personal credentials, private URLs, or `RiaBrowser.vault` files.

## Submitting Changes
1. Fork the repository and create a feature or fix branch.
2. Make focused, well-tested changes and verify `go test -v ./...` passes.
3. Open a Pull Request clearly describing the problem and solution.

## License
By contributing, you agree that your contributions will be licensed under the **GNU General Public License v3.0** (`LICENSE`).
