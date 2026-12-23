---
title: "Kysymykset ja vastaukset"
description: "Selkeät vastaukset Delistdistä: mitä se tekee, mitä se vaatii sinulta, minne tietosi päätyvät, mitä välittäjiltä voi odottaa ja mitä kannattaa valmistella maksulliseen asennusistuntoon."
---

## Perusasiat

### Mitä Delistd tekee?

Se lähettää tietojen poistopyyntöjä listansa tietovälittäjille omasta sähköpostitilistäsi, asuinpaikkasi mukaan muotoiltuina (GDPR:n 17 artikla EU:ssa, Yhdistyneessä kuningaskunnassa ja ETA-alueella; CCPA Kaliforniassa). Se lukee vastaukset, lajittelee ne ja kertoo, mitkä vaativat sinulta jotain. Se pitää kirjaa siitä, mitä on lähetetty ja milloin.

### Onko se todella ilmainen?

Kyllä. Työkalu, tietovälittäjälista ja dokumentaatio ovat MIT-lisensoituja. [Maksullista asennusapua](/fi/support/) on niille, jotka eivät halua tehdä kaikkea yksin, eikä mitään työkalun osaa ole varattu vain asiakkaille.

### Minne tietoni menevät?

Tietosi pysyvät omalla tietokoneellasi, kunnes lähetät ne välittäjälle. Pyynnöt lähtevät sähköpostitililtäsi välittäjille. Delistd-projektille ei lähde mitään: ei tiliä, ei synkronointia, ei telemetriaa. [Tietosuojasivulla](/fi/privacy/) on lisätietoja.

### Tarvitseeko minun olla tekninen?

Ei. [Vaiheittainen opas](/docs/) on kirjoitettu ihmisille, jotka eivät ole koskaan käyttäneet komentoriviä, ja siihen menee noin 15 minuuttia. Jos haluat jonkun avuksesi, katso [maksullinen asennusapu](/fi/support/).

## Mitä tarvitaan

### Mitä tarvitsen?

Tietokoneen, jossa on macOS, Windows tai Linux (Delistd ei ole puhelinsovellus), sähköpostiosoitteen, josta lähettää, sekä nimesi ja mieluiten postiosoitteesi, koska välittäjät yhdistävät pyynnöt tietueisiin niiden avulla.

### Miksi sovelluskohtainen salasana eikä tavallinen salasanani?

Sovelluskohtainen salasana on erillinen 16-merkkinen salasana, jonka palveluntarjoajasi luo yhtä sovellusta varten. Sillä voi vain lähettää ja lukea sähköpostia, ja voit poistaa sen milloin tahansa. Varsinaista salasanaasi ei koskaan anneta Delistdille. Gmail, iCloud ja Fastmail toimivat näin; Outlook.com, Hotmail ja Live käyttävät Microsoft-kirjautumista; Proton Mail tarvitsee Bridge-sovelluksensa.

### Pitäisikö käyttää pääsähköpostiosoitettani?

Voit, mutta poistopyyntöjä varten erikseen luotu osoite pitää vastaukset ja mahdollisen uuden roskapostin poissa pääpostilaatikostasi. Suosittelemme sellaista, ja luomme sen kanssasi asennusistunnossa, jos haluat.

### En halua antaa millekään työkalulle pääsyä sähköpostiini.

Käytä silloin vaihtoehtoa "lähetä itse". Delistd valmistelee jokaisen sähköpostin, ja sinä lähetät sen omasta sähköpostisovelluksestasi ja merkitset sen lähetetyksi. Se on hitaampaa, minkä vuoksi monet lähettävät muutaman käsin ja antavat Delistdin lähettää loput.

## Mitä odottaa

### Poistavatko tietovälittäjät kaiken?

Eivät kaikki, eikä kukaan voi luvata niiden tekevän niin. Jotkin toimivat nopeasti, jotkin pyytävät lomaketta tai henkilöllisyystodistusta, jotkin eivät vastaa koskaan. Delistd kirjaa, mitä kukin vastasi, ja lähettää pyynnön uudelleen aikataulun mukaan, koska välittäjät listaavat ihmisiä uudelleen. Jos välittäjä ei noudata määräaikaa, vientiraportti on todisteesi tietosuojaviranomaiselle tehtävää valitusta varten. Katso [kun välittäjä sivuuttaa sinut](/fi/guides/when-a-broker-ignores-you/).

