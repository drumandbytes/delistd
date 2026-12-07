<!-- description: Každý príkaz, prepínač a kľúč v config.yaml pre Delistd: odosielanie žiadostí o odstránenie, sledovanie schránky a spustenie lokálneho webového rozhrania. -->

# Príkazy a konfigurácia

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Príkazy

Každý príkaz okrem `profile`, `add-broker` a `list-brokers` akceptuje globálny prepínač `--profile <id>`; pri jednom profile ho vynechajte, pri viacerých je povinný ([multi-profile.md](multi-profile.md)). Globálne sú aj `--config <path>` a `--brokers <path>`.

| Príkaz | Čo robí |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Webové rozhranie (to, čo spustí dvojklik na binárny súbor). `--listen` a `--allowed-hosts` sú pre kontajnery a siete LAN ([docker.md](docker.md)) |
| `init` | Interaktívne nastavenie konfigurácie |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Odosiela žiadosti o odstránenie; `--manual` prejde zoznam, aby ste každú odoslali sami |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Vykreslí e-maily na štandardný výstup alebo ako jeden `.eml` na sprostredkovateľa |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Zaznamená ručne odoslanú žiadosť |
| `monitor [--days 7] [--watch] [--reclassify]` | Prehľadá schránku kvôli odpovediam; `--reclassify` znova spustí klasifikátor nad každou uloženou odpoveďou |
| `status [--limit 50]` / `pipeline` | História a štatistiky; ktorí sprostredkovatelia vyžadujú nadväzujúci krok |
| `confirm` / `fill` | Klikne na potvrdzovacie odkazy z e-mailov sprostredkovateľov; vyplní formuláre na odhlásenie pomocou prehliadača. `DELISTD_CHROME_URL=http://host:9222` sa pripojí k existujúcemu Chrome ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Správa s dôkazmi pre sťažnosť na úrad na ochranu údajov alebo noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Pripraví jednu sťažnosť podľa čl. 77 GDPR na prevádzkovateľa po lehote (alebo na uvedených), v jazyku úradu (24 jazykov; `--lang en` vynúti angličtinu). Textové súbory, režim 0600; len pre úrady podľa GDPR/UK GDPR |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Zoznam sprostredkovateľov bez tých, ktorí vybavujú len iné krajiny než krajinu vášho profilu |
| `add-broker` | Pridá vášho vlastného sprostredkovateľa |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Opraví záznam, keď sa e-mail vrátil; nájde a vymaže adresy, na ktoré e-maily nedorazili |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Kontrola MX a dostupnosti webu; `--fix` vymaže mŕtve e-mailové domény |
| `validate-brokers [file]` | Štrukturálna kontrola (id, názvy, regióny, e-maily, URL; pri probléme nenulový návratový kód); bez argumentu skontroluje oba vstavané zoznamy |
| `update-brokers [--check]` | Stiahne najnovší zoznam (podmienečne; zapíše `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Cyklus bez dozoru: odošle, čo je na rade, pre každý profil a potom prehľadá schránky |
| `schedule install\|remove\|status` | Nechá launchd alebo systemd spúšťať `auto --once` každých 6 hodín |
| `passphrase set\|clear` | Dodatočná ochrana uložených hesiel k pošte ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Pomenované profily |
| `oauth login [--client-id ID] [--email ADDRESS]` | Prihlási sa do Outlook.com pomocou kódu zariadenia a uloží to ako odosielací a prijímací účet ([outlook.md](outlook.md)); vyžaduje existujúcu konfiguráciu. Používa zdieľanú aplikáciu Microsoft od Delistd, pokiaľ `--client-id`, `client_id` v konfigurácii alebo `DELISTD_OAUTH_CLIENT_ID` nehovorí inak |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Lokálny server MCP cez stdio (experimentálny); schváli alebo vypíše dávky agenta ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Pre správcu: zapíše dáta, z ktorých web zostavuje stránky návodov |

**Zoznam sprostredkovateľov.** Je zabudovaný v binárnom súbore. Pre `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` a `serve` platí poradie: `--brokers <path>`, potom `options.broker_file`, potom `options.broker_list: verified` (menší zoznam z registrov, `data/brokers-verified.yaml`), potom `~/.delistd/brokers.yaml` (z `update-brokers`), potom zabudovaný úplný zoznam. `send --list full|verified` na jedno spustenie prepíše `options.broker_list`. Ostatné príkazy (`audit-brokers`, `guides`, `list-brokers`) vždy používajú úplný zoznam. `add-broker` a `cleanup-bounces` upravujú `./data/brokers.yaml` v zdrojovom checkoute (alebo súbor z `--brokers`); nainštalovaná kópia zapisuje vaše vlastné záznamy do `~/.delistd/brokers.local.yaml`, zlúčeného nad ktorýmkoľvek používaným zoznamom (rovnaké id: vyhráva váš) a `update-brokers` sa ho nikdy nedotkne. Nainštalovaný `cleanup-bounces --remove` (a tlačidlo Clear vo webovom rozhraní) zaznamená len adresu, na ktorú e-mail nedorazil, do `~/.delistd/dead-emails.yaml`: každý sprostredkovateľ, ktorého aktuálny e-mail je v ňom, sa načíta s vymazaným e-mailom a poznámkou s dátumom, a zvyšok záznamu naďalej sleduje aktualizácie zoznamu; ak neskorší zoznam dá tomuto sprostredkovateľovi novú adresu, použije sa nová. Staršie verzie kopírovali celý vymazaný záznam do `brokers.local.yaml`; načítanie zoznamu zmení takéto nedotknuté kópie na záznamy v `dead-emails.yaml` a všetko, čo ste upravili, nechá na pokoji.

**Prepínače výberu.** `--region` a `--category` sa dajú opakovať alebo prijímajú čiarky pri `send`, `draft`, `mark-sent`, `list-brokers` a `audit-brokers` (hodnoty v rámci jedného prepínača sa spájajú cez ALEBO, medzi prepínačmi cez A); `send` prijíma aj `--broker` a `--exclude`. `--status eligible` (predvolené) znamená nikdy neodoslané, zlyhané, alebo posledný úspech aspoň pred 25 dňami.

**Automatizácia.** `auto --once` spustí jeden cyklus; bez neho `auto` slučkuje každých `--every` (minimum 1 h) v popredí a odmietne sa spustiť, kým je nainštalovaná úloha operačného systému. `schedule install` zapíše agenta launchd (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, výstup v `auto.log` vedľa konfigurácie) alebo používateľský časovač systemd (`delistd-auto.timer`, výstup v žurnáli), ktorý spúšťa `auto --once --config <abs path>` o 00:07, 06:07, 12:07 a 18:07; zmeškané termíny sa spustia po prebudení. Je to každých 6 hodín, nie denne, pretože `daily_send_limit` je kĺzavé 24-hodinové okno: spustenie presne o 24 hodín neskôr by zistilo, že limit je stále vyčerpaný. Všetky režimy zdieľajú `auto.lock` v priečinku konfigurácie, takže sa cykly nikdy neprekrývajú, a posledný výsledok zapisujú do `auto-state.json` (zobrazuje ho `schedule status`).

Karta Settings → Automation vo webovom rozhraní robí to isté bez terminálu: nainštaluje alebo odstráni úlohu operačného systému, zapne plánovač v aplikácii (`schedule.enabled`: kým je `serve` otvorený, spúšťa `auto --once` ako podriadený proces každých 6 hodín) alebo hneď spustí cyklus. Pokrýva každý profil. „Send all“ odmietne bežať, kým cyklus drží zámok, a úloha pozastavená dennou hranicou a obnovená pri štarte preskočí sprostredkovateľov, ktorým sa odoslalo od jej pozastavenia.

**Ekvivalenty vo webovom rozhraní.** `export` je History → Export evidence; `complaint` je History → Complaint letters (súbor .zip, rovnaké jazykové pravidlá); `mark-bounced` je odkaz „bounced?“ vedľa stavu Sent na stránke Brokers; `update-brokers` je Settings → Broker List (znovu načíta aj zoznam bežiaceho servera); `add-broker` je Brokers → + Add broker. Údržba spoločného zoznamu (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) a automatizácia prehliadača (`fill`, `confirm`) zostávajú len v CLI. Úplné priradenie: [ui-cli-parity.md](ui-cli-parity.md).

## Konfigurácia

`delistd mcp` zdieľa konfiguráciu, zoznam sprostredkovateľov, profily a históriu webového rozhrania; dávky sa spustia až po vašom schválení ([mcp.md](mcp.md)). Je experimentálny a mimo záruk stability ([stability.md](stability.md)).

Konfigurácia používateľa je uložená v `~/.delistd/config.yaml` (úplnú schému nájdete v `config.example.yaml`). Hlavné sekcie:

- `profiles`: jeden záznam na osobu: `id` (stabilné, ukladá sa do histórie, `default` pre ten, ktorý vytvorí `delistd init`) + meno/adresa/e-mail + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` na zachytenie záznamov indexovaných pod starými identitami (upraviteľné v `delistd init` / `delistd profile edit` a vo webovom formulári profilu, jedno na riadok). Každý záznam si môže nastaviť vlastné `mail.email`/`mail.inbox`, aby odosielal/sledoval cez vyhradený účet namiesto spoločných blokov nižšie; pozri [multi-profile.md](multi-profile.md). `passphrase_protected` (najvyššia úroveň) nastavuje `delistd passphrase set` a označuje, že heslá k pošte sú chránené prístupovou frázou. `country` je kód ISO 3166-1 alpha-2 (`init` a webový formulár prijmú názov a uložia kód). Konfigurácia 1.x (blok `profile:` na najvyššej úrovni, krajina ako voľný text, `email.provider`) sa pri prvom načítaní migruje a pôvodná sa uloží s vymazanými heslami
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS je predvolene zapnuté: port 465 = implicitné TLS, každý iný port = povinné STARTTLS; `use_tls: false` sa akceptuje iba bez `username` (lokálne relé). Hostitelia loopback (Proton Mail Bridge) preskakujú overenie certifikátu. `provider:` je voliteľné (akceptuje sa len `smtp`). Predvoľby nastavenia sú v `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, alebo `custom` na použitie vlastného textu `custom_template`: šablóna Go so zabudovanými poľami, voliteľný prvý riadok `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (cesta k vášmu vlastnému zoznamu), `regions`, `excluded_brokers`, `excluded_categories` (vynechá každého sprostredkovateľa v kategórii, napr. `requires-id`), `send_mode` (`manual` = Delistd nikdy neodosiela; vykresľujte pomocou `draft` / `send --manual`, zaznamenávajte pomocou `mark-sent`; blok `email:` netreba)
- `email.smtp` / `inbox` prijímajú aj `auth: oauth2` a `client_id` pre Outlook.com, ktoré zapíše `delistd oauth login` (refresh token sa uchováva, šifrovaný, v `password`). Pozri [outlook.md](outlook.md)
- `inbox`: nastavenia IMAP (`provider` = id predvoľby, ktoré vyplní `server`/`port`, alebo ich nastavte priamo; 993 = TLS, ostatné porty = STARTTLS), pre `monitor`/`pipeline`/prehľadanie schránky vo webovom rozhraní. Predvolene zdieľané medzi všetkými profilmi, ktoré nenastavujú vlastné prepísanie `mail.inbox` (pozri [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` prehľadá každú samostatnú schránku v jednom behu, prehľadanie/opätovné prehľadanie vo webovom rozhraní iba schránku aktívneho profilu
- `pipeline`: nastavenia automatizácie prehliadača pre `fill`
- `schedule`: `enabled: true` spôsobí, že bežiaci `delistd serve` spustí automatizovaný cyklus každých 6 hodín (záložná možnosť v aplikácii, keď nie je nastavená úloha OS z `schedule install`; kým je, ignoruje sa). Nastaviť sa dá aj na karte Settings → Automation vo webovom rozhraní
