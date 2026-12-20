# RiaBrowser (Go + HTML/CSS + WebView2)

`RiaBrowser`, Windows için **Go**, **HTML/CSS/JS** ve **Microsoft Edge WebView2** ile geliştirilmiş, **%100 taşınabilir**, **sıfır önbellekli** ve **çok sekmeli** masaüstü web tarayıcısı ve yerel uygulama başlatıcısıdır.

Harici üçüncü parti DLL gerektirmez; tek taşınabilir `RiaBrowser.exe` olarak çalışır.

## Gereksinimler
- Windows 10 / 11 (64-bit)
- **Microsoft Edge WebView2 Çalışma Zamanı (Runtime)**
  - Resmî indirme sayfası: https://developer.microsoft.com/en-us/microsoft-edge/webview2/#download
  - Doğrudan Evergreen yükleyici: https://go.microsoft.com/fwlink/p/?LinkId=2124703

WebView2 sistemde kurulu değilse uygulama açılışta indirme bağlantısını içeren uyarı penceresi gösterir.

## Taşınabilir Klasör Düzeni
Uygulama Windows Kayıt Defteri'ne veya `AppData` klasörüne hiçbir ayar yazmaz. Tüm yapılandırma ve dil dosyaları `.exe` dosyasının yanında saklanır:

```text
RiaBrowser\
├── RiaBrowser.exe      # Tek taşınabilir uygulama
├── RiaBrowser.ini      # İlk açılışta otomatik oluşturulur
└── lang\
    ├── tr.ini          # Türkçe dil dosyası (otomatik oluşturulur)
    └── en.ini          # İngilizce dil dosyası (otomatik oluşturulur)
```

## Derleme
Go kurulu bir ortamda proje kökünden şu komut çalıştırılır:

```powershell
powershell -ExecutionPolicy Bypass -File .\sh\derle.ps1
```

Çıktı: `bin\RiaBrowser.exe`

## Özellikler ve Kısayollar
- **Klasik Windows menü çubuğu:** Dosya, Görünüm, Yıldızlı Siteler, Araçlar, Yardım
- **Gezinme ve adres çubuğu:** Başlangıç Sayfası, Geri, İleri, Yenile, Adres Çubuğu (Enter ile git), Git, RiaVault Anahtar düğmesi (çoklu hesap sayı rozeti + **Hesap Seç** penceresi), Yıldızla (`★`)
- **Akıllı sekmeler:** Her sekme ayrı gerçek WebView2 örneğidir (çerçeve/`iframe` kısıtına takılmaz). Orta tık veya sağ tık menüsüyle kapatılır; son sekme kapatıldığında uygulama kapanmaz, başlangıç adresine döner.
- **Kısayollar:**
  - `F5`: Etkin sekmeyi yenile
  - `F11`: Çerçevesiz tam ekranı aç/kapat
  - `Ctrl+T`: Yeni sekme
  - `Ctrl+W`: Etkin sekmeyi kapat
  - `Ctrl+L`: Adres çubuğuna odaklan
- **Sıfır önbellek:** Açılışta `%TEMP%\RiaBrowser_<pid>_<zaman>` geçici profil klasörü açılır. *Araçlar → Önbelleği Şimdi Temizle* ile oturum verileri anında silinir; uygulama kapanırken geçici klasör diskten tamamen temizlenir.
- **Komut satırı desteği:** `RiaBrowser.exe http://localhost:8080` şeklinde başlangıç adresi verilebilir.

## `RiaBrowser.ini` Referansı
```ini
[General]
StartUrl = http://localhost/index.html
SingleTabMode = 1
Language = tr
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

- `SingleTabMode = 1`: Yıldızlı sitelerden açılan adres zaten bir sekmede açıksa yeni sekme açmak yerine o sekmeye geçer (`0` her zaman yeni sekme açar).
- `AllowRunApp = 1`: Web sayfalarından `window.runApp()` ile yerel program başlatmaya izin verir.
- `IgnoreCertificateErrors = 1`: Kendinden imzalı yerel HTTPS sertifika hatalarını engel çıkarmadan geçer.
- `ShowCertificateWarning = 0`: Sertifika hatası geçildiğinde üstte uyarı çubuğu gösterilip gösterilmeyeceğini belirler (`0` sessiz, `1` uyarı göster).
- `DisableTranslate = 1`: Sayfa çeviri bildirimini ("Türkçeye çevireyim mi?") kapatır.
- `BrowserPasswordManager = 0`: WebView2/Edge yerleşik şifre kaydetme ve otomatik doldurmasını açar/kapatır.
- `EnableRiaVault = 1`: Tam adres yoluna göre ayrılmış, ana parolalı `AES-256-GCM` (`PBKDF2-SHA256`) + yerel DPAPI hatırlamalı taşınabilir `RiaBrowser.vault` şifre kasasını etkinleştirir (kendi bilgisayarınızda parola sormaz, başka bilgisayara taşındığında bir kez ana parola ister).

## Çoklu Dil Desteği
Yeni bir dil eklemek için `lang\` klasörüne örneğin `de.ini` kopyalayıp `[Strings]` altındaki metinleri çevirin. **Araçlar → Ayarlar** penceresindeki Dil listesi `lang\*.ini` dosyalarını otomatik algılar.

## JavaScript → Yerel Uygulama Köprüsü (`window.runApp`)
Her sekmede `window.runApp(yol, argumanlar)` fonksiyonu otomatik tanımlıdır:

```html
<button onclick="window.runApp('notepad.exe', 'C:\\notlar\\ornek.txt')">
  Not Defteri ile Aç
</button>
<button onclick="window.runApp('C:\\Windows\\System32\\calc.exe', '')">
  Hesap Makinesi
</button>
```

## Lisans
Bu proje **GNU General Public License v3.0 (GPL-3.0)** ile lisanslanmıştır. Ayrıntılar için [LICENSE](LICENSE) dosyasına bakın.
