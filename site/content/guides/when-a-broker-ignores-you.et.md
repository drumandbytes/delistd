---
title: "Kui vahendaja teid eirab"
description: "Kui andmevahendaja eirab teie taotlust: tähtajad, tõendid, mida alles hoida, kuidas esitada kaebus järelevalveasutusele ja mida oodata."
---

Enamik vahendajaid täidab taotluse, kui see on kohale jõudnud: töö teevad ära taotlus ise ja vastutus, mille see tekitab. Mõned ei tee, ja see on eskaleerimise tee.

## 1. Teadke tähtaega

- GDPR (EL/EMP): üks kuu päevast, mil vastutav töötleja taotluse kätte sai.
  Pikendatav kuni kahe kuu võrra ainult siis, kui ta on sellest põhjendustega
  esimese kuu jooksul teatanud.
- Ühendkuningriigi GDPR: sama, üks kuu, pikendatav kahe kuu võrra.
- CCPA (California): 45 päeva, pikendatav ühe korra kokku 90 päevani
  etteteatamisega.
- Muud USA osariikide seadused: tavaliselt 45 päeva (mõnel 30), sageli ühe
  pikendusega.

Automaatne "saime teie kirja kätte" ei ole vastus. Tähtaeg on möödas, kui
periood lõpeb ilma sisulise vastuse, kustutamise kinnituse ega põhjendatud
keeldumiseta.

## 2. Hoidke tõendeid

Käivitage `delistd export`. See koostab iga vahendaja kohta ühe dokumendi:
mis saadeti ja millal, taotluse koopia, iga vastus ja selle kuupäev, praegune
töövoo etapp ning selge nimekiri vastutavatest töötlejatest, kes on **tähtajast
mööda ja ilma sisulise vastuseta**. Tähtaega arvestatakse esimesest saatmisest pärast vahendaja viimast sisulist vastust; automaatsed kordussaatmised seda uuesti ei käivita. `--format html` prindib puhtalt PDF-iks,
mille saab kaebusele lisada.

Kaebus on tugevam, kui saate näidata:

- algset taotlust (kuupäev, adressaat, täistekst);
- tõendit, et see jõudis kohale (kiri ei põrganud tagasi, või vastus, mis seda
  tsiteerib);
- igasugust kättesaamiskinnitust või osalist vastust kuupäevadega;
- kuupäeva, mil tähtaeg möödus;
- keeldumise korral: nende nimetatud põhjust, et saaksite öelda, miks see ei
  päde.

`delistd export` paneb selle kõik kokku, välja arvatud teie e-posti pakkuja
tegelik kohaletoimetamise kinnitus; hoidke seegi alles.

## 3. Valige õige järelevalveasutus

GDPR-i artikli 77 alusel võite esitada kaebuse selle ELi/EMP riigi
andmekaitseasutusele, kus te elate, töötate või kus rikkumine toimus, valik
on teie. [Andmekaitseasutuste leht](/et/authorities/) loetleb need kõik;
`delistd export` nimetab ka teie riigi oma.

- Piiriülesed vahendajad: te esitate kaebuse ikkagi oma *kohalikule*
  asutusele. Mitmes ELi riigis tegutseva ettevõtte puhul koordineerib see
  asutus vahendaja "juhtiva" asutusega ühtse kontaktpunkti mehhanismi alusel;
  te ei pea välja selgitama, milline see on, ega kaebama välisriigis.
- Saksamaa: eraettevõtte vastu kaebuse korral pöörduge oma liidumaa (Land)
  järelevalveasutuse poole, mitte föderaalse BfDI poole. BfDI veebisait
  viitab 16 liidumaa asutuse nimekirjale.
- Ühendkuningriik: kaevake ICO-le aadressil
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Esitage kaebus

Iga asutus võtab kaebusi vastu tasuta, enamik veebivormi kaudu. Lisage:

- oma isiku- ja kontaktandmed;
- vahendaja nimi ja (kui teada) aadress;
- mida te küsisite ja millal ning et tuginesite artiklile 17;
- mida nad tegid või ei teinud, kuupäevadega;
- `delistd export` PDF ja oma e-kirjavahetus manustena;
- mida te soovite: korraldust, et nad teie andmed kustutaksid ja seda
  kinnitaksid.

Advokaati ei ole vaja ja te ei pea olema kannatanud konkreetset kahju.

## 5. Mida oodata

- Asutus peab teid kaebuse menetlemise käigust teavitama kolme kuu jooksul ja te võite
  pöörduda tema vastu kohtusse (artikkel 78), kui ta vaikib või jätab kaebuse
  mõjuva põhjuseta käsitlemata.
- Tulemused ulatuvad kirjast vahendajale (sageli üksi piisav) siduva
  kustutamiskorralduseni ja trahvini.
- Enamik asutusi on aeglased; juhtumid võivad võtta ühest mitme aastani.
  Kuid menetluses olev kaebus on ettevõttele juba iseenesest surve ja paljud vahendajad
  lahendavad üksiku taotluse, niipea kui asutus ühendust võtab.

## 6. Hüvitis

GDPR-i artikkel 82 annab õiguse hüvitisele rikkumisega põhjustatud
materiaalse *või* mittemateriaalse kahju eest (sealhulgas hingevalu).
Nõuded lähevad teie riigi tavalistesse tsiviilkohtutesse, sageli
lihtmenetluse kaudu. Ühe eiratud kustutamistaotluse eest mõistetavad summad
on tagasihoidlikud, kuid võimalus on olemas.

## 7. noyb ja kollektiivsed teed

[noyb.eu](https://noyb.eu) avaldab kasutusvalmis kaebuse malle ja võtab
mõnikord strateegilisi juhtumeid ise ette. Mõnes riigis lubatakse ka
tarbija- või privaatsusorganisatsioonidel esitada esindushagisid artikli 80
alusel.

## 8. Ameerika Ühendriigid

- California: teavitage mittereageerivast ettevõttest California Privacy
  Protection Agencyt (CPPA) või osariigi peaprokuröri.
- Muud osariigid: kaebused lähevad osariigi peaprokuröri büroole; kustutamise
  tegemata jätmise eest ei ole üldiselt eraõiguslikku hagiõigust.
- California DELETE Act: elanikud võivad saata ühe kustutamistaotluse kõigile
  registreeritud andmevahendajatele osariigi DROP platvormi kaudu
  ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Vahendajad on
  pidanud taotlusi töötlema alates 1. augustist 2026 ja neil on 45 päeva
  kustutamiseks pärast kokkulangevuse leidmist. Kasutage seda esimesena ning
  võtke seejärel eraldi ette vahendajad, kes teid eiravad.

---

*Miski sellest ei ole õigusnõu. Te vastutate ise selle eest, mida ükskõik millisele asutusele esitate.*
