---
title: "Gizlilik"
description: "Bu web sitesinin topladıkları (çerezsiz, toplu ziyaret sayıları), makinenizdeki Delistd aracının toplamadıkları (kullanımınıza dair hiçbir şey bize ulaşmaz) ve ücretli kurulum yardımı istediğinizde Drumandbytes OÜ'nün sakladıkları."
---

Bu çeviri kolaylık içindir; geçerli olan İngilizce sürümdür.

Bu ad altında üç farklı şey var ve yanıtları çok farklı: neredeyse hiçbir şey toplamayan araç ve bu web sitesi ile bilgilerinizden bazılarını gerçekten saklayan isteğe bağlı ücretli kurulum hizmeti.

## Araç

Delistd kendi makinenizde çalışır. Profiliniz, iletişime geçtiğiniz aracılar ve aldığınız her yanıt o makinedeki yerel bir veritabanında kalır. Silme talepleri doğrudan posta hesabınızdan aracıya gider.

Bize hiçbir şey gönderilmez. Hesap yok, eşitleme yok, telemetri yok ve yolda bize ait bir sunucu yok. Delistd'i kaç kişinin kullandığını ya da hangi aracılara yazdıklarını söyleyemeyiz, çünkü bunların hiçbirini almayız.

Bu, aracın yapısından kaynaklanır; kaynak kodunda kendiniz kontrol edebilirsiniz.

### Makinenizden neler çıkar

Delistd'in kurduğu tek bağlantılar bunlardır. Her biri kaynak kodunda görülebilir.

| Nereye | Ne alır | Ne zaman |
| --- | --- | --- |
| E-posta sağlayıcınız | Gönderdiğiniz silme talepleri (SMTP) ve yanıtları okumak için bir oturum açma (IMAP). Kopyaları açarsanız (varsayılan olarak kapalı), her e-posta kendi adresinize de gönderilir | Gönderdiğinizde veya yanıt aradığınızda |
| Veri aracıları | Talebin kendisi: adınız ve girdiğiniz bilgiler, kendi posta kutunuzdan e-posta ile. Kaldırma formları ve onay bağlantıları aracının sitesinde açılır | Gönderdiğinizde, form doldurduğunuzda veya bir bağlantıyı onayladığınızda |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Herkese açık aracı listesinin indirilmesi. Bilgilerinizden hiçbiri yok; istek yalnızca `delistd-update-brokers` der | Yalnızca `delistd update` çalıştırdığınızda veya Ayarlar'daki düğmeye bastığınızda. Yeni liste bildirimini açarsanız (varsayılan olarak kapalıdır) Delistd ayrıca günde bir kez sorar. Delistd'e bağlı bir yapay zekâ asistanı da sorabilir. |
| Microsoft | Outlook.com, Hotmail ve Live hesapları için oturum açma | Oturum açarken ve belirteç yenilendiğinde |
| Yapay zekâ asistanınız | `delistd mcp` çalıştırıp bir toplu işlemi onaylarsanız araçların döndürdükleri | Yalnızca `delistd mcp` çalışırken |

