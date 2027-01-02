<!-- description: Bir veri aracısının silme taleplerinize verdiği yanıtlarla nasıl ilgilenileceği: onaylar, kimlik kontrolleri, retler ve Delistd'in otomatik olarak sınıflandırdıkları. -->

# Aracı yanıtlarını ele alma

Bir veri aracısı bir silme talebine yanıt verdiğinde ne yapılacağı. Çoğu yanıt depoda
değişiklik gerektirmez; gerektirenler, `data/brokers.yaml` dosyasına kaydedilen aracı düzeyindeki olgulardır.

## Yanıtlar size nasıl ulaşır

Yanıtlar, gönderim yaptığınız posta kutusuna düşer. `delistd monitor`, aracı alan adlı
postayı IMAP üzerinden çeker, her birini sınıflandırır (`internal/inbox/classify.go`) ve
geçmiş ile hat satırlarını yazar; `delistd pipeline` hâlâ bir insana ihtiyaç duyanı gösterir.
Gelen kutusunu elle okumak, veritabanı yazımları olmadan aynı iştir.

Talep başına durum (gönderildi, alındı, onaylandı, süresi geçti) posta kutunuzda ve
SQLite geçmişinde yaşar; bu depoda değil. `data/brokers.yaml` dosyasına yalnızca *aracının kendisiyle*
ilgili olgular girer. Burada neden bir inceleme durumu dosyası olmadığı için bkz.
[EU-NOTES.md](../EU-NOTES.md).

**Doğrulanmamış göndericiler.** `From` başlığı sahtelenebilir; bu yüzden başarı veya “veri tutulmuyor” gibi okunan bir yanıta ancak alıcı sunucu göndericiyi doğruladıysa (`dmarc=pass` veya gönderici alan adı için `dkim=pass`) ya da yanıt, Delistd'in o aracıya gönderdiği bir e-postanın `Message-ID` değerini alıntılıyorsa güvenilir. Aksi halde incelemeye alınır: “İnceleme gerekli” ile saklanır, güveni 0,5 ile sınırlanır ve talebin durumu değişmez; Hat sayfası okumanız için onu gösterir. `Authentication-Results` başlığına yalnızca authserv-id'si gelen kutusu ana makinesinin alan adıyla, bilinen bir sağlayıcıyla veya `inbox.auth_server_id` ile eşleştiğinde güvenilir, DKIM ise göndericinin alan adıyla imzalanmış olmalıdır (`header.d`; `header.i` yalnızca yedek olarak; esnek hizalama). Güvenilir başlığı olmayan posta sahte değil, doğrulanmamış sayılır. “İncelendi olarak işaretleyin” işareti kaldırır ve başarı veya veri yok yanıtında durumu uygular; incelenmiş bir yanıt, yeniden tarama veya `monitor --reclassify` ile yeniden işaretlenmez. Geri dönme bildirimleri de aynı denetimi görür ve Delistd'in gönderdiği bir `Message-ID` değerini alıntılayan geri dönme de doğrulanmış sayılır; gerçek bir aracı adresi için olan diğer her bildirim doğrulanmamış olarak raporlanır ve yalnızca `bounces clear --include-unverified` ile temizlenir. Yanıtın sayfası ve `delistd pipeline replies`, göndereninin neden doğrulanmadığını gösterir.

**Bir yanıtın türünü kendiniz belirlemek.** Sınıflandırıcı bir yanıtın ne anlama geldiğini anlayamadığında (“Hakkınızda herhangi bir kişisel veri tutmuyoruz”, “Verdiğiniz bilgilere ilişkin veriler silindi”), onu İnceleme gerekli bölümünden açın ve inceleme sayfasında “Türü kendiniz belirleyin” seçeneğini kullanın: tamamlandı, veri tutulmuyor, form gerekli, onay gerekli veya reddedildi. Tür tam güvenle saklanır, işaretler kalkar, yeniden tarama veya `delistd monitor --reclassify` ona dokunmaz ve aracının son talebi, yanıt o şekilde sınıflandırılmış gelmiş gibi ilgili aşamaya geçer (son gönderimden eski bir yanıt aşamayı olduğu gibi bırakır). CLI aynısını yapar: listelemek için `delistd pipeline replies --needs-review`, birini sonuçlandırmak için `delistd pipeline review <id> [--type t]`.

