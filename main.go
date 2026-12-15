//go:build windows

package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unsafe"
)

//go:embed ui/index.html ui/styles.css ui/app.js
var uiFS embed.FS

func unsafePtr(v uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&v))
}

func buildEmbeddedChromeHTML() (string, error) {
	htmlBytes, err := uiFS.ReadFile("ui/index.html")
	if err != nil {
		return "", err
	}
	cssBytes, err := uiFS.ReadFile("ui/styles.css")
	if err != nil {
		return "", err
	}
	jsBytes, err := uiFS.ReadFile("ui/app.js")
	if err != nil {
		return "", err
	}

	out := string(htmlBytes)
	out = strings.Replace(out, "/*__INLINE_CSS__*/", string(cssBytes), 1)
	out = strings.Replace(out, "/*__INLINE_JS__*/", string(jsBytes), 1)
	return out, nil
}

func resolveExeDir() string {
	exePath, err := os.Executable()
	if err != nil {
		cwd, _ := os.Getwd()
		return cwd
	}
	return filepath.Dir(exePath)
}

func createTempUserDataDir() (string, error) {
	name := fmt.Sprintf("RiaBrowser_%d_%d", os.Getpid(), time.Now().UnixNano())
	dir := filepath.Join(os.TempDir(), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

func main() {
	runtime.LockOSThread()
	enableDPIAwareness()
	coInitializeSTA()
	defer coUninitialize()

	exeDir := resolveExeDir()
	iniPath := filepath.Join(exeDir, "RiaBrowser.ini")

	cfg, _ := LoadConfig(iniPath)
	lang := NewLangManager(exeDir, cfg.Language)

	// Verify Microsoft Edge WebView2 Runtime is installed before creating UI.
	wv2Version := GetWebView2RuntimeVersion()
	if wv2Version == "" {
		showErrorMessageBox(
			lang.T("ErrorTitle"),
			lang.T("ErrorWebView2Missing")+WebView2Download+"\n\n"+WebView2DirectURL,
		)
		os.Exit(1)
	}

	userDataDir, err := createTempUserDataDir()
	if err != nil {
		showErrorMessageBox(lang.T("ErrorTitle"), err.Error())
		os.Exit(1)
	}

	chromeHTML, err := buildEmbeddedChromeHTML()
	if err != nil {
		showErrorMessageBox(lang.T("ErrorTitle"), err.Error())
		os.Exit(1)
	}

	initialURL := ""
	if len(os.Args) > 1 {
		initialURL = strings.TrimSpace(os.Args[1])
	}

	app := NewBrowserApp(exeDir, iniPath, userDataDir, initialURL, wv2Version, chromeHTML, cfg, lang)
	if err := app.Run(); err != nil {
		showErrorMessageBox(lang.T("ErrorTitle"), err.Error())
		os.Exit(1)
	}
}
