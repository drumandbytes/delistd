---
title: "Tiekartta"
description: "Mitä Delistd tekee seuraavaksi, mitä harkitaan ja mitä on jo julkaistu. Teemoja ilman päivämääriä."
---

Tämä on luettelo aikomuksista ilman päivämääriä, eikä mikään niistä ole lupaus. Se kattaa sen, mitä projekti aikoo tehdä ja mitä ei, noin seuraavan vuoden ajalta. Jo julkaistu löytyy [muutoslokista](/changelog/). Ideat ja äänet ovat tervetulleita [Discussions](https://github.com/drumandbytes/delistd/discussions)-palstalle.

## Seuraavaksi: versio 4.0

Pääversio, koska molemmista alla olevista tulee osa [vakaussopimusta](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**Tietovälittäjälista dataversiona.** Nyt lista on YAML-tiedosto, joka haetaan päähaarasta. Suunnitelma:

- Välittäjälista, tilien poiston tarkistuslista ja tietosuojaviranomaisten luettelo julkaistaan päivättyinä, versioituina ja allekirjoitettuina julkaisuina. YAML pysyy lähteenä, jota avustajat muokkaavat; CI kokoaa siitä pienen paketin.
- Päivittäminen tarkoittaa ”hae uusi julkaisu”, ja mukana on muistiinpano muutoksista. Se ei enää vaadi uutta sovellusversiota.
- Valinnainen ilmoitus uudesta listasta. Se on oletuksena pois päältä ja kysyy kerran. Kun sen kytkee päälle, sovellus hakee yhden pienen tiedoston korkeintaan kerran päivässä, ja [tietosuojasivu](/fi/privacy/) kertoo asiasta. Ilman sitä mitään ei kontaktoida, ellet paina päivityspainiketta.

**MCP-palvelin ei enää kokeellinen.** `delistd mcp` vakiintuu, kun testi on lukinnut sen ja se on kestänyt yhden julkaisun: pintatesti ja skeemojen siirrettävyystesti lukitsevat työkalujen nimet, argumentit ja skeemat, ja CI-työ tarkistaa sen toisella asiakkaalla. Siihen asti se on sopimuksen ulkopuolella.

## Ei suunnitelmissa

- **Isännöity versio.** Tiliä, synkronointia tai telemetriaa ei ole, eikä projekti koskaan saa tietojasi. Palvelu, joka säilyttäisi tietosi, rikkoisi tämän, joten Delistd pysyy jonakin, jota ajat itse.
- **Mikä tahansa, joka ottaa itsestään yhteyttä projektiin.** Ainoa valinnainen ulospäin suuntautuva tarkistus tiekartalla on yllä mainittu välittäjälistan ilmoitus, ja se on oletuksena pois päältä.

## Harkinnassa

- **Suunnittelujärjestelmä.** Dokumentoitu joukko komponentteja ja tokeneita, tyyliopassivu, joka näyttää jokaisen kaikissa tiloissa, ja saavutettavuustarkistus CI:ssä. Käyttöliittymässä on jo palaset; tämä kirjaisi ne ylös ja pitäisi ne yhdenmukaisina.
- **Käyttöliittymäasetukset.** Lisää valintoja siitä, miltä käyttöliittymä näyttää ja miten se toimii. Mitkä, on auki; kerro meille Discussions-palstalla.
- **Mac App Store, iPhone ja iPad.** Selvityksessä. Hiekkalaatikossa toimiva Mac-sovellus verkkokäyttöliittymän ympärillä voisi rajoittaa selainautomaatiota ja ajastettuja ajoja. iPhone ja iPad ovat vaikeampia: iOS ei anna sovelluksen pyöriä taustalla niin kuin Delistd seuraa postilaatikkoasi, joten se olisi eri sovellus eikä siirros. Toistaiseksi tämä on tutkimusta. Allekirjoitetut ja notarisoidut lataukset Storen ulkopuolella tulevat ensin; itse Store pysyy tutkimuksena.

## Äskettäin julkaistu

- Kirjeet Yhdistyneelle kuningaskunnalle ja Hongkongille, jotta jokainen 19 maasta, joilla on paikallinen tietosuojalaki, saa kirjeen omaa lakiaan varten (3.7).
- Muistutuskirje, kun välittäjä ei ole vastannut määräaikaan mennessä, myös turkkilaisena KVKK-versiona, sekä valinta lähettää vain nimesi, sähköpostiosoitteesi ja maasi.
- Toisesta verkkotunnuksesta tai välittäjän oman verkkotunnuksen aliverkkotunnuksesta tulevat vastaukset yhdistetään oikeaan pyyntöön. Vastaukset, jotka eivät täsmää mihinkään, listataan, jotta voit liittää yhden välittäjälle käsin, sovelluksessa ja MCP:n kautta.
- Lisää brittiläisiä välittäjiä, kolme viranomaista lisää (Indonesia, Taiwan, Hongkong) sekä valituksen varoitukset, kuten Turkin ja Japanin jättösäännöt, omalla kielelläsi.
- CI:n ulkoasutarkistus, joka lataa sivuston ja sovelluksen kaikilla 35 kielellä ja epäonnistuu, jos teksti katkeaa tai ylittää reunan.
- Vastaukset, jotka pyytävät mobiilimainostunnusta, merkitään, ja voit vastata lähettämättä sitä kenellekään muulle (3.5).
- Tilien poiston tarkistuslista, jossa on linkki jokaisen palvelun omalle poistosivulle.
- [Interaktiivinen demo](/try/fi/) kuvitteellisilla tiedoilla, 35 kielellä.
