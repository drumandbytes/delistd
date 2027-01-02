<!-- description: Hogyan kezelje az adatkereskedők válaszait a törlési kérelmeire: megerősítések, személyazonosság-ellenőrzések, elutasítások, és amit a Delistd automatikusan osztályoz. -->

# Adatkereskedői válaszok kezelése

Mit kell tenni, ha egy adatkereskedő válaszol egy törlési kérelemre. A legtöbb válasz nem
igényel változtatást a repóban; amelyek igen, azok az adatkereskedő szintű tények,
amelyeket a `data/brokers.yaml` fájl rögzít.

## Hogyan érkeznek meg a válaszok

A válaszok abba a postaládába érkeznek, amelyből küldött. A `delistd monitor` IMAP-on
lehúzza az adatkereskedői tartományokból érkező leveleket, osztályozza mindegyiket
(`internal/inbox/classify.go`), és megírja az előzmény- és folyamatsorokat; a
`delistd pipeline` megmutatja, mi vár még emberi beavatkozásra. A postaláda
kézi olvasása ugyanez a munka, adatbázis-írások nélkül.

A kérelmenkénti állapot (elküldve, visszaigazolva, megerősítve, lejárt) a postaládájában és az
SQLite-előzményekben él; nem ebben a repóban. Csak az *adatkereskedőre magára* vonatkozó tények kerülnek a
`data/brokers.yaml` fájlba. Az [EU-NOTES.md](../EU-NOTES.md) elmagyarázza, miért nincs itt
felülvizsgálati állapotfájl.

**Ellenőrizetlen feladók.** A `From` fejléc hamisítható, ezért a sikert vagy a „nincs tárolt adat” állapotot közlő választ csak akkor tekinti megbízhatónak a rendszer, ha a fogadó szerver kezeskedett a feladóért (`dmarc=pass`, vagy `dkim=pass` a feladó tartományára), vagy a válasz idézi egy olyan e-mail `Message-ID` értékét, amelyet a Delistd küldött annak az adatkereskedőnek. Ellenkező esetben visszatartja: „Ellenőrzést igényel” jelzéssel tárolja, a megbízhatóságát 0,5-re korlátozza, és a kérelem állapotát nem változtatja meg; a „Folyamat” oldal megmutatja, hogy Ön elolvashassa. Az `Authentication-Results` fejlécet csak akkor fogadja el, ha az authserv-id megegyezik a postaláda kiszolgálójának tartományával, egy ismert szolgáltatóéval vagy az `inbox.auth_server_id` értékével, a DKIM-aláírásnak pedig a feladó tartományától kell származnia (`header.d`; a `header.i` csak tartalékként; laza illeszkedés). A megbízható fejléc nélküli levél ellenőrizetlennek számít, nem hamisítottnak. Az „Átnézettnek jelölés” törli a jelzést, és sikert vagy adathiányt közlő válasznál alkalmazza az állapotot; az átnézett választ egy újabb vizsgálat vagy a `monitor --reclassify` nem jelöli meg újra. A visszapattanási értesítők ugyanezt az ellenőrzést kapják, és az a visszapattanás is ellenőrzöttnek számít, amely egy, a Delistd által küldött `Message-ID` értéket idéz; a valódi adatkereskedői címre vonatkozó minden más értesítést ellenőrizetlenként jelent, és csak a `bounces clear --include-unverified` paranccsal töröl. A válasz oldala és a `delistd pipeline replies` megmutatja, miért nem sikerült ellenőrizni a feladóját.

