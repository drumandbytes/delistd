<!-- description: Lähetä ja seuraa poistopyyntöjä useamman kuin yhden henkilön puolesta yhdestä Delistd-asennuksesta, kullakin profiililla täysin erillinen historia. -->

# Useita profiileja

Yksi asennus voi lähettää ja seurata poistopyyntöjä useammalle kuin yhdelle henkilöllisyydelle (puoliso, perheenjäsen) samasta asetustiedostosta, tietovälittäjälistasta ja postilaatikosta, niin että kunkin profiilin historia, putken tila ja lähetystyöt pidetään erillään. Useimmat asennukset tarvitsevat vain profiilin, jonka `delistd init` luo; kaikki alla oleva on merkityksellistä vasta, kun ajat `delistd profile add`.

Yhden profiilin asennus ei tarvitse muutoksia. `config.Load` siirtää vanhan ylätason `profile:`-lohkon (ennen versiota 0.11) kohtaan `profiles:` muodossa `id: default` ja säilyttää alkuperäisen nimellä `config.yaml.1x.bak`. Historiaan lisättiin sarake `profile_id TEXT NOT NULL DEFAULT 'default'` tauluihin `removal_requests`, `broker_responses` ja `pending_tasks`, mikä täyttää kaikki vanhat rivit; `TestMigrationBackfillsExistingRowsToDefaultProfile` tarkistaa sen.

