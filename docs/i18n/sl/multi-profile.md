<!-- description: Pošiljajte in spremljajte zahteve za izbris za več oseb iz ene namestitve Delistda, s popolnoma ločeno zgodovino za vsak profil. -->

# Več profilov

Ena namestitev lahko pošilja in spremlja zahteve za izbris za več kot eno identiteto (zakonca, družinskega člana) iz iste konfiguracije, seznama posrednikov in nabiralnika, pri čemer so zgodovina, stanje poteka in opravila pošiljanja vsakega profila ločeni. Večina namestitev potrebuje le profil, ki ga ustvari `delistd init`; vse spodaj je pomembno, ko zaženete `delistd profile add`.

Namestitev z enim profilom ne potrebuje sprememb. `config.Load` starejši blok `profile:` na najvišji ravni (pred 0.11) premakne v `profiles:` kot `id: default` in original ohrani kot `config.yaml.1x.bak`. V zgodovini je bil stolpec `profile_id TEXT NOT NULL DEFAULT 'default'` dodan v `removal_requests`, `broker_responses` in `pending_tasks`, kar zapolni vse stare vrstice; to preverja `TestMigrationBackfillsExistingRowsToDefaultProfile`.

## Konfiguracija

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` je razrešeni seznam (en prazen `default` pred nastavitvijo); `PrimaryProfile()` je vnos `default`, sicer prvi, in je tisti, ki ga ureja `init`.
- `GetProfile(id)` razreši enega: prazen `id` pri enem profilu je ta profil, prazen `id` pri več profilih je napaka s seznamom ID-jev (zato je `--profile` »obvezen, če je dvoumno«), neprazen `id` pa se ujema brez razlikovanja velikosti črk ali javi napako.
- `Validate()` preveri vsak profil (enolični ID-ji brez razlikovanja velikosti črk, obvezno ime in e-pošta).

Koda je v `internal/config/profiles.go` in `mail.go`.

### E-poštni računi po profilih

Privzeto si vsi profili delijo blok `email:` (SMTP) in `inbox:` (IMAP) na najvišji ravni. Profil lahko namesto tega nastavi lasten blok `mail:`, tako da se zahteve posamezne osebe ne kopičijo na enem naslovu, kar znižuje omejitve pošiljanja na posrednika in olajša pripisovanje odgovorov ([#75](https://github.com/drumandbytes/delistd/issues/75)):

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

Vsako polje je neobvezno: profil lahko pošilja iz lastnega računa in še vedno deli privzeti nabiralnik ali obratno. Ponudniki samo za pošiljanje (Amazon SES) dobijo samo `email`, zato se njihovi odgovori vrnejo v skupni nabiralnik.

`EmailForProfile(p)` in `InboxForProfile(p)` vrneta dejansko uporabljeni račun (preglasitev, sicer skupni blok); vsaka pot pošiljanja gre prek `EmailForProfile`. `ConfiguredInboxes()` našteje vsak ločen omogočen nabiralnik čez profile, brez dvojnikov po naslovu: `delistd monitor` pregleda vsakega (sočasno samo pri `--watch`; vsak nabiralnik ima časovno omejitev pregleda 5 minut), medtem ko pregled, ponovni pregled in ponovna klasifikacija v spletnem vmesniku zajamejo samo nabiralnik aktivnega profila, zato za vse zaženite `monitor`. `delistd profile add|edit` in spletni obrazci profila (`partials/mail-account.html`, `mailform.go`) nastavijo preglasitev z enakimi prednastavitvami kot nastavitev.

## Omejevanje zgodovine na profil

Skoraj vsaka metoda `history.Store` sprejme `profileID` in filtrira po njem. Ena je namenoma globalna, `GetAllBrokerResponses`, ker deluje na en skupni nabiralnik.

**Skupni nabiralnik.** Nabiralnik, ki si ga deli več profilov, nosi vse njihove odgovore skupaj, zato se odgovor pripiše profilu, ki je temu posredniku res pisal, ne profilu, ki je aktiven v seji, ki pregleduje. `Store.ResolveProfileForReply(brokerID, refs)` najprej poišče vrstico `removal_requests`, katere `Message-ID` odgovor citira (`In-Reply-To`, nato `References`, brez razlikovanja velikih in malih črk in brez ostrih oklepajev). Šele ko se nobena ne ujema, se zateče k `ResolveProfileForBroker`, najnovejši zahtevi temu posredniku med vsemi profili (nato `default`). `inbox.RecordReply` ga pokliče za vsako e-pošto, preden shrani klasificiran odgovor. Dva profila, ki sta pisala istemu posredniku, tako vsak dobi svoj odgovor, kadar ta citira njuno sporočilo.

**Skupna dnevna omejitev.** Omejitev pošiljanja ponudnika pripada računu, zato se `options.daily_send_limit` šteje na nabiralnik: `Config.MailboxProfileIDs` našteje vse profile, ki pošiljajo prek istega gostitelja SMTP in uporabniškega imena (brez razlikovanja velikih in malih črk), `send` pa šteje pošiljke vseh v zadnjih 24 urah. Profil z lastnim računom `mail.email` šteje le sebe. E-pošte za izbris računa štejejo v isti seštevek. Profili, ki si delijo račun, si tako delijo eno omejitev, ne vsak svoje.

## CLI

Globalna zastavica `--profile <id>` gre skozi `resolveProfile(cfg)` in velja za `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` in `mark-sent`. `profile list|add|edit|remove` upravljajo vnose. Ponovni zagon `init` na obstoječi konfiguraciji ohrani profile, dodane s `profile add`, in vnos `default` uskladi s polji, ki ste jih pravkar znova vnesli.

## Spletni vmesnik

- Aktivni profil je navaden piškotek `delistd_profile`, ne `SessionStore`, ki obstaja samo za čarovnika za nastavitev. `Server.activeProfile(r)` ga preveri glede na konfigurirane profile in se vrne na prvega.
- `POST /api/profile` (`handleAPISwitchProfile`) preveri `profile_id`, nastavi piškotek in preusmeri na vrednost `redirect` istega izvora.
- Podatki predloge vsake strani nosijo `Profiles`, `ActiveProfile` in `CurrentPath`, tako da navigacija izriše preklopnik (samodejno oddajajoč `<select>`, viden samo pri več kot enem profilu), ne da bi ga moral povezati vsak handler.
- Opravila pošiljanja nosijo `ProfileID`, `JobManager.GetActive(profileID)` in `CreateIfNoActive(total, profileID)` pa sta omejena na profil, tako da lahko dva profila pošiljata hkrati brez trka »job already active«.

## Dodajanje poti podatkov po profilih

Nova metoda `history.Store` ali spletna ali CLI pot, ki se dotika uporabniku lastnih podatkov, sprejme `profileID` in filtrira po njem, kot obstoječe. Če podatki prihajajo iz skupnega nabiralnika, lastnika razrešite z `ResolveProfileForBroker`, namesto da uporabite aktivni profil.
