<!-- description: A Delistd minden parancsa, kapcsolója és config.yaml kulcsa: törlési kérelmek küldése, a postaláda figyelése és a helyi webes felület futtatása. -->

# Parancsok és konfiguráció

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Parancsok

A `profile`, az `add-broker` és a `list-brokers` kivételével minden parancs elfogad egy globális `--profile <id>` kapcsolót; egy profil esetén elhagyható, több profil esetén kötelező ([multi-profile.md](multi-profile.md)). A `--config <path>` és a `--brokers <path>` szintén globális.

| Command | What it does |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | A webes felület (ezt futtatja a futtatható fájl dupla kattintása). A `--listen` és az `--allowed-hosts` konténerekhez és helyi hálózatokhoz való ([docker.md](docker.md)) |
| `init` | Interaktív konfigurációs beállítás |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Törlési kérelmek küldése; a `--manual` végigvezeti a listán, hogy mindegyiket Ön küldje el |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Az e-mailek előállítása a szabványos kimenetre, vagy adatkereskedőnként egy `.eml` fájlba |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Kézzel elküldött kérelem rögzítése |
| `monitor [--days 7] [--watch] [--reclassify]` | A postaláda átvizsgálása válaszok után; a `--reclassify` újra lefuttatja az osztályozót minden elmentett válaszon |
| `status [--limit 50]` / `pipeline` | Előzmények és statisztikák; mely adatkereskedőknél kell nyomon követés |
| `confirm` / `fill` | Megerősítő hivatkozások megnyitása az adatkereskedői e-mailekből; leiratkozási űrlapok kitöltése böngészővel. A `DELISTD_CHROME_URL=http://host:9222` egy már futó Chrome-hoz kapcsolódik ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Bizonyítékjelentés adatvédelmi hatósághoz vagy noyb-panaszhoz |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Egy GDPR 77. cikk szerinti panasz megszövegezése minden olyan adatkezelőre, amelynél lejárt a határidő (vagy a megnevezettekre), a hatóság nyelvén (24 nyelv; a `--lang en` angolt kényszerít). Szövegfájlok, 0600-as módban; csak GDPR/brit GDPR hatóságokhoz |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Az adatkereskedői lista, kivéve azokat az adatkereskedőket, amelyek csak a profilja országától eltérő országokat kezelik |
| `add-broker` | Saját adatkereskedő felvétele |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | A nyilvántartás javítása, ha egy e-mail visszapattant; a visszapattant címek megkeresése és törlése |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | MX- és weboldal-élőségi ellenőrzés; a `--fix` törli a megszűnt e-mail-tartományokat |
| `validate-brokers [file]` | Szerkezeti ellenőrzés (azonosítók, nevek, régiók, e-mail-címek, URL-ek; hiba esetén nem nulla kilépési kód); argumentum nélkül mindkét beépített listát ellenőrzi |
| `update-brokers [--check]` | A legújabb lista letöltése (feltételes; a `~/.delistd/brokers.yaml` fájlt írja) |
| `auto [--once] [--every 6h]` | Felügyelet nélküli ciklus: elküldi, ami esedékes minden profilnál, majd átvizsgálja a postaládákat |
| `schedule install\|remove\|status` | A launchd vagy a systemd futtassa az `auto --once` parancsot 6 óránként |
| `passphrase set\|clear` | Extra zár a tárolt levelezési jelszavakon ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Elnevezett profilok |
| `oauth login [--client-id ID] [--email ADDRESS]` | Bejelentkezés az Outlook.comba eszközkóddal, és eltárolás küldő és bejövő fiókként ([outlook.md](outlook.md)); meglévő konfiguráció kell hozzá. A Delistd megosztott Microsoft-alkalmazását használja, hacsak a `--client-id`, egy konfigurációs `client_id` vagy a `DELISTD_OAUTH_CLIENT_ID` mást nem mond |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Helyi MCP-szerver stdio-n (kísérleti); az ügynök által indított kötegek jóváhagyása vagy listázása ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Karbantartóknak: azoknak az adatoknak az előállítása, amelyekből a weboldal az útmutatóoldalait építi |

