<!-- description: Delistd'in anlamsal sürümlemesinin 1.x'te neyi vaat ettiği: küçük sürümler arasında bozulmayacak yapılandırma, CLI, veri ve API yüzeyi. -->

# Kararlılık ve sürümleme

Delistd [anlamsal sürümlemeyi](https://semver.org/) izler. Çalışan bir kurulumu bozabilecek bir değişiklik yeni bir ana sürüm gerektirir; yeni özellikler küçük sürümlerle, düzeltmeler ve aracı listesi güncellemeleri yama sürümleriyle gelir.

Bu sayfa, “çalışan bir kurulum”un ne sayıldığını tanımlar.

## Kararlı: bir ana sürüm içinde bozulmaz

- **`config.yaml`**: [configuration.md](configuration.md#every-key) ve [commands.md](commands.md#configuration) içindeki şemada yer alan her anahtar; `social.*`, `inbox.account_replies` ve `options.no_local_law` dahil. 3.0'da çalışan bir yapılandırma, her 3.x'te yüklenmeye ve aynı şekilde davranmaya devam eder. Yeni anahtarlar isteğe bağlıdır ve varsayılan olarak eski davranışı korur; `inbox.auth_server_id` böyle ek bir anahtardır. Eski biçimler hâlâ yüklenir ve bir sonraki kayıtta güncel biçimde yeniden yazılır:
  - 1.x biçimleri ilk yüklemede taşınır (özgün dosya `config.yaml.1x.bak` olarak saklanır): 0.11 öncesi üst düzey `profile:` bloğu `profiles: [{id: default}]` olur ve serbest metin bir `country` ISO koduna dönüşür
  - `email.provider` artık okunmaz; bir sonraki kayıtta düşer
  - `smtp.use_tls` açıkça ayarlanabilir
  - `options.english_copy` (isteğe bağlı liste, ek): yok veya boş olması eski, yalnızca yerel metinli mektupları korur
  - `pipeline.auto_confirm` gibi kaldırılmış anahtarlar yok sayılır
- **`delistd --help` ve `delistd <command> --help` ile gösterilen CLI komutları ve bayrakları**:
  - Adlar, bağımsız değişkenler ve anlamlar aynı kalır.
  - Çıkış kodları: 0 başarı, sıfırdan farklı başarısızlık demektir. İki bayrak bunları bilerek kullanır: `delistd update --check` bir güncelleme olduğunda 1 ile çıkar ve `audit-brokers --fail-on-dead` bir aracı ölü olduğunda sıfırdan farklı çıkar. `fill` ve `confirm`, bir çalıştırmadaki her öğe başarısız olduğunda sıfırdan farklı çıkar; `delistd update` ise girdilerin %20'sinden fazlasının e-postası, `opt_out_url` değeri, web sitesi alan adları veya kimliği değişen bir listeyi reddettiğinde sıfırdan farklı çıkar (`--force` onu uygular).
  - Kullanımdan kaldırılması planlanan bir bayrak, bir sonraki ana sürüme kadar kullanımdan kaldırma uyarısıyla çalışmaya devam eder. (`monitor --once` 1.x'te kullanımdan kaldırılacak olarak işaretlendi ve 2.0'da kaldırıldı; `auto --once` farklı, güncel bir bayraktır.)
- **`history.db`**: yükseltmeler ilk çalıştırmada elle bir adım olmadan otomatik olarak taşınır. Sütunlar yalnızca eklenir; `broker_responses.reviewed`, `broker_responses.unverified` ve `removal_requests.minimal` (öncesinden kalan satırlar için 0) bu tür eklemelerdir. Bir yükseltmeden sonra eski bir sürüme geri dönmek desteklenmez.
- **`brokers.yaml` biçimi** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` ve isteğe bağlı `countries`, `language` ve `search_url`): herhangi bir 3.x sürümünde `delistd update`, güncel listeyi `main`'den getirir; bu yüzden biçim yalnızca isteğe bağlı alanlar kazanabilir. Bir `id`, `[A-Za-z0-9][A-Za-z0-9._-]*` ile eşleşir (gönderilenler küçük harflidir); büyük harf içeren bir kimlik için taslak ve ekran görüntüsü dosya adı, küçük harfli kimlik artı kısa bir karmadır. Kendi `options.broker_file` listeleriniz geçerli kalır.
- **`delistd export --format json`** alan adları: alanlar eklenebilir, asla yeniden adlandırılmaz veya kaldırılmaz. Kanıt raporunu işleyen araçlar bunlara güvenebilir. 1.3, `pipeline_set_by` ile `no_data_held` yanıtını ve hat değerini ekledi; her talep `minimal` taşır (mektubun `minimal_details` ile gönderilip gönderilmediği; eski satırlar için false); tüketiciler bilmedikleri değerleri yok saymalıdır.

## Kapsanmayanlar: her sürümde değişebilir

- Web arayüzü: sayfaları, rotaları, HTMX uç noktaları ve düzeni. Yerel bir arayüzdür, API değildir.
- İnsan tarafından okunabilir CLI çıktısı: tablolar, emoji ve ifadeler. Makine tarafından okunan her şey için `export --format json` kullanın.
- Silme talebi ve şikâyet mektuplarının ifadesi, çevirileri ve web arayüzünün çevrilmiş metni. Aracı yanıtları neyin işe yaradığını öğrettikçe iyileştirilir.
- `delistd mcp` (MCP sunucusu, araç adları ve bağımsız değişkenleri ile `approve`/`pending` alt komutları). Deneyseldir ve kararlı kapsama alınana kadar kararlılık sözleşmesinin dışındadır.
- Aracı listelerinin, `data/social.yaml` (hesap silme kontrol listesi) ve `data/authorities.yaml` dosyalarının ve kurulumdaki posta sağlayıcısı ön ayarlarının içeriği. Ön ayarlar yalnızca alanları önceden doldurur; bu yüzden değişen bir ön ayar kayıtlı bir yapılandırmayı asla değiştirmez.
- Proje web sitesinin sayfa üreticisi `guides` gibi gizli komutlar.
- `internal/` altındaki Go paketleri. Delistd bir programdır, kütüphane değildir.

## Delistd 4.0'da kalkacaklar

Bunlar 3.x'te hâlâ çalışır. Delistd her biri için bir not yazdırır ve bunu yalnızca kurulumunuz için geçerliyse yapar (Ayarlar sayfası birincisini ve üçüncüsünü de gösterir). Zaten güncel olan bir kurulum hiçbir şey görmez.

- **Diğer bölgelerin yanında `global`**: `options.regions` veya `--region` içinde, örneğin `[eu, global]`. Bugün `global`, listenin her aracıyla eşleşmesini sağlar. 4.0'da bunu yapmayı bırakır; böylece `[eu, global]`, `[eu]` gibi davranır. Tek başına `[global]` yalnızca global aracıları seçer. Yalnızca EU'yu kastettiyseniz `global` değerini kaldırın; global aracılar herhangi bir bölge kümesi için zaten dahildir ve boş bir liste hâlâ herkes anlamına gelir.
- **1.x yapılandırma dosyaları ve eski Eraser adı.** 4.0, 1.x `config.yaml` dosyasını dönüştürmeyi bırakır (3.x'teki her yükleme bunu zaten yapar ve `config.yaml.1x.bak` dosyasını saklar), eski `eraser/config-secret/v1` anahtarıyla mühürlenmiş bir e-posta parolasını okumayı bırakır ve Eraser adıyla kurulmuş bir işletim sistemi zamanlamasını algılamayı bırakır. 3.x'teki bir yükleme, böyle bir parolayı kendiliğinden güncel anahtarla yeniden kaydeder; yapamazsa (salt okunur veya parola korumalı yapılandırma), parolayı Ayarlar'da ya da `delistd init` ile yeniden girin. Eski bir zamanlamayı `delistd schedule install` ile değiştirin.
- **`~/.eraser` veri dizini.** 4.0 yalnızca `~/.delistd` içine bakar. Not verilerinizin `~/.eraser` içinde olduğunu söylüyorsa `mv ~/.eraser ~/.delistd` komutunu çalıştırın.
- **Eski komut adları.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. Eski adlar, 4.0 onları kaldırana kadar aynı işi yapar; betiklerinizde bunları değiştirin. `audit-brokers` ve `validate-brokers` kaldırılmıyor: yalnızca artık `--help` çıktısında gösterilmiyorlar.

## Eraser → Delistd yeniden adlandırması

Proje 2.3'te Eraser'dan Delistd'e yeniden adlandırıldı. Eski adların hepsi 2.x boyunca çalışmaya devam etti. 3.0, `eraser` komutunu, `ERASER_*` ortam değişkenlerini ve `ghcr.io/drumandbytes/eraser` görüntü etiketini kaldırdı; neyi değiştirmeniz gerektiğini [upgrading-to-3.0.md](upgrading-to-3.0.md) listeler. İki yönlendirme kalır: `eraser.drumandbytes.dev` → `delistd.dev` (yol korunur) ve tap'in `delistd` olarak yeniden adlandırdığı `eraser` Homebrew cask'i.

Eski Go modül yolu `github.com/drumandbytes/eraser/cmd/eraser@latest` 2.x için hiç çalışmadı (Go, `/v2` modül soneki olmayan v2+ etiketlerini yok sayar) ve eski yol altında sessizce v1.8.0'ı kurdu. `@main`, Homebrew, Docker veya bir sürüm indirmesi kullanın. Go modül yolları için yönlendirme yoktur.

Nelerin adının değiştiği ve mevcut kurulumların nasıl taşındığı [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names) içindedir.