**Takip mektupları.** `options.followup` açıkken, süre dolduktan sonra hiç yanıt vermemiş bir aracı bir sonraki gönderimde bir takip mektubu (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`) alır; geçmişte ve kanıt raporunda bu şablon adıyla görünür. Herhangi bir yanıt, geri dönme veya sınıflandırılmamış bir yanıt dahil, bir sonraki gönderimi yeniden düz bir talep yapar; bu yüzden bir sonraki döngüden önce yanıtları sınıflandırın. Takip mektubundan sonra da sessiz kalan bir aracıya `resend_after_days` süresine kadar yeniden sorulmaz; bunun yerine `delistd complaint` ile bir şikâyet taslağı hazırlayın.

**Minimal mektuplar.** `options.minimal_details` açıkken mektuplar yalnızca ad, e-posta ve ülke taşır; bu yüzden daha fazla “sizi bulmak için daha fazla bilgiye ihtiyacımız var” yanıtı bekleyin. Bunlara aracının istediği ek ayrıntıyla elle yanıt verin; bu, bir aracı kusuru değil, kasıtlı bir ödünleşimdir.

**Başka bir alan adından gelen yanıtlar.** Bir yanıt önce göndericisinin alan adına, ardından onun bir alt alan adına göre bir aracıyla eşleştirilir (`intelius.com` için `mg.mailer.intelius.com`). En yakın dizinlenmiş üst alan adı kazanır ve `hubspot.com` gibi paylaşılan platformların hiçbir alt alan adı yoktur.

Kendi alan adından yanıt veren bir gizlilik platformu veya yardım masası (OneTrust, Zendesk, Jira), `In-Reply-To` veya `References` içinde alıntıladığı `Message-ID` ile eşleştirilir: aracı, talebi o kimliği taşıyan aracıdır. Yanıtın bulunma yolu alıntılanan kimlik olduğundan, böyle bir göndericiden gelen başarı veya “veri tutulmuyor” yanıtı için yine geçen bir `dmarc` veya `dkim` sonucu gerekir, aksi halde incelemeye alınır.

Bunların hiçbiri eşleşmediğinde `delistd monitor --unmatched`, yanıt gibi görünen son postaları (bir gizlilik platformunun alan adı veya gizlilikle ilgili bir konu) listeler ve `delistd monitor --attach <message-id> --broker <id>` birini adını verdiğiniz aracının altına kaydeder. Hat sayfasında bunun karşılığı Eşleşmeyen yanıtlar, ardından “Bu aracıya kaydedin”dir. Onu siz okursunuz, bu yüzden doğrulanmış sayılır ve platformun o konuşmadaki sonraki yanıtı kendiliğinden eşleşsin diye kendi `Message-ID` değeri saklanır. Siz eklemedikçe hiçbir şey saklanmaz.

Hâlâ eşleşmeyenler: bizden hiçbir şey alıntılamayan başka bir alan adından gelen yanıt (birçok destek bileti sistemi ilk onayını yeni bir konuşma olarak gönderir) ve elle gönderildi olarak işaretlenen gibi, saklanmış `Message-ID` değeri olmayan bir talebe verilen yanıt.

**Bir yanıtı hangi profil alır.** Birkaç profil bir posta kutusunu paylaştığında yanıt, alıntıladığı `Message-ID` değerini taşıyan e-postayı gönderen profilin altına kaydedilir (`In-Reply-To` veya `References`). Hiçbirini alıntılamayan bir yanıt, o aracıya en son e-posta gönderen profile gider.

**Bağlantı sınırları.** `monitor`, her gelen kutusuna bağlanmak için 30 saniye, IMAP komutu başına 60 saniye ve toplamda 5 dakika verir; böylece takılan bir sunucu taramayı durduramaz.

Bir yanıta işlem yaptıktan sonra onu gelen kutusundan çıkarın (Çöp kutusu olur: geri
alınabilir ve burada hiçbir şey çöpü boşaltmaz).

## Yanıt → eylem

Sınıflandırmalar `internal/inbox/response.go` içindeki `ResponseType` ile eşleşir.

| Yanıt şunu söylüyor | Tür | Eylem |
|---|---|---|
| Silme yapıldı / bastırıldı / “artık verilerinizi tutmuyoruz” | `success` | yok: postayı arşivleyin |
| Gerçek bir aracıdan “sizinle ilgili kayıt yok / eşleşme yok” | `no_data_held` (Veri tutulmuyor) | yok: hâlâ gerçek bir aracıdır, gelecekteki bir yeniden tarama sizi yeniden listeleyebilir |
| “Biz bir veri aracısı değiliz” / “yalnızca B2B, kapsam dışı” | `rejected` | şirketin gizlilik bildirimini inceleyin. Kendi müşterileri dışında kişi verisi tutmuyorsa: kaydı `data/brokers.yaml` dosyasından kaldırın, ardından sayı tabanını denetleyin (aşağıda). Kişileri yalnızca iş rollerinde tutuyorsa: `b2b: true` ayarlayın ve tarihli bir not ekleyin. Bir B2B şirketi listeden çıkarılmak isterse: kaldırın ve [broker-leads.md](broker-leads.md#removed-at-the-companys-request) dosyasına kaydedin |
| “Bunu e-postayla işlemeyiz - web formumuzu / portalımızı kullanın” | `form_required` | `email: ""` ayarlayın, belirttikleri forma `opt_out_url` ayarlayın/yenileyin, tarihli bir `notes:` satırı ekleyin |
| “Yalnızca X ülkesi için veri tutuyoruz; başka yerlerden bize talep göndermeyi bırakın” | - | `countries: [XX]` (ISO kodu) ayarlayın ve tarihli bir `notes:` satırı ekleyin; kaldırılmayı isterlerse bunun yerine kaydı kaldırın |
| Resmi kimlik belgesi olmadan işlem yapmayacak | - | önce `delistd pipeline refuse-id <id> --send` ile reddedin (GDPR ve UK GDPR talepleri). Israr ederlerse: `category: requires-id` ayarlayın, tarihli bir `notes:` satırı ekleyin (kullanıcılar bu kategoriyi toplu olarak hariç tutar) |
| Tıklanacak onay / kimlik bağlantısı | `confirmation_required` | tıklayın (veya `delistd confirm` çalıştırın): veri değişikliği yok. `confirm` yalnızca aracının kendi alan adındaki `https` bağlantılarını açar |
| “Yalnızca mobil reklam kimlikleri tutuyoruz; MAID / IDFA / AAID değerinizi gönderin” | herhangi biri (bir işaret, tür değil) | “Reklam kimliği istiyor” olarak işaretlenir. `delistd pipeline reply-adid <id> [--label phone] --send` veya inceleme sayfasındaki “Reklam kimliğiyle yanıtlayın” kutusuyla yanıtlayın. Kimlik, profilin `advertising_ids` alanından gelir ve aracının kendi adresine bir kez gider. Asla bir talep şablonuna veya `notes:` alanına koymayın. Daha önce saklanan yanıtlar `delistd monitor --reclassify` sonrasında işareti alır |
| Geri dönme / ölü adres | `bounced` | `delistd bounces mark <id>` ya da elle `email: ""` + tarihli not. Bir geri dönme nedeniyle gerçek bir aracıyı asla silmeyin: `internal/broker/broker.go` içindeki `MarkEmailUnreachable`, kayıt daha sonraki çalışan bir adres için hayatta kalsın diye vardır |
| Gerçek bir yasal istisnaya (FCRA / GLBA / DPPA) dayanarak reddediyor, gerçek bir çıkmaz | `rejected` | `email: ""` ayarlayın, dayanağı belirten tarihli bir `notes:` satırı ekleyin; satırı tutun (bkz. `goodhire` kaydı) |

Bir `no_data_held` yanıtı eylem gerektirmez, ancak önce kontrol edin: talep “Veri tutulmuyor” durumuna yalnızca yanıt güvenilirse (en az 0,7) ve inceleme için işaretlenmemişse geçer. “not found” veya “no record” gibi konu satırları tek başına ret sayılmaz; gövde karar verir. Hâlâ `rejected` gösteren ve kayıt yok diye okunan eski bir yanıt için yeniden sınıflandırma eylemini (`monitor --reclassify`) kullanın. Koşullu yanıtlar ve kimlik doğrulama istekleri hâlâ inceleme gerektirir.

Yeniden sınıflandırma, posta getirmeden kayıtlı metinden çalışır. Geçerli talebi ve geçersiz kılınmış bekleyen işi yalnızca son yanıt güvenilirse çözer ve daha yeni talepleri ve görevleri, tamamlanmış veya atlanmış işleri, elle yapılan hat ilerlemesini, özgün iletileri ve görev notlarını korur.

“Kaydı kaldırmak” ile “e-postayı boşaltmak” arasında bir yargı gerekir: şirket gerçekten
bir aracı değilse ve geri dönülecek bir şey yoksa silin; e-postayla ulaşamadığınız bir aracıysa
ya da hatırlamaya değer bir çıkmazsa boşaltın + not düşün.

## `data/brokers.yaml` dosyasını düzenleme

- **Tarihli notlar**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Mevcut bir notun geçmişini değiştirmek yerine ona ekleyin.
- **Commit'ler**: mümkün olduğunda commit başına bir kaydın değişikliği, `fix(brokers):` veya `chore(brokers):` kapsamıyla. Conventional Commits; release-please bunları okur.
- **Üretilen dosyalar**: `site/data/brokers.json` ve `site/data/guides.json`, `delistd guides` tarafından üretilir ve git tarafından yok sayılır; Hugo kılavuz sayfalarını bunlardan oluşturur (`site/content/brokers/_content.gotmpl`). Bir veri düzenlemesi için bunları yeniden üretmeyin.
- **Sayı tabanı**: her ekleme/kaldırmadan sonra `grep -c '^    - id:' data/brokers.yaml` komutunu çalıştırın. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, web sitesi ve web kurulum sayfasının hepsi “1,400+” iddiasında bulunur: gerçek sayıyı 1.400'in üzerinde tutun veya hepsini düzeltin ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI'ı da `MinSaneBrokerCount` (200) değerinin altında başarısız olur.
