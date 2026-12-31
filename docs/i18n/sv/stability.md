<!-- description: Vad Delistds semantiska versionshantering lovar inom en huvudversion: den konfigurations-, CLI-, data- och API-yta som inte går sönder mellan mindre utgåvor. -->

# Stabilitet och versionshantering

Delistd följer [semantisk versionshantering](https://semver.org/). En ändring som kan förstöra en fungerande uppsättning kräver en ny huvudversion; nya funktioner kommer i mindre versioner, och rättelser och uppdateringar av datamäklarlistan i patchversioner.

Den här sidan definierar vad som räknas som "en fungerande uppsättning".

## Stabilt: går inte sönder inom en huvudversion

- **`config.yaml`**: varje nyckel i schemat i [configuration.md](configuration.md#every-key) och [commands.md](commands.md#configuration), inklusive `social.*`, `inbox.account_replies` och `options.no_local_law`. En konfiguration som fungerar på 3.0 fortsätter att läsas in och bete sig likadant på varje 3.x. Nya nycklar är valfria och får som standard det gamla beteendet; `inbox.auth_server_id` är en sådan additiv nyckel. Äldre format läses fortfarande in och skrivs om i den aktuella formen vid nästa sparning:
  - 1.x-format migreras vid första inläsningen (originalet behålls som `config.yaml.1x.bak`): `profile:`-blocket på högsta nivån från före 0.11 blir `profiles: [{id: default}]`, och ett `country` i fri text blir en ISO-kod
  - `email.provider` läses inte längre; det försvinner vid nästa sparning
  - `smtp.use_tls` kan anges uttryckligen
  - borttagna nycklar som `pipeline.auto_confirm` ignoreras
- **CLI-kommandon och flaggor** som visas av `delistd --help` och `delistd <command> --help`:
  - Namn, argument och innebörd förblir desamma.
  - Slutkoder: 0 betyder lyckat och nollskild betyder misslyckat. Två flaggor använder dem avsiktligt: `delistd update --check` avslutas med 1 när en uppdatering finns, och `audit-brokers --fail-on-dead` avslutas med nollskild kod när en mäklare är död. `fill` och `confirm` avslutas med nollskild kod när varje objekt i en körning misslyckades, och `delistd update` avslutas med nollskild kod när den vägrar en lista där mer än 20 % av posterna ändrat e-postadress, `opt_out_url`, webbplatsdomäner eller id (`--force` tillämpar den).
  - En flagga som dras tillbaka fortsätter fungera, med en varning om utfasning, till nästa huvudversion. (`monitor --once` drogs tillbaka i 1.x och togs bort i 2.0; `auto --once` är en annan, aktuell flagga.)
- **`history.db`**: uppgraderingar migrerar automatiskt vid första körningen utan manuellt steg. Kolumner läggs bara till; `broker_responses.reviewed`, `broker_responses.unverified` och `removal_requests.minimal` (0 för rader från innan kolumnen fanns) är sådana tillägg. Att nedgradera till en äldre version efter en uppgradering stöds inte.
- **Formatet för `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` och de valfria `countries`, `language` och `search_url`): `delistd update` på vilken 3.x-utgåva som helst hämtar den aktuella listan från `main`, så formatet får bara få valfria fält. Ett `id` matchar `[A-Za-z0-9][A-Za-z0-9._-]*` (de medföljande är i gemener); filnamnet för utkast och skärmbilder för ett id med versaler är id:t i gemener plus en kort hash. Dina egna listor i `options.broker_file` förblir giltiga.
- **Fältnamnen i `delistd export --format json`**: fält kan läggas till, aldrig döpas om eller tas bort. Verktyg som bearbetar underlagsrapporten kan lita på dem. 1.3 lade till `pipeline_set_by` samt svaret och pipeline-värdet `no_data_held`; varje begäran har `minimal` (om brevet skickades med `minimal_details`; false för äldre rader); konsumenter bör ignorera värden de inte känner till.

## Omfattas inte: kan ändras i vilken utgåva som helst

- Webbgränssnittet: dess sidor, rutter, HTMX-slutpunkter och layout. Det är ett lokalt gränssnitt, inte ett API.
- Läsbar CLI-utdata: tabeller, emoji och formuleringar. Använd `export --format json` för allt som läses maskinellt.
- Formuleringarna i raderings- och klagomålsbreven och deras översättningar samt webbgränssnittets översatta text. De förbättras allteftersom mäklarsvar lär oss vad som fungerar.
- `delistd mcp` (MCP-servern, dess verktygsnamn och argument, och dess underkommandon `approve`/`pending`). Den är experimentell och ligger utanför stabilitetsavtalet tills den flyttas hit.
- Innehållet i mäklarlistorna, i `data/social.yaml` (checklistan för kontoradering), i `data/authorities.yaml` och i förvalen för e-postleverantörer i installationen. Förvalen fyller bara i fält i förväg, så ett ändrat förval ändrar aldrig en sparad konfiguration.
- Dolda kommandon, som `guides`, projektwebbplatsens sidgenerator.
- Go-paket under `internal/`. Delistd är ett program, inte ett bibliotek.

## Försvinner i Delistd 4.0

Dessa fungerar fortfarande i 3.x. Delistd skriver ut en notis om var och en, och bara när den gäller din uppsättning (sidan Inställningar visar även den första och den tredje). En uppsättning som redan är aktuell ser ingenting.

- **`global` bredvid andra regioner** i `options.regions` eller `--region`, till exempel `[eu, global]`. I dag gör `global` att listan matchar alla mäklare. I 4.0 upphör det, så `[eu, global]` fungerar som `[eu]`. Enbart `[global]` väljer bara de globala mäklarna. Ta bort `global` om du bara menade EU; globala mäklare ingår redan för varje regionuppsättning, och en tom lista betyder fortfarande alla.
- **Konfigurationsfiler från 1.x och det gamla Eraser-namnet.** 4.0 slutar konvertera en `config.yaml` från 1.x (varje inläsning i 3.x gör det redan och behåller `config.yaml.1x.bak`), slutar läsa ett e-postlösenord som förseglats under den gamla nyckeln `eraser/config-secret/v1` och slutar upptäcka ett OS-schema som installerats under namnet Eraser. En inläsning i 3.x sparar om ett sådant lösenord under den aktuella nyckeln på egen hand; om den inte kan (skrivskyddad eller lösenordsskyddad konfiguration), ange lösenordet igen i Inställningar eller med `delistd init`. Ersätt ett gammalt schema med `delistd schedule install`.
- **Datakatalogen `~/.eraser`.** 4.0 letar bara i `~/.delistd`. Om notisen säger att dina data finns i `~/.eraser`, kör `mv ~/.eraser ~/.delistd`.
- **De gamla kommandonamnen.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. De gamla namnen gör samma sak tills 4.0 tar bort dem; ändra dem i dina skript. `audit-brokers` och `validate-brokers` försvinner inte: de visas bara inte längre i `--help`.

## Namnbytet från Eraser till Delistd

Projektet bytte namn från Eraser till Delistd i 2.3. Varje gammalt namn fortsatte fungera under hela 2.x. 3.0 tog bort kommandot `eraser`, miljövariablerna `ERASER_*` och bildtaggen `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) listar vad som ska ändras. Två omdirigeringar finns kvar: `eraser.drumandbytes.dev` till `delistd.dev` (sökvägen bevaras) och Homebrew-caskens `eraser`, som tappen byter namn till `delistd`.

Den gamla Go-modulsökvägen `github.com/drumandbytes/eraser/cmd/eraser@latest` fungerade aldrig för 2.x (Go ignorerar v2+-taggar utan modulsuffixet `/v2`) och under den gamla sökvägen installerade den i tysthet v1.8.0. Använd `@main`, Homebrew, Docker eller en nedladdning av utgåvan. Det finns ingen omdirigering för Go-modulsökvägar.

Vad som bytte namn och hur befintliga uppsättningar följer med finns i [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
