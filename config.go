package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	AppName           = "RiaBrowser"
	AppVersion        = "1.3.0"
	WebView2Download  = "https://developer.microsoft.com/en-us/microsoft-edge/webview2/#download"
	WebView2DirectURL = "https://go.microsoft.com/fwlink/p/?LinkId=2124703"
)

// StarredSite represents a single bookmark entry in [StarredSites].
type StarredSite struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// AppConfig holds all portable settings persisted in RiaBrowser.ini.
type AppConfig struct {
	StartUrl                string        `json:"startUrl"`
	SingleTabMode           bool          `json:"singleTabMode"`
	Language                string        `json:"language"`
	AllowRunApp             bool          `json:"allowRunApp"`
	IgnoreCertificateErrors bool          `json:"ignoreCertificateErrors"`
	ShowCertificateWarning  bool          `json:"showCertificateWarning"`
	DisableTranslate        bool          `json:"disableTranslate"`
	BrowserPasswordManager  bool          `json:"browserPasswordManager"`
	EnableRiaVault          bool          `json:"enableRiaVault"`
	ShowAddressBar          bool          `json:"showAddressBar"`
	ShowNavigationBar       bool          `json:"showNavigationBar"`
	WinX                    int           `json:"winX"`
	WinY                    int           `json:"winY"`
	WinWidth                int           `json:"winWidth"`
	WinHeight               int           `json:"winHeight"`
	WinMaximized            bool          `json:"winMaximized"`
	StarredSites            []StarredSite `json:"starredSites"`
	SessionTabs             []string      `json:"-"`
	SessionActiveTab        int           `json:"-"`
}

// DefaultConfig returns the initial configuration used when RiaBrowser.ini is absent.
func DefaultConfig() AppConfig {
	return AppConfig{
		StartUrl:                "http://localhost/index.html",
		SingleTabMode:           true,
		Language:                "tr",
		AllowRunApp:             true,
		IgnoreCertificateErrors: true,
		ShowCertificateWarning:  false,
		DisableTranslate:        true,
		BrowserPasswordManager:  false,
		EnableRiaVault:          true,
		ShowAddressBar:          true,
		ShowNavigationBar:       true,
		WinX:                    -1,
		WinY:                    -1,
		WinWidth:                1120,
		WinHeight:               740,
		WinMaximized:            false,
		StarredSites: []StarredSite{
			{Name: "Local Dashboard", URL: "http://localhost/index.html"},
			{Name: "Riasoft", URL: "https://riasoft.net"},
			{Name: "Paylas24", URL: "https://paylas24.com"},
		},
	}
}

type iniEntry struct {
	Key   string
	Value string
}

