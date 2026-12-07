<!-- description: Her Delistd komutu, bayrağı ve config.yaml anahtarı: silme taleplerini gönderme, gelen kutunuzu izleme ve yerel web arayüzünü çalıştırma. -->

# Komutlar ve yapılandırma

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Komutlar

`profile`, `add-broker` ve `list-brokers` dışındaki her komut genel bir `--profile <id>` bayrağını kabul eder; tek profille atlayın, birkaç profil olduğunda zorunludur ([multi-profile.md](multi-profile.md)). `--config <path>` ve `--brokers <path>` de geneldir.

| Komut | Ne yapar |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Web arayüzü (ikili dosyaya çift tıklamanın çalıştırdığı şey). `--listen` ve `--allowed-hosts` kapsayıcılar ve yerel ağlar içindir ([docker.md](docker.md)) |
| `init` | Etkileşimli yapılandırma kurulumu |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Silme taleplerini gönderir; `--manual`, her birini kendinizin göndermesi için listede sizi dolaştırır |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | E-postaları stdout'a veya aracı başına bir `.eml` olarak oluşturur |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Elle gönderilmiş bir talebi kaydeder |
| `monitor [--days 7] [--watch] [--reclassify]` | Gelen kutusunu yanıtlar için tarar; `--reclassify`, sınıflandırıcıyı kayıtlı her yanıt üzerinde yeniden çalıştırır |
| `status [--limit 50]` / `pipeline` | Geçmiş ve istatistikler; hangi aracıların takip gerektirdiği |
| `confirm` / `fill` | Aracı e-postalarındaki onay bağlantılarına tıklar; kaldırma formlarını bir tarayıcıyla doldurur. `DELISTD_CHROME_URL=http://host:9222` mevcut bir Chrome'a bağlanır ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Bir veri koruma makamı veya noyb şikâyeti için kanıt raporu |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Süresi geçmiş her veri sorumlusu (veya adı verilenler) için makamın dilinde bir GDPR 77. madde şikâyeti taslağı hazırlar (24 dil; `--lang en` İngilizceyi zorlar). Metin dosyaları, 0600 kipi; yalnızca GDPR/UK GDPR makamları |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Aracı listesi; yalnızca profilinizin ülkesinden başka ülkelere bakan aracılar hariç |
| `add-broker` | Kendi aracınızı ekler |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Bir e-posta geri döndüğünde kaydı düzeltir; geri dönen adresleri bulur ve temizler |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | MX ve web sitesi canlılık denetimi; `--fix` ölü e-posta alan adlarını temizler |
| `validate-brokers [file]` | Yapısal denetim (kimlikler, adlar, bölgeler, e-postalar, URL'ler; sorunda sıfırdan farklı çıkış); bağımsız değişken olmadan her iki yerleşik listeyi denetler |
| `update-brokers [--check]` | En son listeyi getirir (koşullu; `~/.delistd/brokers.yaml` dosyasına yazar) |
| `auto [--once] [--every 6h]` | Gözetimsiz döngü: her profil için zamanı gelenleri gönderir, ardından gelen kutularını tarar |
| `schedule install\|remove\|status` | launchd veya systemd'nin `auto --once` komutunu her 6 saatte bir çalıştırmasını sağlar |
| `passphrase set\|clear` | Kayıtlı posta parolaları için ek bir kapı ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Adlandırılmış profiller |
| `oauth login [--client-id ID] [--email ADDRESS]` | Outlook.com'a bir cihaz koduyla oturum açar ve bunu gönderim ve gelen kutusu hesabı olarak kaydeder ([outlook.md](outlook.md)); mevcut bir yapılandırma gerekir. `--client-id`, bir yapılandırma `client_id` değeri veya `DELISTD_OAUTH_CLIENT_ID` aksini söylemedikçe Delistd'in ortak Microsoft uygulamasını kullanır |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | stdio üzerinden yerel MCP sunucusu (deneysel); ajan toplu işlemlerini onaylar veya listeler ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Bakımcı: web sitesinin kılavuz sayfalarını oluşturduğu verileri yazar |

**Aracı listesi.** İkili dosyaya gömülüdür. `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` ve `serve` için sıra şöyledir: `--brokers <path>`, ardından `options.broker_file`, ardından `options.broker_list: verified` (kayıt defterlerinden alınan daha küçük liste, `data/brokers-verified.yaml`), ardından `~/.delistd/brokers.yaml` (`update-brokers` çıktısı), ardından gömülü tam liste. `send --list full|verified`, tek bir çalıştırma için `options.broker_list` değerini geçersiz kılar. Diğer komutlar (`audit-brokers`, `guides`, `list-brokers`) her zaman tam listeyi kullanır. `add-broker` ve `cleanup-bounces`, bir kaynak kopyasında `./data/brokers.yaml` dosyasını (veya `--brokers` dosyasını) düzenler; kurulu bir kopya kendi kayıtlarınızı `~/.delistd/brokers.local.yaml` dosyasına yazar; bu dosya kullanımdaki listenin üzerine birleştirilir (aynı kimlik: sizinki kazanır) ve `update-brokers` ona asla dokunmaz. Kurulu bir `cleanup-bounces --remove` (ve web arayüzünün Temizle düğmesi) yalnızca geri dönen adresi `~/.delistd/dead-emails.yaml` dosyasına kaydeder: geçerli e-postası orada olan her aracı e-postası temizlenmiş ve tarihli bir notla yüklenir, kaydın geri kalanı liste güncellemelerini izlemeye devam eder; sonraki bir liste o aracıya yeni bir adres verirse yeni adres kullanılır. Eski sürümler temizlenmiş kaydın tamamını `brokers.local.yaml` dosyasına kopyalıyordu; listeyi yüklemek, dokunulmamış bu tür kopyaları `dead-emails.yaml` kayıtlarına dönüştürür ve düzenlediğiniz her şeyi olduğu gibi bırakır.

**Seçim bayrakları.** `--region` ve `--category`, `send`, `draft`, `mark-sent`, `list-brokers` ve `audit-brokers` üzerinde tekrarlanabilir veya virgül alabilir (değerler bir bayrak içinde VEYA, bayraklar arasında VE ile birleşir); `send` ayrıca `--broker` ve `--exclude` alır. `--status eligible` (varsayılan), hiç gönderilmemiş, başarısız olmuş veya son başarının en az 25 gün önce olması anlamına gelir.

**Otomasyon.** `auto --once` bir döngü çalıştırır; onsuz `auto`, ön planda her `--every` (en az 1 saat) aralıkla döner ve işletim sistemi işi kuruluyken başlamayı reddeder. `schedule install`, 00:07, 06:07, 12:07 ve 18:07'de `auto --once --config <abs path>` çalıştıran bir launchd ajanı (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, çıktı yapılandırmanın yanındaki `auto.log` dosyasında) veya bir systemd kullanıcı zamanlayıcısı (`delistd-auto.timer`, çıktı journal'da) yazar; kaçırılan zaman dilimleri uyanınca çalışır. Günlük değil, 6 saatte bir olmasının nedeni, `daily_send_limit` değerinin kayan bir 24 saatlik pencere olmasıdır: tam 24 saat sonraki bir çalıştırma sınırı hâlâ dolu bulurdu. Tüm kipler yapılandırma dizinindeki `auto.lock` dosyasını paylaşır; böylece döngüler asla çakışmaz ve son sonucu `auto-state.json` dosyasına yazar (`schedule status` bunu gösterir).

