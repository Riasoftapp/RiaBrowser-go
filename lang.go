package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LangManager manages portable INI language files inside <exeDir>\lang\.
type LangManager struct {
	LangDir string
	Current string
	Strings map[string]string
}

var defaultStringsEN = map[string]string{
	"AppTitle":             "RiaBrowser",
	"MenuFile":             "File",
	"MenuNewTab":           "New Tab\tCtrl+T",
	"MenuCloseTab":         "Close Active Tab\tCtrl+W",
	"MenuExit":             "Exit",
	"MenuView":             "View",
	"MenuFullscreen":       "Fullscreen\tF11",
	"MenuAddressBar":       "Show Address Bar",
	"MenuNavBar":           "Show Navigation Bar",
	"MenuStarred":          "Starred Sites",
	"MenuStarredEmpty":     "(No starred sites)",
	"MenuTools":            "Tools",
	"MenuSettings":         "Settings (Setup)",
	"MenuClearCache":       "Clear Cache Now",
	"MenuOpenIni":          "Open RiaBrowser.ini (Notepad)",
	"MenuHelp":             "Help",
	"MenuCheckUpdate":      "Check for Updates...",
	"MenuAbout":            "About RiaBrowser",
	"BtnStartup":           "Startup Page",
	"BtnBack":              "Back",
	"BtnForward":           "Forward",
	"BtnReload":            "Reload",
	"BtnGo":                "Go",
	"BtnStar":              "Star",
	"UrlPlaceholder":       "Enter URL and press Enter...",
	"TabNew":               "New Tab",
	"MenuTabClose":         "Close Tab",
	"StarTitle":            "Add to Starred Sites",
	"StarLabel":            "Display Name",
	"StarUrlLabel":         "URL",
	"StarNameEmpty":        "Display name cannot be empty.",
	"StarSaved":            "Added to Starred Sites.",
	"StarExists":           "URL already bookmarked; name updated.",
	"CacheCleared":         "Temporary session cache cleared.",
	"SettingsSaved":        "Settings saved.",
	"RunAppDisabled":       "Local app launch (runApp) is disabled in Settings.",
	"RunAppError":          "Failed to launch application",
	"DlgOk":                "OK",
	"DlgCancel":            "Cancel",
	"DlgYes":               "Yes",
	"DlgNo":                "No",
	"SettingsTitle":        "Settings (Setup)",
	"SettingsStartup":      "Startup URL",
	"SettingsSingleTab":    "Focus existing tab if Starred Site URL is already open",
	"SettingsAllowRunApp":  "Allow pages to run local programs (window.runApp)",
	"SettingsIgnoreCert":       "Ignore HTTPS certificate errors",
	"SettingsShowCertWarn":     "Show warning bar when HTTPS certificate error is bypassed",
	"SettingsDisableTranslate": "Disable page translation prompts (never ask to translate)",
	"SettingsBrowserPassMgr":   "Enable built-in Edge/browser password autosave & autofill",
	"SettingsEnableRiaVault":   "Use RiaBrowser portable password vault (per exact site path)",
	"SettingsVaultList":        "Saved Logins (RiaVault)",
	"SettingsVaultEmpty":       "No saved logins yet.",
	"SettingsShowAddr":         "Show address bar",
	"BtnVaultFill":             "Fill saved login (RiaVault)",
	"VaultPromptSave":          "Save login to RiaBrowser vault?",
	"VaultSaved":               "Login saved to RiaBrowser vault.",
	"VaultFilled":              "Login filled from RiaBrowser vault.",
	"VaultDeleted":             "Saved login removed.",
	"VaultStatusUnlocked":      "Unlocked (Portable AES-256-GCM)",
	"VaultStatusLocked":        "Locked (Enter master password to unlock)",
	"VaultStatusUninit":        "Master password not set yet",
	"VaultBtnSetMaster":        "Set / Change Master Password",
	"VaultBtnUnlock":           "Unlock Vault",
	"VaultModalSetTitle":       "Set RiaVault Master Password",
	"VaultModalChangeTitle":    "Change RiaVault Master Password",
	"VaultModalUnlockTitle":    "Unlock RiaVault",
	"VaultLabelCurrent":        "Current Master Password",
	"VaultLabelMaster":         "Master Password",
	"VaultLabelNew":            "New Master Password",
	"VaultLabelConfirm":        "Confirm Password",
	"VaultLabelRememberPC":     "Remember on this PC (no prompt on next launch)",
	"VaultErrEmpty":            "Master password cannot be empty.",
	"VaultErrCurrentEmpty":     "Current master password is required.",
	"VaultErrCurrentWrong":     "Current master password is incorrect.",
	"VaultErrMismatch":         "Passwords do not match.",
	"VaultErrWrong":            "Incorrect master password.",
	"VaultUnlockedMsg":         "Vault unlocked.",
	"VaultMasterSavedMsg":      "Master password saved (portable AES-256-GCM).",
	"BtnVaultUnlock":           "Vault locked — click to unlock",
	"BtnVaultPick":             "RiaVault — Select saved account",
	"VaultPickerTitle":         "RiaVault — Select Account",
	"VaultPickerSearch":        "Filter by site or username...",
	"VaultPickerThisSite":      "Saved accounts for this page",
	"VaultPickerOtherSites":    "Other saved accounts",
	"VaultPickerNoneForPage":   "No exact match for this page; you can choose from other saved accounts below.",
	"VaultPickerFillBtn":       "Fill",
	"SettingsShowNav":      "Show navigation bar",
	"SettingsLanguage":     "Language",
	"SettingsStarred":      "Starred Sites",
	"SettingsAdd":          "Add",
	"SettingsEdit":         "Edit",
	"SettingsRemove":       "Remove",
	"SettingsSave":         "Save",
	"SettingsCancel":       "Cancel",
	"SettingsSiteTitle":    "Starred Site",
	"SettingsSiteName":     "Display Name",
	"SettingsSiteUrl":      "URL",
	"SettingsRemoveAsk":    "Remove the selected site?",
	"AboutTitle":           "About RiaBrowser",
	"AboutVersion":         "Version",
	"AboutMode":            "Mode",
	"AboutPortable":        "100% Portable (INI next to executable)",
	"AboutZeroCache":       "Zero-Cache (temporary profile wiped on exit)",
	"AboutWebView2":        "WebView2 Runtime",
	"AboutWebView2Active":  "Active",
	"AboutDownload":        "Official Microsoft WebView2 Download",
	"AboutClose":           "Close",
	"CertWarning":          "Certificate warning bypassed",
	"ErrorWebView2Missing": "Microsoft Edge WebView2 Runtime was not found. RiaBrowser requires WebView2 Runtime to display web pages.\n\nOfficial download page:\n",
	"ErrorTitle":           "RiaBrowser",
	"UpdateTitle":          "Software Update",
	"UpdateChecking":       "Checking for updates...",
	"UpdateAvailable":      "A new version of RiaBrowser is available.",
	"UpdateUpToDate":       "RiaBrowser is up to date.",
	"UpdateCheckError":     "Could not check for updates: ",
	"UpdateCurrentVer":     "Current Version",
	"UpdateNewVer":         "New Version",
	"UpdateNotes":          "Release Notes",
	"UpdateBtnNow":         "Update Now",
	"UpdateBtnLater":       "Later",
	"UpdateBtnManual":      "Open Download Page",
	"UpdateDownloading":    "Downloading and verifying SHA-256...",
	"UpdateNotWritable":    "The application folder is read-only. Please download and install the update manually.",
	"UpdateFailed":         "Update failed: ",
}

