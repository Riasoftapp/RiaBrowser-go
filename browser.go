//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

const runAppInitScript = `(function() {
  if (typeof window.runApp === 'function') return;
  window.runApp = function(appPath, appArgs) {
    try {
      window.chrome.webview.postMessage(JSON.stringify({
        __riaBridge: 'runApp',
        path: String(appPath || ''),
        args: String(appArgs || '')
      }));
      return true;
    } catch (e) {
      return false;
    }
  };
})();`

const noTranslateInitScript = `(function() {
  try {
    var apply = function() {
      if (document.documentElement) {
        document.documentElement.setAttribute('translate', 'no');
        document.documentElement.classList.add('notranslate');
      }
      if (document.head && !document.querySelector('meta[name="google"][content="notranslate"]')) {
        var m = document.createElement('meta');
        m.name = 'google';
        m.content = 'notranslate';
        document.head.appendChild(m);
      }
    };
    apply();
    document.addEventListener('DOMContentLoaded', apply, { once: true });
  } catch (e) {}
})();`

const riaVaultInitScript = `(function() {
  if (typeof window.__riaVaultFill === 'function') return;

  function findLoginInputs(root) {
    var scope = root || document;
    var passInputs = Array.prototype.slice.call(scope.querySelectorAll('input[type="password"]'));
    var passInput = passInputs.find(function(el) { return !el.disabled && el.offsetParent !== null; }) || passInputs[0] || null;
    if (!passInput) return null;

    var form = passInput.form || scope;
    var candidates = Array.prototype.slice.call(form.querySelectorAll('input'));
    var userInput = null;
    for (var i = 0; i < candidates.length; i++) {
      var inp = candidates[i];
      if (inp === passInput) break;
      var t = (inp.type || 'text').toLowerCase();
      if ((t === 'text' || t === 'email' || t === 'tel' || t === '') && !inp.disabled && !inp.readOnly && inp.offsetParent !== null) {
        userInput = inp;
      }
    }
    return { userInput: userInput, passInput: passInput };
  }

  function setNativeValue(el, val) {
    if (!el) return;
    var desc = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value');
    if (desc && desc.set) {
      desc.set.call(el, val);
    } else {
      el.value = val;
    }
    el.dispatchEvent(new Event('input', { bubbles: true }));
    el.dispatchEvent(new Event('change', { bubbles: true }));
  }

  window.__riaVaultFill = function(username, password) {
    var pair = findLoginInputs(document);
    if (!pair) return false;
    if (pair.userInput && username) setNativeValue(pair.userInput, username);
    if (pair.passInput && password) setNativeValue(pair.passInput, password);
    return true;
  };

  function captureFrom(root) {
    var pair = findLoginInputs(root);
    if (!pair || !pair.passInput || !pair.passInput.value) return;
    var u = pair.userInput ? String(pair.userInput.value || '').trim() : '';
    var p = String(pair.passInput.value || '');
    if (!p) return;
    try {
      window.chrome.webview.postMessage(JSON.stringify({
        __riaBridge: 'vaultCapture',
        url: location.href,
        username: u,
        password: p
      }));
    } catch (e) {}
  }

  document.addEventListener('submit', function(ev) {
    captureFrom(ev.target);
  }, true);
})();`

// BrowserTab represents one real WebView2 tab instance.
type BrowserTab struct {
	ID           int
	URL          string
	Title        string
	CanGoBack    bool
	CanGoForward bool
	Loading      bool
	PendingURL   string
	WV           *WebViewInstance
}

type tabStateDTO struct {
	ID           int    `json:"id"`
	URL          string `json:"url"`
	Title        string `json:"title"`
	CanGoBack    bool   `json:"canGoBack"`
	CanGoForward bool   `json:"canGoForward"`
	Loading      bool   `json:"loading"`
}

type uiStatePayload struct {
	Type               string            `json:"type"`
	Tabs               []tabStateDTO      `json:"tabs"`
	ActiveTabID        int                `json:"activeTabId"`
	Config             AppConfig          `json:"config"`
	Strings            map[string]string  `json:"strings"`
	AvailableLanguages []string           `json:"availableLanguages"`
	VaultStatus        string             `json:"vaultStatus"`
	VaultRememberLocal bool               `json:"vaultRememberLocal"`
	VaultMatches       []VaultPublicEntry `json:"vaultMatches"`
	VaultEntries       []VaultPublicEntry `json:"vaultEntries"`
	Fullscreen         bool               `json:"fullscreen"`
	AppVersion         string            `json:"appVersion"`
	WebView2Version    string            `json:"webView2Version"`
	WebView2Download   string            `json:"webView2Download"`
}

type chromeMessage struct {
	Action        string          `json:"action"`
	URL           string          `json:"url"`
	TabID         int             `json:"tabId"`
	Height        int             `json:"height"`
	Open          bool            `json:"open"`
	Name            string          `json:"name"`
	CurrentPassword string          `json:"currentPassword"`
	Password        string          `json:"password"`
	RememberLocal   bool            `json:"rememberLocal"`
	Config        *AppConfig      `json:"config"`
	Raw           json.RawMessage `json:"raw"`
}

type tabBridgeMessage struct {
	RiaBridge string `json:"__riaBridge"`
	Path      string `json:"path"`
	Args      string `json:"args"`
	URL       string `json:"url"`
	Username  string `json:"username"`
	Password  string `json:"password"`
}

