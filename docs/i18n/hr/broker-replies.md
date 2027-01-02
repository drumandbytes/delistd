<!-- description: Kako postupati s odgovorima posrednika podataka na vaše zahtjeve za uklanjanje: potvrde, provjere identiteta, odbijanja i što Delistd klasificira automatski. -->

# Postupanje s odgovorima posrednika

Što učiniti kad posrednik podataka odgovori na zahtjev za uklanjanje. Većini odgovora
ne treba nikakva izmjena repozitorija; oni kojima treba činjenice su o samom
posredniku i bilježe se u `data/brokers.yaml`.

## Kako odgovori stižu do vas

Odgovori stižu u sandučić s kojeg ste slali. `delistd monitor` preko IMAP-a povlači
poštu s domena posrednika, klasificira svaku poruku (`internal/inbox/classify.go`)
i upisuje retke povijesti i postupka; `delistd pipeline` prikazuje što još traži
čovjeka. Ručno čitanje sandučića isti je posao bez upisa u bazu podataka.

**Neprovjereni pošiljatelji.** Zaglavlje `From` može se krivotvoriti, pa se odgovoru koji izgleda kao uspjeh ili "nemamo podataka" vjeruje samo kad je poslužitelj primatelja jamčio za pošiljatelja (`dmarc=pass` ili `dkim=pass` za domenu pošiljatelja) ili kad odgovor citira `Message-ID` e-poruke koju je Delistd poslao tom posredniku. Inače se zadržava: sprema se s oznakom "Potreban pregled" i pouzdanošću ograničenom na 0,5, bez promjene statusa zahtjeva; stranica Tijek prikazuje ga da ga pročitate. Zaglavlju `Authentication-Results` vjeruje se samo kad njegov authserv-id odgovara domeni hosta sandučića, poznatom pružatelju ili ključu `inbox.auth_server_id`, a DKIM mora potpisati domena pošiljatelja (`header.d`; `header.i` samo kao rezerva; opušteno poravnanje). Pošta bez pouzdanog zaglavlja računa se kao neprovjerena, a ne kao krivotvorena. "Označite kao pregledano" uklanja oznaku i, kod odgovora o uspjehu ili o nepostojanju podataka, primjenjuje status; pregledani odgovor ne označava se ponovno pri novom pretraživanju ni uz `monitor --reclassify`. Obavijesti o vraćenoj poruci prolaze istu provjeru, a obavijest koja citira `Message-ID` koji je poslao Delistd također se računa kao provjerena; svaka druga za pravu adresu posrednika prijavljuje se kao neprovjerena i briše se samo uz `bounces clear --include-unverified`. Stranica odgovora i `delistd pipeline replies` navode zašto njegov pošiljatelj nije potvrđen.

**Kad vrstu odgovora određujete sami.** Kad klasifikator ne može utvrditi što odgovor znači ("We do not hold any personal data about you", "The data related to the details you provided has been deleted"), otvorite ga iz "Potreban pregled" i na stranici pregleda upotrijebite "Odredite vrstu sami": dovršeno, nema podataka, potreban obrazac, potrebna potvrda ili odbijeno. Vrsta se sprema s punom pouzdanošću, oznake se uklanjaju, novo pretraživanje ili `delistd monitor --reclassify` ne diraju je, a posljednji zahtjev tom posredniku prelazi u odgovarajuću fazu, kao da je odgovor stigao tako klasificiran (odgovor stariji od posljednjeg slanja ne mijenja fazu). CLI radi isto: `delistd pipeline replies --needs-review` ih navodi, a `delistd pipeline review <id> [--type t]` zaključuje jedan.