**Adatkereskedői lista.** A binárisba van beágyazva. A `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` és `serve` esetén a sorrend: `--brokers <path>`, majd `options.broker_file`, majd `options.broker_list: verified` (a kisebb, nyilvántartásokból származó lista, `data/brokers-verified.yaml`), majd `~/.delistd/brokers.yaml` (az `update-brokers` által), végül a beágyazott teljes lista. A `send --list full|verified` egy futtatás erejéig felülírja az `options.broker_list` értékét. A többi parancs (`audit-brokers`, `guides`, `list-brokers`) mindig a teljes listát használja. Az `add-broker` és a `cleanup-bounces` a `./data/brokers.yaml` fájlt szerkeszti egy forrás-checkoutban (vagy a `--brokers` fájlt); egy telepített példány a saját bejegyzéseit a `~/.delistd/brokers.local.yaml` fájlba írja, amely a használatban lévő lista fölé olvad (azonos azonosító esetén az Öné nyer), és az `update-brokers` sosem nyúl hozzá. Egy telepített `cleanup-bounces --remove` (és a webes felület Clear gombja) csak a visszapattant címet rögzíti a `~/.delistd/dead-emails.yaml` fájlban: bármely adatkereskedő, amelynek jelenlegi e-mail-címe szerepel benne, törölt e-mail-lel és dátumozott megjegyzéssel töltődik be, a bejegyzés többi része pedig tovább követi a listafrissítéseket; ha egy későbbi lista új címet ad az adatkereskedőnek, az új címet használja. A régebbi verziók a teljes törölt bejegyzést átmásolták a `brokers.local.yaml` fájlba; a lista betöltésekor az ilyen érintetlen másolatokból `dead-emails.yaml` bejegyzések lesznek, és ami szerkesztve van, azt békén hagyja.

**Kiválasztó kapcsolók.** A `--region` és a `--category` ismételhető, vagy vesszővel elválasztott értékeket fogad a `send`, `draft`, `mark-sent`, `list-brokers` és `audit-brokers` parancsokon (az értékek egy kapcsolón belül VAGY, a kapcsolók között ÉS viszonyban állnak); a `send` ezen kívül a `--broker` és `--exclude` kapcsolót is fogadja. A `--status eligible` (az alapértelmezett) azt jelenti: még sosem küldtek, sikertelen volt, vagy az utolsó sikeres küldés legalább 25 napja történt.

**Automatizálás.** Az `auto --once` egy ciklust futtat; nélküle az `auto` az előtérben, `--every` időközönként (legalább 1 óra) ismétlődik, és nem indul el, amíg az operációs rendszer feladata telepítve van. A `schedule install` egy launchd ügynököt (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, kimenet az `auto.log` fájlban a konfiguráció mellett) vagy egy systemd felhasználói időzítőt (`delistd-auto.timer`, kimenet a naplóban) ír, amely az `auto --once --config <abs path>` parancsot 00:07-kor, 06:07-kor, 12:07-kor és 18:07-kor futtatja; a kihagyott időpontok ébredéskor lefutnak. Ez 6 óránként van, nem naponta, mert a `daily_send_limit` gördülő 24 órás ablak: pontosan 24 órával későbbi futtatás még kimerítve találná a korlátot. Minden mód osztozik a konfigurációs könyvtárban lévő `auto.lock` fájlon, így a ciklusok sosem fedik egymást, és az utolsó eredményt az `auto-state.json` fájlba írják (ezt a `schedule status` mutatja).

A webes felület Settings → Automation kártyája ugyanezt végzi terminál nélkül: telepítheti vagy eltávolíthatja az operációs rendszer feladatát, bekapcsolhatja az alkalmazáson belüli ütemezőt (`schedule.enabled`: amíg a `serve` nyitva van, 6 óránként gyermekfolyamatként futtatja az `auto --once` parancsot), vagy azonnal lefuttathat egy ciklust. Minden profilra kiterjed. A „Send all” megtagadja a futást, amíg egy ciklus tartja a zárat, és egy napi korlát miatt szüneteltetett, majd induláskor folytatott feladat kihagyja azokat az adatkereskedőket, amelyeknek a szüneteltetés óta küldtek.

