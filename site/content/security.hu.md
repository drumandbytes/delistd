---
title: "Biztonsági és adatvédelmi modell"
description: "Mit tárol a Delistd, mi hagyja el a számítógépét, hogyan védettek az e-mail jelszavak, és milyen ellenőrzések vonatkoznak az adatkereskedők válaszaira, a hivatkozásokra és a lista frissítéseire."
---

*Ez kényelmi célú fordítás; az angol változat az irányadó.*

A Delistd az Ön saját számítógépén fut. Ez az oldal leírja, mit őriz meg, mit küld el, és hogyan kezeli azokat a bemeneteket, amelyekben nem bízhat. A leírt ellenőrzések a kódban vannak.

## Mi hagyja el a számítógépét

- A törlési kérelmek az Ön e-mail-fiókjából mennek az adatkereskedőknek. A Delistd a válaszokat az Ön saját postaládájába történő bejelentkezéssel olvassa. Ha bekapcsolja a másolatokat (alapértelmezés szerint ki vannak kapcsolva), minden e-mail az Ön saját címére is elmegy.
- A leiratkozási űrlapok és a megerősítő hivatkozások az adatkereskedő saját weboldalán nyílnak meg.
- A GitHub kérést kap a nyilvános adatkereskedő-listára, amikor frissítést kér. Az Ön adataiból semmit nem küld el. Ha bekapcsolja az új listákról szóló értesítést (alapértelmezés szerint ki van kapcsolva), a Delistd naponta egyszer is kérdez. A Delistdhez csatlakoztatott MI-asszisztens is kérdezhet.
- Az Outlook.com-fiókok közvetlenül a Microsofttal jelentkeznek be.
- A Delistd projekthez semmi sem kerül. Nincs fiók, szinkronizálás vagy telemetria.

## Mit tárol

Az Ön profilja, beállításai és előzményei a `~/.delistd` alatti fájlok. A konfigurációs fájlt csak Ön olvashatja. Az e-mail jelszavakat a gépéhez és felhasználójához kötött kulccsal titkosítja, így egy lemásolt fájl máshol nem működik. Megadhat jelmondatot; ezután a jelszavak nélküle nem fejthetők vissza, és ha elfelejti, nincs visszaállítás. A fiókok törlését segítő ellenőrzőlistán tett jelölései az előzményadatbázisban vannak, és soha nem a konfigurációs fájlban.

## A webes felület

Csak a localhoston figyel, és nincs bejelentkezés. Elutasítja a más gazdagépnevekre irányuló kéréseket és a más weboldalak által indított kéréseket. Ha tárolóban futtatja, a portot csak a `127.0.0.1` címen tegye közzé.

## A válaszok nem megbízhatók

- Az a válasz, amely úgy hangzik, hogy „kész” vagy „nincs adatunk Önről”, csak akkor módosítja a kérelem állapotát, ha a fogadó levelezőszerver kezeskedett a feladóért (sikeres DMARC- vagy DKIM-eredmény), vagy a válasz idézi az Ön által küldött üzenetet. Egyébként megőrzi, hogy elolvashassa, és felülvizsgálatra megjelöli.
- Az ilyen bizonyíték nélküli visszapattanási értesítést soha nem használja az adatkereskedő címének automatikus eltávolítására.
- Ha egy postaládán több profil van, a válasz ahhoz a profilhoz kerül, amelynek üzenetét idézi.
- A megerősítő hivatkozások csak akkor nyílnak meg, ha `https`-t használnak, a küldő adatkereskedő saját tartományára mutatnak, és minden átirányításnál azon maradnak. Az űrlapokat csak az adatkereskedő saját `https` oldalain tölti ki.

## Az adatkereskedők listája

A frissítések alá vannak írva. A Delistd elutasítja azokat a listákat, amelyeket nem az ő kulcsával írtak alá, és ez az ellenőrzés nem kapcsolható ki. A lista dönti el, hová megy az Ön adata e-mailben. A frissítést érvényesíti, mielőtt bármit lecserélne, és a Delistd elutasítja azt a frissítést, amelyben a meglévő adatkereskedők több mint 20%-a megváltoztatta e-mail-címét, leiratkozási hivatkozását vagy weboldalát (vagy hozzáadták, illetve eltávolították őket), kivéve ha megadja a `--force` kapcsolót. A Delistd frissítése után az új verzióba épített lista elsőbbséget élvez egy régebbi letöltéssel szemben, amíg újra nem frissít.

## Küldési korlátok

A napi korlát (alapértelmezés szerint 450) az egész postaládára vonatkozik: az ugyanarról a fiókról küldő profilok osztoznak rajta, és a fiókok törlésére vonatkozó e-mailek is. A Delistd három egymást követő hitelesítési hiba után leáll.

Minden részlet a [biztonsági dokumentációban](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) található. Probléma jelentéséhez nyisson [GitHub-issue-t](https://github.com/drumandbytes/delistd/issues), vagy írjon a {{< param supportEmail >}} címre.

## Sebezhetőség bejelentése

Biztonsági sebezhetőség miatt ne nyisson nyilvános issue-t. Használja a GitHub [privát sebezhetőség-bejelentését](https://github.com/drumandbytes/delistd/security/advisories/new), vagy írjon a contact@drumandbytes.com címre. 5 munkanapon belül visszaigazolást, 10 munkanapon belül első értékelést kap. A javításoknál a kiadási jegyzetekben feltüntetjük a bejelentőt. A teljes szabályzat a [Drumandbytes biztonsági szabályzatában](https://github.com/drumandbytes/.github/blob/main/SECURITY.md) található. Soha ne mellékeljen jelszót vagy tokent.