type pendingToast struct {
	Message string
	Level   string
}

// BrowserApp coordinates the main window, classic menu bar, HTML chrome, and multi-tab WebView2 instances.
type BrowserApp struct {
	exeDir          string
	iniPath         string
	userDataDir     string
	initialURL      string
	webView2Version string
	chromeHTML      string

	cfg   AppConfig
	lang  *LangManager
	vault *VaultManager

	hwnd             uintptr
	menuHandle       uintptr
	env              *WebViewEnvironment
	chromeWV         *WebViewInstance
	chromeReady      bool
	pendingToasts    []pendingToast
	pendingVaultSave *VaultEntry
	pendingUpdate    *ReleaseInfo
	updateChecking   bool
	startupUpdateRan bool

	tabs         []*BrowserTab
	activeTabID  int
	nextTabID    int
	chromeHeight int32
	modalOpen    bool

	fullscreen     bool
	prevWinStyle   uintptr
	prevWinRect    winRect
	closing        bool
	dispatchMu     sync.Mutex
	dispatchQueue  []func()
}

var globalApp *BrowserApp

func NewBrowserApp(exeDir, iniPath, userDataDir, initialURL, webView2Version, chromeHTML string, cfg AppConfig, lang *LangManager) *BrowserApp {
	return &BrowserApp{
		exeDir:          exeDir,
		iniPath:         iniPath,
		userDataDir:     userDataDir,
		initialURL:      initialURL,
		webView2Version: webView2Version,
		chromeHTML:      chromeHTML,
		cfg:             cfg,
		lang:            lang,
		vault:           NewVaultManager(filepath.Join(exeDir, "RiaBrowser.vault")),
		nextTabID:       1,
		chromeHeight:    84,
	}
}

func (app *BrowserApp) Run() error {
	globalApp = app

	wndProc := syscall.NewCallback(mainWndProc)
	if err := registerWindowClass("RiaBrowserGoMainWindow", wndProc); err != nil {
		return err
	}

	hwnd, err := createMainWindow(
		"RiaBrowserGoMainWindow",
		app.lang.T("AppTitle"),
		app.cfg.WinX, app.cfg.WinY,
		app.cfg.WinWidth, app.cfg.WinHeight,
	)
	if err != nil {
		return err
	}
	app.hwnd = hwnd

	app.rebuildMenuBar()

	showCmd := uintptr(SW_SHOW)
	if app.cfg.WinMaximized {
		showCmd = SW_SHOWMAXIMIZ
	}
	// Call ShowWindow twice so an inherited STARTF_USESHOWWINDOW (e.g. SW_HIDE from a launcher) never hides the GUI window.
	procShowWindow.Call(hwnd, showCmd)
	procShowWindow.Call(hwnd, showCmd)
	procUpdateWindow.Call(hwnd)

	if err := CreateWebViewEnvironment(app.userDataDir, app.cfg.DisableTranslate, func(env *WebViewEnvironment, envErr error) {
		if envErr != nil {
			showErrorMessageBox(app.lang.T("ErrorTitle"), app.lang.T("ErrorWebView2Missing")+WebView2Download)
			procPostQuitMessage.Call(1)
			return
		}
		app.env = env
		app.initChromeWebView()
	}); err != nil {
		showErrorMessageBox(app.lang.T("ErrorTitle"), app.lang.T("ErrorWebView2Missing")+WebView2Download)
		return err
	}

	runMessageLoop()
	app.cleanupOnExit()
	return nil
}

func (app *BrowserApp) dispatchUI(fn func()) {
	app.dispatchMu.Lock()
	app.dispatchQueue = append(app.dispatchQueue, fn)
	app.dispatchMu.Unlock()
	if app.hwnd != 0 {
		procPostMessageW.Call(app.hwnd, WM_APP_DISPATCH, 0, 0)
	}
}

func (app *BrowserApp) drainDispatchQueue() {
	for {
		app.dispatchMu.Lock()
		if len(app.dispatchQueue) == 0 {
			app.dispatchMu.Unlock()
			return
		}
		fn := app.dispatchQueue[0]
		app.dispatchQueue = app.dispatchQueue[1:]
		app.dispatchMu.Unlock()
		fn()
	}
}

func (app *BrowserApp) initChromeWebView() {
	ev := WebViewEvents{
		OnWebMessage: func(msg string) {
			app.handleChromeMessage(msg)
		},
		OnAcceleratorKey: func(vkey uint32) bool {
			return app.handleShortcut(vkey)
		},
	}

	err := app.env.CreateWebView(app.hwnd, true, ev, func(wv *WebViewInstance, wvErr error) {
		if wvErr != nil {
			showErrorMessageBox(app.lang.T("ErrorTitle"), wvErr.Error())
			procPostQuitMessage.Call(1)
			return
		}
		app.chromeWV = wv
		wv.SetVisible(true)
		app.layout()
		wv.NavigateToString(app.chromeHTML)

		// Open initial tab with StartUrl or CLI argument.
		startTarget := app.cfg.StartUrl
		if app.initialURL != "" {
			startTarget = app.initialURL
		}
		app.openNewTab(NormalizeURL(startTarget), true)
	})
	if err != nil {
		showErrorMessageBox(app.lang.T("ErrorTitle"), err.Error())
		procPostQuitMessage.Call(1)
	}
}

