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

**Ellenőrizetlen feladók.** A `From` fejléc hamisítható, ezért a sikert vagy a „nincs birtokolt adat” állapotot kifejező választ csak akkor tekintjük megbízhatónak, ha a fogadó szerver kezeskedett a feladóért (`dmarc=pass`, vagy `dkim=pass` a feladó tartományára), vagy a válasz idézi egy olyan e-mail `Message-ID` értékét, amelyet a Delistd küldött annak az adatkereskedőnek. Ellenkező esetben eltárolja, „needs review” jelzéssel látja el, a megbízhatóságát 0,5-ben maximalizálja, és nem léptet a folyamat szakaszán; a Pipeline oldal megmutatja, hogy elolvashassa. Az `Authentication-Results` fejléc nélküli levél ellenőrizetlennek számít, nem hamisítottnak. A visszapattanási értesítők ugyanezt az ellenőrzést kapják: egy valódi adatkereskedői címre vonatkozó, sikeres DMARC- vagy DKIM-eredmény nélküli értesítést ellenőrizetlenként jelent, és sosem töröl automatikusan.

**Melyik profil kapja a választ.** Ha több profil osztozik egy postaládán, a választ ahhoz a profilhoz iktatja, amelynek az e-mailje hordozta az idézett `Message-ID` értéket (`In-Reply-To` vagy `References`). Az a válasz, amely egyiket sem idézi, ahhoz a profilhoz kerül, amelyik legutóbb e-mailt küldött az adott adatkereskedőnek.

**Kapcsolati korlátok.** A `monitor` postaládánként 30 másodpercet ad a csatlakozásra, IMAP-parancsonként 60 másodpercet, összesen pedig 5 percet, így egy lefagyott szerver nem akaszthat meg egy vizsgálatot.

Miután intézkedett egy válasz ügyében, vigye ki a postaládából (a Kuka megfelel: ez
visszafordítható, és itt semmi nem üríti ki a kukát).

## Válasz → teendő

Az osztályozások az `internal/inbox/response.go` fájlban lévő `ResponseType` típust követik.

| Reply says | Type | Action |
|---|---|---|
| Törlés megtörtént / elnyomva / „már nem tárolunk Önről adatot” | `success` | nincs teendő: archiválja a levelet |
| „Nincs rekord / nincs egyezés Önre” egy valódi adatkereskedőtől | `no_data_held` (No data held) | nincs teendő: még mindig valódi adatkereskedő, egy későbbi újragyűjtés ismét listázhatja Önt |
| „Nem vagyunk adatkereskedő” / „csak B2B, nem tartozik a hatókörbe” | `rejected` | távolítsa el a bejegyzést a `data/brokers.yaml` fájlból, majd ellenőrizze a darabszám-alsó határt (lent) |
| „Ezt nem dolgozzuk fel e-mailben – használja a webes űrlapunkat / portálunkat” | `form_required` | állítsa az `email: ""` értéket, állítsa be/frissítse az `opt_out_url` értékét az általuk megnevezett űrlapra, és adjon hozzá egy dátumozott `notes:` sort |
| „Csak X ország adatait tároljuk; ne küldjenek nekünk kérelmeket máshonnan” | - | állítsa be a `countries: [XX]` értéket (ISO-kód), és adjon hozzá egy dátumozott `notes:` sort; ha eltávolítást kérnek, inkább távolítsa el a bejegyzést |
| Hivatalos személyazonosító okmány nélkül nem intézkedik | - | állítsa be a `category: requires-id` értéket, és adjon hozzá egy dátumozott `notes:` sort (a felhasználók ezt a kategóriát tömegesen kizárják) |
| Megerősítő / azonosító hivatkozás, amelyre kattintani kell | `confirmation_required` | kattintson rá (vagy futtassa a `delistd confirm` parancsot): adatváltozás nincs. A `confirm` csak `https` hivatkozásokat nyit meg, az adatkereskedő saját tartományán |
| Visszapattanás / megszűnt cím | `bounced` | `delistd mark-bounced <id>`, vagy állítsa be kézzel az `email: ""` értéket dátumozott megjegyzéssel. Soha ne töröljön valódi adatkereskedőt visszapattanás miatt: az `internal/broker/broker.go` fájlban lévő `MarkEmailUnreachable` azért létezik, hogy a rekord megmaradjon egy későbbi működő címhez |
| Valódi törvényi kivételre (FCRA / GLBA / DPPA) hivatkozva elutasít, valódi zsákutca | `rejected` | állítsa be az `email: ""` értéket, és adjon hozzá egy dátumozott `notes:` sort, amely megjelöli a jogalapot; tartsa meg a sort (lásd a `goodhire` bejegyzést) |

A `no_data_held` válasz nem igényel teendőt, de előbb ellenőrizze: a kérelem csak akkor kerül a „No data held” állapotba, ha a válasz magabiztos (legalább 0,7) és nincs felülvizsgálatra megjelölve. Az olyan tárgysorok, mint a „not found” vagy a „no record”, önmagukban nem számítanak elutasításnak; a szövegtörzs dönt. Használja az újraosztályozás műveletet (`monitor --reclassify`) egy régebbi válaszon, amely még `rejected` állapotot mutat, de rekord hiányaként olvasható. A feltételes válaszok és a személyazonosság-ellenőrzési kérések továbbra is felülvizsgálatot igényelnek.

Az újraosztályozás az eltárolt szövegből dolgozik, levelek letöltése nélkül. Az aktuális kérelmet és a felváltott függő munkát csak akkor oldja fel, ha a legutóbbi válasz magabiztos, és megtartja az újabb kérelmeket és feladatokat, a befejezett vagy kihagyott munkát, a kézi folyamathaladást, az eredeti üzeneteket és a feladatjegyzeteket.

Az „eltávolítja a bejegyzést” és az „üresre állítja az e-mailt” közötti választás mérlegelés kérdése:
törölje, ha a cég valóban nem adatkereskedő, és nincs mihez visszatérni; üresre állítás + megjegyzés,
ha adatkereskedő, csak e-mailben nem érhető el, vagy ha olyan zsákutca, amelyet érdemes megjegyezni.

## A `data/brokers.yaml` szerkesztése

- **Dátumozott megjegyzések**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Fűzze hozzá egy meglévő megjegyzéshez ahelyett, hogy a történetét lecserélné.
- **Commitok**: ahol lehet, egy bejegyzésnyi változás commitonként, `fix(brokers):` vagy `chore(brokers):` hatókörrel. Conventional Commits; a release-please ezeket olvassa.
- **Generált fájlok**: a `site/data/brokers.json` és a `site/data/guides.json` a `delistd guides` terméke, és git által figyelmen kívül hagyott; a Hugo ezekből építi az útmutatóoldalakat (`site/content/brokers/_content.gotmpl`). Adatszerkesztés miatt ne generálja újra őket.
- **Darabszám-alsó határ**: bármely hozzáadás/eltávolítás után futtassa: `grep -c '^    - id:' data/brokers.yaml`. A `README.md`, a `docs/architecture.md`, az `EU-NOTES.md`, a weboldal és a webes beállítóoldal is „1,300+” értéket állít: tartsa a valós darabszámot 1300 vagy afölött, vagy javítsa mindet ([auditing.md](auditing.md#the-public-count-claim)). Az `internal/broker` CI is megbukik a `MinSaneBrokerCount` (200) alatt.
