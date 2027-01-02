---
title: "Tietosuoja"
description: "Mitä tämä verkkosivusto kerää (evästeettömät, koosteiset kävijämäärät), mitä koneellasi toimiva Delistd-työkalu ei kerää (mikään käyttöäsi koskeva ei tavoita meitä) ja mitä Drumandbytes OÜ säilyttää, kun tilaat maksullista käyttöönottoapua."
---

*Tämä on käännös mukavuuden vuoksi; englanninkielinen versio on ensisijainen.*

Tämän nimen alla on kolme eri asiaa, joihin on hyvin erilaiset vastaukset: työkalu ja tämä verkkosivusto, jotka keräävät lähes ei mitään, sekä valinnainen maksullinen käyttöönottopalvelu, joka säilyttää joitakin tietojasi.

## Työkalu

Delistd toimii omalla koneellasi. Profiilisi, tietovälittäjät, joihin olet ottanut yhteyttä, ja
jokainen saamasi vastaus pysyvät kyseisen koneen paikallisessa tietokannassa. Poistopyynnöt
lähtevät suoraan sähköpostitililtäsi välittäjälle.

Meille ei lähetetä mitään. Tiliä, synkronointia tai telemetriaa ei ole, eikä
polulla ole yhtään palvelintamme. Emme voisi kertoa, kuinka moni käyttää Delistdiä
tai mille välittäjille he ovat kirjoittaneet, koska emme koskaan vastaanota mitään
tästä.

Tämä seuraa siitä, miten työkalu on rakennettu, ja voit tarkistaa sen
lähdekoodista.

### Mitä poistuu koneeltasi

Nämä ovat ainoat yhteydet, joita Delistd muodostaa. Jokainen näkyy lähdekoodissa.

| Minne | Mitä se saa | Milloin |
| --- | --- | --- |
| Sähköpostipalveluntarjoajasi | Lähettämäsi poistopyynnöt (SMTP) ja kirjautuminen vastausten lukemiseen (IMAP). Jos otat kopiot käyttöön (oletuksena pois päältä), jokainen sähköposti lähetetään myös omaan osoitteeseesi | Kun lähetät tai haet vastauksia |
| Tietovälittäjät | Itse pyyntö: nimesi ja antamasi tiedot sähköpostilla omasta postilaatikostasi. Opt-out-lomakkeet ja vahvistuslinkit avautuvat välittäjän omalla sivustolla | Kun lähetät, täytät lomakkeen tai vahvistat linkin |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Julkisen välittäjäluettelon lataus. Ei mitään tietojasi; pyynnössä lukee vain `delistd-update-brokers` | Vain kun ajat `delistd update` tai painat Asetusten painiketta. Jos otatte käyttöön ilmoituksen uusista luetteloista (oletuksena pois käytöstä), Delistd kysyy lisäksi kerran päivässä. Myös Delistdiin yhdistetty tekoälyavustaja voi tehdä kyselyn. |
| Microsoft | Kirjautuminen Outlook.com-, Hotmail- ja Live-tileille | Kirjautuessa ja kun tunniste uusitaan |
| Tekoälyavustajasi | Mitä työkalut palauttavat, jos ajat `delistd mcp` ja hyväksyt erän | Vain kun `delistd mcp` on käynnissä |

Mihinkään muuhun ei ole yhteyttä. Delistd ei tarkista uusia versioita, lataa fontteja tai skriptejä muilta sivustoilta eikä lähetä kaatumisraportteja. [Turvallisuus- ja tietosuojamalli](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) kertoo, missä kukin näistä pakotetaan koodissa.

### Kirjautuminen Outlook.comiin