func (app *BrowserApp) rebuildMenuBar() {
	if app.hwnd == 0 {
		return
	}
	oldMenu := app.menuHandle
	if app.fullscreen {
		procSetMenu.Call(app.hwnd, 0)
		app.menuHandle = 0
	} else {
		newMenu := buildClassicMenuBar(app.lang, app.cfg, app.fullscreen)
		procSetMenu.Call(app.hwnd, newMenu)
		app.menuHandle = newMenu
		procDrawMenuBar.Call(app.hwnd)
	}
	if oldMenu != 0 {
		procDestroyMenu.Call(oldMenu)
	}
}

func (app *BrowserApp) layout() {
	if app.hwnd == 0 {
		return
	}
	client := getClientRect(app.hwnd)
	w := client.Right - client.Left
	h := client.Bottom - client.Top
	if w <= 0 || h <= 0 {
		return
	}

	if app.modalOpen {
		if app.chromeWV != nil {
			app.chromeWV.SetBounds(winRect{Left: 0, Top: 0, Right: w, Bottom: h})
			app.chromeWV.SetVisible(true)
		}
		for _, tab := range app.tabs {
			if tab.WV != nil {
				tab.WV.SetVisible(false)
			}
		}
		return
	}

	chromeH := app.chromeHeight
	if chromeH < 32 {
		chromeH = 32
	}
	if chromeH > h {
		chromeH = h
	}

	if app.chromeWV != nil {
		app.chromeWV.SetBounds(winRect{Left: 0, Top: 0, Right: w, Bottom: chromeH})
		app.chromeWV.SetVisible(true)
	}

	pageRect := winRect{Left: 0, Top: chromeH, Right: w, Bottom: h}
	for _, tab := range app.tabs {
		if tab.WV == nil {
			continue
		}
		if tab.ID == app.activeTabID {
			tab.WV.SetBounds(pageRect)
			tab.WV.SetVisible(true)
		} else {
			tab.WV.SetVisible(false)
		}
	}
}

func (app *BrowserApp) notifyPositionChanged() {
	if app.chromeWV != nil {
		app.chromeWV.NotifyParentWindowPositionChanged()
	}
	for _, tab := range app.tabs {
		if tab.WV != nil {
			tab.WV.NotifyParentWindowPositionChanged()
		}
	}
}

func (app *BrowserApp) findTabByID(id int) (*BrowserTab, int) {
	for i, t := range app.tabs {
		if t.ID == id {
			return t, i
		}
	}
	return nil, -1
}

func (app *BrowserApp) activeTab() *BrowserTab {
	t, _ := app.findTabByID(app.activeTabID)
	return t
}

func (app *BrowserApp) openNewTab(targetURL string, activate bool) {
	if app.env == nil || app.closing {
		return
	}
	if targetURL == "" {
		targetURL = NormalizeURL(app.cfg.StartUrl)
	}

	// Never open a duplicate tab if StartUrl is already open in any existing tab.
	startURL := NormalizeURL(app.cfg.StartUrl)
	if len(app.tabs) > 0 && URLsMatch(targetURL, startURL) {
		for _, existing := range app.tabs {
			if URLsMatch(existing.URL, startURL) {
				app.selectTab(existing.ID)
				return
			}
		}
	}

	tab := &BrowserTab{
		ID:         app.nextTabID,
		URL:        targetURL,
		Title:      app.lang.T("TabNew"),
		PendingURL: targetURL,
		Loading:    true,
	}
	app.nextTabID++
	app.tabs = append(app.tabs, tab)
	if activate {
		app.activeTabID = tab.ID
	}
	app.syncUIState()

	ev := WebViewEvents{
		OnWebMessage: func(msg string) {
			app.handleTabBridgeMessage(msg)
		},
		OnSourceChanged: func(url string) {
			tab.URL = url
			app.syncUIState()
		},
		OnTitleChanged: func(title string) {
			trimmed := strings.TrimSpace(title)
			if trimmed != "" && !strings.EqualFold(trimmed, "about:blank") {
				tab.Title = trimmed
			} else if strings.EqualFold(tab.URL, "about:blank") {
				tab.Title = app.lang.T("TabNew")
			}
			app.updateWindowTitle()
			app.syncUIState()
		},
		OnHistoryChanged: func(canBack, canFwd bool) {
			tab.CanGoBack = canBack
			tab.CanGoForward = canFwd
			app.syncUIState()
		},
		OnNavigationStarting: func() {
			tab.Loading = true
			app.syncUIState()
		},
		OnNavigationCompleted: func(_ bool) {
			tab.Loading = false
			if src := tab.WV.GetSource(); src != "" {
				tab.URL = src
			}
			if strings.EqualFold(tab.URL, "about:blank") {
				tab.Title = app.lang.T("TabNew")
			} else if title := tab.WV.GetDocumentTitle(); title != "" && !strings.EqualFold(title, "about:blank") {
				tab.Title = title
			}
			tab.CanGoBack = tab.WV.CanGoBack()
			tab.CanGoForward = tab.WV.CanGoForward()
			app.updateWindowTitle()
			app.syncUIState()
		},
		OnNewWindowRequested: func(url string) bool {
			if url != "" {
				app.openNewTab(url, true)
				return true
			}
			return false
		},
		OnAcceleratorKey: func(vkey uint32) bool {
			return app.handleShortcut(vkey)
		},
		OnCertError: func(requestURI string) bool {
			if !app.cfg.IgnoreCertificateErrors {
				return false
			}
			if app.cfg.ShowCertificateWarning {
				app.showToast(app.lang.T("CertWarning")+": "+requestURI, "warn")
			}
			return true
		},
	}

	_ = app.env.CreateWebView(app.hwnd, false, ev, func(wv *WebViewInstance, err error) {
		if err != nil {
			return
		}
		if app.closing {
			wv.Close()
			return
		}
		// Check if tab was closed before WebView finished initializing.
		if _, idx := app.findTabByID(tab.ID); idx < 0 {
			wv.Close()
			return
		}
		tab.WV = wv
		wv.ApplyPasswordManager(app.cfg.BrowserPasswordManager)
		wv.AddInitScript(runAppInitScript)
		wv.AddInitScript(riaVaultInitScript)
		if app.cfg.DisableTranslate {
			wv.AddInitScript(noTranslateInitScript)
		}
		app.layout()
		if tab.PendingURL != "" {
			wv.Navigate(tab.PendingURL)
			tab.PendingURL = ""
		}
	})
}

