<!-- description: Hver Delistd-kommando, hvert flagg og hver config.yaml-nøkkel: sende forespørsler om sletting, overvåke innboksen og kjøre det lokale webgrensesnittet. -->

# Kommandoer og konfigurasjon

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Kommandoer

Alle kommandoer unntatt `profile`, `add-broker` og `list-brokers` godtar et globalt `--profile <id>`; utelat det med én profil, og det er påkrevd så snart det finnes flere ([multi-profile.md](multi-profile.md)). `--config <path>` og `--brokers <path>` er også globale.

| Command | What it does |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Webgrensesnittet (det dobbeltklikk på programfilen kjører). `--listen` og `--allowed-hosts` er for containere og lokalnett ([docker.md](docker.md)) |
| `init` | Interaktivt oppsett av konfigurasjonen |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Send forespørsler om sletting; `--manual` går gjennom listen slik at du sender hver enkelt selv |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Lag e-postene, til stdout eller én `.eml` per megler |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Registrer en forespørsel som er sendt for hånd |
| `monitor [--days 7] [--watch] [--reclassify]` | Skann innboksen etter svar; `--reclassify` kjører klassifisereren på nytt over alle lagrede svar |
| `status [--limit 50]` / `pipeline` | Historikk og statistikk; hvilke meglere som trenger oppfølging |
| `confirm` / `fill` | Klikk på bekreftelseslenker fra e-poster fra meglere; fyll ut skjemaer for reservasjon med en nettleser. `DELISTD_CHROME_URL=http://host:9222` kobler til en eksisterende Chrome ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Bevisrapport til en klage til en personvernmyndighet (DPA) eller noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Lag ett utkast til klage etter GDPR art. 77 per behandlingsansvarlig som er forbi fristen (eller de som er nevnt), på myndighetens språk (24 språk; `--lang en` tvinger engelsk). Tekstfiler, modus 0600; bare myndigheter under GDPR/UK GDPR |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Meglerlisten, uten meglere som bare behandler andre land enn profilens |
| `add-broker` | Legg til en megler du selv kjenner til |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Rett opp registreringen når en e-post ble avvist; finn og fjern avviste adresser |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Kontroll av MX og nettsted; `--fix` fjerner døde e-postdomener |
| `validate-brokers [file]` | Strukturell kontroll (ID-er, navn, regioner, e-postadresser, URL-er; avslutningskode forskjellig fra null ved problem); uten argument kontrolleres begge innebygde lister |
| `update-brokers [--check]` | Hent den nyeste listen (betinget; skriver `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Uovervåket syklus: send det som skal sendes for hver profil, og skann deretter innboksene |
| `schedule install\|remove\|status` | La launchd eller systemd kjøre `auto --once` hver sjette time |
| `passphrase set\|clear` | Ekstra sperre på lagrede e-postpassord ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Navngitte profiler |
| `oauth login [--client-id ID] [--email ADDRESS]` | Logg inn på Outlook.com med en enhetskode og lagre den som konto for sending og innboks ([outlook.md](outlook.md)); krever en eksisterende konfigurasjon. Bruker Delistds delte Microsoft-app med mindre `--client-id`, en `client_id` i konfigurasjonen eller `DELISTD_OAUTH_CLIENT_ID` sier noe annet |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Lokal MCP-server over stdio (eksperimentell); godkjenn eller list agentbatcher ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Vedlikeholder: skriv dataene nettstedet bygger veiledningssidene sine fra |

**Meglerliste.** Den er innebygd i programfilen. For `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` og `serve` er rekkefølgen: `--brokers <path>`, deretter `options.broker_file`, deretter `options.broker_list: verified` (den mindre listen hentet fra registre, `data/brokers-verified.yaml`), deretter `~/.delistd/brokers.yaml` (fra `update-brokers`), og til slutt den innebygde fullstendige listen. `send --list full|verified` overstyrer `options.broker_list` for én kjøring. Andre kommandoer (`audit-brokers`, `guides`, `list-brokers`) bruker alltid den fullstendige listen. `add-broker` og `cleanup-bounces` redigerer `./data/brokers.yaml` i en kildekode-utsjekk (eller `--brokers`-filen); en installert kopi skriver dine egne oppføringer til `~/.delistd/brokers.local.yaml`, som flettes over den listen som er i bruk (samme id: din vinner) og aldri røres av `update-brokers`. En installert `cleanup-bounces --remove` (og Clear i webgrensesnittet) registrerer bare den avviste adressen, i `~/.delistd/dead-emails.yaml`: enhver megler hvis gjeldende e-postadresse står der, lastes med e-postadressen tømt og et datert notat, og resten av oppføringen følger fortsatt listeoppdateringene; hvis en senere liste gir den megleren en ny adresse, brukes den nye. Eldre versjoner kopierte hele den tømte oppføringen til `brokers.local.yaml`; når listen lastes, gjør den slike uberørte kopier om til oppføringer i `dead-emails.yaml` og lar alt du har redigert være i fred.

**Utvalgsflagg.** `--region` og `--category` kan gjentas eller ta kommaseparerte verdier på `send`, `draft`, `mark-sent`, `list-brokers` og `audit-brokers` (verdier gir ELLER innenfor ett flagg, OG mellom flagg); `send` tar også `--broker` og `--exclude`. `--status eligible` (standard) betyr aldri sendt, mislyktes, eller siste vellykkede sending for minst 25 dager siden.

**Automatisering.** `auto --once` kjører én syklus; uten det går `auto` i løkke hver `--every` (minimum 1 t) i forgrunnen og nekter å starte mens OS-jobben er installert. `schedule install` skriver en launchd-agent (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, utdata i `auto.log` ved siden av konfigurasjonen) eller en systemd-brukertimer (`delistd-auto.timer`, utdata i journalen) som kjører `auto --once --config <abs path>` kl. 00:07, 06:07, 12:07 og 18:07; tidspunkter som er gått glipp av, kjøres ved oppvåkning. Det er hver sjette time, ikke daglig, fordi `daily_send_limit` er et glidende 24-timersvindu: en kjøring nøyaktig 24 timer senere ville funnet grensen fortsatt oppbrukt. Alle moduser deler `auto.lock` i konfigurasjonsmappen, slik at sykluser aldri overlapper, og skriver det siste resultatet til `auto-state.json` (vist av `schedule status`).

Kortet Settings → Automation i webgrensesnittet gjør det samme uten terminal: installer eller fjern OS-jobben, slå på tidsplanleggeren i appen (`schedule.enabled`: mens `serve` er åpen, kjører den `auto --once` som en underprosess hver sjette time), eller kjør en syklus nå. Det dekker alle profiler. «Send all» nekter mens en syklus holder låsen, og en jobb som er satt på pause av dagsgrensen og gjenopptatt ved oppstart, hopper over meglere som er sendt siden den ble satt på pause.

**Tilsvarende i webgrensesnittet.** `export` er History → Export evidence; `complaint` er History → Complaint letters (en .zip, samme språkregler); `mark-bounced` er lenken «bounced?» ved siden av en Sent-status på Brokers; `update-brokers` er Settings → Broker List (den laster også inn listen til den kjørende serveren på nytt); `add-broker` er Brokers → + Add broker. Vedlikehold av den delte listen (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) og nettleserautomatisering (`fill`, `confirm`) forblir bare i CLI. Den fullstendige oversikten: [ui-cli-parity.md](ui-cli-parity.md).

## Konfigurasjon

`delistd mcp` deler webgrensesnittets konfigurasjon, meglerliste, profiler og historikk; batcher starter først etter at du har godkjent dem ([mcp.md](mcp.md)). Den er eksperimentell og utenfor stabilitetskontrakten ([stability.md](stability.md)).

Brukerkonfigurasjonen lagres i `~/.delistd/config.yaml` (se `config.example.yaml` for det fullstendige skjemaet). Viktige seksjoner:

- `profiles`: én oppføring per person: `id` (stabil, lagres i historikken, `default` for den `delistd init` oppretter) + navn/adresse/e-post + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` for å fange opp oppføringer som er indeksert under gamle identiteter (kan redigeres i `delistd init` / `delistd profile edit` og i profilskjemaet i weben, én per linje). Hver oppføring kan sette sin egen `mail.email`/`mail.inbox` for å sende/overvåke gjennom en egen konto i stedet for de delte blokkene nedenfor; se [multi-profile.md](multi-profile.md). `passphrase_protected` (toppnivå) settes av `delistd passphrase set` og markerer e-postpassord som beskyttet med passfrase. `country` er en ISO 3166-1 alpha-2-kode (`init` og webskjemaet godtar et navn og lagrer koden). En 1.x-konfigurasjon (`profile:`-blokk på toppnivå, fritekst-land, `email.provider`) migreres ved første lasting, og originalen lagres med passordene tømt
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS er på som standard: port 465 = implisitt TLS, alle andre porter = obligatorisk STARTTLS; `use_tls: false` godtas bare uten brukernavn (et lokalt relé). Loopback-verter (Proton Mail Bridge) hopper over sertifikatverifisering. `provider:` er valgfri (bare `smtp` godtas). Forhåndsinnstillinger for oppsettet ligger i `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, eller `custom` for å bruke din egen `custom_template`-tekst: Go-mal med de innebygde feltene, valgfri første linje `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (sti til din egen liste), `regions`, `excluded_brokers`, `excluded_categories` (hopp over alle meglere i en kategori, f.eks. `requires-id`), `send_mode` (`manual` = Delistd sender aldri; lag med `draft` / `send --manual`, registrer med `mark-sent`; ingen `email:`-blokk trengs)
- `email.smtp` / `inbox` tar også `auth: oauth2` og `client_id` for Outlook.com, skrevet av `delistd oauth login` (oppdateringstokenet beholdes, kryptert, i `password`). Se [outlook.md](outlook.md)
- `inbox`: IMAP-innstillinger (`provider` = en forhåndsinnstillings-id som fyller ut `server`/`port`, eller sett dem direkte; 993 = TLS, andre porter = STARTTLS), for `monitor`/`pipeline`/innboksskanningen i webgrensesnittet. Delt som standard mellom alle profiler som ikke setter sin egen `mail.inbox`-overstyring (se [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` skanner hver enkelt innboks i én kjøring, mens skanning/ny skanning i webgrensesnittet bare skanner den aktive profilens egen
- `pipeline`: innstillinger for nettleserautomatisering for `fill`
- `schedule`: `enabled: true` får en kjørende `delistd serve` til å kjøre en automatisert syklus hver sjette time (reserveløsningen i appen når OS-jobben fra `schedule install` ikke er satt opp; ignoreres mens den er det). Kan også settes fra kortet Settings → Automation i webgrensesnittet
