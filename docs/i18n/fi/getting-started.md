<!-- description: Vaiheittainen käyttöönotto ensikertalaisille: lataa Delistd, luo Gmailin sovelluskohtainen salasana, aja asennusvelho ja lähetä ensimmäiset poistopyyntösi. -->

# Aloitus vaihe vaiheelta

Tämä opas on tarkoitettu ihmisille, jotka eivät ole koskaan käyttäneet komentoriviä tai itse ylläpidettävää työkalua. Siihen menee noin 15 minuuttia. Jos jäät jumiin, siirry kohtaan [Vianmääritys](#vianmääritys).

Delistd toimii omalla tietokoneellasi, eikä meillä ole palvelinta. Minne tietosi menevät:

- **Sähköpostipalveluntarjoajasi** (Gmail jne.): vastaanottaa Delistdin lähettämät sähköpostit ja antaa sen lukea vastaukset sovelluskohtaisella salasanallasi.
- **Tietovälittäjät**: vastaanottavat poistopyyntösi, jotka sisältävät nimesi ja kaikki antamasi tiedot. Opt-out-lomakkeet ja vahvistuslinkit avaavat myös välittäjien verkkosivuja. Jokainen välittäjä, jolle kirjoitat, saa ne, myös ne, joilla ei lopulta ole sinusta mitään.
- **GitHub**: vain jos napsautat "update broker list" (tai ajat `delistd update-brokers`), ja silloinkin Delistd lataa vain julkisen tiedoston. Tietojasi ei lähetetä.
- **Tekoälyagenttisi**: vain jos otat käyttöön kokeellisen [MCP-ominaisuuden](mcp.md).

Delistd-projektille ei lähde mitään, eikä seurantaa tai telemetriaa ole.

## Ennen kuin aloitat

Tarvitset:

- Tietokoneen, jossa on macOS, Windows tai Linux. Delistd ei ole puhelinsovellus.
- Sähköpostiosoitteen, josta olet valmis lähettämään (Gmail, iCloud, Fastmail ja muut käyvät). Delistd lähettää jokaisen poistopyynnön siitä, joten välittäjien vastaukset saapuvat postilaatikkoosi.
- Nimesi ja, jos haluat välittäjien löytävän sinut luotettavasti, postiosoitteesi.

Sinun ei tarvitse osata koodata.

## Vaihe 1: Päätä, miten sähköpostit lähetetään

Delistd voi lähettää sähköpostit puolestasi tai antaa ne sinulle lähetettäviksi itse. Valitse nyt, koska se määrittää, mitä syötät myöhemmin.

| | Delistd lähettää ne | Lähetät ne itse |
|---|---|---|
| Käyttöönotto | Yksi lisävaihe: luo sovelluskohtainen salasana (alla) | Ei mitään asetettavaa |
| Delistdille annettava salasana | Sovelluskohtainen salasana, ei varsinainen | Ei mitään |
| Vaiva välittäjää kohti | Ei mitään lähettämisessä; jotkin vastaukset vaativat sinulta toimia | Avaa, tarkista ja lähetä jokainen sähköposti käsin |
| Sopii | Useimmille | Ihmisille, jotka eivät anna millekään työkalulle pääsyä sähköpostiinsa |

Jos valitset "lähetän itse", siirry [Vaiheeseen 5](#vaihe-5-aja-asennusvelho) ja valitse sähköpostisivulla vaihtoehto **Ohita**. Katso [Käsin lähettäminen](#käsin-lähettäminen), miten se toimii.

## Vaihe 2: Hanki sovelluskohtainen salasana (Gmail)

Delistd ei kysy Google-salasanaasi. Se pyytää **sovelluskohtaista salasanaa**, erillistä 16-merkkistä salasanaa, jonka Google luo yhtä sovellusta varten. Sillä voi vain lähettää ja lukea sähköpostia, voit poistaa sen milloin tahansa, ja varsinainen Google-salasanasi pysyy yksityisenä.

Delistd ei käytä "Kirjaudu Googlella" -toimintoa (OAuth). Google vaatii siihen sovellustarkastuksen, jota itse ylläpidettävä avoimen lähdekoodin työkalu ei kohtuudella voi läpäistä. Sovelluskohtainen salasana on tuettu vaihtoehto.

1. Mene osoitteeseen [myaccount.google.com/security](https://myaccount.google.com/security) ja kirjaudu sisään.
2. Etsi **2-vaiheinen vahvistus** (2-Step Verification). Jos se on **Pois päältä** (Off), ota se käyttöön ja seuraa ohjeita (puhelinnumero tai todennussovellus kelpaa). Sovelluskohtaiset salasanat eivät ole käytettävissä ilman sitä.
3. Avaa [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Jos sivu kertoo, ettei asetus ole käytettävissä tilillesi, katso [Vianmääritys](#vianmääritys).
4. Kirjoita nimi, kuten `Delistd`, ja napsauta **Create**.
5. Google näyttää 16-merkkisen salasanan keltaisessa laatikossa, esimerkiksi `abcd efgh ijkl mnop`. Kopioi se nyt. Google ei näytä sitä uudelleen. Välilyönneillä ei ole väliä, kun liität sen Delistdiin.

Pidä ikkuna auki tai liitä salasana väliaikaisesti jonnekin Vaiheeseen 5 asti.

Käytätkö toista palveluntarjoajaa? [Palveluntarjoajataulukko](email-providers.md) listaa, mitä kukin tarvitsee (iCloud ja Fastmail käyttävät myös sovelluskohtaisia salasanoja; Proton Mail tarvitsee Bridge-sovelluksensa).

## Vaihe 3: Lataa Delistd

Valitse tietokonettasi vastaava rivi.

**macOS tai Linux Homebrew'n kanssa** (avaa Terminal-sovellus ja liitä nämä kaksi riviä):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows tai macOS/Linux ilman Homebrew'ta:**

1. Avaa [Releases-sivu](https://github.com/drumandbytes/delistd/releases/latest).
2. Lataa kohdasta **Assets** järjestelmääsi vastaava tiedosto:
   - Windows: tiedosto, jonka pääte on `_windows_amd64.exe` (esimerkiksi `delistd_<version>_windows_amd64.exe`)
   - Mac, jossa on Apple-siru (M1 tai uudempi): `_darwin_arm64.tar.gz`
   - Mac, jossa on Intel-siru: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (tai `_arm64` ARM-koneella)
3. Laita se johonkin helposti löytyvään paikkaan, kuten Lataukset-kansioon. Macilla tai Linuxilla pura `.tar.gz` kaksoisnapsauttamalla sitä.

Etkö ole varma, kumpi Mac sinulla on? Apple-valikko > **Tietoja tästä Macista**: "Siru: Apple M…" tarkoittaa Apple-sirua, "Prosessori: Intel" tarkoittaa Intelia.

Windows saattaa näyttää ensimmäisellä kerralla sinisen "Windows suojasi tietokoneesi" -näytön, koska tiedostoa ei ole koodiallekirjoitettu. Napsauta **Lisätietoja** ja sitten **Suorita silti**. Jos Macilla ilmoitetaan, ettei sovellusta voi avata, katso [Vianmääritys](#vianmääritys).

## Vaihe 4: Käynnistä Delistd

**Windows:** kaksoisnapsauta lataamaasi `.exe`-tiedostoa. Musta ikkuna avautuu ja selaimesi avaa Delistdin. Pidä musta ikkuna auki: sen sulkeminen pysäyttää Delistdin.

**macOS (ladattu tiedosto):** kaksoisnapsauta purettua `delistd`-tiedostoa. Terminal avautuu ja selaimesi avaa Delistdin. Jos macOS kieltäytyy, katso [Vianmääritys](#vianmääritys).

**macOS tai Linux Homebrew'n kanssa:** avaa **Terminal**-sovellus (paina Cmd+välilyönti, kirjoita `Terminal`, paina Enter), kirjoita `delistd` ja paina Enter.

**Linux (ladattu tiedosto):** avaa pääte tiedoston kansiossa ja aja `./delistd`.

Jos selaimesi ei avaudu itsestään, avaa **<http://localhost:8080>**. Tämä osoite toimii vain omalla tietokoneellasi. Jos haluat käyttää toista porttia, aja sen sijaan `delistd serve -p 3000`.

## Vaihe 5: Aja asennusvelho

Sivu opastaa sinut kolmen näytön läpi.

**1. Tervetuloa.** Napsauta **Aloita**. Jos haluat käyttää jotakin toista kieltä, sivun alatunnisteen valitsin vaihtaa koko käyttöliittymän kielen (35 kieltä, katso [languages.md](languages.md)); valinta muistetaan selaimessasi.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-fi-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-fi-light.webp" alt="Näyttö ”Tietosi”" width="420">
</picture>

**2. Tietosi.** Syötä nimesi, sähköpostiosoitteesi ja mieluiten osoitteesi ja maasi. Välittäjät yhdistävät pyynnöt tietueisiin näiden avulla, joten mitä tarkempia ne ovat, sitä useampia tietueita löytyy. Tiedot pysyvät tietokoneellasi. Valinnaiset kentät (puhelin, syntymäaika, entiset nimet) auttavat mutta eivät ole pakollisia. Jokainen yritys, jolle kirjoitat, saa täyttämäsi kentät, joten valinnaiset kentät ovat punninnan paikka.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-fi-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-fi-light.webp" alt="Näyttö ”Yhdistä sähköpostisi”, Gmail valittuna" width="420">
</picture>

**3. Yhdistä sähköpostisi.**

- **Sähköpostipalvelu:** valitse **Gmail** (tai omasi). Palvelinasetukset täyttyvät automaattisesti. Älä välitä **Palvelinasetukset** -pudotusvalikosta.
- **Sähköpostiosoite:** Gmail-osoitteesi.
- **Sovellussalasana:** liitä Vaiheessa 2 saamasi 16-merkkinen koodi.
- Napsauta **Jatka**.

Jos haluat lähettää käsin, napsauta Jatka-painikkeen alla olevaa **Ohita – lähetän viestit itse** ja jätä kentät tyhjiksi.

Delistd tarjoaa sitten **testisähköpostin** lähettämistä itsellesi. Napsauta sitä, tarkista postilaatikkosi (ja roskapostikansio) ja jatka. Jos testi epäonnistuu, katso [Vianmääritys](#vianmääritys).

## Vaihe 6: Lähetä ensimmäiset pyyntösi

1. Avaa ylävalikosta **Tietovälittäjät**. Lue **Ennen ensimmäistä lähetystä**: siitä näet, kuinka moni yritys saisi sähköpostin ja mitä tietojasi kussakin kirjeessä on. Delistd ei tiedä, millä niistä on tietojasi: moni vastaa, ettei sillä ole mitään, eikä lähetettyä sähköpostia voi perua.
2. Valitse, ketkä saavat pyyntösi, rastita halutessasi ”Lähetä vain tietueideni löytämiseen tarvittavat tiedot” ja paina **Tallenna ja salli lähettäminen**. Jos haluat katsoa ensin, avaa **Lähetyksen lisäsuodattimet** ja paina **Esikatsele: Lähetä kaikille**.
3. Napsauta **Lähetä kaikille**. Ensin sinua pyydetään vahvistamaan, kuinka moni yritys saa sähköpostin nyt. Delistd lähettää enintään 450 sähköpostia päivässä (hieman Gmailin rajan alle) ja jatkaa seuraavalla ajokerralla, kunnes kaikkiin välittäjiin on otettu yhteyttä.
4. Anna sen olla muutama päivä. **Kojelauta** näyttää, ketkä ovat vastanneet ja mikä vaatii sinua.

**Lähetä kaikille** lähettää sähköpostia välittäjille, jotka ottavat pyyntöjä vastaan sähköpostitse (yli 1 000 listan yli 1 400 välittäjästä). Loput hyväksyvät vain opt-out-lomakkeen omalla sivustollaan; **Tietovälittäjät**-sivu merkitsee ne ja linkittää lomakkeen, ja täytät ne itse.

Jotkut välittäjät vastaavat napsautettavalla linkillä tai täytettävällä lomakkeella. Delistd listaa nämä **Putki**-sivulle, jotta näet, mikä vaatii sinua. [Välittäjien vastaukset](broker-replies.md) selittää, mitä kukin vastaustyyppi tarkoittaa.

Maasi ratkaisee, mikä kirje lähetetään. EU- ja ETA-profiilit lähettävät GDPR-kirjeen, ja välittäjän kielellä, jos käännös on olemassa. Kaikki 20 maata, joilla on paikallisen lain kirje, Yhdistyneestä kuningaskunnasta, Brasiliasta ja Meksikosta Turkkiin, Saudi-Arabiaan ja Singaporeen, saavat oman lakinsa mukaan laaditun kirjeen (UK GDPR -kirje on englanniksi), ja Coloradon asukkaat voivat valita Colorado Privacy Act -kirjeen kohdasta **Asetukset**. [templates.md](templates.md) sisältää luettelon.

Välittäjät listaavat ihmisiä uudelleen ajan myötä, joten toista muutaman viikon välein. Jos haluat Delistdin tekevän sen automaattisesti, avaa **Asetukset → Automaatio** ja asenna ajastus.

## Käsin lähettäminen

Kun Ohita-vaihtoehto on valittu, Delistd ei koskaan lähetä mitään. **Tietovälittäjät**-sivulla jokaisella välittäjällä on **Sähköposti**-linkki, joka näyttää lähetysvalmiin viestin ja **Avaa sähköpostisovelluksessa** -painikkeen. Lähetä se tavallisesta sähköpostisovelluksestasi ja paina sitten **Merkitse lähetetyksi**, jotta Delistd seuraa sitä. Se on hitaampaa yli 1 400 välittäjälle, joten moni käyttää sitä muutamalle tärkeälle ja antaa Delistdin lähettää loput.

## Vianmääritys

**"App passwords" -sivu kertoo, ettei se ole käytettävissä.** Google piilottaa sen, kun 2-vaiheinen vahvistus on pois päältä, Advanced Protection -tileillä sekä monilla työ- tai koulutileillä (Google Workspace), joilla järjestelmänvalvoja on poistanut sen käytöstä. Ratkaisu: ota 2-vaiheinen vahvistus käyttöön, tai käytä henkilökohtaista Gmail-osoitetta, tai käytä Skip-vaihtoehtoa ja lähetä käsin.

**Testisähköposti epäonnistuu viestillä "authentication failed" tai "username and password not accepted".** Sovelluskohtainen salasana on kirjoitettu väärin tai peruutettu. Luo uusi Vaiheessa 2 ja liitä se uudelleen kohdassa **Asetukset**. Käytä sovelluskohtaista salasanaa, ei Google-salasanaasi.

**Lähetys pysähtyy viestiin "says the sending limit was reached".** Sähköpostipalveluntarjoajasi on rajoittanut sinua toistaiseksi (päivittäinen raja tai liian monta peräkkäistä kirjautumisyritystä). Asetukset ovat kunnossa: älä luo sovelluskohtaista salasanaa uudelleen. Rajat nollautuvat yleensä 24 tunnissa, ja Delistd jatkaa siitä, mihin jäi, seuraavalla ajokerralla. Jos ongelma toistuu, laske `daily_send_limit` palveluntarjoajasi rajan alapuolelle.

**Testisähköposti ei saavu.** Tarkista roskaposti. Tarkista sitten Gmailin **Lähetetyt**-kansio: jos se on siellä, lähetys onnistui.

**macOS: "can't be opened because Apple cannot check it for malicious software".** Tiedostoa ei ole allekirjoitettu. Napsauta sitä hiiren kakkospainikkeella, valitse **Open** ja sitten **Open** uudelleen, tai aja tämä kerran Terminalissa tiedoston sisältävästä kansiosta:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` ei lataudu.** Varmista, että Vaiheen 4 musta ikkuna tai Terminal-ikkuna on yhä auki. Jos jokin toinen ohjelma käyttää porttia 8080, aja `delistd serve -p 3000` ja avaa `http://localhost:3000`.

**Suljin ikkunan ja Delistd pysähtyi.** Käynnistä se uudelleen kuten Vaiheessa 4. Asetuksesi ja historiasi on tallennettu ja palaavat.

**En halua pitää ikkunaa auki.** Käytä **Asetukset → Automaatio** -kohtaa, jotta tietokoneesi ajaa Delistdiä aikataulun mukaan taustalla.

Edelleen jumissa? [Avaa issue](https://github.com/drumandbytes/delistd/issues/new) ja kerro, mikä vaihe epäonnistui ja mitä näytöllä näkyi. Älä koskaan liitä sovelluskohtaista salasanaasi issueen.

## Mitä seuraavaksi

- **Tilit**-välilehti listaa, mistä voit poistaa tilisi sosiaalisesta mediasta, verkkokaupoista, treffipalveluista ja muista palveluista, jotka eivät ota vastaan poistosähköposteja: [account-checklist.md](account-checklist.md)
- [security.md](security.md): missä tietosi ja salasanasi säilytetään ja mitä Delistd tekee tai ei tee niillä
- [broker-replies.md](broker-replies.md): mitä tehdä kunkin vastaustyypin kanssa
- [multi-profile.md](multi-profile.md): lähettäminen myös puolison tai sukulaisen puolesta
- [commands.md](commands.md): täydellinen komento- ja asetusviite, kun haluat enemmän hallintaa