**Webes felületi megfelelők.** Az `export` a History → Export evidence; a `complaint` a History → Complaint letters (egy .zip, azonos nyelvi szabályokkal); a `mark-bounced` a Brokers oldalon egy Sent állapot melletti „bounced?” hivatkozás; az `update-brokers` a Settings → Broker List (a futó szerver listáját is újratölti); az `add-broker` a Brokers → + Add broker. A megosztott lista karbantartása (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) és a böngészőautomatizálás (`fill`, `confirm`) csak a parancssorban érhető el. A teljes megfeleltetés: [ui-cli-parity.md](ui-cli-parity.md).

## Konfiguráció

A `delistd mcp` a webes felülettel közös konfigurációt, adatkereskedői listát, profilokat és előzményeket használ; a kötegek csak az Ön jóváhagyása után indulnak ([mcp.md](mcp.md)). Kísérleti, és kívül esik a stabilitási szerződésen ([stability.md](stability.md)).

A felhasználói konfiguráció a `~/.delistd/config.yaml` fájlban található (a teljes séma a `config.example.yaml` fájlban). Fő szakaszai:

- `profiles`: személyenként egy bejegyzés: `id` (stabil, az előzményekben tárolt, `default` az, amelyet a `delistd init` létrehoz) + név/cím/e-mail + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` a régi azonosságok alatt indexelt rekordok megtalálásához (szerkeszthetők a `delistd init` / `delistd profile edit` parancsban és a webes profilűrlapon, soronként egy). Minden bejegyzés beállíthatja saját `mail.email`/`mail.inbox` értékét, hogy az alábbi megosztott blokkok helyett külön fiókon keresztül küldjön/figyeljen; lásd [multi-profile.md](multi-profile.md). A `passphrase_protected` (legfelső szint) a `delistd passphrase set` állítja be, és a levelezési jelszavakat jelmondattal védettnek jelöli. A `country` ISO 3166-1 alpha-2 kód (az `init` és a webes űrlap nevet is elfogad, és a kódot tárolja). Az 1.x konfiguráció (legfelső szintű `profile:` blokk, szabad szöveges ország, `email.provider`) az első betöltéskor átalakul, és az eredetit a jelszavak üresre törlésével menti
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). A TLS alapértelmezetten be van kapcsolva: a 465-ös port = implicit TLS, bármely más port = kötelező STARTTLS; a `use_tls: false` csak felhasználónév nélkül fogadható el (helyi relé). A loopback hosztok (Proton Mail Bridge) kihagyják a tanúsítvány-ellenőrzést. A `provider:` nem kötelező (csak az `smtp` fogadható el). A beállítási előbeállítások az `internal/config/providers.go` fájlban találhatók
- `options`: `template` (`gdpr`/`ccpa`/`generic`, vagy `custom` a saját `custom_template` szövege használatához: Go-sablon a beépített mezőkkel, nem kötelező első sor: `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (a saját listájának útvonala), `regions`, `excluded_brokers`, `excluded_categories` (egy kategória minden adatkereskedőjének kihagyása, pl. `requires-id`), `send_mode` (`manual` = a Delistd sosem küld; előállítás a `draft` / `send --manual` paranccsal, rögzítés a `mark-sent` paranccsal; `email:` blokk nem szükséges)
- az `email.smtp` / `inbox` az Outlook.comhoz az `auth: oauth2` és a `client_id` értéket is fogadja, amelyeket a `delistd oauth login` ír (a frissítési token titkosítva, a `password` mezőben tárolódik). Lásd [outlook.md](outlook.md)
- `inbox`: IMAP-beállítások (a `provider` egy előbeállítás-azonosító, amely kitölti a `server`/`port` értéket, vagy közvetlenül megadhatók; 993 = TLS, más portok = STARTTLS), a `monitor`/`pipeline`/a webes felület postaláda-vizsgálatához. Alapértelmezetten megosztott minden olyan profil között, amely nem állít be saját `mail.inbox` felülírást (lásd [multi-profile.md](multi-profile.md#shared-inbox)); a `monitor` egy futtatásban minden külön postaládát átvizsgál, a webes felület vizsgálata/újravizsgálata csak az aktív profil sajátját
- `pipeline`: böngészőautomatizálási beállítások a `fill` parancshoz
- `schedule`: az `enabled: true` hatására a futó `delistd serve` 6 óránként automatizált ciklust futtat (az alkalmazáson belüli tartalék, ha a `schedule install` által készített operációs rendszeri feladat nincs beállítva; amíg az él, figyelmen kívül marad). A webes felület Settings → Automation kártyájáról is beállítható
