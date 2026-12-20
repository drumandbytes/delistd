---
title: "Teekaart"
description: "Millega Delistd edasi tegeleb, mida kaalutakse ja mis on juba ilmunud. Teemad ilma kuupäevadeta."
---

See on kavatsuste loend ilma kuupäevadeta ja midagi selles ei ole lubadus. See hõlmab seda, mida projekt kavatseb teha ja mida mitte, ligikaudu järgmise aasta jooksul. Mis on juba ilmunud, on [muudatuste logis](/changelog/). Ideid ja hääli ootame [Discussions](https://github.com/drumandbytes/delistd/discussions) lehel.

## Järgmisena: versioon 4.0

Suurväljalase, sest mõlemast allolevast punktist saab [stabiilsuslepingu](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md) osa.

**Vahendajate loend andmeväljalasena.** Praegu on loend YAML-fail, mis tõmmatakse põhiharust. Plaan:

- Vahendajate loend, kontode kustutamise kontrollnimekiri ja andmekaitseasutuste loend avaldatakse kuupäevastatud, versioonitud ja allkirjastatud väljalasetena. YAML jääb allikaks, mida kaasautorid muudavad; CI koostab sellest kompaktse paketi.
- Uuendamisest saab „tõmba uus väljalase“ koos märkusega muutuste kohta ning see ei vaja enam uut rakenduseversiooni.
- Valikuline teade, et ilmus uus loend. See on vaikimisi väljas ja küsib ühe korra. Sisselülitamine tähendab, et rakendus tõmbab ühe väikese faili kõige rohkem kord päevas ja [privaatsuslehel](/et/privacy/) on see kirjas. Ilma selleta ei võeta kellegagi ühendust, kui te uuendamisnuppu ei vajuta.

**MCP server ei ole enam eksperimentaalne.** `delistd mcp` muutub stabiilseks, kui see on testiga lukustatud ja on vastu pidanud ühe väljalaske: pinnatest ja skeemide teisaldatavuse test fikseerivad tööriistade nimed, argumendid ja skeemid ning CI-ülesanne kontrollib seda teise kliendiga. Seni on see lepingust väljas.

## Ei ole kavas

- **Majutatud versioon.** Kontot, sünkroonimist ega telemeetriat ei ole ja projekt ei saa kunagi teie andmeid. Teenus, mis teie andmeid hoiaks, rikuks seda, seega jääb Delistd millekski, mida käitate ise.
- **Kõik, mis võtab omal käel projektiga ühendust.** Ainus valikuline väljaminev kontroll teekaardil on ülalnimetatud vahendajate loendi teavitus ja see on vaikimisi välja lülitatud.

## Kaalumisel

- **Disainisüsteem.** Dokumenteeritud komponentide ja tokenite komplekt, stiilijuhise leht, mis näitab igaüht kõigis olekutes, ja ligipääsetavuse kontroll CI-s. Liidesel on osad juba olemas; see paneks need kirja ja hoiaks ühtsena.
- **Liidese eelistused.** Rohkem valikuid selle kohta, kuidas liides välja näeb ja käitub. Millised, on lahtine; öelge meile Discussionsis.
- **Mac App Store, iPhone ja iPad.** Uuritakse. Liivakastis töötav Maci rakendus veebiliidese ümber võib piirata brauseriautomaatikat ja ajastatud käivitusi. iPhone ja iPad on keerulisemad: iOS ei lase rakendusel taustal töötada nii, nagu Delistd teie postkasti jälgib, seega oleks see teine rakendus, mitte port. Praegu on see uurimistöö. Allkirjastatud ja notariseeritud allalaadimised väljaspool poodi tulevad esimesena; pood ise jääb uurimiseks.

## Hiljuti ilmunud

- Kirjad Ühendkuningriigi ja Hongkongi jaoks, nii et kõik 19 riiki, kus on kohalik andmekaitseseadus, saavad kirja oma seaduse jaoks (3.7).
- Meeldetuletuskiri, kui vahendaja pole tähtajaks vastanud, sealhulgas Türgi KVKK versioon, ning valik saata ainult teie nimi, e-post ja riik.
- Vastused teiselt domeenilt või vahendaja enda alamdomeenilt seotakse õige taotlusega. Vastused, mis ei sobi kuhugi, kuvatakse loendis, et saaksite ühe käsitsi vahendaja alla paigutada, nii rakenduses kui MCP kaudu.
- Rohkem Ühendkuningriigi vahendajaid, veel kolm asutust (Indoneesia, Taiwan, Hongkong) ja kaebusehoiatused, näiteks Türgi ja Jaapani esitamisreeglid, teie enda keeles.
- CI-s asetuskontroll, mis laadib saidi ja rakenduse kõigis 35 keeles ning ebaõnnestub, kui tekst on ära lõigatud või ulatub üle serva.
- Vastused, mis küsivad mobiilset reklaamitunnust, märgitakse ning saate vastata seda kellelegi teisele saatmata (3.5).
- Kontode kustutamise kontrollnimekiri koos lingiga iga teenuse enda kustutuslehele.
- [Interaktiivne demo](/try/et/) väljamõeldud andmetega, 35 keeles.
