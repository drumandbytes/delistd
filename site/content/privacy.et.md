---
title: "Privaatsus"
description: "Mida see veebisait kogub (küpsisevabad, koondatud külastusloendurid), mida teie arvutis töötav Delistd tööriist ei kogu (midagi teie kasutuse kohta meieni ei jõua) ja mida Drumandbytes OÜ hoiab, kui tellite tasulise seadistusabi."
---

*See on mugavuse huvides tehtud tõlge; autoriteetne on ingliskeelne versioon.*

Selle nime all on kolm erinevat asja ja neil on väga erinevad vastused: tööriist ja see veebisait, mis koguvad peaaegu mitte midagi, ning valikuline tasuline seadistusteenus, mis mõningaid teie andmeid siiski hoiab.

## Tööriist

Delistd töötab teie enda arvutis. Teie profiil, vahendajad, kellega olete ühendust võtnud, ja iga saadud vastus jäävad selle arvuti kohalikku andmebaasi. Kustutamistaotlused lähevad otse teie postkontolt vahendajale.

Meile ei saadeta midagi. Kontot ei ole, sünkroonimist ei ole, telemeetriat ei ole ja meie serverit teel ei ole. Me ei saaks teile öelda, kui palju inimesi Delistdi kasutab ega millistele vahendajatele nad on kirjutanud, sest me ei saa neist andmetest midagi kätte.

See tuleneb sellest, kuidas tööriist on ehitatud, ja te saate seda lähtekoodist kontrollida.

### Mis lahkub teie masinast

Need on ainsad ühendused, mida Delistd loob. Igaüks on lähtekoodis nähtav.

| Kuhu | Mida see saab | Millal |
| --- | --- | --- |
| Teie e-posti teenusepakkuja | Teie saadetud kustutamistaotlused (SMTP) ja sisselogimine vastuste lugemiseks (IMAP). Kui lülitate koopiad sisse (vaikimisi väljas), saadetakse iga e-kiri ka teie enda aadressile | Kui saadate või otsite vastuseid |
| Andmevahendajad | Taotlus ise: teie nimi ja sisestatud andmed, e-kirjaga teie enda postkastist. Loobumisvormid ja kinnituslingid avanevad vahendaja veebisaidil | Kui saadate, täidate vormi või kinnitate lingi |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Avaliku vahendajate nimekirja allalaadimine. Mitte ühtegi teie andmetükki; päring sisaldab ainult `delistd-update-brokers` | Ainult siis, kui käivitate `delistd update` või vajutate seadete nuppu. Kui lülitate sisse uute nimekirjade teavituse (vaikimisi väljas), küsib Delistd ka kord päevas. Küsida võib ka Delistdiga ühendatud tehisintellekti abiline. |
| Microsoft | Sisselogimine Outlook.com, Hotmaili ja Live'i kontodele | Sisselogimisel ja tokeni uuendamisel |
| Teie tehisintellekti assistent | Mida tööriistad tagastavad, kui käivitate `delistd mcp` ja kinnitate partii | Ainult nii kaua, kuni `delistd mcp` töötab |

Midagi muud ei kontakteerita. Delistd ei kontrolli uusi versioone, ei laadi fonte ega skripte teistelt saitidelt ega saada krahhiaruandeid. [Turvalisuse ja privaatsuse mudel](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) näitab, kus igaüht neist koodis jõustatakse.

### Outlook.com-i sisselogimine

Microsoft võtab Outlook.com-i, Hotmaili ja Live'i kontode puhul vastu ainult OAuthi. Kui kasutate seda sisselogimist, kinnitate Delistdi Microsofti enda lehel ja teie arvuti suhtleb otse Microsoftiga. Sisselogimine (värskendustoken) salvestatakse teie arvutisse, krüpteerituna nagu parool, ning seda kasutatakse ainult teie taotluste saatmiseks ja vastuste lugemiseks. Drumandbytes registreeris rakenduse "Delistd" Microsoftis, kuid ei saa mingeid tokeneid, kirju ega nimekirja sisseloginutest. Microsoft kui teie konto pakkuja töötleb sisselogimist oma privaatsustingimuste alusel. Microsoft näitab rakendust oma kinnituslehel kontrollitud väljaandjalt pärinevana (Drumandbytes OÜ). Delistdi saate igal ajal tühistada oma Microsofti konto rakenduste õigustes.

## See veebisait

Sait koosneb staatilistest lehtedest, mida serveerib Cloudflare Pages. Cloudflare asub selle ees ja peab kahte liiki koondloendureid:

- Lehevaatamised (Cloudflare Web Analytics): millised lehed külastust saavad, ligikaudu mitu korda, ning suunajad.
- Suunamised: milline sait või link külastuse saatis: suunava saidi nimi (või lühike silt, mille me oma linkidele lisame) ja lehe tee, ilma päringustringita. Hoitakse kolm kuud.

Kumbki ei sea küpsiseid, ei kasuta saitideülest tunnust ega salvesta teie IP-aadressi. Meil ei ole võimalust teid nende seast esile tuua, mistõttu ei ole ka küpsisebännerit, mida läbi klõpsata.

