<!-- description: Törlési kérelmek küldése és nyomon követése több személy számára egyetlen Delistd-telepítésből, profilonként teljesen különálló előzményekkel. -->

# Több profil

Egy telepítés egynél több azonosság (házastárs, családtag) törlési kérelmeit is küldheti és követheti ugyanabból a konfigurációból, adatkereskedői listából és postaládából, úgy, hogy az egyes profilok előzményei, folyamatállapota és küldési feladatai külön maradnak. A legtöbb telepítésnek csak a `delistd init` által létrehozott profil kell; az alábbiak akkor számítanak, ha a `delistd profile add` parancsot használja.

Az egyprofilos telepítésen nem kell változtatni. A `config.Load` a régi (0.11 előtti) legfelső szintű `profile:` blokkot a `profiles:` alá helyezi `id: default` azonosítóval, az eredetit pedig `config.yaml.1x.bak` néven megtartja. Az előzményekben a `removal_requests`, a `broker_responses` és a `pending_tasks` táblához egy `profile_id TEXT NOT NULL DEFAULT 'default'` oszlop került, amely minden régi sort kitölt; ezt a `TestMigrationBackfillsExistingRowsToDefaultProfile` ellenőrzi.

## Konfiguráció

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- A `GetProfiles()` a feloldott lista (a beállítás előtt egy üres `default`); a `PrimaryProfile()` a `default` bejegyzés, ennek hiányában az első, és ezt szerkeszti az `init`.
- A `GetProfile(id)` egyet old fel: egyetlen profil esetén az üres `id` az a profil, több profil esetén az üres `id` hiba, amely felsorolja az azonosítókat (ezért „kötelező, ha nem egyértelmű” a `--profile`), a nem üres `id` pedig kis- és nagybetűkre való tekintet nélkül egyezik, vagy hibát ad.
- A `Validate()` minden profilt ellenőriz (egyedi, kis- és nagybetűre érzéketlen azonosítók, kötelező név és e-mail).

A kód az `internal/config/profiles.go` és a `mail.go` fájlban van.

### Profilonkénti e-mail-fiókok

Alapértelmezetten minden profil a legfelső szintű `email:` (SMTP) és `inbox:` (IMAP) blokkon osztozik. Egy profil beállíthat ehelyett saját `mail:` blokkot, így az egyes személyek kérelmei nem torlódnak egyetlen címre, ami csökkenti az adatkereskedőnkénti küldési korlátokat, és megkönnyíti a válaszok hozzárendelését ([#75](https://github.com/drumandbytes/delistd/issues/75)):

```yaml
profiles:
  - id: spouse
    first_name: ...
    mail:
      email:               # replaces the shared email: block for this profile's sends
        from: spouse@example.org
        smtp: { host: smtp.fastmail.com, port: 465, username: spouse@example.org, password: app-password }
      inbox:               # replaces the shared inbox: block for this profile's replies
        enabled: true
        provider: fastmail # a preset id fills server and port, or set them directly
        email: spouse@example.org
        password: app-password
```

Bármelyik mező elhagyható: egy profil küldhet a saját fiókjából, és közben az alapértelmezett postaládán osztozhat, vagy fordítva. A csak küldő szolgáltatók (Amazon SES) csak az `email` részt kapják, így a válaszaik a megosztott postaládába érkeznek.

Az `EmailForProfile(p)` és az `InboxForProfile(p)` a tényleges fiókot adja vissza (a felülírást, ennek hiányában a megosztott blokkot); minden küldési út az `EmailForProfile`-on halad át. A `ConfiguredInboxes()` felsorolja az összes profilon át engedélyezett, egymástól különböző postaládát, cím szerint ismétlődés nélkül: a `delistd monitor` mindegyiket átvizsgálja (egyidejűleg csak `--watch` esetén), míg a webes felület vizsgálata, újravizsgálata és újraosztályozása csak az aktív profil postaládájára terjed ki, ezért az összesre a `monitor` parancsot futtassa. A `delistd profile add|edit` és a webes profilűrlapok (`partials/mail-account.html`, `mailform.go`) a felülírást ugyanazokkal az előbeállításokkal állítják be, mint a kezdeti beállítás.

## Előzmények hatóköre

Szinte minden `history.Store` metódus kap egy `profileID` értéket, és eszerint szűr. Egy szándékosan globális: a `GetAllBrokerResponses`, mert az egyetlen megosztott postaládán működik.

**Megosztott postaláda.** A több profil által megosztott postaláda az összes válaszukat együtt hordozza, ezért a választ ahhoz a profilhoz rendeljük, amelyik ténylegesen e-mailt küldött az adott adatkereskedőnek, nem ahhoz, amelyik a vizsgálatot végző munkamenetben aktív. A `Store.ResolveProfileForBroker(brokerID)` megkeresi az adott adatkereskedő legutóbbi `removal_requests` sorát az összes profilon át (ennek hiányában a `default` marad), és az `inbox.RecordReply` ezt hívja e-mailenként, mielőtt eltárolja az osztályozott választ.

## Parancssor

A globális `--profile <id>` kapcsoló a `resolveProfile(cfg)` függvényen halad át, és a `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` és `mark-sent` parancsokra vonatkozik. A `profile list|add|edit|remove` a bejegyzéseket kezeli. Az `init` újrafuttatása egy meglévő konfiguráción megtartja a `profile add` paranccsal hozzáadott profilokat, és a `default` bejegyzést szinkronban tartja az imént újra megadott mezőkkel.

## Webes felület

- Az aktív profil egy egyszerű süti, a `delistd_profile`, nem a `SessionStore`, amely csak a beállítási varázslóhoz létezik. A `Server.activeProfile(r)` ellenőrzi a beállított profilokkal szemben, és az elsőre esik vissza.
- A `POST /api/profile` (`handleAPISwitchProfile`) ellenőrzi a `profile_id` értéket, beállítja a sütit, és átirányít egy azonos eredetű `redirect` értékre.
- Minden oldal sablonadata hordozza a `Profiles`, `ActiveProfile` és `CurrentPath` értékeket, így a navigáció meg tudja jeleníteni a váltót (egy automatikusan elküldő `<select>`, csak egynél több profil esetén látható) anélkül, hogy minden kezelőnek be kellene kötnie.
- A küldési feladatok hordozzák a `ProfileID` értéket, a `JobManager.GetActive(profileID)` és a `CreateIfNoActive(total, profileID)` pedig profilhoz kötött, így két profil egy időben küldhet „a feladat már aktív” ütközés nélkül.

## Profilonkénti adatút hozzáadása

Minden új `history.Store` metódus, webes vagy parancssori út, amely felhasználóspecifikus adatot érint, `profileID` értéket kap, és eszerint szűr, mint a meglévők. Ha az adat a megosztott postaládából származik, a tulajdonost a `ResolveProfileForBroker` segítségével kell megállapítani, nem az aktív profil használatával.
