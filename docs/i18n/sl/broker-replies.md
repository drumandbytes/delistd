<!-- description: Kako ravnati z odgovori posrednikov podatkov na vaše zahteve za izbris: potrditve, preverjanja identitete, zavrnitve in kaj Delistd razvrsti samodejno. -->

# Obravnava odgovorov posrednikov

Kaj storiti, ko posrednik podatkov odgovori na zahtevo za izbris. Večina odgovorov ne zahteva
spremembe v repozitoriju; tisti, ki jo, so dejstva na ravni posrednika, zabeležena v `data/brokers.yaml`.

## Kako odgovori pridejo do vas

Odgovori pristanejo v poštnem predalu, iz katerega ste pošiljali. `delistd monitor` prek IMAP
povleče pošto z domen posrednikov, klasificira vsako (`internal/inbox/classify.go`) in zapiše
vrstice zgodovine in cevovoda; `delistd pipeline` prikaže, kar še potrebuje človeka.
Ročno branje predala je isto delo brez zapisov v zbirko podatkov.

Stanje posamezne zahteve (poslano, potrjeno prejeto, potrjeno, zamujeno) živi v vašem predalu in
zgodovini SQLite; ne v tem repozitoriju. V `data/brokers.yaml` gredo samo dejstva o *samem posredniku*.
Zakaj tu ni datoteke s stanjem pregleda, glejte [EU-NOTES.md](../EU-NOTES.md).

**Nepreverjeni pošiljatelji.** Glavo `From` je mogoče ponarediti, zato se odgovor, ki je videti kot uspeh ali »podatkov ne hranimo«, šteje za zanesljivega le, če je sprejemni strežnik pošiljatelja potrdil (`dmarc=pass` ali `dkim=pass` za domeno pošiljatelja) ali če odgovor citira `Message-ID` e-pošte, ki jo je Delistd poslal temu posredniku. Sicer se shrani, označi kot »potreben pregled« z zaupanjem, omejenim na 0,5, in ne premakne stopnje v cevovodu; stran Pipeline ga prikaže, da ga preberete. Pošta brez glave `Authentication-Results` šteje za nepreverjeno, ne za ponarejeno. Obvestila o nedostavi gredo skozi isti preizkus: obvestilo za naslov pravega posrednika brez uspešnega rezultata DMARC ali DKIM se prijavi kot nepreverjeno in se nikoli samodejno ne počisti.

**Kateri profil dobi odgovor.** Ko si predal deli več profilov, se odgovor uvrsti pod profil, katerega e-pošta je nosila `Message-ID`, ki ga odgovor citira (`In-Reply-To` ali `References`). Odgovor, ki ne citira nobenega, gre profilu, ki je temu posredniku nazadnje pisal.

**Omejitve povezave.** `monitor` vsakemu predalu dovoli 30 sekund za povezavo, 60 sekund na ukaz IMAP in skupaj 5 minut, da obešen strežnik ne more ustaviti pregleda.

Ko odgovor obravnavate, ga premaknite iz predala (koš je v redu: je
povratno in nič tu ne izprazni koša).

## Odgovor → ukrep

Klasifikacije ustrezajo `ResponseType` v `internal/inbox/response.go`.

| Odgovor pravi | Vrsta | Ukrep |
|---|---|---|
| Izbris opravljen / potlačeno / »vaših podatkov ne hranimo več« | `success` | nič: arhivirajte pošto |
| »Ni zapisa / ni ujemanja z vami« pri pravem posredniku | `no_data_held` (No data held) | nič: še vedno je pravi posrednik, prihodnje ponovno zbiranje vas lahko znova uvrsti |
| »Nismo posrednik podatkov« / »samo B2B, ni v obsegu« | `rejected` | odstranite vnos iz `data/brokers.yaml`, nato preverite spodnjo mejo števila (spodaj) |
| »Tega ne obdelujemo po e-pošti - uporabite naš spletni obrazec / portal« | `form_required` | nastavite `email: ""`, nastavite/osvežite `opt_out_url` na obrazec, ki ga navedejo, dodajte datirano vrstico `notes:` |
| »Podatke hranimo samo za državo X; nehajte nam pošiljati zahteve od drugod« | - | nastavite `countries: [XX]` (koda ISO) in dodajte datirano vrstico `notes:`; če zahtevajo odstranitev, raje odstranite vnos |
| Ne ukrepa brez dokumenta z vladno identiteto | - | nastavite `category: requires-id`, dodajte datirano vrstico `notes:` (uporabniki to kategorijo izključijo skupinsko) |
| Potrditvena / identitetna povezava za klik | `confirmation_required` | kliknite jo (ali zaženite `delistd confirm`): brez spremembe podatkov. `confirm` odpre le povezave `https` na lastni domeni posrednika |
| Vrnjena pošta / mrtev naslov | `bounced` | `delistd mark-bounced <id>` ali ročno nastavite `email: ""` + datirano opombo. Zaradi vrnjene pošte nikoli ne brišite pravega posrednika: `MarkEmailUnreachable` v `internal/broker/broker.go` obstaja, da zapis preživi do poznejšega delujočega naslova |
| Zavrne zaradi prave zakonske izjeme (FCRA / GLBA / DPPA), resnična slepa ulica | `rejected` | nastavite `email: ""`, dodajte datirano vrstico `notes:` z navedbo podlage; vrstico obdržite (glejte vnos `goodhire`) |

Odgovor `no_data_held` ne zahteva ukrepa, a ga najprej preverite: zahteva se premakne v »No data held« samo, ko je odgovor zanesljiv (vsaj 0,7) in ni označen za pregled. Zadevne vrstice, kot sta »not found« ali »no record«, same po sebi ne štejejo kot zavrnitve; odloča telo sporočila. Ukrep za ponovno klasifikacijo (`monitor --reclassify`) uporabite pri starejšem odgovoru, ki še vedno kaže `rejected` in se bere kot brez zapisa. Pogojni odgovori in zahteve za preverjanje identitete še vedno potrebujejo pregled.

Ponovna klasifikacija deluje iz shranjenega besedila, brez prenosa pošte. Razreši trenutno zahtevo in preseženo čakajoče delo samo, ko je zadnji odgovor zanesljiv, ter ohrani novejše zahteve in naloge, dokončano ali preskočeno delo, ročni napredek cevovoda, izvirna sporočila in opombe nalog.

»Odstraniti vnos« ali »izprazniti e-pošto« je stvar presoje: izbrišite, ko
podjetje res ni posrednik in ni česa počakati; izpraznite + dodajte
opombo, ko je posrednik, ki ga po e-pošti preprosto ne morete doseči, ali slepa ulica, ki si jo je vredno
zapomniti.

## Urejanje `data/brokers.yaml`

- **Datirane opombe**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Obstoječi opombi dodajte besedilo, namesto da zamenjate njeno zgodovino.
- **Commiti**: kjer je izvedljivo, ena sprememba vnosa na commit, z obsegom `fix(brokers):` ali `chore(brokers):`. Conventional Commits; release-please jih bere.
- **Generirane datoteke**: `site/data/brokers.json` in `site/data/guides.json` ustvari `delistd guides` in so v git-ignore; Hugo iz njiju gradi strani z vodniki (`site/content/brokers/_content.gotmpl`). Ne generirajte ju znova za urejanje podatkov.
- **Meja števila**: po vsakem dodajanju/odstranjevanju zaženite `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, spletna stran in spletna stran z nastavitvijo vsi trdijo »1,300+«: pravo število naj ostane vsaj 1300 ali popravite vse ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI prav tako spodleti pod `MinSaneBrokerCount` (200).
