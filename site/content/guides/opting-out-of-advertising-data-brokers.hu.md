---
title: "Leiratkozás a reklámcélú adatkereskedőknél"
description: "A hirdetéstechnológiai és adatkiegészítő adatkereskedők hosszú sora, amelyek eszközazonosítókat és elérhetőségeket vásárolnak és adnak el, és hogy miért fedi le a legtöbbjüket egyetlen jól megírt e-mail."
---

Az [adatkereskedői jegyzék](/hu/brokers/) cégeinek többsége nem
személykereső oldal, hanem **reklámcélú és adatkiegészítő adatkereskedő**:
marketingprofilokat (érdeklődési kör, vásárlási szándék, hozzávetőleges
tartózkodási hely, háztartási jellemzők) vásárolnak, gazdagítanak és adnak
tovább hirdetőknek és más adatcégeknek.

Ritkán van náluk igényes „töröljenek” oldal. A törvények azonban rájuk is
vonatkoznak, és ugyanaz az e-mail szinte mindegyiküknél működik.

## A megközelítés

Küldjön mindegyiknek GDPR szerinti törlési kérelmet (EU/EGT) vagy CCPA szerinti
törlési kérelmet (Kalifornia). A Delistd ezt tömegesen végzi: ez a `delistd send`
lényege, de kézzel is elküldheti őket a `delistd draft` / `delistd send --manual`
paranccsal.

Ha egy adatkereskedőhöz a Delistd nem tud működő e-mail-címet, keresse meg a cég
weboldalán az adatvédelmi vagy „adatvédelmi beállításaim” oldalt; az amerikai
állami törvények hatálya alá tartozó hirdetéstechnológiai cégeknek egyre
gyakrabban van ilyen.

## Mire számítson

- Sokan egyáltalán nem válaszolnak, de a intézkedési kötelezettségük ettől még
  fennáll.
- Néhányan azt írják, hogy „nem ismerik fel” Önt, mert sütikkel vagy
  eszközazonosítókkal dolgoznak, nem névvel. Ha Önnél nincsenek meg a követő
  azonosítóik (például mert letiltja a harmadik féltől származó sütiket), lehet,
  hogy valóban nincs a nevéhez kapcsolt adat, de a kérelem így is arra
  kényszeríti őket, hogy utánanézzenek.
- Néhányan egy meghatározott űrlap használatát kérik. Kövesse azt.

## Eszköz- és hirdetésazonosítók {#device-ids}

Egyes hirdetési cégek az Ön telefonját, tévéjét vagy böngészőjét főként egy azonosítószám alapján ismerik. Nem jelzik, hogy tárolnák az Ön nevét vagy e-mail-címét, ezért a Delistd nem küld nekik e-mailt. Magáról az eszközről kell eljárnia, a következő sorrendben.

1. Az adatok törléséhez először nyissa meg a cég alábbi hivatkozását az érintett eszközön vagy böngészőben. Az űrlap ott olvassa ki az azonosítót, vagy a hirdetésazonosítója beírását kéri.
2. Ezután állítsa le a további követést. iPhone: Beállítások → Adatvédelem és biztonság → Követés, kapcsolja ki az „Appok kérhetik a követést” lehetőséget. Android: Beállítások → Adatvédelem → Hirdetések, törölje a hirdetésazonosítót.
3. Okostévén kapcsolja ki a hirdetések személyre szabását és a nézési adatok gyűjtését. Böngészőben tiltsa le a harmadik féltől származó sütiket, és törölje a meglévőket.

Ha előbb törli az azonosítót vagy a sütiket, a cég talán már nem találja meg a régi adatokat. Egyes cégek csak leiratkozást kínálnak, törlést nem.

### Cégek

{{< device-id-vendors >}}
