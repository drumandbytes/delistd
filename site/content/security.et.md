---
title: "Turvalisuse ja privaatsuse mudel"
description: "Mida Delistd salvestab, mis lahkub teie arvutist, kuidas e-posti paroole kaitstakse ja milliseid kontrolle rakendatakse vahendajate vastustele, linkidele ja nimekirja uuendustele."
---

*See on mugavuse huvides tehtud tõlge; autoriteetne on ingliskeelne versioon.*

Delistd töötab teie enda arvutis. See leht selgitab, mida see hoiab, mida saadab ja kuidas käsitleb sisendit, mida ta usaldada ei saa. Kirjeldatud kontrollid on koodis.

## Mis lahkub teie arvutist

- Kustutamistaotlused lähevad teie e-posti kontolt vahendajatele. Delistd loeb vastuseid, logides sisse teie enda postkasti. Kui lülitate koopiad sisse (vaikimisi väljas), saadetakse iga e-kiri ka teie enda aadressile.
- Loobumisvormid ja kinnituslingid avanevad vahendaja enda veebisaidil.
- GitHub saab päringu avaliku vahendajate nimekirja kohta, kui küsite uuendust. Teie andmeid ei saadeta. Kui lülitate sisse uute nimekirjade teavituse (vaikimisi väljas), küsib Delistd ka kord päevas. Küsida võib ka Delistdiga ühendatud tehisintellekti abiline.
- Outlook.com kontod logivad sisse otse Microsoftis.
- Delistd-projektile ei lähe midagi. Kontot, sünkroonimist ega telemeetriat ei ole.

## Mis salvestatakse

Teie profiil, seaded ja ajalugu on failid kaustas `~/.delistd`. Seadistusfaili saate lugeda ainult teie. E-posti paroolid krüpteeritakse teie masinaga ja kasutajaga seotud võtmega, nii et kopeeritud fail mujal ei tööta. Võite lisada salasõnafraasi; pärast seda ei saa paroole ilma selleta dekrüpteerida ja kui selle unustate, taastamist ei ole. Teie märked kontode kustutamise kontrollnimekirjas hoitakse ajaloo andmebaasis, mitte kunagi seadistusfailis.

## Veebiliides

See kuulab ainult localhosti ja sisselogimist ei ole. See lükkab tagasi päringud teistele hostinimedele ja teiste veebisaitide algatatud päringud. Kui käitate seda konteineris, avaldage port ainult aadressil `127.0.0.1`.

## Vastuseid ei usaldata

- Vastus, mis kõlab nagu „tehtud“ või „meil pole teie kohta andmeid“, muudab taotluse olekut ainult siis, kui vastuvõttev meiliserver kinnitas saatja (õnnestunud DMARC- või DKIM-tulemus) või vastus tsiteerib teie saadetud sõnumit. Vastasel juhul see säilitatakse lugemiseks ja märgitakse ülevaatamiseks.
- Sellise tõenduseta tagasipõrketeadet ei kasutata kunagi vahendaja aadressi automaatseks eemaldamiseks.
- Mitme profiiliga ühes postkastis arhiveeritakse vastus selle profiili alla, mille sõnumit see tsiteerib.
- Kinnituslingid avatakse ainult siis, kui need kasutavad `https`, osutavad saatva vahendaja enda domeenile ja jäävad igal ümbersuunamisel sellele. Vorme täidetakse ainult vahendaja enda `https`-lehtedel.

## Vahendajate nimekiri

Uuendused on allkirjastatud. Delistd keeldub nimekirjadest, mis ei ole allkirjastatud tema võtmega, ja seda kontrolli ei saa välja lülitada. Nimekiri otsustab, kuhu teie andmed e-postiga saadetakse. Uuendus valideeritakse enne mis tahes asendamist ning Delistd lükkab tagasi uuenduse, milles üle 20 % olemasolevatest vahendajatest on muutnud e-posti aadressi, loobumislinki või veebisaiti (või on lisatud või eemaldatud), kui te ei anna lülitit `--force`. Pärast Delistdi uuendamist on uude versiooni sisseehitatud nimekiri tähtsam kui vanem allalaadimine, kuni uuendate uuesti.

## Saatmispiirangud

Päevane piirang (vaikimisi 450) loetakse kogu postkasti kohta: seda jagavad samalt kontolt saatvad profiilid, samuti kontode kustutamise e-kirjad. Delistd peatub pärast kolme järjestikust autentimisviga.

Kõik üksikasjad on [turvadokumentatsioonis](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Probleemist teatamiseks avage [GitHubi issue](https://github.com/drumandbytes/delistd/issues) või kirjutage aadressile {{< param supportEmail >}}.

## Turvaaugust teatamine

Ärge avage turvaaugu kohta avalikku issue'd. Kasutage GitHubi [privaatset haavatavusest teatamist](https://github.com/drumandbytes/delistd/security/advisories/new) või kirjutage aadressile contact@drumandbytes.com. Kinnituse saate 5 tööpäeva jooksul ja esmase hinnangu 10 tööpäeva jooksul. Parandused mainitakse väljalaskemärkmetes. Täielik poliitika on [Drumandbytesi turvapoliitikas](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Ärge lisage kunagi parooli ega tokenit.
