<!-- description: Delistd'in anlamsal sürümlemesinin 1.x'te neyi vaat ettiği: küçük sürümler arasında bozulmayacak yapılandırma, CLI, veri ve API yüzeyi. -->

# Kararlılık ve sürümleme

Delistd [anlamsal sürümlemeyi](https://semver.org/) izler. Çalışan bir kurulumu bozabilecek bir değişiklik yeni bir ana sürüm gerektirir; yeni özellikler küçük sürümlerle, düzeltmeler ve aracı listesi güncellemeleri yama sürümleriyle gelir.

Bu sayfa, “çalışan bir kurulum”un ne sayıldığını tanımlar.

## Kararlı: bir ana sürüm içinde bozulmaz

- **`config.yaml`**: [configuration.md](configuration.md#every-key) ve [commands.md](commands.md#configuration) içindeki şemada yer alan her anahtar; `social.*`, `inbox.account_replies` ve `options.no_local_law` dahil. 3.0'da çalışan bir yapılandırma, her 3.x'te yüklenmeye ve aynı şekilde davranmaya devam eder. Yeni anahtarlar isteğe bağlıdır ve eski davranışa varsayılan olur. Eski biçimler hâlâ yüklenir ve bir sonraki kayıtta güncel biçimde yeniden yazılır:
  - 1.x biçimleri ilk yüklemede taşınır (özgün dosya `config.yaml.1x.bak` olarak saklanır): 0.11 öncesi üst düzey `profile:` bloğu `profiles: [{id: default}]` olur ve serbest metin bir `country` ISO koduna dönüşür
  - `email.provider` artık okunmaz; bir sonraki kayıtta düşer
  - `smtp.use_tls` açıkça ayarlanabilir
  - `pipeline.auto_confirm` gibi kaldırılmış anahtarlar yok sayılır
- **`delistd --help` ve `delistd <command> --help` ile gösterilen CLI komutları ve bayrakları**:
  - Adlar, bağımsız değişkenler ve anlamlar aynı kalır.
  - Çıkış kodları: 0 başarı, sıfırdan farklı başarısızlık demektir. İki bayrak bunları bilerek kullanır: `update-brokers --check` bir güncelleme olduğunda 1 ile çıkar ve `audit-brokers --fail-on-dead` bir aracı ölü olduğunda sıfırdan farklı çıkar. `fill` ve `confirm`, bir çalıştırmadaki her öğe başarısız olduğunda sıfırdan farklı çıkar; `update-brokers` ise e-posta adreslerinin %20'sinden fazlasını değiştiren bir listeyi reddettiğinde sıfırdan farklı çıkar (`--force` onu uygular).
  - Emekliye ayrılmış bir bayrak, bir sonraki ana sürüme kadar kullanımdan kaldırma uyarısıyla çalışmaya devam eder. (`monitor --once` 1.x'te emekliye ayrıldı ve 2.0'da kaldırıldı; `auto --once` farklı, güncel bir bayraktır.)
- **`history.db`**: yükseltmeler ilk çalıştırmada elle bir adım olmadan otomatik olarak taşınır. Bir yükseltmeden sonra eski bir sürüme geri dönmek desteklenmez.
- **`brokers.yaml` biçimi** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` ve isteğe bağlı `countries` ve `language`): herhangi bir 3.x sürümünde `update-brokers`, güncel listeyi `main`'den getirir; bu yüzden biçim yalnızca isteğe bağlı alanlar kazanabilir. Kendi `options.broker_file` listeleriniz geçerli kalır.
- **`delistd export --format json`** alan adları: alanlar eklenebilir, asla yeniden adlandırılmaz veya kaldırılmaz. Kanıt raporunu işleyen araçlar bunlara güvenebilir. 1.3, `pipeline_set_by` ile `no_data_held` yanıtını ve hat değerini ekledi; tüketiciler bilmedikleri değerleri yok saymalıdır.

## Kapsanmayanlar: her sürümde değişebilir

- Web arayüzü: sayfaları, rotaları, HTMX uç noktaları ve düzeni. Yerel bir arayüzdür, API değildir.
- İnsan tarafından okunabilir CLI çıktısı: tablolar, emoji ve ifadeler. Makine tarafından okunan her şey için `export --format json` kullanın.
- Silme talebi ve şikâyet mektuplarının ifadesi, çevirileri ve web arayüzünün çevrilmiş metni. Aracı yanıtları neyin işe yaradığını öğrettikçe iyileştirilir.
- `delistd mcp` (MCP sunucusu, araç adları ve bağımsız değişkenleri ile `approve`/`pending` alt komutları). Deneyseldir ve buraya terfi ettirilene kadar kararlılık sözleşmesinin dışındadır.
- Aracı listelerinin, `data/social.yaml` (hesap silme kontrol listesi) ve `data/authorities.yaml` dosyalarının ve kurulumdaki posta sağlayıcısı ön ayarlarının içeriği. Ön ayarlar yalnızca alanları önceden doldurur; bu yüzden değişen bir ön ayar kayıtlı bir yapılandırmayı asla değiştirmez.
- Proje web sitesinin sayfa üreticisi `guides` gibi gizli komutlar.
- `internal/` altındaki Go paketleri. Delistd bir programdır, kütüphane değildir.

## Eraser → Delistd yeniden adlandırması

Proje 2.3'te Eraser'dan Delistd'e yeniden adlandırıldı. Eski adların hepsi 2.x boyunca çalışmaya devam etti. 3.0, `eraser` komutunu, `ERASER_*` ortam değişkenlerini ve `ghcr.io/drumandbytes/eraser` görüntü etiketini kaldırdı; neyi değiştirmeniz gerektiğini [upgrading-to-3.0.md](upgrading-to-3.0.md) listeler. İki yönlendirme kalır: `eraser.drumandbytes.dev` → `delistd.dev` (yol korunur) ve tap'in `delistd` olarak yeniden adlandırdığı `eraser` Homebrew cask'i.

Eski Go modül yolu `github.com/drumandbytes/eraser/cmd/eraser@latest` 2.x için hiç çalışmadı (Go, `/v2` modül soneki olmayan v2+ etiketlerini yok sayar) ve eski yol altında sessizce v1.8.0'ı kurdu. `@main`, Homebrew, Docker veya bir sürüm indirmesi kullanın. Go modül yolları için yönlendirme yoktur.

Nelerin adının değiştiği ve mevcut kurulumların nasıl taşındığı [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names) içindedir.