**A válasz típusának saját kezű megadása.** Ha az osztályozó nem tudja eldönteni, mit jelent egy válasz („We do not hold any personal data about you”, „The data related to the details you provided has been deleted”), nyissa meg az „Ellenőrzést igényel” listából, és használja az áttekintő oldalon az „Állítsa be a típust maga” lehetőséget: befejezve, nincs tárolt adat, űrlap szükséges, megerősítés szükséges vagy elutasítva. A típust a rendszer teljes megbízhatósággal tárolja, a jelzések törlődnek, egy újabb vizsgálat vagy a `delistd monitor --reclassify` nem nyúl hozzá, és az adatkereskedőnek küldött legutóbbi kérelem a megfelelő szakaszba lép, ugyanúgy, mintha a válasz eleve így osztályozva érkezett volna (a legutóbbi küldésnél régebbi válasz a szakaszt nem változtatja meg). A parancssorban ugyanez a `delistd pipeline replies --needs-review` (listázás) és a `delistd pipeline review <id> [--type t]` (lezárás).

**Emlékeztető levelek.** Ha az `options.followup` be van kapcsolva, az az adatkereskedő, amelytől a határidő lejártáig semmilyen válasz nem érkezett, a következő küldéskor emlékeztető levelet kap (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`); ez az előzményekben és a bizonyítékjelentésben ezen a sablonnéven jelenik meg. Bármilyen válasz, a visszapattanást és a besorolatlan választ is beleértve, a következő küldést ismét sima kérelemmé teszi, ezért a következő ciklus előtt osztályozza a válaszokat. Az emlékeztető után is hallgató adatkereskedőt a rendszer a `resend_after_days` leteltéig nem keresi meg újra; ehelyett készítsen panaszt a `delistd complaint` paranccsal.

**Minimális levelek.** Ha az `options.minimal_details` be van kapcsolva, a levelek csak a nevet, az e-mail-címet és az országot tartalmazzák, ezért több „további adatokra van szükségünk az azonosításához” típusú válaszra számítson. Ezekre kézzel válaszoljon, az adatkereskedő által kért további adattal; ez a beállítás vállalt ára, nem az adatkereskedő hibája.

**Válaszok másik tartományból.** A választ a rendszer először a feladó tartománya, majd annak aldomainje alapján rendeli adatkereskedőhöz (`mg.mailer.intelius.com` az `intelius.com` esetén). A legközelebbi nyilvántartott szülőtartomány nyer, a közös platformokhoz, például a `hubspot.com` tartományhoz pedig nem tartozik aldomain.

A saját tartományából válaszoló adatvédelmi platformot vagy ügyfélszolgálati rendszert (OneTrust, Zendesk, Jira) az `In-Reply-To` vagy a `References` fejlécben idézett `Message-ID` alapján párosítja: az adatkereskedő az, amelynek a kérelme ezt az azonosítót viselte. Az idézett azonosító csak azt mutatja meg, hogyan került elő a válasz, ezért az ilyen feladótól érkező siker vagy „nincs tárolt adat” válaszhoz továbbra is sikeres `dmarc`- vagy `dkim`-eredmény kell, különben a rendszer felülvizsgálatra visszatartja.

Ha ezek egyike sem illeszkedik, a `delistd monitor --unmatched` felsorolja a válasznak tűnő friss leveleket (adatvédelmi platform tartománya vagy adatvédelmi jellegű tárgy), a `delistd monitor --attach <message-id> --broker <id>` pedig egy ilyet az Ön által megnevezett adatkereskedőhöz iktat. A „Folyamat” oldalon ugyanez a „Nem párosított válaszok”, majd a „Hozzárendelés ehhez az adatkereskedőhöz”. Mivel Ön olvassa el, kezeskedettnek számít, és a rendszer megőrzi a levél saját `Message-ID` értékét, így a platform következő válasza ugyanabban a szálban már magától illeszkedik. Amíg nem iktat, semmi nem tárolódik.

Továbbra sem párosítható: az a másik tartományból érkező válasz, amely semmit sem idéz a mi levelünkből (sok jegykezelő rendszer az első visszaigazolást új szálként küldi), és az olyan kérelemre érkező válasz, amelyhez nincs tárolt `Message-ID`, például mert kézzel elküldöttnek jelölték.

**Melyik profil kapja a választ.** Ha több profil osztozik egy postaládán, a választ ahhoz a profilhoz iktatja, amelynek az e-mailje hordozta az idézett `Message-ID` értéket (`In-Reply-To` vagy `References`). Az a válasz, amely egyiket sem idézi, ahhoz a profilhoz kerül, amelyik legutóbb e-mailt küldött az adott adatkereskedőnek.

**Kapcsolati korlátok.** A `monitor` postaládánként 30 másodpercet ad a csatlakozásra, IMAP-parancsonként 60 másodpercet, összesen pedig 5 percet, így egy lefagyott szerver nem akaszthat meg egy vizsgálatot.

Miután intézkedett egy válasz ügyében, vigye ki a postaládából (a Kuka megfelel: ez
visszafordítható, és itt semmi nem üríti ki a kukát).

## Válasz → teendő

Az osztályozások az `internal/inbox/response.go` fájlban lévő `ResponseType` típust követik.

| A válasz tartalma | Típus | Teendő |
|---|---|---|
| Törlés megtörtént / elnyomva / „már nem tárolunk Önről adatot” | `success` | nincs teendő: archiválja a levelet |
| „Nincs rekord / nincs egyezés Önre” egy valódi adatkereskedőtől | `no_data_held` (Nincs tárolt adat) | nincs teendő: még mindig valódi adatkereskedő, egy későbbi újragyűjtés ismét listázhatja Önt |
| „Nem vagyunk adatkereskedő” / „csak B2B, nem tartozik a hatókörbe” | `rejected` | ellenőrizze a cég adatvédelmi tájékoztatóját. Ha a saját ügyfelein kívül nem tart nyilván személyeket: távolítsa el a bejegyzést a `data/brokers.yaml` fájlból, majd ellenőrizze a darabszám-alsó határt (lent). Ha csak munkahelyi szerepükben tart nyilván személyeket: állítsa be: `b2b: true`, és adjon hozzá dátumozott megjegyzést. Ha egy B2B-cég kéri, hogy vegyék le a listáról: távolítsa el, és jegyezze fel itt: [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| „Ezt nem dolgozzuk fel e-mailben – használja a webes űrlapunkat / portálunkat” | `form_required` | állítsa az `email: ""` értéket, állítsa be/frissítse az `opt_out_url` értékét az általuk megnevezett űrlapra, és adjon hozzá egy dátumozott `notes:` sort |
| „Csak X ország adatait tároljuk; ne küldjenek nekünk kérelmeket máshonnan” | - | állítsa be a `countries: [XX]` értéket (ISO-kód), és adjon hozzá egy dátumozott `notes:` sort; ha eltávolítást kérnek, inkább távolítsa el a bejegyzést |
| Hivatalos személyazonosító okmány nélkül nem intézkedik | - | először utasítsa el ezzel: `delistd pipeline refuse-id <id> --send` (GDPR- és UK GDPR-kérelmek). Ha ragaszkodnak hozzá: állítsa be a `category: requires-id` értéket, és adjon hozzá egy dátumozott `notes:` sort (a felhasználók ezt a kategóriát tömegesen kizárják) |
| Megerősítő / azonosító hivatkozás, amelyre kattintani kell | `confirmation_required` | kattintson rá (vagy futtassa a `delistd confirm` parancsot): adatváltozás nincs. A `confirm` csak `https` hivatkozásokat nyit meg, az adatkereskedő saját tartományán |
| „Csak mobil hirdetési azonosítókat tárolunk; küldje el a MAID / IDFA / AAID azonosítóját” | bármelyik (jelző, nem típus) | „Hirdetési azonosítót kér” jelzést kap. Válaszoljon a `delistd pipeline reply-adid <id> [--label phone] --send` paranccsal vagy az áttekintő oldal „Válasz hirdetési azonosítóval” mezőjével. Az azonosító a profil `advertising_ids` értékéből származik, és egyszer megy el, az adatkereskedő saját címére. Soha ne tegye kérelemsablonba vagy `notes:` sorba. A korábban tárolt válaszok a `delistd monitor --reclassify` után kapják meg a jelzőt |
| Visszapattanás / megszűnt cím | `bounced` | `delistd bounces mark <id>`, vagy állítsa be kézzel az `email: ""` értéket dátumozott megjegyzéssel. Soha ne töröljön valódi adatkereskedőt visszapattanás miatt: az `internal/broker/broker.go` fájlban lévő `MarkEmailUnreachable` azért létezik, hogy a rekord megmaradjon egy későbbi működő címhez |
| Valódi törvényi kivételre (FCRA / GLBA / DPPA) hivatkozva elutasít, valódi zsákutca | `rejected` | állítsa be az `email: ""` értéket, és adjon hozzá egy dátumozott `notes:` sort, amely megjelöli a jogalapot; tartsa meg a sort (lásd a `goodhire` bejegyzést) |

A `no_data_held` válasz nem igényel teendőt, de előbb ellenőrizze: a kérelem csak akkor kerül a „Nincs tárolt adat” állapotba, ha a válasz besorolása kellően megbízható (legalább 0,7) és nincs felülvizsgálatra megjelölve. Az olyan tárgysorok, mint a „not found” vagy a „no record”, önmagukban nem számítanak elutasításnak; a szövegtörzs dönt. Használja az újraosztályozás műveletet (`monitor --reclassify`) egy régebbi válaszon, amely még `rejected` állapotot mutat, de rekord hiányaként olvasható. A feltételes válaszok és a személyazonosság-ellenőrzési kérések továbbra is felülvizsgálatot igényelnek.

Az újraosztályozás az eltárolt szövegből dolgozik, levelek letöltése nélkül. Az aktuális kérelmet és a felváltott függő munkát csak akkor oldja fel, ha a legutóbbi válasz besorolása megbízható, és megtartja az újabb kérelmeket és feladatokat, a befejezett vagy kihagyott munkát, a kézi folyamathaladást, az eredeti üzeneteket és a feladatjegyzeteket.

Az „eltávolítja a bejegyzést” és az „üresre állítja az e-mailt” közötti választás mérlegelés kérdése:
törölje, ha a cég valóban nem adatkereskedő, és nincs mihez visszatérni; üresre állítás + megjegyzés,
ha adatkereskedő, csak e-mailben nem érhető el, vagy ha olyan zsákutca, amelyet érdemes megjegyezni.

## A `data/brokers.yaml` szerkesztése

- **Dátumozott megjegyzések**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Fűzze hozzá egy meglévő megjegyzéshez ahelyett, hogy a történetét lecserélné.
- **Commitok**: ahol lehet, egy bejegyzésnyi változás commitonként, `fix(brokers):` vagy `chore(brokers):` hatókörrel. Conventional Commits; a release-please ezeket olvassa.
- **Generált fájlok**: a `site/data/brokers.json` és a `site/data/guides.json` a `delistd guides` terméke, és git által figyelmen kívül hagyott; a Hugo ezekből építi az útmutatóoldalakat (`site/content/brokers/_content.gotmpl`). Adatszerkesztés miatt ne generálja újra őket.
- **Darabszám-alsó határ**: bármely hozzáadás/eltávolítás után futtassa: `grep -c '^    - id:' data/brokers.yaml`. A `README.md`, a `docs/architecture.md`, az `EU-NOTES.md`, a weboldal és a webes beállítóoldal is „1,400+” értéket állít: tartsa a valós darabszámot 1400 vagy afölött, vagy javítsa mindet ([auditing.md](auditing.md#the-public-count-claim)). Az `internal/broker` CI is megbukik a `MinSaneBrokerCount` (200) alatt.