### Kuinka kauan se kestää?

GDPR:n mukaan välittäjän on vastattava kuukauden kuluessa, ja määräaikaa voidaan monimutkaisissa tapauksissa jatkaa. Kalifornian laki sallii 45 päivää. Vastauksia saapuu viikkojen kuluessa, joten varaudu lähettämään pyyntöjä uudelleen.

### Selvittääkö Delistd, missä tietoni ovat?

Ei. Se lähettää pyyntöjä niille luettelonsa välittäjille, jotka vastaavat maatasi ja asetuksiasi. Se ei etsi tietojasi verkosta eikä tiedä, millä välittäjillä niitä on. Moni vastaa siksi, ettei sillä ole mitään, ja jokainen niistä on silloin nähnyt kirjeesi tiedot. Ennen ensimmäistä lähetystä se näyttää, kuinka monta yritystä se koskee, ja antaa sinun rajata joukkoa. Se ei voi varmistaa, että välittäjä todella poisti jotain, vain kirjata sen vastauksen.

## Lista ja kirjeet

### Montako tietovälittäjää listassa on?

Yli 1 300: versiossa 3.7 merkintöjä on 1 371. Niistä 1 093:llä on sähköpostiosoite, johon Delistd lähettää. 278:llä sitä ei ole: näistä 229:lla on opt-out-lomake, jonka täytät itse, ja 49:lle ei tällä hetkellä ole toimivaa reittiä. Noin 260 merkintää sisältää vain yhden maan tietoja, ja ne ohitetaan muiden maiden profiileilla. Pienempi, käsin tarkistettu 81 välittäjän lista on käytettävissä komennolla `send --list verified`. [Välittäjähakemisto](/fi/brokers/) näyttää ne kaikki.

### Mikä kirje lähetetään?

Maasi mukainen: GDPR-kirje EU:ssa, ETA:ssa ja Yhdistyneessä kuningaskunnassa, muualla valitsemasi pohja. Kalifornialla ja Coloradolla on omat kirjeensä (CCPA ja Colorado Privacy Act), ja jokainen niistä 19 maasta, joilla on oma tietosuojalaki, Brasiliasta, Meksikosta ja Argentiinasta Japaniin, Turkkiin, Saudi-Arabiaan ja Singaporeen, saa oman lakinsa mukaisen kirjeen. Katso [kirjeet ja viranomaiset](/templates/).

### Mitä kieliä tuetaan?

Käyttöliittymä on saatavilla 35 kielellä. GDPR-kirjeet lähtevät välittäjän kielellä, jos käännös on olemassa (24 kieltä englanti mukaan lukien), ja valituskirjeet laaditaan 24 kielellä. Katso [kielet](/languages/).

### Kenelle valitan, jos tietovälittäjä sivuuttaa minut?

Tietosuojaviranomaiselle. Delistd luettelee niitä 61 eri puolilta maailmaa, ja `delistd export` ja `delistd complaint` käyttävät maasi viranomaista. Katso [kun välittäjä sivuuttaa sinut](/fi/guides/when-a-broker-ignores-you/).

### Voinko luottaa vastaukseen, jonka mukaan tietoni on poistettu?

Vain siltä osin kuin lähettäjä voidaan tarkistaa. Vastaus, joka ilmoittaa onnistumisesta tai siitä, ettei tietoja ole, saa muuttaa tilaasi vain, jos vastaanottava postipalvelin on taannut lähettäjän tai vastaus lainaa viestiäsi. Muussa tapauksessa Delistd säilyttää vastauksen, merkitsee sen luettavaksesi ja jättää tilan ennalleen. Delistd ei myöskään voi varmistaa, että välittäjä todella poisti jotain.

### Onko lähetettävien sähköpostien määrällä rajaa?

Kyllä. Oletuksena 450 liukuvan 24 tunnin aikana koko postilaatikolle laskettuna, joten kaksi samalta tililtä lähettävää profiilia jakavat rajan. Välittäjät, joiden odotusaika on vielä kesken, ohitetaan (31 päivää, jos ne eivät ole vastanneet, 180 päivää, jos ne ovat vahvistaneet poiston tai niillä ei ole tietoja), ja uudelleen ajettuna `delistd send` jatkaa siitä, mihin se jäi.