func (app *BrowserApp) selectTab(id int) {
	if _, idx := app.findTabByID(id); idx < 0 {
		return
	}
	app.activeTabID = id
	app.layout()
	app.updateWindowTitle()
	app.syncUIState()
}

func (app *BrowserApp) closeTab(id int) {
	tab, idx := app.findTabByID(id)
	if idx < 0 {
		return
	}

	// Per spec: if closing the last tab, reset it to StartUrl rather than exiting.
	if len(app.tabs) == 1 {
		startURL := NormalizeURL(app.cfg.StartUrl)
		tab.URL = startURL
		tab.Title = app.lang.T("TabNew")
		if tab.WV != nil {
			tab.WV.Navigate(startURL)
		} else {
			tab.PendingURL = startURL
		}
		app.updateWindowTitle()
		app.syncUIState()
		return
	}

	if tab.WV != nil {
		tab.WV.Close()
	}
	app.tabs = append(app.tabs[:idx], app.tabs[idx+1:]...)

	if app.activeTabID == id {
		nextIdx := idx
		if nextIdx >= len(app.tabs) {
			nextIdx = len(app.tabs) - 1
		}
		app.activeTabID = app.tabs[nextIdx].ID
	}

	app.layout()
	app.updateWindowTitle()
	app.syncUIState()
}

func (app *BrowserApp) openStarredSite(site StarredSite) {
	target := NormalizeURL(site.URL)
	if target == "" {
		return
	}
	if app.cfg.SingleTabMode {
		for _, tab := range app.tabs {
			if URLsMatch(tab.URL, target) {
				app.selectTab(tab.ID)
				return
			}
		}
	}
	app.openNewTab(target, true)
}

func (app *BrowserApp) openBlankTab() {
	app.openNewTab("about:blank", true)
	if app.chromeWV != nil {
		app.chromeWV.Focus()
		app.sendToChrome(map[string]any{"type": "focusAddressBar"})
	}
}

func (app *BrowserApp) goHome() {
	startURL := NormalizeURL(app.cfg.StartUrl)
	for _, existing := range app.tabs {
		if URLsMatch(existing.URL, startURL) {
			app.selectTab(existing.ID)
			return
		}
	}
	app.navigateActiveTab(startURL)
}

func (app *BrowserApp) navigateActiveTab(rawURL string) {
	url := NormalizeURL(rawURL)
	if url == "" {
		return
	}
	tab := app.activeTab()
	if tab == nil {
		app.openNewTab(url, true)
		return
	}
	tab.URL = url
	if tab.WV != nil {
		tab.WV.Navigate(url)
		tab.WV.Focus()
	} else {
		tab.PendingURL = url
	}
	app.syncUIState()
}

func (app *BrowserApp) toggleFullscreen() {
	app.fullscreen = !app.fullscreen
	setBorderlessFullscreen(app.hwnd, app.fullscreen, &app.prevWinStyle, &app.prevWinRect)
	app.rebuildMenuBar()
	app.layout()
	app.syncUIState()
}

func (app *BrowserApp) clearCacheNow() {
	var target *WebViewInstance
	if t := app.activeTab(); t != nil && t.WV != nil {
		target = t.WV
	} else if app.chromeWV != nil {
		target = app.chromeWV
	}
	if target == nil {
		return
	}
	target.ClearBrowsingDataAll(func() {
		app.dispatchUI(func() {
			app.showToast(app.lang.T("CacheCleared"), "ok")
		})
	})
}

func (app *BrowserApp) handleShortcut(vkey uint32) bool {
	switch vkey {
	case VK_F5:
		if t := app.activeTab(); t != nil && t.WV != nil {
			t.WV.Reload()
		}
		return true
	case VK_F11:
		app.toggleFullscreen()
		return true
	case VK_T:
		if isCtrlPressed() {
			app.openBlankTab()
			return true
		}
	case VK_W:
		if isCtrlPressed() {
			app.closeTab(app.activeTabID)
			return true
		}
	case VK_L:
		if isCtrlPressed() {
			if app.chromeWV != nil {
				app.chromeWV.Focus()
				app.sendToChrome(map[string]any{"type": "focusAddressBar"})
			}
			return true
		}
	}
	return false
}

