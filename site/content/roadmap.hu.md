---
title: "Útiterv"
description: "Min dolgozik a Delistd legközelebb, mi van mérlegelés alatt, és mi jelent meg már. Témák dátumok nélkül."
---

Ez szándékok listája dátumok nélkül, és semmi sem ígéret benne. Arra terjed ki, mit szándékozik tenni a projekt, és mit nem, nagyjából a következő évben. Ami már megjelent, az a [változásnaplóban](/changelog/) van. Ötleteket és szavazatokat szívesen fogadunk a [Discussions](https://github.com/drumandbytes/delistd/discussions) oldalon.

## Következik: a 4.0-s verzió

Főverzió, mert az alábbi két pont a [stabilitási szerződés](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md) része lesz.

**Az adatkereskedő-lista adatkiadásként.** Ma a lista egy YAML-fájl, amelyet a főágról töltenek le. A terv:

- Az adatkereskedők listája, a fiókok törlésének ellenőrzőlistája és az adatvédelmi hatóságok listája keltezett, verziózott, aláírt kiadásokként jelenik meg. A YAML marad az a forrás, amelyet a közreműködők szerkesztenek; a CI ebből készít tömör csomagot.
- A frissítés annyi lesz: „töltse le az új kiadást”, a változások leírásával, és nem kell hozzá új alkalmazásverzió.
- Választható értesítés arról, hogy új lista jelent meg. Alapból ki van kapcsolva, és egyszer rákérdez. Bekapcsolva az alkalmazás legfeljebb naponta egyszer letölt egy kis fájlt, és az [adatvédelmi oldal](/hu/privacy/) ezt ki fogja mondani. Nélküle az alkalmazás sehová sem kapcsolódik, amíg Ön meg nem nyomja a frissítés gombot.

**Az MCP-kiszolgáló kikerül a kísérleti állapotból.** A `delistd mcp` stabil lesz, ha egy teszt rögzíti, és kitart egy kiadáson át: egy felületi teszt és egy sémahordozhatósági teszt rögzíti az eszközök nevét, argumentumait és sémáit, egy CI-feladat pedig egy második klienssel ellenőrzi. Addig a szerződésen kívül marad.

## Nem tervezett

- **Üzemeltetett változat.** Nincs fiók, szinkronizálás vagy telemetria, és a projekt soha nem kap meg semmilyen adatot. Egy olyan szolgáltatás, amely tárolná az adatokat, ezt megszegné, ezért a Delistd olyasmi marad, amit mindenki maga futtat.
- **Bármi, ami magától jelentkezik a projektnél.** Az útitervben az egyetlen választható kimenő ellenőrzés a fenti adatkereskedőlista-értesítés, és alapértelmezés szerint ki van kapcsolva.

## Mérlegelés alatt

- **Tervezési rendszer.** Dokumentált komponens- és tokenkészlet, egy stíluskalauz-oldal, amely mindegyiket minden állapotban megmutatja, és hozzáférhetőségi ellenőrzés a CI-ben. A felületnek megvannak már az elemei; ez leírná és egységesen tartaná őket.
- **Felületi beállítások.** Több választási lehetőség a felület kinézetéről és viselkedéséről. Melyek, az nyitott; írja meg nekünk a Discussions oldalon.
- **Mac App Store, iPhone és iPad.** Felmérés alatt. A webes felület köré épített, homokozóban futó Mac-alkalmazás korlátozhatja a böngészőautomatizálást és az ütemezett futtatásokat. Az iPhone és az iPad nehezebb: az iOS nem engedi, hogy egy alkalmazás a háttérben úgy figyelje a postafiókját, ahogy a Delistd, így ez másik alkalmazás lenne, nem átvitel. Egyelőre ez kutatás. Előbb az áruházon kívüli aláírt és hitelesített (notarized) letöltések jönnek; maga az áruház kutatás marad.

## Nemrég megjelent

- Levelek az Egyesült Királyságnak és Hongkongnak, így a helyi adatvédelmi törvénnyel rendelkező 19 ország mindegyike a saját törvényéhez kap levelet (3.7).
- Emlékeztető levél, ha egy adatkereskedő a határidőig nem válaszolt, köztük a török KVKK-változat, és lehetőség arra, hogy csak a nevét, e-mail-címét és országát küldje el.
- A más domainről vagy az adatkereskedő saját aldomainjéről érkező válaszokat a program a megfelelő kérelemhez rendeli. A semmihez sem illő válaszok listában jelennek meg, így egyet kézzel egy adatkereskedőhöz sorolhat, az alkalmazásban és MCP-n keresztül.
- További brit adatkereskedők, három újabb hatóság (Indonézia, Tajvan, Hongkong) és panaszokra vonatkozó figyelmeztetések, például a török és a japán benyújtási szabályok, az Ön nyelvén.
- CI-beli elrendezésellenőrzés, amely mind a 35 nyelven betölti a webhelyet és az alkalmazást, és hibával leáll, ha egy szöveg levágott vagy túlcsordul.
- A mobil hirdetési azonosítót kérő válaszokat a rendszer megjelöli, és úgy válaszolhat, hogy az azonosítót senki másnak nem küldi el (3.5).
- A fiókok törlésének ellenőrzőlistája, minden szolgáltatás saját törlőoldalára mutató hivatkozással.
- [Interaktív demó](/try/hu/) kitalált adatokkal, 35 nyelven.