### Miksi listapäivitys hylättiin?

Välittäjälistan päivitys, jossa yli 20 % merkinnöistä on vaihtanut sähköpostiosoitteensa, opt-out-linkkinsä tai verkkosivustonsa taikka lisätty tai poistettu, hylätään, koska lista ratkaisee, minne henkilötietosi lähetetään sähköpostilla. Jos muutos on odotettu (myös suuri aiheellinen päivitys lasketaan), aja `delistd update-brokers --force`; verkkokäyttöliittymän painike ei koskaan pakota päivitystä.

## Tilit, jotka poistat itse

### Poistaako Delistd Facebook-, Amazon- tai Spotify-tilini?

Ei. Nämä palvelut eivät ota vastaan poistopyyntöjä sähköpostitse. [Tilien tarkistuslistassa](/accounts/) on 1 589 palvelua ja kunkin kohdalla sivu, jolla poistat tilin tai pyydät tietojesi poistamista, luokan ja maan mukaan. Avaat jokaisen linkin itse.

### Voiko se lähettää palvelulle sähköpostin puolestani?

Kyllä kymmenelle palvelulle, joiden oma sivu kehottaa lähettämään pyynnön sähköpostitse, mutta vain jos otat toiminnon käyttöön (Asetukset, Tilien tarkistuslista), vain tileille, jotka olet merkinnyt omiksesi, ja vasta kun olet lukenut luonnoksen ja lähettänyt sen. Osoite tulee kiinteästi tarkistuslistasta, palvelu saa enintään yhden sähköpostin 25 päivässä, eikä automaatio koskaan lähetä näitä viestejä. Vastaukset yhdistetään tiliin ja näytetään sen kohdalla.

### Mitä näille vastauksille tapahtuu postilaatikossani?

Sinä valitset: ne siirretään Delistd-kansioon (oletus), merkitään luetuiksi, merkitään Gmailissa tunnisteella ja jätetään saapuneisiin tai jätetään kokonaan rauhaan.

## Turvallisuus

### Onko verkkokäyttöliittymä turvallista jättää käyntiin?

Se kuuntelee vain localhostia eikä siinä ole kirjautumista, joten pidä se sellaisena. Sähköpostisalasanat salataan koneeseesi sidotulla avaimella, ja ne voi lisäksi lukita salasanalauseen taakse. [Turvallisuussivu](/fi/security/) kertoo, mitä tallennetaan ja mitä kukin tarkistus tekee.

## Maksulliset asennusistunnot

### Mitä minulla pitää olla valmiina istuntoa varten?

- Tietokone, jolle voit asentaa ohjelmia (macOS, Linux tai Windows).
- Sähköpostitili, jonka haluat varata poistopyynnöille, tai luomme sellaisen yhdessä.
- Puhelimesi, jos sähköpostipalveluntarjoajasi lähettää kirjautuessa koodin.
- Nimesi ja postiosoite, jota haluat välittäjien käyttävän.

Henkilöllisyystodistusta tai teknistä osaamista ei tarvita.

### Mitä näet ja säilytät?

Istunnon aikana näemme näyttösi. Mitään ei tallenneta. Kirjoitat postilaatikkosi salasanan itse omalla koneellasi, emmekä koskaan saa sitä emmekä säilytä mitään pääsyä jälkikäteen.

### Miten varaan, maksan ja muutan varausta?

Saat tarjouksen, jossa on lopullinen hinta, sen jälkeen sovimme ajan sähköpostitse ja maksat kortilla. Aikoja tarjotaan vähintään 24 tunnin päähän. Tätä nopeammin vain erikseen sopimalla, 10 euron lisämaksusta. Voit siirtää istunnon maksutta ilmoittamalla siitä 24 tuntia etukäteen. Täsmällinen sanamuoto on [ehdoissa](/support/terms/).

### Tarjoatteko isännöityä versiota?

Emme. Isännöity kopio tarkoittaisi postilaatikkosi tunnistetietojen ja henkilötietojesi säilyttämistä, joten Delistd toimii omalla koneellasi.

Puuttuuko tältä sivulta jotain, tai haluatko kertoa muutamalla sanalla, miten Delistd toimi sinulla? Käytä [palautelomaketta GitHubissa](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) tai kirjoita osoitteeseen [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}), jos et käytä GitHubia.