Başka hiçbir yerle iletişim kurulmaz. Delistd yeni sürüm denetlemez, başka sitelerden yazı tipi veya betik yüklemez ve çökme raporu göndermez. [Güvenlik ve gizlilik modeli](https://github.com/drumandbytes/delistd/blob/main/docs/security.md), bunların her birinin kodda nerede uygulandığını listeler.

### Outlook.com'a oturum açma

Microsoft, Outlook.com, Hotmail ve Live hesapları için yalnızca OAuth kabul eder. Bu oturum açmayı kullanırsanız, Delistd'i Microsoft'un kendi sayfasında onaylarsınız ve bilgisayarınız doğrudan Microsoft ile konuşur. Oturum açma bilgisi (bir yenileme belirteci) bilgisayarınızda, bir parola gibi şifrelenerek saklanır ve yalnızca taleplerinizi göndermek ve yanıtları okumak için kullanılır. Drumandbytes, “Delistd” uygulamasını Microsoft'a kaydetti ancak hiçbir belirteç, posta veya kimin oturum açtığına dair liste almaz. Hesabınızın sağlayıcısı olarak Microsoft, oturum açmayı kendi gizlilik koşulları uyarınca işler. Microsoft'un onay sayfası uygulamayı doğrulanmış bir yayıncıya (Drumandbytes OÜ) ait olarak gösterir. Delistd'in erişimini Microsoft hesabınızın uygulama izinlerinden istediğiniz zaman iptal edebilirsiniz.

## Bu web sitesi

Site, Cloudflare Pages tarafından sunulan statik sayfalardır. Cloudflare onun
önünde durur ve iki tür toplu sayım tutar:

- Sayfa görüntülemeleri (Cloudflare Web Analytics): hangi sayfaların ziyaret
  edildiği, yaklaşık kaç kez ve yönlendirenler.
- Yönlendirmeler: bir ziyareti hangi sitenin veya bağlantının getirdiği:
  yönlendiren sitenin adı (veya kendi bağlantılarımıza eklediğimiz kısa bir
  etiket) ve sorgu dizesi olmadan sayfa yolu. Üç ay saklanır.

Hiçbiri çerez bırakmaz, siteler arası tanımlayıcı kullanmaz veya IP adresinizi
saklamaz. Bunlarda sizi ayırt etmemizin bir yolu yoktur; tıklanacak bir çerez
başlığının olmamasının nedeni de budur.

Bu sayfanın size sunulmasında bir veri işleyen yer alır:

| Kim | Ne görür | Neden |
| --- | --- | --- |
| Cloudflare | IP adresiniz ve istek başlıkları, her web sunucusunun gördüğü gibi | Siteyi sunmak, toplu ziyaretçi sayıları |

## Ücretli kurulum ve destek

Araç ve bu web sitesi, kimlik bilgilerinizi veya aracı yanıtlarınızı asla görmez. [Drumandbytes OÜ](/tr/support/)'den teklif isterseniz veya kurulum yardımı için ödeme yaparsanız, bu ayrı bir ilişkidir ve kapsadığı verilerin veri sorumlusu Drumandbytes OÜ'dür (Estonya, ayrıntılar aşağıda).

Sizden topladıklarımız: adınız ve e-posta adresiniz, kurulumunuz hakkında bize söyledikleriniz (işletim sistemi, ülke, posta sağlayıcısı), seçtiğiniz zaman ve bir faturadaki ödeme bilgileri. Teklif verip işi yapabilmemiz için bunları vermeniz gerekir.

| Ne | Neden | Ne kadar süre |
| --- | --- | --- |
| Ad, e-posta adresi ve bize yazdıklarınız | Size yanıt vermek, teklif vermek ve işi yapmak | Talep veya iş açık olduğu sürece; müşteri olmazsanız silinir |
| Müşterilerle yazışmalar | Size destek olmak ve olası taleplerle ilgilenmek | İşten sonra üç yıla kadar, sonra silinir |
| Faturadaki ödeme bilgileri | Sizi faturalandırmak ve muhasebe yükümlülüklerimizi yerine getirmek | Yedi yıl, Estonya Muhasebe Kanunu'nun gerektirdiği şekilde |

Canlı kurulum oturumları kaydedilmez. Oturum sırasında ekranınızı görebiliriz; bu ekran profilinizi veya aracı yanıtlarını gösterebilir, ancak hiçbirini saklamayız. Posta kutusu parolanızı kendi bilgisayarınızda yazarsınız; biz onu asla almaz, not etmeyiz ve sonrasında makinenize hiçbir erişimimiz kalmaz.

Başka kimler işler: Bunu yürütmek için birkaç sağlayıcı kullanıyoruz ve onlar bizim talimatlarımızla hareket ediyor:

| Kim | Neyi işler | Neden |
| --- | --- | --- |
| Stripe | Ödeme bilgileriniz ve fatura | Ödeme almak, makbuzlar ve olası vergiler |
| E-posta sağlayıcımız | Bize gelen ve bizden giden mesajlarınız | Size yanıt vermek |

Bu sağlayıcılardan bazıları verileri AEA dışında işleyebilir. Öyle yaptıklarında, bir yeterlilik kararı veya standart sözleşme maddeleri gibi hukukun tanıdığı güvencelere dayanırlar. Bilgilerinizi satmayız veya pazarlama için kullanmayız ve hakkınızda otomatik kararlar vermeyiz.

Gerisini [ücretli kurulum koşulları](/support/terms/) kapsar.

## Hukuki dayanak

Herkese açık bir sitede toplu, çerezsiz analiz: meşru menfaat,
GDPR madde 6(1)(f). Projeyi kaç kişinin bulduğunu yaklaşık olarak bilmek
orantılıdır ve kimseyi tanımlayamaz.

Ücretli kurulum ve destek: bir sözleşmeden önce istediğiniz adımları atmak ve
sözleşmeyi yerine getirmek (madde 6(1)(b)) ve faturaları, yasa gerektirdiği için
saklamak (madde 6(1)(c)).

## Haklarınız

Bu web sitesinden size ilişkin hiçbir kişisel veri tutmayız; toplu sayımlar ve
yukarıdaki veri işleyenlerin kendi günlüklerinde tuttukları dışında hiçbir şey
saklanmaz. Dolayısıyla dışa aktarılacak veya silinecek size ait bir şey yoktur.

Bize yazdıysanız veya müşteri olduysanız, ne tuttuğumuzu sorabilir, düzeltilmesini
veya silinmesini isteyebilir, kullanımını kısıtlamamızı isteyebilir, verileri
kullanılabilir bir biçimde alabilir veya kullanmamıza itiraz edebilirsiniz. Silme,
yasa gereği saklamamız gereken faturaları kapsamaz. Rızanıza dayandığımız
yerlerde, rızanızı istediğiniz zaman geri çekebilirsiniz.
<privacy@drumandbytes.com> adresine yazın; bir ay içinde yanıt veririz.

Aracı kullanıyorsanız, veriler bilgisayarınızdadır ve sizin denetiminizdedir.
Veritabanını silin, gitsin.

## Sorumlu kim

Delistd, Drumandbytes OÜ (sicil kodu 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estonya tarafından yürütülmektedir. Yukarıdaki haklar dahil bu
sayfadaki her şey hakkında <privacy@drumandbytes.com> adresine yazın.

Her şeyi ayrıca herkese açık olarak bir
[GitHub issue](https://github.com/drumandbytes/delistd/issues/new) üzerinden de
gündeme getirebilirsiniz.

Bunu yanlış yaptığımızı düşünüyorsanız, Estonya Veri Koruma Müfettişliği'ne
(Andmekaitse Inspektsioon, <https://www.aki.ee>) veya AB ya da AEA'da başka bir
yerdeyseniz ulusal veri koruma makamınıza şikâyet edebilirsiniz; bkz. [Gizlilik makamları](/tr/authorities/).
