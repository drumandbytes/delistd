---
title: "Tietosuoja"
description: "Mitä tämä verkkosivusto kerää (evästeettömät, koosteiset kävijämäärät), mitä koneellanne toimiva Delistd-työkalu ei kerää (mikään käyttöänne koskeva ei tavoita meitä) ja mitä Drumandbytes OÜ säilyttää, kun tilaatte maksullista käyttöönottoapua."
---

*Tämä on käännös mukavuuden vuoksi; englanninkielinen versio on ensisijainen.*

Tämän nimen alla on kolme eri asiaa, joihin on hyvin erilaiset vastaukset: työkalu ja tämä verkkosivusto, jotka keräävät lähes ei mitään, sekä valinnainen maksullinen käyttöönottopalvelu, joka säilyttää joitakin tietojanne.

## Työkalu

Delistd toimii omalla koneellanne. Profiilinne, tietovälittäjät, joihin olette ottanut yhteyttä, ja
jokainen saamanne vastaus pysyvät kyseisen koneen paikallisessa tietokannassa. Poistopyynnöt
lähtevät suoraan sähköpostitililtänne välittäjälle.

Meille ei lähetetä mitään. Tiliä, synkronointia tai telemetriaa ei ole, eikä
polulla ole yhtään palvelintamme. Emme voisi kertoa, kuinka moni käyttää Delistdiä
tai mille välittäjille he ovat kirjoittaneet, koska emme koskaan vastaanota mitään
tästä.

Tämä seuraa siitä, miten työkalu on rakennettu, ja voitte tarkistaa sen
lähdekoodista.

### Mitä poistuu koneeltanne

Nämä ovat ainoat yhteydet, joita Delistd muodostaa. Jokainen näkyy lähdekoodissa.

| Minne | Mitä se saa | Milloin |
| --- | --- | --- |
| Sähköpostipalveluntarjoajanne | Lähettämänne poistopyynnöt (SMTP) ja kirjautuminen vastausten lukemiseen (IMAP). Jos otatte kopiot käyttöön (oletuksena pois päältä), jokainen sähköposti lähetetään myös omaan osoitteeseenne | Kun lähetätte tai haette vastauksia |
| Tietovälittäjät | Itse pyyntö: nimenne ja antamanne tiedot sähköpostilla omasta postilaatikostanne. Opt-out-lomakkeet ja vahvistuslinkit avautuvat välittäjän omalla sivustolla | Kun lähetätte, täytätte lomakkeen tai vahvistatte linkin |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Julkisen välittäjäluettelon lataus. Ei mitään tietojanne; pyynnössä lukee vain `delistd-update-brokers` | Vain kun ajatte `delistd update` tai painatte Asetusten painiketta. Jos otatte käyttöön ilmoituksen uusista luetteloista (oletuksena pois käytöstä), Delistd kysyy lisäksi kerran päivässä. Myös Delistdiin yhdistetty tekoälyavustaja voi tehdä kyselyn. |
| Microsoft | Kirjautuminen Outlook.com-, Hotmail- ja Live-tileille | Kirjautuessa ja kun tunniste uusitaan |
| Tekoälyavustajanne | Mitä työkalut palauttavat, jos ajatte `delistd mcp` ja hyväksytte erän | Vain kun `delistd mcp` on käynnissä |

Mihinkään muuhun ei ole yhteyttä. Delistd ei tarkista uusia versioita, lataa fontteja tai skriptejä muilta sivustoilta eikä lähetä kaatumisraportteja. [Turvallisuus- ja tietosuojamalli](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) kertoo, missä kukin näistä pakotetaan koodissa.

### Kirjautuminen Outlook.comiin