// parseINI reads a UTF-8 INI file (handling optional UTF-8 BOM) into ordered sections.
func parseINI(path string) (map[string][]iniEntry, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	sections := make(map[string][]iniEntry)
	currentSection := ""
	scanner := bufio.NewScanner(file)
	firstLine := true

	for scanner.Scan() {
		line := scanner.Text()
		if firstLine {
			line = strings.TrimPrefix(line, "\uFEFF")
			firstLine = false
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			currentSection = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		idx := strings.Index(line, "=")
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		sections[currentSection] = append(sections[currentSection], iniEntry{Key: key, Value: val})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return sections, nil
}

func getINIString(sections map[string][]iniEntry, section, key, fallback string) string {
	for _, entry := range sections[section] {
		if strings.EqualFold(entry.Key, key) {
			return entry.Value
		}
	}
	return fallback
}

func getINIBool(sections map[string][]iniEntry, section, key string, fallback bool) bool {
	val := getINIString(sections, section, key, "")
	if val == "" {
		return fallback
	}
	return val == "1" || strings.EqualFold(val, "true")
}

func getINIInt(sections map[string][]iniEntry, section, key string, fallback int) int {
	val := getINIString(sections, section, key, "")
	if val == "" {
		return fallback
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return n
}

func boolToINI(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

// LoadConfig loads RiaBrowser.ini from the executable directory, creating defaults if missing.
func LoadConfig(iniPath string) (AppConfig, error) {
	cfg := DefaultConfig()
	if _, err := os.Stat(iniPath); os.IsNotExist(err) {
		_ = SaveConfig(iniPath, cfg)
		return cfg, nil
	}

	sections, err := parseINI(iniPath)
	if err != nil {
		return cfg, err
	}

	// Accept both StartUrl (spec) and StartupAddress (PureBasic edition) for seamless compatibility.
	startURL := getINIString(sections, "General", "StartUrl", "")
	if startURL == "" {
		startURL = getINIString(sections, "General", "StartupAddress", cfg.StartUrl)
	}
	cfg.StartUrl = startURL
	cfg.SingleTabMode = getINIBool(sections, "General", "SingleTabMode", cfg.SingleTabMode)
	cfg.Language = strings.ToLower(getINIString(sections, "General", "Language", cfg.Language))
	if cfg.Language == "" {
		cfg.Language = "tr"
	}
	cfg.AllowRunApp = getINIBool(sections, "General", "AllowRunApp", cfg.AllowRunApp)
	cfg.IgnoreCertificateErrors = getINIBool(sections, "General", "IgnoreCertificateErrors", cfg.IgnoreCertificateErrors)
	cfg.ShowCertificateWarning = getINIBool(sections, "General", "ShowCertificateWarning", cfg.ShowCertificateWarning)
	cfg.DisableTranslate = getINIBool(sections, "General", "DisableTranslate", cfg.DisableTranslate)
	cfg.BrowserPasswordManager = getINIBool(sections, "General", "BrowserPasswordManager", cfg.BrowserPasswordManager)
	cfg.EnableRiaVault = getINIBool(sections, "General", "EnableRiaVault", cfg.EnableRiaVault)
	cfg.ShowAddressBar = getINIBool(sections, "General", "ShowAddressBar", cfg.ShowAddressBar)
	cfg.ShowNavigationBar = getINIBool(sections, "General", "ShowNavigationBar", cfg.ShowNavigationBar)

	cfg.WinX = getINIInt(sections, "Window", "X", cfg.WinX)
	cfg.WinY = getINIInt(sections, "Window", "Y", cfg.WinY)
	cfg.WinWidth = getINIInt(sections, "Window", "Width", cfg.WinWidth)
	cfg.WinHeight = getINIInt(sections, "Window", "Height", cfg.WinHeight)
	cfg.WinMaximized = getINIBool(sections, "Window", "Maximized", cfg.WinMaximized)

	if cfg.WinWidth < 480 {
		cfg.WinWidth = 1120
	}
	if cfg.WinHeight < 360 {
		cfg.WinHeight = 740
	}

	if entries, ok := sections["StarredSites"]; ok {
		sites := make([]StarredSite, 0, len(entries))
		for _, entry := range entries {
			parts := strings.SplitN(entry.Value, "|", 2)
			if len(parts) == 2 {
				name := strings.TrimSpace(parts[0])
				rawURL := strings.TrimSpace(parts[1])
				if name != "" && rawURL != "" {
					sites = append(sites, StarredSite{Name: name, URL: rawURL})
				}
			}
		}
		cfg.StarredSites = sites
	}

	if sessionEntries, ok := sections["Session"]; ok {
		type indexedTab struct {
			idx int
			url string
		}
		var tabs []indexedTab
		for _, entry := range sessionEntries {
			k := strings.ToLower(entry.Key)
			if strings.HasPrefix(k, "tab") {
				if idx, err := strconv.Atoi(strings.TrimPrefix(k, "tab")); err == nil && entry.Value != "" {
					tabs = append(tabs, indexedTab{idx: idx, url: entry.Value})
				}
			}
		}
		sort.Slice(tabs, func(i, j int) bool { return tabs[i].idx < tabs[j].idx })
		for _, t := range tabs {
			cfg.SessionTabs = append(cfg.SessionTabs, t.url)
		}
		cfg.SessionActiveTab = getINIInt(sections, "Session", "ActiveTab", 1) - 1
	}

	return cfg, nil
}

// SaveConfig writes the full portable configuration back to RiaBrowser.ini.
func SaveConfig(iniPath string, cfg AppConfig) error {
	var b strings.Builder

	b.WriteString("[General]\r\n")
	b.WriteString("; RiaBrowser portable configuration\r\n")
	b.WriteString("StartUrl = " + cfg.StartUrl + "\r\n")
	b.WriteString("SingleTabMode = " + boolToINI(cfg.SingleTabMode) + "\r\n")
	b.WriteString("Language = " + cfg.Language + "\r\n")
	b.WriteString("AllowRunApp = " + boolToINI(cfg.AllowRunApp) + "\r\n")
	b.WriteString("IgnoreCertificateErrors = " + boolToINI(cfg.IgnoreCertificateErrors) + "\r\n")
	b.WriteString("ShowCertificateWarning = " + boolToINI(cfg.ShowCertificateWarning) + "\r\n")
	b.WriteString("DisableTranslate = " + boolToINI(cfg.DisableTranslate) + "\r\n")
	b.WriteString("BrowserPasswordManager = " + boolToINI(cfg.BrowserPasswordManager) + "\r\n")
	b.WriteString("EnableRiaVault = " + boolToINI(cfg.EnableRiaVault) + "\r\n")
	b.WriteString("ShowAddressBar = " + boolToINI(cfg.ShowAddressBar) + "\r\n")
	b.WriteString("ShowNavigationBar = " + boolToINI(cfg.ShowNavigationBar) + "\r\n")

	b.WriteString("\r\n[Window]\r\n")
	b.WriteString(fmt.Sprintf("X = %d\r\n", cfg.WinX))
	b.WriteString(fmt.Sprintf("Y = %d\r\n", cfg.WinY))
	b.WriteString(fmt.Sprintf("Width = %d\r\n", cfg.WinWidth))
	b.WriteString(fmt.Sprintf("Height = %d\r\n", cfg.WinHeight))
	b.WriteString("Maximized = " + boolToINI(cfg.WinMaximized) + "\r\n")

	b.WriteString("\r\n[StarredSites]\r\n")
	b.WriteString("; Format: SiteN = DisplayName|URL\r\n")
	for i, site := range cfg.StarredSites {
		b.WriteString(fmt.Sprintf("Site%d = %s|%s\r\n", i+1, site.Name, site.URL))
	}

	if err := os.MkdirAll(filepath.Dir(iniPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(iniPath, []byte(b.String()), 0o644)
}

// NormalizeURL adds http:// when the user types a bare host or localhost path.
func NormalizeURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "file://") ||
		strings.HasPrefix(lower, "about:") ||
		strings.HasPrefix(lower, "data:") {
		return s
	}
	if len(s) >= 2 && s[1] == ':' && ((s[0] >= 'A' && s[0] <= 'Z') || (s[0] >= 'a' && s[0] <= 'z')) {
		return "file:///" + strings.ReplaceAll(s, "\\", "/")
	}
	return "http://" + s
}

// URLsMatch compares two URLs ignoring trailing slash differences.
func URLsMatch(a, b string) bool {
	na := strings.TrimRight(strings.ToLower(strings.TrimSpace(a)), "/")
	nb := strings.TrimRight(strings.ToLower(strings.TrimSpace(b)), "/")
	return na != "" && na == nb
}
