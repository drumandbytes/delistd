---
title: "Kun tietovälittäjä sivuuttaa Teidät"
description: "Kun tietovälittäjä sivuuttaa pyyntönne: määräajat, säilytettävät todisteet ja miten valitetaan valvontaviranomaiselle sekä mitä odottaa."
---

Useimmat tietovälittäjät noudattavat pyyntöä heti, kun se saapuu: itse pyyntö ja sen luoma vastuu hoitavat asian. Jotkut eivät noudata, ja tämä on silloin etenemispolku.

## 1. Tuntekaa määräaika

- GDPR (EU/ETA): yksi kuukausi päivästä, jona rekisterinpitäjä sai pyynnön.
  Määräaikaa voidaan jatkaa enintään kahdella kuukaudella vain, jos se on kertonut siitä
  Teille perusteluineen ensimmäisen kuukauden aikana.
- UK GDPR: sama, yksi kuukausi, jatkettavissa kahdella.
- CCPA (Kalifornia): 45 päivää, kerran pidennettävissä yhteensä 90 päivään ilmoituksella.
- Muut Yhdysvaltain osavaltioiden lait: tyypillisesti 45 päivää (joissain 30), usein yksi pidennys.

Automaattinen "saimme sähköpostinne" ei ole vastaus. Määräaika on ylitetty, kun aika
kuluu umpeen ilman asiasisältöistä vastausta, poistovahvistusta tai perusteltua
kieltäytymistä.

## 2. Säilyttäkää todisteet

Ajakaa `delistd export`. Se tuottaa yhden asiakirjan välittäjää kohti: mitä lähetettiin ja
milloin, kopion pyynnöstä, jokaisen vastauksen ja sen päivämäärän, nykyisen
putkivaiheen sekä erillisen luettelon rekisterinpitäjistä, joiden **määräaika on
ylittynyt ilman asiasisältöistä vastausta**. Määräaika lasketaan ensimmäisestä lähetyksestä välittäjän viimeisimmän asiasisältöisen vastauksen jälkeen; automaattiset uudelleenlähetykset eivät aloita sitä alusta. `--format html` tulostuu siististi PDF:ksi
valituksen liitteeksi.

Valitus on vahvempi, jos voitte osoittaa:

- alkuperäisen pyynnön (päivämäärä, vastaanottaja, koko teksti);
- todisteen sen perillemenosta (ei palautusta tai vastaus, jossa siihen viitataan);
- kaikki vastaanottokuittaukset tai osittaiset vastaukset päivämäärineen;
- päivämäärän, jona määräaika umpeutui;
- kieltäytymisen tapauksessa: niiden ilmoittaman syyn, jotta voitte sanoa, miksi se ei
  päde.

`delistd export` kokoaa kaiken tämän paitsi sähköpostipalveluntarjoajanne raakaa
toimituskuittausta; säilyttäkää sekin.

## 3. Valitkaa oikea valvontaviranomainen

GDPR:n 77 artiklan nojalla voitte tehdä valituksen sen EU/ETA-maan tietosuojaviranomaiselle,
jossa asutte, jossa työskentelette tai jossa rikkominen tapahtui, valintanne mukaan.
[Viranomaissivu](/fi/authorities/) listaa kaikki; `delistd export` nimeää myös
oman maanne viranomaisen.

- Rajat ylittävät välittäjät: teette valituksen silti *paikalliselle* viranomaiselle.
  Jos yritys toimii useassa EU-maassa, kyseinen viranomainen tekee yhteistyötä
  välittäjän "johtavan" valvontaviranomaisen kanssa niin sanotussa yhden luukun
  järjestelmässä; Teidän ei tarvitse selvittää, mikä se on, eikä valittaa
  ulkomaille.
- Saksa: yksityistä yritystä koskevassa valituksessa kääntykää oman osavaltionne (Land)
  valvontaviranomaisen puoleen, ei liittovaltion BfDI:n. BfDI:n sivusto linkittää
  16 osavaltioviranomaisen luettelon.
- Britannia: tehkää valitus ICO:lle osoitteessa
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Tehkää valitus

Jokainen viranomainen ottaa valituksia vastaan maksutta, useimmat verkkolomakkeella.
Sisällyttäkää:

- tunnistamis- ja yhteystietonne;
- välittäjän nimi ja (jos tiedossa) osoite;
- mitä pyysitte ja milloin sekä että vetositte 17 artiklaan;
- mitä ne tekivät tai jättivät tekemättä, päivämäärineen;
- `delistd export` -PDF ja sähköpostitietonne liitteinä;
- mitä haluatte: määräyksen, että ne poistavat tietonne ja vahvistavat sen.

Ette tarvitse lakimiestä, eikä Teidän tarvitse olla kärsinyt erityistä vahinkoa.

## 5. Mitä odottaa

- Viranomaisen on ilmoitettava Teille etenemisestä kolmen kuukauden kuluessa, ja voitte
  riitauttaa sen tuomioistuimessa (78 artikla), jos se vaikenee tai hylkää asian
  ilman hyvää syytä.
- Lopputulokset vaihtelevat välittäjälle lähetetystä kirjeestä (usein jo sellaisenaan
  riittävä) sitovaan poistomääräykseen ja sakkoon.
- Useimmat viranomaiset ovat hitaita; asiat voivat kestää yhdestä useaan vuoteen. Mutta
  avoin valitus on sinänsä painostusta yritystä kohtaan, ja moni välittäjä hoitaa
  yksittäisen pyynnön heti, kun viranomainen ottaa yhteyttä.

## 6. Korvaus

GDPR:n 82 artikla antaa oikeuden korvaukseen asetuksen rikkomisesta aiheutuneesta aineellisesta
*tai* aineettomasta vahingosta (mukaan lukien henkinen kärsimys). Korvausvaatimukset
kulkevat oman maanne yleisten siviilituomioistuinten kautta, usein
pienvaatimusmenettelyssä. Yksittäisestä sivuutetusta poistopyynnöstä
tuomitut summat ovat vaatimattomia, mutta mahdollisuus on olemassa.

## 7. noyb ja kollektiiviset reitit

[noyb.eu](https://noyb.eu) julkaisee käyttövalmiita valituspohjia ja ottaa joskus
strategisia tapauksia suoraan hoitaakseen. Joissakin maissa myös kuluttaja- tai
tietosuojajärjestöt voivat 80 artiklan nojalla tehdä valituksen tai nostaa kanteen rekisteröityjen puolesta.

## 8. Yhdysvallat

- Kalifornia: ilmoittakaa vastaamaton yritys California Privacy Protection Agencylle
  (CPPA) tai osavaltion oikeusministerille (Attorney General).
- Muut osavaltiot: valitukset menevät osavaltion oikeusministerin toimistolle;
  poistamatta jättämisestä ei yleensä ole yksityistä kanneoikeutta.
- Kalifornian DELETE Act: asukkaat voivat lähettää yhden poistopyynnön kaikille
  rekisteröidyille tietovälittäjille osavaltion DROP-alustan kautta
  ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Välittäjien on pitänyt
  käsitellä pyynnöt 1. elokuuta 2026 alkaen, ja niillä on 45 päivää aikaa poistaa
  tiedot täsmäytyksen jälkeen. Käyttäkää sitä ensin ja jahdatkaa sitten yksittäisiä
  välittäjiä, jotka sivuuttavat Teidät.

---

*Mikään tästä ei ole oikeudellista neuvontaa. Vastaatte itse siitä, mitä lähetätte
mille tahansa viranomaiselle.*
