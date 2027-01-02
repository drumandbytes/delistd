---
title: "Turvallisuus- ja tietosuojamalli"
description: "Mitä Delistd tallentaa, mitä poistuu tietokoneeltanne, miten sähköpostin salasanat suojataan ja mitä tarkistuksia sovelletaan välittäjien vastauksiin, linkkeihin ja luettelopäivityksiin."
---

*Tämä on käännös mukavuuden vuoksi; englanninkielinen versio on ensisijainen.*

Delistd toimii omalla tietokoneellanne. Tällä sivulla kerrotaan, mitä se säilyttää, mitä se lähettää ja miten se käsittelee syötettä, johon se ei voi luottaa. Kuvatut tarkistukset ovat koodissa.

## Mitä poistuu tietokoneeltanne

- Poistopyynnöt lähtevät sähköpostitililtänne tietovälittäjille. Delistd lukee vastaukset omaan postilaatikkoonne kirjautumalla. Jos otatte kopiot käyttöön (oletuksena pois päältä), jokainen sähköposti lähetetään myös omaan osoitteeseenne.
- Opt-out-lomakkeet ja vahvistuslinkit avautuvat välittäjän omalla verkkosivustolla.
- GitHub saa pyynnön julkisesta välittäjäluettelosta, kun pyydätte päivitystä. Mitään tietojanne ei lähetetä. Jos otatte käyttöön ilmoituksen uusista luetteloista (oletuksena pois käytöstä), Delistd kysyy lisäksi kerran päivässä. Myös Delistdiin yhdistetty tekoälyavustaja voi tehdä kyselyn.
- Outlook.com-tilit kirjautuvat suoraan Microsoftiin.
- Mitään ei lähde Delistd-projektille. Tiliä, synkronointia tai telemetriaa ei ole.

## Mitä tallennetaan

Profiilinne, asetuksenne ja historianne ovat tiedostoja kansiossa `~/.delistd`. Asetustiedosto on vain Teidän luettavissanne. Sähköpostin salasanat salataan koneeseenne ja käyttäjäänne sidotulla avaimella, joten kopioitu tiedosto ei toimi muualla. Voitte lisätä salalauseen; sen jälkeen salasanoja ei voi purkaa ilman sitä, eikä palautusta ole, jos unohdatte sen. Tilien poistamisen tarkistuslistan merkintänne tallennetaan historiatietokantaan, ei koskaan asetustiedostoon.

## Verkkokäyttöliittymä

Se kuuntelee vain localhostia eikä siinä ole kirjautumista. Se hylkää pyynnöt muille isäntänimille ja muiden verkkosivustojen käynnistämät pyynnöt. Jos ajatte sitä kontissa, julkaiskaa portti vain osoitteeseen `127.0.0.1`.

## Vastauksiin ei voi luottaa

- Vastaus, joka kuulostaa ”valmista” tai ”meillä ei ole tietoja Teistä”, muuttaa pyynnön tilaa vain, jos vastaanottava postipalvelin takasi lähettäjän (DMARC- tai DKIM-tarkistus läpäisty) tai vastaus lainaa lähettämäänne viestiä. Muussa tapauksessa se säilytetään luettavaksenne ja merkitään tarkistettavaksi.
- Palautusilmoitusta, jolla ei ole tällaista todistetta, ei koskaan käytetä välittäjän osoitteen poistamiseen automaattisesti.
- Jos yhdellä postilaatikolla on useita profiileja, vastaus arkistoidaan sen profiilin alle, jonka viestiä se lainaa.
- Vahvistuslinkit avataan vain, jos ne käyttävät `https`-protokollaa, osoittavat lähettävän välittäjän omaan verkkotunnukseen ja pysyvät siellä jokaisessa uudelleenohjauksessa. Lomakkeet täytetään vain välittäjän omilla `https`-sivuilla.

## Välittäjäluettelo

Päivitykset on allekirjoitettu. Delistd hylkää luettelot, joita ei ole allekirjoitettu sen avaimella, eikä tätä tarkistusta voi poistaa käytöstä. Luettelo ratkaisee, minne tietonne lähetetään sähköpostilla. Päivitys tarkistetaan ennen kuin se korvaa mitään, ja Delistd hylkää päivityksen, jossa yli 20 % olemassa olevista välittäjistä on vaihtanut sähköpostiosoitteensa, opt-out-linkkinsä tai verkkosivustonsa (tai on lisätty tai poistettu), ellette anna valitsinta `--force`. Delistdin päivityksen jälkeen uuteen versioon sisäänrakennettu luettelo on ensisijainen vanhempaan lataukseen nähden, kunnes päivitätte uudelleen.

## Lähetysrajat

Päivittäinen raja (oletuksena 450) lasketaan koko postilaatikolle: samalta tililtä lähettävät profiilit jakavat sen, samoin tilin poistamista koskevat sähköpostit. Delistd pysähtyy kolmen peräkkäisen todennusvirheen jälkeen.

Kaikki yksityiskohdat ovat [turvallisuusdokumentaatiossa](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Ilmoittakaa ongelmasta avaamalla [GitHub-issue](https://github.com/drumandbytes/delistd/issues) tai kirjoittamalla osoitteeseen {{< param supportEmail >}}.

## Haavoittuvuuden ilmoittaminen

Älkää avatko julkista issuea tietoturvahaavoittuvuudesta. Käyttäkää GitHubin [yksityistä haavoittuvuusilmoitusta](https://github.com/drumandbytes/delistd/security/advisories/new) tai kirjoittakaa osoitteeseen contact@drumandbytes.com. Saatte vastaanottovahvistuksen 5 arkipäivän kuluessa ja ensimmäisen arvion 10 arkipäivän kuluessa. Korjaukset mainitaan julkaisutiedoissa. Koko käytäntö on [Drumandbytesin tietoturvakäytännössä](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Älkää koskaan liittäkö mukaan salasanaa tai tunnistetta.
