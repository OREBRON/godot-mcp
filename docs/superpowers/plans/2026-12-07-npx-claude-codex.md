# Godot MCP için npm, Claude Code ve Codex dağıtım planı

**Hedef** — Godot projesini açan bir kullanıcı, repoyu klonlamadan ve Go kurmadan MCP araçlarına erişebilsin. İster `npx` ile sunucuyu tanımlasın, ister Claude Code veya Codex içinden GitHub'daki eklentiyi kursun. İlk başarı ölçütü, `project_info` çağrısının kullanıcının açtığı Godot projesini göstermesi.

**Dağıtım kararı** — MCP protokolünü mevcut Go programı konuşmaya devam edecek. npm ince bir başlatıcı ve platforma uygun binary sağlayacak. İki istemci eklentisi de aynı sürümü kullanacak. GitHub Releases üzerinden doğrudan binary kuranlar Node.js'e ihtiyaç duymayacak. npm ve npm kullanan eklentiler için Node.js ve npm gerekecek. Hedef istemciler yerel Claude Code ve Codex.

## Kullanıcının göreceği kurulum

Aşağıdaki adlar ve komutlar ilk yayından sonraki deneyimi tarif eder. npm'deki `godot-mcp` başka bir projeye ait. 7 Aralık 2026 kontrolünde önerilen `@orebron/godot-mcp` için yayımlanmış bir sürüm bulunamadı. Bu, npm'deki `@orebron` ad alanına yayın yetkisini doğrulamıyor. [Mevcut paketin npm kaydı](https://registry.npmjs.org/godot-mcp/latest)

| Kullanım | Hedef komut |
|---|---|
| Paketi hızlıca kontrol et | `npx -y @orebron/godot-mcp version` |
| MCP sunucusunu doğrudan başlat | `npx -y @orebron/godot-mcp` |
| Claude Code'a proje için MCP ekle | `claude mcp add --scope project --transport stdio godot -- npx -y @orebron/godot-mcp` |
| Codex'e MCP ekle | `codex mcp add godot -- npx -y @orebron/godot-mcp` |
| Claude Code eklentisini kur | `claude plugin marketplace add OREBRON/godot-mcp` ardından `claude plugin install godot-mcp@orebron` |
| Codex eklentisini kur | `codex plugin marketplace add OREBRON/godot-mcp` ardından `codex plugin add godot-mcp@orebron` |

Doğrudan başlatılan program stdio üzerinden MCP istemcisini bekler. Terminalde görünür bir doğrulama için `version` kullanılacak. Kullanıcı kendi istemcisinde MCP kaydı veya eklenti seçeneklerinden birini seçecek. CLI sözdizimleri yerel Claude Code 2.1.292 ve Codex CLI 0.160.0 yardımında kontrol edildi. 10 Aralık 2026'da Claude Code 2.1.340 ve Codex CLI 0.174.0 ile yeniden doğrulandı. Yayın testi gerçek kurulumdan sonra yapılacak. [Claude Code MCP](https://code.claude.com/docs/en/mcp) · [Codex MCP](https://developers.openai.com/codex/mcp/) · [npx](https://docs.npmjs.com/cli/v11/commands/npx/)

Tablodaki MCP kayıt komutları kısalık için sürümsüz yazıldı. Sürümsüz `npx` her açılışta registry'den `latest` etiketini sorabilir. Bu, açılışı yavaşlatır, istemcinin başlatma süresini aşabilir ve internet yokken sunucuyu başlatmayabilir. README'deki kayıt komutları `@orebron/godot-mcp@X.Y.Z` biçiminde tam sürüm göstersin. Yeni sürüme geçiş ayrıca anlatılsın. Eklentiler zaten tam sürümü başlatıyor.

## 1. Paket adını ve lisansı kesinleştir

- [ ] npm'de yayın yetkisi olan ad alanını doğrula. Başka bir ad alanı seçilirse komutları, platform paketlerini ve iki eklentiyi birlikte güncelle.
- [ ] Takip edilen dosyalarda bir `LICENSE` görünmüyor. Proje sahibinin seçtiği lisans metnini köke ekle. Aynı SPDX tanımlayıcısını npm paketlerinde kullan. Binary arşivleri, npm tarball'ları ve Godot addon ZIP'inde lisansın yer aldığını kontrol et.

## 2. Go binary'lerini npm üzerinden çalıştır

- [ ] `packaging/npm/package.json` içinde `bin.godot-mcp` girişini `bin/godot-mcp.cjs` dosyasına bağla. `optionalDependencies` içinde aynı tam sürümdeki altı platform paketini tanımla. Paketleri `@orebron/godot-mcp-{linux,darwin,win32}-{x64,arm64}` düzeninde üret. Her pakette `os`, `cpu` ve binary'nin kendisi bulunsun. GoReleaser'ın `windows` ve `amd64` adlarını npm'in `win32` ve `x64` değerlerine çevir. Windows dosyasında `.exe`, Unix dosyalarında çalıştırma biti korunmalı. Binary'ler `CGO_ENABLED=0` ile statik derlendiği için musl kullanan Linux'lara ayrı `libc` paketi gerekmez. [npm paket alanları](https://docs.npmjs.com/cli/v11/configuring-npm/package-json/)
- [ ] Başlatıcı kurulu platform paketini çözerek binary'yi çağıracak. Çalışma dizinini, ortamı, argümanları, stdin/stdout/stderr akışlarını ve çıkış kodunu koruyacak. Kapanma sinyallerini Go sürecine iletecek. Desteklenmeyen mimaride veya opsiyonel bağımlılıklar kapatıldığında stderr üzerinde çözüm gösterecek. `postinstall` ile GitHub'dan indirme gerekmeyecek.
- [ ] `cmd/godot-mcp/main.go` içindeki `config` bugün `os.Executable()` yolunu yazıyor. npm üzerinden çağrıldığında bu yol geçici npx önbelleğine işaret edebilir. Başlatıcı, Go sürecine kendi tam paket belirtecini bir ortam değişkeniyle iletsin, örneğin `GODOT_MCP_NPM_SPEC=@orebron/godot-mcp@X.Y.Z`. `config` bu değişken varsa Claude ve Codex için kalıcı, sürüme sabitlenmiş npm komutu üretsin. Yoksa bugünkü gibi mutlak binary yolunu yazsın. Proje yolu, `--godot` ve `--tools` seçeneklerini iki çıktıda da test et.
- [ ] `printConfig` yorumu ve README, mutlak yolu iki nedenle seçmişti: GUI uygulamaları kabuğun `PATH`'ini görmüyor ve Windows istemcileri `npx` gibi `.cmd` dosyalarını doğrudan başlatamıyor. npm yolu bu iki sorunu geri getiriyor. Eklentideki tek `.mcp.json` her platformda aynı komutu çalıştırdığı için Windows'a ayrı girdi yazılamıyor. 3. adımdan önce birini seç: (a) komut `node` olsun ve eklentideki küçük bir betik sabitlenmiş paketi çalıştırsın, çünkü `node.exe` doğrudan başlatılabilir; (b) Windows kullanıcılarını eklenti yerine native binary ve `config` çıktısına yönlendir. 4. adımdaki Windows testi bu kararı doğrular. GUI istemcileri (Claude Desktop, Cursor) için README native binary'yi önermeye devam etsin.

## 3. Tek GitHub deposundan iki istemci eklentisi sun

- [ ] Depo kökünde Claude için `.claude-plugin/marketplace.json`, Codex için `.agents/plugins/marketplace.json` oluştur. Her iki kataloğun adı `orebron`, eklenti adı `godot-mcp`, kaynak dizini `./plugins/godot-mcp` olsun. Böylece kullanıcı mevcut GitHub adresini ekleyebilir. [Claude marketplace yapısı](https://code.claude.com/docs/en/plugins/create-marketplace) · [Codex eklenti paketleme](https://developers.openai.com/plugins/build/plugins)
- [ ] Eklenti dizininde Claude için `.claude-plugin/plugin.json`, Codex için desteklenen `.codex-plugin/plugin.json` uyumluluk manifestini kullan. Claude'un keşfettiği ortak `.mcp.json` dosyasına Codex manifestinden açıkça başvur. Tek `godot` sunucu girdisi, yayımlanmış **tam npm sürümünü** başlatsın. Eklenti güncellendiğinde hangi binary'nin çalışacağı belli olsun. [Claude eklenti manifesti](https://code.claude.com/docs/en/plugins/manifest-reference) · [Codex manifest biçimleri](https://developers.openai.com/plugins/build/plugins)
- [ ] Yeni bir oturumda her iki istemcinin sunucuya verdiği çalışma dizinini ölç. Mevcut sıra `--project`, `GODOT_PROJECT`, sonra çalışma dizininden yukarıya doğru `project.godot` araması. Eklenti önbelleği dizininden başlatan bir istemcide o istemcinin belgelenmiş çalışma alanı yolunu geçir. Doğrudan MCP kaydında sabit proje isteyenler için `--project "/mutlak/proje/yolu"` örneğini göster.
- [ ] README'de Godot editör addon'unu ayrı, isteğe bağlı bir adım olarak göster. `project_info`, `script_check` ve oyun araçları editör addon'u olmadan kullanılabilir. Açık sahneyi düzenlemek için sürümle verilen `addons/godot_mcp` klasörü projeye kopyalanır ve Godot'ta **Project Settings → Plugins** altında etkinleştirilir. İstemci eklentisini kurmak kullanıcının Godot projesine dosya yazmaz.

## 4. Paketleri ve istemcileri yayın öncesi doğrula

- [ ] `go test -short ./...` ve mevcut Godot E2E testlerini çalıştır. Altı arşivden gerçek npm tarball'ları oluştur. Geçici yerel npm registry'sinde önce platform paketlerini, ardından ana paketi yayımla. Boş npm önbelleği olan ve reponun dışında çalışan bir kullanıcıyla kur. Böylece eksik dosya ve izin sorunları yakalanır.
- [ ] Linux, macOS ve native Windows'ta `version`, MCP `initialize`, `tools/list`, ardından demo proje üzerinde `project_info` çalıştır. Yalnız JSON-RPC'nin stdout'a yazıldığını kontrol et. En az bir boşluk içeren proje yolu kullan. Altı OS/CPU eşleşmesinin paket seçimini denetle ve hangi mimarilerde binary'nin fiilen çalıştırıldığını CI çıktısında göster.
- [ ] `claude plugin validate` ile kataloğu ve eklentiyi doğrula. Claude Code ve Codex'i ayrı, temiz profillerde aç. Her biri için önce doğrudan MCP kaydını, sonra ayrı bir profilde marketplace kurulumunu dene. Native Windows'ta paket komutunu istemcinin gerçekten başlatabildiğini doğrula. İstemci `npx.cmd` dosyasını doğrudan başlatamıyorsa o istemci için Windows'a uygun başlatmayı sağla ve tekrar test et.
- [ ] İki farklı projede açılan oturumlar kendi projelerini göstermeli. Addon kapalıyken `project_info`, addon etkin ve sahne açıkken `scene_tree` çalışmalı. MCP istemcisi kapanınca başlatıcı, sunucu ve başlatılmış oyun süreçlerinin kapandığını kontrol et.
- [ ] Zincir artık npx → node başlatıcı → Go. Ara katmanlardan biri SIGKILL ile öldürüldüğünde de Go sürecinin ve oyunun, istemci stdin'i kapatınca bittiğini kontrol et. Sürümsüz `npx` komutunun açılış süresini ve internet yokken davranışını ölç. Sonucu README'deki kayıt komutlarına yansıt.

## 5. Mevcut sürüm akışına bağla

- [ ] `.goreleaser.yaml` ve `.github/workflows/release.yml` zaten altı hedefi, checksum dosyasını ve Godot addon ZIP'ini üretiyor. Aynı `vX.Y.Z` etiketinden GitHub arşivlerini ve npm paketlerini üret. İki kez derleme yerine checksum'u doğrulanmış aynı binary'leri paketle.
- [ ] Mevcut build self-hosted Linux'ta. npm yayını için ayrı bir GitHub-hosted job, `id-token: write`, güncel desteklenen npm CLI ve paket başına trusted publisher tanımla. Trusted publisher, npm'de var olan bir paketin ayarlarından tanımlanır. Bu yüzden yedi paketin ilk yayını kısa ömürlü, yalnız yayın yetkili bir token ile elle yapılsın. Trusted publisher ondan sonra tanımlansın ve token silinsin. [npm trusted publishing](https://docs.npmjs.com/trusted-publishers/)
- [ ] README bugün "hiçbir workflow GitHub-hosted runner kullanmaz" diyor. npm yayın job'ı bu kuralı bilinçli olarak değiştiriyor. README'nin CI bölümünü buna göre güncelle ve job'ın yalnız yayınlanmış binary'leri indirip paketlediğini belirt.
- [ ] Sürüm bugün `plugin.cfg` ve `plugin.gd` içinde elle güncelleniyor. Plan buna yedi `package.json`, iki eklenti manifesti ve `.mcp.json` ekliyor. Etiketteki sürümü bu dosyaların hepsiyle karşılaştıran bir CI kontrolü ekle. Eşleşmeyen bir etikette yayın başlamasın.
- [ ] Önce altı platform paketini yayımla. Registry'de altısını da doğruladıktan sonra ana paketi yayımla. Yarım kalan yayını tekrarlarken mevcut sürümlerin bütünlük değerlerini karşılaştır ve eksik paketlerden devam et. Marketplace'in varsayılan dalındaki eklenti sürümünü ancak npm'deki tam sürümle temiz kurulum geçince ilerlet.
- [ ] README'nin başına iki istemci için seçim tablosu, `npx` hızlı kontrolü, Node.js/npm ve Godot 4.4+ gereksinimleri, native indirme bağlantısı ve editör addon'u adımını koy. İlk yayın sonrasında GitHub kataloğundan yapılan temiz kurulumda `project_info` başarılıysa ilgili kurulum yolunu duyur.