## Asetukset

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` on ratkaistu lista (yksi tyhjä `default` ennen käyttöönottoa); `PrimaryProfile()` on `default`-merkintä, muuten ensimmäinen, ja sitä `init` muokkaa.
- `GetProfile(id)` ratkaisee yhden: tyhjä `id` yhden profiilin kanssa on se profiili, tyhjä `id` usean kanssa on virhe, joka listaa tunnisteet (siksi `--profile` on "pakollinen, jos epäselvä"), ja ei-tyhjä `id` täsmää kirjainkoosta riippumatta tai antaa virheen.
- `Validate()` tarkistaa jokaisen profiilin (yksilölliset kirjainkoosta riippumattomat tunnisteet, pakollinen nimi ja sähköposti).

Koodi sijaitsee tiedostoissa `internal/config/profiles.go` ja `mail.go`.

### Profiilikohtaiset sähköpostitilit

Oletuksena jokainen profiili jakaa ylätason `email:` (SMTP) ja `inbox:` (IMAP) -lohkot. Profiili voi asettaa sen sijaan oman `mail:`-lohkon, jolloin kunkin henkilön pyynnöt eivät kasaannu yhteen osoitteeseen, mikä pienentää välittäjäkohtaisia lähetysrajoja ja helpottaa vastausten kohdistamista ([#75](https://github.com/drumandbytes/delistd/issues/75)):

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

Kumpikin kenttä on valinnainen: profiili voi lähettää omalta tililtään ja silti jakaa oletuspostilaatikon tai päinvastoin. Vain lähettäviä palveluntarjoajia (Amazon SES) varten annetaan vain `email`, joten niiden vastaukset palautuvat jaettuun postilaatikkoon.

`EmailForProfile(p)` ja `InboxForProfile(p)` palauttavat voimassa olevan tilin (ohitus, muuten jaettu lohko); jokainen lähetyspolku kulkee `EmailForProfile`-funktion kautta. `ConfiguredInboxes()` listaa jokaisen erillisen käytössä olevan postilaatikon profiilien yli, osoitteen mukaan duplikaatit poistettuna: `delistd monitor` skannaa jokaisen (samanaikaisesti vain `--watch`-tilassa; jokaisella postilaatikolla on 5 minuutin skannauksen aikakatkaisu), kun taas verkkokäyttöliittymän skannaus, uudelleenskannaus ja uudelleenluokittelu kattavat vain aktiivisen profiilin postilaatikon, joten aja `monitor` kaikille. `delistd profile add|edit` ja verkon profiililomakkeet (`partials/mail-account.html`, `mailform.go`) asettavat ohituksen samoilla esiasetuksilla kuin käyttöönotto.

## Historian rajaus

Lähes jokainen `history.Store`-metodi ottaa `profileID`:n ja suodattaa sen mukaan. Yksi on tarkoituksella globaali, `GetAllBrokerResponses`, koska se toimii yhteiselle postilaatikolle.

**Jaettu postilaatikko.** Usean profiilin jakama postilaatikko sisältää kaikkien niiden vastaukset yhdessä, joten vastaus kohdistetaan profiilille, joka todella lähetti sähköpostin kyseiselle välittäjälle, ei sille profiilille, joka on aktiivinen skannauksen suorittavassa istunnossa. `Store.ResolveProfileForReply(brokerID, refs)` etsii ensin `removal_requests`-rivin, jonka `Message-ID`:n vastaus siteeraa (`In-Reply-To`, sitten `References`, kirjainkoosta riippumatta, kulmasulkeet ohitetaan). Vain jos mikään ei täsmää, se palaa funktioon `ResolveProfileForBroker`, eli uusimpaan pyyntöön kyseiselle välittäjälle kaikkien profiilien yli (sitten `default`). `inbox.RecordReply` kutsuu sitä jokaiselle sähköpostille ennen luokitellun vastauksen tallentamista. Kaksi profiilia, jotka kirjoittivat samalle välittäjälle, saavat siksi kumpikin oman vastauksensa, kun se siteeraa niiden viestiä.

**Jaettu päivittäinen raja.** Palveluntarjoajan lähetysraja kuuluu tilille, joten `options.daily_send_limit` lasketaan postilaatikkokohtaisesti: `Config.MailboxProfileIDs` listaa jokaisen profiilin, joka lähettää saman SMTP-isännän ja käyttäjätunnuksen kautta (kirjainkoosta riippumatta), ja `send` laskee kaikkien niiden viimeisen 24 tunnin lähetykset. Profiili, jolla on oma `mail.email`-tili, laskee vain itsensä. Tilinpoistosähköpostit lasketaan samaan kokonaismäärään. Yhtä tiliä jakavat profiilit jakavat siis yhden rajan, eivät yhtä kukin.

## Komentorivi

Globaali `--profile <id>` -lippu kulkee `resolveProfile(cfg)`-funktion kautta ja koskee komentoja `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` ja `mark-sent`. `profile list|add|edit|remove` hallitsevat merkintöjä. `init`in ajaminen uudelleen olemassa olevalle asetustiedostolle säilyttää komennolla `profile add` lisätyt profiilit ja pitää `default`-merkinnän synkronoituna juuri uudelleen syöttämiesi kenttien kanssa.

## Verkkokäyttöliittymä

- Aktiivinen profiili on tavallinen eväste `delistd_profile`, ei `SessionStore`, joka on olemassa vain asennusvelhoa varten. `Server.activeProfile(r)` validoi sen määritettyjä profiileja vasten ja palaa ensimmäiseen.
- `POST /api/profile` (`handleAPISwitchProfile`) validoi `profile_id`:n, asettaa evästeen ja ohjaa saman alkuperän `redirect`-arvoon.
- Jokaisen sivun pohjadata sisältää `Profiles`, `ActiveProfile` ja `CurrentPath`, jotta navigaatio voi näyttää vaihtimen (automaattisesti lähettävä `<select>`, näkyy vain useamman kuin yhden profiilin kanssa) ilman että jokaisen käsittelijän tarvitsee kytkeä sitä.
- Lähetystyöt kantavat `ProfileID`:tä, ja `JobManager.GetActive(profileID)` ja `CreateIfNoActive(total, profileID)` on rajattu profiilin mukaan, joten kaksi profiilia voi lähettää samaan aikaan ilman "job already active" -ristiriitaa.

## Profiilikohtaisen datapolun lisääminen

Uusi `history.Store`-metodi tai verkko- tai komentorivipolku, joka koskee käyttäjäkohtaista dataa, ottaa `profileID`:n ja suodattaa sen mukaan kuten nykyiset. Jos data tulee jaetusta postilaatikosta, selvitä omistaja funktiolla `ResolveProfileForBroker` aktiivisen profiilin käyttämisen sijaan.
