<!-- description: Miten käsitellä tietovälittäjien vastauksia poistopyyntöihin: vahvistukset, henkilöllisyystarkistukset, kieltäytymiset ja mitä Delistd luokittelee automaattisesti. -->

# Välittäjien vastausten käsittely

Mitä tehdä, kun tietovälittäjä vastaa poistopyyntöön. Useimmat vastaukset eivät vaadi
muutoksia repositorioon; ne, jotka vaativat, ovat välittäjää koskevia tosiasioita, jotka
kirjataan tiedostoon `data/brokers.yaml`.

## Miten vastaukset tulevat perille

Vastaukset saapuvat postilaatikkoon, josta lähetitte. `delistd monitor` hakee
välittäjien verkkotunnuksista tulevan postin IMAP:lla, luokittelee jokaisen viestin (`internal/inbox/classify.go`)
ja kirjoittaa historia- ja pipeline-rivit; `delistd pipeline` näyttää, mikä vaatii vielä ihmistä.
Postilaatikon lukeminen käsin on sama työ ilman tietokantakirjauksia.

Pyyntökohtainen tila (lähetetty, kuitattu, vahvistettu, myöhässä) on postilaatikossanne ja
SQLite-historiassa, ei tässä repositoriossa. Vain *välittäjää itseään* koskevat tosiasiat
kirjataan tiedostoon `data/brokers.yaml`. [EU-NOTES.md](../EU-NOTES.md) kertoo, miksi
täällä ei ole tarkastustilatiedostoa.

**Vahvistamattomat lähettäjät.** `From`-otsake voidaan väärentää, joten vastaukseen, joka vaikuttaa onnistumiselta tai ”ei tietoja” -vastaukselta, luotetaan vain, kun vastaanottava palvelin on taannut lähettäjän (`dmarc=pass` tai `dkim=pass` lähettäjän verkkotunnukselle) tai vastaus siteeraa sellaisen sähköpostin `Message-ID`:tä, jonka Delistd lähetti kyseiselle välittäjälle. Muuten se jää odottamaan: se tallennetaan merkinnällä ”Vaatii tarkistuksen” ja sen luottamusarvo rajataan arvoon 0,5, eikä pyynnön tila muutu; Putki-sivu näyttää sen luettavaksenne. `Authentication-Results`-otsakkeeseen luotetaan vain, kun sen authserv-id vastaa postilaatikon isännän verkkotunnusta, tunnettua palveluntarjoajaa tai asetusta `inbox.auth_server_id`, ja DKIM-allekirjoituksen on oltava lähettäjän verkkotunnuksen tekemä (`header.d`; `header.i` vain varavaihtoehtona; relaxed-kohdistus). Posti, jossa ei ole luotettua otsaketta, katsotaan vahvistamattomaksi, ei väärennetyksi. ”Merkitse tarkistetuksi” poistaa merkinnän ja ottaa onnistumis- tai ei tietoja -vastauksen tilan käyttöön; tarkistettua vastausta ei merkitä uudelleen uudelleenskannauksessa eikä komennolla `monitor --reclassify`. Palautusilmoituksille tehdään sama tarkistus, ja myös palautus, joka siteeraa Delistdin lähettämää `Message-ID`:tä, katsotaan vahvistetuksi; muut välittäjän oikeaa osoitetta koskevat palautukset raportoidaan vahvistamattomina ja tyhjennetään vain komennolla `bounces clear --include-unverified`. Vastauksen sivu ja `delistd pipeline replies` kertovat, miksi sen lähettäjää ei vahvistettu.

