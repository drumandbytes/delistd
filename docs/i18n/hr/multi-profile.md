<!-- description: Šaljite i pratite zahtjeve za uklanjanje za više od jedne osobe iz jedne instalacije Delistda, uz potpuno odvojenu povijest za svaki profil. -->

# Više profila

Jedna instalacija može slati i pratiti zahtjeve za uklanjanje za više od jednog identiteta (supružnika, člana obitelji) iz iste konfiguracije, popisa posrednika i sandučića, pri čemu su povijest, status postupka i poslovi slanja svakog profila odvojeni. Većini instalacija treba samo profil koji izrađuje `delistd init`; sve niže postaje važno čim pokrenete `delistd profile add`.

Instalacija s jednim profilom ne treba nikakve promjene. `config.Load` premješta naslijeđeni vrhnji blok `profile:` (prije 0.11) u `profiles:` kao `id: default` i čuva original kao `config.yaml.1x.bak`. U povijesti je tablicama `removal_requests`, `broker_responses` i `pending_tasks` dodan stupac `profile_id TEXT NOT NULL DEFAULT 'default'`, koji popunjava svaki stari redak; to provjerava `TestMigrationBackfillsExistingRowsToDefaultProfile`.

## Konfiguracija

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` je razriješeni popis (jedan prazan `default` prije postavljanja); `PrimaryProfile()` je unos `default`, inače prvi, i njega uređuje `init`.
- `GetProfile(id)` razrješava jedan: prazan `id` uz jedan profil je taj profil, prazan `id` uz više profila je greška koja navodi ID-ove (zato je `--profile` "obavezan ako je dvosmislen"), a neprazan `id` podudara se neovisno o veličini slova ili javlja grešku.
- `Validate()` provjerava svaki profil (jedinstveni ID-ovi neovisno o veličini slova, obavezno ime i e-adresa).

Kôd se nalazi u `internal/config/profiles.go` i `mail.go`.

### Računi e-pošte po profilu

Zadano svaki profil dijeli vrhnje blokove `email:` (SMTP) i `inbox:` (IMAP). Profil umjesto toga može postaviti vlastiti blok `mail:`, tako da se zahtjevi svake osobe ne gomilaju na jednoj adresi, što snižava ograničenja slanja po posredniku i olakšava pripisivanje odgovora ([#75](https://github.com/drumandbytes/delistd/issues/75)):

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

Oba polja su neobavezna: profil može slati sa svog računa, a i dalje dijeliti zadani sandučić, ili obrnuto. Pružatelji samo za slanje (Amazon SES) dobivaju samo `email`, pa se njihovi odgovori vraćaju na zajednički sandučić.

`EmailForProfile(p)` i `InboxForProfile(p)` vraćaju učinkoviti račun (nadjačavanje, inače zajednički blok); svaki put slanja prolazi kroz `EmailForProfile`. `ConfiguredInboxes()` navodi svaki zasebni omogućeni sandučić među profilima, bez duplikata prema adresi: `delistd monitor` pretražuje svaki (istodobno samo uz `--watch`; svaki sandučić ograničen je istekom pretraživanja od 5 minuta), dok pretraživanje, ponovno pretraživanje i ponovna klasifikacija u web-sučelju obuhvaćaju samo sandučić aktivnog profila, pa za sve njih pokrenite `monitor`. `delistd profile add|edit` i web-obrasci profila (`partials/mail-account.html`, `mailform.go`) postavljaju nadjačavanje istim unaprijed zadanim postavkama kao i postavljanje.

## Opseg povijesti

Gotovo svaka metoda `history.Store` prima `profileID` i filtrira po njemu. Jedna je namjerno globalna, `GetAllBrokerResponses`, jer djeluje na jedan zajednički sandučić.

**Zajednički sandučić.** Sandučić koji dijeli više profila sadrži sve njihove odgovore zajedno, pa se odgovor pripisuje profilu koji je doista slao e-poštu tom posredniku, a ne profilu koji je aktivan u sesiji koja pokreće pretraživanje. `Store.ResolveProfileForReply(brokerID, refs)` najprije traži redak `removal_requests` čiji `Message-ID` odgovor citira (`In-Reply-To`, zatim `References`, bez razlikovanja velikih i malih slova, kutne zagrade se ignoriraju). Tek ako nijedan ne odgovara, vraća se na `ResolveProfileForBroker`, najnoviji zahtjev tom posredniku među svim profilima (zatim `default`). `inbox.RecordReply` ga poziva za svaku e-poruku prije spremanja klasificiranog odgovora. Dva profila koja su pisala istom posredniku stoga svaki dobivaju svoj odgovor kad on citira njihovu poruku.

**Zajedničko dnevno ograničenje.** Ograničenje slanja pružatelja pripada računu, pa se `options.daily_send_limit` računa po sandučiću: `Config.MailboxProfileIDs` navodi svaki profil koji šalje preko istog SMTP hosta i korisničkog imena (bez razlikovanja velikih i malih slova), a `send` broji slanja svih njih u posljednja 24 sata. Profil s vlastitim računom `mail.email` broji samo sebe. E-poruke za brisanje računa ulaze u isti zbroj. Profili koji dijele jedan račun stoga dijele jedno ograničenje, a ne svaki svoje.

## CLI

Globalna zastavica `--profile <id>` prolazi kroz `resolveProfile(cfg)` i primjenjuje se na `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` i `mark-sent`. `profile list|add|edit|remove` upravljaju unosima. Ponovno pokretanje `init` na postojećoj konfiguraciji zadržava profile dodane pomoću `profile add` i drži unos `default` usklađenim s poljima koja ste upravo ponovno unijeli.

## Web-sučelje

- Aktivni profil je običan kolačić, `delistd_profile`, a ne `SessionStore`, koji postoji samo za čarobnjak za postavljanje. `Server.activeProfile(r)` provjerava ga prema konfiguriranim profilima i vraća se na prvi.
- `POST /api/profile` (`handleAPISwitchProfile`) provjerava `profile_id`, postavlja kolačić i preusmjerava na vrijednost `redirect` istog podrijetla.
- Podaci predloška svake stranice nose `Profiles`, `ActiveProfile` i `CurrentPath`, pa navigacija može prikazati izbornik profila (`<select>` koji se sam šalje, prikazan samo uz više od jednog profila) a da to ne mora povezivati svaki handler.
- Poslovi slanja nose `ProfileID`, a `JobManager.GetActive(profileID)` i `CreateIfNoActive(total, profileID)` imaju opseg profila, pa dva profila mogu slati istodobno bez sukoba "posao je već aktivan".

## Dodavanje putanje podataka po profilu

Nova metoda `history.Store` ili web ili CLI putanja koja dira korisnički specifične podatke prima `profileID` i filtrira po njemu, kao i postojeće. Ako podaci dolaze iz zajedničkog sandučića, vlasnika razriješite pomoću `ResolveProfileForBroker` umjesto da koristite aktivni profil.
