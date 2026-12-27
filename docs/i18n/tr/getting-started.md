<!-- description: İlk kez kullananlar için adım adım kurulum: Delistd'i indirin, bir Gmail uygulama parolası oluşturun, kurulum sihirbazını çalıştırın ve ilk silme taleplerinizi gönderin. -->

# Adım adım başlangıç

Bu kılavuz, hiç komut satırı veya kendi sunucusunda barındırılan bir araç kullanmamış kişiler içindir. Yaklaşık 15 dakika sürer. Takılırsanız [Sorun giderme](#sorun-giderme) bölümüne geçin.

Delistd kendi bilgisayarınızda çalışır ve bize ait bir sunucusu yoktur. Verilerinizin nereye gittiği:

- **E-posta sağlayıcınız** (Gmail vb.): Delistd'in gönderdiği e-postaları alır ve uygulama parolanızı kullanarak yanıtları okumasına izin verir.
- **Veri aracıları**: adınızı ve girdiğiniz diğer bilgileri içeren silme taleplerinizi alır. Aracın amacı budur. Kaldırma formları ve onay bağlantıları da aracıların web sitelerini açar. Yazdığınız her aracı bunları alır; hakkınızda hiçbir verisi olmadığı anlaşılanlar da dâhil.
- **GitHub**: yalnızca “Aracı listesini güncelleyin”e tıkladığınızda (veya `delistd update-brokers` çalıştırdığınızda); Delistd o zaman herkese açık bir dosya indirir. Bilgilerinizden hiçbiri gönderilmez.
- **Yapay zekâ ajanınız**: yalnızca deneysel [MCP özelliğini](mcp.md) açarsanız.

Delistd projesine hiçbir şey gitmez; izleme veya telemetri yoktur.

## Başlamadan önce

Şunlara ihtiyacınız var:

- macOS, Windows veya Linux çalıştıran bir bilgisayar. Delistd bir telefon uygulaması değildir.
- Gönderim için kullanmak istediğiniz bir e-posta adresi (Gmail, iCloud, Fastmail ve diğerleri çalışır). Delistd her silme talebini bu adresten gönderir; böylece aracıların yanıtları gelen kutunuza düşer.
- Adınız ve aracıların sizi güvenilir biçimde bulmasını istiyorsanız posta adresiniz.

Kod yazmayı bilmeniz **gerekmez**.

## Adım 1: E-postaların nasıl gönderileceğine karar verin

Delistd e-postaları sizin yerinize gönderebilir ya da kendiniz göndermeniz için size sunabilir. Şimdi birini seçin, çünkü daha sonra neyi gireceğinizi bu belirler.

| | Delistd gönderir | Kendiniz gönderirsiniz |
|---|---|---|
| Kurulum | Bir ek adım: bir uygulama parolası oluşturmak (aşağıda) | Kurulacak bir şey yok |
| Delistd'e verilen parola | Bir uygulama parolası, gerçek parolanız değil | Yok |
| Aracı başına çaba | Gönderim için hiç; bazı yanıtlar sizin işlem yapmanızı gerektirir | Her e-postayı elle açın, gözden geçirin ve gönderin |
| Kimlere uygun | Çoğu kişiye | Hiçbir araca e-posta erişimi vermek istemeyenlere |

“Kendiniz gönderirsiniz”i seçerseniz, [Adım 5](#adım-5-kurulum-sihirbazını-çalıştırın)'e geçin ve e-posta sayfasında **Atlayın** seçeneğini seçin. Bunun nasıl çalıştığı için bkz. [Elle gönderme](#elle-gönderme).

## Adım 2: Bir uygulama parolası alın (Gmail)

Birçok kişi şunu sorar: “Google parolamı girmem gerekiyor mu?” Hayır. Delistd bir **uygulama parolası** ister; bu, Google'ın tek bir uygulama için oluşturduğu, ayrı ve 16 karakterlik bir paroladır (Google'ın Türkçe arayüzünde “Uygulama şifresi”). Yalnızca posta gönderip okuyabilir, istediğiniz zaman silebilirsiniz ve gerçek Google parolanız gizli kalır.

Delistd “Google ile oturum aç”ı (OAuth) kullanmaz. Google bunun için bir uygulama incelemesi ister; kendi sunucusunda barındırılan, açık kaynaklı bir aracın bunu makul biçimde geçmesi mümkün değildir. Uygulama parolası desteklenen alternatiftir.

1. [myaccount.google.com/security](https://myaccount.google.com/security) adresine gidin ve oturum açın.
2. **2 Adımlı Doğrulama**'yı bulun. **Kapalı** yazıyorsa, açın ve yönergeleri izleyin (bir telefon numarası veya kimlik doğrulayıcı uygulaması yeterlidir). Bu olmadan uygulama parolaları kullanılamaz.
3. [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords) adresini açın. Sayfa ayarın “hesabınız için kullanılamadığını” söylüyorsa [Sorun giderme](#sorun-giderme) bölümüne bakın.
4. `Delistd` gibi bir ad yazın ve **Oluştur**'a tıklayın.
5. Google, sarı bir kutuda `abcd efgh ijkl mnop` gibi 16 karakterlik bir parola gösterir. Hemen kopyalayın. Google bunu bir daha göstermez. Delistd'e yapıştırırken boşlukların önemi yoktur.

Adım 5'e kadar o pencereyi açık tutun veya parolayı geçici bir yere yapıştırın.

Başka bir sağlayıcı mı kullanıyorsunuz? [Sağlayıcı tablosu](email-providers.md) her birinin neye ihtiyaç duyduğunu listeler (iCloud ve Fastmail de uygulama parolası kullanır; Proton Mail için Bridge uygulaması gerekir).

## Adım 3: Delistd'i indirin

Bilgisayarınıza uyan satırı seçin.

**Homebrew'lu macOS veya Linux** (Terminal uygulamasını açın ve şu iki satırı yapıştırın):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows veya Homebrew'suz macOS/Linux:**

1. [Sürümler sayfasını](https://github.com/drumandbytes/delistd/releases/latest) açın.
2. **Assets** altında, sisteminize uygun dosyayı indirin:
   - Windows: `_windows_amd64.exe` ile biten dosya (örneğin `delistd_<version>_windows_amd64.exe`)
   - Apple çipli Mac (M1 veya daha yeni): `_darwin_arm64.tar.gz`
   - Intel çipli Mac: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (ARM'de `_arm64`)
3. Dosyayı İndirilenler klasörü gibi kolay bulunur bir yere koyun. Mac veya Linux'ta `.tar.gz` dosyasını açmak için çift tıklayın.

Hangi Mac'e sahip olduğunuzdan emin değil misiniz? Apple menüsü > **Bu Mac Hakkında**: “Çip: Apple M…” Apple çipi, “İşlemci: Intel” Intel demektir.

Dosya kod imzalı olmadığından Windows ilk seferde mavi bir “Windows bilgisayarınızı korudu” ekranı gösterebilir. **Daha fazla bilgi**'ye, ardından **Yine de çalıştır**'a tıklayın. Mac'te uygulamanın açılamadığı yazarsa [Sorun giderme](#sorun-giderme) bölümüne bakın.

## Adım 4: Delistd'i başlatın

**Windows:** indirdiğiniz `.exe` dosyasına çift tıklayın. Siyah bir pencere açılır ve tarayıcınız Delistd'i açar. Siyah pencereyi açık bırakın: kapatmak Delistd'i durdurur.

**macOS (indirilen dosya):** açılmış `delistd` dosyasına çift tıklayın. Terminal açılır ve tarayıcınız Delistd'i açar. macOS reddederse [Sorun giderme](#sorun-giderme) bölümüne bakın.

**Homebrew'lu macOS veya Linux:** **Terminal** uygulamasını açın (Cmd+Boşluk'a basın, `Terminal` yazın, Enter'a basın), `delistd` yazın ve Enter'a basın.

**Linux (indirilen dosya):** dosyanın bulunduğu klasörde bir terminal açın ve `./delistd` komutunu çalıştırın.

Tarayıcınız kendiliğinden açılmazsa **<http://localhost:8080>** adresini açın. Bu adres yalnızca kendi bilgisayarınızda çalışır. Farklı bir bağlantı noktası kullanmak için bunun yerine `delistd serve -p 3000` komutunu çalıştırın.

## Adım 5: Kurulum sihirbazını çalıştırın

Sayfa sizi üç ekranda yönlendirir.

**1. Hoş Geldiniz.** **Başlayın**'a tıklayın. Başka bir dili tercih ederseniz sayfa altbilgisindeki dil seçici tüm arayüzü değiştirir (35 dil, bkz. [languages.md](languages.md)); seçiminiz tarayıcınızda hatırlanır.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-tr-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-tr-light.webp" alt="Bilgileriniz ekranı" width="420">
</picture>

**2. Bilgileriniz.** Adınızı, e-posta adresinizi ve mümkünse adresinizi ve ülkenizi girin. Aracılar talepleri kayıtlarla bunlar sayesinde eşleştirir; ne kadar doğru olurlarsa o kadar çok kayıt bulunur. Bunlar bilgisayarınızda kalır. İsteğe bağlı alanlar (telefon, doğum tarihi, eski adlar) yardımcı olur ancak zorunlu değildir. Yazdığınız her şirket doldurduğunuz alanları alır; bu yüzden isteğe bağlı alanlar bir tercih meselesidir.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-tr-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-tr-light.webp" alt="Gmail seçiliyken “E-postanızı bağlayın” ekranı" width="420">
</picture>

**3. E-postanızı bağlayın.**

- **E-posta sağlayıcısı:** **Gmail**'i (veya sizinkini) seçin. Sunucu ayarları otomatik dolar. **Sunucu ayarları** açılır menüsünü yok sayın.
- **E-posta adresi:** Gmail adresiniz.
- **Uygulama parolası:** Adım 2'deki 16 karakterlik kodu yapıştırın.
- **Devam**'a tıklayın.

Bunun yerine elle göndermek için, Devam düğmesinin altındaki **Atlayın - e-postaları kendim göndereceğim**'e tıklayın ve alanları boş bırakın.

Delistd ardından kendinize bir **test e-postası** göndermeyi önerir. Tıklayın, gelen kutunuzu (ve spam klasörünüzü) kontrol edin ve devam edin. Test başarısız olursa [Sorun giderme](#sorun-giderme) bölümüne bakın.

## Adım 6: İlk taleplerinizi gönderin

1. Üst menüden **Aracılar**'ı açın. **İlk gönderiminizden önce** bölümünü okuyun: kaç şirkete e-posta gideceğini ve her mektupta hangi bilgilerinizin yer aldığını gösterir. Delistd bunlardan hangisinin verilerinizi tuttuğunu bilmez: birçoğu hiçbir şeyi olmadığını yanıtlar ve gönderilen bir e-posta geri alınamaz.
2. Taleplerinizin kimlere gideceğini seçin, isterseniz “Yalnızca kayıtlarımı bulmak için gereken bilgileri gönderin” kutusunu işaretleyin ve **Kaydet ve gönderime izin ver** düğmesine basın. Önce bakmak için **Gelişmiş gönderim filtreleri** bölümünü açıp **Tümüne Gönder işlemini önizleyin** düğmesine basın.
3. **Tümüne Gönderin**'e tıklayın. Önce şu anda kaç şirkete e-posta gönderileceğini onaylamanız istenir. Delistd günde en fazla 450 e-posta gönderir (Gmail'in sınırının hemen altında) ve her aracıya ulaşılana kadar bir sonraki çalıştırmada devam eder.
4. Birkaç gün kendi haline bırakın. **Gösterge Paneli**, kimin yanıt verdiğini ve nelerin sizden işlem beklediğini gösterir.

Tümüne Gönderin, e-postayla talep kabul eden aracılara e-posta gönderir (listedeki 1.400'den fazla aracının 1.000'den fazlası). Geri kalanlar yalnızca kendi sitelerindeki bir kaldırma formunu kabul eder; **Aracılar** sayfası onları işaretler ve formun bağlantısını verir, bunları kendiniz tamamlarsınız.

Bazı aracılar tıklanacak bir bağlantı veya doldurulacak bir formla yanıt verir. Delistd bunları **Hat** sayfasında listeler; böylece nelerin sizden işlem beklediğini görebilirsiniz. [Aracı yanıtları](broker-replies.md) her yanıt türünün ne anlama geldiğini açıklar.

Mektubu ülkeniz belirler. AB ve AEA profilleri GDPR mektubunu gönderir; çevirisi varsa aracının dilinde. Yerel hukuk mektubu bulunan 20 ülke (Birleşik Krallık, Brezilya ve Meksika'dan Türkiye, Suudi Arabistan ve Singapur'a kadar) kendi yasaları için yazılmış bir mektup alır (UK GDPR mektubu İngilizcedir); Colorado sakinleri **Ayarlar** altından Colorado Privacy Act mektubunu seçebilir. Liste için bkz. [templates.md](templates.md).

Aracılar zamanla kişileri yeniden listeler; bu yüzden birkaç haftada bir tekrarlayın. Delistd'in bunu otomatik yapmasını istiyorsanız **Ayarlar → Otomasyon**'u açın ve zamanlamayı kurun.

## Elle gönderme

Atlayın seçeneği seçiliyken Delistd hiçbir şey göndermez. **Aracılar** sayfasında her aracının, gönderime hazır iletiyi **Posta uygulamasında açın** düğmesiyle gösteren bir **E-posta** bağlantısı vardır. Normal posta uygulamanızdan gönderin, ardından Delistd'in izlemesi için **Gönderildi olarak işaretleyin**'e basın. 1.400'den fazla aracı için daha yavaştır; bu yüzden birçok kişi bunu önemli birkaçı için kullanır ve gerisini Delistd'e bırakır.

## Sorun giderme

**“Uygulama şifreleri” (uygulama parolaları) sayfası kullanılamadığını söylüyor.** Google, 2 Adımlı Doğrulama kapalıyken, Gelişmiş Koruma'daki hesaplarda ve yöneticinin kapattığı birçok iş veya okul (Google Workspace) hesabında bunu gizler. Çözüm: 2 Adımlı Doğrulama'yı açın, ya da kişisel bir Gmail adresi kullanın, ya da Atlayın seçeneğini kullanıp elle gönderin.

**Test e-postası “authentication failed” veya “username and password not accepted” ile başarısız oluyor.** Uygulama parolası yanlış yazılmış ya da iptal edilmiş. Adım 2'de yeni bir tane oluşturun ve **Ayarlar** altına yeniden yapıştırın. Google parolanızı değil, uygulama parolasını kullanın.

**Gönderim, gönderim sınırına ulaşıldığını söyleyerek duruyor.** E-posta sağlayıcınız sizi şimdilik sınırladı (günlük bir sınır ya da art arda çok fazla oturum açma denemesi). Ayarlar sorunsuz: uygulama parolasını yeniden oluşturmayın. Sınırlar genellikle 24 saat içinde sıfırlanır ve Delistd bir sonraki çalıştırıldığında kaldığı yerden devam eder. Sürekli oluyorsa `daily_send_limit` değerini sağlayıcınızın sınırının altına indirin.

**Test e-postası hiç gelmiyor.** Spam'i kontrol edin. Ardından Gmail **Gönderilmiş** klasörünüze bakın: orada ise gönderim çalışmıştır.

**macOS: “can't be opened because Apple cannot check it for malicious software”.** Dosya imzasızdır. Ya sağ tıklayıp **Aç**'ı, ardından yine **Aç**'ı seçin, ya da dosyanın bulunduğu klasörden Terminal'de bunu bir kez çalıştırın:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` yüklenmiyor.** Adım 4'teki siyah veya Terminal penceresinin hâlâ açık olduğundan emin olun. Başka bir program 8080 numaralı bağlantı noktasını kullanıyorsa `delistd serve -p 3000` komutunu çalıştırın ve `http://localhost:3000` adresini ziyaret edin.

**Pencereyi kapattım ve Delistd durdu.** Adım 4'teki gibi yeniden başlatın. Ayarlarınız ve geçmişiniz kaydedilmiştir ve geri gelir.

**Açık bir pencere bırakmak istemiyorum.** Bilgisayarınızın Delistd'i arka planda bir zamanlamayla çalıştırması için **Ayarlar → Otomasyon**'u kullanın.

Hâlâ takıldınız mı? [Bir issue açın](https://github.com/drumandbytes/delistd/issues/new) ve hangi adımın başarısız olduğunu ve ekranın ne gösterdiğini yazın. Uygulama parolanızı asla bir issue'ya yapıştırmayın.

## Sırada ne var

- **Hesaplar** sekmesi, silme e-postası kabul etmeyen sosyal medya, alışveriş, flört ve diğer hizmetlerde hesabınızı nerede sileceğinizi listeler: [account-checklist.md](account-checklist.md)
- [security.md](security.md): verilerinizin ve parolalarınızın nerede tutulduğu, Delistd'in bunlarla neyi yapıp neyi yapmayacağı

- [broker-replies.md](broker-replies.md): her yanıt türüyle ne yapılacağı
- [multi-profile.md](multi-profile.md): bir eş veya akraba için de gönderim yapma
- [commands.md](commands.md): daha fazla denetim istediğinizde komut ve ayar başvurusunun tamamı
