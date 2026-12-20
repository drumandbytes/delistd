<!-- description: Saatke ja jälgige kustutamistaotlusi mitme inimese eest ühest Delistdi installist, iga profiili täiesti eraldi ajalooga. -->

# Mitu profiili

Üks install võib saata ja jälgida kustutamistaotlusi rohkem kui ühe identiteedi (abikaasa, pereliikme) eest samast seadistusest, vahendajate nimekirjast ja sisendkaustast, kusjuures iga profiili ajalugu, töövoo staatus ja saatmistööd hoitakse eraldi. Enamik installe vajab ainult profiili, mille loob `delistd init`; kõik allpool oleva muutub oluliseks, kui käivitate `delistd profile add`.

Ühe profiiliga install ei vaja mingeid muudatusi. `config.Load` viib vana ülemise taseme `profile:` ploki (enne 0.11) üle jaotisse `profiles:` kui `id: default` ja hoiab originaali nime all `config.yaml.1x.bak`. Ajaloos lisati tabelitesse `removal_requests`, `broker_responses` ja `pending_tasks` veerg `profile_id TEXT NOT NULL DEFAULT 'default'`, mis täidab tagasiulatuvalt kõik vanad read; seda kontrollib `TestMigrationBackfillsExistingRowsToDefaultProfile`.

## Seadistus

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` on lahendatud nimekiri (üks tühi `default` enne seadistust); `PrimaryProfile()` on kirje `default`, vastasel juhul esimene, ja seda muudab `init`.
- `GetProfile(id)` lahendab ühe: tühi `id` ühe profiili korral on see profiil, tühi `id` mitme korral on viga, mis loetleb ID-d (see on põhjus, miks `--profile` on "kohustuslik, kui see on mitmetähenduslik"), ja mittetühi `id` sobib tõstutundlikkuseta või annab vea.
- `Validate()` kontrollib iga profiili (unikaalsed tõstutundetud ID-d, kohustuslik nimi ja e-post).

Kood asub failides `internal/config/profiles.go` ja `mail.go`.

### Profiilipõhised e-posti kontod

Vaikimisi jagab iga profiil ülemise taseme plokke `email:` (SMTP) ja `inbox:` (IMAP). Profiil võib selle asemel määrata oma `mail:` ploki, et iga inimese taotlused ei kuhjuks ühele aadressile, mis vähendab vahendajapõhiseid saatmispiiranguid ja teeb vastuste omistamise lihtsamaks ([#75](https://github.com/drumandbytes/delistd/issues/75)):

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

Kumbki väli on valikuline: profiil võib saata oma kontolt ja jagada siiski vaikimisi sisendkausta, või vastupidi. Ainult saatmiseks mõeldud pakkujad (Amazon SES) saavad ainult `email`, mistõttu nende vastused langevad tagasi jagatud sisendkausta.

`EmailForProfile(p)` ja `InboxForProfile(p)` tagastavad kehtiva konto (profiili oma plokk, selle puudumisel jagatud plokk); iga saatmistee läheb läbi `EmailForProfile`. `ConfiguredInboxes()` loetleb kõik erinevad lubatud sisendkaustad üle profiilide, aadressi järgi dubleerimata: `delistd monitor` skaneerib igaüht (samaaegselt ainult `--watch` korral; iga sisendkausta skaneerimisel on 5-minutiline ajalimiit), samas kui veebiliidese skaneerimine, uuesti skaneerimine ja uuesti klassifitseerimine katavad ainult aktiivse profiili sisendkausta, seega käivitage `monitor` kõigi jaoks. `delistd profile add|edit` ja veebi profiilivormid (`partials/mail-account.html`, `mailform.go`) määravad profiili oma konto samade eelseadetega nagu seadistus.

## Ajaloo ulatus

Peaaegu iga `history.Store` meetod võtab `profileID` ja filtreerib selle järgi. Üks on tahtlikult globaalne, `GetAllBrokerResponses`, sest see tegutseb ühe jagatud sisendkausta peal.

**Jagatud sisendkaust.** Mitme profiili jagatud postkast kannab kõiki nende vastuseid koos, seega omistatakse vastus profiilile, mis tegelikult sellele vahendajale kirjutas, mitte profiilile, mis on skaneerimist teostavas seansis aktiivne. `Store.ResolveProfileForReply(brokerID, refs)` otsib esmalt `removal_requests` rea, mille `Message-ID`-d vastus tsiteerib (`In-Reply-To`, seejärel `References`, tõstutundetult, nurksulud ignoreeritakse). Alles kui ükski ei sobi, langeb see tagasi funktsioonile `ResolveProfileForBroker`, mis leiab selle vahendaja viimase taotluse kõigi profiilide hulgast (seejärel `default`). `inbox.RecordReply` kutsub seda iga e-kirja kohta enne klassifitseeritud vastuse salvestamist. Kaks profiili, kes kirjutasid samale vahendajale, saavad seega kumbki oma vastuse, kui see tsiteerib nende kirja.

**Jagatud päevapiir.** Pakkuja saatmispiir kuulub kontole, seega loetakse `options.daily_send_limit` postkastipõhiselt: `Config.MailboxProfileIDs` loetleb kõik profiilid, mis saadavad sama SMTP hosti ja kasutajanime kaudu (tõstutundetult), ning `send` loeb kokku kõigi nende viimase 24 tunni saadetised. Profiil oma `mail.email` kontoga loeb ainult iseennast. Konto kustutamise e-kirjad lähevad samasse kogusummasse. Ühte kontot jagavad profiilid jagavad seega ühte piiri, mitte igaüks ühte.

## CLI

Globaalne lipp `--profile <id>` läbib `resolveProfile(cfg)` ja kehtib käskudele `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` ja `mark-sent`. `profile list|add|edit|remove` haldavad kirjeid. `init` uuesti käivitamine olemasoleval seadistusel säilitab käsuga `profile add` lisatud profiilid ja hoiab kirje `default` sünkroonis väljadega, mille just uuesti sisestasite.

## Veebiliides

- Aktiivne profiil on tavaline küpsis `delistd_profile`, mitte `SessionStore`, mis eksisteerib ainult seadistusviisardi jaoks. `Server.activeProfile(r)` valideerib selle seadistatud profiilide vastu ja langeb tagasi esimesele.
- `POST /api/profile` (`handleAPISwitchProfile`) valideerib `profile_id`, seab küpsise ja suunab sama päritolu `redirect` väärtusele.
- Iga lehe malliandmed kannavad `Profiles`, `ActiveProfile` ja `CurrentPath`, nii et navigatsioon saab kuvada vahetaja (automaatselt esitatav `<select>`, nähtav ainult rohkem kui ühe profiili korral) ilma, et iga käsitleja seda ühendama peaks.
- Saatmistööd kannavad `ProfileID` ning `JobManager.GetActive(profileID)` ja `CreateIfNoActive(total, profileID)` on profiilipõhised, nii et kaks profiili saavad saata samal ajal ilma "töö juba aktiivne" konfliktita.

## Profiilipõhise andmetee lisamine

Uus `history.Store` meetod või veebi- või CLI-tee, mis puudutab kasutajaspetsiifilisi andmeid, võtab `profileID` ja filtreerib selle järgi, nagu olemasolevad. Kui andmed pärinevad jagatud sisendkaustast, lahendage omanik käsuga `ResolveProfileForBroker`, mitte kasutades aktiivset profiili.
