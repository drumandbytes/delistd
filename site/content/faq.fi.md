---
title: "Kysymykset ja vastaukset"
description: "Selkeät vastaukset Delistdistä: mitä se tekee, mitä se vaatii Teiltä, minne tietonne päätyvät, mitä välittäjiltä voi odottaa ja mitä kannattaa valmistella maksulliseen asennusistuntoon."
---

## Perusasiat

### Mitä Delistd tekee?

Se lähettää tietojen poistopyyntöjä listansa tietovälittäjille omasta sähköpostitilistänne, asuinpaikkanne mukaan muotoiltuina (GDPR:n 17 artikla EU:ssa, Yhdistyneessä kuningaskunnassa ja ETA-alueella; CCPA Kaliforniassa). Se lukee vastaukset, lajittelee ne ja kertoo, mitkä vaativat Teiltä jotain. Se pitää kirjaa siitä, mitä on lähetetty ja milloin.

### Onko se todella ilmainen?

Kyllä. Työkalu, tietovälittäjälista ja dokumentaatio ovat MIT-lisensoituja. [Maksullista asennusapua](/fi/support/) on niille, jotka eivät halua tehdä kaikkea yksin, eikä mitään työkalun osaa ole varattu vain asiakkaille.

### Minne tietoni menevät?

Tietonne pysyvät omalla tietokoneellanne, kunnes lähetätte ne välittäjälle. Pyynnöt lähtevät sähköpostitililtänne välittäjille. Delistd-projektille ei lähde mitään: ei tiliä, ei synkronointia, ei telemetriaa. [Tietosuojasivulla](/fi/privacy/) on lisätietoja.

### Tarvitseeko minun olla tekninen?

Ei. [Vaiheittainen opas](/docs/) on kirjoitettu ihmisille, jotka eivät ole koskaan käyttäneet komentoriviä, ja siihen menee noin 15 minuuttia. Jos haluatte jonkun avuksenne, katsokaa [maksullinen asennusapu](/fi/support/).

## Mitä tarvitaan

### Mitä tarvitsen?

Tietokoneen, jossa on macOS, Windows tai Linux (Delistd ei ole puhelinsovellus), sähköpostiosoitteen, josta lähettää, sekä nimenne ja mieluiten postiosoitteenne, koska välittäjät yhdistävät pyynnöt tietueisiin niiden avulla.

### Miksi sovelluskohtainen salasana eikä tavallinen salasanani?

Sovelluskohtainen salasana on erillinen 16-merkkinen salasana, jonka palveluntarjoajanne luo yhtä sovellusta varten. Sillä voi vain lähettää ja lukea sähköpostia, ja voitte poistaa sen milloin tahansa. Varsinaista salasanaanne ei koskaan anneta Delistdille. Gmail, iCloud ja Fastmail toimivat näin; Outlook.com, Hotmail ja Live käyttävät Microsoft-kirjautumista; Proton Mail tarvitsee Bridge-sovelluksensa.

### Pitäisikö käyttää pääsähköpostiosoitettani?

Voitte, mutta poistopyyntöjä varten erikseen luotu osoite pitää vastaukset ja mahdollisen uuden roskapostin poissa pääpostilaatikostanne. Suosittelemme sellaista, ja luomme sen kanssanne asennusistunnossa, jos haluatte.

### En halua antaa millekään työkalulle pääsyä sähköpostiini.

Käyttäkää silloin vaihtoehtoa "lähetä itse". Delistd valmistelee jokaisen sähköpostin, ja Te lähetätte sen omasta sähköpostisovelluksestanne ja merkitsette sen lähetetyksi. Se on hitaampaa, minkä vuoksi monet lähettävät muutaman käsin ja antavat Delistdin lähettää loput.

## Mitä odottaa

### Poistavatko tietovälittäjät kaiken?

Eivät kaikki, eikä kukaan voi luvata niiden tekevän niin. Jotkin toimivat nopeasti, jotkin pyytävät lomaketta tai henkilöllisyystodistusta, jotkin eivät vastaa koskaan. Delistd kirjaa, mitä kukin vastasi, ja lähettää pyynnön uudelleen aikataulun mukaan, koska välittäjät listaavat ihmisiä uudelleen. Jos välittäjä ei noudata määräaikaa, vientiraportti on todisteenne tietosuojaviranomaiselle tehtävää valitusta varten. Katsokaa [kun välittäjä sivuuttaa Teidät](/fi/guides/when-a-broker-ignores-you/).

