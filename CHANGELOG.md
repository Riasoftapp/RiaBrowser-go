# Değişiklikler

## 2026-12-15 (v1.0.6 — Varsayılan yıldızlı siteler)
- Varsayılan `[StarredSites]` listesindeki `App Launcher` (`http://localhost/apps.html`) kaldırılıp yerine `Riasoft` (`https://riasoft.net`) ve `Paylas24` (`https://paylas24.com`) eklendi (`config.go`, `config_test.go`, `README_TR.md`, `README_EN.md`).

## 2026-12-15 (v1.0.5 — Yeni sekmede boş sayfa)
- `+`, `Ctrl+T` ve `Dosya -> Yeni Sekme` ile açılan yeni sekmeler artık başlangıç sayfası yerine boş sayfa (`about:blank`) açıyor; sekme başlığı `Yeni Sekme` olarak kalıyor ve adres çubuğu temizlenip otomatik odaklanıyor. Ev (Home) düğmesi başlangıç adresini açmaya (zaten açıksa o sekmeye geçmeye) devam ediyor.

## 2026-12-15 (v1.0.4 — GitHub yayını)
- `.gitignore` ve `README.md` eklendi; `https://github.com/Riasoftapp/RiaBrowser-go` reposu herkese açık (`PUBLIC`) yapıldı, Wiki özelliği açıldı (`hasWikiEnabled: true`) ve kaynak kodlar `main` dalına yüklendi.

## 2026-12-15 (v1.0.4 — Başlangıç adresi tekil sekme ve belirgin SVG simgeler)
- **Başlangıç adresi tekil sekme kuralı:** `browser.go` içinde `StartUrl` açık bir sekmede zaten varsa yeni sekme (`+`, `Ctrl+T`, `Dosya -> Yeni Sekme`) veya Home düğmesi ikinci kez aynı sekmeyi açmak yerine mevcut sekmeye odaklanıyor; açık değilse Home düğmesi etkin sekmede başlangıç sayfasını açıyor.
- **Belirgin arayüz simgeleri:** `ui\index.html` ve `ui\styles.css` içinde sol taraftaki Ev (Home), Geri, İleri, Yenile simgeleri, Yıldız ve sağ taraftaki sekme ekleme (`+`) düğmesi kenarlıklı, belirgin satır içi SVG simgelerle yenilendi.

## 2026-12-15 (v1.0.3 — Gezinme ve Adres çubuğu bağımsız gizleme)
- `ui\index.html` ve `ui\app.js` içinde sol gezinme düğmeleri (`#nav-controls`) ile adres alanı (`#address-group`) birbirinden ayrıldı; üst satır (`#nav-bar`) artık yalnız ikisi birden kapalıyken gizleniyor. Dört kombinasyonun tamamı `browser_e2e_test.go` ile doğrulandı.

## 2026-12-15 (v1.0.2 — HTTPS uyarı çubuğu ayarı)
- `RiaBrowser.ini` (`[General]` altına `ShowCertificateWarning = 0`) ve Ayarlar ekranına "HTTPS sertifika hatası geçildiğinde uyarı çubuğu göster" seçeneği eklendi. Varsayılan kapalı olduğu için kendinden imzalı HTTPS sayfaları uyarı şeridi olmadan sessizce açılır; isteyen kullanıcı INI veya Ayarlar'dan açabilir.

## 2026-12-15 (v1.0.1 — doğrulama ve bildirim kuyruğu)
- **İlk açılış bildirim kuyruğu:** `browser.go` içinde `chromeReady` yalnız arayüz hazır sinyali geldiğinde açılacak şekilde düzeltildi; erken gelen sertifika uyarıları kaybolmaması için `pendingToasts` kuyruğunda bekletilip arayüze iletiliyor.
- **Uçtan uca test eklendi (`browser_e2e_test.go`):** Kendinden imzalı HTTPS sertifika geçme + uyarı bildirimi, `window.runApp()` gerçek uygulama başlatma ve `AllowRunApp=0` engelleme, Ayarlar/Hakkında/Yıldızla pencereleri, canlı dil geçişi, F11 tam ekran aç/kapa, tek sekme modu, sekme orta tık kapatma, son sekmede başlangıç adresine sıfırlama, Adres Çubuğu gizle/göster, Önbelleği Şimdi Temizle ve çıkışta sıfır önbellek temizliği doğrulandı.

## 2026-12-15 (v1.0.0)
- **İlk sürüm tamamlandı:** `RiaBrowser-go` hibrit masaüstü tarayıcısı Go + HTML/CSS/JS + WebView2 (`github.com/wailsapp/go-webview2 v1.0.23`) ile kuruldu.
- **Mimari:** Klasik Windows menü çubuğu + gömülü HTML/CSS/JS tarayıcı arayüzü (gezinme/adres çubuğu, sekme şeridi, Ayarlar, Yıldızla, Hakkında pencereleri) + her sekme için ortak WebView2 ortamında ayrı gerçek WebView2 denetleyicisi.
- **Özellikler:** Taşınabilir `RiaBrowser.ini` (PureBasic `StartupAddress` uyumlu), `lang\tr.ini` ve `lang\en.ini` çoklu dil desteği, tek sekme modu (`SingleTabMode`), `window.runApp()` yerel uygulama köprüsü, HTTPS sertifika uyarısı geçme, F5/F11/Ctrl+T/Ctrl+W/Ctrl+L kısayolları, anlık önbellek temizleme ve çıkışta `%TEMP%\RiaBrowser_*` klasörünü tamamen silme.
- **Derleme ve doğrulama:** `sh\derle.ps1` ile harici DLL gerektirmeyen tek taşınabilir `bin\RiaBrowser.exe` (3.33 MB) üretildi; `go test -v ./...` (4/4 test) ve canlı çalıştırma/kapanış/sıfır önbellek testi doğrulandı.
- **Notlar ve dokümantasyon:** `00-projectdocs\Proje Teknik şartnamesi.txt`, `startup.md`, `README_TR.md`, `README_EN.md` ve `sh\README.md` eklendi; RiaContext (#40) kaydı açıldı.
