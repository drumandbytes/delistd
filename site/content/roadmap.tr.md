---
title: "Yol haritası"
description: "Delistd'in sırada üzerinde çalıştığı, değerlendirdiği ve yayımladığı şeyler. Tarihsiz başlıklar."
---

Bu, tarihsiz bir niyet listesidir ve hiçbiri söz değildir. Projenin önümüzdeki yaklaşık bir yıl içinde yapmayı ve yapmamayı düşündüklerini kapsar. Yayımlananlar [değişiklik günlüğünde](/changelog/) yer alır. Fikirler ve oylar [Discussions](https://github.com/drumandbytes/delistd/discussions) sayfasında memnuniyetle karşılanır.

## Sırada: 4.0 sürümü

Ana sürüm, çünkü aşağıdaki iki madde de [kararlılık sözleşmesinin](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md) parçası olacak.

**Komisyoncu listesi bir veri sürümü olarak.** Bugün liste, ana daldan indirilen bir YAML dosyası. Plan:

- Komisyoncu listesi, hesap silme kontrol listesi ve veri koruma otoriteleri listesi tarihli, sürümlü, imzalı sürümler olarak yayımlanır. YAML, katkıda bulunanların düzenlediği kaynak olarak kalır; CI bundan kompakt bir paket üretir.
- Güncelleme “yeni sürümü indir” olur, neyin değiştiğine dair bir notla gelir ve artık yeni bir uygulama sürümü gerektirmez.
- Yeni bir liste çıktığını bildiren isteğe bağlı bir bildirim. Varsayılan olarak kapalıdır ve bir kez sorar. Açarsanız uygulama günde en fazla bir kez küçük bir dosya indirir ve [gizlilik sayfası](/tr/privacy/) bunu belirtir. Bildirim olmadan, güncelleme düğmesine basmadıkça hiçbir yere bağlanılmaz.

**MCP sunucusu deneysel olmaktan çıkıyor.** `delistd mcp`, araç adları ve argümanları birkaç küçük sürüm boyunca değişmeden kaldığında kararlı olur. O zamana kadar sözleşmenin dışında kalır.

## Planlanmayanlar

- **Barındırılan bir sürüm.** Hesap, eşitleme ya da telemetri yoktur ve proje verilerinizi hiçbir zaman almaz. Bilgilerinizi tutan bir hizmet bunu bozardı, bu yüzden Delistd kendinizin çalıştırdığı bir şey olarak kalır.
- **Kendiliğinden projeye bağlanan her şey.** Yol haritasındaki tek isteğe bağlı dışa dönük denetim, yukarıdaki komisyoncu listesi bildirimidir ve varsayılan olarak kapalıdır.

## Değerlendirilenler

- **Bir tasarım sistemi.** Belgelenmiş bir bileşen ve token seti, her birini her durumda gösteren bir stil kılavuzu sayfası ve CI'da bir erişilebilirlik denetimi. Arayüzde parçalar zaten var; bu, onları yazıya döker ve tutarlı tutar.
- **Arayüz tercihleri.** Arayüzün nasıl göründüğü ve davrandığı konusunda daha fazla seçenek. Hangileri olduğu açık; Discussions'ta bize söyleyin.
- **Mac App Store, iPhone ve iPad.** Araştırılıyor. Web arayüzünün etrafında korumalı alanda çalışan bir Mac uygulaması tarayıcı otomasyonunu ve zamanlanmış çalıştırmaları kısıtlayabilir. iPhone ve iPad daha zor: iOS, bir uygulamanın Delistd'in gelen kutunuzu izlediği gibi arka planda çalışmasına izin vermez, bu yüzden bu bir taşıma değil, farklı bir uygulama olurdu. Şimdilik bu bir araştırma.

## Yakın zamanda yayımlananlar

- Mobil reklam kimliği isteyen yanıtlar işaretlenir ve kimseye göndermeden yanıtlayabilirsiniz (3.5).
- Hesap silme kontrol listesi, her hizmetin kendi silme sayfasına bir bağlantıyla.
- Kurgusal verilerle [etkileşimli bir demo](/try/tr/), 35 dilde.