**Požurnice.** Uz uključen `options.followup` posrednik koji nakon isteka roka nije poslao nikakav odgovor pri sljedećem slanju dobiva požurnicu (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`); u povijesti i izvješću s dokazima prikazuje se pod tim nazivom predloška. Svaki odgovor, uključujući vraćenu ili neklasificiranu poruku, čini sljedeće slanje ponovno običnim zahtjevom, pa klasificirajte odgovore prije sljedećeg ciklusa. Posrednika koji šuti i nakon požurnice ne pita se ponovno do isteka `resend_after_days`; umjesto toga pripremite pritužbu pomoću `delistd complaint`.

**Minimalna pisma.** Uz uključen `options.minimal_details` pisma sadrže samo ime, e-adresu i zemlju, pa očekujte više odgovora tipa "trebamo više podataka da vas pronađemo". Na njih odgovorite ručno i navedite dodatne podatke koje posrednik traži; to je cijena te postavke, a ne propust posrednika.

**Odgovori s druge domene.** Odgovor se s posrednikom povezuje najprije prema domeni pošiljatelja, zatim prema njezinoj poddomeni (`mg.mailer.intelius.com` za `intelius.com`). Pobjeđuje najbliža indeksirana nadređena domena, a zajedničke platforme poput `hubspot.com` nemaju vlastitih poddomena.

Platforma za privatnost ili služba za korisnike (OneTrust, Zendesk, Jira) koja odgovara s vlastite domene povezuje se preko `Message-ID`-ja koji citira u `In-Reply-To` ili `References`: posrednik je onaj čiji je zahtjev nosio taj id. Citirani id samo je način na koji je odgovor pronađen, pa odgovor o uspjehu ili "nemamo podataka" od takvog pošiljatelja i dalje treba uspješan rezultat `dmarc` ili `dkim`, inače se zadržava za pregled.

Kad ništa od toga ne odgovara, `delistd monitor --unmatched` navodi nedavnu poštu koja izgleda kao odgovor (domena platforme za privatnost ili predmet koji upućuje na privatnost), a `delistd monitor --attach <message-id> --broker <id>` sprema jednu takvu poruku pod posrednika kojeg navedete. Na stranici Tijek to je "Neupareni odgovori", zatim "Spremite pod ovog posrednika". Vi ste je pročitali, pa se računa kao provjerena, a njezin vlastiti `Message-ID` čuva se da se sljedeći odgovor platforme u istoj niti poveže sam. Ništa se ne sprema dok je ne pridružite.

I dalje se ne povezuje: odgovor s druge domene koji ne citira ništa naše (mnogi sustavi za zahtjeve prvu potvrdu šalju kao novu nit) i odgovor na zahtjev bez spremljenog `Message-ID`-ja, na primjer onaj koji je označen kao ručno poslan.

**Koji profil dobiva odgovor.** Kad više profila dijeli sandučić, odgovor se pohranjuje pod profil čija je e-poruka nosila `Message-ID` koji odgovor citira (`In-Reply-To` ili `References`). Odgovor koji ne citira nijedan ide profilu koji je tom posredniku zadnji pisao.

**Ograničenja veze.** `monitor` svakom sandučiću daje 30 sekundi za povezivanje, 60 sekundi po IMAP naredbi i ukupno 5 minuta, tako da zaglavljeni poslužitelj ne može zaustaviti pretraživanje.

Status po zahtjevu (poslano, potvrđeno primljeno, potvrđeno, kasni) nalazi se u vašem
sandučiću i SQLite povijesti, a ne u ovom repozitoriju. Samo činjenice o *samom
posredniku* idu u `data/brokers.yaml`. Zašto ovdje nema datoteke sa statusom pregleda,
pogledajte [EU-NOTES.md](../EU-NOTES.md).

Kad ste postupili po odgovoru, premjestite ga iz sandučića (Trash je u redu: može
se poništiti i ništa ovdje ne prazni koš).

## Odgovor → radnja

Klasifikacije odgovaraju `ResponseType` u `internal/inbox/response.go`.

| Odgovor kaže | Vrsta | Radnja |
|---|---|---|
| Brisanje obavljeno / suzbijeno / "više ne držimo vaše podatke" | `success` | nema: arhivirajte poruku |
| "Nema zapisa / nema podudaranja za vas" od pravog posrednika | `no_data_held` (Ne čuva podatke) | nema: i dalje su pravi posrednik, buduće ponovno prikupljanje podataka može vas ponovno navesti |
| "Mi nismo posrednik podataka" / "samo B2B, izvan opsega" | `rejected` | provjerite njegovu politiku privatnosti. Ako nema podataka o osobama osim vlastitih kupaca: uklonite unos iz `data/brokers.yaml`, zatim provjerite donju granicu broja (niže). Ako ima osobe samo u njihovoj poslovnoj ulozi: postavite `b2b: true` i dodajte datiranu bilješku. Ako B2B tvrtka traži da je uklonite s popisa: uklonite je i zabilježite u [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| "Ovo ne obrađujemo e-poštom - upotrijebite naš web-obrazac / portal" | `form_required` | postavite `email: ""`, postavite/osvježite `opt_out_url` na obrazac koji navode, dodajte datirani redak u `notes:` |
| "Držimo podatke samo za zemlju X; prestanite nam slati zahtjeve iz drugih" | - | postavite `countries: [XX]` (ISO kôd) i dodajte datirani redak u `notes:`; umjesto toga uklonite unos ako traže uklanjanje |
| Neće postupiti bez službene osobne isprave | - | najprije odbijte naredbom `delistd pipeline refuse-id <id> --send` (zahtjevi prema GDPR-u i UK GDPR-u). Ako ustraju: postavite `category: requires-id`, dodajte datirani redak u `notes:` (korisnici skupno isključuju ovu kategoriju) |
| Poveznica za potvrdu / identitet na koju treba kliknuti | `confirmation_required` | kliknite je (ili pokrenite `delistd confirm`): bez izmjene podataka. `confirm` otvara samo `https` poveznice na vlastitoj domeni posrednika |
| "Čuvamo samo mobilne oglašivačke ID-ove; pošaljite svoj MAID / IDFA / AAID" | bilo koja (oznaka, a ne vrsta) | Označeno kao "Tražite oglašivački identifikator". Odgovorite pomoću `delistd pipeline reply-adid <id> [--label phone] --send` ili u okviru "Odgovorite oglašivačkim identifikatorom" na stranici pregleda. ID dolazi iz `advertising_ids` profila i šalje se jednom, na vlastitu adresu posrednika. Nikad ga ne stavljajte u predložak zahtjeva ni u `notes:`. Ranije spremljeni odgovori dobivaju oznaku nakon `delistd monitor --reclassify` |
| Povrat / mrtva adresa | `bounced` | `delistd bounces mark <id>`, ili ručno postavite `email: ""` + datiranu bilješku. Nikad ne brišite pravog posrednika zbog povrata: `MarkEmailUnreachable` u `internal/broker/broker.go` postoji da zapis preživi do kasnije radne adrese |
| Odbija na temelju stvarnog zakonskog izuzeća (FCRA / GLBA / DPPA), istinska slijepa ulica | `rejected` | postavite `email: ""`, dodajte datirani redak u `notes:` s navedenom osnovom; zadržite redak (vidi unos `goodhire`) |

Odgovor `no_data_held` ne traži radnju, ali ga prvo provjerite: zahtjev prelazi u "Ne čuva podatke" samo kad je odgovor siguran (najmanje 0,7) i nije označen za pregled. Predmeti poput "not found" ili "no record" sami po sebi ne računaju se kao odbijanja; odlučuje tijelo poruke. Upotrijebite radnju ponovne klasifikacije (`monitor --reclassify`) na starijem odgovoru koji i dalje prikazuje `rejected`, a čita se kao nema zapisa. Uvjetni odgovori i zahtjevi za provjeru identiteta i dalje traže pregled.

Ponovna klasifikacija radi iz pohranjenog teksta, bez dohvaćanja pošte. Razrješava trenutačni zahtjev i zamijenjeni zadatak na čekanju samo kad je najnoviji odgovor siguran, a zadržava novije zahtjeve i zadatke, dovršen ili preskočen rad, ručni napredak postupka, izvorne poruke i bilješke zadataka.

"Ukloniti unos" naspram "isprazniti e-adresu" stvar je prosudbe: brišite kad
tvrtka doista nije posrednik i nema se čemu vratiti; ispraznite uz bilješku kad
je riječ o posredniku do kojeg samo ne možete doći e-poštom ili o slijepoj ulici
koju vrijedi zapamtiti.

## Uređivanje `data/brokers.yaml`

- **Datirane bilješke**: `notes: '<sažetak> (YYYY-MM-DD): <pojedinost, uz citiranje odgovora gdje je korisno>'`. Dodajte na postojeću bilješku umjesto da zamijenite njezinu povijest.
- **Commitovi**: izmjena jednog unosa po commitu gdje je izvedivo, s oznakom `fix(brokers):` ili `chore(brokers):`. Conventional Commits; release-please ih čita.
- **Generirane datoteke**: `site/data/brokers.json` i `site/data/guides.json` proizvodi `delistd guides` i ignorirane su u gitu; Hugo iz njih gradi stranice vodiča (`site/content/brokers/_content.gotmpl`). Ne generirajte ih ponovno zbog izmjene podataka.
- **Donja granica broja**: nakon svakog dodavanja/uklanjanja pokrenite `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, web-stranica i web-stranica za postavljanje svi tvrde "1,400+": držite stvarni broj na 1400 ili više ili ispravite sve njih ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI također pada ispod `MinSaneBrokerCount` (200).