Microsoft hyväksyy Outlook.com-, Hotmail- ja Live-tileille vain OAuthin. Jos käytät
tätä kirjautumista, hyväksyt Delistdin Microsoftin omalla sivulla ja tietokoneesi
keskustelee suoraan Microsoftin kanssa. Kirjautumistieto (päivitystunnus eli refresh token) tallennetaan tietokoneellesi salattuna kuten salasana, ja sitä käytetään vain pyyntöjesi lähettämiseen ja vastausten lukemiseen. Drumandbytes rekisteröi "Delistd"-sovelluksen Microsoftille mutta ei saa tunnuksia, sähköpostia eikä luetteloa kirjautuneista. Microsoft, tilisi tarjoajana, käsittelee kirjautumisen omien tietosuojaehtojensa mukaan. Microsoft näyttää hyväksyntäsivullaan sovelluksen vahvistetun julkaisijan (Drumandbytes OÜ) sovelluksena. Voit peruuttaa Delistdin milloin tahansa Microsoft-tilisi sovellusluvissa.

## Tämä verkkosivusto

Sivusto koostuu staattisista sivuista, joita tarjoaa Cloudflare Pages. Cloudflare on
sen edessä ja pitää kahdenlaisia koosteisia lukuja:

- Sivunäytöt (Cloudflare Web Analytics): mitä sivuja vierailtaan, suunnilleen
  kuinka monta kertaa, sekä viittaajat.
- Viittaukset: mikä sivusto tai linkki lähetti kävijän: viittaavan sivuston nimi (tai
  oma lyhyt tunniste, jonka lisäämme omiin linkkeihimme) ja sivun polku ilman
  kyselymerkkijonoa. Säilytetään kolme kuukautta.

Kumpikaan ei aseta evästeitä, käytä sivustojen välistä tunnistetta eikä tallenna
IP-osoitettasi. Meillä ei ole mitään keinoa erottaa sinua niistä, minkä vuoksi
myöskään evästebanneria ei tarvitse klikata.

Tämän sivun tarjoamiseen osallistuu yksi käsittelijä:

| Kuka | Mitä he näkevät | Miksi |
| --- | --- | --- |
| Cloudflare | IP-osoitteesi ja pyyntöotsakkeet, kuten mikä tahansa verkkopalvelin | Sivuston tarjoaminen, koosteiset kävijämäärät |

## Maksullinen käyttöönotto ja tuki

Työkalu ja tämä verkkosivusto eivät koskaan näe tunnistetietojasi tai välittäjien vastauksia. Jos pyydät tarjousta [Drumandbytes OÜ:ltä](/fi/support/) tai maksat käyttöönotto-avusta, se on erillinen suhde, ja Drumandbytes OÜ (Viro, tiedot alla) on siihen liittyvien tietojen rekisterinpitäjä.

Mitä keräämme sinulta: nimesi ja sähköpostiosoitteesi, mitä kerrot meille asetuksistasi (käyttöjärjestelmä, maa, sähköpostipalveluntarjoaja), valitsemasi ajan sekä laskun laskutustiedot. Sinun on annettava nämä, jotta voimme antaa tarjouksen ja tehdä työn.

| Mitä | Miksi | Kuinka kauan |
| --- | --- | --- |
| Nimi, sähköpostiosoite ja mitä kirjoitit meille | Vastaamiseen, tarjouksen antamiseen ja työn tekemiseen | Niin kauan kuin tiedustelu tai työ on avoinna; jos sinusta ei tule asiakasta, tiedot poistetaan |
| Kirjeenvaihto asiakkaiden kanssa | Tukemiseen ja mahdollisten vaateiden käsittelyyn | Enintään kolme vuotta työn jälkeen, sitten poistetaan |
| Laskun laskutustiedot | Laskuttamiseen ja kirjanpitovelvollisuuksien täyttämiseen | Seitsemän vuotta, kuten Viron kirjanpitolaki edellyttää |

Live-käyttöönottoistuntoja ei tallenneta. Istunnon aikana näemme näyttösi, jossa saattaa näkyä profiilisi tai välittäjien vastauksia, mutta emme säilytä mitään siitä. Kirjoitat postilaatikkosi salasanan omalla tietokoneellasi; emme koskaan vastaanota sitä, kirjoita sitä muistiin emmekä säilytä pääsyä koneeseesi jälkikäteen.

