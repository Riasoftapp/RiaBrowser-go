# Değişiklikler

## 2026-12-22 (v1.3.0 — Otomatik Güncelleme ve SHA-256 Doğrulama)
- **GitHub Releases otomatik güncelleme (`updater.go`):** Başlangıçta asenkron güncelleme kontrolü ve **Yardım → Güncellemeleri Denetle...** menü komutu eklendi (`win32.go`, `browser.go`, `lang.go`).
- **SHA-256 doğrulamalı taşınabilir güncelleme:** GitHub `/releases/latest` üzerinden sürüm karşılaştırması yapar, sürüm notlarını gösterip kullanıcı onayı alır, `*-portable.zip` paketini indirip SHA-256 özetini doğrular.
- **Veri koruyucu güncelleme yardımcısı (`--apply-update`):** Uygulamayı kapatıp yeni dosyaları uygular, `RiaBrowser.ini` ve `RiaBrowser.vault` dosyalarını korur ve uygulamayı yeniden başlatır. Yazma izni yoksa kullanıcıyı manuel indirme sayfasına yönlendirir.
- **Paketleme:** `sh\kurulum-olustur.ps1` `RiaBrowser-v1.3.0-Setup.exe`, `RiaBrowser-v1.3.0-portable.zip` ve `RiaBrowser-v1.3.0-SHA256SUMS.txt` dosyalarını üretir.

## 2026-12-21 (v1.2.2 — README canlı ekran görüntüleri ve `dist/` git temizliği)
- **Canlı uygulama ekran görüntüleri:** `docs\screenshots\riabrowser-main.png` (ana pencere, sekmeler, 3 hesap rozetli yeşil Anahtar düğmesi) ve `docs\screenshots\riabrowser-vault-picker.png` (RiaVault Hesap Seç penceresi) yakalanıp `README.md` içine eklendi.
- **`dist/` git takibinden çıkarıldı:** `.gitignore` içine `dist/` eklendi ve ikili kurulum paketleri git deposundan çıkarıldı; indirme bağlantıları yalnızca **GitHub Releases** (`v1.2.2`) sayfasına yönlendirildi.

## 2026-12-21 (v1.2.2 — Açık kaynak GPL-3.0 yayını ve GitHub Release)
- **Açık kaynak lisansı:** Resmî **GNU General Public License v3.0 (`LICENSE`)** ve katkı rehberi (`CONTRIBUTING.md`) eklendi; `LICENSE` kurulum ve taşınabilir ZIP paketlerine dahil edildi.
- **Anonimleştirilmiş test verileri:** `vault_test.go` ve `browser_e2e_test.go` içindeki kişisel test e-postaları ve örnek site adları anonim `example.com` / `example.local` verileriyle değiştirildi.
- **Sürüm ve vitrin eşitlemesi:** Uygulama sürümü `1.2.2` olarak (`config.go`, `build\windows\info.json`, `riabrowser.exe.manifest`, `sh\kurulum-olustur.ps1`) eşitlendi; `README.md`, `README_TR.md` ve `README_EN.md` güncellendi, `dist\RiaBrowser-v1.2.2-Setup.exe` ve `dist\RiaBrowser-v1.2.2-portable.zip` paketleri hem `dist/` hem de GitHub Releases (`v1.2.2`) altında yayınlandı.

