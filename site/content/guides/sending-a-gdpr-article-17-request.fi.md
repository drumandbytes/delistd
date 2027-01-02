---
title: "GDPR:n 17 artiklan mukaisen pyynnön lähettäminen"
description: "GDPR:n 17 artiklan mukaisen poistopyynnön lähettäminen: mitä kirjoittaa, kenelle lähettää, miten välittäjien on vastattava ja mihin poikkeuksiin ne voivat laillisesti vedota."
---

Jos asutte EU:ssa tai ETA-alueella, **GDPR:n 17 artikla** antaa Teille oikeuden vaatia
yritystä poistamaan sen hallussa olevat Teitä koskevat henkilötiedot. Tietovälittäjät ovat GDPR:ssä
"rekisterinpitäjiä", ja tämä oikeus koskee niitä suoraan; ei ole väliä, ettette ole
koskaan rekisteröitynyt niiden asiakkaaksi tai että yritys sijaitsee EU:n ulkopuolella,
kunhan se käsittelee EU:ssa olevien ihmisten tietoja.

## Mitä "henkilötiedoillanne" tarkoitetaan

Kaikkea, mikä tunnistaa Teidät tai voidaan yhdistää Teihin: nimeänne, osoitteitanne
(nykyisiä ja entisiä), puhelinnumeroitanne, sähköpostiosoitteitanne, syntymäaikaanne,
sukulaisianne ja tuttavianne, työ- ja kiinteistötietojanne sekä kaikkia profiileja tai
pisteytyksiä, jotka tietovälittäjä on niistä rakentanut. Teillä on oikeus saada **kaikki**
poistettua, ei vain esikatselusivulla näkyviä kenttiä.

## Mitä lähettää

Lyhyt sähköposti riittää. Siinä on oltava:

1. **Tunnistetietonne**: koko nimi, sähköpostiosoite ja (jotta tietue löytyy)
   postiosoite sekä mahdolliset entiset nimet, sähköpostiosoitteet tai osoitteet,
   joilla välittäjä on voinut indeksoida Teidät.
2. **Pyyntö**: että käytätte **GDPR:n 17 artiklan** mukaista oikeuttanne tietojen poistamiseen ja
   haluatte kaikki Teitä koskevat henkilötiedot poistettaviksi.
3. **Pyyntö saada kirjallinen vahvistus**, kun poisto on tehty.
4. Halutessanne viittaus **19 artiklaan**: välittäjän on myös ilmoitettava poistosta
   jokaiselle taholle, jolle se myi tai luovutti tietonne (paitsi jos tämä osoittautuu
   mahdottomaksi tai vaatii kohtuutonta vaivaa), ja sen on nimettävä nämä
   vastaanottajat, jos pyydätte.

Perustetta ei tarvitse antaa. "Tietoja ei enää tarvita siihen tarkoitukseen, johon ne
kerättiin" ja "vastustan käsittelyä" (17 artiklan 1 kohdan a ja c alakohta) pätevät kumpikin
välittäjään lähtökohtaisesti.

Delistdin `gdpr`-pohja kattaa kaiken tämän. Jos haluatte lähettää sen itse, ajakaa
`delistd draft <broker-id>` (tai avatkaa verkkokäyttöliittymän **Sähköposti**-sivu) ja liittäkää
tulos sähköpostiohjelmaanne.

## Kenelle lähettää

Välittäjän tietosuoja- tai tietosuojavastaavan osoitteeseen. [Välittäjähakemisto](/fi/brokers/)
näyttää kunkin välittäjän osalta Delistdin tallentaman osoitteen; jos välittäjä ottaa
pyyntöjä vastaan vain verkkolomakkeella tai omalla portaalillaan, näytetään sen linkki.
Lomakkeen käyttö on sallittua; lakisääteinen määräaika on sama.

## Henkilöllisyyden vahvistaminen

