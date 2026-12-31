<!-- description: Hvad Delistds semantiske versionering lover: konfiguration, CLI, data og formater, der ikke ændres på en måde, der bryder kompatibiliteten inden for en hovedversion. -->

# Stabilitet og versionering

Delistd følger [semantisk versionering](https://semver.org/). En ændring, der kan ødelægge en fungerende opsætning, kræver en ny hovedversion; nye funktioner kommer i mindre versioner, og rettelser og opdateringer af datamæglerlisten i patch-versioner.

Denne side definerer, hvad der tæller som "en fungerende opsætning".

## Stabilt: går ikke i stykker inden for en hovedversion

- **`config.yaml`**: hver nøgle i skemaet i [configuration.md](configuration.md#every-key) og [commands.md](commands.md#konfiguration), herunder `social.*`, `inbox.account_replies` og `options.no_local_law`. En konfiguration, der virker på 3.0, bliver ved med at indlæses og opføre sig det samme på hver 3.x. Nye nøgler er valgfrie og har som standard den gamle adfærd; `inbox.auth_server_id` er en sådan additiv nøgle. Ældre formater indlæses stadig og omskrives til den nuværende form ved næste gemning:
  - 1.x-formater migreres ved første indlæsning (originalen gemmes som `config.yaml.1x.bak`): `profile:`-blokken på øverste niveau fra før 0.11 bliver til `profiles: [{id: default}]`, og et `country` i fri tekst bliver til en ISO-kode
  - `email.provider` læses ikke længere; det forsvinder ved næste gemning
  - `smtp.use_tls` kan sættes eksplicit
  - fjernede nøgler som `pipeline.auto_confirm` ignoreres
- **CLI-kommandoer og flag** vist af `delistd --help` og `delistd <command> --help`:
  - Navne, argumenter og betydning forbliver de samme.
  - Afslutningskoder: 0 betyder succes og alt andet end 0 betyder fejl. To flag bruger dem bevidst: `delistd update --check` afslutter med 1, når en opdatering er tilgængelig, og `audit-brokers --fail-on-dead` afslutter med en kode forskellig fra 0, når en mægler er død. `fill` og `confirm` afslutter med en kode forskellig fra 0, når hvert element i en kørsel mislykkedes, og `delistd update` afslutter med en kode forskellig fra 0, når den afviser en liste, hvor mere end 20 % af posterne har ændret mailadresse, `opt_out_url`, webstedsdomæne eller id (`--force` anvender den).
  - Et flag, der udgår, bliver ved med at virke med en advarsel om udfasning indtil den næste hovedversion. (`monitor --once` udgik i 1.x og blev fjernet i 2.0; `auto --once` er et andet, aktuelt flag.)
- **`history.db`**: opgraderinger migrerer automatisk ved første kørsel uden manuelt trin. Kolonner tilføjes kun; `broker_responses.reviewed`, `broker_responses.unverified` og `removal_requests.minimal` (0 for rækker fra før, den fandtes) er sådanne tilføjelser. At gå tilbage til en ældre version efter en opgradering understøttes ikke.
- **Formatet for `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` og de valgfrie `countries`, `language` og `search_url`): `delistd update` på enhver 3.x-udgivelse henter den aktuelle liste fra `main`, så formatet kun kan få valgfrie felter. Et `id` matcher `[A-Za-z0-9][A-Za-z0-9._-]*` (de medfølgende er med små bogstaver); filnavnet for udkast og skærmbilleder for et id med store bogstaver er id'et med små bogstaver plus en kort hash. Dine egne `options.broker_file`-lister forbliver gyldige.
- **Feltnavne i `delistd export --format json`**: felter kan tilføjes, aldrig omdøbes eller fjernes. Værktøjer, der behandler bevisrapporten, kan stole på dem. 1.3 tilføjede `pipeline_set_by` og svar- og pipeline-værdien `no_data_held`; hver anmodning har `minimal` (om brevet blev sendt med `minimal_details`; false for ældre rækker); forbrugere bør ignorere værdier, de ikke kender.

## Ikke dækket: kan ændres i enhver udgivelse

- Webgrænsefladen: dens sider, ruter, HTMX-endpoints og layout. Det er en lokal brugerflade, ikke et API.
- Menneskelæsbart CLI-output: tabeller, emoji og ordlyd. Brug `export --format json` til alt, der læses maskinelt.
- Ordlyden i skabelonerne til anmodninger om sletning og i klagebrevene samt deres oversættelser og webgrænsefladens oversatte tekst. Den forbedres, efterhånden som mæglersvar lærer os, hvad der virker.
- `delistd mcp` (MCP-serveren, dens værktøjsnavne og argumenter og dens underkommandoer `approve`/`pending`). Den er eksperimentel og uden for stabilitetskontrakten, indtil den løftes herind.
- Indholdet af mæglerlisterne, af `data/social.yaml` (tjeklisten til sletning af konti), af `data/authorities.yaml` og af forvalgene for mailudbydere i opsætningen. Forvalg udfylder kun felter på forhånd, så et ændret forvalg ændrer aldrig en gemt konfiguration.
- Skjulte kommandoer, såsom `guides`, projektwebstedets sidegenerator.
- Go-pakker under `internal/`. Delistd er et program, ikke et bibliotek.

## Hvad forsvinder i Delistd 4.0

Disse ting virker stadig i 3.x. Delistd viser en note om hver af dem, og kun når den gælder for din opsætning (siden Indstillinger viser også den første og den tredje). En opsætning, der allerede er opdateret, ser ingenting.

- **`global` ved siden af andre regioner** i `options.regions` eller `--region`, f.eks. `[eu, global]`. I dag får `global` listen til at matche alle mæglere. I 4.0 holder det op, så `[eu, global]` opfører sig som `[eu]`. `[global]` alene vælger kun de globale mæglere. Fjern `global`, hvis du kun mente EU; globale mæglere er allerede med for ethvert valg af regioner, og en tom liste betyder stadig alle.
- **1.x-konfigurationsfiler og det gamle Eraser-navn.** 4.0 holder op med at konvertere en 1.x-`config.yaml` (enhver indlæsning i 3.x gør det allerede og beholder `config.yaml.1x.bak`), holder op med at læse en mailadgangskode forseglet under den gamle nøgle `eraser/config-secret/v1` og holder op med at registrere en OS-tidsplan installeret under navnet Eraser. En indlæsning i 3.x gemmer selv sådan en adgangskode igen under den nuværende nøgle; hvis den ikke kan (skrivebeskyttet eller adgangskodebeskyttet konfiguration), skal du indtaste adgangskoden igen i Indstillinger eller med `delistd init`. Erstat en gammel tidsplan med `delistd schedule install`.
- **Datamappen `~/.eraser`.** 4.0 leder kun i `~/.delistd`. Hvis noten siger, at dine data ligger i `~/.eraser`, skal du køre `mv ~/.eraser ~/.delistd`.
- **De gamle kommandonavne.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. De gamle navne gør det samme, indtil 4.0 fjerner dem; ret dem i dine scripts. `audit-brokers` og `validate-brokers` forsvinder ikke: de vises blot ikke længere i `--help`.

## Omdøbningen Eraser → Delistd

Projektet blev omdøbt fra Eraser til Delistd i 2.3. Alle gamle navne blev ved med at virke gennem 2.x. 3.0 fjernede kommandoen `eraser`, miljøvariablerne `ERASER_*` og image-tagget `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) lister, hvad der skal ændres. To omdirigeringer består: `eraser.drumandbytes.dev` til `delistd.dev` (stien bevares) og Homebrew-cask'en `eraser`, som tap'en omdøber til `delistd`.

Den gamle Go-modulsti `github.com/drumandbytes/eraser/cmd/eraser@latest` virkede aldrig for 2.x (Go ignorerer v2+-tags uden et `/v2`-modulsuffiks), og under den gamle sti installerede den stille og roligt v1.8.0. Brug `@main`, Homebrew, Docker eller en download af en udgivelse. Der er ingen omdirigering for Go-modulstier.

Hvad der fik nye navne, og hvordan eksisterende opsætninger føres over, står i [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
