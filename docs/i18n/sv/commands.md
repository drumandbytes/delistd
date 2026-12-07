<!-- description: Varje Delistd-kommando, flagga och config.yaml-nyckel: att skicka raderingsbegäranden, övervaka inkorgen och köra det lokala webbgränssnittet. -->

# Kommandon och konfiguration

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Kommandon

Varje kommando utom `profile`, `add-broker` och `list-brokers` accepterar en global `--profile <id>`; utelämna den med en enda profil, och den krävs så snart det finns flera ([multi-profile.md](multi-profile.md)). `--config <path>` och `--brokers <path>` är också globala.

| Command | Vad det gör |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Webbgränssnittet (det som körs när du dubbelklickar på binärfilen). `--listen` och `--allowed-hosts` är till för containrar och lokala nätverk ([docker.md](docker.md)) |
| `init` | Interaktiv konfigurationsinstallation |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Skicka raderingsbegäranden; `--manual` går igenom listan så att du skickar varje själv |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Rendera mejlen, till stdout eller en `.eml` per broker |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Registrera en begäran som skickats för hand |
| `monitor [--days 7] [--watch] [--reclassify]` | Skanna inkorgen efter svar; `--reclassify` kör klassificeraren på nytt över varje sparat svar |
| `status [--limit 50]` / `pipeline` | Historik och statistik; vilka brokers som behöver uppföljning |
| `confirm` / `fill` | Klicka på bekräftelselänkar från brokermejl; fyll i opt-out-formulär med en webbläsare. `DELISTD_CHROME_URL=http://host:9222` kopplar till en befintlig Chrome ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Underlagsrapport för ett klagomål till en dataskyddsmyndighet eller noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Utarbeta ett klagomål enligt artikel 77 i GDPR per personuppgiftsansvarig som passerat sin tidsfrist (eller de angivna), på myndighetens språk (24 språk; `--lang en` tvingar engelska). Textfiler, läge 0600; bara myndigheter under GDPR/UK GDPR |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Broker-listan, utan brokers som bara hanterar andra länder än din profils |
| `add-broker` | Lägg till en egen broker |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Rätta registret när ett mejl studsat; hitta och rensa studsade adresser |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Kontroll av MX och webbplatsens liv; `--fix` rensar döda e-postdomäner |
| `validate-brokers [file]` | Strukturell kontroll (id, namn, regioner, e-postadresser, URL:er; avslutas med nollskild kod vid problem); utan argument kontrolleras båda inbyggda listorna |
| `update-brokers [--check]` | Hämta den senaste listan (villkorligt; skriver `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Obevakad cykel: skicka det som är aktuellt för varje profil, skanna sedan inkorgarna |
| `schedule install\|remove\|status` | Låt launchd eller systemd köra `auto --once` var sjätte timme |
| `passphrase set\|clear` | Extra spärr för lagrade e-postlösenord ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Namngivna profiler |
| `oauth login [--client-id ID] [--email ADDRESS]` | Logga in på Outlook.com med en enhetskod och lagra den som konto för utskick och inkorg ([outlook.md](outlook.md)); kräver en befintlig konfiguration. Använder Delistds delade Microsoft-app om inte `--client-id`, ett `client_id` i konfigurationen eller `DELISTD_OAUTH_CLIENT_ID` säger något annat |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Lokal MCP-server över stdio (experimentell); godkänn eller lista agentomgångar ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Underhållare: skriv ut de data som webbplatsen bygger sina guidesidor av |

**Broker-lista.** Den är inbäddad i binärfilen. För `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` och `serve` är ordningen: `--brokers <path>`, sedan `options.broker_file`, sedan `options.broker_list: verified` (den mindre registerbaserade listan, `data/brokers-verified.yaml`), sedan `~/.delistd/brokers.yaml` (från `update-brokers`), sedan den inbäddade fullständiga listan. `send --list full|verified` åsidosätter `options.broker_list` för en körning. Andra kommandon (`audit-brokers`, `guides`, `list-brokers`) använder alltid den fullständiga listan. `add-broker` och `cleanup-bounces` redigerar `./data/brokers.yaml` i en källkodskopia (eller `--brokers`-filen); en installerad kopia skriver dina egna poster till `~/.delistd/brokers.local.yaml`, som slås ihop över den lista som används (samma id: din vinner) och som `update-brokers` aldrig rör. Ett installerat `cleanup-bounces --remove` (och webbgränssnittets Clear) registrerar bara den studsade adressen, i `~/.delistd/dead-emails.yaml`: varje broker vars nuvarande e-postadress finns där läses in med adressen borttagen och en daterad anteckning, och resten av posten fortsätter följa listuppdateringar; om en senare lista ger den brokern en ny adress används den nya. Äldre versioner kopierade hela den rensade posten till `brokers.local.yaml`; när listan läses in omvandlas sådana orörda kopior till poster i `dead-emails.yaml` och allt du redigerat lämnas ifred.

**Urvalsflaggor.** `--region` och `--category` kan upprepas eller ta kommaseparerade värden på `send`, `draft`, `mark-sent`, `list-brokers` och `audit-brokers` (värden OR inom en flagga, AND mellan flaggor); `send` tar också `--broker` och `--exclude`. `--status eligible` (standard) betyder aldrig skickad, misslyckad, eller senaste lyckade utskick minst 25 dagar sedan.

**Automatisering.** `auto --once` kör en cykel; utan den loopar `auto` var `--every` (minst 1h) i förgrunden och vägrar starta medan OS-jobbet är installerat. `schedule install` skriver en launchd-agent (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, utdata i `auto.log` bredvid konfigurationen) eller en systemd-användartimer (`delistd-auto.timer`, utdata i journalen) som kör `auto --once --config <abs path>` kl. 00:07, 06:07, 12:07 och 18:07; missade tider körs när datorn vaknar. Det sker var sjätte timme, inte dagligen, eftersom `daily_send_limit` är ett glidande 24-timmarsfönster: en körning exakt 24 timmar senare skulle finna taket fortfarande förbrukat. Alla lägen delar `auto.lock` i konfigurationsmappen, så cykler överlappar aldrig, och skriver det senaste resultatet till `auto-state.json` (visas av `schedule status`).

Webbgränssnittets kort Settings → Automation gör detsamma utan terminal: installera eller ta bort OS-jobbet, slå på schemaläggaren i appen (`schedule.enabled`: medan `serve` är öppet kör den `auto --once` som en barnprocess var sjätte timme) eller kör en cykel nu. Det omfattar varje profil. "Send all" vägrar medan en cykel håller låset, och ett jobb som pausats av dagstaket och återupptagits vid start hoppar över brokers som skickats sedan det pausades.

**Motsvarigheter i webbgränssnittet.** `export` är History → Export evidence; `complaint` är History → Complaint letters (en .zip, samma språkregler); `mark-bounced` är länken "bounced?" bredvid en Sent-status på Brokers; `update-brokers` är Settings → Broker List (den läser också om den körande serverns lista); `add-broker` är Brokers → + Add broker. Underhåll av den delade listan (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) och webbläsarautomatisering (`fill`, `confirm`) förblir endast i CLI. Hela uppställningen: [ui-cli-parity.md](ui-cli-parity.md).

## Konfiguration

`delistd mcp` delar webbgränssnittets konfiguration, broker-lista, profiler och historik; omgångar startar först när du godkänner dem ([mcp.md](mcp.md)). Det är experimentellt och ligger utanför stabilitetsavtalet ([stability.md](stability.md)).

Användarkonfigurationen lagras i `~/.delistd/config.yaml` (se `config.example.yaml` för hela schemat). Viktiga sektioner:

- `profiles`: en post per person: `id` (stabilt, lagras i historiken, `default` för den som `delistd init` skapar) + namn/adress/e-post + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` för att fånga poster som indexerats under gamla identiteter (redigeras i `delistd init` / `delistd profile edit` och i webbens profilformulär, en per rad). Varje post kan ange egna `mail.email`/`mail.inbox` för att skicka/övervaka via ett särskilt konto i stället för de delade blocken nedan; se [multi-profile.md](multi-profile.md). `passphrase_protected` (högsta nivån) sätts av `delistd passphrase set` och markerar att e-postlösenord är lösenfrasskyddade. `country` är en ISO 3166-1 alpha-2-kod (`init` och webbformuläret accepterar ett namn och lagrar koden). En 1.x-konfiguration (block `profile:` på högsta nivån, fri text för land, `email.provider`) migreras vid första inläsningen och originalet sparas med lösenorden tomma
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS är på som standard: port 465 = implicit TLS, varje annan port = obligatorisk STARTTLS; `use_tls: false` accepteras bara utan användarnamn (ett lokalt relä). Loopback-värdar (Proton Mail Bridge) hoppar över certifikatkontroll. `provider:` är valfri (bara `smtp` accepteras). Installationsförval finns i `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, eller `custom` för att använda din egen `custom_template`-text: Go-mall med de inbyggda fälten, valfri första rad `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (sökväg till din egen lista), `regions`, `excluded_brokers`, `excluded_categories` (hoppa över varje broker i en kategori, t.ex. `requires-id`), `send_mode` (`manual` = Delistd skickar aldrig; rendera med `draft` / `send --manual`, registrera med `mark-sent`; inget `email:`-block behövs)
- `email.smtp` / `inbox` tar också `auth: oauth2` och `client_id` för Outlook.com, skrivna av `delistd oauth login` (refresh-token sparas, krypterad, i `password`). Se [outlook.md](outlook.md)
- `inbox`: IMAP-inställningar (`provider` = ett förvals-id som fyller i `server`/`port`, eller ange dem direkt; 993 = TLS, andra portar = STARTTLS), för `monitor`/`pipeline`/webbgränssnittets inkorgsskanning. Delas som standard av varje profil som inte anger en egen `mail.inbox`-åsidosättning (se [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` skannar varje distinkt inkorg i en körning, webbgränssnittets skanning/omskanning bara den aktiva profilens egen
- `pipeline`: inställningar för webbläsarautomatisering för `fill`
- `schedule`: `enabled: true` får en körande `delistd serve` att köra en automatisk cykel var sjätte timme (reservlösningen i appen när OS-jobbet från `schedule install` inte är uppsatt; ignoreras medan det är det). Kan också ställas in i webbgränssnittets kort Settings → Automation
