<!-- description: Tek bir Delistd kurulumundan birden fazla kişi için silme taleplerini gönderin ve izleyin; her profilin geçmişi tamamen ayrı tutulur. -->

# Birden fazla profil

Bir kurulum, aynı yapılandırmadan, aracı listesinden ve gelen kutusundan birden fazla kimlik (bir eş, bir aile üyesi) için silme taleplerini gönderebilir ve izleyebilir; her profilin geçmişi, hat durumu ve gönderim işleri ayrı tutulur. Çoğu kurulum yalnızca `delistd init`'in oluşturduğu profile ihtiyaç duyar; aşağıdakilerin hepsi `delistd profile add` komutunu çalıştırdığınızda önem kazanır.

Tek profilli bir kurulum için değişiklik gerekmez. `config.Load`, eski bir üst düzey `profile:` bloğunu (0.11 öncesi) `id: default` olarak `profiles:` içine taşır ve özgün dosyayı `config.yaml.1x.bak` olarak saklar. Geçmişte `removal_requests`, `broker_responses` ve `pending_tasks` tablolarına `profile_id TEXT NOT NULL DEFAULT 'default'` sütunu eklendi; bu, eski her satırı doldurur; `TestMigrationBackfillsExistingRowsToDefaultProfile` bunu denetler.

## Yapılandırma

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` çözümlenmiş listedir (kurulumdan önce boş bir `default`); `PrimaryProfile()`, `default` kaydıdır, yoksa ilkidir ve `init`'in düzenlediği şeydir.
- `GetProfile(id)` birini çözümler: tek profille boş bir `id` o profildir, birkaç profille boş bir `id` kimlikleri listeleyen bir hatadır (`--profile`'ın “belirsizse zorunlu” olmasının nedeni budur) ve boş olmayan bir `id` büyük/küçük harf duyarsız eşleşir veya hata verir.
- `Validate()` her profili denetler (büyük/küçük harf duyarsız benzersiz kimlikler, zorunlu ad ve e-posta).

Kod `internal/config/profiles.go` ve `mail.go` içinde yer alır.

### Profil başına e-posta hesapları

Varsayılan olarak her profil, üst düzey `email:` (SMTP) ve `inbox:` (IMAP) bloklarını paylaşır. Bir profil bunun yerine kendi `mail:` bloğunu ayarlayabilir; böylece her kişinin talepleri tek bir adreste birikmez, bu da aracı başına gönderim sınırlarını düşürür ve yanıtların kime ait olduğunu belirlemeyi kolaylaştırır ([#75](https://github.com/drumandbytes/delistd/issues/75)):

```yaml
profiles:
  - id: spouse
    first_name: ...
    mail:
      email:               # replaces the shared email: block for this profile's sends
        from: spouse@example.org
        smtp: { host: smtp.fastmail.com, port: 465, username: spouse@example.org, password: app-password }
      inbox:               # replaces the shared inbox: block for this profile's replies
        enabled: true
        provider: fastmail # a preset id fills server and port, or set them directly
        email: spouse@example.org
        password: app-password