func (app *BrowserApp) handleMenuCommand(cmdID int) {
	if cmdID >= cmdStarBase && cmdID < cmdStarBase+len(app.cfg.StarredSites) {
		app.openStarredSite(app.cfg.StarredSites[cmdID-cmdStarBase])
		return
	}

	switch cmdID {
	case cmdFileNewTab:
		app.openBlankTab()
	case cmdFileCloseTab:
		app.closeTab(app.activeTabID)
	case cmdFileExit:
		procPostMessageW.Call(app.hwnd, WM_CLOSE, 0, 0)
	case cmdViewFullscreen:
		app.toggleFullscreen()
	case cmdViewAddressBar:
		app.cfg.ShowAddressBar = !app.cfg.ShowAddressBar
		_ = SaveConfig(app.iniPath, app.cfg)
		app.rebuildMenuBar()
		app.syncUIState()
	case cmdViewNavBar:
		app.cfg.ShowNavigationBar = !app.cfg.ShowNavigationBar
		_ = SaveConfig(app.iniPath, app.cfg)
		app.rebuildMenuBar()
		app.syncUIState()
	case cmdToolsSettings:
		app.openModalInChrome("openSettings")
	case cmdToolsClearCache:
		app.clearCacheNow()
	case cmdToolsOpenIni:
		_ = shellExecute("open", "notepad.exe", app.iniPath)
	case cmdHelpCheckUpdate:
		app.checkForUpdatesAsync(true)
	case cmdHelpAbout:
		app.openModalInChrome("openAbout")
	}
}

func (app *BrowserApp) openModalInChrome(modalType string) {
	app.modalOpen = true
	app.layout()
	app.syncUIState()
	app.sendToChrome(map[string]any{"type": modalType})
	if app.chromeWV != nil {
		app.chromeWV.Focus()
	}
}

