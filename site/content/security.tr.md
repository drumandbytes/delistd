---
title: "Güvenlik ve gizlilik modeli"
description: "Delistd'in neleri sakladığı, bilgisayarınızdan nelerin çıktığı, e-posta parolalarının nasıl korunduğu ve aracı yanıtlarına, bağlantılara ve liste güncellemelerine uygulanan kontroller."
---

Bu çeviri kolaylık içindir; geçerli olan İngilizce sürümdür.

Delistd kendi bilgisayarınızda çalışır. Bu sayfa neyi sakladığını, neyi gönderdiğini ve güvenemeyeceği girdilere nasıl davrandığını anlatır. Anlatılan kontroller kodun içindedir.

## Bilgisayarınızdan neler çıkar

- Silme talepleri e-posta hesabınızdan aracılara gider. Delistd yanıtları kendi posta kutunuza oturum açarak okur. Kopyaları açarsanız (varsayılan olarak kapalı), her e-posta kendi adresinize de gönderilir.
- Kaldırma formları ve onay bağlantıları aracının kendi web sitesinde açılır.
- Güncelleme istediğinizde GitHub herkese açık aracı listesi için bir istek alır. Hiçbir bilginiz gönderilmez. Yeni liste bildirimini açarsanız (varsayılan olarak kapalıdır) Delistd ayrıca günde bir kez sorar. Delistd'e bağlı bir yapay zekâ asistanı da sorabilir.
- Outlook.com hesapları doğrudan Microsoft ile oturum açar.
- Delistd projesine hiçbir şey gönderilmez. Hesap, eşitleme veya telemetri yoktur.

## Neler saklanır

Profiliniz, ayarlarınız ve geçmişiniz `~/.delistd` altındaki dosyalardır. Yapılandırma dosyasını yalnızca siz okuyabilirsiniz. E-posta parolaları makinenize ve kullanıcınıza bağlı bir anahtarla şifrelenir, bu nedenle kopyalanan bir dosya başka yerde çalışmaz. Bir parola ifadesi ekleyebilirsiniz; bundan sonra parolalar o olmadan çözülemez ve unutursanız kurtarma yoktur. Hesap silme kontrol listesindeki işaretlemeleriniz geçmiş veritabanında tutulur, yapılandırma dosyasında asla.

## Web arayüzü

Yalnızca localhost'u dinler ve oturum açma yoktur. Başka ana makine adlarına yönelik istekleri ve başka web siteleri tarafından başlatılan istekleri reddeder. Bir kapsayıcıda çalıştırıyorsanız bağlantı noktasını yalnızca `127.0.0.1` üzerinde yayımlayın.

## Yanıtlara güvenilmez

- “Tamamlandı” veya “hakkınızda veri tutmuyoruz” anlamına gelen bir yanıt, bir talebin durumunu yalnızca alıcı posta sunucusu göndericiyi doğruladığında (başarılı bir DMARC veya DKIM sonucu) ya da yanıt sizin gönderdiğiniz iletiyi alıntıladığında değiştirir. Aksi halde okumanız için saklanır ve inceleme için işaretlenir.
- Böyle bir kanıtı olmayan bir geri dönme bildirimi, bir aracının adresini otomatik olarak kaldırmak için asla kullanılmaz.
- Tek bir posta kutusunda birden fazla profil varsa yanıt, iletisini alıntıladığı profilin altına kaydedilir.
- Onay bağlantıları yalnızca `https` kullanıyorsa, gönderen aracının kendi alan adına işaret ediyorsa ve her yönlendirmede orada kalıyorsa açılır. Formlar yalnızca aracının kendi `https` sayfalarında doldurulur.

## Aracı listesi

Güncellemeler imzalıdır. Delistd kendi anahtarıyla imzalanmamış listeleri reddeder ve bu denetim kapatılamaz. Liste, verilerinizin nereye e-postalanacağına karar verir. Bir güncelleme herhangi bir şeyin yerine geçmeden önce doğrulanır ve Delistd, mevcut aracıların %20'sinden fazlasının e-posta adresini, kaldırma bağlantısını veya web sitesini değiştirdiği (veya eklendiği ya da kaldırıldığı) bir güncellemeyi, siz `--force` vermedikçe reddeder. Delistd'i yükselttikten sonra, yeni sürüme gömülü liste, siz yeniden güncelleyene kadar daha eski bir indirmeye göre önceliklidir.

## Gönderim sınırları

Günlük sınır (varsayılan 450) tüm posta kutusu için sayılır: aynı hesaptan gönderen profiller onu paylaşır, hesap silme e-postaları da öyle. Delistd art arda üç kimlik doğrulama hatasından sonra durur.

Tüm ayrıntılar [güvenlik belgelerinde](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) yer alır. Bir sorunu bildirmek için bir [GitHub issue](https://github.com/drumandbytes/delistd/issues) açın veya {{< param supportEmail >}} adresine yazın.

## Güvenlik açığı bildirme

Bir güvenlik açığı için herkese açık issue açmayın. GitHub'ın [özel güvenlik açığı bildirimini](https://github.com/drumandbytes/delistd/security/advisories/new) kullanın veya contact@drumandbytes.com adresine yazın. 5 iş günü içinde alındı bildirimi, 10 iş günü içinde ilk değerlendirmeyi alırsınız. Düzeltmeler sürüm notlarında belirtilir. Tam politika [Drumandbytes güvenlik politikasında](https://github.com/drumandbytes/.github/blob/main/SECURITY.md) yer alır. Asla parola veya belirteç eklemeyin.