Välittäjä voi pyytää Teitä vahvistamaan henkilöllisyytenne ennen toimiaan (12 artiklan 6 kohta),
mutta pyynnön on oltava **oikeasuhteinen**. Sen sähköpostiosoitteen vahvistaminen, joka
välittäjällä jo on, tai muutaman tietonne täsmäyttäminen tietueeseen on kohtuullista.
Koko passikopio yleensä ei ole; jos lähetätte henkilöllisyystodistuksen lainkaan, peittäkää
valokuva, asiakirjan numero ja kaikki kentät, joita tietueenne täsmäyttämiseen ei
tarvita. Yhden kuukauden määräaika keskeytyy vain siksi ajaksi, jonka oikeasuhteiseen
vahvistuspyyntöön vastaaminen Teiltä todella vie.

## Mitä seuraavaksi tapahtuu

- Rekisterinpitäjällä on **yksi kuukausi** pyynnön vastaanottamisesta vastata. Se voi
  jatkaa määräaikaa **enintään kahdella kuukaudella** todella monimutkaisten tai
  lukuisten pyyntöjen vuoksi, mutta vain jos se ilmoittaa Teille jatkamisesta *ja
  sen syystä* ensimmäisen kuukauden aikana. Pelkkä poisto on harvoin niin
  monimutkainen, että se oikeuttaisi tähän.
- Vastauksella tarkoitetaan asiasisältöistä vastausta, "tehty" tai perusteltua
  kieltäytymistä, ei automaattista vastaanottokuittausta.
- Jos ne kieltäytyvät kokonaan tai osittain, niiden on kerrottava **miksi**, mihin
  poikkeukseen ne vetoavat ja että voitte valittaa valvontaviranomaiselle ja nostaa
  kanteen tuomioistuimessa.
- Ne eivät saa periä maksua, ellei pyyntö ole "ilmeisen perusteeton tai kohtuuton";
  yksittäinen tavallinen poistopyyntö ei ole kumpaakaan.

## Poikkeukset, joihin tietovälittäjä voi laillisesti vedota

17 artiklan 3 kohta sallii rekisterinpitäjän säilyttää *tiettyjä* tietoja pyynnöstänne
huolimatta, jos ne ovat edelleen tarpeen:

- sananvapauden ja tiedonvälityksen vapauden käyttämiseksi;
- lakisääteisen velvoitteen noudattamiseksi tai yleistä etua koskevan tehtävän
  suorittamiseksi;
- yleisen edun mukaista arkistointia, tieteellistä tai historiallista tutkimusta tai
  tilastointia varten;
- oikeudellisen vaateen laatimiseksi, esittämiseksi tai puolustamiseksi.

Tietovälittäjän kohdalla nämä eivät lähes koskaan kata itse markkinointi- tai
henkilöhakuprofiilia. Jos niihin vedotaan, pyytäkää niitä yksilöimään, mihin tietoihin
poikkeus tarkalleen soveltuu, ja poistamaan loput.

## "Meillä ei ole tietoja Teistä"

Jotkut välittäjät, erityisesti mainontayritykset, tunnistavat tietueensa evästeiden tai
laitetunnisteiden eikä nimenne perusteella, ja saattavat vastata, etteivät löydä Teitä.
Pyytäkää niitä vahvistamaan kirjallisesti, ettei nimeenne, sähköpostiosoitteeseenne tai
postiosoitteeseenne yhdistettyjä tietoja säilytetä, ja poistamaan kaiken, mikä myöhemmin
täsmää. Tuo kirjallinen "ei tietoja" -vastaus on sinänsä hyödyllinen todiste.

## Liittyvät oikeudet

- **15 artikla (oikeus saada pääsy tietoihin)**: kysykää, mitä tietoja niillä on Teistä ja kenelle ne ovat ne
  luovuttaneet, ennen poistopyyntöä tai sen ohella.
- **21 artikla (vastustamisoikeus)**: suoramarkkinointia varten tapahtuvaa käsittelyä voitte
  vastustaa ilman perusteluja, ja rekisterinpitäjän on lopetettava se; poikkeusta ei ole.

## Jos ne sivuuttavat Teidät

Katsokaa [Kun välittäjä sivuuttaa Teidät](/fi/guides/when-a-broker-ignores-you/).