func (app *BrowserApp) handleChromeMessage(raw string) {
	var msg chromeMessage
	if err := json.Unmarshal([]byte(raw), &msg); err != nil {
		return
	}

	switch msg.Action {
	case "ready":
		app.chromeReady = true
		app.syncUIState()
		for _, pt := range app.pendingToasts {
			app.showToast(pt.Message, pt.Level)
		}
		app.pendingToasts = nil
		if !app.startupUpdateRan {
			app.startupUpdateRan = true
			app.checkForUpdatesAsync(false)
		}
	case "chromeHeight":
		if msg.Height > 0 && int32(msg.Height) != app.chromeHeight {
			app.chromeHeight = int32(msg.Height)
			if !app.modalOpen {
				app.layout()
			}
		}
	case "modalState":
		if app.modalOpen != msg.Open {
			app.modalOpen = msg.Open
			app.layout()
			if !app.modalOpen {
				if t := app.activeTab(); t != nil && t.WV != nil {
					t.WV.Focus()
				}
			}
		}
	case "navigate":
		app.navigateActiveTab(msg.URL)
	case "home":
		app.goHome()
	case "back":
		if t := app.activeTab(); t != nil && t.WV != nil {
			t.WV.GoBack()
		}
	case "forward":
		if t := app.activeTab(); t != nil && t.WV != nil {
			t.WV.GoForward()
		}
	case "reload":
		if t := app.activeTab(); t != nil && t.WV != nil {
			t.WV.Reload()
		}
	case "newTab":
		app.openBlankTab()
	case "selectTab":
		app.selectTab(msg.TabID)
	case "closeTab":
		app.closeTab(msg.TabID)
	case "tabContextMenu":
		if showTabContextMenu(app.hwnd, app.lang.T("MenuTabClose")) {
			app.closeTab(msg.TabID)
		}
	case "addStar":
		name := strings.TrimSpace(msg.Name)
		targetURL := strings.TrimSpace(msg.URL)
		if targetURL == "" {
			if t := app.activeTab(); t != nil {
				targetURL = t.URL
			}
		}
		if name == "" || targetURL == "" {
			return
		}
		updated := false
		for i := range app.cfg.StarredSites {
			if URLsMatch(app.cfg.StarredSites[i].URL, targetURL) {
				app.cfg.StarredSites[i].Name = name
				app.cfg.StarredSites[i].URL = targetURL
				updated = true
				break
			}
		}
		if !updated {
			app.cfg.StarredSites = append(app.cfg.StarredSites, StarredSite{Name: name, URL: targetURL})
		}
		_ = SaveConfig(app.iniPath, app.cfg)
		app.rebuildMenuBar()
		app.syncUIState()
		if updated {
			app.showToast(app.lang.T("StarExists"), "ok")
		} else {
			app.showToast(app.lang.T("StarSaved"), "ok")
		}
	case "saveSettings":
		if msg.Config == nil {
			return
		}
		newCfg := *msg.Config
		// Preserve current window geometry.
		newCfg.WinX = app.cfg.WinX
		newCfg.WinY = app.cfg.WinY
		newCfg.WinWidth = app.cfg.WinWidth
		newCfg.WinHeight = app.cfg.WinHeight
		newCfg.WinMaximized = app.cfg.WinMaximized
		if strings.TrimSpace(newCfg.StartUrl) == "" {
			newCfg.StartUrl = DefaultConfig().StartUrl
		}
		if strings.TrimSpace(newCfg.Language) == "" {
			newCfg.Language = "tr"
		}
		app.cfg = newCfg
		app.lang.Load(app.cfg.Language)
		_ = SaveConfig(app.iniPath, app.cfg)
		for _, tab := range app.tabs {
			if tab.WV != nil {
				tab.WV.ApplyPasswordManager(app.cfg.BrowserPasswordManager)
			}
		}
		app.updateWindowTitle()
		app.rebuildMenuBar()
		app.modalOpen = false
		app.layout()
		app.syncUIState()
		app.showToast(app.lang.T("SettingsSaved"), "ok")
	case "vaultFill":
		if !app.cfg.EnableRiaVault || app.vault == nil {
			return
		}
		tab := app.activeTab()
		if tab == nil || tab.WV == nil {
			return
		}
		var chosen VaultEntry
		var found bool
		if msg.URL != "" {
			chosen, found = app.vault.FindExact(msg.URL, msg.Name)
		}
		if !found {
			matches := app.vault.FindBySiteKey(tab.URL)
			if len(matches) == 0 {
				return
			}
			chosen = matches[0]
			if msg.Name != "" {
				for _, m := range matches {
					if strings.EqualFold(m.Username, msg.Name) {
						chosen = m
						break
					}
				}
			}
		}
		if app.modalOpen {
			app.modalOpen = false
			app.layout()
		}
		uJSON, _ := json.Marshal(chosen.Username)
		pJSON, _ := json.Marshal(chosen.Password)
		tab.WV.Focus()
		tab.WV.Eval(fmt.Sprintf("window.__riaVaultFill && window.__riaVaultFill(%s, %s);", string(uJSON), string(pJSON)))
		app.showToast(app.lang.T("VaultFilled")+" ("+chosen.Username+")", "ok")
	case "vaultSaveAccept":
		if app.pendingVaultSave != nil && app.vault != nil {
			if app.vault.IsLocked() {
				app.openModalInChrome("openVaultUnlock")
				return
			}
			if !app.vault.HasMasterPassword() {
				app.openModalInChrome("openVaultSetMaster")
				return
			}
			_ = app.vault.Upsert(app.pendingVaultSave.SiteKey, app.pendingVaultSave.Username, app.pendingVaultSave.Password)
			app.pendingVaultSave = nil
			app.syncUIState()
			app.showToast(app.lang.T("VaultSaved"), "ok")
		}
	case "vaultSaveDismiss":
		app.pendingVaultSave = nil
	case "vaultUnlock":
		if app.vault == nil {
			return
		}
		if err := app.vault.Unlock(msg.Password, msg.RememberLocal); err != nil {
			app.sendToChrome(map[string]any{
				"type":  "vaultAuthResult",
				"ok":    false,
				"error": app.lang.T("VaultErrWrong"),
			})
			return
		}
		savedPending := false
		if app.pendingVaultSave != nil {
			_ = app.vault.Upsert(app.pendingVaultSave.SiteKey, app.pendingVaultSave.Username, app.pendingVaultSave.Password)
			app.pendingVaultSave = nil
			savedPending = true
		}
		app.modalOpen = false
		app.layout()
		app.syncUIState()
		app.sendToChrome(map[string]any{"type": "vaultAuthResult", "ok": true})
		if savedPending {
			app.showToast(app.lang.T("VaultSaved"), "ok")
		} else {
			app.showToast(app.lang.T("VaultUnlockedMsg"), "ok")
		}
	case "vaultSetMaster":
		if app.vault == nil {
			return
		}
		var err error
		if app.vault.HasMasterPassword() {
			err = app.vault.ChangeMasterPassword(msg.CurrentPassword, msg.Password, msg.RememberLocal)
		} else {
			err = app.vault.SetMasterPassword(msg.Password, msg.RememberLocal)
		}
		if err != nil {
			errMsg := app.lang.T("VaultErrEmpty")
			if err == ErrWrongMasterPassword {
				errMsg = app.lang.T("VaultErrCurrentWrong")
			}
			app.sendToChrome(map[string]any{
				"type":  "vaultAuthResult",
				"ok":    false,
				"error": errMsg,
			})
			return
		}
		savedPending := false
		if app.pendingVaultSave != nil {
			_ = app.vault.Upsert(app.pendingVaultSave.SiteKey, app.pendingVaultSave.Username, app.pendingVaultSave.Password)
			app.pendingVaultSave = nil
			savedPending = true
		}
		app.modalOpen = false
		app.layout()
		app.syncUIState()
		app.sendToChrome(map[string]any{"type": "vaultAuthResult", "ok": true})
		if savedPending {
			app.showToast(app.lang.T("VaultSaved"), "ok")
		} else {
			app.showToast(app.lang.T("VaultMasterSavedMsg"), "ok")
		}
	case "vaultDelete":
		if app.vault != nil && msg.URL != "" {
			_ = app.vault.Delete(msg.URL, msg.Name)
			app.syncUIState()
			app.showToast(app.lang.T("VaultDeleted"), "ok")
		}
	case "applyUpdate":
		app.applyPendingUpdateAsync()
	case "openExternalUrl":
		if msg.URL != "" {
			_ = shellExecute("open", msg.URL, "")
		}
	}
}

