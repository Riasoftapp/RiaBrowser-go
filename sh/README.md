# sh — RiaBrowser-go Betikleri

- `derle.ps1`: Birim testlerini çalıştırır, Windows ikon ve sürüm bilgisini gömer ve harici DLL gerektirmeyen taşınabilir `bin\RiaBrowser.exe` dosyasını derler (`CGO_ENABLED=0`, `-H windowsgui`).
- `kurulum-olustur.ps1`: Güncel `bin\RiaBrowser.exe` dosyasını paketleyerek `dist\RiaBrowser-v<sürüm>-Setup.exe` (WinRAR SFX kurulum — hedef klasör seçimi, Masaüstü ve Başlat Menüsü kısayolları, gömülü ikon) ve `dist\RiaBrowser-v<sürüm>-portable.zip` çıktılarını üretir.
