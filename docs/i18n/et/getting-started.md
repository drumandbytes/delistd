<!-- description: Samm-sammuline seadistus esmakordsetele kasutajatele: laadige Delistd alla, looge Gmaili rakenduse parool, käivitage seadistusviisard ja saatke oma esimesed kustutamistaotlused. -->

# Alustamine samm-sammult

See juhend on mõeldud inimestele, kes ei ole kunagi käsurida ega ise majutatavat tööriista kasutanud. See võtab umbes 15 minutit. Kui jääte hätta, hüpake jaotisse [Tõrkeotsing](#tõrkeotsing).

Delistd töötab teie enda arvutis ja meil ei ole selle jaoks serverit. Kuhu teie andmed lähevad:

- **Teie e-posti pakkuja** (Gmail jne): saab Delistdi saadetud kirjad ja lubab sel teie rakenduse parooliga vastuseid lugeda.
- **Andmevahendajad**: saavad teie kustutamistaotlused, mis sisaldavad teie nime ja kõiki teie sisestatud andmeid. Loobumisvormid ja kinnituslingid avavad samuti vahendajate veebisaite. Iga vahendaja, kellele kirjutate, saab need, ka need, kellel ei olegi teie kohta midagi.
- **GitHub**: ainult siis, kui klõpsate „Uuenda andmevahendajate nimekirja“ (või käivitate `delistd update-brokers`), ja siis laadib Delistd alla avaliku faili. Teie andmeid ei saadeta.
- **Teie tehisintellekti agent**: ainult siis, kui lülitate sisse eksperimentaalse [MCP funktsiooni](mcp.md).

Delistdi projektile ei lähe midagi ning jälgimist ega telemeetriat ei ole.

## Enne alustamist

Vajate:

- Arvutit, millel töötab macOS, Windows või Linux. Delistd ei ole telefonirakendus.
- E-posti aadressi, millelt olete nõus saatma (Gmail, iCloud, Fastmail ja teised töötavad). Delistd saadab iga kustutamistaotluse sealt, nii et vahendajate vastused jõuavad teie sisendkausta.
- Oma nime ja, kui soovite, et vahendajad teid usaldusväärselt leiaksid, oma postiaadressi.

Te ei pea oskama programmeerida.

## Samm 1: Otsustage, kuidas e-kirjad saadetakse

Delistd võib e-kirjad teie eest saata või anda need teile endale saatmiseks. Valige praegu, sest see määrab, mida hiljem sisestate.

| | Delistd saadab need | Saadate need ise |
|---|---|---|
| Seadistus | Üks lisasamm: looge rakenduse parool (allpool) | Midagi pole vaja seadistada |
| Delistdile antav parool | Rakenduse parool, mitte teie tegelik | Puudub |
| Vaev vahendaja kohta | Saatmiseks mitte mingit; mõni vastus vajab teie tegevust | Avage, vaadake üle ja saatke iga kiri käsitsi |
| Sobib | Enamikule inimestest | Inimestele, kes ei anna ühelegi tööriistale e-posti juurdepääsu |

Kui valite "saadan ise", liikuge edasi [Sammu 5](#samm-5-käivitage-seadistusviisard) juurde ja valige e-posti lehel valik **Jäta vahele**. Kuidas see töötab, vaadake jaotisest [Käsitsi saatmine](#käsitsi-saatmine).

## Samm 2: Hankige rakenduse parool (Gmail)

Delistd ei küsi teie Google'i parooli. See küsib **rakenduse parooli**, eraldi 16-märgilist parooli, mille Google loob ühe rakenduse jaoks. See saab ainult kirju saata ja lugeda, te võite selle igal ajal kustutada ning teie tegelik Google'i parool jääb privaatseks.

Delistd ei kasuta "Sign in with Google" (OAuth). Google nõuab selleks rakenduse ülevaatust, mida ise majutatav avatud lähtekoodiga tööriist ei saa mõistlikult läbida. Rakenduse parool on toetatud alternatiiv.

1. Minge aadressile [myaccount.google.com/security](https://myaccount.google.com/security) ja logige sisse.
2. Leidke **2-Step Verification**. Kui seal on **Off**, lülitage see sisse ja järgige juhiseid (sobib telefoninumber või autentimisrakendus). Ilma selleta rakenduse paroolid ei ole saadaval.
3. Avage [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Kui leht ütleb, et säte "isn't available for your account", vaadake [Tõrkeotsingut](#tõrkeotsing).
4. Sisestage nimi, näiteks `Delistd`, ja klõpsake **Create**.
5. Google näitab kollases kastis 16-märgilist parooli, näiteks `abcd efgh ijkl mnop`. Kopeerige see kohe. Google ei näita seda enam uuesti. Tühikutel ei ole tähtsust, kui kleebite selle Delistdi.

Hoidke see aken avatuna või kleepige parool ajutiselt kuhugi, kuni jõuate Sammuni 5.

Kasutate teist pakkujat? [Pakkujate tabel](email-providers.md) loetleb, mida kumbki vajab (iCloud ja Fastmail kasutavad samuti rakenduse paroole; Proton Mail vajab oma Bridge rakendust).

## Samm 3: Laadige Delistd alla

Valige rida, mis sobib teie arvutiga.

**macOS või Linux Homebrew'ga** (avage rakendus Terminal ja kleepige need kaks rida):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows või macOS/Linux ilma Homebrew'ta:**

1. Avage [Releases leht](https://github.com/drumandbytes/delistd/releases/latest).
2. Jaotise **Assets** alt laadige alla oma süsteemile vastav fail:
   - Windows: fail, mis lõpeb `_windows_amd64.exe` (näiteks `delistd_<version>_windows_amd64.exe`)
   - Mac Apple'i kiibiga (M1 või uuem): `_darwin_arm64.tar.gz`
   - Mac Inteli kiibiga: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (või `_arm64` ARM-i puhul)
3. Pange see kergesti leitavasse kohta, näiteks kausta Downloads. Macis või Linuxis topeltklõpsake `.tar.gz` failil, et see lahti pakkida.

Pole kindel, milline Mac teil on? Apple'i menüü > **About This Mac**: "Chip: Apple M…" tähendab Apple'i kiipi, "Processor: Intel" tähendab Intelit.

Windows võib esimesel korral näidata sinist ekraani "Windows protected your PC", sest fail ei ole koodiga allkirjastatud. Klõpsake **More info**, seejärel **Run anyway**. Macis, kui see ütleb, et rakendust ei saa avada, vaadake [Tõrkeotsingut](#tõrkeotsing).

## Samm 4: Käivitage Delistd

**Windows:** topeltklõpsake allalaaditud `.exe` faili. Avaneb must aken ja brauser avab Delistdi. Jätke must aken lahti: selle sulgemine peatab Delistdi.

**macOS (allalaaditud fail):** topeltklõpsake lahtipakitud `delistd` faili. Avaneb Terminal ja brauser avab Delistdi. Kui macOS keeldub, vaadake [Tõrkeotsingut](#tõrkeotsing).

**macOS või Linux Homebrew'ga:** avage rakendus **Terminal** (vajutage Cmd+Space, tippige `Terminal`, vajutage Enter), tippige `delistd` ja vajutage Enter.

**Linux (allalaaditud fail):** avage terminal faili sisaldavas kaustas ja käivitage `./delistd`.

Kui brauser ei avane ise, avage **<http://localhost:8080>**. See aadress töötab ainult teie enda arvutis. Teise pordi kasutamiseks käivitage selle asemel `delistd serve -p 3000`.

## Samm 5: Käivitage seadistusviisard

Leht juhatab teid läbi kolme ekraani.

**1. Tere tulemast.** Klõpsake **Alusta**. Kui eelistate mõnda teist keelt, vahetab lehe jaluse valija kogu liidese keelt (35 keelt, vt [languages.md](languages.md)); valik jäetakse teie brauseris meelde.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-et-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-et-light.webp" alt="Ekraan „Teie andmed“" width="420">
</picture>

**2. Teie andmed.** Sisestage oma nimi, e-posti aadress ja ideaalis ka aadress ja riik. Vahendajad seovad taotlused kirjetega nende järgi, seega mida täpsemad need on, seda rohkem kirjeid leitakse. See jääb teie arvutisse. Valikulised väljad (telefon, sünniaeg, varasemad nimed) aitavad, kuid ei ole kohustuslikud. Iga ettevõte, kellele kirjutate, saab teie täidetud väljad, seega on valikulised väljad kaalumise koht.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-et-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-et-light.webp" alt="Ekraan „Ühendage oma e-post“, kus on valitud Gmail" width="420">
</picture>

**3. Ühendage oma e-post.**

- **E-posti teenusepakkuja:** valige **Gmail** (või oma pakkuja). Serveri sätted täituvad automaatselt. Ignoreerige rippmenüüd **Serveri seaded**.
- **E-posti aadress:** teie Gmaili aadress.
- **Rakenduse parool:** kleepige 16-märgiline kood Sammust 2.
- Klõpsake **Jätka**.

Käsitsi saatmiseks klõpsake hoopis nupu **Jätka** all valikut **Jäta vahele – saadan kirjad ise** ja jätke väljad tühjaks.

Seejärel pakub Delistd saata endale **testkirja**. Klõpsake seda, vaadake oma sisendkaust (ja rämpsposti kaust) üle ning jätkake. Kui test ebaõnnestub, vaadake [Tõrkeotsingut](#tõrkeotsing).

## Samm 6: Saatke oma esimesed taotlused

1. Avage ülemisest menüüst **Andmevahendajad**. Lugege **Enne esimest saatmist**: seal näete, mitu ettevõtet saaks e-kirja ja millised teie andmed on igas kirjas. Delistd ei tea, millistel neist on teie andmeid: paljud vastavad, et neil pole midagi, ja saadetud e-kirja ei saa tagasi võtta.
2. Valige, kes teie taotlused saavad, märkige soovi korral „Saada ainult minu kirjete leidmiseks vajalikud andmed“ ja vajutage **Salvesta ja luba saatmine**. Kui soovite enne vaadata, avage **Täpsemad saatmisfiltrid** ja vajutage **Eelvaade: Saada kõigile**.
3. Klõpsake **Saada kõigile**. Kõigepealt palutakse teil kinnitada, mitu ettevõtet nüüd e-kirja saab. Delistd saadab kuni 450 kirja päevas (veidi alla Gmaili piiri) ja jätkab järgmisel käivitusel, kuni kõigi vahendajatega on ühendust võetud.
4. Jätke see mõneks päevaks rahule. **Töölaud** näitab, kes on vastanud ja mis vajab teid.

„Saada kõigile“ saadab e-kirju vahendajatele, kes võtavad taotlusi vastu e-posti teel (üle 1000 nimekirja enam kui 1400 vahendajast). Ülejäänud võtavad vastu ainult loobumisvormi oma saidil; leht **Andmevahendajad** märgib need ja lingib vormi, ning täidate need ise.

Mõned vahendajad vastavad lingiga, mida klõpsata, või vormiga, mida täita. Delistd loetleb need lehel **Töövoog**, et näeksite, mis vajab teid. [Vahendajate vastused](broker-replies.md) selgitab, mida iga vastuse tüüp tähendab.

Teie riik määrab kirja. EL-i ja EMP profiilid saadavad GDPR-i kirja, ning vahendaja keeles, kui tõlge on olemas. Kõik 20 riiki, millel on kohaliku seaduse kiri, Ühendkuningriigist, Brasiiliast ja Mehhikost Türgi, Saudi Araabia ja Singapurini, saavad oma seaduse jaoks koostatud kirja (UK GDPR-i kiri on inglise keeles) ning Colorado elanikud saavad valida Colorado Privacy Act'i kirja jaotises **Seaded**. [templates.md](templates.md) sisaldab nimekirja.

Vahendajad lisavad inimesi aja jooksul uuesti nimekirja, seega korrake iga paari nädala järel. Et Delistd teeks seda automaatselt, avage **Seaded > Automatiseerimine** ja installige ajakava.

## Käsitsi saatmine

Valiku **Jäta vahele** korral ei saada Delistd kunagi midagi. Lehel **Andmevahendajad** on igal vahendajal link **E-post**, mis näitab saatmisvalmis sõnumit koos nupuga **Ava meilirakenduses**. Saatke see oma tavalisest meilirakendusest, seejärel vajutage **Märgi saadetuks**, et Delistd seda jälgiks. 1400+ vahendaja puhul on see aeglasem, mistõttu paljud kasutavad seda käputäie olulisemate jaoks ja lasevad Delistdil ülejäänud saata.

## Tõrkeotsing

**Leht "App passwords" ütleb, et see ei ole saadaval.** Google peidab selle, kui 2-Step Verification on väljas, Advanced Protection kontode puhul ning paljude töö- või koolikontode (Google Workspace) puhul, kus administraator on selle välja lülitanud. Lahendus: lülitage 2-Step Verification sisse või kasutage isiklikku Gmaili aadressi või kasutage valikut **Jäta vahele** ja saatke käsitsi.

**Testkiri ebaõnnestub teatega "authentication failed" või "username and password not accepted".** Rakenduse parool sisestati valesti või on tühistatud. Looge Sammus 2 uus ja kleepige see uuesti jaotises **Seaded**. Kasutage rakenduse parooli, mitte oma Google'i parooli.

**Saatmine peatub teatega "says the sending limit was reached".** Teie e-posti pakkuja on teid praeguseks piiranud (päevapiir või liiga palju järjestikuseid sisselogimiskatseid). Sätted on korras: ärge looge rakenduse parooli uuesti. Piirangud lähtestuvad tavaliselt 24 tunni jooksul ja Delistd jätkab järgmisel käivitusel sealt, kus pooleli jäi. Kui see kordub, vähendage `daily_send_limit` väärtust pakkuja piirist allapoole.

**Testkiri ei saabu kunagi.** Vaadake rämpsposti. Seejärel vaadake oma Gmaili kausta **Sent**: kui see on seal, siis saatmine toimis.

**macOS: "can't be opened because Apple cannot check it for malicious software".** Fail ei ole allkirjastatud. Kas paremklõpsake sellel, valige **Open** ja siis veel kord **Open**, või käivitage see üks kord Terminalis faili sisaldavas kaustas:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` ei lae.** Veenduge, et Sammus 4 olev must aken või Terminali aken on endiselt avatud. Kui mõni teine programm kasutab porti 8080, käivitage `delistd serve -p 3000` ja külastage `http://localhost:3000`.

**Sulgesin akna ja Delistd peatus.** Käivitage see uuesti nagu Sammus 4. Teie sätted ja ajalugu on salvestatud ja tulevad tagasi.

**Ma ei taha akent lahti hoida.** Kasutage **Seaded > Automatiseerimine**, et teie arvuti käivitaks Delistdi ajakava järgi taustal.

Ikka hätta jäänud? [Avage issue](https://github.com/drumandbytes/delistd/issues/new) ja öelge, milline samm ebaõnnestus ja mida ekraan näitas. Ärge kunagi kleepige oma rakenduse parooli issue'sse.

## Mis edasi

- Vahekaart **Kontod** loetleb, kust oma konto kustutada sotsiaalmeedias, e-poodides, tutvumisteenustes ja muudes teenustes, mis kustutamiskirju vastu ei võta: [account-checklist.md](account-checklist.md)
- [security.md](security.md): kus teie andmeid ja paroole hoitakse ning mida Delistd nendega teeb ja mida mitte
- [broker-replies.md](broker-replies.md): mida iga vastuse liigiga teha
- [multi-profile.md](multi-profile.md): saatmine ka partneri või sugulase eest
- [commands.md](commands.md): täielik käskude ja sätete viide, kui soovite rohkem kontrolli
