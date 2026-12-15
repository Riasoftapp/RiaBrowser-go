# RiaBrowser-go

**RiaBrowser**, Windows için **Go**, **HTML/CSS/JS** ve **Microsoft Edge WebView2** ile geliştirilmiş, **%100 taşınabilir**, **sıfır önbellekli** ve **çok sekmeli** masaüstü web tarayıcısı ve yerel uygulama başlatıcısıdır.

- Türkçe dokümantasyon: [README_TR.md](README_TR.md)
- English documentation: [README_EN.md](README_EN.md)
- GitHub Wiki: [RiaBrowser-go Wiki](https://github.com/Riasoftapp/RiaBrowser-go/wiki)
- Teknik şartname: [00-projectdocs/Proje Teknik şartnamesi.txt](00-projectdocs/Proje%20Teknik%20%C5%9Fartnamesi.txt)

## Öne Çıkan Özellikler
- Harici DLL gerektirmeyen tek taşınabilir `RiaBrowser.exe` (`CGO_ENABLED=0`, ~3,3 MB)
- İki katmanlı hibrit pencere: klasik Windows menü çubuğu + gömülü HTML/CSS/JS arayüz + her sekme için ayrı gerçek WebView2 denetleyicisi
- Taşınabilir `RiaBrowser.ini` ve `lang\tr.ini` / `lang\en.ini` çoklu dil desteği (Kayıt Defteri ve `AppData` kullanılmaz)
- Sıfır önbellek: geçici `%TEMP%\RiaBrowser_*` profili çıkışta diskten tamamen silinir
- Her sekmede `window.runApp(path, args)` yerel uygulama çalıştırma köprüsü (Ayarlar'dan açılıp kapatılabilir)
- Kendinden imzalı yerel HTTPS sertifika desteği (`IgnoreCertificateErrors`, `ShowCertificateWarning`)

## Hızlı Derleme
```powershell
powershell -ExecutionPolicy Bypass -File .\sh\derle.ps1
```
Çıktı: `bin\RiaBrowser.exe`

## Gereksinim
- Windows 10 / 11 (64-bit)
- [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/en-us/microsoft-edge/webview2/#download)