### Kuinka kauan se kestää?

GDPR:n mukaan välittäjän on vastattava kuukauden kuluessa, ja määräaikaa voidaan monimutkaisissa tapauksissa jatkaa. Kalifornian laki sallii 45 päivää. Vastauksia saapuu viikkojen kuluessa, joten varautukaa lähettämään pyyntöjä uudelleen.

### Selvittääkö Delistd, missä tietoni ovat?

Ei. Se lähettää pyyntöjä niille luettelonsa välittäjille, jotka vastaavat maatanne ja asetuksianne. Se ei etsi tietojanne verkosta eikä tiedä, millä välittäjillä niitä on. Moni vastaa siksi, ettei sillä ole mitään, ja jokainen niistä on silloin nähnyt kirjeenne tiedot. Ennen ensimmäistä lähetystä se näyttää, kuinka monta yritystä se koskee, ja antaa Teidän rajata joukkoa. Se ei voi varmistaa, että välittäjä todella poisti jotain, vain kirjata sen vastauksen.

## Lista ja kirjeet

### Montako tietovälittäjää listassa on?

Yli 1 400. Kun koko luettelo on valittuna, Delistd lähettää sähköpostia yli 750 välittäjälle ja linkittää opt-out-lomakkeen yli 200 muulle; ne täytätte itse. Useimmat muut käsittelevät vain muiden maiden tietoja tai tunnistavat ihmiset vain evästeen tai laitetunnisteen perusteella, joten nimellä tehty pyyntö ei löydä mitään. Pienempi, käsin tarkistettu yli 300 välittäjän lista on käytettävissä komennolla `send --list verified`. [Välittäjähakemisto](/fi/brokers/) näyttää ne kaikki.

### Mikä kirje lähetetään?

Maanne mukainen: GDPR-kirje EU:ssa, ETA:ssa ja Yhdistyneessä kuningaskunnassa, muualla valitsemanne pohja. Kalifornialla ja Coloradolla on omat kirjeensä (CCPA ja Colorado Privacy Act), ja jokainen niistä 20 maasta, joilla on oma tietosuojalaki, Brasiliasta, Meksikosta ja Argentiinasta Japaniin, Turkkiin, Saudi-Arabiaan ja Singaporeen, saa oman lakinsa mukaisen kirjeen. Katsokaa [kirjeet ja viranomaiset](/templates/).

### Mitä kieliä tuetaan?

Käyttöliittymä on saatavilla 35 kielellä. GDPR-kirjeet lähtevät välittäjän kielellä, jos käännös on olemassa (24 kieltä englanti mukaan lukien), ja valituskirjeet laaditaan 24 kielellä. Katsokaa [kielet](/languages/).

### Kenelle valitan, jos tietovälittäjä sivuuttaa minut?

Tietosuojaviranomaiselle. Delistd luettelee niitä 61 eri puolilta maailmaa, ja `delistd export` ja `delistd complaint` käyttävät maanne viranomaista. Katsokaa [kun välittäjä sivuuttaa Teidät](/fi/guides/when-a-broker-ignores-you/).

### Voinko luottaa vastaukseen, jonka mukaan tietoni on poistettu?

Vain siltä osin kuin lähettäjä voidaan tarkistaa. Vastaus, joka ilmoittaa onnistumisesta tai siitä, ettei tietoja ole, saa muuttaa tilaanne vain, jos vastaanottava postipalvelin on taannut lähettäjän tai vastaus lainaa viestiänne. Muussa tapauksessa Delistd säilyttää vastauksen, merkitsee sen luettavaksenne ja jättää tilan ennalleen. Delistd ei myöskään voi varmistaa, että välittäjä todella poisti jotain.

### Onko lähetettävien sähköpostien määrällä rajaa?

Kyllä. Oletuksena 450 liukuvan 24 tunnin aikana koko postilaatikolle laskettuna, joten kaksi samalta tililtä lähettävää profiilia jakavat rajan. Välittäjät, joiden odotusaika on vielä kesken, ohitetaan (31 päivää, jos ne eivät ole vastanneet, 180 päivää, jos ne ovat vahvistaneet poiston tai niillä ei ole tietoja), ja uudelleen ajettuna `delistd send` jatkaa siitä, mihin se jäi.