**Vastauksen tyypin asettaminen itse.** Kun luokittelija ei pysty päättelemään, mitä vastaus tarkoittaa (”We do not hold any personal data about you”, ”The data related to the details you provided has been deleted”), avatkaa se ”Vaatii tarkistuksen” -luettelosta ja käyttäkää tarkistussivun toimintoa ”Aseta tyyppi itse”: valmis, ei tietoja, lomake vaaditaan, vahvistus vaaditaan tai hylätty. Tyyppi tallennetaan täydellä luottamusarvolla, merkinnät poistuvat, uudelleenskannaus tai `delistd monitor --reclassify` ei koske siihen, ja välittäjän uusin pyyntö siirtyy vastaavaan vaiheeseen aivan kuin vastaus olisi alun perin luokiteltu niin (uusinta lähetystä vanhempi vastaus ei muuta vaihetta). Komentorivillä sama tehdään näin: `delistd pipeline replies --needs-review` luettelee vastaukset ja `delistd pipeline review <id> [--type t]` ratkaisee yhden.

**Muistutuskirjeet.** Kun `options.followup` on päällä, välittäjä, jolta ei ole määräajan jälkeen tullut mitään vastausta, saa seuraavalla lähetyksellä muistutuskirjeen (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`); se näkyy historiassa ja todisteraportissa tällä pohjan nimellä. Mikä tahansa vastaus, myös palautus tai luokittelematon viesti, tekee seuraavasta lähetyksestä jälleen tavallisen pyynnön, joten luokitelkaa vastaukset ennen seuraavaa kierrosta. Välittäjältä, joka vaikenee muistutuksenkin jälkeen, ei kysytä uudelleen ennen kuin `resend_after_days` on kulunut; laatikaa sen sijaan valitus komennolla `delistd complaint`.

**Suppeat kirjeet.** Kun `options.minimal_details` on päällä, kirjeissä on vain nimi, sähköpostiosoite ja maa, joten varaudu siihen, että ”tarvitsemme lisätietoja löytääksemme Teidät” -vastauksia tulee enemmän. Vastatkaa niihin käsin ja antakaa välittäjän pyytämä lisätieto; tämä on asetuksen tarkoitettu vaihtokauppa, ei välittäjän virhe.

**Vastaukset toisesta verkkotunnuksesta.** Vastaus yhdistetään välittäjään ensin lähettäjän verkkotunnuksen ja sitten sen aliverkkotunnuksen perusteella (`mg.mailer.intelius.com` kuuluu verkkotunnukselle `intelius.com`). Lähin indeksoitu ylempi verkkotunnus voittaa, eivätkä jaetut alustat, kuten `hubspot.com`, omista aliverkkotunnuksia.

Omasta verkkotunnuksestaan vastaava tietosuoja-alusta tai asiakastukijärjestelmä (OneTrust, Zendesk, Jira) yhdistetään sen `Message-ID`:n kautta, jota se siteeraa otsakkeessa `In-Reply-To` tai `References`: välittäjä on se, jonka pyynnössä kyseinen tunniste oli. Siteerattu tunniste kertoo vain, miten vastaus löytyi, joten tällaisen lähettäjän onnistumis- tai ”ei tietoja” -vastaus vaatii silti läpäisevän `dmarc`- tai `dkim`-tuloksen, tai se jää odottamaan tarkistusta.

Kun mikään näistä ei täsmää, `delistd monitor --unmatched` luettelee viimeaikaisen postin, joka näyttää vastaukselta (tietosuoja-alustan verkkotunnus tai tietosuojaan viittaava aihe), ja `delistd monitor --attach <message-id> --broker <id>` kirjaa yhden niistä nimeämällenne välittäjälle. Olette lukenut sen itse, joten se katsotaan taatuksi, ja sen oma `Message-ID` säilytetään, jotta alustan seuraava vastaus samassa ketjussa täsmää itsestään. Mitään ei tallenneta ennen kuin liitätte viestin.

Edelleen yhdistämättä jäävät: toisesta verkkotunnuksesta tuleva vastaus, joka ei siteeraa mitään meidän lähettämäämme (monet tikettijärjestelmät lähettävät ensimmäisen kuittauksensa uutena ketjuna), sekä vastaus pyyntöön, jolle ei ole tallennettu `Message-ID`:tä, esimerkiksi käsin lähetetyksi merkittyyn pyyntöön.

**Mille profiilille vastaus kuuluu.** Kun usea profiili jakaa postilaatikon, vastaus kirjataan sille profiilille, jonka sähköpostissa oli vastauksen siteeraama `Message-ID` (`In-Reply-To` tai `References`). Vastaus, joka ei siteeraa mitään, menee profiilille, joka on viimeksi lähettänyt sähköpostia kyseiselle välittäjälle.

**Yhteysrajat.** `monitor` antaa jokaiselle postilaatikolle 30 sekuntia yhteyden muodostamiseen, 60 sekuntia IMAP-komentoa kohti ja yhteensä 5 minuuttia, jotta jumittunut palvelin ei voi pysäyttää skannausta.

Kun olette käsitellyt vastauksen, siirtäkää se pois saapuneista (roskakori käy: siirron voi perua,
eikä mikään täällä tyhjennä roskakoria).

## Vastaus → toimenpide

Luokitukset vastaavat `ResponseType`-tyyppiä tiedostossa `internal/inbox/response.go`.

| Vastauksessa sanotaan | Tyyppi | Toimenpide |
|---|---|---|
| Poisto tehty / estolistalla / ”emme enää säilytä tietojanne” | `success` | ei mitään: arkistoikaa viesti |
| ”Ei tietuetta / ei osumaa” aidolta välittäjältä | `no_data_held` (Ei tietoja säilytetty) | ei mitään: se on yhä aito välittäjä, ja myöhempi uudelleenkeruu voi listata Teidät taas |
| ”Emme ole tietovälittäjä” / ”vain B2B, ei soveltamisalassa” | `rejected` | tarkistakaa yrityksen tietosuojaseloste. Jos sillä ei ole tietoja muista ihmisistä kuin omista asiakkaistaan: poistakaa merkintä tiedostosta `data/brokers.yaml` ja tarkistakaa sitten määrän alaraja (alla). Jos se säilyttää ihmisiä vain heidän työroolissaan: asettakaa `b2b: true` ja lisätkää päivätty huomautus. Jos B2B-yritys pyytää poistoa luettelosta: poistakaa se ja kirjatkaa se tiedostoon [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| ”Emme käsittele tätä sähköpostitse - käyttäkää verkkolomakettamme / portaaliamme” | `form_required` | asettakaa `email: ""`, asettakaa/päivittäkää `opt_out_url` välittäjän nimeämään lomakkeeseen, lisätkää päivätty `notes:`-rivi |
| ”Säilytämme vain maan X tietoja; lopettakaa pyyntöjen lähettäminen muualta” | - | asettakaa `countries: [XX]` (ISO-koodi) ja lisätkää päivätty `notes:`-rivi; poistakaa merkintä sen sijaan, jos välittäjä pyytää poistamista |
| Ei toimi ilman viranomaisen myöntämää henkilöllisyysasiakirjaa | - | kieltäytykää ensin komennolla `delistd pipeline refuse-id <id> --send` (GDPR- ja UK GDPR -pyynnöt). Jos he pitävät vaatimuksesta kiinni: asettakaa `category: requires-id`, lisätkää päivätty `notes:`-rivi (käyttäjät sulkevat tämän luokan pois kerralla) |
| Napsautettava vahvistus- tai henkilöllisyyslinkki | `confirmation_required` | napsauttakaa sitä (tai ajakaa `delistd confirm`): ei datamuutosta. `confirm` avaa vain `https`-linkkejä välittäjän omalla verkkotunnuksella |
| ”Säilytämme vain mobiilimainostunnuksia; lähettäkää MAID / IDFA / AAID” | mikä tahansa (merkintä, ei tyyppi) | Merkitään ”Pyytää mainostunnusta”. Vastatkaa komennolla `delistd pipeline reply-adid <id> [--label phone] --send` tai tarkistussivun ”Vastaa mainostunnuksella” -kentällä. Tunnus tulee profiilin kentästä `advertising_ids` ja lähetetään kerran, välittäjän omaan osoitteeseen. Älkää koskaan lisätkö sitä pyyntöpohjaan tai `notes:`-kenttään. Aiemmin tallennetut vastaukset saavat merkinnän komennon `delistd monitor --reclassify` jälkeen |
| Palautus / toimimaton osoite | `bounced` | `delistd bounces mark <id>`, tai asettakaa käsin `email: ""` + päivätty huomautus. Älkää koskaan poistako aitoa välittäjää palautuksen vuoksi: `MarkEmailUnreachable` tiedostossa `internal/broker/broker.go` on olemassa, jotta tietue säilyy myöhempää toimivaa osoitetta varten |
| Kieltäytyy todellisen lakisääteisen poikkeuksen nojalla (FCRA / GLBA / DPPA), aito umpikuja | `rejected` | asettakaa `email: ""`, lisätkää päivätty `notes:`-rivi, jossa mainitaan peruste; säilyttäkää rivi (katsokaa `goodhire`-merkintä) |

`no_data_held`-vastaus ei vaadi toimenpiteitä, mutta tarkistakaa se ensin: pyyntö siirtyy tilaan ”Ei tietoja säilytetty” vain, kun vastauksen luottamusarvo on riittävä (vähintään 0.7) eikä sitä ole merkitty tarkistettavaksi. Aiherivit kuten ”not found” tai ”no record” eivät yksinään merkitse kieltäytymistä; viestin runko ratkaisee. Käyttäkää uudelleenluokittelua (`monitor --reclassify`) vanhempaan vastaukseen, jonka tyyppi on yhä `rejected` mutta jonka sisältö on ”ei tietuetta”. Ehdolliset vastaukset ja henkilöllisyyden varmentamispyynnöt vaativat edelleen tarkistuksen.

Uudelleenluokittelu toimii tallennetun tekstin pohjalta hakematta postia. Se ratkaisee nykyisen pyynnön ja korvatut odottavat työt vain, kun uusimman vastauksen luottamusarvo on riittävä, ja säilyttää uudemmat pyynnöt ja tehtävät, valmiit tai ohitetut työt, käsin tehdyn pipeline-etenemisen, alkuperäiset viestit ja tehtävien muistiinpanot.

”Poistakaa merkintä” vai ”tyhjentäkää sähköposti” on harkintakysymys: poistakaa, kun
yritys ei aidosti ole välittäjä eikä siihen ole syytä palata; tyhjentäkää ja lisätkää huomautus,
kun kyse on välittäjästä, jota ei vain tavoita sähköpostitse, tai muistamisen arvoisesta umpikujasta.

## Tiedoston `data/brokers.yaml` muokkaus

- **Päivätyt huomautukset**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Lisätkää teksti olemassa olevan huomautuksen perään korvaamatta sen historiaa.
- **Commitit**: mahdollisuuksien mukaan yhden merkinnän muutos per commit, scope `fix(brokers):` tai `chore(brokers):`. Conventional Commits; release-please lukee ne.
- **Generoidut tiedostot**: `site/data/brokers.json` ja `site/data/guides.json` tuottaa `delistd guides`, ja git ohittaa ne; Hugo rakentaa opassivut niistä (`site/content/brokers/_content.gotmpl`). Älkää generoiko niitä uudelleen datamuutoksen vuoksi.
- **Määrän alaraja**: ajakaa jokaisen lisäyksen tai poiston jälkeen `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, verkkosivusto ja verkon käyttöönottosivu ilmoittavat ”1,400+”: pitäkää todellinen määrä vähintään 1 400:ssa tai korjatkaa ne kaikki ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker`-CI epäonnistuu myös alle arvon `MinSaneBrokerCount` (200).
