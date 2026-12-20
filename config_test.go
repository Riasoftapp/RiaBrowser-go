package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigCreateAndRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	iniPath := filepath.Join(tmp, "RiaBrowser.ini")

	cfg, err := LoadConfig(iniPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if _, err := os.Stat(iniPath); err != nil {
		t.Fatalf("RiaBrowser.ini was not auto-created: %v", err)
	}
	if cfg.Language != "tr" || !cfg.SingleTabMode || cfg.ShowCertificateWarning || !cfg.DisableTranslate || cfg.BrowserPasswordManager || !cfg.EnableRiaVault || len(cfg.StarredSites) != 3 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.StarredSites[1].URL != "https://riasoft.net" || cfg.StarredSites[2].URL != "https://paylas24.com" {
		t.Fatalf("unexpected default starred sites: %+v", cfg.StarredSites)
	}

	cfg.StartUrl = "https://localhost:8443/app"
	cfg.Language = "en"
	cfg.SingleTabMode = false
	cfg.ShowCertificateWarning = true
	cfg.DisableTranslate = false
	cfg.BrowserPasswordManager = true
	cfg.EnableRiaVault = false
	cfg.StarredSites = []StarredSite{
		{Name: "Türkçe Panel", URL: "http://localhost/panel"},
	}
	if err := SaveConfig(iniPath, cfg); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	loaded, err := LoadConfig(iniPath)
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if loaded.StartUrl != cfg.StartUrl || loaded.Language != "en" || loaded.SingleTabMode || !loaded.ShowCertificateWarning || loaded.DisableTranslate || !loaded.BrowserPasswordManager || loaded.EnableRiaVault {
		t.Fatalf("round-trip mismatch: %+v", loaded)
	}
	if len(loaded.StarredSites) != 1 || loaded.StarredSites[0].Name != "Türkçe Panel" {
		t.Fatalf("starred sites mismatch: %+v", loaded.StarredSites)
	}
}

func TestConfigPureBasicCompat(t *testing.T) {
	tmp := t.TempDir()
	iniPath := filepath.Join(tmp, "RiaBrowser.ini")
	content := "\uFEFF[General]\r\nStartupAddress = http://localhost/legacy.html\r\nLanguage = tr\r\n"
	if err := os.WriteFile(iniPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(iniPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.StartUrl != "http://localhost/legacy.html" {
		t.Fatalf("expected StartupAddress compat, got %q", cfg.StartUrl)
	}
}

func TestNormalizeAndMatchURL(t *testing.T) {
	if got := NormalizeURL("localhost:8080/test"); got != "http://localhost:8080/test" {
		t.Fatalf("unexpected normalize: %q", got)
	}
	if got := NormalizeURL(`C:\test\page.html`); got != "file:///C:/test/page.html" {
		t.Fatalf("unexpected file normalize: %q", got)
	}
	if !URLsMatch("http://localhost/app/", "HTTP://LOCALHOST/app") {
		t.Fatalf("expected URLsMatch true")
	}
}

func TestLangManagerAutoCreateAndLoad(t *testing.T) {
	tmp := t.TempDir()
	lm := NewLangManager(tmp, "tr")

	if lm.T("MenuFile") != "Dosya" {
		t.Fatalf("expected Turkish MenuFile, got %q", lm.T("MenuFile"))
	}
	langs := lm.AvailableLanguages()
	if len(langs) != 2 || langs[0] != "en" || langs[1] != "tr" {
		t.Fatalf("unexpected languages: %v", langs)
	}

	lm.Load("en")
	if lm.T("MenuFile") != "File" {
		t.Fatalf("expected English MenuFile, got %q", lm.T("MenuFile"))
	}
}
