---
title: "Reklam veri aracılarından çıkma"
description: "Cihaz kimliklerinizi ve iletişim bilgilerinizi alıp satan reklam teknolojisi ve veri zenginleştirme aracılarının uzun kuyruğu ve iyi yazılmış tek bir e-postanın neden çoğunu kapsadığı."
---

[Aracı dizinindeki](/tr/brokers/) şirketlerin çoğu kişi arama siteleri değildir;
bunlar **reklam ve veri zenginleştirme aracılarıdır**: pazarlama profillerini
(ilgi alanları, satın alma niyeti, yaklaşık konum, hane özellikleri) satın alır,
zenginleştirir ve reklam verenlere ile diğer veri şirketlerine yeniden satarlar.

Nadiren şık bir “beni kaldır” sayfaları olur. Ancak aynı yasalar geçerlidir ve
aynı e-posta neredeyse hepsi için işe yarar.

## Yaklaşım

Her birine bir GDPR silme talebi (AB/AEA) veya bir CCPA silme talebi
(Kaliforniya) gönderin. Delistd bunu toplu olarak yapar: `delistd send`'in amacı
budur; ya da bunları `delistd draft` / `delistd send --manual` ile elle
gönderebilirsiniz.

Delistd'in kayıtlı çalışan bir e-postası olmayan bir aracı için, şirketin
web sitesinde bir gizlilik veya “gizlilik tercihleriniz” sayfası arayın; ABD
eyalet yasalarının kapsamındaki reklam teknolojisi şirketlerinin giderek daha
fazlasında böyle bir sayfa bulunuyor.

## Neler beklemeli

- Çoğu hiç yanıt vermez, ancak yine de harekete geçmek zorundadır.
- Bazıları sizi “tanımadıklarını” söyler, çünkü adınıza değil çerezlere veya
  cihaz kimliklerine göre çalışırlar. Takip tanımlayıcılarını taşımıyorsanız
  (örneğin üçüncü taraf çerezlerini engelliyorsanız) adınıza bağlı gerçekten
  hiçbir şey olmayabilir; ancak talep yine de onları kontrol etmeye zorlar.
- Birkaçı belirli bir formu kullanmanızı ister. Ona uyun.

## Cihaz ve reklam kimlikleri {#device-ids}

Bazı reklam şirketleri telefonunuzu, televizyonunuzu veya tarayıcınızı esas olarak bir kimlik numarasıyla tanır. Adınızı veya e-posta adresinizi sakladıklarını belirtmedikleri için Delistd onlara e-posta göndermez. İşlemi cihazın kendisinden, aşağıdaki sırayla yapmanız gerekir.

1. Verilerin silinmesi için önce aşağıdaki şirket bağlantısını ilgili cihazda veya tarayıcıda açın. Formu kimliği orada okur veya reklam kimliğinizi yazmanızı ister.
2. Ardından sonraki takibi durdurun. iPhone: Ayarlar → Gizlilik ve Güvenlik → İzleme, "Uygulamaların İzleme İstemesine İzin Ver" seçeneğini kapatın. Android: Ayarlar → Gizlilik → Reklamlar, reklam kimliğini silin.
3. Akıllı televizyonda reklam kişiselleştirmeyi ve izleme verilerini kapatın. Tarayıcıda üçüncü taraf çerezlerini engelleyin ve mevcut olanları temizleyin.

Kimliği veya çerezleri önce silerseniz şirket eski verileri artık bulamayabilir. Bazı şirketler silme değil, yalnızca vazgeçme seçeneği sunar.

### Şirketler

{{< device-id-vendors >}}
