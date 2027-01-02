<!-- description: Kako ravnati z odgovori posrednikov podatkov na vaše zahteve za izbris: potrditve, preverjanja identitete, zavrnitve in kaj Delistd razvrsti samodejno. -->

# Obravnava odgovorov posrednikov

Kaj storiti, ko posrednik podatkov odgovori na zahtevo za izbris. Večina odgovorov ne zahteva
spremembe v repozitoriju; tisti, ki jo, so dejstva na ravni posrednika, zabeležena v `data/brokers.yaml`.

## Kako odgovori pridejo do vas

Odgovori pristanejo v nabiralniku, iz katerega ste pošiljali. `delistd monitor` prek IMAP
povleče pošto z domen posrednikov, klasificira vsako (`internal/inbox/classify.go`) in zapiše
vrstice zgodovine in poteka; `delistd pipeline` prikaže, kar še potrebuje človeka.
Ročno branje nabiralnika je isto delo brez zapisov v zbirko podatkov.

Stanje posamezne zahteve (poslano, potrjeno prejeto, potrjeno, zamujeno) živi v vašem nabiralniku in
zgodovini SQLite; ne v tem repozitoriju. V `data/brokers.yaml` gredo samo dejstva o *samem posredniku*.
Zakaj tu ni datoteke s stanjem pregleda, glejte [EU-NOTES.md](../EU-NOTES.md).

**Nepreverjeni pošiljatelji.** Glavo `From` je mogoče ponarediti, zato se odgovoru, ki je videti kot uspeh ali »podatkov ne hranimo«, zaupa le, če je prejemni strežnik jamčil za pošiljatelja (`dmarc=pass` ali `dkim=pass` za domeno pošiljatelja) ali če odgovor citira `Message-ID` e-pošte, ki jo je Delistd poslal temu posredniku. Sicer se zadrži: shrani se z oznako »Potreben pregled« in zanesljivostjo, omejeno na 0,5, stanje zahteve pa se ne spremeni; stran Potek ga prikaže, da ga preberete. Glavi `Authentication-Results` se verjame le, če se njen authserv-id ujema z domeno gostitelja nabiralnika, z znanim ponudnikom ali z `inbox.auth_server_id`, DKIM pa mora podpisati domena pošiljatelja (`header.d`; `header.i` samo kot rezerva; sproščena poravnava). Pošta brez zaupanja vredne glave šteje za nepreverjeno, ne za ponarejeno. »Označite kot pregledano« odstrani oznako in pri odgovoru o uspehu ali o tem, da podatkov ni, uveljavi stanje; pregledanega odgovora ponovni pregled ali `monitor --reclassify` ne označi znova. Obvestila o vrnjeni pošti gredo skozi isto preverjanje, vrnjeno sporočilo, ki citira `Message-ID`, ki ga je poslal Delistd, pa prav tako šteje za preverjeno; vsako drugo za naslov pravega posrednika se sporoči kot nepreverjeno in počisti le s `bounces clear --include-unverified`. Stran odgovora in `delistd pipeline replies` navajata, zakaj njegov pošiljatelj ni bil preverjen.

**Vrsto odgovora določite sami.** Kadar klasifikator ne more ugotoviti, kaj odgovor pomeni (»We do not hold any personal data about you«, »The data related to the details you provided has been deleted«), ga odprite iz »Potreben pregled« in na strani za pregled uporabite »Vrsto nastavite sami«: dokončano, podatki se ne hranijo, potreben obrazec, potrebna potrditev ali zavrnjeno. Vrsta se shrani s polno zanesljivostjo, oznake se odstranijo, ponovni pregled ali `delistd monitor --reclassify` je ne spremeni, zadnja zahteva posredniku pa se premakne na ustrezno stopnjo, enako kot če bi odgovor prispel tako razvrščen (odgovor, starejši od zadnjega pošiljanja, stopnje ne spremeni). CLI naredi isto: `delistd pipeline replies --needs-review` jih našteje, `delistd pipeline review <id> [--type t]` pa enega zaključi.

