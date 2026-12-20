---
title: "GDPR:n 17 artiklan mukaisen pyynnön lähettäminen"
description: "GDPR:n 17 artiklan mukaisen poistopyynnön lähettäminen: mitä kirjoittaa, kenelle lähettää, miten välittäjien on vastattava ja mihin poikkeuksiin ne voivat laillisesti vedota."
---

Jos asut EU:ssa tai ETA-alueella, **GDPR:n 17 artikla** antaa sinulle oikeuden vaatia
yritystä poistamaan sen hallussa olevat sinua koskevat henkilötiedot. Tietovälittäjät ovat GDPR:ssä
"rekisterinpitäjiä", ja tämä oikeus koskee niitä suoraan; ei ole väliä, ettet ole
koskaan rekisteröitynyt niiden asiakkaaksi tai että yritys sijaitsee EU:n ulkopuolella,
kunhan se käsittelee EU:ssa olevien ihmisten tietoja.

## Mitä "henkilötiedoillasi" tarkoitetaan

Kaikkea, mikä tunnistaa sinut tai voidaan yhdistää sinuun: nimeäsi, osoitteitasi
(nykyisiä ja entisiä), puhelinnumeroitasi, sähköpostiosoitteitasi, syntymäaikaasi,
sukulaisiasi ja tuttaviasi, työ- ja kiinteistötietojasi sekä kaikkia profiileja tai
pisteytyksiä, jotka tietovälittäjä on niistä rakentanut. Sinulla on oikeus saada **kaikki**
poistettua, ei vain esikatselusivulla näkyviä kenttiä.

## Mitä lähettää

Lyhyt sähköposti riittää. Siinä on oltava:

1. **Tunnistetietosi**: koko nimi, sähköpostiosoite ja (jotta tietue löytyy)
   postiosoite sekä mahdolliset entiset nimet, sähköpostiosoitteet tai osoitteet,
   joilla välittäjä on voinut indeksoida sinut.
2. **Pyyntö**: että käytät **GDPR:n 17 artiklan** mukaista oikeuttasi tietojen poistamiseen ja
   haluat kaikki sinua koskevat henkilötiedot poistettaviksi.
3. **Pyyntö saada kirjallinen vahvistus**, kun poisto on tehty.
4. Halutessasi viittaus **19 artiklaan**: välittäjän on myös ilmoitettava poistosta
   jokaiselle taholle, jolle se myi tai luovutti tietosi (paitsi jos tämä osoittautuu
   mahdottomaksi tai vaatii kohtuutonta vaivaa), ja sen on nimettävä nämä
   vastaanottajat, jos pyydät.

Perustetta ei tarvitse antaa. "Tietoja ei enää tarvita siihen tarkoitukseen, johon ne
kerättiin" ja "vastustan käsittelyä" (17 artiklan 1 kohdan a ja c alakohta) pätevät kumpikin
välittäjään lähtökohtaisesti.

Delistdin `gdpr`-pohja kattaa kaiken tämän. Jos haluat lähettää sen itse, aja
`delistd draft <broker-id>` (tai avaa verkkokäyttöliittymän **Sähköposti**-sivu) ja liitä
tulos sähköpostiohjelmaasi.

## Kenelle lähettää

Välittäjän tietosuoja- tai tietosuojavastaavan osoitteeseen. [Välittäjähakemisto](/fi/brokers/)
näyttää kunkin välittäjän osalta Delistdin tallentaman osoitteen; jos välittäjä ottaa
pyyntöjä vastaan vain verkkolomakkeella tai omalla portaalillaan, näytetään sen linkki.
Lomakkeen käyttö on sallittua; lakisääteinen määräaika on sama.

## Henkilöllisyyden vahvistaminen