```

Alanlardan biri isteğe bağlıdır: bir profil kendi hesabından gönderip yine de varsayılan gelen kutusunu paylaşabilir ya da tersi. Yalnızca gönderim yapan sağlayıcılar (Amazon SES) yalnızca `email` alır; bu yüzden yanıtları paylaşılan gelen kutusuna döner.

`EmailForProfile(p)` ve `InboxForProfile(p)` etkin hesabı döndürür (geçersiz kılma, yoksa paylaşılan blok); her gönderim yolu `EmailForProfile` üzerinden geçer. `ConfiguredInboxes()`, profiller arasında etkin her ayrı gelen kutusunu adrese göre tekilleştirerek listeler: `delistd monitor` her birini tarar (eşzamanlı olarak yalnızca `--watch` altında; her gelen kutusu 5 dakikalık bir tarama zaman aşımıyla sınırlıdır), web arayüzünün tarama, yeniden tarama ve yeniden sınıflandırma işlemleri ise yalnızca etkin profilin gelen kutusunu kapsar; bu yüzden hepsi için `monitor` çalıştırın. `delistd profile add|edit` ve web profil formları (`partials/mail-account.html`, `mailform.go`) geçersiz kılmayı kurulumdakiyle aynı ön ayarlarla ayarlar.

## Geçmiş kapsamlandırması

Hemen her `history.Store` yöntemi bir `profileID` alır ve buna göre süzer. Biri bilerek geneldir, `GetAllBrokerResponses`, çünkü paylaşılan tek gelen kutusu üzerinde işlem yapar.

**Paylaşılan gelen kutusu.** Birkaç profilin paylaştığı bir posta kutusu hepsinin yanıtlarını birlikte taşır; bu yüzden bir yanıt, taramayı yapan oturumda etkin olan profile değil, o aracıya gerçekten e-posta gönderen profile atfedilir. `Store.ResolveProfileForReply(brokerID, refs)` önce, yanıtın alıntıladığı `Message-ID` değerini taşıyan `removal_requests` satırını arar (`In-Reply-To`, sonra `References`, büyük/küçük harfe duyarsız, açılı parantezler yok sayılır). Yalnızca hiçbiri eşleşmezse, o aracıya tüm profiller arasındaki en son talep olan `ResolveProfileForBroker`'a döner (sonra `default`). `inbox.RecordReply`, sınıflandırılmış yanıtı saklamadan önce her e-posta için bunu çağırır. Aynı aracıya yazan iki profil bu yüzden, yanıt kendi iletilerini alıntıladığında her biri kendi yanıtını alır.

**Paylaşılan günlük sınır.** Sağlayıcının gönderim sınırı hesaba aittir; bu yüzden `options.daily_send_limit` posta kutusu başına sayılır: `Config.MailboxProfileIDs` aynı SMTP ana makinesi ve kullanıcı adı üzerinden gönderen her profili listeler (büyük/küçük harfe duyarsız) ve `send` hepsinin son 24 saatteki gönderimlerini sayar. Kendi `mail.email` hesabı olan bir profil yalnızca kendini sayar. Hesap silme e-postaları aynı toplama dahildir. Bir hesabı paylaşan profiller bu yüzden herkese ayrı değil, tek bir sınırı paylaşır.

## CLI

Genel `--profile <id>` bayrağı `resolveProfile(cfg)` üzerinden geçer ve `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` ve `mark-sent` için geçerlidir. `profile list|add|edit|remove` kayıtları yönetir. Mevcut bir yapılandırmada `init`'i yeniden çalıştırmak, `profile add` ile eklenen profilleri korur ve az önce yeniden girdiğiniz alanlarla bir `default` kaydını senkronize tutar.

## Web arayüzü

- Etkin profil, yalnızca kurulum sihirbazı için var olan `SessionStore` değil, düz bir çerez olan `delistd_profile`dir. `Server.activeProfile(r)` bunu yapılandırılmış profillere karşı doğrular ve ilkine döner.
- `POST /api/profile` (`handleAPISwitchProfile`), `profile_id` değerini doğrular, çerezi ayarlar ve aynı kökenli bir `redirect` değerine yönlendirir.
- Her sayfanın şablon verisi `Profiles`, `ActiveProfile` ve `CurrentPath` taşır; böylece gezinme çubuğu, her işleyicinin bağlaması gerekmeden profil değiştiriciyi (kendiliğinden gönderilen bir `<select>`, yalnızca birden fazla profil olduğunda gösterilir) çizebilir.
- Gönderim işleri `ProfileID` taşır ve `JobManager.GetActive(profileID)` ile `CreateIfNoActive(total, profileID)` profil kapsamlıdır; böylece iki profil “iş zaten etkin” çakışması olmadan aynı anda gönderim yapabilir.

## Profil başına bir veri yolu ekleme

Kullanıcıya özgü verilere dokunan yeni bir `history.Store` yöntemi veya web ya da CLI yolu, mevcut olanlar gibi bir `profileID` alır ve buna göre süzer. Veri paylaşılan gelen kutusundan geliyorsa, etkin profili kullanmak yerine sahibi `ResolveProfileForBroker` ile çözün.