Selle lehe teenindamisel on kaasatud üks volitatud töötleja:

| Kes | Mida nad näevad | Miks |
| --- | --- | --- |
| Cloudflare | Teie IP-aadress ja päringu päised, nagu iga veebiserver | Saidi teenindamine, koondatud külastajaloendurid |

## Tasuline seadistus ja tugi

Tööriist ja see veebisait ei näe kunagi teie sisselogimisandmeid ega vahendajate vastuseid. Kui küsite [Drumandbytes OÜ-lt](/et/support/) pakkumist või maksate seadistusabi eest, on see eraldi suhe ning Drumandbytes OÜ (Eesti, üksikasjad allpool) on sellega kaasnevate andmete vastutav töötleja.

Mida me teilt kogume: teie nime ja e-posti aadressi, mida te meile oma seadistuse kohta ütlete (operatsioonisüsteem, riik, e-posti pakkuja), teie valitud aja ning arvel olevad arveldusandmed. Te peate need meile andma, et saaksime pakkumise teha ja töö ära teha.

| Mis | Miks | Kui kaua |
| --- | --- | --- |
| Nimi, e-posti aadress ja see, mida meile kirjutasite | Teile vastamiseks, pakkumise tegemiseks ja töö tegemiseks | Kuni päring või töö on avatud; kui te kliendiks ei saa, siis kustutatakse |
| Kirjavahetus klientidega | Teie toetamiseks ja nõuete lahendamiseks | Kuni kolm aastat pärast tööd, seejärel kustutatakse |
| Arvel olevad arveldusandmed | Teile arve esitamiseks ja raamatupidamiskohustuste täitmiseks | Seitse aastat, nagu Eesti raamatupidamise seadus nõuab |

Otseseansse ei salvestata. Seansi ajal näeme teie ekraani, millel võib olla teie profiil või vahendajate vastused, kuid me ei hoia sellest midagi alles. Postkasti parooli sisestate teie ise oma arvutis; me ei saa seda kunagi kätte, ei kirjuta üles ega hoia pärast seda juurdepääsu teie masinale.

Kes veel seda käsitleb: Selle korraldamiseks kasutame mõnda teenusepakkujat ja nad tegutsevad meie juhiste alusel:

| Kes | Mida nad käsitlevad | Miks |
| --- | --- | --- |
| Stripe | Teie makseandmed ja arve | Makse vastuvõtmine, kviitungid ja võimalikud maksud |
| Meie e-posti pakkuja | Teie sõnumid meile ja meilt | Teile vastamine |

Mõned neist pakkujatest võivad töödelda andmeid väljaspool EMPd. Kui nad seda teevad, tuginevad nad seaduse tunnustatud kaitsemeetmetele, näiteks kaitse piisavuse otsusele või andmekaitse tüüpklauslitele. Me ei müü teie andmeid ega kasuta neid turunduseks ning me ei tee teie kohta automaatotsuseid.

[Tasulise seadistuse tingimused](/support/terms/) katavad ülejäänu.

## Õiguslik alus

Koondatud, küpsisevaba analüütika avalikul saidil: õigustatud huvi,
GDPR-i artikli 6 lõike 1 punkt f. Umbkaudselt teada, kui palju inimesi
projekti leiab, on proportsionaalne ja see ei saa kedagi tuvastada.

Tasuline seadistus ja tugi: teie palutud sammude astumine enne lepingut ning
selle täitmine (artikli 6 lõike 1 punkt b) ning arvete säilitamine, sest seadus
seda nõuab (artikli 6 lõike 1 punkt c).

## Teie õigused

Me ei hoia selle veebisaidi kaudu teie kohta isikuandmeid; peale koondloendurite
ja selle, mida ülalnimetatud volitatud töötlejad oma logides hoiavad, ei salvestata
midagi. Seega ei ole meil teie andmetest midagi eksportida ega kustutada.

Kui olete meile kirjutanud või olnud klient, võite küsida, mida me hoiame, lasta
seda parandada või kustutada, paluda piirata selle kasutamist, saada see
kasutatavas vormingus või esitada vastuväide selle kasutamisele. Kustutamine
ei ulatu arvetele, mida peame seaduse järgi säilitama. Kui tugineme teie
nõusolekule, võite selle igal ajal tagasi võtta. Kirjutage aadressil
<privacy@drumandbytes.com> ja vastame ühe kuu jooksul.

Kui kasutate tööriista, on andmed teie arvutis teie kontrolli all. Kustutage
andmebaas ja need on kadunud.

## Kes vastutab

Delistdi haldab Drumandbytes OÜ (registrikood 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Eesti. Kirjutage aadressil <privacy@drumandbytes.com> kõigest, mis
sellel lehel on, sealhulgas mis tahes ülalnimetatud õigustest.

Võite selle ka avalikult tõstatada
[GitHubi issue](https://github.com/drumandbytes/delistd/issues/new) kaudu.

Kui arvate, et oleme selles eksinud, võite kaevata Andmekaitse Inspektsioonile
(<https://www.aki.ee>) või, kui olete mujal ELis või EMPs, oma riiklikule
andmekaitseasutusele; vaadake [Andmekaitseasutused](/et/authorities/).