## 2026-12-20 (v1.2.2 — RiaVault Hesap Seç penceresi ve akıllı yol eşleştirmesi)
- **Çoklu hesap seçim penceresi (`#modal-vault-picker`):** Adres çubuğundaki Anahtar düğmesi (`#btn-vault`) artık kasada kayıt varsa veya kasa kilitliyse her zaman görünür; geçerli sayfayla birden çok hesap eşleştiğinde üzerinde sayı rozeti (`#vault-badge`) gösterir. Tek eşleşmede tek tıkla doldurur; 2+ eşleşmede veya 0 eşleşmede arama kutulu **Hesap Seç** penceresini açar (**Bu Sayfa İçin** ve **Diğer Kayıtlı Siteler** gruplarıyla).
- **Akıllı yol eşleştirmesi (`vault.go`):** `canonicalSiteKey()` eklendi; `/admin/`, `/admin/index.php`, `/admin/index.html` ve `/admin/index.htm` adresleri aynı giriş noktası olarak eşleşir. `FindExact(siteKey, username)` ile aynı sayfadaki farklı kullanıcılar (ör. `admin`, `editor`, `writer`) tam seçilen hesapla doldurulur (`browser.go`, `lang.go`, `ui\index.html`, `ui\styles.css`, `ui\app.js`).
- **Doğrulama ve paketleme:** Birim testleri (`vault_test.go`, 5/5) ve canlı E2E çoklu hesap seçim testi (`browser_e2e_test.go`, `9b/10`) geçti; `bin\RiaBrowser.exe` (3,82 MB) ve `dist\` kurulum paketleri güncellendi.

## 2026-12-20 (v1.2.1 — Ana parola değişiminde mevcut parola doğrulaması)
- `vault.go` içine sabit zamanlı (`subtle.ConstantTimeCompare`) mevcut parola doğrulamalı `ChangeMasterPassword` eklendi; `browser.go`, `lang.go`, `ui\index.html` ve `ui\app.js` içinde ana parola zaten tanımlıysa değiştirme penceresi artık önce **Mevcut Ana Parola** alanını soruyor ve doğrulamadan değiştirmiyor.
- Birim testi (`TestVaultHybridPortableAndLocalDPAPI`) güncellendi, `bin\RiaBrowser.exe` ve `dist\` kurulum paketleri yeniden üretildi.

## 2026-12-20 (v1.2.0 — Kurulum paketleri repoya eklendi)
- `.gitignore` içinde `dist/` takibe alındı (`!dist/*.exe`), `dist\RiaBrowser-v1.2.0-Setup.exe` ve `dist\RiaBrowser-v1.2.0-portable.zip` doğrudan GitHub reposuna eklendi ve `README.md` içine indirme bağlantıları kondu.

## 2026-12-20 (v1.2.0 — WinRAR SFX Kurulum paketi)
- `build\setup\sfx-comment.txt` ve `sh\kurulum-olustur.ps1` eklendi; tek komutla `dist\RiaBrowser-v1.2.0-Setup.exe` (WinRAR `Default.SFX`, gömülü `RiaBrowser.ico`, hedef klasör seçimi, Masaüstü + Başlat Menüsü kısayolları, mevcut `RiaBrowser.ini` ve `RiaBrowser.vault` dosyalarını korur) ve `dist\RiaBrowser-v1.2.0-portable.zip` üretiliyor. `.gitignore` içine `dist/` eklendi.

## 2026-12-20 (v1.2.0 — Melez taşınabilir RiaVault: Ana parola + yerel DPAPI)
- `vault.go` melez v2 biçimine geçirildi: şifreler kullanıcının belirlediği ana paroladan türetilen `PBKDF2-HMAC-SHA256` (200.000 tur) anahtarıyla `AES-256-GCM` olarak şifrelenir (başka Windows bilgisayarlarında ana parolayla %100 taşınabilir açılır). Kendi bilgisayarınızda her açılışta parola sormaması için anahtar isteğe bağlı yerel DPAPI ile de sarılır.
- İlk kayıtta ve Ayarlar ekranında Ana Parola Belirle / Değiştir ve Kasa Kilidini Aç penceresi (`#modal-vault-auth`) ile adres çubuğunda kilitli/açık durum gösteren Anahtar düğmesi eklendi.
- Eski v1 DPAPI kasaları otomatik okunup ana parola belirlendiğinde v2'ye yükselir; birim testi (`TestVaultHybridPortableAndLocalDPAPI`) ve canlı E2E testi doğrulandı.

## 2026-12-20 (v1.1.0 — Çeviri engelleme, şifre yöneticisi ayarı ve RiaVault)
- **Çeviri bildirimini kapatma (`DisableTranslate = 1`):** `webview2_host.go` ve `browser.go` içinde WebView2 başlangıç argümanı (`--disable-features=Translate,msEdgeTranslate`) ve sayfa içi `translate="no"` enjeksiyonu eklendi; `RiaBrowser.ini` ve Ayarlar ekranından yönetiliyor.
- **Tarayıcı şifre yöneticisi ayarı (`BrowserPasswordManager = 0`):** `ICoreWebView2Settings4` (`PutIsPasswordAutosaveEnabled`, `PutIsGeneralAutofillEnabled`) üzerinden Edge şifre kaydetme ve otomatik doldurma canlı açılıp kapatılabilir yapıldı.
- **RiaBrowser taşınabilir şifre kasası (`EnableRiaVault = 1`, `vault.go`):** Tam adres yoluna (`origin + path`) göre ayrılmış, Windows DPAPI (`CryptProtectData`) ile şifreli `RiaBrowser.vault` kasası eklendi. Aynı e-posta farklı `localhost` sitelerinde çakışmaz; giriş formunda sakin kaydetme çubuğu, kayıtlı sayfalarda adres çubuğunda tek tıkla dolduran Anahtar düğmesi ve Ayarlar'da kayıt silme listesi çalışır.

## 2026-12-20 (v1.0.7 — Uygulama ikonu)
- `00-projectdocs\RiaBrowser_Icon_Pack` içindeki `RiaBrowser.ico` dosyası `build\windows\icon.ico`, `info.json` ve `riabrowser.exe.manifest` ile `sh\derle.ps1` üzerinden `.syso` olarak `bin\RiaBrowser.exe` içine gömüldü (`RT_GROUP_ICON ID:3`).
- `win32.go` büyük/küçük pencere başlık ve görev çubuğu ikonunu gömülü kaynaktan (`ID:1/3`) yükleyecek şekilde güncellendi; `ui\icon.png` (`RiaBrowser_128.png`) Hakkında penceresine gömüldü.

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