func (app *BrowserApp) checkForUpdatesAsync(manual bool) {
	if app.updateChecking {
		return
	}
	app.updateChecking = true
	if manual {
		app.showToast(app.lang.T("UpdateChecking"), "ok")
	}
	go func() {
		rel, err := FetchLatestRelease(RiaBrowserRepo, AppVersion, "-portable.zip")
		app.dispatchUI(func() {
			app.updateChecking = false
			if err != nil {
				if manual {
					app.showToast(app.lang.T("UpdateCheckError")+err.Error(), "err")
				}
				return
			}
			cmp, cmpErr := CompareVersions(rel.Version, AppVersion)
			if cmpErr != nil || cmp <= 0 {
				if manual {
					app.showToast(app.lang.T("UpdateUpToDate")+" (v"+AppVersion+")", "ok")
				}
				return
			}
			app.pendingUpdate = rel
			writable := CheckDirWritable(app.exeDir)
			app.modalOpen = true
			app.layout()
			app.syncUIState()
			app.sendToChrome(map[string]any{
				"type": "openUpdate",
				"update": UpdateCheckResult{
					Available:      true,
					CurrentVersion: AppVersion,
					LatestVersion:  rel.Version,
					ReleaseNotes:   rel.Body,
					HTMLURL:        rel.HTMLURL,
					AssetName:      rel.AssetName,
					DownloadURL:    rel.DownloadURL,
					Sha256:         rel.Sha256,
					Writable:       writable,
				},
			})
			if app.chromeWV != nil {
				app.chromeWV.Focus()
			}
		})
	}()
}

func (app *BrowserApp) applyPendingUpdateAsync() {
	rel := app.pendingUpdate
	if rel == nil {
		return
	}
	if !CheckDirWritable(app.exeDir) {
		targetURL := rel.HTMLURL
		if targetURL == "" {
			targetURL = RiaBrowserReleasesURL
		}
		_ = shellExecute("open", targetURL, "")
		app.showToast(app.lang.T("UpdateNotWritable"), "err")
		return
	}

	app.sendToChrome(map[string]any{
		"type":    "updateStatus",
		"busy":    true,
		"message": app.lang.T("UpdateDownloading"),
	})

	exePath, err := os.Executable()
	if err != nil {
		exePath = filepath.Join(app.exeDir, "RiaBrowser.exe")
	}

	go func() {
		workDir := filepath.Join(os.TempDir(), "RiaBrowserUpdate")
		stagingDir, dlErr := DownloadAndVerifyPortableZip(rel, workDir, "RiaBrowser/"+AppVersion)
		if dlErr != nil {
			app.dispatchUI(func() {
				app.sendToChrome(map[string]any{
					"type":    "updateStatus",
					"busy":    false,
					"error":   app.lang.T("UpdateFailed") + dlErr.Error(),
				})
			})
			return
		}

		launchErr := PrepareAndLaunchUpdater(exePath, stagingDir, []string{"RiaBrowser.ini", "RiaBrowser.vault"})
		app.dispatchUI(func() {
			if launchErr != nil {
				app.sendToChrome(map[string]any{
					"type":  "updateStatus",
					"busy":  false,
					"error": app.lang.T("UpdateFailed") + launchErr.Error(),
				})
				return
			}
			app.saveWindowGeometry()
			procPostMessageW.Call(app.hwnd, WM_CLOSE, 0, 0)
		})
	}()
}

func (app *BrowserApp) handleTabBridgeMessage(raw string) {
	var msg tabBridgeMessage
	if err := json.Unmarshal([]byte(raw), &msg); err != nil {
		return
	}
	if msg.RiaBridge == "vaultCapture" {
		if !app.cfg.EnableRiaVault || app.vault == nil {
			return
		}
		siteKey := NormalizeSiteKey(msg.URL)
		if siteKey == "" || msg.Password == "" {
			return
		}
		if !app.vault.NeedsSave(siteKey, msg.Username, msg.Password) {
			return
		}
		app.pendingVaultSave = &VaultEntry{
			SiteKey:  siteKey,
			Username: msg.Username,
			Password: msg.Password,
		}
		app.sendToChrome(map[string]any{
			"type":     "vaultPrompt",
			"siteKey":  siteKey,
			"username": msg.Username,
		})
		return
	}
	if msg.RiaBridge != "runApp" {
		return
	}
	if !app.cfg.AllowRunApp {
		app.showToast(app.lang.T("RunAppDisabled"), "warn")
		return
	}
	target := strings.TrimSpace(msg.Path)
	if target == "" {
		return
	}
	args := strings.TrimSpace(msg.Args)
	go func() {
		if err := launchLocalApp(target, args); err != nil {
			app.dispatchUI(func() {
				app.showToast(fmt.Sprintf("%s: %s", app.lang.T("RunAppError"), target), "warn")
			})
		}
	}()
}

func launchLocalApp(target, args string) error {
	// Prefer ShellExecute so .exe, .bat, .cmd, .lnk, and associated documents all launch cleanly on Windows.
	if err := shellExecute("open", target, args); err == nil {
		return nil
	}
	var cmd *exec.Cmd
	if args == "" {
		cmd = exec.Command(target)
	} else {
		cmd = exec.Command(target, strings.Fields(args)...)
	}
	return cmd.Start()
}