**Opomini.** Ko je `options.followup` vklopljen, posrednik, ki po izteku roka ni poslal nobenega odgovora, ob naslednjem pošiljanju dobi opomin (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`); v zgodovini in poročilu o dokazih je prikazan pod tem imenom predloge. Vsak odgovor, tudi vrnjeno ali nerazvrščeno sporočilo, povzroči, da je naslednje pošiljanje spet običajna zahteva, zato odgovore razvrstite pred naslednjim ciklom. Posrednika, ki po opominu še vedno molči, Delistd ne vpraša znova do `resend_after_days`; namesto tega pripravite pritožbo z `delistd complaint`.

**Minimalna pisma.** Ko je `options.minimal_details` vklopljen, pisma vsebujejo samo ime, e-pošto in državo, zato pričakujte več odgovorov »potrebujemo več podatkov, da vas najdemo«. Nanje odgovorite ročno z dodatnim podatkom, ki ga posrednik zahteva; to je pričakovana cena te nastavitve, ne napaka posrednika.

**Odgovori z druge domene.** Odgovor se s posrednikom poveže najprej po domeni pošiljatelja, nato po njeni poddomeni (`mg.mailer.intelius.com` za `intelius.com`). Zmaga najbližja indeksirana nadrejena domena, skupne platforme, kot je `hubspot.com`, pa si ne lastijo nobene poddomene.

Platforma za zasebnost ali služba za pomoč (OneTrust, Zendesk, Jira), ki odgovarja s svoje domene, se poveže prek `Message-ID`, ki ga citira v `In-Reply-To` ali `References`: posrednik je tisti, čigar zahteva je nosila ta id. Citirani id pove le, kako je bil odgovor najden, zato odgovor o uspehu ali »podatkov ne hranimo« od takega pošiljatelja še vedno potrebuje uspešen rezultat `dmarc` ali `dkim`, sicer se zadrži za pregled.

Kadar se nič od tega ne ujema, `delistd monitor --unmatched` našteje nedavno pošto, ki je videti kot odgovor (domena platforme za zasebnost ali zadeva, ki diši po zasebnosti), `delistd monitor --attach <message-id> --broker <id>` pa eno sporočilo uvrsti pod posrednika, ki ga navedete. Na strani Potek je to Nepovezani odgovori, nato Uvrstite pod tega posrednika. Prebrali ste ga vi, zato šteje, kot da je zanj nekdo jamčil, njegov `Message-ID` pa se shrani, tako da se naslednji odgovor platforme v isti niti poveže sam. Dokler sporočila ne pripnete, se nič ne shrani.

Še vedno se ne poveže: odgovor z druge domene, ki ne citira ničesar našega (številni sistemi za zahtevke prvo potrdilo pošljejo kot novo nit), in odgovor na zahtevo brez shranjenega `Message-ID`, na primer ročno označeno kot poslano.

**Kateri profil dobi odgovor.** Ko si nabiralnik deli več profilov, se odgovor uvrsti pod profil, katerega e-pošta je nosila `Message-ID`, ki ga odgovor citira (`In-Reply-To` ali `References`). Odgovor, ki ne citira nobenega, gre profilu, ki je temu posredniku nazadnje pisal.

**Omejitve povezave.** `monitor` vsakemu nabiralniku dovoli 30 sekund za povezavo, 60 sekund na ukaz IMAP in skupaj 5 minut, da obešen strežnik ne more ustaviti pregleda.

Ko odgovor obravnavate, ga premaknite iz nabiralnika (koš je v redu: je
povratno in nič tu ne izprazni koša).

## Odgovor → ukrep

Klasifikacije ustrezajo `ResponseType` v `internal/inbox/response.go`.

| Odgovor pravi | Vrsta | Ukrep |
|---|---|---|
| Izbris opravljen / izključeno iz prikaza / »vaših podatkov ne hranimo več« | `success` | nič: arhivirajte pošto |
| »Ni zapisa / ni ujemanja z vami« pri pravem posredniku | `no_data_held` (Podatki se ne hranijo) | nič: še vedno je pravi posrednik, prihodnje ponovno zbiranje vas lahko znova uvrsti |
| »Nismo posrednik podatkov« / »samo B2B, ni v obsegu« | `rejected` | preverite njegov pravilnik o zasebnosti. Če nima podatkov o ljudeh razen lastnih strank: odstranite vnos iz `data/brokers.yaml`, nato preverite spodnjo mejo števila (spodaj). Če hrani ljudi samo v njihovi službeni vlogi: nastavite `b2b: true` in dodajte opombo z datumom. Če podjetje B2B prosi za umik s seznama: odstranite ga in zabeležite v [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| »Tega ne obdelujemo po e-pošti - uporabite naš spletni obrazec / portal« | `form_required` | nastavite `email: ""`, nastavite/osvežite `opt_out_url` na obrazec, ki ga navedejo, dodajte datirano vrstico `notes:` |
| »Podatke hranimo samo za državo X; nehajte nam pošiljati zahteve od drugod« | - | nastavite `countries: [XX]` (koda ISO) in dodajte datirano vrstico `notes:`; če zahtevajo odstranitev, raje odstranite vnos |
| Ne ukrepa brez uradnega osebnega dokumenta | - | najprej zavrnite z ukazom `delistd pipeline refuse-id <id> --send` (zahteve po GDPR in UK GDPR). Če vztrajajo: nastavite `category: requires-id`, dodajte datirano vrstico `notes:` (uporabniki to kategorijo izključijo skupinsko) |
| Potrditvena / identitetna povezava za klik | `confirmation_required` | kliknite jo (ali zaženite `delistd confirm`): brez spremembe podatkov. `confirm` odpre le povezave `https` na lastni domeni posrednika |
| »Hranimo samo mobilne oglaševalske ID-je; pošljite svoj MAID / IDFA / AAID« | katera koli (oznaka, ne vrsta) | Označeno z »Zahteva oglaševalski identifikator«. Odgovorite z `delistd pipeline reply-adid <id> [--label phone] --send` ali v polju »Odgovori z oglaševalskim identifikatorjem« na strani za pregled. ID pride iz `advertising_ids` profila in gre enkrat, na posrednikov lastni naslov. Nikoli ga ne vpisujte v predlogo zahteve ali v `notes:`. Prej shranjeni odgovori dobijo oznako po `delistd monitor --reclassify` |
| Vrnjena pošta / mrtev naslov | `bounced` | `delistd bounces mark <id>` ali ročno nastavite `email: ""` + datirano opombo. Zaradi vrnjene pošte nikoli ne brišite pravega posrednika: `MarkEmailUnreachable` v `internal/broker/broker.go` obstaja, da zapis preživi do poznejšega delujočega naslova |
| Zavrne zaradi prave zakonske izjeme (FCRA / GLBA / DPPA), resnična slepa ulica | `rejected` | nastavite `email: ""`, dodajte datirano vrstico `notes:` z navedbo podlage; vrstico obdržite (glejte vnos `goodhire`) |

Odgovor `no_data_held` ne zahteva ukrepa, a ga najprej preverite: zahteva se premakne v »Podatki se ne hranijo« samo, ko je odgovor zanesljiv (vsaj 0,7) in ni označen za pregled. Zadevne vrstice, kot sta »not found« ali »no record«, same po sebi ne štejejo kot zavrnitve; odloča telo sporočila. Ukrep za ponovno klasifikacijo (`monitor --reclassify`) uporabite pri starejšem odgovoru, ki še vedno kaže `rejected` in se bere kot brez zapisa. Pogojni odgovori in zahteve za preverjanje identitete še vedno potrebujejo pregled.

Ponovna klasifikacija deluje iz shranjenega besedila, brez prenosa pošte. Razreši trenutno zahtevo in preseženo čakajoče delo samo, ko je zadnji odgovor zanesljiv, ter ohrani novejše zahteve in naloge, dokončano ali preskočeno delo, ročni napredek poteka, izvirna sporočila in opombe nalog.

»Odstraniti vnos« ali »izprazniti e-pošto« je stvar presoje: izbrišite, ko
podjetje res ni posrednik in ni česa počakati; izpraznite + dodajte
opombo, ko je posrednik, ki ga po e-pošti preprosto ne morete doseči, ali slepa ulica, ki si jo je vredno
zapomniti.

## Urejanje `data/brokers.yaml`

- **Datirane opombe**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Obstoječi opombi dodajte besedilo, namesto da zamenjate njeno zgodovino.
- **Commiti**: kjer je izvedljivo, ena sprememba vnosa na commit, z obsegom `fix(brokers):` ali `chore(brokers):`. Conventional Commits; release-please jih bere.
- **Generirane datoteke**: `site/data/brokers.json` in `site/data/guides.json` ustvari `delistd guides` in so v git-ignore; Hugo iz njiju gradi strani z vodniki (`site/content/brokers/_content.gotmpl`). Ne generirajte ju znova za urejanje podatkov.
- **Meja števila**: po vsakem dodajanju/odstranjevanju zaženite `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, spletna stran in spletna stran z nastavitvijo vsi trdijo »1,400+«: pravo število naj ostane vsaj 1400 ali popravite vse ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI prav tako spodleti pod `MinSaneBrokerCount` (200).
