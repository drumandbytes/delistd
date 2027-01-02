---
title: "Adatvédelem"
description: "Mit gyűjt ez a weboldal (sütik nélküli, összesített látogatásszámok), mit nem gyűjt a gépén futó Delistd eszköz (a használatáról semmi nem jut el hozzánk), és mit őriz meg a Drumandbytes OÜ, ha fizetős beállítási segítséget kér."
---

*Ez kényelmi célú fordítás; az angol változat az irányadó.*

Három különböző dolog van e név alatt, és nagyon eltérő a válasz mindegyikre: az eszköz és ez a weboldal szinte semmit nem gyűjt, a választható fizetős beállítási szolgáltatás viszont megőriz néhány adatot Önről.

## Az eszköz

A Delistd az Ön saját gépén fut. A profilja, a megkeresett adatkereskedők és minden kapott válasz egy helyi adatbázisban marad azon a gépen. A törlési kérelmek közvetlenül az Ön postafiókjából mennek az adatkereskedőhöz.

Hozzánk semmi nem jut el. Nincs fiók, nincs szinkronizálás, nincs telemetria, és nincs a mi szerverünk az útvonalon. Nem tudnánk megmondani, hányan használják a Delistdet, vagy hogy mely adatkereskedőknek írtak, mert ebből semmit nem kapunk meg.

Ez az eszköz felépítéséből következik, és a forráskódban ellenőrizheti.

### Mi hagyja el a gépét

Ezek az egyedüli kapcsolatok, amelyeket a Delistd létesít. Mindegyik látható a forráskódban.

| Hová | Mit kap | Mikor |
| --- | --- | --- |
| E-mail-szolgáltatója | Az Ön által küldött törlési kérelmek (SMTP), és egy bejelentkezés a válaszok olvasásához (IMAP). Ha bekapcsolja a másolatokat (alapértelmezés szerint ki vannak kapcsolva), minden e-mail az Ön saját címére is elmegy | Amikor küld vagy válaszokat keres |
| Az adatkereskedők | Maga a kérelem: az Ön neve és a megadott adatok, e-mailben az Ön saját postaládájából. A leiratkozási űrlapok és a megerősítő hivatkozások az adatkereskedő weboldalán nyílnak meg | Amikor küld, űrlapot tölt ki vagy hivatkozást erősít meg |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | A nyilvános adatkereskedő-lista letöltése. Az Ön adataiból semmi; a kérés csak annyit tartalmaz: `delistd-update-brokers` | Csak ha futtatja az `delistd update` parancsot, vagy megnyomja a gombot a Beállításokban. Ha bekapcsolja az új listákról szóló értesítést (alapértelmezés szerint ki van kapcsolva), a Delistd naponta egyszer is kérdez. A Delistdhez csatlakoztatott MI-asszisztens is kérdezhet. |
| Microsoft | A bejelentkezés Outlook.com-, Hotmail- és Live-fiókokhoz | Bejelentkezéskor és a token megújításakor |
| Az Ön MI-asszisztense | Amit az eszközök visszaadnak, ha futtatja a `delistd mcp` parancsot, és jóváhagy egy köteget | Csak amíg a `delistd mcp` fut |

Máshoz nem csatlakozik. A Delistd nem keres új verziókat, nem tölt be betűtípusokat vagy szkripteket más webhelyekről, és nem küld összeomlási jelentéseket. A [biztonsági és adatvédelmi modell](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) megmutatja, hol érvényesül ezek mindegyike a kódban.

### Bejelentkezés az Outlook.comba

A Microsoft az Outlook.com, a Hotmail és a Live fiókokhoz csak OAuth-ot fogad el. Ha ezt a bejelentkezést használja, a Delistdet a Microsoft saját oldalán hagyja jóvá, és a számítógépe közvetlenül a Microsofttal kommunikál. A bejelentkezés (egy frissítési token) az Ön számítógépén tárolódik, a jelszavakhoz hasonlóan titkosítva, és kizárólag a kérelmei elküldésére és a válaszok olvasására szolgál. A Drumandbytes regisztrálta a „Delistd” alkalmazást a Microsoftnál, de nem kap tokeneket, leveleket, sem listát arról, hogy ki jelentkezett be. A Microsoft, mint a fiókja szolgáltatója, a saját adatvédelmi feltételei szerint kezeli a bejelentkezést. A Microsoft a jóváhagyó oldalán az alkalmazást ellenőrzött kiadótól származóként mutatja (Drumandbytes OÜ). A Delistd hozzáférését bármikor visszavonhatja a Microsoft-fiókja alkalmazásengedélyei között.

## Ez a weboldal

Az oldal statikus oldalakból áll, amelyeket a Cloudflare Pages szolgál ki. A
Cloudflare áll előtte, és kétféle összesített számlálót vezet:

- Oldalmegtekintések (Cloudflare Web Analytics): mely oldalakat látogatják,
  nagyjából hányszor, és honnan érkeztek.
- Hivatkozások: melyik oldal vagy hivatkozás hozta a látogatást: a
  hivatkozó oldal neve (vagy egy rövid címke, amelyet a saját hivatkozásainkhoz
  adunk) és az oldal útvonala, a lekérdezési karakterlánc nélkül. Három hónapig
  őrizzük.

Egyik sem állít be sütiket, használ webhelyek közötti azonosítót, vagy tárol
IP-címet. Ezek alapján Önt nem tudjuk azonosítani, ezért nincs sütikről szóló felugró sáv sem,
amelyet el kellene fogadnia.

