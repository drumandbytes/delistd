---
title: "Útiterv"
description: "Min dolgozik a Delistd legközelebb, mi van mérlegelés alatt, és mi jelent meg már. Témák dátumok nélkül."
---

Ez szándékok listája, nem ígéreteké, és nincsenek rajta dátumok. Ami már megjelent, az a [változásnaplóban](/changelog/) van. Ötleteket és szavazatokat szívesen fogadunk a [Discussions](https://github.com/drumandbytes/delistd/discussions) oldalon.

## Következik: a 4.0-s verzió

Főverzió, mert az alábbi két pont a [stabilitási szerződés](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md) része lesz.

**A közvetítőlista adatkiadásként.** Ma a lista egy YAML-fájl, amelyet a főágról töltenek le. A terv:

- A közvetítők listája, a fiókok törlésének ellenőrzőlistája és az adatvédelmi hatóságok listája keltezett, verziózott, aláírt kiadásokként jelenik meg. A YAML marad az a forrás, amelyet a közreműködők szerkesztenek; a CI ebből készít tömör csomagot.
- A frissítés „töltsd le az új kiadást” lesz, a változások leírásával, és nem kell hozzá új alkalmazásverzió.
- Választható értesítés arról, hogy új lista jelent meg. Alapból ki van kapcsolva, és egyszer rákérdez. Bekapcsolva az alkalmazás legfeljebb naponta egyszer letölt egy kis fájlt, és az [adatvédelmi oldal](/hu/privacy/) ezt ki fogja mondani. Nélküle semmit sem keres meg, amíg nem nyomja meg a frissítés gombot.

**Az MCP-kiszolgáló már nem kísérleti.** A `delistd mcp` stabil lesz, ha az eszközök nevei és argumentumai több kisebb kiadáson át változatlanok maradnak. Addig a szerződésen kívül marad.

## Mérlegelés alatt

- **Tervezési rendszer.** Dokumentált komponens- és tokenkészlet, egy stíluskalauz-oldal, amely mindegyiket minden állapotban megmutatja, és hozzáférhetőségi ellenőrzés a CI-ben. A felületnek megvannak már az elemei; ez leírná és egységesen tartaná őket.
- **Felületi beállítások.** Több választási lehetőség a felület kinézetéről és viselkedéséről. Melyek, az nyitott; írja meg nekünk a Discussions oldalon.
- **Mac App Store, iPhone és iPad.** Felmérés alatt. A webes felület köré épített, homokozóban futó Mac-alkalmazás korlátozhatja a böngészőautomatizálást és az ütemezett futtatásokat. Az iPhone és az iPad nehezebb: az iOS nem engedi, hogy egy alkalmazás a háttérben úgy figyelje a postafiókját, ahogy a Delistd, így ez másik alkalmazás lenne, nem átvitel. Egyelőre ez kutatás.

## Nemrég megjelent

- A mobil hirdetési azonosítót kérő válaszok megjelölésre kerülnek, és úgy válaszolhat, hogy az azonosítót senki másnak nem küldi el (3.5).
- A fiókok törlésének ellenőrzőlistája, minden szolgáltatás saját törlőoldalára mutató hivatkozással.
- [Interaktív demó](/try/hu/) kitalált adatokkal, 35 nyelven.
