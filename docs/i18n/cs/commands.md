<!-- description: Každý příkaz, příznak a klíč config.yaml v Delistd: odesílání žádostí o výmaz, sledování doručené pošty a provoz místního webového rozhraní. -->

# Příkazy a konfigurace

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Příkazy

Každý příkaz kromě `profile`, `add-broker` a `list-brokers` přijímá globální `--profile <id>`; s jediným profilem ho vynechte, při více profilech je povinný ([multi-profile.md](multi-profile.md)). Globální jsou také `--config <path>` a `--brokers <path>`.

| Příkaz | Co dělá |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Webové rozhraní (to, co spustí dvojklik na binárním souboru). `--listen` a `--allowed-hosts` jsou pro kontejnery a místní sítě ([docker.md](docker.md)) |
| `init` | Interaktivní nastavení konfigurace |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Odešle žádosti o výmaz; `--manual` projde seznam, takže každou odesíláte sami |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Vykreslí e-maily na standardní výstup nebo jako jeden `.eml` na zprostředkovatele |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Zaznamená ručně odeslanou žádost |
| `monitor [--days 7] [--watch] [--reclassify]` | Prohledá doručenou poštu kvůli odpovědím; `--reclassify` znovu spustí klasifikátor nad každou uloženou odpovědí |
| `status [--limit 50]` / `pipeline` | Historie a statistiky; kteří zprostředkovatelé vyžadují navazující krok |
| `confirm` / `fill` | Kliká na potvrzovací odkazy z e-mailů zprostředkovatelů; vyplňuje formuláře pro odhlášení pomocí prohlížeče. `DELISTD_CHROME_URL=http://host:9222` se připojí k existujícímu Chromu ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Zpráva s důkazy pro stížnost u DPA nebo noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Připraví jednu stížnost podle čl. 77 GDPR pro každého správce po lhůtě (nebo pro jmenované) v jazyce úřadu (24 jazyků; `--lang en` vynutí angličtinu). Textové soubory, režim 0600; jen úřady GDPR/UK GDPR |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Seznam zprostředkovatelů bez těch, kteří vyřizují jen jiné země než ta z vašeho profilu |
| `add-broker` | Přidá vlastního zprostředkovatele |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Opraví záznam, když se e-mail vrátil; najde a vymaže adresy, které se vracejí |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Kontrola MX a dostupnosti webu; `--fix` vymaže mrtvé e-mailové domény |
| `validate-brokers [file]` | Strukturální kontrola (id, názvy, regiony, e-maily, URL; při problému nenulový návratový kód); bez argumentu zkontroluje oba vestavěné seznamy |
| `update-brokers [--check]` | Stáhne nejnovější seznam (podmíněně; zapisuje `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Bezobslužný cyklus: odešle, co je na řadě, pro každý profil a pak prohledá schránky |
| `schedule install\|remove\|status` | Nechá launchd nebo systemd spouštět `auto --once` každých 6 hodin |
| `passphrase set\|clear` | Další zámek na uložená hesla k poště ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Pojmenované profily |
| `oauth login [--client-id ID] [--email ADDRESS]` | Přihlásí se k Outlook.com pomocí kódu zařízení a uloží ho jako odesílací a doručený účet ([outlook.md](outlook.md)); vyžaduje existující konfiguraci. Používá sdílenou aplikaci Microsoft od Delistd, pokud `--client-id`, `client_id` v konfiguraci nebo `DELISTD_OAUTH_CLIENT_ID` neříká jinak |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Místní server MCP přes stdio (experimentální); schvaluje nebo vypisuje dávky agenta ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Pro správce: zapíše data, z nichž web sestavuje stránky průvodců |

**Seznam zprostředkovatelů.** Je vestavěn do binárního souboru. Pro `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` a `serve` platí pořadí: `--brokers <path>`, pak `options.broker_file`, pak `options.broker_list: verified` (menší seznam z registrů, `data/brokers-verified.yaml`), pak `~/.delistd/brokers.yaml` (z `update-brokers`), pak vestavěný úplný seznam. `send --list full|verified` přepíše `options.broker_list` pro jedno spuštění. Ostatní příkazy (`audit-brokers`, `guides`, `list-brokers`) vždy používají úplný seznam. `add-broker` a `cleanup-bounces` upravují `./data/brokers.yaml` ve zdrojovém checkoutu (nebo soubor z `--brokers`); nainstalovaná kopie zapisuje vaše vlastní záznamy do `~/.delistd/brokers.local.yaml`, sloučeného přes kterýkoli používaný seznam (stejné id: vyhrává váš) a `update-brokers` se ho nikdy nedotkne. Nainstalovaný `cleanup-bounces --remove` (a Clear ve webovém rozhraní) zaznamená jen adresu, která se vrací, do `~/.delistd/dead-emails.yaml`: každý zprostředkovatel, jehož aktuální e-mail je na něm, se načte s vymazaným e-mailem a datovanou poznámkou a zbytek záznamu dál sleduje aktualizace seznamu; pokud pozdější seznam dá tomuto zprostředkovateli novou adresu, použije se nová. Starší verze kopírovaly celý vymazaný záznam do `brokers.local.yaml`; načtení seznamu takové needitované kopie převede na záznamy v `dead-emails.yaml` a cokoli, co jste upravili, nechá být.

**Příznaky výběru.** `--region` a `--category` lze opakovat nebo zadat s čárkami u `send`, `draft`, `mark-sent`, `list-brokers` a `audit-brokers` (hodnoty se uvnitř jednoho příznaku spojují OR, mezi příznaky AND); `send` přijímá také `--broker` a `--exclude`. `--status eligible` (výchozí) znamená nikdy neodeslaný, neúspěšný nebo s posledním úspěchem před alespoň 25 dny.

**Automatizace.** `auto --once` spustí jeden cyklus; bez něj `auto` běží ve smyčce každých `--every` (minimum 1 h) v popředí a odmítne se spustit, dokud je nainstalována úloha OS. `schedule install` zapíše agenta launchd (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, výstup v `auto.log` vedle konfigurace) nebo uživatelský časovač systemd (`delistd-auto.timer`, výstup v žurnálu), který spouští `auto --once --config <abs path>` ve 00:07, 06:07, 12:07 a 18:07; zmeškané termíny se spustí po probuzení. Je to každých 6 hodin, ne denně, protože `daily_send_limit` je klouzavé 24hodinové okno: spuštění přesně o 24 hodin později by zjistilo, že limit je stále vyčerpán. Všechny režimy sdílejí `auto.lock` v adresáři konfigurace, takže se cykly nikdy nepřekrývají, a poslední výsledek zapisují do `auto-state.json` (zobrazí ho `schedule status`).

Karta Settings → Automation ve webovém rozhraní dělá totéž bez terminálu: nainstaluje nebo odebere úlohu OS, zapne plánovač v aplikaci (`schedule.enabled`: dokud je `serve` otevřený, spouští `auto --once` jako podřízený proces každých 6 hodin) nebo spustí cyklus hned. Pokrývá každý profil. „Send all“ se odmítne spustit, dokud cyklus drží zámek, a úloha pozastavená denním limitem a obnovená při spuštění přeskočí zprostředkovatele, kterým se od pozastavení odeslalo.

**Ekvivalenty ve webovém rozhraní.** `export` je History → Export evidence; `complaint` je History → Complaint letters (soubor .zip, stejná pravidla jazyka); `mark-bounced` je odkaz „bounced?“ vedle stavu Sent na Brokers; `update-brokers` je Settings → Broker List (znovu také načte seznam běžícího serveru); `add-broker` je Brokers → + Add broker. Údržba sdíleného seznamu (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) a automatizace prohlížeče (`fill`, `confirm`) zůstávají jen v CLI. Úplné mapování: [ui-cli-parity.md](ui-cli-parity.md).

## Konfigurace {#configuration}

`delistd mcp` sdílí konfiguraci webového rozhraní, seznam zprostředkovatelů, profily a historii; dávky se spustí až po vašem schválení ([mcp.md](mcp.md)). Je experimentální a mimo záruky stability ([stability.md](stability.md)).

Uživatelská konfigurace je uložena v `~/.delistd/config.yaml` (úplné schéma viz `config.example.yaml`). Hlavní sekce:

- `profiles`: jeden záznam na osobu: `id` (stabilní, ukládá se do historie, `default` pro ten, který vytvoří `delistd init`) + jméno/adresa/e-mail + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` pro zachycení záznamů indexovaných pod starými identitami (upravitelné v `delistd init` / `delistd profile edit` a ve webovém formuláři profilu, po jednom na řádek). Každý záznam může nastavit vlastní `mail.email`/`mail.inbox`, aby odesílal/sledoval přes vyhrazený účet místo sdílených bloků níže; viz [multi-profile.md](multi-profile.md). `passphrase_protected` (nejvyšší úroveň) nastavuje `delistd passphrase set` a označuje hesla k poště jako chráněná přístupovou frází. `country` je kód ISO 3166-1 alpha-2 (`init` a webový formulář přijmou název a uloží kód). Konfigurace 1.x (blok `profile:` na nejvyšší úrovni, volný text země, `email.provider`) se při prvním načtení migruje a originál se uloží s vymazanými hesly
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS je ve výchozím stavu zapnuto: port 465 = implicitní TLS, jakýkoli jiný port = povinné STARTTLS; `use_tls: false` se přijímá jen bez uživatelského jména (místní relay). Hostitelé loopback (Proton Mail Bridge) přeskakují ověření certifikátu. `provider:` je volitelný (přijímá se jen `smtp`). Předvolby nastavení jsou v `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, nebo `custom` pro použití vlastního textu `custom_template`: šablona Go s vestavěnými poli, volitelný první řádek `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (cesta k vlastnímu seznamu), `regions`, `excluded_brokers`, `excluded_categories` (přeskočí každého zprostředkovatele v kategorii, např. `requires-id`), `send_mode` (`manual` = Delistd nikdy neodesílá; vykreslete pomocí `draft` / `send --manual`, zaznamenejte pomocí `mark-sent`; blok `email:` není potřeba)
- `email.smtp` / `inbox` také přijímají `auth: oauth2` a `client_id` pro Outlook.com, zapisované příkazem `delistd oauth login` (obnovovací token je uložen, šifrovaný, v `password`). Viz [outlook.md](outlook.md)
- `inbox`: nastavení IMAP (`provider` = id předvolby, která vyplní `server`/`port`, nebo je nastavte přímo; 993 = TLS, jiné porty = STARTTLS) pro `monitor`/`pipeline`/prohledání schránky ve webovém rozhraní. Ve výchozím stavu sdílená mezi všemi profily, které nenastaví vlastní přepsání `mail.inbox` (viz [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` prohledá každou odlišnou schránku v jednom běhu, prohledání/opětovné prohledání ve webovém rozhraní jen schránku aktivního profilu
- `pipeline`: nastavení automatizace prohlížeče pro `fill`
- `schedule`: `enabled: true` způsobí, že běžící `delistd serve` spouští automatický cyklus každých 6 hodin (záložní varianta v aplikaci, když úloha OS z `schedule install` není nastavena; ignoruje se, dokud je). Nastavuje se také z karty Settings → Automation ve webovém rozhraní
