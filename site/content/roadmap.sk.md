---
title: "Plán vývoja"
description: "Na čom Delistd pracuje ďalej, čo sa zvažuje a čo už vyšlo. Témy bez dátumov."
---

Toto je zoznam zámerov bez dátumov a nič z neho nie je sľub. Zahŕňa to, čo projekt zamýšľa robiť a čo nie, zhruba na budúci rok. Čo už vyšlo, je v [zozname zmien](/changelog/). Nápady a hlasy uvítame v [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Ďalej: verzia 4.0

Hlavné vydanie, pretože oba body nižšie sa stanú súčasťou [zmluvy o stabilite](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**Zoznam sprostredkovateľov ako dátové vydanie.** Dnes je zoznam súbor YAML sťahovaný z hlavnej vetvy. Plán:

- Zoznam sprostredkovateľov, kontrolný zoznam na zmazanie účtov a zoznam úradov na ochranu osobných údajov sa budú vydávať ako datované, verziované a podpísané vydania. YAML zostane zdrojom, ktorý upravujú prispievatelia; CI z neho zostaví kompaktný balík.
- Aktualizácia bude „stiahnuť nové vydanie“ s poznámkou, čo sa zmenilo, a už nebude potrebovať novú verziu aplikácie.
- Voliteľné upozornenie, že vyšiel nový zoznam. Je predvolene vypnuté a opýta sa raz. Zapnutie znamená, že aplikácia stiahne jeden malý súbor najviac raz denne, a [stránka o súkromí](/sk/privacy/) to uvedie. Bez neho sa nič nekontaktuje, kým nestlačíte tlačidlo aktualizácie.

**Server MCP opustí experimentálnu fázu.** `delistd mcp` sa stane stabilným, keď ho uzamkne test a vydrží jedno vydanie: test rozhrania a test prenosnosti schém pevne určujú názvy nástrojov, argumenty a schémy a úloha CI ho overuje druhým klientom. Dovtedy zostáva mimo zmluvy.

## Neplánuje sa

- **Hostovaná verzia.** Nie je tu účet, synchronizácia ani telemetria a projekt nikdy nedostane vaše údaje. Služba, ktorá by uchovávala vaše údaje, by to porušila, preto Delistd zostáva niečím, čo prevádzkujete sami.
- **Čokoľvek, čo samo kontaktuje projekt.** Jediná voliteľná odchádzajúca kontrola v pláne je vyššie uvedené oznámenie o zozname sprostredkovateľov a je predvolene vypnuté.

## Zvažuje sa

- **Dizajnový systém.** Zdokumentovaná sada komponentov a tokenov, stránka so štýlovým sprievodcom, ktorá ukáže každý vo všetkých stavoch, a kontrola prístupnosti v CI. Rozhranie už má potrebné diely; toto by ich zapísalo a udržalo jednotné.
- **Predvoľby rozhrania.** Viac volieb, ako rozhranie vyzerá a správa sa. Ktoré, je otvorené; napíšte nám v Discussions.
- **Mac App Store, iPhone a iPad.** Skúma sa. Mac aplikácia v izolovanom prostredí okolo webového rozhrania môže obmedziť automatizáciu prehliadača a plánované spustenia. iPhone a iPad sú ťažšie: iOS nedovolí aplikácii bežať na pozadí tak, ako Delistd stráži vašu schránku, takže by šlo o inú aplikáciu, nie o port. Zatiaľ je to výskum. Najprv prídu podpísané a notarizované stiahnutia mimo Store; samotný Store zostáva výskumom.

## Nedávno vydané

- Listy pre Spojené kráľovstvo a Hongkong, aby každá z 19 krajín s miestnym zákonom o ochrane údajov dostala list pre svoj vlastný zákon (3.7).
- Upomínací list, keď sprostredkovateľ do lehoty neodpovedal, vrátane tureckej verzie pre KVKK, a voľba odoslať iba vaše meno, e-mail a krajinu.
- Odpovede z inej domény alebo zo subdomény samotného sprostredkovateľa sa priradia k správnej žiadosti. Odpovede, ktoré nikam nepatria, sa vypíšu, takže môžete jednu ručne priradiť k sprostredkovateľovi, v aplikácii aj cez MCP.
- Viac britských sprostredkovateľov, ďalšie tri úrady (Indonézia, Taiwan, Hongkong) a upozornenia k sťažnostiam, napríklad turecké a japonské pravidlá podania, vo vašom jazyku.
- Kontrola rozloženia v CI, ktorá načíta web aj aplikáciu vo všetkých 35 jazykoch a zlyhá pri orezanom alebo pretekajúcom texte.
- Odpovede žiadajúce mobilné reklamné ID sa označujú a môžete odpovedať bez toho, aby ste ho poslali komukoľvek inému (3.5).
- Kontrolný zoznam na zmazanie účtov s odkazom na vlastnú stránku každej služby na zmazanie účtu.
- [Interaktívna ukážka](/try/sk/) s vymyslenými údajmi, v 35 jazykoch.
