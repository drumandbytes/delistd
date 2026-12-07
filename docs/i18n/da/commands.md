<!-- description: Alle Delistd-kommandoer, flag og config.yaml-nøgler: afsendelse af anmodninger om sletning, overvågning af din indbakke og kørsel af den lokale weblinjeflade. -->

# Kommandoer og konfiguration

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Kommandoer

Hver kommando undtagen `profile`, `add-broker` og `list-brokers` accepterer et globalt `--profile <id>`; udelad det, hvis du har én profil, og det er påkrævet, når der er flere ([multi-profile.md](multi-profile.md)). `--config <path>` og `--brokers <path>` er også globale.

| Kommando | Hvad den gør |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Weblinjefladen (det, et dobbeltklik på programfilen kører). `--listen` og `--allowed-hosts` er til containere og lokale netværk ([docker.md](docker.md)) |
| `init` | Interaktiv opsætning af konfigurationen |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Send anmodninger om sletning; `--manual` går listen igennem, så du selv sender hver enkelt |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Gengiv e-mails, til stdout eller én `.eml` pr. mægler |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Registrér en anmodning, der er sendt i hånden |
| `monitor [--days 7] [--watch] [--reclassify]` | Scan indbakken for svar; `--reclassify` kører klassificeringen igen over alle gemte svar |
| `status [--limit 50]` / `pipeline` | Historik og statistik; hvilke mæglere der kræver opfølgning |
| `confirm` / `fill` | Klik på bekræftelseslinks fra mæglernes e-mails; udfyld fravalgsformularer med en browser. `DELISTD_CHROME_URL=http://host:9222` tilslutter en eksisterende Chrome ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Bevisrapport til en klage til en DPA eller noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Udarbejd én GDPR art. 77-klage pr. dataansvarlig, der har overskredet fristen (eller dem, du angiver), på myndighedens sprog (24 sprog; `--lang en` gennemtvinger engelsk). Tekstfiler, tilstand 0600; kun GDPR/UK GDPR-myndigheder |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Mæglerlisten, uden mæglere, der kun håndterer andre lande end din profils |
| `add-broker` | Tilføj en mægler af din egen |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Ret registreringen, når en e-mail blev returneret; find og ryd returnerede adresser |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Kontrol af MX og webstedets levedygtighed; `--fix` rydder døde e-maildomæner |
| `validate-brokers [file]` | Strukturel kontrol (id'er, navne, regioner, e-mails, URL'er; afslutter med en fejlkode ved et problem); uden argument kontrolleres begge indbyggede lister |
| `update-brokers [--check]` | Hent den seneste liste (betinget; skriver `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Uovervåget cyklus: send det, der er forfaldent, for hver profil, og scan derefter indbakker |
| `schedule install\|remove\|status` | Få launchd eller systemd til at køre `auto --once` hver 6. time |
| `passphrase set\|clear` | Ekstra lås på gemte mailadgangskoder ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Navngivne profiler |
| `oauth login [--client-id ID] [--email ADDRESS]` | Log ind på Outlook.com med en enhedskode og gem det som afsender- og indbakkekonto ([outlook.md](outlook.md)); kræver en eksisterende konfiguration. Bruger Delistds fælles Microsoft-app, medmindre `--client-id`, et `client_id` i konfigurationen eller `DELISTD_OAUTH_CLIENT_ID` siger andet |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Lokal MCP-server over stdio (eksperimentel); godkend eller list agentens portioner ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Vedligeholder: skriv de data, webstedet bygger sine vejledningssider ud fra |

**Mæglerlisten.** Den er indlejret i programfilen. For `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` og `serve` er rækkefølgen: `--brokers <path>`, derefter `options.broker_file`, derefter `options.broker_list: verified` (den mindre, registerbaserede liste, `data/brokers-verified.yaml`), derefter `~/.delistd/brokers.yaml` (fra `update-brokers`), derefter den indlejrede fulde liste. `send --list full|verified` tilsidesætter `options.broker_list` for én kørsel. Andre kommandoer (`audit-brokers`, `guides`, `list-brokers`) bruger altid den fulde liste. `add-broker` og `cleanup-bounces` redigerer `./data/brokers.yaml` i et kildekode-checkout (eller `--brokers`-filen); en installeret kopi skriver dine egne poster til `~/.delistd/brokers.local.yaml`, flettet oven på den liste, der er i brug (samme id: din vinder), og aldrig rørt af `update-brokers`. En installeret `cleanup-bounces --remove` (og weblinjefladens Clear) registrerer kun den returnerede adresse i `~/.delistd/dead-emails.yaml`: enhver mægler, hvis nuværende e-mail står på den, indlæses med e-mailen ryddet og en dateret note, og resten af posten følger fortsat listeopdateringer; hvis en senere liste giver mægleren en ny adresse, bruges den nye. Ældre versioner kopierede hele den ryddede post til `brokers.local.yaml`; når listen indlæses, omdannes sådanne urørte kopier til poster i `dead-emails.yaml`, og alt, du har redigeret, lades i fred.

**Udvælgelsesflag.** `--region` og `--category` kan gentages eller tage kommaer på `send`, `draft`, `mark-sent`, `list-brokers` og `audit-brokers` (værdier er ELLER inden for ét flag og OG på tværs af flag); `send` tager også `--broker` og `--exclude`. `--status eligible` (standard) betyder aldrig sendt, mislykket eller sidste vellykkede afsendelse mindst 25 dage siden.

**Automatisering.** `auto --once` kører én cyklus; uden det kører `auto` i løkke hver `--every` (minimum 1 t) i forgrunden og nægter at starte, mens OS-jobbet er installeret. `schedule install` skriver en launchd-agent (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, output i `auto.log` ved siden af konfigurationen) eller en systemd-brugertimer (`delistd-auto.timer`, output i journalen), der kører `auto --once --config <abs path>` kl. 00:07, 06:07, 12:07 og 18:07; ubrugte tider køres, når computeren vågner. Det er hver 6. time og ikke dagligt, fordi `daily_send_limit` er et rullende vindue på 24 timer: en kørsel præcis 24 timer senere ville finde grænsen stadig opbrugt. Alle tilstande deler `auto.lock` i konfigurationsmappen, så cyklusser aldrig overlapper, og skriver det seneste resultat til `auto-state.json` (vist af `schedule status`).

Weblinjefladens kort Settings → Automation gør det samme uden en terminal: installer eller fjern OS-jobbet, slå den indbyggede planlægger til (`schedule.enabled`: mens `serve` er åben, kører den `auto --once` som en underproces hver 6. time), eller kør en cyklus nu. Den dækker alle profiler. "Send all" nægter, mens en cyklus holder låsen, og et job, der er sat på pause af den daglige grænse og genoptaget ved opstart, springer mæglere over, som er sendt til, siden det blev sat på pause.

**Tilsvarende i weblinjefladen.** `export` er History → Export evidence; `complaint` er History → Complaint letters (en .zip, samme sprogregler); `mark-bounced` er linket "bounced?" ved siden af en Sent-status på Brokers; `update-brokers` er Settings → Broker List (den genindlæser også den kørende servers liste); `add-broker` er Brokers → + Add broker. Vedligeholdelse af den delte liste (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) og browserautomatisering (`fill`, `confirm`) forbliver kun i CLI. Den fulde oversigt: [ui-cli-parity.md](ui-cli-parity.md).

## Konfiguration

`delistd mcp` deler weblinjefladens konfiguration, mæglerliste, profiler og historik; portioner starter først, når du har godkendt dem ([mcp.md](mcp.md)). Den er eksperimentel og uden for stabilitetskontrakten ([stability.md](stability.md)).

Brugerkonfigurationen gemmes i `~/.delistd/config.yaml` (se `config.example.yaml` for det fulde skema). Vigtige sektioner:

- `profiles`: én post pr. person: `id` (stabilt, gemt i historikken, `default` for den, `delistd init` opretter) + navn/adresse/e-mail + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` til at fange poster, der er indekseret under gamle identiteter (kan redigeres i `delistd init` / `delistd profile edit` og i weblinjefladens profilformular, én pr. linje). Hver post kan angive sin egen `mail.email`/`mail.inbox` for at sende/overvåge gennem en dedikeret konto i stedet for de fælles blokke nedenfor; se [multi-profile.md](multi-profile.md). `passphrase_protected` (øverste niveau) sættes af `delistd passphrase set` og markerer mailadgangskoder som beskyttet af en adgangssætning. `country` er en ISO 3166-1 alpha-2-kode (`init` og webformularen accepterer et navn og gemmer koden). En 1.x-konfiguration (`profile:`-blok på øverste niveau, landenavn som fri tekst, `email.provider`) migreres ved første indlæsning, og originalen gemmes med blankede adgangskoder
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS er slået til som standard: port 465 = implicit TLS, enhver anden port = obligatorisk STARTTLS; `use_tls: false` accepteres kun uden et brugernavn (et lokalt relay). Loopback-værter (Proton Mail Bridge) springer certifikatverifikation over. `provider:` er valgfri (kun `smtp` accepteres). Opsætningsforvalg findes i `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, eller `custom` for at bruge din egen `custom_template`-tekst: Go-skabelon med de indbyggede felter, valgfri første linje `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (sti til din egen liste), `regions`, `excluded_brokers`, `excluded_categories` (spring alle mæglere i en kategori over, f.eks. `requires-id`), `send_mode` (`manual` = Delistd sender aldrig; gengiv med `draft` / `send --manual`, registrér med `mark-sent`; ingen `email:`-blok nødvendig)
- `email.smtp` / `inbox` tager også `auth: oauth2` og `client_id` for Outlook.com, skrevet af `delistd oauth login` (refresh-tokenet gemmes krypteret i `password`). Se [outlook.md](outlook.md)
- `inbox`: IMAP-indstillinger (`provider` = et forvalgs-id, der udfylder `server`/`port`, eller angiv dem direkte; 993 = TLS, andre porte = STARTTLS), til `monitor`/`pipeline`/weblinjefladens indbakkescan. Delt som standard på tværs af alle profiler, der ikke har deres egen `mail.inbox`-tilsidesættelse (se [multi-profile.md](multi-profile.md#delt-indbakke)); `monitor` scanner hver særskilt indbakke i én kørsel, weblinjefladens scan/rescan kun den aktive profils egen
- `pipeline`: indstillinger for browserautomatisering til `fill`
- `schedule`: `enabled: true` får en kørende `delistd serve` til at køre en automatisk cyklus hver 6. time (den indbyggede reserve, når OS-jobbet fra `schedule install` ikke er sat op; ignoreres, mens det er). Kan også sættes fra weblinjefladens kort Settings → Automation