### Miksi listapäivitys hylättiin?

Välittäjälistan päivitys, jossa yli 20 % merkinnöistä on vaihtanut sähköpostiosoitteensa, opt-out-linkkinsä tai verkkosivustonsa taikka lisätty tai poistettu, hylätään, koska lista ratkaisee, minne henkilötietonne lähetetään sähköpostilla. Jos muutos on odotettu (myös suuri aiheellinen päivitys lasketaan), ajakaa `delistd update --force`; verkkokäyttöliittymän painike ei koskaan pakota päivitystä.

## Tilit, jotka poistatte itse

### Poistaako Delistd Facebook-, Amazon- tai Spotify-tilini?

Ei. Nämä palvelut eivät ota vastaan poistopyyntöjä sähköpostitse. [Tilien tarkistuslistassa](/accounts/) on 1 589 palvelua ja kunkin kohdalla sivu, jolla poistatte tilin tai pyydätte tietojenne poistamista, luokan ja maan mukaan. Avaatte jokaisen linkin itse.

### Voiko se lähettää palvelulle sähköpostin puolestani?

Kyllä kymmenelle palvelulle, joiden oma sivu kehottaa lähettämään pyynnön sähköpostitse, mutta vain jos otatte toiminnon käyttöön (Asetukset, Tilien tarkistuslista), vain tileille, jotka olette merkinnyt omiksenne, ja vasta kun olette lukenut luonnoksen ja lähettänyt sen. Osoite tulee kiinteästi tarkistuslistasta, palvelu saa enintään yhden sähköpostin 25 päivässä, eikä automaatio koskaan lähetä näitä viestejä. Vastaukset yhdistetään tiliin ja näytetään sen kohdalla.

### Mitä näille vastauksille tapahtuu postilaatikossani?

Te valitsette: ne siirretään Delistd-kansioon (oletus), merkitään luetuiksi, merkitään Gmailissa tunnisteella ja jätetään saapuneisiin tai jätetään kokonaan rauhaan.

## Turvallisuus

### Onko verkkokäyttöliittymä turvallista jättää käyntiin?

Se kuuntelee vain localhostia eikä siinä ole kirjautumista, joten pitäkää se sellaisena. Sähköpostisalasanat salataan koneeseenne sidotulla avaimella, ja ne voi lisäksi lukita salasanalauseen taakse. [Turvallisuussivu](/fi/security/) kertoo, mitä tallennetaan ja mitä kukin tarkistus tekee.

## Maksulliset asennusistunnot

### Mitä minulla pitää olla valmiina istuntoa varten?

- Tietokone, jolle voitte asentaa ohjelmia (macOS, Linux tai Windows).
- Sähköpostitili, jonka haluatte varata poistopyynnöille, tai luomme sellaisen yhdessä.
- Puhelimenne, jos sähköpostipalveluntarjoajanne lähettää kirjautuessa koodin.
- Nimenne ja postiosoite, jota haluatte välittäjien käyttävän.

Henkilöllisyystodistusta tai teknistä osaamista ei tarvita.

### Mitä näette ja säilytätte?

Istunnon aikana näemme näyttönne. Mitään ei tallenneta. Kirjoitatte postilaatikkonne salasanan itse omalla koneellanne, emmekä koskaan saa sitä emmekä säilytä mitään pääsyä jälkikäteen.

### Miten varaan, maksan ja muutan varausta?

Saatte tarjouksen, jossa on lopullinen hinta, sen jälkeen sovimme ajan sähköpostitse ja maksatte kortilla. Aikoja tarjotaan vähintään 24 tunnin päähän. Tätä nopeammin vain erikseen sopimalla, 10 euron lisämaksusta. Voitte siirtää istunnon maksutta ilmoittamalla siitä 24 tuntia etukäteen. Täsmällinen sanamuoto on [ehdoissa](/support/terms/).

### Tarjoatteko isännöityä versiota?

Emme. Isännöity kopio tarkoittaisi postilaatikkonne tunnistetietojen ja henkilötietojenne säilyttämistä, joten Delistd toimii omalla koneellanne.

Puuttuuko tältä sivulta jotain, tai haluatteko kertoa muutamalla sanalla, miten Delistd toimi Teillä? Käyttäkää [palautelomaketta GitHubissa](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) tai kirjoittakaa osoitteeseen [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}), jos ette käytä GitHubia.
