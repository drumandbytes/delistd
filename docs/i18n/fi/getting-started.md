<!-- description: Vaiheittainen käyttöönotto ensikertalaisille: ladatkaa Delistd, luokaa Gmailin sovelluskohtainen salasana, ajakaa asennusvelho ja lähettäkää ensimmäiset poistopyyntönne. -->

# Aloitus vaihe vaiheelta

Tämä opas on tarkoitettu ihmisille, jotka eivät ole koskaan käyttäneet komentoriviä tai itse ylläpidettävää työkalua. Siihen menee noin 15 minuuttia. Jos jäätte jumiin, siirtykää kohtaan [Vianmääritys](#vianmääritys).

Delistd toimii omalla tietokoneellanne, eikä meillä ole palvelinta. Minne tietonne menevät:

- **Sähköpostipalveluntarjoajanne** (Gmail jne.): vastaanottaa Delistdin lähettämät sähköpostit ja antaa sen lukea vastaukset sovelluskohtaisella salasanallanne.
- **Tietovälittäjät**: vastaanottavat poistopyyntönne, jotka sisältävät nimenne ja kaikki antamanne tiedot. Opt-out-lomakkeet ja vahvistuslinkit avaavat myös välittäjien verkkosivuja. Jokainen välittäjä, jolle kirjoitatte, saa ne, myös ne, joilla ei lopulta ole Teistä mitään.
- **GitHub**: vain jos napsautatte "update broker list" (tai ajatte `delistd update`), ja silloinkin Delistd lataa vain julkisen tiedoston. Tietojanne ei lähetetä.
- **Tekoälyagenttinne**: vain jos otatte käyttöön [MCP-ominaisuuden](mcp.md).

Delistd-projektille ei lähde mitään, eikä seurantaa tai telemetriaa ole.

## Ennen kuin aloitatte

Tarvitsette:

- Tietokoneen, jossa on macOS, Windows tai Linux. Delistd ei ole puhelinsovellus.
- Sähköpostiosoitteen, josta olette valmis lähettämään (Gmail, iCloud, Fastmail ja muut käyvät). Delistd lähettää jokaisen poistopyynnön siitä, joten välittäjien vastaukset saapuvat postilaatikkoonne.
- Nimenne ja, jos haluatte välittäjien löytävän Teidät luotettavasti, postiosoitteenne.

Teidän ei tarvitse osata koodata.

## Vaihe 1: Päättäkää, miten sähköpostit lähetetään

Delistd voi lähettää sähköpostit puolestanne tai antaa ne Teille lähetettäviksi itse. Valitkaa nyt, koska se määrittää, mitä syötätte myöhemmin.

| | Delistd lähettää ne | Lähetätte ne itse |
|---|---|---|
| Käyttöönotto | Yksi lisävaihe: luokaa sovelluskohtainen salasana (alla) | Ei mitään asetettavaa |
| Delistdille annettava salasana | Sovelluskohtainen salasana, ei varsinainen | Ei mitään |
| Vaiva välittäjää kohti | Ei mitään lähettämisessä; jotkin vastaukset vaativat Teiltä toimia | Avatkaa, tarkistakaa ja lähettäkää jokainen sähköposti käsin |
| Sopii | Useimmille | Ihmisille, jotka eivät anna millekään työkalulle pääsyä sähköpostiinsa |

Jos valitsette "lähetän itse", siirtykää [Vaiheeseen 5](#vaihe-5-ajakaa-asennusvelho) ja valitkaa sähköpostisivulla vaihtoehto **Ohita**. Katsokaa [Käsin lähettäminen](#käsin-lähettäminen), miten se toimii.

## Vaihe 2: Hankkikaa sovelluskohtainen salasana (Gmail)

Delistd ei kysy Google-salasanaanne. Se pyytää **sovelluskohtaista salasanaa**, erillistä 16-merkkistä salasanaa, jonka Google luo yhtä sovellusta varten. Sillä voi vain lähettää ja lukea sähköpostia, voitte poistaa sen milloin tahansa, ja varsinainen Google-salasananne pysyy yksityisenä.

Delistd ei käytä "Kirjaudu Googlella" -toimintoa (OAuth). Google vaatii siihen sovellustarkastuksen, jota itse ylläpidettävä avoimen lähdekoodin työkalu ei kohtuudella voi läpäistä. Sovelluskohtainen salasana on tuettu vaihtoehto.

1. Menkää osoitteeseen [myaccount.google.com/security](https://myaccount.google.com/security) ja kirjautukaa sisään.
2. Etsikää **2-vaiheinen vahvistus** (2-Step Verification). Jos se on **Pois päältä** (Off), ottakaa se käyttöön ja seuratkaa ohjeita (puhelinnumero tai todennussovellus kelpaa). Sovelluskohtaiset salasanat eivät ole käytettävissä ilman sitä.
3. Avatkaa [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Jos sivu kertoo, ettei asetus ole käytettävissä tilillenne, katsokaa [Vianmääritys](#vianmääritys).
4. Kirjoittakaa nimi, kuten `Delistd`, ja napsauttakaa **Create**.
5. Google näyttää 16-merkkisen salasanan keltaisessa laatikossa, esimerkiksi `abcd efgh ijkl mnop`. Kopioikaa se nyt. Google ei näytä sitä uudelleen. Välilyönneillä ei ole väliä, kun liitätte sen Delistdiin.

Pitäkää ikkuna auki tai liittäkää salasana väliaikaisesti jonnekin Vaiheeseen 5 asti.

Käytättekö toista palveluntarjoajaa? [Palveluntarjoajataulukko](email-providers.md) listaa, mitä kukin tarvitsee (iCloud ja Fastmail käyttävät myös sovelluskohtaisia salasanoja; Proton Mail tarvitsee Bridge-sovelluksensa).

## Vaihe 3: Ladatkaa Delistd

Valitkaa tietokonettanne vastaava rivi.

**macOS tai Linux Homebrew'n kanssa** (avatkaa Terminal-sovellus ja liittäkää nämä kaksi riviä):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows tai macOS/Linux ilman Homebrew'ta:**

1. Avatkaa [Releases-sivu](https://github.com/drumandbytes/delistd/releases/latest).
2. Ladatkaa kohdasta **Assets** järjestelmäänne vastaava tiedosto:
   - Windows: tiedosto, jonka pääte on `_windows_amd64.exe` (esimerkiksi `delistd_<version>_windows_amd64.exe`)
   - Mac, jossa on Apple-siru (M1 tai uudempi): `_darwin_arm64.tar.gz`
   - Mac, jossa on Intel-siru: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (tai `_arm64` ARM-koneella)
3. Laittakaa se johonkin helposti löytyvään paikkaan, kuten Lataukset-kansioon. Macilla tai Linuxilla purkakaa `.tar.gz` kaksoisnapsauttamalla sitä.

Ettekö ole varma, kumpi Mac Teillä on? Apple-valikko > **Tietoja tästä Macista**: "Siru: Apple M…" tarkoittaa Apple-sirua, "Prosessori: Intel" tarkoittaa Intelia.

Windows saattaa näyttää ensimmäisellä kerralla sinisen "Windows suojasi tietokoneesi" -näytön, koska tiedostoa ei ole koodiallekirjoitettu. Napsauttakaa **Lisätietoja** ja sitten **Suorita silti**. Jos Macilla ilmoitetaan, ettei sovellusta voi avata, katsokaa [Vianmääritys](#vianmääritys).

## Vaihe 4: Käynnistäkää Delistd

**Windows:** kaksoisnapsauttakaa lataamaanne `.exe`-tiedostoa. Musta ikkuna avautuu ja selaimenne avaa Delistdin. Pitäkää musta ikkuna auki: sen sulkeminen pysäyttää Delistdin.

**macOS (ladattu tiedosto):** kaksoisnapsauttakaa purettua `delistd`-tiedostoa. Terminal avautuu ja selaimenne avaa Delistdin. Jos macOS kieltäytyy, katsokaa [Vianmääritys](#vianmääritys).

**macOS tai Linux Homebrew'n kanssa:** avatkaa **Terminal**-sovellus (painakaa Cmd+välilyönti, kirjoittakaa `Terminal`, painakaa Enter), kirjoittakaa `delistd` ja painakaa Enter.

**Linux (ladattu tiedosto):** avatkaa pääte tiedoston kansiossa ja ajakaa `./delistd`.

Jos selaimenne ei avaudu itsestään, avatkaa **<http://localhost:8080>**. Tämä osoite toimii vain omalla tietokoneellanne. Jos haluatte käyttää toista porttia, ajakaa sen sijaan `delistd serve -p 3000`.

## Vaihe 5: Ajakaa asennusvelho

Sivu opastaa Teidät kolmen näytön läpi.

**1. Tervetuloa.** Napsauttakaa **Aloita**. Jos haluatte käyttää jotakin toista kieltä, sivun alatunnisteen valitsin vaihtaa koko käyttöliittymän kielen (35 kieltä, katsokaa [languages.md](languages.md)); valinta muistetaan selaimessanne.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-fi-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-fi-light.webp" alt="Näyttö ”Tietonne”" width="420">
</picture>

**2. Tietonne.** Syöttäkää nimenne, sähköpostiosoitteenne ja mieluiten osoitteenne ja maanne. Välittäjät yhdistävät pyynnöt tietueisiin näiden avulla, joten mitä tarkempia ne ovat, sitä useampia tietueita löytyy. Tiedot pysyvät tietokoneellanne. Valinnaiset kentät (puhelin, syntymäaika, entiset nimet) auttavat mutta eivät ole pakollisia. Jokainen yritys, jolle kirjoitatte, saa täyttämänne kentät, joten valinnaiset kentät ovat punninnan paikka.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-fi-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-fi-light.webp" alt="Näyttö ”Yhdistä sähköpostinne”, Gmail valittuna" width="420">
</picture>

**3. Yhdistä sähköpostinne.**

- **Sähköpostipalvelu:** valitkaa **Gmail** (tai omanne). Palvelinasetukset täyttyvät automaattisesti. Älkää välittäkö **Palvelinasetukset** -pudotusvalikosta.
- **Sähköpostiosoite:** Gmail-osoitteenne.
- **Sovellussalasana:** liittäkää Vaiheessa 2 saamanne 16-merkkinen koodi.
- Napsauttakaa **Jatka**.

Jos haluatte lähettää käsin, napsauttakaa Jatka-painikkeen alla olevaa **Ohita – lähetän viestit itse** ja jättäkää kentät tyhjiksi.

Delistd tarjoaa sitten **testisähköpostin** lähettämistä itsellenne. Napsauttakaa sitä, tarkistakaa postilaatikkonne (ja roskapostikansio) ja jatkakaa. Jos testi epäonnistuu, katsokaa [Vianmääritys](#vianmääritys).

## Vaihe 6: Lähettäkää ensimmäiset pyyntönne

1. Avatkaa ylävalikosta **Tietovälittäjät**. Lukekaa **Ennen ensimmäistä lähetystä**: siitä näette, kuinka moni yritys saisi sähköpostin ja mitä tietojanne kussakin kirjeessä on. Delistd ei tiedä, millä niistä on tietojanne: moni vastaa, ettei sillä ole mitään, eikä lähetettyä sähköpostia voi perua.
2. Valitkaa, ketkä saavat pyyntönne, rastittakaa halutessanne ”Lähetä vain tietueideni löytämiseen tarvittavat tiedot” ja painakaa **Tallenna ja salli lähettäminen**. Jos haluatte katsoa ensin, avatkaa **Lähetyksen lisäsuodattimet** ja painakaa **Esikatsele: Lähetä kaikille**.
3. Napsauttakaa **Lähetä kaikille**. Ensin Teitä pyydetään vahvistamaan, kuinka moni yritys saa sähköpostin nyt. Delistd lähettää enintään 450 sähköpostia päivässä (hieman Gmailin rajan alle) ja jatkaa seuraavalla ajokerralla, kunnes kaikkiin välittäjiin on otettu yhteyttä.
4. Antakaa sen olla muutama päivä. **Kojelauta** näyttää, ketkä ovat vastanneet ja mikä vaatii Teitä.

**Lähetä kaikille** lähettää sähköpostia välittäjille, jotka ottavat pyyntöjä vastaan sähköpostitse (yli 750, kun käytössä on koko luettelo). Loput hyväksyvät vain opt-out-lomakkeen omalla sivustollaan; **Tietovälittäjät**-sivu merkitsee ne ja linkittää lomakkeen, ja täytätte ne itse.

Jotkut välittäjät vastaavat napsautettavalla linkillä tai täytettävällä lomakkeella. Delistd listaa nämä **Putki**-sivulle, jotta näette, mikä vaatii Teitä. [Välittäjien vastaukset](broker-replies.md) selittää, mitä kukin vastaustyyppi tarkoittaa.

Maanne ratkaisee, mikä kirje lähetetään. EU- ja ETA-profiilit lähettävät GDPR-kirjeen, ja välittäjän kielellä, jos käännös on olemassa. Kaikki 20 maata, joilla on paikallisen lain kirje, Yhdistyneestä kuningaskunnasta, Brasiliasta ja Meksikosta Turkkiin, Saudi-Arabiaan ja Singaporeen, saavat oman lakinsa mukaan laaditun kirjeen (UK GDPR -kirje on englanniksi), ja Coloradon asukkaat voivat valita Colorado Privacy Act -kirjeen kohdasta **Asetukset**. [templates.md](templates.md) sisältää luettelon.

Välittäjät listaavat ihmisiä uudelleen ajan myötä, joten toistakaa muutaman viikon välein. Jos haluatte Delistdin tekevän sen automaattisesti, avatkaa **Asetukset → Automaatio** ja asentakaa ajastus.

## Käsin lähettäminen

Kun Ohita-vaihtoehto on valittu, Delistd ei koskaan lähetä mitään. **Tietovälittäjät**-sivulla jokaisella välittäjällä on **Sähköposti**-linkki, joka näyttää lähetysvalmiin viestin ja **Avaa sähköpostisovelluksessa** -painikkeen. Lähettäkää se tavallisesta sähköpostisovelluksestanne ja painakaa sitten **Merkitse lähetetyksi**, jotta Delistd seuraa sitä. Se on hitaampaa yli 1 400 välittäjälle, joten moni käyttää sitä muutamalle tärkeälle ja antaa Delistdin lähettää loput.

## Vianmääritys

**"App passwords" -sivu kertoo, ettei se ole käytettävissä.** Google piilottaa sen, kun 2-vaiheinen vahvistus on pois päältä, Advanced Protection -tileillä sekä monilla työ- tai koulutileillä (Google Workspace), joilla järjestelmänvalvoja on poistanut sen käytöstä. Ratkaisu: ottakaa 2-vaiheinen vahvistus käyttöön, tai käyttäkää henkilökohtaista Gmail-osoitetta, tai käyttäkää Skip-vaihtoehtoa ja lähettäkää käsin.

**Testisähköposti epäonnistuu viestillä "authentication failed" tai "username and password not accepted".** Sovelluskohtainen salasana on kirjoitettu väärin tai peruutettu. Luokaa uusi Vaiheessa 2 ja liittäkää se uudelleen kohdassa **Asetukset**. Käyttäkää sovelluskohtaista salasanaa, ei Google-salasanaanne.

**Lähetys pysähtyy viestiin "says the sending limit was reached".** Sähköpostipalveluntarjoajanne on rajoittanut Teitä toistaiseksi (päivittäinen raja tai liian monta peräkkäistä kirjautumisyritystä). Asetukset ovat kunnossa: älkää luoko sovelluskohtaista salasanaa uudelleen. Rajat nollautuvat yleensä 24 tunnissa, ja Delistd jatkaa siitä, mihin jäi, seuraavalla ajokerralla. Jos ongelma toistuu, laskekaa `daily_send_limit` palveluntarjoajanne rajan alapuolelle.

**Testisähköposti ei saavu.** Tarkistakaa roskaposti. Tarkistakaa sitten Gmailin **Lähetetyt**-kansio: jos se on siellä, lähetys onnistui.

**macOS: "can't be opened because Apple cannot check it for malicious software".** Tiedostoa ei ole allekirjoitettu. Napsauttakaa sitä hiiren kakkospainikkeella, valitkaa **Open** ja sitten **Open** uudelleen, tai ajakaa tämä kerran Terminalissa tiedoston sisältävästä kansiosta:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` ei lataudu.** Varmistakaa, että Vaiheen 4 musta ikkuna tai Terminal-ikkuna on yhä auki. Jos jokin toinen ohjelma käyttää porttia 8080, ajakaa `delistd serve -p 3000` ja avatkaa `http://localhost:3000`.

**Suljin ikkunan ja Delistd pysähtyi.** Käynnistäkää se uudelleen kuten Vaiheessa 4. Asetuksenne ja historianne on tallennettu ja palaavat.

**En halua pitää ikkunaa auki.** Käyttäkää **Asetukset → Automaatio** -kohtaa, jotta tietokoneenne ajaa Delistdiä aikataulun mukaan taustalla.

Edelleen jumissa? [Avatkaa issue](https://github.com/drumandbytes/delistd/issues/new) ja kertokaa, mikä vaihe epäonnistui ja mitä näytöllä näkyi. Älkää koskaan liittäkö sovelluskohtaista salasanaanne issueen.

## Mitä seuraavaksi

- **Tilit**-välilehti listaa, mistä voitte poistaa tilinne sosiaalisesta mediasta, verkkokaupoista, treffipalveluista ja muista palveluista, jotka eivät ota vastaan poistosähköposteja: [account-checklist.md](account-checklist.md)
- [security.md](security.md): missä tietonne ja salasananne säilytetään ja mitä Delistd tekee tai ei tee niillä
- [broker-replies.md](broker-replies.md): mitä tehdä kunkin vastaustyypin kanssa
- [multi-profile.md](multi-profile.md): lähettäminen myös puolison tai sukulaisen puolesta
- [commands.md](commands.md): täydellinen komento- ja asetusviite, kun haluatte enemmän hallintaa