Microsoft hyväksyy Outlook.com-, Hotmail- ja Live-tileille vain OAuthin. Jos käytätte
tätä kirjautumista, hyväksytte Delistdin Microsoftin omalla sivulla ja tietokoneenne
keskustelee suoraan Microsoftin kanssa. Kirjautumistieto (päivitystunnus eli refresh token) tallennetaan tietokoneellenne salattuna kuten salasana, ja sitä käytetään vain pyyntöjenne lähettämiseen ja vastausten lukemiseen. Drumandbytes rekisteröi "Delistd"-sovelluksen Microsoftille mutta ei saa tunnuksia, sähköpostia eikä luetteloa kirjautuneista. Microsoft, tilinne tarjoajana, käsittelee kirjautumisen omien tietosuojaehtojensa mukaan. Microsoft näyttää hyväksyntäsivullaan sovelluksen vahvistetun julkaisijan (Drumandbytes OÜ) sovelluksena. Voitte peruuttaa Delistdin milloin tahansa Microsoft-tilinne sovellusluvissa.

## Tämä verkkosivusto

Sivusto koostuu staattisista sivuista, joita tarjoaa Cloudflare Pages. Cloudflare on
sen edessä ja pitää kahdenlaisia koosteisia lukuja:

- Sivunäytöt (Cloudflare Web Analytics): mitä sivuja vierailtaan, suunnilleen
  kuinka monta kertaa, sekä viittaajat.
- Viittaukset: mikä sivusto tai linkki lähetti kävijän: viittaavan sivuston nimi (tai
  oma lyhyt tunniste, jonka lisäämme omiin linkkeihimme) ja sivun polku ilman
  kyselymerkkijonoa. Säilytetään kolme kuukautta.

Kumpikaan ei aseta evästeitä, käytä sivustojen välistä tunnistetta eikä tallenna
IP-osoitettanne. Meillä ei ole mitään keinoa erottaa Teitä niistä, minkä vuoksi
myöskään evästebanneria ei tarvitse klikata.

Tämän sivun tarjoamiseen osallistuu yksi käsittelijä:

| Kuka | Mitä he näkevät | Miksi |
| --- | --- | --- |
| Cloudflare | IP-osoitteenne ja pyyntöotsakkeet, kuten mikä tahansa verkkopalvelin | Sivuston tarjoaminen, koosteiset kävijämäärät |

## Maksullinen käyttöönotto ja tuki

Työkalu ja tämä verkkosivusto eivät koskaan näe tunnistetietojanne tai välittäjien vastauksia. Jos pyydätte tarjousta [Drumandbytes OÜ:ltä](/fi/support/) tai maksatte käyttöönotto-avusta, se on erillinen suhde, ja Drumandbytes OÜ (Viro, tiedot alla) on siihen liittyvien tietojen rekisterinpitäjä.

Mitä keräämme Teiltä: nimenne ja sähköpostiosoitteenne, mitä kerrotte meille asetuksistanne (käyttöjärjestelmä, maa, sähköpostipalveluntarjoaja), valitsemanne ajan sekä laskun laskutustiedot. Teidän on annettava nämä, jotta voimme antaa tarjouksen ja tehdä työn.

| Mitä | Miksi | Kuinka kauan |
| --- | --- | --- |
| Nimi, sähköpostiosoite ja mitä kirjoititte meille | Vastaamiseen, tarjouksen antamiseen ja työn tekemiseen | Niin kauan kuin tiedustelu tai työ on avoinna; jos Teistä ei tule asiakasta, tiedot poistetaan |
| Kirjeenvaihto asiakkaiden kanssa | Tukemiseen ja mahdollisten vaateiden käsittelyyn | Enintään kolme vuotta työn jälkeen, sitten poistetaan |
| Laskun laskutustiedot | Laskuttamiseen ja kirjanpitovelvollisuuksien täyttämiseen | Seitsemän vuotta, kuten Viron kirjanpitolaki edellyttää |

Live-käyttöönottoistuntoja ei tallenneta. Istunnon aikana näemme näyttönne, jossa saattaa näkyä profiilinne tai välittäjien vastauksia, mutta emme säilytä mitään siitä. Kirjoitatte postilaatikkonne salasanan omalla tietokoneellanne; emme koskaan vastaanota sitä, kirjoita sitä muistiin emmekä säilytä pääsyä koneeseenne jälkikäteen.