var defaultStringsTR = map[string]string{
	"AppTitle":             "RiaBrowser",
	"MenuFile":             "Dosya",
	"MenuNewTab":           "Yeni Sekme\tCtrl+T",
	"MenuCloseTab":         "Etkin Sekmeyi Kapat\tCtrl+W",
	"MenuExit":             "Çıkış",
	"MenuView":             "Görünüm",
	"MenuFullscreen":       "Tam Ekran\tF11",
	"MenuAddressBar":       "Adres Çubuğunu Göster",
	"MenuNavBar":           "Gezinme Çubuğunu Göster",
	"MenuStarred":          "Yıldızlı Siteler",
	"MenuStarredEmpty":     "(Yıldızlı site yok)",
	"MenuTools":            "Araçlar",
	"MenuSettings":         "Ayarlar (Kurulum)",
	"MenuClearCache":       "Önbelleği Şimdi Temizle",
	"MenuOpenIni":          "RiaBrowser.ini Aç (Notepad)",
	"MenuHelp":             "Yardım",
	"MenuCheckUpdate":      "Güncellemeleri Denetle...",
	"MenuAbout":            "RiaBrowser Hakkında",
	"BtnStartup":           "Başlangıç Sayfası",
	"BtnBack":              "Geri",
	"BtnForward":           "İleri",
	"BtnReload":            "Yenile",
	"BtnGo":                "Git",
	"BtnStar":              "Yıldız",
	"UrlPlaceholder":       "Adres yazın ve Enter'a basın...",
	"TabNew":               "Yeni Sekme",
	"MenuTabClose":         "Sekmeyi Kapat",
	"StarTitle":            "Yıldızlı Sitelere Ekle",
	"StarLabel":            "Görünen Ad",
	"StarUrlLabel":         "Adres",
	"StarNameEmpty":        "Görünen ad boş olamaz.",
	"StarSaved":            "Yıldızlı sitelere eklendi.",
	"StarExists":           "Bu adres zaten kayıtlı; adı güncellendi.",
	"CacheCleared":         "Geçici oturum önbelleği temizlendi.",
	"SettingsSaved":        "Ayarlar kaydedildi.",
	"RunAppDisabled":       "Yerel uygulama çalıştırma (runApp) Ayarlar'da kapalı.",
	"RunAppError":          "Uygulama başlatılamadı",
	"DlgOk":                "Tamam",
	"DlgCancel":            "İptal",
	"DlgYes":               "Evet",
	"DlgNo":                "Hayır",
	"SettingsTitle":        "Ayarlar (Kurulum)",
	"SettingsStartup":      "Başlangıç Adresi",
	"SettingsSingleTab":    "Yıldızlı site açıksa yeni sekme yerine mevcut sekmeye geç",
	"SettingsAllowRunApp":  "Sayfalar yerel program çalıştırabilsin (window.runApp)",
	"SettingsIgnoreCert":       "HTTPS sertifika hatalarını yok say",
	"SettingsShowCertWarn":     "HTTPS sertifika hatası geçildiğinde uyarı çubuğu göster",
	"SettingsDisableTranslate": "Sayfa çeviri bildirimini kapat (çevireyim mi diye sorma)",
	"SettingsBrowserPassMgr":   "Tarayıcı (Edge) şifre kaydetme ve otomatik doldurmayı aç",
	"SettingsEnableRiaVault":   "RiaBrowser taşınabilir şifre kasasını kullan (tam adres bazlı)",
	"SettingsVaultList":        "Kayıtlı Girişler (RiaVault)",
	"SettingsVaultEmpty":       "Henüz kayıtlı giriş yok.",
	"SettingsShowAddr":         "Adres çubuğunu göster",
	"BtnVaultFill":             "Kayıtlı girişi doldur (RiaVault)",
	"VaultPromptSave":          "Bu giriş RiaBrowser şifre kasasına kaydedilsin mi?",
	"VaultSaved":               "Giriş RiaBrowser kasasına kaydedildi.",
	"VaultFilled":              "Giriş RiaBrowser kasasından dolduruldu.",
	"VaultDeleted":             "Kayıtlı giriş silindi.",
	"VaultStatusUnlocked":      "Açık (Taşınabilir AES-256-GCM)",
	"VaultStatusLocked":        "Kilitli (Açmak için ana parolayı girin)",
	"VaultStatusUninit":        "Ana parola henüz belirlenmedi",
	"VaultBtnSetMaster":        "Ana Parola Belirle / Değiştir",
	"VaultBtnUnlock":           "Kasa Kilidini Aç",
	"VaultModalSetTitle":       "RiaVault Ana Parola Belirle",
	"VaultModalChangeTitle":    "RiaVault Ana Parolasını Değiştir",
	"VaultModalUnlockTitle":    "RiaVault Kasa Kilidini Aç",
	"VaultLabelCurrent":        "Mevcut Ana Parola",
	"VaultLabelMaster":         "Ana Parola",
	"VaultLabelNew":            "Yeni Ana Parola",
	"VaultLabelConfirm":        "Ana Parola (Tekrar)",
	"VaultLabelRememberPC":     "Bu bilgisayarda hatırla (sonraki açılışta sorma)",
	"VaultErrEmpty":            "Ana parola boş olamaz.",
	"VaultErrCurrentEmpty":     "Mevcut ana parolayı girmelisiniz.",
	"VaultErrCurrentWrong":     "Mevcut ana parola hatalı.",
	"VaultErrMismatch":         "Parolalar eşleşmiyor.",
	"VaultErrWrong":            "Ana parola hatalı.",
	"VaultUnlockedMsg":         "Kasa kilidi açıldı.",
	"VaultMasterSavedMsg":      "Ana parola kaydedildi (taşınabilir AES-256-GCM).",
	"BtnVaultUnlock":           "Kasa kilitli — açmak için tıklayın",
	"BtnVaultPick":             "RiaVault — Kayıtlı hesap seç",
	"VaultPickerTitle":         "RiaVault — Hesap Seç",
	"VaultPickerSearch":        "Site veya kullanıcı ara...",
	"VaultPickerThisSite":      "Bu sayfa için kayıtlı hesaplar",
	"VaultPickerOtherSites":    "Diğer kayıtlı hesaplar",
	"VaultPickerNoneForPage":   "Bu adresle birebir eşleşen kayıt yok; aşağıdaki hesaplardan seçebilirsiniz.",
	"VaultPickerFillBtn":       "Doldur",
	"SettingsShowNav":      "Gezinme çubuğunu göster",
	"SettingsLanguage":     "Dil",
	"SettingsStarred":      "Yıldızlı Siteler",
	"SettingsAdd":          "Ekle",
	"SettingsEdit":         "Düzenle",
	"SettingsRemove":       "Sil",
	"SettingsSave":         "Kaydet",
	"SettingsCancel":       "İptal",
	"SettingsSiteTitle":    "Yıldızlı Site",
	"SettingsSiteName":     "Görünen Ad",
	"SettingsSiteUrl":      "Adres",
	"SettingsRemoveAsk":    "Seçili site silinsin mi?",
	"AboutTitle":           "RiaBrowser Hakkında",
	"AboutVersion":         "Sürüm",
	"AboutMode":            "Çalışma Modu",
	"AboutPortable":        "%100 Taşınabilir (INI uygulama yanında)",
	"AboutZeroCache":       "Sıfır Önbellek (çıkışta geçici profil silinir)",
	"AboutWebView2":        "WebView2 Çalışma Zamanı",
	"AboutWebView2Active":  "Etkin",
	"AboutDownload":        "Resmî Microsoft WebView2 İndirme Sayfası",
	"AboutClose":           "Kapat",
	"CertWarning":          "Sertifika uyarısı geçildi",
	"ErrorWebView2Missing": "Microsoft Edge WebView2 Çalışma Zamanı bulunamadı. RiaBrowser web sayfalarını göstermek için buna ihtiyaç duyar.\n\nResmî indirme sayfası:\n",
	"ErrorTitle":           "RiaBrowser",
	"UpdateTitle":          "Yazılım Güncellemesi",
	"UpdateChecking":       "Güncellemeler denetleniyor...",
	"UpdateAvailable":      "RiaBrowser için yeni bir sürüm mevcut.",
	"UpdateUpToDate":       "RiaBrowser güncel.",
	"UpdateCheckError":     "Güncelleme denetlenemedi: ",
	"UpdateCurrentVer":     "Mevcut Sürüm",
	"UpdateNewVer":         "Yeni Sürüm",
	"UpdateNotes":          "Sürüm Notları",
	"UpdateBtnNow":         "Şimdi Güncelle",
	"UpdateBtnLater":       "Sonra",
	"UpdateBtnManual":      "İndirme Sayfasını Aç",
	"UpdateDownloading":    "İndiriliyor ve SHA-256 doğrulanıyor...",
	"UpdateNotWritable":    "Uygulama klasörüne yazma izni yok. Lütfen güncellemeyi elle indirip kurun.",
	"UpdateFailed":         "Güncelleme başarısız: ",
}

