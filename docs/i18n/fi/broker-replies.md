<!-- description: Miten käsitellä tietovälittäjien vastauksia poistopyyntöihisi: vahvistukset, henkilöllisyystarkistukset, kieltäytymiset ja mitä Delistd luokittelee automaattisesti. -->

# Välittäjien vastausten käsittely

Mitä tehdä, kun tietovälittäjä vastaa poistopyyntöön. Useimmat vastaukset eivät vaadi
muutoksia repositorioon; ne, jotka vaativat, ovat välittäjätason tosiasioita, jotka
kirjataan tiedostoon `data/brokers.yaml`.

## Miten vastaukset tavoittavat sinut

Vastaukset saapuvat postilaatikkoon, josta lähetit. `delistd monitor` hakee
välittäjädomaineista tulevan postin IMAP:lla, luokittelee jokaisen (`internal/inbox/classify.go`)
ja kirjoittaa historia- ja putkirivit; `delistd pipeline` näyttää, mikä vaatii vielä ihmistä.
Postilaatikon lukeminen käsin on sama työ ilman tietokantakirjoituksia.

**Vahvistamattomat lähettäjät.** `From`-otsikko voidaan väärentää, joten vastaukseen, joka vaikuttaa onnistumiselta tai "ei tietoja" -vastaukselta, luotetaan vain, kun vastaanottava palvelin on taannut lähettäjän (`dmarc=pass` tai `dkim=pass` lähettäjän verkkotunnukselle) tai vastaus siteeraa sellaisen sähköpostin `Message-ID`:n, jonka Delistd lähetti kyseiselle välittäjälle. Muuten se tallennetaan, merkitään "needs review" ja sen luottamus rajataan arvoon 0,5, eikä se edistä putken vaihetta; Pipeline-sivu näyttää sen luettavaksesi. Posti, jossa ei ole `Authentication-Results`-otsikkoa, lasketaan vahvistamattomaksi, ei väärennetyksi. Palautusilmoituksille tehdään sama tarkistus: ilmoitus oikeasta välittäjän osoitteesta ilman läpäisevää DMARC- tai DKIM-tulosta raportoidaan vahvistamattomana eikä sitä koskaan tyhjennetä automaattisesti.

**Mille profiilille vastaus kuuluu.** Kun usea profiili jakaa postilaatikon, vastaus arkistoidaan sille profiilille, jonka sähköposti sisälsi siteeratun `Message-ID`:n (`In-Reply-To` tai `References`). Vastaus, joka ei siteeraa mitään, menee profiilille, joka viimeksi lähetti sähköpostia kyseiselle välittäjälle.

**Yhteysrajat.** `monitor` antaa jokaiselle postilaatikolle 30 sekuntia yhdistämiseen, 60 sekuntia IMAP-komentoa kohti ja yhteensä 5 minuuttia, jotta jumittunut palvelin ei voi pysäyttää skannausta.

Pyyntökohtainen tila (lähetetty, kuitattu, vahvistettu, myöhässä) elää postilaatikossasi ja
SQLite-historiassa; ei tässä repositoriossa. Vain *välittäjää itseään* koskevat tosiasiat
kirjataan tiedostoon `data/brokers.yaml`. Katso [EU-NOTES.md](../EU-NOTES.md), miksi
täällä ei ole tarkastustilatiedostoa.

Kun olet käsitellyt vastauksen, siirrä se pois postilaatikosta (roskakori käy: se on
peruttavissa, eikä täällä mikään tyhjennä roskakoria).

## Vastaus → toimenpide

Luokitukset vastaavat `ResponseType`-tyyppiä tiedostossa `internal/inbox/response.go`.

