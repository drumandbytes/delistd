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

**Neprovjereni pošiljatelji.** Zaglavlje `From` može se krivotvoriti, pa se odgovoru koji izgleda kao uspjeh ili "nemamo podataka" vjeruje samo kad je primatelj poslužitelj jamčio za pošiljatelja (`dmarc=pass` ili `dkim=pass` za domenu pošiljatelja) ili odgovor citira `Message-ID` e-poruke koju je Delistd poslao tom posredniku. Inače se sprema, označava "needs review" uz pouzdanost ograničenu na 0,5 i ne pomiče fazu postupka; stranica Pipeline prikazuje ga da ga pročitate. Pošta bez zaglavlja `Authentication-Results` računa se kao neprovjerena, a ne kao krivotvorena. Obavijesti o vraćanju prolaze istu provjeru: obavijest za pravu adresu posrednika bez uspješnog DMARC ili DKIM rezultata prijavljuje se kao neprovjerena i nikad se ne briše automatski.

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
| "Nema zapisa / nema podudaranja za vas" od pravog posrednika | `no_data_held` (No data held) | nema: i dalje su pravi posrednik, buduće ponovno prikupljanje podataka može vas ponovno navesti |
| "Mi nismo posrednik podataka" / "samo B2B, izvan opsega" | `rejected` | uklonite unos iz `data/brokers.yaml`, zatim provjerite donju granicu broja (niže) |
| "Ovo ne obrađujemo e-poštom - upotrijebite naš web-obrazac / portal" | `form_required` | postavite `email: ""`, postavite/osvježite `opt_out_url` na obrazac koji navode, dodajte datirani redak u `notes:` |
| "Držimo podatke samo za zemlju X; prestanite nam slati zahtjeve iz drugih" | - | postavite `countries: [XX]` (ISO kôd) i dodajte datirani redak u `notes:`; umjesto toga uklonite unos ako traže uklanjanje |
| Neće postupiti bez dokumenta s državnom osobnom identifikacijom | - | postavite `category: requires-id`, dodajte datirani redak u `notes:` (korisnici skupno isključuju ovu kategoriju) |
| Poveznica za potvrdu / identitet na koju treba kliknuti | `confirmation_required` | kliknite je (ili pokrenite `delistd confirm`): bez izmjene podataka. `confirm` otvara samo `https` poveznice na vlastitoj domeni posrednika |
| Povrat / mrtva adresa | `bounced` | `delistd mark-bounced <id>`, ili ručno postavite `email: ""` + datiranu bilješku. Nikad ne brišite pravog posrednika zbog povrata: `MarkEmailUnreachable` u `internal/broker/broker.go` postoji da zapis preživi do kasnije radne adrese |
| Odbija na temelju stvarnog zakonskog izuzeća (FCRA / GLBA / DPPA), istinska slijepa ulica | `rejected` | postavite `email: ""`, dodajte datirani redak u `notes:` s navedenom osnovom; zadržite redak (vidi unos `goodhire`) |

Odgovor `no_data_held` ne traži radnju, ali ga prvo provjerite: zahtjev prelazi u "No data held" samo kad je odgovor siguran (najmanje 0,7) i nije označen za pregled. Predmeti poput "not found" ili "no record" sami po sebi ne računaju se kao odbijanja; odlučuje tijelo poruke. Upotrijebite radnju ponovne klasifikacije (`monitor --reclassify`) na starijem odgovoru koji i dalje prikazuje `rejected`, a čita se kao nema zapisa. Uvjetni odgovori i zahtjevi za provjeru identiteta i dalje traže pregled.

Ponovna klasifikacija radi iz pohranjenog teksta, bez dohvaćanja pošte. Razrješava trenutačni zahtjev i zamijenjeni zadatak na čekanju samo kad je najnoviji odgovor siguran, a zadržava novije zahtjeve i zadatke, dovršen ili preskočen rad, ručni napredak postupka, izvorne poruke i bilješke zadataka.

"Ukloniti unos" naspram "isprazniti e-adresu" stvar je prosudbe: brišite kad
tvrtka doista nije posrednik i nema se čemu vratiti; ispraznite uz bilješku kad
je riječ o posredniku do kojeg samo ne možete doći e-poštom ili o slijepoj ulici
koju vrijedi zapamtiti.

## Uređivanje `data/brokers.yaml`

- **Datirane bilješke**: `notes: '<sažetak> (YYYY-MM-DD): <pojedinost, uz citiranje odgovora gdje je korisno>'`. Dodajte na postojeću bilješku umjesto da zamijenite njezinu povijest.
- **Commitovi**: izmjena jednog unosa po commitu gdje je izvedivo, s oznakom `fix(brokers):` ili `chore(brokers):`. Conventional Commits; release-please ih čita.
- **Generirane datoteke**: `site/data/brokers.json` i `site/data/guides.json` proizvodi `delistd guides` i ignorirane su u gitu; Hugo iz njih gradi stranice vodiča (`site/content/brokers/_content.gotmpl`). Ne generirajte ih ponovno zbog izmjene podataka.
- **Donja granica broja**: nakon svakog dodavanja/uklanjanja pokrenite `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, web-stranica i web-stranica za postavljanje svi tvrde "1,300+": držite stvarni broj na 1300 ili više ili ispravite sve njih ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI također pada ispod `MinSaneBrokerCount` (200).