// NewLangManager ensures lang\en.ini and lang\tr.ini exist next to the executable and loads the active language.
func NewLangManager(exeDir, langCode string) *LangManager {
	lm := &LangManager{
		LangDir: filepath.Join(exeDir, "lang"),
		Strings: make(map[string]string),
	}
	lm.ensureDefaultFiles()
	lm.Load(langCode)
	return lm
}

func (lm *LangManager) ensureDefaultFiles() {
	_ = os.MkdirAll(lm.LangDir, 0o755)
	enPath := filepath.Join(lm.LangDir, "en.ini")
	if _, err := os.Stat(enPath); os.IsNotExist(err) {
		_ = writeLangINI(enPath, "; RiaBrowser English language file", defaultStringsEN)
	}
	trPath := filepath.Join(lm.LangDir, "tr.ini")
	if _, err := os.Stat(trPath); os.IsNotExist(err) {
		_ = writeLangINI(trPath, "; RiaBrowser Türkçe dil dosyası", defaultStringsTR)
	}
}

func writeLangINI(path, comment string, values map[string]string) error {
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	b.WriteString(comment + "\r\n[Strings]\r\n")
	for _, k := range keys {
		// Store single-line values cleanly; escape literal newlines as \n.
		v := strings.ReplaceAll(values[k], "\n", `\n`)
		b.WriteString(k + " = " + v + "\r\n")
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// Load populates the active string map from lang\<code>.ini with English fallback.
func (lm *LangManager) Load(langCode string) {
	code := strings.ToLower(strings.TrimSpace(langCode))
	if code == "" {
		code = "en"
	}
	lm.Current = code

	// Start from English defaults so missing keys never render blank.
	merged := make(map[string]string, len(defaultStringsEN))
	for k, v := range defaultStringsEN {
		merged[k] = v
	}
	if code == "tr" {
		for k, v := range defaultStringsTR {
			merged[k] = v
		}
	}

	path := filepath.Join(lm.LangDir, code+".ini")
	if sections, err := parseINI(path); err == nil {
		for _, entry := range sections["Strings"] {
			merged[entry.Key] = strings.ReplaceAll(entry.Value, `\n`, "\n")
		}
	}
	lm.Strings = merged
}

// T returns the localized string for key, falling back to key itself.
func (lm *LangManager) T(key string) string {
	if v, ok := lm.Strings[key]; ok {
		return v
	}
	return key
}

// AvailableLanguages scans lang\*.ini and returns sorted language codes.
func (lm *LangManager) AvailableLanguages() []string {
	entries, err := os.ReadDir(lm.LangDir)
	if err != nil {
		return []string{"en", "tr"}
	}
	var langs []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := strings.ToLower(e.Name())
		if strings.HasSuffix(name, ".ini") {
			code := strings.TrimSuffix(name, ".ini")
			if code != "" {
				langs = append(langs, code)
			}
		}
	}
	if len(langs) == 0 {
		return []string{"en", "tr"}
	}
	sort.Strings(langs)
	return langs
}
