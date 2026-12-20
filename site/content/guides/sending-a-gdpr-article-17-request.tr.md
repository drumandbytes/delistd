---
title: "GDPR 17. madde talebi gönderme"
description: "Bir GDPR 17. madde silme talebi göndermek: ne yazmalı, kime göndermeli, aracıların nasıl yanıt vermesi gerektiği ve yasal olarak ileri sürebilecekleri istisnalar."
---

AB veya AEA'da yaşıyorsanız, **GDPR'ın 17. maddesi** bir şirketin hakkınızda
tuttuğu kişisel verileri silmesini isteme hakkı verir. Veri aracıları GDPR
kapsamında “veri sorumluları”dır ve bu hak onlara tam anlamıyla uygulanır;
onlara hiç kayıt olmamış olmanız ya da şirketin AB dışında yerleşik olması,
AB'deki kişilere ilişkin veri işlediği sürece fark etmez.

## “Kişisel verileriniz” ne sayılır

Sizi tanımlayan ya da size bağlanabilen her şey: adınız, adresleriniz (güncel ve
eski), telefon numaralarınız, e-posta adresleriniz, doğum tarihiniz, akrabalarınız
ve yakın çevreniz, iş ve mülk kayıtlarınız ve bir aracının bunlardan oluşturduğu
her profil veya puan. Yalnızca bir önizleme sayfasında gösterilen alanların değil,
**hepsinin** silinmesini isteme hakkınız vardır.

## Ne göndermeli

Kısa bir e-posta yeterlidir. Şunları içermelidir:

1. **Sizi tanımlayın**: tam adınız, e-postanız ve (kaydı bulabilmeleri için)
   posta adresiniz, ayrıca bir aracının sizi dizinlemiş olabileceği eski adlar,
   e-postalar veya adresler.
2. **Talebi belirtin**: **GDPR'ın 17. maddesi** uyarınca silinme hakkınızı
   kullandığınızı ve hakkınızdaki tüm kişisel verilerin silinmesini istediğinizi.
3. İş bittiğinde **yazılı onay isteyin**.
4. İsteğe bağlı olarak **19. maddeyi** anın: aracı, verilerinizi sattığı veya
   paylaştığı her tarafa da silme konusunu bildirmek zorundadır (bu imkânsız olmadıkça veya
   orantısız bir çaba gerektirmedikçe) ve siz isterseniz bu alıcıları
   adıyla belirtmelidir.

Gerekçe göstermek zorunda değilsiniz. “Veriler toplanma amacı bakımından artık
gerekli değil” ve “işlemeye itiraz ediyorum” (17(1)(a) ve (c)) gerekçelerinin
ikisi de varsayılan olarak bir aracı için geçerlidir.

Delistd'in `gdpr` şablonu bunların hepsini kapsar. Kendiniz göndermek için
`delistd draft <broker-id>` komutunu çalıştırın (veya web arayüzündeki **E-posta**
sayfasını açın) ve sonucu posta istemcinize yapıştırın.

## Kime gönderilmeli

Aracının gizlilik veya veri koruma adresine. [Aracı dizini](/tr/brokers/), Delistd'in
her biri için kayıtlı tuttuğu adresi listeler; bir aracı talepleri yalnızca bir
web formu veya özel bir portal aracılığıyla kabul ediyorsa, onun yerine o bağlantı
gösterilir. Formlarını kullanmak sorun değildir; yasal süre aynıdır.

## Kimlik doğrulama

Bir aracı, harekete geçmeden önce kimliğinizi doğrulamanızı isteyebilir (madde
12(6)), ancak talebin **orantılı** olması gerekir. Zaten ellerinde bulunan
e-posta adresini doğrulamak ya da dosyanızdaki birkaç veri noktasını eşleştirmek
makuldür. Pasaportunuzun tam bir kopyası genellikle makul değildir; kimlik
gönderecekseniz fotoğrafı, belge numarasını ve kaydınızı eşleştirmek için
gerekmeyen alanları karartın. Bir aylık süre, yalnızca orantılı bir doğrulama
talebine yanıt vermenizin gerçekten gerektirdiği süre kadar durur.

## Sonra ne olur

- Veri sorumlusunun, talebi aldığı tarihten itibaren yanıt vermek için **bir ayı** vardır. Gerçekten
  karmaşık veya çok sayıdaki talepler için bunu **iki ay daha** uzatabilir, ancak
  yalnızca uzatmayı *ve gerekçesini* ilk ay içinde size bildirirse. Sade bir silme
  nadiren buna gerekçe olacak kadar karmaşıktır.
- Yanıt, esaslı bir cevap, “tamamlandı” ya da gerekçeli bir ret demektir;
  otomatik bir alındı bildirimi değildir.
- Tamamen veya kısmen reddederlerse, **nedenini**, hangi istisnaya dayandıklarını
  ve bir denetim makamına şikâyet edebileceğinizi ve mahkemeye gidebileceğinizi
  size bildirmek zorundadırlar.
- Talep “açıkça temelsiz veya aşırı” olmadıkça ücret alamazlar; tek, sıradan bir
  silme talebi bunların hiçbiri değildir.

## Bir aracının yasal olarak ileri sürebileceği istisnalar

Madde 17(3), bir veri sorumlusunun talebinize rağmen *belirli* verileri
tutmasına, şu amaçlar için hâlâ gerekli olması halinde izin verir:

- ifade ve bilgi edinme özgürlüğü hakkının kullanılması;
- bir yasal yükümlülüğe uyulması veya kamu yararına yürütülen bir görevin
  yerine getirilmesi;
- kamu yararına arşivleme, bilimsel veya tarihsel araştırma ya da istatistik;
- hukuki taleplerin tespiti, kullanılması veya savunulması.

Bir veri aracısı için bunlar, pazarlama veya kişi arama profilinin kendisini
neredeyse hiçbir zaman kapsamaz. Biri ileri sürülürse, tam olarak hangi verilere
uygulandığını belirtmelerini ve geri kalanını silmelerini isteyin.

## “Hakkınızda hiçbir veri tutmuyoruz”

Bazı aracılar, özellikle reklam teknolojisi şirketleri, kayıtlarını adınıza değil
çerezlere veya cihaz tanımlayıcılarına göre tutar ve sizi bulamadıklarını
söyleyebilir. Adınıza, e-postanıza veya posta adresinize bağlı hiçbir verinin
tutulmadığını yazılı olarak onaylamalarını ve sonradan eşleşen her şeyi
silmelerini isteyin. Bu yazılı “veri yok” yanıtı başlı başına yararlı bir
kanıttır.

## İlgili haklar

- **15. madde (erişim)**: silme talebinden önce ya da onunla birlikte, hangi
  verileri tuttuklarını ve kimlerle paylaştıklarını sorun.
- **21. madde (itiraz)**: doğrudan pazarlama amaçlı işleme için doğrudan itiraz
  edebilirsiniz ve veri sorumlusu durdurmak zorundadır; istisna yoktur.

## Sizi yok sayarlarsa

Bkz. [Bir aracı sizi yok saydığında](/tr/guides/when-a-broker-ignores-you/).