func (app *BrowserApp) updateWindowTitle() {
	if app.hwnd == 0 {
		return
	}
	base := app.lang.T("AppTitle")
	if t := app.activeTab(); t != nil && strings.TrimSpace(t.Title) != "" {
		setWindowTitle(app.hwnd, t.Title+" - "+base)
		return
	}
	setWindowTitle(app.hwnd, base)
}

func (app *BrowserApp) sendToChrome(payload any) {
	if !app.chromeReady || app.chromeWV == nil {
		return
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return
	}
	app.chromeWV.PostMessage(string(b))
}

func (app *BrowserApp) showToast(message, level string) {
	if !app.chromeReady || app.chromeWV == nil {
		app.pendingToasts = append(app.pendingToasts, pendingToast{Message: message, Level: level})
		return
	}
	app.sendToChrome(map[string]any{
		"type":    "toast",
		"message": message,
		"level":   level,
	})
}

func (app *BrowserApp) syncUIState() {
	if !app.chromeReady || app.chromeWV == nil {
		return
	}
	tabDTOs := make([]tabStateDTO, 0, len(app.tabs))
	for _, t := range app.tabs {
		tabDTOs = append(tabDTOs, tabStateDTO{
			ID:           t.ID,
			URL:          t.URL,
			Title:        t.Title,
			CanGoBack:    t.CanGoBack,
			CanGoForward: t.CanGoForward,
			Loading:      t.Loading,
		})
	}
	var vaultMatches []VaultPublicEntry
	var vaultEntries []VaultPublicEntry
	vaultStatus := "uninitialized"
	vaultRemember := true
	if app.vault != nil {
		vaultStatus = app.vault.Status()
		vaultRemember = app.vault.RememberLocal()
		vaultEntries = app.vault.ListPublic()
		if app.cfg.EnableRiaVault && !app.vault.IsLocked() {
			if active := app.activeTab(); active != nil {
				for _, m := range app.vault.FindBySiteKey(active.URL) {
					vaultMatches = append(vaultMatches, VaultPublicEntry{SiteKey: m.SiteKey, Username: m.Username})
				}
			}
		}
	}

	state := uiStatePayload{
		Type:               "state",
		Tabs:               tabDTOs,
		ActiveTabID:        app.activeTabID,
		Config:             app.cfg,
		Strings:            app.lang.Strings,
		AvailableLanguages: app.lang.AvailableLanguages(),
		VaultStatus:        vaultStatus,
		VaultRememberLocal: vaultRemember,
		VaultMatches:       vaultMatches,
		VaultEntries:       vaultEntries,
		Fullscreen:         app.fullscreen,
		AppVersion:         AppVersion,
		WebView2Version:    app.webView2Version,
		WebView2Download:   WebView2Download,
	}
	app.sendToChrome(state)
}

func (app *BrowserApp) saveWindowGeometry() {
	if app.hwnd == 0 || app.fullscreen || isWindowMinimized(app.hwnd) {
		return
	}
	app.cfg.WinMaximized = isWindowMaximized(app.hwnd)
	if !app.cfg.WinMaximized {
		r := getWindowRect(app.hwnd)
		app.cfg.WinX = int(r.Left)
		app.cfg.WinY = int(r.Top)
		app.cfg.WinWidth = int(r.Right - r.Left)
		app.cfg.WinHeight = int(r.Bottom - r.Top)
	}
	_ = SaveConfig(app.iniPath, app.cfg)
}

func (app *BrowserApp) cleanupOnExit() {
	app.closing = true
	for _, tab := range app.tabs {
		if tab.WV != nil {
			tab.WV.Close()
		}
	}
	app.tabs = nil
	if app.chromeWV != nil {
		app.chromeWV.Close()
		app.chromeWV = nil
	}
	if app.env != nil {
		app.env.Release()
		app.env = nil
	}
	if app.menuHandle != 0 {
		procDestroyMenu.Call(app.menuHandle)
		app.menuHandle = 0
	}

	// Zero-Cache wipe: retry briefly until WebView2 child processes release file handles.
	if app.userDataDir != "" && strings.HasPrefix(filepath.Base(app.userDataDir), "RiaBrowser_") {
		for i := 0; i < 15; i++ {
			if err := os.RemoveAll(app.userDataDir); err == nil {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func mainWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	app := globalApp
	switch msg {
	case WM_SIZE:
		if app != nil {
			app.layout()
		}
		return 0
	case WM_MOVE:
		if app != nil {
			app.notifyPositionChanged()
		}
		return 0
	case WM_GETMINMAX:
		if lParam != 0 {
			mmi := (*minMaxInfo)(unsafePtr(lParam))
			mmi.ptMinTrackSize.X = 520
			mmi.ptMinTrackSize.Y = 360
		}
		return 0
	case WM_COMMAND:
		if app != nil {
			cmdID := int(wParam & 0xFFFF)
			app.handleMenuCommand(cmdID)
		}
		return 0
	case WM_KEYDOWN, WM_SYSKEYDOWN:
		if app != nil && app.handleShortcut(uint32(wParam)) {
			return 0
		}
	case WM_APP_DISPATCH:
		if app != nil {
			app.drainDispatchQueue()
		}
		return 0
	case WM_CLOSE:
		if app != nil {
			app.saveWindowGeometry()
		}
		procDestroyWindow.Call(hwnd)
		return 0
	case WM_DESTROY:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}
