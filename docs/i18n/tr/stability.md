<!-- description: Delistd'in anlamsal sürümlemesinin 1.x'te neyi vaat ettiği: küçük sürümler arasında bozulmayacak yapılandırma, CLI, veri ve API yüzeyi. -->

# Kararlılık ve sürümleme

Delistd [anlamsal sürümlemeyi](https://semver.org/) izler. Çalışan bir kurulumu bozabilecek bir değişiklik yeni bir ana sürüm gerektirir; yeni özellikler küçük sürümlerle, düzeltmeler ve aracı listesi güncellemeleri yama sürümleriyle gelir.

Bu sayfa, “çalışan bir kurulum”un ne sayıldığını tanımlar.

## Kararlı: bir ana sürüm içinde bozulmaz

- **`config.yaml`**: [configuration.md](configuration.md#every-key) ve [commands.md](commands.md#configuration) içindeki şemada yer alan her anahtar; `social.*`, `inbox.account_replies` ve `options.no_local_law` dahil. 4.0'da çalışan bir yapılandırma, her 4.x'te yüklenmeye ve aynı şekilde davranmaya devam eder. Yeni anahtarlar isteğe bağlıdır ve varsayılan olarak eski davranışı korur; `inbox.auth_server_id` böyle ek bir anahtardır. Eski biçimler hâlâ yüklenir ve bir sonraki kayıtta güncel biçimde yeniden yazılır:
  - `email.provider` artık okunmaz; bir sonraki kayıtta düşer
  - `smtp.use_tls` açıkça ayarlanabilir
  - `options.english_copy` (isteğe bağlı liste, ek): yok veya boş olması eski, yalnızca yerel metinli mektupları korur
  - `pipeline.auto_confirm` gibi kaldırılmış anahtarlar yok sayılır
- **`delistd --help` ve `delistd <command> --help` ile gösterilen CLI komutları ve bayrakları**:
  - Adlar, bağımsız değişkenler ve anlamlar aynı kalır.
  - Çıkış kodları: 0 başarı, sıfırdan farklı başarısızlık demektir. İki bayrak bunları bilerek kullanır: `delistd update --check` bir güncelleme olduğunda 1 ile çıkar ve `audit-brokers --fail-on-dead` bir aracı ölü olduğunda sıfırdan farklı çıkar. `fill` ve `confirm`, bir çalıştırmadaki her öğe başarısız olduğunda sıfırdan farklı çıkar; `delistd update` ise girdilerin %20'sinden fazlasının e-postası, `opt_out_url` değeri, web sitesi alan adları veya kimliği değişen bir listeyi reddettiğinde sıfırdan farklı çıkar (`--force` onu uygular).
  - Kullanımdan kaldırılması planlanan bir bayrak, bir sonraki ana sürüme kadar kullanımdan kaldırma uyarısıyla çalışmaya devam eder. (`monitor --once` 1.x'te kullanımdan kaldırılacak olarak işaretlendi ve 2.0'da kaldırıldı; `auto --once` farklı, güncel bir bayraktır.)
- **`history.db`**: yükseltmeler ilk çalıştırmada elle bir adım olmadan otomatik olarak taşınır. Sütunlar yalnızca eklenir; `broker_responses.reviewed`, `broker_responses.unverified` ve `removal_requests.minimal` (öncesinden kalan satırlar için 0) bu tür eklemelerdir. Bir yükseltmeden sonra eski bir sürüme geri dönmek desteklenmez.
- **`brokers.yaml` biçimi** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` ve isteğe bağlı `countries`, `language` ve `search_url`): herhangi bir 3.x sürümünde `delistd update`, güncel listeyi `main`'den getirir; bu yüzden biçim yalnızca isteğe bağlı alanlar kazanabilir. Bir `id`, `[A-Za-z0-9][A-Za-z0-9._-]*` ile eşleşir (gönderilenler küçük harflidir); büyük harf içeren bir kimlik için taslak ve ekran görüntüsü dosya adı, küçük harfli kimlik artı kısa bir karmadır. Kendi `options.broker_file` listeleriniz geçerli kalır. `delistd update` yalnızca listelerin imzalı sürümlerini yükler; `--url` ile seçtiğiniz imzasız bir `brokers.yaml` dosyasını da kabul eder.
- **`delistd export --format json`** alan adları: alanlar eklenebilir, asla yeniden adlandırılmaz veya kaldırılmaz. Kanıt raporunu işleyen araçlar bunlara güvenebilir. 1.3, `pipeline_set_by` ile `no_data_held` yanıtını ve hat değerini ekledi; her talep `minimal` taşır (mektubun `minimal_details` ile gönderilip gönderilmediği; eski satırlar için false); tüketiciler bilmedikleri değerleri yok saymalıdır.
- **`delistd mcp`**: araçların adları, bağımsız değişkenleri ve sonuçları ile `approve`/`pending` alt komutları. Yeni araçlar, isteğe bağlı bağımsız değişkenler ve sonuç alanları eklenebilir.

## Kapsanmayanlar: her sürümde değişebilir

- Web arayüzü: sayfaları, rotaları, HTMX uç noktaları ve düzeni. Yerel bir arayüzdür, API değildir.
- İnsan tarafından okunabilir CLI çıktısı: tablolar, emoji ve ifadeler. Makine tarafından okunan her şey için `export --format json` kullanın.
- Silme talebi ve şikâyet mektuplarının ifadesi, çevirileri ve web arayüzünün çevrilmiş metni. Aracı yanıtları neyin işe yaradığını öğrettikçe iyileştirilir.
- Aracı listelerinin, `data/social.yaml` (hesap silme kontrol listesi) ve `data/authorities.yaml` dosyalarının ve kurulumdaki posta sağlayıcısı ön ayarlarının içeriği. Ön ayarlar yalnızca alanları önceden doldurur; bu yüzden değişen bir ön ayar kayıtlı bir yapılandırmayı asla değiştirmez.
- Proje web sitesinin sayfa üreticisi `guides` gibi gizli komutlar.
- `internal/` altındaki Go paketleri. Delistd bir programdır, kütüphane değildir.

## 4.0'da kaldırılanlar

4.0'ın neleri kaldırdığı ve neleri değiştirmeniz gerektiği [upgrading-to-4.0.md](upgrading-to-4.0.md) sayfasındadır.

## Eraser → Delistd yeniden adlandırması

Proje 2.3'te Eraser'dan Delistd'e yeniden adlandırıldı. Eski adların hepsi 2.x boyunca çalışmaya devam etti. 3.0, `eraser` komutunu, `ERASER_*` ortam değişkenlerini ve `ghcr.io/drumandbytes/eraser` görüntü etiketini kaldırdı; neyi değiştirmeniz gerektiğini [upgrading-to-3.0.md](upgrading-to-3.0.md) listeler. İki yönlendirme kalır: `eraser.drumandbytes.dev` → `delistd.dev` (yol korunur) ve tap'in `delistd` olarak yeniden adlandırdığı `eraser` Homebrew cask'i.

Eski Go modül yolu `github.com/drumandbytes/eraser/cmd/eraser@latest` 2.x için hiç çalışmadı (Go, `/v2` modül soneki olmayan v2+ etiketlerini yok sayar) ve eski yol altında sessizce v1.8.0'ı kurdu. `@main`, Homebrew, Docker veya bir sürüm indirmesi kullanın. Go modül yolları için yönlendirme yoktur.

Nelerin adının değiştiği ve mevcut kurulumların nasıl taşındığı [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names) içindedir.