Egy adatfeldolgozó vesz részt abban, hogy Ön ezt az oldalt megkapja:

| Ki | Mit lát | Miért |
| --- | --- | --- |
| Cloudflare | Az Ön IP-címét és a kérés fejléceit, mint minden webszerver | Az oldal kiszolgálása, összesített látogatásszámok |

## Fizetős beállítás és támogatás

Az eszköz és ez a weboldal sosem látja az Ön hitelesítő adatait vagy az adatkereskedői válaszait. Ha árajánlatot kér a [Drumandbytes OÜ-től](/hu/support/), vagy fizetős beállítási segítséget vesz igénybe, az egy különálló jogviszony, és a Drumandbytes OÜ (Észtország, az adatok lent) az ezzel járó adatkezelés adatkezelője.

Amit Öntől gyűjtünk: a nevét és e-mail-címét, azt, amit a beállításáról elmond nekünk (operációs rendszer, ország, levelezőszolgáltató), a választott időpontot, valamint a számlán szereplő számlázási adatokat. Ezeket meg kell adnia ahhoz, hogy árajánlatot adhassunk és elvégezhessük a munkát.

| Mit | Miért | Meddig |
| --- | --- | --- |
| Név, e-mail-cím és amit nekünk írt | Hogy válaszoljunk, árajánlatot adjunk és elvégezzük a munkát | Amíg az érdeklődés vagy a munka nyitott; ha nem lesz ügyfél, akkor töröljük |
| Levelezés az ügyfelekkel | Hogy támogassuk Önt és kezeljük az esetleges igényeket | A munka után legfeljebb három évig, majd töröljük |
| Számlán szereplő számlázási adatok | Hogy számlázzunk, és teljesítsük a számviteli kötelezettségeinket | Hét évig, ahogy az észt számviteli törvény előírja |

Az élő beállítási alkalmakat nem rögzítjük. Az alkalom alatt láthatjuk a képernyőjét, amelyen megjelenhet a profilja vagy az adatkereskedői válaszok, de ebből semmit nem őrzünk meg. A postafiókja jelszavát Ön írja be a saját számítógépén; mi sosem kapjuk meg, nem írjuk le, és utána sem marad hozzáférésünk a gépéhez.

Ki más kezeli: Néhány szolgáltatót használunk a működéshez, és ők a mi utasításaink szerint járnak el:

| Ki | Mit kezel | Miért |
| --- | --- | --- |
| Stripe | A fizetési adatait és a számlát | Fizetés fogadása, nyugták és az esetleges adó |
| E-mail-szolgáltatónk | Az Ön és köztünk váltott üzenetek | Válaszadás Önnek |

E szolgáltatók közül néhány az EGT-n kívül is kezelhet adatokat. Ahol ezt teszik, a jog által elismert garanciákra támaszkodnak, például megfelelőségi határozatra vagy általános szerződési feltételekre. Nem adjuk el az adatait, és nem használjuk marketingre, és nem hozunk Önre vonatkozó automatizált döntéseket.

A [fizetős beállítás feltételei](/support/terms/) szabályozzák a többit.

## Jogalap

Összesített, sütik nélküli elemzés egy nyilvános oldalon: jogos érdek,
GDPR 6. cikk (1) bekezdés f) pont. Az, hogy nagyjából tudjuk, hányan találnak rá
a projektre, arányos, és senkit nem azonosíthat.

Fizetős beállítás és támogatás: az Ön kérésére a szerződéskötést megelőző
lépések megtétele és a szerződés teljesítése (6. cikk (1) bekezdés b) pont),
valamint a számlák megőrzése, mert a törvény előírja (6. cikk (1) bekezdés
c) pont).

## Az Ön jogai

Erről a weboldalról nem tárolunk Önre vonatkozó személyes adatot; az összesített
számlálókon és azon kívül, amit a fent felsorolt adatfeldolgozók a saját
naplóikban őriznek, semmit nem tárolunk. Így nincs mit exportálnunk vagy
törölnünk az Ön adataiból.

Ha írt nekünk, vagy ügyfelünk volt, kérheti, hogy tájékoztassuk, mit tárolunk,
helyesbítsük vagy töröljük, korlátozzuk a felhasználását, használható formátumban
megkapja, vagy tiltakozhat a felhasználása ellen. A törlés nem terjed ki azokra a
számlákra, amelyeket a törvény szerint meg kell őriznünk. Ahol az Ön
hozzájárulására támaszkodunk, azt bármikor visszavonhatja. Írjon a
<privacy@drumandbytes.com> címre, és egy hónapon belül válaszolunk.

Ha az eszközt használja, az adatok az Ön számítógépén vannak, az Ön
ellenőrzése alatt. Törölje az adatbázist, és eltűnnek.

## Ki a felelős

A Delistdet a Drumandbytes OÜ üzemelteti (cégjegyzékszám: 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Észtország. Az ezen az oldalon szereplő bármiről, így a fenti
jogokról is, írjon a <privacy@drumandbytes.com> címre.

Bármit nyilvánosan is felvethet
[GitHub-hibajegyként](https://github.com/drumandbytes/delistd/issues/new).

Ha úgy gondolja, hogy tévedtünk, panaszt tehet az Észt Adatvédelmi
Felügyeletnél (Andmekaitse Inspektsioon, <https://www.aki.ee>), vagy ha máshol
él az EU-ban vagy az EGT-ben, a nemzeti adatvédelmi hatóságnál; lásd: [Adatvédelmi hatóságok](/hu/authorities/).
