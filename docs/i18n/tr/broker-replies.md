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

**Doğrulanmamış göndericiler.** `From` başlığı sahtelenebilir; bu yüzden başarı veya "veri tutulmuyor" gibi okunan bir yanıta ancak alan sunucu göndericiyi doğruladıysa (`dmarc=pass` veya gönderici alan adı için `dkim=pass`) ya da yanıt, Delistd'in o aracıya gönderdiği bir e-postanın `Message-ID` değerini alıntılıyorsa güvenilir. Aksi halde saklanır, "needs review" olarak işaretlenir, güveni 0,5 ile sınırlanır ve hat aşamasını ilerletmez; Hat sayfası okumanız için onu gösterir. `Authentication-Results` başlığı olmayan posta sahte değil, doğrulanmamış sayılır. Geri dönme bildirimleri de aynı denetimi görür: DMARC veya DKIM geçmeyen gerçek bir aracı adresi için olan bildirim doğrulanmamış olarak raporlanır ve asla otomatik temizlenmez.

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
| “Biz bir veri aracısı değiliz” / “yalnızca B2B, kapsam dışı” | `rejected` | kaydı `data/brokers.yaml` dosyasından kaldırın, ardından sayı tabanını denetleyin (aşağıda) |
| “Bunu e-postayla işlemeyiz - web formumuzu / portalımızı kullanın” | `form_required` | `email: ""` ayarlayın, belirttikleri forma `opt_out_url` ayarlayın/yenileyin, tarihli bir `notes:` satırı ekleyin |
| “Yalnızca X ülkesi için veri tutuyoruz; başka yerlerden bize talep göndermeyi bırakın” | - | `countries: [XX]` (ISO kodu) ayarlayın ve tarihli bir `notes:` satırı ekleyin; kaldırılmayı isterlerse bunun yerine kaydı kaldırın |
| Resmi kimlik belgesi olmadan işlem yapmayacak | - | `category: requires-id` ayarlayın, tarihli bir `notes:` satırı ekleyin (kullanıcılar bu kategoriyi toplu olarak hariç tutar) |
| Tıklanacak onay / kimlik bağlantısı | `confirmation_required` | tıklayın (veya `delistd confirm` çalıştırın): veri değişikliği yok. `confirm` yalnızca aracının kendi alan adındaki `https` bağlantılarını açar |
| Geri dönme / ölü adres | `bounced` | `delistd mark-bounced <id>` ya da elle `email: ""` + tarihli not. Bir geri dönme nedeniyle gerçek bir aracıyı asla silmeyin: `internal/broker/broker.go` içindeki `MarkEmailUnreachable`, kayıt daha sonraki çalışan bir adres için hayatta kalsın diye vardır |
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
- **Sayı tabanı**: her ekleme/kaldırmadan sonra `grep -c '^    - id:' data/brokers.yaml` komutunu çalıştırın. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, web sitesi ve web kurulum sayfasının hepsi “1,300+” iddiasında bulunur: gerçek sayıyı 1.300'in üzerinde tutun veya hepsini düzeltin ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI'ı da `MinSaneBrokerCount` (200) değerinin altında başarısız olur.
