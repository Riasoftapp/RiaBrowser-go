# RiaBrowser-go — Proje Kuralları

Go + HTML + CSS + WebView2 ile yazılmış, taşınabilir, sıfır önbellekli, çok sekmeli hibrit masaüstü tarayıcı ve web uygulama başlatıcısı.

## Teknoloji ve Mimari
- **Dil / Derleme:** Go (64-bit Windows, `CGO_ENABLED=0`, tek taşınabilir `RiaBrowser.exe`, harici DLL yok).
- **Motor:** Microsoft Edge WebView2 Runtime (`github.com/wailsapp/go-webview2`).
- **İki katmanlı hibrit pencere:**
  - **Üst katman (arayüz):** Menü çubuğu, gezinme/adres çubuğu, sekme şeridi, Ayarlar ve Hakkında pencereleri, gömülü HTML + CSS + JS (`//go:embed`) ile çalışan bir WebView2 alanında sunulur.
  - **Alt katman (web sayfaları):** Her açık sekme kendi gerçek WebView2 örneğine (`edge.Chromium`) sahiptir; etkin sekme gösterilir, diğer sekmeler gizlenir. Böylece dış siteler çerçeve (`iframe`) engeline takılmaz ve `window.runApp()` her sekmede çalışır.
- **Taşınabilirlik:** `RiaBrowser.ini` ve `lang\tr.ini`, `lang\en.ini` dosyaları çalıştırılabilir dosyanın yanında tutulur. Kayıt defteri veya AppData yazılmaz.
- **Sıfır önbellek:** Açılışta sistem geçici klasörü (`%TEMP%`) altında benzersiz `RiaBrowser_<pid>_<ts>` klasörü açılır; tüm WebView2 örnekleri bu ortak ortamı kullanır. "Önbelleği Şimdi Temizle" ve uygulama kapanışı sırasında veriler silinir.

## Klasör Düzeni
- `00-projectdocs\` — Teknik şartname ve proje dokümanları.
- `_90_arsiv\` — Değiştirilen dosyaların yedekleri (`<ad>.<uzantı>.bak-YYYYAAGG-SSDDSS`).
- `ui\` — Gömülü HTML, CSS ve JS arayüz dosyaları (`index.html`, `styles.css`, `app.js`).
- `sh\` — Derleme ve bakım betikleri (`derle.ps1`, `README.md`).
- `bin\` — Derlenmiş taşınabilir `RiaBrowser.exe` çıktısı.

## İsimlendirme ve Kod Kuralları
- Kaynak koddaki tüm değişken, sabit, yapı, fonksiyon ve INI anahtar adları İngilizce olur (şartname gereği).
- Türkçe metinler `lang\tr.ini`, İngilizce metinler `lang\en.ini` içindedir; eksikse ilk açılışta otomatik üretilir.
- Mevcut PureBasic sürümüyle (`Riahtml`) INI uyumu korunur: `[General]`, `[Window]`, `[Session]`, `[StarredSites]`.

## Dikkat Edilecek Tuzaklar
- Tüm Win32 pencere ve WebView2 COM çağrıları **ana UI iş parçacığında** (`runtime.LockOSThread()`) çalışmalıdır; arka plan goroutine'lerinden doğrudan COM çağrısı yapılmaz.
- WebView2 odaklıyken kısayollar (F5, F11, Ctrl+T, Ctrl+W) çalışması için hem WebView2 `AcceleratorKeyPressed` olayı hem pencere klavye işleyicisi kullanılır.
- Modal pencereler (Ayarlar, Hakkında, Yıldız Ekle) açıldığında alt WebView2 sekmesi gizlenip üst arayüz WebView2 tüm pencere alanını kaplar; kapatılınca normal üst+alt yerleşime dönülür (çünkü WebView2 HWND çocukları HTML üstüne çizilir).
- Çalışan `RiaBrowser.exe` varken üzerine derlenemez; önce süreç kapatılır.