| Vastauksessa sanotaan | Tyyppi | Toimenpide |
|---|---|---|
| Poisto tehty / estolistalla / "emme enää säilytä tietojasi" | `success` | ei mitään: arkistoi viesti |
| "Ei tietuetta / ei täsmäystä sinulle" aidolta välittäjältä | `no_data_held` (No data held) | ei mitään: ne ovat yhä aito välittäjä, tuleva uudelleenkeruu voi listata sinut taas |
| "Emme ole tietovälittäjä" / "vain B2B, ei soveltamisalassa" | `rejected` | poista merkintä tiedostosta `data/brokers.yaml` ja tarkista sitten määrän alaraja (alla) |
| "Emme käsittele tätä sähköpostilla - käytä verkkolomakettamme / portaaliamme" | `form_required` | aseta `email: ""`, aseta/päivitä `opt_out_url` niiden nimeämään lomakkeeseen, lisää päivätty `notes:`-rivi |
| "Säilytämme tietoja vain maasta X; lopettakaa pyyntöjen lähettäminen muualta" | - | aseta `countries: [XX]` (ISO-koodi) ja lisää päivätty `notes:`-rivi; poista merkintä sen sijaan, jos ne pyytävät poistoa |
| Ei toimi ilman viranomaisen myöntämää henkilöllisyysasiakirjaa | - | aseta `category: requires-id`, lisää päivätty `notes:`-rivi (käyttäjät sulkevat tämän kategorian pois joukolla) |
| Napsautettava vahvistus- tai henkilöllisyyslinkki | `confirmation_required` | napsauta sitä (tai aja `delistd confirm`): ei datamuutosta. `confirm` avaa vain `https`-linkkejä välittäjän omalla verkkotunnuksella |
| Palautus / kuollut osoite | `bounced` | `delistd mark-bounced <id>`, tai aseta `email: ""` + päivätty huomautus käsin. Älä koskaan poista aitoa välittäjää palautuksen vuoksi: `MarkEmailUnreachable` tiedostossa `internal/broker/broker.go` on olemassa, jotta tietue säilyy myöhempää toimivaa osoitetta varten |
| Kieltäytyy todellisella lakisääteisellä poikkeuksella (FCRA / GLBA / DPPA), aito umpikuja | `rejected` | aseta `email: ""`, lisää päivätty `notes:`-rivi, jossa mainitaan peruste; säilytä rivi (katso `goodhire`-merkintä) |

`no_data_held`-vastaus ei vaadi toimenpiteitä, mutta tarkista se ensin: pyyntö siirtyy tilaan "No data held" vain, kun vastaus on varma (vähintään 0.7) eikä sitä ole merkitty tarkistettavaksi. Otsikkorivit kuten "not found" tai "no record" eivät yksinään lasketa kieltäytymisiksi; viestin runko ratkaisee. Käytä uudelleenluokittelutoimintoa (`monitor --reclassify`) vanhempaan vastaukseen, joka näyttää yhä `rejected` mutta lukeutuu tietueettomaksi. Ehdolliset vastaukset ja henkilöllisyyden vahvistuspyynnöt vaativat yhä tarkistuksen.

Uudelleenluokittelu toimii tallennetun tekstin pohjalta hakematta postia. Se ratkaisee nykyisen pyynnön ja korvatun odottavan työn vain, kun uusin vastaus on varma, ja säilyttää uudemmat pyynnöt ja tehtävät, valmiit tai ohitetut työt, manuaalisen putken edistymisen, alkuperäiset viestit ja tehtävämuistiinpanot.

"Poista merkintä" vs. "tyhjennä sähköposti" on harkintakysymys: poista, kun
yritys ei aidosti ole välittäjä eikä ole mitään, mihin palata; tyhjennä + huomautus,
kun ne ovat välittäjä, jota et vain tavoita sähköpostilla, tai muistamisen arvoinen umpikuja.

## Tiedoston `data/brokers.yaml` muokkaus

- **Päivätyt huomautukset**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Lisää olemassa olevaan huomautukseen sen historiaa korvaamatta.
- **Commitit**: yhden merkinnän verran muutosta per commit, kun käytännöllistä, scope `fix(brokers):` tai `chore(brokers):`. Conventional Commits; release-please lukee ne.
- **Generoidut tiedostot**: `site/data/brokers.json` ja `site/data/guides.json` tuottaa `delistd guides`, ja ne ovat git-ignoratut; Hugo rakentaa opassivut niistä (`site/content/brokers/_content.gotmpl`). Älä generoi niitä uudelleen datamuutoksen vuoksi.
- **Määrän alaraja**: aja jokaisen lisäyksen/poiston jälkeen `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, verkkosivusto ja verkon asennussivu väittävät kaikki "1 300+": pidä todellinen määrä vähintään 1 300:ssa tai korjaa ne kaikki ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker`-CI epäonnistuu myös alle arvon `MinSaneBrokerCount` (200).