Ketkä muut käsittelevät tietoja: käytämme muutamaa palveluntarjoajaa tämän pyörittämiseen, ja ne toimivat ohjeidemme mukaan:

| Kuka | Mitä he käsittelevät | Miksi |
| --- | --- | --- |
| Stripe | Maksutietosi ja lasku | Maksun vastaanotto, kuitit ja mahdolliset verot |
| Sähköpostipalveluntarjoajamme | Viestisi meiltä ja meille | Sinulle vastaaminen |

Jotkin näistä palveluntarjoajista voivat käsitellä tietoja ETA-alueen ulkopuolella. Tällöin ne nojaavat lain tunnustamiin suojatoimiin, kuten tietosuojan riittävyyttä koskevaan päätökseen tai vakiosopimuslausekkeisiin. Emme myy tietojasi emmekä käytä niitä markkinointiin, emmekä tee sinua koskevia automaattisia päätöksiä.

[Maksullisen käyttöönoton ehdot](/support/terms/) kattavat loput.

## Käsittelyn oikeusperuste

Koosteinen, evästeetön analytiikka julkisella sivustolla: oikeutettu etu,
GDPR:n 6 artiklan 1 kohdan f alakohta. Sen karkea tietäminen, kuinka moni löytää projektin, on
oikeasuhteista, eikä se voi tunnistaa ketään.

Maksullinen käyttöönotto ja tuki: sinun pyytämiesi toimien toteuttaminen ennen sopimusta
ja sopimuksen täyttäminen (6 artiklan 1 kohdan b alakohta) sekä laskujen säilyttäminen, koska laki
sitä edellyttää (6 artiklan 1 kohdan c alakohta).

## Oikeutesi

Emme säilytä tältä verkkosivustolta mitään sinua koskevia henkilötietoja; mitään ei
tallenneta koosteisten lukujen lisäksi eikä sen lisäksi, mitä yllä mainitut
käsittelijät pitävät omissa lokeissaan. Meillä ei siis ole mitään sinun tietojasi
vietäväksi tai poistettavaksi.

Jos olet kirjoittanut meille tai ollut asiakkaamme, voit pyytää tiedon siitä, mitä
säilytämme, saada tiedot oikaistuiksi tai poistetuiksi, pyytää rajoittamaan niiden
käyttöä, saada ne käyttökelpoisessa muodossa tai vastustaa sitä, että käytämme niitä.
Poisto ei ulotu laskuihin, jotka meidän on lain mukaan säilytettävä. Jos nojaamme
suostumukseesi, voit peruuttaa sen milloin tahansa. Kirjoita osoitteeseen
<privacy@drumandbytes.com>, ja vastaamme kuukauden kuluessa.

Jos käytät työkalua, tiedot ovat tietokoneellasi, sinun hallinnassasi. Poista
tietokanta, ja ne ovat poissa.

## Kuka vastaa

Delistdiä ylläpitää Drumandbytes OÜ (rekisterikoodi 17599202), Uus-Sadama tn 21-207,
10120 Tallinna, Viro. Kirjoita osoitteeseen <privacy@drumandbytes.com> mistä tahansa
tällä sivulla olevasta, mukaan lukien yllä mainitut oikeudet.

Voit myös nostaa asian julkisesti
[GitHub-issuena](https://github.com/drumandbytes/delistd/issues/new).

Jos katsot, että olemme käsitelleet asian väärin, voit valittaa Viron
tietosuojaviranomaiselle (Andmekaitse Inspektsioon, <https://www.aki.ee>) tai, jos
olet muualla EU:ssa tai ETA-alueella, oman maasi tietosuojaviranomaiselle; katso [Tietosuojaviranomaiset](/fi/authorities/).