Web arayüzünün Ayarlar → Otomasyon kartı, terminal olmadan aynısını yapar: işletim sistemi işini kurun veya kaldırın, uygulama içi zamanlayıcıyı açın (`schedule.enabled`: `serve` açıkken her 6 saatte bir `auto --once` komutunu alt süreç olarak çalıştırır) ya da bir döngüyü hemen çalıştırın. Her profili kapsar. “Tümüne gönder”, bir döngü kilidi tutarken reddeder ve günlük sınır nedeniyle duraklatılıp başlangıçta sürdürülen bir iş, duraklatıldığından beri gönderilen aracıları atlar.

**Web arayüzü karşılıkları.** `export`, Geçmiş → Kanıtı dışa aktar'dır; `complaint`, Geçmiş → Şikâyet mektupları'dır (bir .zip, aynı dil kuralları); `mark-bounced`, Aracılar sayfasında Gönderildi durumunun yanındaki “geri döndü mü?” bağlantısıdır; `update-brokers`, Ayarlar → Aracı Listesi'dir (çalışan sunucunun listesini de yeniden yükler); `add-broker`, Aracılar → + Aracı ekle'dir. Ortak liste bakımı (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) ve tarayıcı otomasyonu (`fill`, `confirm`) yalnızca CLI'da kalır. Tam eşleme: [ui-cli-parity.md](ui-cli-parity.md).

