---
title: "Ha egy adatkereskedő nem válaszol"
description: "Ha egy adatkereskedő figyelmen kívül hagyja a kérelmét: határidők, megőrzendő bizonyítékok, és hogyan tegyen panaszt a felügyeleti hatóságnál, és mire számíthat."
---

A legtöbb adatkereskedő teljesíti a kérelmet, amint megkapja: maga a kérelem és a vele járó felelősség elvégzi a munkát. Néhányan nem; ilyenkor ezek a további lépések.

## 1. Ismerje a határidőt

- GDPR (EU/EGT): egy hónap attól a naptól, amikor az adatkezelő megkapta a
  kérelmet. Legfeljebb két hónappal hosszabbítható, de csak akkor, ha ezt az első
  hónapon belül indokolással közölték Önnel.
- Brit GDPR: ugyanez, egy hónap, két hónappal hosszabbítható.
- CCPA (Kalifornia): 45 nap, értesítéssel egyszer meghosszabbítható, összesen
  90 napra.
- Más amerikai állami törvények: jellemzően 45 nap (egyes helyeken 30), gyakran
  egy hosszabbítási lehetőséggel.

Az automatikus „megkaptuk az e-mailjét” nem válasz. Az adatkereskedő akkor késte le
a határidőt, ha az időszak érdemi válasz, törlésről szóló megerősítés és indokolt
elutasítás nélkül elmúlik.

## 2. Őrizze meg a bizonyítékokat

Futtassa a `delistd export` parancsot. Adatkereskedőnként egyetlen dokumentumot
készít: mit küldtek és mikor, a kérelem másolatát, minden választ a dátumával, a
jelenlegi folyamatállapotot, valamint kifejezett listát azokról az
adatkezelőkről, amelyeknél **lejárt a határidő, és nem érkezett érdemi válasz**.
A határidő az adatkereskedő utolsó érdemi válasza utáni első küldéstől számít; az automatikus újraküldések nem indítják újra. A `--format html` tisztán nyomtatható PDF-be, hogy csatolhassa a panaszhoz.

A panasza erősebb, ha be tudja mutatni:

- az eredeti kérelmet (dátum, címzett, teljes szöveg);
- a kézbesítés bizonyítékát (nem érkezett visszapattanás, vagy olyan válasz,
  amely idézi a kérelmet);
- minden visszaigazolást vagy részleges választ, dátumokkal;
- a határidő lejártának napját;
- elutasítás esetén az indoklásukat, hogy el tudja mondani, miért nem helytálló.

A `delistd export` mindezt összeállítja, kivéve a levelezőszolgáltatójától
származó nyers kézbesítési igazolást; azt is őrizze meg.

## 3. Válassza ki a megfelelő felügyeleti hatóságot

A GDPR 77. cikke alapján panaszt nyújthat be annak az EU/EGT-tagállamnak az
adatvédelmi hatóságánál, ahol él, ahol dolgozik, vagy ahol a jogsértés történt,
az Ön választása szerint. A [hatóságok oldala](/hu/authorities/) mindet
felsorolja; a `delistd export` is megnevezi az Ön országa szerintit.

- Határon átnyúló adatkereskedők: ilyenkor is a *helyi* hatóságnál nyújt be
  panaszt. Ha egy cég több uniós országban működik, ez a hatóság az egyablakos
  ügyintézési mechanizmus keretében egyeztet az adatkereskedő „vezető”
  hatóságával; Önnek nem kell kitalálnia, hogy ki az, és külföldön sem kell
  eljárnia.
- Németország: magánvállalattal szembeni panasznál a saját szövetségi tartománya
  (Land) felügyeleti hatóságához forduljon, nem a szövetségi BfDI-hez. A BfDI
  honlapja hivatkozik a 16 tartományi hatóság listájára.
- Egyesült Királyság: az ICO-nál tehet panaszt a
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/) oldalon.

## 4. Nyújtsa be a panaszt

Minden hatóság ingyen fogad panaszt, a legtöbb online űrlapon. Tüntesse fel:

- az azonosító és elérhetőségi adatait;
- az adatkereskedő nevét és (ha ismert) címét;
- mit kért és mikor, és hogy a 17. cikkre hivatkozott;
- mit tett vagy mit mulasztott el az adatkereskedő, dátumokkal;
- mellékletként a `delistd export` PDF-et és a levelezési nyilvántartását;
- mit szeretne: a hatóság rendelje el, hogy az adatkereskedő törölje az adatait, és ezt erősítse meg.

Nincs szüksége ügyvédre, és nem kell konkrét kárt elszenvednie.

## 5. Mire számítson

- A hatóságnak három hónapon belül tájékoztatnia kell az ügy állásáról, és Ön
  bírósághoz fordulhat (78. cikk), ha nem ad tájékoztatást, vagy megfelelő ok nélkül
  elutasítja az ügyet.
- Az eredmény a levéltől az adatkereskedő felé (ez gyakran önmagában elég),
  a törlésre kötelező határozaton át a bírságig terjedhet.
- A legtöbb hatóság lassú; az ügyek egy vagy akár több évig is eltarthatnak. De egy
  folyamatban lévő panasz önmagában is nyomás a cégen, és sok adatkereskedő
  rendezi az egyéni kérelmet, amint a hatóság felveszi vele a kapcsolatot.

## 6. Kártérítés

A GDPR 82. cikke kártérítéshez való jogot ad a jogsértés okozta vagyoni *vagy*
nem vagyoni kárért (ideértve a lelki szenvedést is). Az igényeket az Ön
országának rendes polgári bíróságai bírálják el, gyakran egyszerűsített
eljárásban. Egyetlen figyelmen kívül hagyott törlési kérelemért megítélt
összegek szerények, de a lehetőség fennáll.

## 7. A noyb és a kollektív utak

A [noyb.eu](https://noyb.eu) azonnal használható panaszsablonokat tesz közzé, és
néha közvetlenül stratégiai ügyeket is vállal. Egyes országok azt is lehetővé
teszik, hogy fogyasztóvédelmi vagy adatvédelmi szervezetek képviseleti
keresetet indítsanak a 80. cikk alapján.

## 8. Egyesült Államok

- Kalifornia: jelentse a nem válaszoló vállalkozást a California Privacy
  Protection Agencynek (CPPA) vagy az állami főügyésznek (Attorney General).
- Más államok: a panaszok az állami főügyész hivatalához mennek; törlési
  mulasztás miatt általában nincs magánjogi keresetindítási lehetőség.
- Kaliforniai DELETE Act: a lakosok egyetlen törlési kérelmet küldhetnek minden
  bejegyzett adatkereskedőnek az állam DROP platformján keresztül
  ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Az adatkereskedőknek
  2026. augusztus 1. óta kell feldolgozniuk a kérelmeket, és az egyeztetést
  követően 90 napjuk van a törlésre. Használja ezt először, utána keresse meg
  külön azokat az adatkereskedőket, amelyek nem válaszolnak.

---

*Mindez nem jogi tanács. Ön felel azért, amit bármely hatóságnak benyújt.*
