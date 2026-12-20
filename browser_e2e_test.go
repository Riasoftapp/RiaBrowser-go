//go:build windows && e2e

package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"
)

var procGetMenu = user32.NewProc("GetMenu")

func startTestSelfSignedHTTPS(t *testing.T, marker1, marker2 string) (*http.Server, string) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := x509.Certificate{
		SerialNumber: big.NewInt(2026),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	tlsLn := tls.NewListener(ln, &tls.Config{
		Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: priv}},
	})

	esc1 := strings.ReplaceAll(marker1, `\`, `\\`)
	esc2 := strings.ReplaceAll(marker2, `\`, `\\`)

	mux := http.NewServeMux()
	mux.HandleFunc("/page1.html", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html><html><head><title>HTTPS Cert OK</title></head><body>
<h1>Self-Signed HTTPS Page</h1>
<script>
if (typeof window.runApp === 'function') {
  window.runApp('cmd.exe', '/c echo RUNAPP_VERIFIED > "%s"');
}
</script></body></html>`, esc1)
	})
	mux.HandleFunc("/blocked_runapp.html", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html><html><head><title>Blocked RunApp</title></head><body>
<script>
if (typeof window.runApp === 'function') {
  window.runApp('cmd.exe', '/c echo SHOULD_NOT_EXIST > "%s"');
}
</script></body></html>`, esc2)
	})
	mux.HandleFunc("/start.html", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><head><title>Start Page</title></head><body><h1>Start</h1></body></html>`)
	})
	mux.HandleFunc("/login.html", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><head><title>Admin Login</title></head><body>
<form id="f" onsubmit="event.preventDefault(); document.title='Submitted:' + document.getElementById('u').value + ':' + document.getElementById('p').value;">
  <input id="u" type="email" name="email" />
  <input id="p" type="password" name="password" />
  <button id="sub" type="submit">Login</button>
</form></body></html>`)
	})

	srv := &http.Server{Handler: mux}
	go srv.Serve(tlsLn)
	return srv, "https://" + ln.Addr().String()
}

func waitUntil(t *testing.T, desc string, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(80 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for: %s", desc)
}

func TestBrowserEndToEnd(t *testing.T) {
	wv2Ver := GetWebView2RuntimeVersion()
	if wv2Ver == "" {
		t.Skip("WebView2 Runtime not installed")
	}

	tmpDir := t.TempDir()
	marker1 := filepath.Join(tmpDir, "runapp_ok.txt")
	marker2 := filepath.Join(tmpDir, "runapp_blocked.txt")
	srv, baseURL := startTestSelfSignedHTTPS(t, marker1, marker2)
	defer srv.Close()

	iniPath := filepath.Join(tmpDir, "RiaBrowser.ini")
	userDataDir, err := createTempUserDataDir()
	if err != nil {
		t.Fatal(err)
	}

	cfg := DefaultConfig()
	cfg.StartUrl = baseURL + "/start.html"
	cfg.Language = "tr"
	cfg.SingleTabMode = true
	cfg.AllowRunApp = true
	cfg.IgnoreCertificateErrors = true
	cfg.WinX = 60
	cfg.WinY = 60
	cfg.WinWidth = 1024
	cfg.WinHeight = 680
	cfg.StarredSites = []StarredSite{
		{Name: "Start Page", URL: baseURL + "/start.html"},
	}
	if err := SaveConfig(iniPath, cfg); err != nil {
		t.Fatal(err)
	}

	lang := NewLangManager(tmpDir, cfg.Language)
	chromeHTML, err := buildEmbeddedChromeHTML()
	if err != nil {
		t.Fatal(err)
	}

	app := NewBrowserApp(tmpDir, iniPath, userDataDir, baseURL+"/page1.html", wv2Ver, chromeHTML, cfg, lang)

	// Capture chrome messages sent by Go (toasts, state) in a thread-safe observer.
	var mu sync.Mutex
	var toasts []string
	var probeResult string
	var probeDone bool

	appDone := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		enableDPIAwareness()
		coInitializeSTA()
		defer coUninitialize()
		appDone <- app.Run()
	}()

	// Wait until chrome and first tab are ready and HTTPS self-signed page loaded.
	waitUntil(t, "self-signed HTTPS page load", 10*time.Second, func() bool {
		var ok bool
		ch := make(chan bool, 1)
		if app.hwnd == 0 {
			return false
		}
		app.dispatchUI(func() {
			tab := app.activeTab()
			ch <- (tab != nil && tab.Title == "HTTPS Cert OK" && app.chromeReady)
		})
		select {
		case ok = <-ch:
		case <-time.After(time.Second):
		}
		return ok
	})
	t.Log("PASS [1/10]: Self-signed HTTPS certificate bypass loaded 'HTTPS Cert OK'")

	// Helper to run JS in chromeWV and read back a JSON result via console/title?
	// Even cleaner: intercept our test probe message from chromeWV!
	runOnUI := func(fn func()) {
		done := make(chan struct{})
		app.dispatchUI(func() {
			defer close(done)
			fn()
		})
		<-done
	}

	// Hook chrome OnWebMessage wrapper to observe our test probe replies without altering normal handling.
	runOnUI(func() {
		orig := app.chromeWV.events.OnWebMessage
		app.chromeWV.events.OnWebMessage = func(msg string) {
			var probe struct {
				TestProbe string `json:"__testProbe"`
				Value     string `json:"value"`
			}
			if json.Unmarshal([]byte(msg), &probe) == nil && probe.TestProbe != "" {
				mu.Lock()
				probeResult = probe.Value
				probeDone = true
				mu.Unlock()
				return
			}
			orig(msg)
		}
	})

	evalChrome := func(jsExpr string) string {
		mu.Lock()
		probeResult = ""
		probeDone = false
		mu.Unlock()
		runOnUI(func() {
			script := fmt.Sprintf(`(function(){ try { var v = (%s); window.chrome.webview.postMessage(JSON.stringify({__testProbe:"ok", value: String(v)})); } catch(e) { window.chrome.webview.postMessage(JSON.stringify({__testProbe:"err", value: "ERR:" + e.message})); } })();`, jsExpr)
			app.chromeWV.Eval(script)
		})
		waitUntil(t, "chrome eval result", 4*time.Second, func() bool {
			mu.Lock()
			defer mu.Unlock()
			return probeDone
		})
		mu.Lock()
		defer mu.Unlock()
		return probeResult
	}

	// Verify no certificate warning toast appeared when ShowCertificateWarning=false (default).
	toastHidden := evalChrome(`document.getElementById('toast-bar').classList.contains('hidden')`)
	if toastHidden != "true" {
		t.Fatalf("expected silent HTTPS bypass with ShowCertificateWarning=false, got toast visible")
	}
	t.Log("PASS [1b/10]: Silent HTTPS bypass verified (ShowCertificateWarning=0, no warning banner)")

	// 2. Verify window.runApp() genuinely executed cmd.exe and wrote marker1.
	waitUntil(t, "window.runApp marker file", 6*time.Second, func() bool {
		b, err := os.ReadFile(marker1)
		return err == nil && strings.Contains(string(b), "RUNAPP_VERIFIED")
	})
	t.Log("PASS [2/10]: window.runApp() launched real local process and created marker file")

	// 3. Test About modal (Help -> About = 1031), check DOM content & close button.
	runOnUI(func() { app.handleMenuCommand(cmdHelpAbout) })
	time.Sleep(250 * time.Millisecond)
	aboutVisible := evalChrome(`!document.getElementById('modal-about').classList.contains('hidden') && document.getElementById('val-about-wv2').textContent`)
	if !strings.Contains(aboutVisible, wv2Ver) {
		t.Fatalf("About modal did not show WebView2 version %q, got %q", wv2Ver, aboutVisible)
	}
	evalChrome(`(document.getElementById('btn-about-close').click(), 'clicked')`)
	waitUntil(t, "About modal closed", 3*time.Second, func() bool {
		var open bool
		runOnUI(func() { open = app.modalOpen })
		return !open
	})
	t.Logf("PASS [3/10]: About modal verified (%s) and closed cleanly", aboutVisible)

	// 4. Test Quick Star modal via Star button click -> save -> verify RiaBrowser.ini.
	evalChrome(`(document.getElementById('btn-star').click(), 'clicked')`)
	waitUntil(t, "Star modal open", 3*time.Second, func() bool {
		var open bool
		runOnUI(func() { open = app.modalOpen })
		return open
	})
	starPrefill := evalChrome(`document.getElementById('star-name-input').value + '|' + document.getElementById('star-url-input').value`)
	if !strings.Contains(starPrefill, "HTTPS Cert OK") || !strings.Contains(starPrefill, "page1.html") {
		t.Fatalf("unexpected Quick Star prefill: %q", starPrefill)
	}
	evalChrome(`(document.getElementById('btn-star-ok').click(), 'saved')`)
	waitUntil(t, "Star saved to RiaBrowser.ini", 4*time.Second, func() bool {
		b, err := os.ReadFile(iniPath)
		return err == nil && strings.Contains(string(b), "HTTPS Cert OK|"+baseURL+"/page1.html")
	})
	t.Log("PASS [4/10]: Quick Star modal opened, prefilled, saved to RiaBrowser.ini")

	// 5. Test Settings modal (Tools -> Settings = 1021): change language to EN, disable AllowRunApp, add site, save.
	runOnUI(func() { app.handleMenuCommand(cmdToolsSettings) })
	time.Sleep(250 * time.Millisecond)
	settingsOpen := evalChrome(`!document.getElementById('modal-settings').classList.contains('hidden')`)
	if settingsOpen != "true" {
		t.Fatalf("Settings modal failed to open")
	}
	evalChrome(`(
		document.getElementById('set-language').value = 'en',
		document.getElementById('set-allow-runapp').checked = false,
		document.getElementById('set-show-cert-warn').checked = true,
		document.getElementById('btn-site-add').click(),
		document.getElementById('site-edit-name').value = 'Added Site',
		document.getElementById('site-edit-url').value = 'http://localhost/added',
		document.getElementById('btn-site-apply').click(),
		document.getElementById('btn-settings-save').click(),
		'saved'
	)`)
	waitUntil(t, "Settings saved & language switched to en", 4*time.Second, func() bool {
		var ok bool
		runOnUI(func() {
			ok = !app.modalOpen && app.cfg.Language == "en" && !app.cfg.AllowRunApp && app.cfg.ShowCertificateWarning && len(app.cfg.StarredSites) == 3
		})
		return ok
	})
	goBtnText := evalChrome(`document.getElementById('btn-go').textContent`)
	if goBtnText != "Go" {
		t.Fatalf("expected English UI button 'Go', got %q", goBtnText)
	}
	t.Log("PASS [5/10]: Settings modal saved (Language->EN, AllowRunApp->0, StarredSite added, UI reloaded live)")

	// Verify AllowRunApp=0 actually blocks window.runApp().
	runOnUI(func() { app.navigateActiveTab(baseURL + "/blocked_runapp.html") })
	waitUntil(t, "blocked_runapp page loaded", 6*time.Second, func() bool {
		var ok bool
		runOnUI(func() {
			tab := app.activeTab()
			ok = tab != nil && tab.Title == "Blocked RunApp"
		})
		return ok
	})
	time.Sleep(500 * time.Millisecond)
	if _, err := os.Stat(marker2); err == nil {
		t.Fatalf("AllowRunApp=0 failed: marker2 was created despite being disabled")
	}
	t.Log("PASS [5b/10]: AllowRunApp=0 verified (blocked window.runApp cleanly)")

	// 6. Test F11 Fullscreen toggle (enter + verify monitor size & menu hidden + restore).
	var rectBefore, rectFS, rectAfter winRect
	var menuBefore, menuFS, menuAfter uintptr
	var monRect winRect
	runOnUI(func() {
		rectBefore = getWindowRect(app.hwnd)
		menuBefore, _, _ = procGetMenu.Call(app.hwnd)
		monRect = getMonitorRect(app.hwnd)
		app.handleShortcut(VK_F11)
	})
	time.Sleep(250 * time.Millisecond)
	runOnUI(func() {
		rectFS = getWindowRect(app.hwnd)
		menuFS, _, _ = procGetMenu.Call(app.hwnd)
		app.handleShortcut(VK_F11)
	})
	time.Sleep(250 * time.Millisecond)
	runOnUI(func() {
		rectAfter = getWindowRect(app.hwnd)
		menuAfter, _, _ = procGetMenu.Call(app.hwnd)
	})
	if menuBefore == 0 || menuFS != 0 || menuAfter == 0 {
		t.Fatalf("F11 menu toggle mismatch: before=%d fs=%d after=%d", menuBefore, menuFS, menuAfter)
	}
	if (rectFS.Right-rectFS.Left) != (monRect.Right-monRect.Left) || (rectFS.Bottom-rectFS.Top) != (monRect.Bottom-monRect.Top) {
		t.Fatalf("F11 fullscreen rect %+v != monitor %+v", rectFS, monRect)
	}
	if (rectAfter.Right-rectAfter.Left) != (rectBefore.Right-rectBefore.Left) {
		t.Fatalf("F11 restore width mismatch: before=%+v after=%+v", rectBefore, rectAfter)
	}
	t.Logf("PASS [6/10]: F11 fullscreen entered (%dx%d, menu hidden) and restored (%dx%d, menu restored)",
		rectFS.Right-rectFS.Left, rectFS.Bottom-rectFS.Top,
		rectAfter.Right-rectAfter.Left, rectAfter.Bottom-rectAfter.Top)

	// 7. Test Smart Tabs: New Tab opens blank page (about:blank), Home opens StartUrl, SingleTabMode avoids duplicates, Middle-click closes tab, Last-tab resets to StartUrl.
	runOnUI(func() { app.handleMenuCommand(cmdFileNewTab) })
	waitUntil(t, "Tab 2 blank page opened", 6*time.Second, func() bool {
		var ok bool
		runOnUI(func() {
			tab := app.activeTab()
			ok = len(app.tabs) == 2 && tab != nil && strings.EqualFold(tab.URL, "about:blank") && !tab.Loading
		})
		return ok
	})
	urlBarOnBlank := evalChrome(`document.getElementById('url-input').value`)
	if urlBarOnBlank != "" {
		t.Fatalf("expected empty address bar on new blank tab, got %q", urlBarOnBlank)
	}

	// Click Home button on blank Tab 2 -> loads StartUrl ("Start Page").
	evalChrome(`(document.getElementById('btn-home').click(), 'home_clicked')`)
	waitUntil(t, "Home button loaded Start Page on Tab 2", 6*time.Second, func() bool {
		var ok bool
		runOnUI(func() { ok = len(app.tabs) == 2 && app.activeTab().Title == "Start Page" })
		return ok
	})

	// Switch back to Tab 1, click Home button again -> must focus existing StartUrl Tab 2 without duplicating.
	runOnUI(func() { app.selectTab(app.tabs[0].ID) })
	evalChrome(`(document.getElementById('btn-home').click(), 'home_clicked')`)
	waitUntil(t, "Home button focused existing Start Page tab", 4*time.Second, func() bool {
		var ok bool
		runOnUI(func() { ok = len(app.tabs) == 2 && app.activeTab().Title == "Start Page" })
		return ok
	})

	// Switch back to Tab 1, then click Starred Site 0 ("Start Page") -> SingleTabMode=1 must focus Tab 2 instead of opening Tab 3.
	runOnUI(func() {
		app.selectTab(app.tabs[0].ID)
		app.handleMenuCommand(cmdStarBase + 0)
	})
	var tabCountAfterStar int
	var activeAfterStar string
	runOnUI(func() {
		tabCountAfterStar = len(app.tabs)
		activeAfterStar = app.activeTab().Title
	})
	if tabCountAfterStar != 2 || activeAfterStar != "Start Page" {
		t.Fatalf("SingleTabMode failed: tabs=%d active=%q", tabCountAfterStar, activeAfterStar)
	}
	t.Log("PASS [7a/10]: Blank New Tab (about:blank) + Home load/focus + SingleTabMode verified")

	// Middle-click Tab 2 in Chrome DOM (auxclick button=1).
	evalChrome(`(document.querySelectorAll('.tab-item')[1].dispatchEvent(new MouseEvent('auxclick', {button: 1, bubbles: true})), 'midclicked')`)
	waitUntil(t, "Tab 2 closed by middle-click", 4*time.Second, func() bool {
		var ok bool
		runOnUI(func() { ok = len(app.tabs) == 1 })
		return ok
	})
	t.Log("PASS [7b/10]: Tab middle-click closed Tab 2 cleanly")

	// Verify tab right-click contextmenu wiring & last-tab close resets to StartUrl instead of exiting.
	// Navigate Tab 1 back to page1.html first so we observe it resetting to Start Page.
	runOnUI(func() { app.navigateActiveTab(baseURL + "/page1.html") })
	waitUntil(t, "Tab 1 navigated to page1", 6*time.Second, func() bool {
		var ok bool
		runOnUI(func() { ok = app.activeTab().Title == "HTTPS Cert OK" })
		return ok
	})
	runOnUI(func() { app.handleMenuCommand(cmdFileCloseTab) })
	waitUntil(t, "Last tab reset to StartUrl", 6*time.Second, func() bool {
		var ok bool
		runOnUI(func() {
			ok = len(app.tabs) == 1 && app.activeTab().Title == "Start Page"
		})
		return ok
	})
	t.Log("PASS [7c/10]: Closing last tab kept app alive and reset tab to StartUrl")

	// 8. Test View menu toggles independently (all 4 combinations of ShowNavigationBar x ShowAddressBar).
	// Case A: Nav=0, Addr=1 -> nav-controls hidden, address-group visible, nav-bar still visible!
	runOnUI(func() { app.handleMenuCommand(cmdViewNavBar) })
	time.Sleep(200 * time.Millisecond)
	visA := evalChrome(`[
		document.getElementById('nav-controls').classList.contains('hidden'),
		document.getElementById('address-group').classList.contains('hidden'),
		document.getElementById('nav-bar').classList.contains('hidden')
	].join(',')`)
	if visA != "true,false,false" {
		t.Fatalf("Nav=0,Addr=1 mismatch: expected true,false,false got %q", visA)
	}
	// Case B: Nav=0, Addr=0 -> entire nav-bar hidden!
	runOnUI(func() { app.handleMenuCommand(cmdViewAddressBar) })
	time.Sleep(200 * time.Millisecond)
	visB := evalChrome(`document.getElementById('nav-bar').classList.contains('hidden')`)
	if visB != "true" {
		t.Fatalf("Nav=0,Addr=0 expected nav-bar hidden, got %q", visB)
	}
	// Case C: Nav=1, Addr=0 -> nav-controls visible, address-group hidden, nav-bar visible!
	runOnUI(func() { app.handleMenuCommand(cmdViewNavBar) })
	time.Sleep(200 * time.Millisecond)
	visC := evalChrome(`[
		document.getElementById('nav-controls').classList.contains('hidden'),
		document.getElementById('address-group').classList.contains('hidden'),
		document.getElementById('nav-bar').classList.contains('hidden')
	].join(',')`)
	if visC != "false,true,false" {
		t.Fatalf("Nav=1,Addr=0 mismatch: expected false,true,false got %q", visC)
	}
	// Restore Nav=1, Addr=1
	runOnUI(func() { app.handleMenuCommand(cmdViewAddressBar) })
	time.Sleep(150 * time.Millisecond)
	t.Log("PASS [8/10]: View -> ShowNavigationBar & ShowAddressBar independent 4-state visibility verified")

	// 9. Test Clear Cache Now (Tools -> Clear Cache = 1022).
	runOnUI(func() { app.handleMenuCommand(cmdToolsClearCache) })
	waitUntil(t, "Clear Cache toast shown", 5*time.Second, func() bool {
		txt := evalChrome(`document.getElementById('toast-bar').textContent`)
		return strings.Contains(txt, "cache cleared")
	})
	t.Log("PASS [9/10]: Tools -> Clear Cache Now completed and notified UI")

	// 9b. Test RiaVault live capture -> save bar -> Master Password setup modal -> Key fill button + DisableTranslate DOM attribute.
	runOnUI(func() { app.navigateActiveTab(baseURL + "/login.html") })
	waitUntil(t, "login.html loaded", 6*time.Second, func() bool {
		var ok bool
		runOnUI(func() { ok = app.activeTab() != nil && app.activeTab().Title == "Admin Login" })
		return ok
	})
	// Fill form and submit inside page -> triggers vaultCapture -> chrome #vault-bar appears.
	runOnUI(func() {
		app.activeTab().WV.Eval(`document.getElementById('u').value='alice@example.local'; document.getElementById('p').value='1234'; document.getElementById('sub').click();`)
	})
	waitUntil(t, "RiaVault save prompt bar visible", 5*time.Second, func() bool {
		return evalChrome(`!document.getElementById('vault-bar').classList.contains('hidden')`) == "true"
	})
	// Clicking Save on an uninitialized vault opens the Master Password setup modal first.
	evalChrome(`(document.getElementById('btn-vault-save').click(), 'saved')`)
	waitUntil(t, "Master Password setup modal visible", 4*time.Second, func() bool {
		return evalChrome(`!document.getElementById('modal-vault-auth').classList.contains('hidden')`) == "true"
	})
	evalChrome(`(
		document.getElementById('vault-auth-pass').value = 'TestMaster#2026',
		document.getElementById('vault-auth-confirm').value = 'TestMaster#2026',
		document.getElementById('vault-auth-remember').checked = true,
		document.getElementById('btn-vault-auth-ok').click(),
		'master_set'
	)`)
	waitUntil(t, "RiaVault Key button visible after master password set", 6*time.Second, func() bool {
		return evalChrome(`!document.getElementById('btn-vault').classList.contains('hidden')`) == "true"
	})
	// Clear inputs in page, click Key button in Chrome, verify exact credentials were filled!
	runOnUI(func() {
		app.activeTab().WV.Eval(`document.getElementById('u').value=''; document.getElementById('p').value=''; document.title='Cleared';`)
	})
	waitUntil(t, "login inputs cleared", 3*time.Second, func() bool {
		var ok bool
		runOnUI(func() { ok = app.activeTab().Title == "Cleared" })
		return ok
	})
	evalChrome(`(document.getElementById('btn-vault').click(), 'filled')`)
	time.Sleep(250 * time.Millisecond)
	runOnUI(func() {
		app.activeTab().WV.Eval(`document.title = 'Filled:' + document.getElementById('u').value + ':' + document.getElementById('p').value + ':tr=' + document.documentElement.getAttribute('translate');`)
	})
	waitUntil(t, "RiaVault filled inputs & notranslate verified", 4*time.Second, func() bool {
		var ok bool
		runOnUI(func() { ok = app.activeTab().Title == "Filled:alice@example.local:1234:tr=no" })
		return ok
	})

	// Add a 2nd account on the same login page -> clicking Key button must open Account Picker modal -> select 2nd user!
	runOnUI(func() {
		_ = app.vault.Upsert(baseURL+"/login.html", "editor", "editor99")
		app.syncUIState()
		app.activeTab().WV.Eval(`document.getElementById('u').value=''; document.getElementById('p').value=''; document.title='Cleared2';`)
	})
	waitUntil(t, "vault badge shows 2 accounts", 4*time.Second, func() bool {
		return evalChrome(`document.getElementById('vault-badge').textContent`) == "2"
	})
	evalChrome(`(document.getElementById('btn-vault').click(), 'picker_open')`)
	waitUntil(t, "RiaVault Account Picker modal visible", 4*time.Second, func() bool {
		return evalChrome(`!document.getElementById('modal-vault-picker').classList.contains('hidden')`) == "true"
	})
	evalChrome(`(Array.from(document.querySelectorAll('#picker-match-list .picker-row')).find(r => r.textContent.includes('editor')).click(), 'picked_editor')`)
	time.Sleep(250 * time.Millisecond)
	runOnUI(func() {
		app.activeTab().WV.Eval(`document.title = 'Picked:' + document.getElementById('u').value + ':' + document.getElementById('p').value;`)
	})
	waitUntil(t, "RiaVault picker filled 2nd account (editor)", 4*time.Second, func() bool {
		var ok bool
		runOnUI(func() { ok = app.activeTab().Title == "Picked:editor:editor99" })
		return ok
	})
	t.Log("PASS [9b/10]: RiaVault Master Password + 1-click fill + multi-account Picker (editor) + DisableTranslate verified")

	// 10. Graceful exit + Zero-Cache temporary folder complete removal.
	_ = toasts
	_ = unsafe.Pointer(nil)
	procPostMessageW.Call(app.hwnd, WM_CLOSE, 0, 0)
	select {
	case runErr := <-appDone:
		if runErr != nil {
			t.Fatalf("app.Run returned error: %v", runErr)
		}
	case <-time.After(8 * time.Second):
		t.Fatalf("app did not exit cleanly after WM_CLOSE")
	}

	if _, err := os.Stat(userDataDir); !os.IsNotExist(err) {
		t.Fatalf("Zero-Cache directory was not wiped on exit: %s", userDataDir)
	}
	t.Log("PASS [10/10]: Clean exit (code 0) + Zero-Cache temp directory 100% wiped")
}