Välittäjä voi pyytää sinua vahvistamaan henkilöllisyytesi ennen toimiaan (12 artiklan 6 kohta),
mutta pyynnön on oltava **oikeasuhteinen**. Sen sähköpostiosoitteen vahvistaminen, joka
välittäjällä jo on, tai muutaman tietosi täsmäyttäminen tietueeseen on kohtuullista.
Koko passikopio yleensä ei ole; jos lähetät henkilöllisyystodistuksen lainkaan, peitä
valokuva, asiakirjan numero ja kaikki kentät, joita tietueesi täsmäyttämiseen ei
tarvita. Yhden kuukauden määräaika keskeytyy vain siksi ajaksi, jonka oikeasuhteiseen
vahvistuspyyntöön vastaaminen sinulta todella vie.

## Mitä seuraavaksi tapahtuu

- Rekisterinpitäjällä on **yksi kuukausi** pyynnön vastaanottamisesta vastata. Se voi
  jatkaa määräaikaa **enintään kahdella kuukaudella** todella monimutkaisten tai
  lukuisten pyyntöjen vuoksi, mutta vain jos se ilmoittaa sinulle jatkamisesta *ja
  sen syystä* ensimmäisen kuukauden aikana. Pelkkä poisto on harvoin niin
  monimutkainen, että se oikeuttaisi tähän.
- Vastauksella tarkoitetaan asiasisältöistä vastausta, "tehty" tai perusteltua
  kieltäytymistä, ei automaattista vastaanottokuittausta.
- Jos ne kieltäytyvät kokonaan tai osittain, niiden on kerrottava **miksi**, mihin
  poikkeukseen ne vetoavat ja että voit valittaa valvontaviranomaiselle ja nostaa
  kanteen tuomioistuimessa.
- Ne eivät saa periä maksua, ellei pyyntö ole "ilmeisen perusteeton tai kohtuuton";
  yksittäinen tavallinen poistopyyntö ei ole kumpaakaan.

## Poikkeukset, joihin tietovälittäjä voi laillisesti vedota

17 artiklan 3 kohta sallii rekisterinpitäjän säilyttää *tiettyjä* tietoja pyynnöstäsi
huolimatta, jos ne ovat edelleen tarpeen:

- sananvapauden ja tiedonvälityksen vapauden käyttämiseksi;
- lakisääteisen velvoitteen noudattamiseksi tai yleistä etua koskevan tehtävän
  suorittamiseksi;
- yleisen edun mukaista arkistointia, tieteellistä tai historiallista tutkimusta tai
  tilastointia varten;
- oikeudellisen vaateen laatimiseksi, esittämiseksi tai puolustamiseksi.

Tietovälittäjän kohdalla nämä eivät lähes koskaan kata itse markkinointi- tai
henkilöhakuprofiilia. Jos niihin vedotaan, pyydä niitä yksilöimään, mihin tietoihin
poikkeus tarkalleen soveltuu, ja poistamaan loput.

## "Meillä ei ole tietoja sinusta"

Jotkut välittäjät, erityisesti mainontayritykset, tunnistavat tietueensa evästeiden tai
laitetunnisteiden eikä nimesi perusteella, ja saattavat vastata, etteivät löydä sinua.
Pyydä niitä vahvistamaan kirjallisesti, ettei nimeesi, sähköpostiosoitteeseesi tai
postiosoitteeseesi yhdistettyjä tietoja säilytetä, ja poistamaan kaiken, mikä myöhemmin
täsmää. Tuo kirjallinen "ei tietoja" -vastaus on sinänsä hyödyllinen todiste.

## Liittyvät oikeudet

- **15 artikla (oikeus saada pääsy tietoihin)**: kysy, mitä tietoja niillä on sinusta ja kenelle ne ovat ne
  luovuttaneet, ennen poistopyyntöä tai sen ohella.
- **21 artikla (vastustamisoikeus)**: suoramarkkinointia varten tapahtuvaa käsittelyä voit
  vastustaa ilman perusteluja, ja rekisterinpitäjän on lopetettava se; poikkeusta ei ole.

## Jos ne sivuuttavat sinut

Katso [Kun välittäjä sivuuttaa sinut](/fi/guides/when-a-broker-ignores-you/).