Ketkä muut käsittelevät tietoja: käytämme muutamaa palveluntarjoajaa tämän pyörittämiseen, ja ne toimivat ohjeidemme mukaan:

| Kuka | Mitä he käsittelevät | Miksi |
| --- | --- | --- |
| Stripe | Maksutietonne ja lasku | Maksun vastaanotto, kuitit ja mahdolliset verot |
| Sähköpostipalveluntarjoajamme | Viestinne meiltä ja meille | Teille vastaaminen |

Jotkin näistä palveluntarjoajista voivat käsitellä tietoja ETA-alueen ulkopuolella. Tällöin ne nojaavat lain tunnustamiin suojatoimiin, kuten tietosuojan riittävyyttä koskevaan päätökseen tai vakiosopimuslausekkeisiin. Emme myy tietojanne emmekä käytä niitä markkinointiin, emmekä tee Teitä koskevia automaattisia päätöksiä.

[Maksullisen käyttöönoton ehdot](/support/terms/) kattavat loput.

## Käsittelyn oikeusperuste

Koosteinen, evästeetön analytiikka julkisella sivustolla: oikeutettu etu,
GDPR:n 6 artiklan 1 kohdan f alakohta. Sen karkea tietäminen, kuinka moni löytää projektin, on
oikeasuhteista, eikä se voi tunnistaa ketään.

Maksullinen käyttöönotto ja tuki: Teidän pyytämienne toimien toteuttaminen ennen sopimusta
ja sopimuksen täyttäminen (6 artiklan 1 kohdan b alakohta) sekä laskujen säilyttäminen, koska laki
sitä edellyttää (6 artiklan 1 kohdan c alakohta).

## Oikeutenne

Emme säilytä tältä verkkosivustolta mitään Teitä koskevia henkilötietoja; mitään ei
tallenneta koosteisten lukujen lisäksi eikä sen lisäksi, mitä yllä mainitut
käsittelijät pitävät omissa lokeissaan. Meillä ei siis ole mitään Teidän tietojanne
vietäväksi tai poistettavaksi.

Jos olette kirjoittanut meille tai ollut asiakkaamme, voitte pyytää tiedon siitä, mitä
säilytämme, saada tiedot oikaistuiksi tai poistetuiksi, pyytää rajoittamaan niiden
käyttöä, saada ne käyttökelpoisessa muodossa tai vastustaa sitä, että käytämme niitä.
Poisto ei ulotu laskuihin, jotka meidän on lain mukaan säilytettävä. Jos nojaamme
suostumukseenne, voitte peruuttaa sen milloin tahansa. Kirjoittakaa osoitteeseen
<privacy@drumandbytes.com>, ja vastaamme kuukauden kuluessa.

Jos käytätte työkalua, tiedot ovat tietokoneellanne, Teidän hallinnassanne. Poistakaa
tietokanta, ja ne ovat poissa.

## Kuka vastaa

Delistdiä ylläpitää Drumandbytes OÜ (rekisterikoodi 17599202), Uus-Sadama tn 21-207,
10120 Tallinna, Viro. Kirjoittakaa osoitteeseen <privacy@drumandbytes.com> mistä tahansa
tällä sivulla olevasta, mukaan lukien yllä mainitut oikeudet.

Voitte myös nostaa asian julkisesti
[GitHub-issuena](https://github.com/drumandbytes/delistd/issues/new).

Jos katsotte, että olemme käsitelleet asian väärin, voitte valittaa Viron
tietosuojaviranomaiselle (Andmekaitse Inspektsioon, <https://www.aki.ee>) tai, jos
olette muualla EU:ssa tai ETA-alueella, oman maanne tietosuojaviranomaiselle; katsokaa [Tietosuojaviranomaiset](/fi/authorities/).