## Yapılandırma

`delistd mcp`, web arayüzünün yapılandırmasını, aracı listesini, profillerini ve geçmişini paylaşır; toplu işlemler yalnızca siz onayladıktan sonra başlar ([mcp.md](mcp.md)). Deneyseldir ve kararlılık sözleşmesinin dışındadır ([stability.md](stability.md)).

Kullanıcı yapılandırması `~/.delistd/config.yaml` dosyasında saklanır (tam şema için `config.example.yaml` dosyasına bakın). Başlıca bölümler:

- `profiles`: kişi başına bir kayıt: `id` (sabit, geçmişte saklanır, `delistd init`'in oluşturduğu için `default`) + ad/adres/e-posta + eski kimlikler altında dizinlenmiş kayıtları yakalamak için `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` (`delistd init` / `delistd profile edit` içinde ve web profil formunda, satır başına bir tane düzenlenebilir). Her kayıt, aşağıdaki paylaşılan bloklar yerine ayrılmış bir hesap üzerinden göndermek/izlemek için kendi `mail.email`/`mail.inbox` değerini ayarlayabilir; bkz. [multi-profile.md](multi-profile.md). `passphrase_protected` (üst düzey), `delistd passphrase set` tarafından ayarlanır ve posta parolalarını parola ifadesiyle korunmuş olarak işaretler. `country`, bir ISO 3166-1 alpha-2 koddur (`init` ve web formu bir ad kabul eder ve kodu saklar). Bir 1.x yapılandırması (üst düzey `profile:` bloğu, serbest metin ülke, `email.provider`) ilk yüklemede taşınır ve özgün dosya parolaları boşaltılmış olarak kaydedilir
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS varsayılan olarak açıktır: 465 numaralı bağlantı noktası = örtük TLS, diğer her bağlantı noktası = zorunlu STARTTLS; `use_tls: false` yalnızca kullanıcı adı olmadan kabul edilir (yerel bir aktarıcı). Geri döngü ana makineleri (Proton Mail Bridge) sertifika doğrulamasını atlar. `provider:` isteğe bağlıdır (yalnızca `smtp` kabul edilir). Kurulum ön ayarları `internal/config/providers.go` içinde yer alır
- `options`: `template` (`gdpr`/`ccpa`/`generic` ya da kendi `custom_template` metninizi kullanmak için `custom`: yerleşik alanlara sahip Go şablonu, isteğe bağlı ilk satır `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (kendi listenizin yolu), `regions`, `excluded_brokers`, `excluded_categories` (bir kategorideki her aracıyı atla, ör. `requires-id`), `send_mode` (`manual` = Delistd asla göndermez; `draft` / `send --manual` ile oluşturun, `mark-sent` ile kaydedin; `email:` bloğu gerekmez)
- `email.smtp` / `inbox` ayrıca Outlook.com için `auth: oauth2` ve `client_id` alır; `delistd oauth login` tarafından yazılır (yenileme belirteci `password` içinde şifreli olarak saklanır). Bkz. [outlook.md](outlook.md)
- `inbox`: IMAP ayarları (`provider` = `server`/`port` değerlerini dolduran bir ön ayar kimliği ya da doğrudan kendiniz ayarlayın; 993 = TLS, diğer bağlantı noktaları = STARTTLS), `monitor`/`pipeline`/web arayüzünün gelen kutusu taraması için. Kendi `mail.inbox` geçersiz kılmasını ayarlamayan her profil arasında varsayılan olarak paylaşılır ([multi-profile.md](multi-profile.md#shared-inbox) bölümüne bakın); `monitor` bir çalıştırmada her ayrı gelen kutusunu tarar, web arayüzünün tarama/yeniden taraması yalnızca etkin profilin kendi gelen kutusunu
- `pipeline`: `fill` için tarayıcı otomasyonu ayarları
- `schedule`: `enabled: true`, çalışan bir `delistd serve`'ün her 6 saatte bir otomatik döngü çalıştırmasını sağlar (`schedule install`'dan gelen işletim sistemi işi kurulu değilse uygulama içi yedek; kuruluyken yok sayılır). Web arayüzünün Ayarlar → Otomasyon kartından da ayarlanır
