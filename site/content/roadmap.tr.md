---
title: "Yol haritası"
description: "Delistd'in sırada üzerinde çalıştığı, değerlendirdiği ve yayımladığı şeyler. Tarihsiz başlıklar."
---

Bu, tarihsiz bir niyet listesidir ve hiçbiri söz değildir. Projenin önümüzdeki yaklaşık bir yıl içinde yapmayı ve yapmamayı düşündüklerini kapsar. Yayımlananlar [değişiklik günlüğünde](/changelog/) yer alır. Fikirler ve oylar [Discussions](https://github.com/drumandbytes/delistd/discussions) sayfasında memnuniyetle karşılanır.

## Sırada: 4.0 sürümü

Ana sürüm, çünkü aşağıdaki iki madde de [kararlılık sözleşmesinin](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md) parçası olacak.

**Aracı listesi bir veri sürümü olarak.** Bugün liste, ana daldan indirilen bir YAML dosyası. Plan:

- Aracı listesi, hesap silme kontrol listesi ve veri koruma makamları listesi tarihli, sürümlü, imzalı sürümler olarak yayımlanır. YAML, katkıda bulunanların düzenlediği kaynak olarak kalır; CI bundan kompakt bir paket üretir.
- Güncelleme “yeni sürümü indir” olur, neyin değiştiğine dair bir notla gelir ve artık yeni bir uygulama sürümü gerektirmez.
- Yeni bir liste çıktığını bildiren isteğe bağlı bir bildirim. Varsayılan olarak kapalıdır ve bir kez sorar. Açarsanız uygulama günde en fazla bir kez küçük bir dosya indirir ve [gizlilik sayfası](/tr/privacy/) bunu belirtir. Bildirim olmadan, güncelleme düğmesine basmadıkça hiçbir yere bağlanılmaz.

**MCP sunucusu deneysel olmaktan çıkıyor.** `delistd mcp`, bir testle kilitlendiğinde ve bir sürüm boyunca dayandığında kararlı olur: bir yüzey testi ve bir şema taşınabilirlik testi araç adlarını, argümanları ve şemaları sabitler, bir CI işi de onu ikinci bir istemciyle denetler. O zamana kadar sözleşmenin dışında kalır.

## Planlanmayanlar

- **Barındırılan bir sürüm.** Hesap, eşitleme ya da telemetri yoktur ve proje verilerinizi hiçbir zaman almaz. Bilgilerinizi tutan bir hizmet bunu bozardı, bu yüzden Delistd kendinizin çalıştırdığı bir şey olarak kalır.
- **Kendiliğinden projeye bağlanan her şey.** Yol haritasındaki tek isteğe bağlı dışa dönük denetim, yukarıdaki aracı listesi bildirimidir ve varsayılan olarak kapalıdır.

## Değerlendirilenler

- **Bir tasarım sistemi.** Belgelenmiş bir bileşen ve token seti, her birini her durumda gösteren bir stil kılavuzu sayfası ve CI'da bir erişilebilirlik denetimi. Arayüzde parçalar zaten var; bu, onları yazıya döker ve tutarlı tutar.
- **Arayüz tercihleri.** Arayüzün nasıl göründüğü ve davrandığı konusunda daha fazla seçenek. Hangileri olacağı henüz belli değil; Discussions'ta bize yazın.
- **Mac App Store, iPhone ve iPad.** Araştırılıyor. Web arayüzünün etrafında korumalı alanda çalışan bir Mac uygulaması tarayıcı otomasyonunu ve zamanlanmış çalıştırmaları kısıtlayabilir. iPhone ve iPad daha zor: iOS, bir uygulamanın Delistd'in gelen kutunuzu izlediği gibi arka planda çalışmasına izin vermez, bu yüzden bu bir taşıma değil, farklı bir uygulama olurdu. Şimdilik bu bir araştırma. Mağaza dışındaki imzalı ve noter onaylı (notarized) indirmeler önce gelir; mağazanın kendisi araştırma olarak kalır.

## Yakın zamanda yayımlananlar

- Birleşik Krallık ve Hong Kong için mektuplar; böylece yerel veri koruma yasası olan 19 ülkenin her biri kendi yasası için bir mektup alır (3.7).
- Bir aracı süre sonuna kadar yanıt vermediğinde gönderilen takip mektubu, buna bir Türkçe KVKK sürümü de dahil, ve yalnızca adınızı, e-postanızı ve ülkenizi gönderme seçeneği.
- Başka bir alan adından ya da aracının kendi alt alan adından gelen yanıtlar doğru talebe eşlenir. Hiçbirine uymayan yanıtlar listelenir; böylece birini elle bir aracıya bağlayabilirsiniz, uygulamada ve MCP üzerinden.
- Daha fazla Birleşik Krallık aracısı, üç yeni makam daha (Endonezya, Tayvan, Hong Kong) ve Türkiye ile Japonya'nın başvuru kuralları gibi şikâyet uyarıları, kendi dilinizde.
- CI'da siteyi ve uygulamayı 35 dilin hepsinde yükleyen ve metin kesilirse ya da taşarsa başarısız olan bir yerleşim denetimi.
- Mobil reklam kimliği isteyen yanıtlar işaretlenir ve kimseye göndermeden yanıtlayabilirsiniz (3.5).
- Hesap silme kontrol listesi, her hizmetin kendi silme sayfasına bir bağlantıyla.
- Kurgusal verilerle [etkileşimli bir demo](/try/tr/), 35 dilde.
