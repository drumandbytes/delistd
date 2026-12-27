<!-- description: Postavljanje korak po korak za nove korisnike: preuzmite Delistd, izradite lozinku za aplikaciju za Gmail, pokrenite čarobnjak za postavljanje i pošaljite prve zahtjeve za uklanjanje. -->

# Prvi koraci, korak po korak

Ovaj je vodič za ljude koji nikad nisu koristili naredbeni redak ni alat koji se sam hostira. Traje oko 15 minuta. Ako zapnete, prijeđite na [Rješavanje problema](#rješavanje-problema).

Delistd radi na vašem vlastitom računalu i nema naš poslužitelj. Kamo idu vaši podaci:

- **Vaš pružatelj e-pošte** (Gmail itd.): prima e-poruke koje Delistd šalje i omogućuje mu čitanje odgovora, uz vašu lozinku za aplikaciju.
- **Posrednici podataka**: primaju vaše zahtjeve za uklanjanje, koji sadrže vaše ime i sve podatke koje ste unijeli. To je svrha alata. Obrasci za odjavu i poveznice za potvrdu također otvaraju web-stranice posrednika. Dobiva ih svaki posrednik kojem pišete, i oni za koje se pokaže da o vama nemaju ništa.
- **GitHub**: samo ako kliknete "update broker list" (ili pokrenete `delistd update-brokers`), a tada Delistd preuzima javnu datoteku. Nijedan vaš podatak se ne šalje.
- **Vaš AI agent**: samo ako uključite eksperimentalnu [značajku MCP](mcp.md).

Ništa ne odlazi projektu Delistd i nema praćenja ni telemetrije.

## Prije nego što počnete

Trebate:

- Računalo s macOS-om, Windowsima ili Linuxom. Delistd nije aplikacija za telefon.
- E-adresu s koje ste voljni slati (Gmail, iCloud, Fastmail i druge rade). Delistd svaki zahtjev za uklanjanje šalje s nje, pa odgovori posrednika stižu u vaš sandučić.
- Svoje ime i, ako želite da vas posrednici pouzdano pronađu, poštansku adresu.

**Ne** trebate znati programirati.

## Korak 1: Odlučite kako se šalju e-poruke

Delistd može poslati e-poruke umjesto vas ili vam ih predati da ih sami pošaljete. Odaberite sada, jer to određuje što ćete poslije unositi.

| | Delistd ih šalje | Šaljete ih sami |
|---|---|---|
| Postavljanje | Jedan dodatni korak: izrada lozinke za aplikaciju (niže) | Nema se što postavljati |
| Lozinka dana Delistdu | Lozinka za aplikaciju, ne vaša prava | Nijedna |
| Trud po posredniku | Nikakav za slanje; neki odgovori traže vašu radnju | Svaku e-poruku otvarate, pregledavate i šaljete ručno |
| Pogodno za | Većinu ljudi | Ljude koji nijednom alatu neće dati pristup e-pošti |

Ako odaberete "šaljete ih sami", preskočite na [Korak 5](#korak-5-pokrenite-čarobnjak-za-postavljanje) i na stranici e-pošte odaberite opciju **Preskočite**. Kako to funkcionira, pogledajte u [Ručno slanje](#ručno-slanje).

## Korak 2: Nabavite lozinku za aplikaciju (Gmail)

Mnogi pitaju: "Moram li unijeti svoju Google lozinku?" Ne. Delistd traži **lozinku za aplikaciju**, zasebnu lozinku od 16 znakova koju Google generira za jednu aplikaciju. Može samo slati i čitati poštu, možete je izbrisati u bilo kojem trenutku, a vaša prava Google lozinka ostaje privatna.

Delistd ne koristi "Sign in with Google" (OAuth). Google za to zahtijeva pregled aplikacije koji alat koji se sam hostira, a otvorenog je koda, ne može razumno proći. Lozinka za aplikaciju podržana je alternativa.

1. Idite na [myaccount.google.com/security](https://myaccount.google.com/security) i prijavite se.
2. Pronađite **2-Step Verification**. Ako piše **Off**, uključite je i slijedite upute (dovoljni su telefonski broj ili aplikacija za autentifikaciju). Bez toga lozinke za aplikacije nisu dostupne.
3. Otvorite [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Ako stranica kaže da postavka "isn't available for your account", pogledajte [Rješavanje problema](#rješavanje-problema).
4. Upišite naziv poput `Delistd` i kliknite **Create**.
5. Google prikazuje lozinku od 16 znakova u žutom okviru, npr. `abcd efgh ijkl mnop`. Kopirajte je odmah. Google je neće ponovno prikazati. Razmaci nisu važni kad je lijepite u Delistd.

Ostavite taj prozor otvorenim ili zalijepite lozinku negdje privremeno do Koraka 5.

Koristite drugog pružatelja? [Tablica pružatelja](email-providers.md) navodi što svaki treba (iCloud i Fastmail također koriste lozinke za aplikacije; Proton Mail treba svoju aplikaciju Bridge).

## Korak 3: Preuzmite Delistd

Odaberite redak koji odgovara vašem računalu.

**macOS ili Linux s Homebrewom** (otvorite aplikaciju Terminal i zalijepite ova dva retka):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows ili macOS/Linux bez Homebrewa:**

1. Otvorite [stranicu Releases](https://github.com/drumandbytes/delistd/releases/latest).
2. Pod **Assets** preuzmite datoteku za svoj sustav:
   - Windows: datoteka koja završava na `_windows_amd64.exe` (na primjer `delistd_<version>_windows_amd64.exe`)
   - Mac s Appleovim čipom (M1 ili noviji): `_darwin_arm64.tar.gz`
   - Mac s Intelovim čipom: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (ili `_arm64` na ARM-u)
3. Spremite je negdje lako pronalazljivo, primjerice u mapu Downloads. Na Macu ili Linuxu dvaput kliknite `.tar.gz` da ga raspakirate.

Niste sigurni koji Mac imate? Appleov izbornik > **About This Mac**: "Chip: Apple M…" znači Appleov čip, "Processor: Intel" znači Intel.

Windows može prvi put prikazati plavi zaslon "Windows protected your PC" jer datoteka nije potpisana kodom. Kliknite **More info**, zatim **Run anyway**. Ako na Macu piše da se aplikacija ne može otvoriti, pogledajte [Rješavanje problema](#rješavanje-problema).

## Korak 4: Pokrenite Delistd

**Windows:** dvaput kliknite preuzeti `.exe`. Otvara se crni prozor, a preglednik otvara Delistd. Ostavite crni prozor otvorenim: njegovo zatvaranje zaustavlja Delistd.

**macOS (preuzeta datoteka):** dvaput kliknite raspakiranu datoteku `delistd`. Otvara se Terminal, a preglednik otvara Delistd. Ako macOS odbije, pogledajte [Rješavanje problema](#rješavanje-problema).

**macOS ili Linux s Homebrewom:** otvorite aplikaciju **Terminal** (pritisnite Cmd+Space, upišite `Terminal`, pritisnite Enter), upišite `delistd` i pritisnite Enter.

**Linux (preuzeta datoteka):** otvorite terminal u mapi s datotekom i pokrenite `./delistd`.

Ako se preglednik ne otvori sam, otvorite **<http://localhost:8080>**. Ova adresa radi samo na vašem računalu. Za drugi port umjesto toga pokrenite `delistd serve -p 3000`.

## Korak 5: Pokrenite čarobnjak za postavljanje

Stranica vas vodi kroz tri zaslona.

**1. Dobrodošlica.** Kliknite **Započnite**. Ako više volite drugi jezik, birač u podnožju stranice mijenja cijelo sučelje (35 jezika, vidi [languages.md](languages.md)); odabir se pamti u vašem pregledniku.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-hr-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-hr-light.webp" alt="Zaslon „Vaši podaci“" width="420">
</picture>

**2. Vaši podaci.** Unesite svoje ime, e-adresu i, idealno, adresu i zemlju. Posrednici pomoću njih povezuju zahtjeve sa zapisima, pa što su točniji, to se više zapisa pronađe. Ovo ostaje na vašem računalu. Neobavezna polja (telefon, datum rođenja, prijašnja imena) pomažu, ali nisu obavezna. Svaka tvrtka kojoj pišete dobiva polja koja ispunite, pa su neobavezna polja stvar odvagivanja.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-hr-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-hr-light.webp" alt="Zaslon „Povežite svoju e-poštu“ s odabranim Gmailom" width="420">
</picture>

**3. Povežite svoju e-poštu.**

- **Pružatelj e-pošte:** odaberite **Gmail** (ili svog). Postavke poslužitelja popunjavaju se automatski. Zanemarite padajući izbornik **Postavke poslužitelja**.
- **Adresa e-pošte:** vaša Gmail adresa.
- **Lozinka aplikacije:** zalijepite kôd od 16 znakova iz Koraka 2.
- Kliknite **Continue**.

Da biste umjesto toga slali ručno, kliknite **Preskočite – poruke ću poslati ručno** ispod gumba **Nastavite** i ostavite polja praznima.

Delistd zatim nudi slanje **probne e-poruke** vama samima. Kliknite je, provjerite sandučić (i mapu neželjene pošte) i nastavite. Ako probna poruka ne uspije, pogledajte [Rješavanje problema](#rješavanje-problema).

## Korak 6: Pošaljite prve zahtjeve

1. Otvorite **Posrednici** u gornjem izborniku. Pročitajte **Prije prvog slanja**: ondje vidite koliko bi tvrtki dobilo e-poštu i koje vaše podatke sadrži svako pismo. Delistd ne zna koje od njih imaju vaše podatke: mnoge će odgovoriti da nemaju ništa, a poslana e-pošta ne može se povući.
2. Odaberite tko treba primiti vaše zahtjeve, po želji označite „Šaljite samo podatke potrebne za pronalaženje mojih zapisa” i pritisnite **Spremi i dopusti slanje**. Želite li najprije pogledati, otvorite **Napredni filtri slanja** i pritisnite **Pregled: Pošaljite svima**.
3. Kliknite **Pošaljite svima**. Najprije se od vas traži da potvrdite koliko će tvrtki sada dobiti e-poruku. Delistd šalje do 450 e-poruka dnevno (malo ispod Gmailova ograničenja) i nastavlja pri sljedećem pokretanju dok se ne kontaktira svaki posrednik.
4. Pustite ga nekoliko dana. **Nadzorna ploča** prikazuje tko je odgovorio i što treba vas.

Pošaljite svima šalje e-poruke posrednicima koji zahtjeve primaju e-poštom (više od 1000 od više od 1400 s popisa). Ostali primaju samo obrazac za odjavu na vlastitoj stranici; stranica **Posrednici** ih označava i povezuje na obrazac, a vi ih ispunjavate sami.

Neki posrednici odgovaraju poveznicom na koju treba kliknuti ili obrascem koji treba ispuniti. Delistd ih navodi na stranici **Tijek**, pa vidite što treba vas. [Odgovori posrednika](broker-replies.md) objašnjavaju što znači koja vrsta odgovora.

Vaša zemlja određuje pismo. Profili iz EU-a i EGP-a šalju GDPR pismo, i to na jeziku posrednika ako prijevod postoji. Svih 20 zemalja s pismom prema lokalnom zakonu, od Ujedinjene Kraljevine, Brazila i Meksika do Turske, Saudijske Arabije i Singapura, dobiva pismo napisano za njihov vlastiti zakon (pismo prema UK GDPR-u je na engleskom), a stanovnici Colorada mogu u **Postavkama** odabrati pismo prema Colorado Privacy Act. [templates.md](templates.md) sadrži popis.

Posrednici ljude s vremenom ponovno unose u baze, pa ponavljajte svakih nekoliko tjedana. Da Delistd to radi automatski, otvorite **Postavke > Automatizacija** i instalirajte raspored.

## Ručno slanje

Kad je odabrana opcija Skip, Delistd nikad ništa ne šalje. Na stranici **Posrednici** svaki posrednik ima poveznicu **E-pošta** koja prikazuje poruku spremnu za slanje s gumbom **Otvorite u aplikaciji za poštu**. Pošaljite je iz svoje uobičajene aplikacije za poštu, zatim pritisnite **Označite kao poslano** da Delistd to prati. Sporije je za više od 1400 posrednika, pa ga mnogi koriste za šačicu važnih, a ostalo prepuste Delistdu.

## Rješavanje problema

**Stranica "App passwords" kaže da nije dostupna.** Google je skriva kad je 2-Step Verification isključena, za račune u Advanced Protection i za mnoge poslovne ili školske (Google Workspace) račune kod kojih ju je administrator isključio. Rješenje: uključite 2-Step Verification, upotrijebite osobnu Gmail adresu ili upotrijebite opciju Skip i šaljite ručno.

**Probna poruka ne uspijeva uz "authentication failed" ili "username and password not accepted".** Lozinka za aplikaciju pogrešno je upisana ili opozvana. Izradite novu u Koraku 2 i ponovno je zalijepite pod **Postavke**. Upotrijebite lozinku za aplikaciju, a ne svoju Google lozinku.

**Slanje staje uz "says the sending limit was reached".** Vaš pružatelj e-pošte za sada vas je ograničio (dnevno ograničenje ili previše uzastopnih pokušaja prijave). Postavke su u redu: ne izrađujte ponovno lozinku za aplikaciju. Ograničenja se obično poništavaju u roku od 24 sata, a Delistd nastavlja gdje je stao pri sljedećem pokretanju. Ako se stalno događa, snizite `daily_send_limit` ispod ograničenja svog pružatelja.

**Probna poruka nikad ne stiže.** Provjerite neželjenu poštu. Zatim provjerite mapu **Sent** u Gmailu: ako je ondje, slanje je uspjelo.

**macOS: "can't be opened because Apple cannot check it for malicious software".** Datoteka nije potpisana. Ili je desnom tipkom kliknite, odaberite **Open**, pa ponovno **Open**, ili jednom pokrenite ovo u Terminalu iz mape s datotekom:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` se ne učitava.** Provjerite je li crni prozor ili prozor Terminala iz Koraka 4 još otvoren. Ako drugi program koristi port 8080, pokrenite `delistd serve -p 3000` i posjetite `http://localhost:3000`.

**Zatvorio/la sam prozor i Delistd se zaustavio.** Pokrenite ga ponovno kao u Koraku 4. Vaše postavke i povijest su spremljene i vraćaju se.

**Radije ne bih ostavljao prozor otvorenim.** Upotrijebite **Postavke > Automatizacija** da vaše računalo pokreće Delistd po rasporedu u pozadini.

Još uvijek zapinjete? [Otvorite issue](https://github.com/drumandbytes/delistd/issues/new) i recite koji je korak zakazao i što je zaslon prikazivao. Nikad ne lijepite lozinku za aplikaciju u issue.

## Što dalje

- Kartica **Računi** navodi gdje izbrisati račun na društvenim mrežama, u trgovinama, na stranicama za upoznavanje i drugim uslugama koje ne primaju e-poruke za uklanjanje: [account-checklist.md](account-checklist.md)
- [security.md](security.md): gdje se pohranjuju vaši podaci i lozinke te što Delistd s njima čini, a što ne
- [broker-replies.md](broker-replies.md): što učiniti sa svakom vrstom odgovora
- [multi-profile.md](multi-profile.md): slanje i za partnera ili člana obitelji
- [commands.md](commands.md): cjelovita referenca naredbi i postavki za kad želite više kontrole
