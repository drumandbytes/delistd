---
title: "Bir aracı sizi yok saydığında"
description: "Bir veri aracısı talebinizi yok saydığında: süreler, saklanacak kanıtlar ve bir denetim makamına nasıl şikâyet edileceği, nelerin beklenmesi gerektiğiyle birlikte."
---

Çoğu aracı, talep eline ulaştığında uyar: işi talebin kendisi ve yarattığı sorumluluk görür. Bazıları uymaz; o durumda izlenecek yol şudur.

## 1. Süreyi bilin

- GDPR (AB/AEA): veri sorumlusunun talebi aldığı günden itibaren bir ay.
  Yalnızca ilk ay içinde gerekçesiyle birlikte size bildirmişlerse iki ay daha
  uzatılabilir.
- Birleşik Krallık GDPR'ı: aynı, bir ay, iki ay uzatılabilir.
- CCPA (Kaliforniya): 45 gün, bildirimle bir kez toplam 90 güne uzatılabilir.
- Diğer ABD eyalet yasaları: genellikle 45 gün (bazıları 30), çoğunlukla bir
  uzatma ile.

Otomatik bir “e-postanızı aldık” yanıt değildir. Süre; esaslı bir yanıt, silme
onayı ve gerekçeli bir ret olmadan geçtiğinde aşılmış olur.

## 2. Kanıtları saklayın

`delistd export` komutunu çalıştırın. Aracı başına tek bir belge üretir: neyin ne
zaman gönderildiği, talebin bir kopyası, her yanıt ve tarihi, mevcut hat aşaması
ve **süresi geçmiş olup esaslı yanıt vermemiş** veri sorumlularının açık bir
listesi. Süre, aracının son esaslı yanıtından sonraki ilk gönderimden başlar; otomatik yeniden gönderimler onu yeniden başlatmaz. `--format html`, bir şikâyete eklemek üzere PDF olarak temiz biçimde
yazdırılır.

Şunları gösterebiliyorsanız şikâyet daha güçlü olur:

- özgün talep (tarih, alıcı, tam metin);
- teslim edildiğinin kanıtı (geri dönmemiş olması veya talebi alıntılayan bir yanıt);
- varsa her türlü alındı bildirimi veya kısmi yanıt, tarihleriyle;
- sürenin geçtiği tarih;
- ret durumunda: belirttikleri gerekçe, böylece neden geçerli olmadığını söyleyebilirsiniz.

`delistd export`, posta sağlayıcınızdan gelen ham teslim makbuzu dışında bunların
hepsini bir araya getirir; onu da saklayın.

## 3. Doğru denetim makamını seçin

GDPR 77. madde uyarınca, yaşadığınız, çalıştığınız veya ihlalin gerçekleştiği
AB/AEA ülkesinin veri koruma makamına şikâyette bulunabilirsiniz; seçim sizindir.
[Makamlar sayfası](/tr/authorities/) hepsini listeler; `delistd export` da
ülkenizdeki makamı belirtir.

- Sınır ötesi aracılar: yine *yerel* makamınıza başvurursunuz. Birkaç AB ülkesinde
  faaliyet gösteren bir şirket için bu makam, tek durak mekanizması uyarınca
  aracının “lider” makamıyla koordinasyon sağlar; bunun hangisi olduğunu bulmanız
  ya da yurt dışında başvurmanız gerekmez.
- Almanya: özel bir şirkete karşı şikâyet için federal BfDI'ye değil, kendi
  federal eyaletinizin (Land) denetim makamına gidin. BfDI sitesi 16 eyalet
  makamının listesine bağlantı verir.
- Birleşik Krallık: ICO'ya şu adresten şikâyet edin:
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Şikâyeti iletin

Her makam şikâyetleri ücretsiz kabul eder, çoğu çevrimiçi bir form aracılığıyla.
Şunları ekleyin:

- kimliğiniz ve iletişim bilgileriniz;
- aracının adı ve (biliniyorsa) adresi;
- ne istediğiniz ve ne zaman istediğiniz ve 17. maddeye dayandığınız;
- ne yaptıkları ya da yapmadıkları, tarihleriyle;
- ek olarak `delistd export` PDF'i ve posta kayıtlarınız;
- ne istediğiniz: verilerinizi silmeleri ve bunu onaylamaları yönünde bir karar.

Avukata ihtiyacınız yoktur ve belirli bir zarara uğramış olmanız gerekmez.

## 5. Neler beklemeli

- Makam, ilerleme hakkında sizi üç ay içinde bilgilendirmek zorundadır ve sessiz
  kalırsa ya da şikâyeti haklı bir neden olmadan reddederse bunu mahkemeye
  (78. madde) taşıyabilirsiniz.
- Sonuçlar, aracıya yazılan bir mektuptan (çoğu zaman tek başına yeterlidir)
  silme yönünde bağlayıcı bir karara ve bir para cezasına kadar değişir.
- Çoğu makam yavaştır; dosyalar bir ile birkaç yıl sürebilir. Ancak açık bir şikâyet
  başlı başına şirket üzerinde baskıdır ve birçok aracı, makam iletişime geçer
  geçmez bireysel talebi çözer.

## 6. Tazminat

GDPR 82. madde, bir ihlalin yol açtığı maddi *veya* manevi zarar (sıkıntı dahil)
için tazminat hakkı verir. Talepler ülkenizin olağan hukuk mahkemelerine, çoğu
zaman küçük talepler usulüyle gider. Tek bir yok sayılmış silme talebi için
hükmedilen tutarlar mütevazıdır, ancak bu seçenek vardır.

## 7. noyb ve toplu yollar

[noyb.eu](https://noyb.eu) kullanıma hazır şikâyet şablonları yayımlar ve
bazen stratejik davaları doğrudan üstlenir. Bazı ülkeler ayrıca tüketici veya
gizlilik kuruluşlarının 80. madde uyarınca temsili davalar açmasına izin verir.

## 8. Amerika Birleşik Devletleri

- Kaliforniya: yanıt vermeyen bir işletmeyi California Privacy
  Protection Agency'ye (CPPA) veya eyalet başsavcılığına bildirin.
- Diğer eyaletler: şikâyetler eyalet başsavcılığına gider; silme yükümlülüğünün
  yerine getirilmemesi nedeniyle genellikle bireysel dava hakkı yoktur.
- Kaliforniya DELETE Act: sakinler, eyaletin DROP platformu aracılığıyla tüm
  kayıtlı veri aracılarına tek bir silme talebi gönderebilir
  ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Aracılar talepleri
  1 Ağustos 2026'dan beri işlemek zorundadır ve eşleştirmeden sonra silmek için
  90 günleri vardır. Önce bunu kullanın, sonra sizi yok sayan tek tek aracıların
  peşine düşün.

---

*Bunların hiçbiri hukuki tavsiye değildir. Herhangi bir makama ilettiklerinizden
siz sorumlusunuz.*
