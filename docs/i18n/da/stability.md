<!-- description: Hvad Delistds semantiske versionering lover: konfiguration, CLI, data og formater, der ikke ændres på en måde, der bryder kompatibiliteten inden for en hovedversion. -->

# Stabilitet og versionering

Delistd følger [semantisk versionering](https://semver.org/). En ændring, der kan ødelægge en fungerende opsætning, kræver en ny hovedversion; nye funktioner kommer i mindre versioner, og rettelser og opdateringer af datamæglerlisten i patch-versioner.

Denne side definerer, hvad der tæller som "en fungerende opsætning".

## Stabilt: går ikke i stykker inden for en hovedversion

- **`config.yaml`**: hver nøgle i skemaet i [configuration.md](configuration.md#every-key) og [commands.md](commands.md#konfiguration), herunder `social.*`, `inbox.account_replies` og `options.no_local_law`. En konfiguration, der virker på 4.0, bliver ved med at indlæses og opføre sig det samme på hver 4.x. Nye nøgler er valgfrie og har som standard den gamle adfærd; `inbox.auth_server_id` er en sådan additiv nøgle. Ældre formater indlæses stadig og omskrives til den nuværende form ved næste gemning:
  - `email.provider` læses ikke længere; det forsvinder ved næste gemning
  - `smtp.use_tls` kan sættes eksplicit
  - fjernede nøgler som `pipeline.auto_confirm` ignoreres
- **CLI-kommandoer og flag** vist af `delistd --help` og `delistd <command> --help`:
  - Navne, argumenter og betydning forbliver de samme.
  - Afslutningskoder: 0 betyder succes og alt andet end 0 betyder fejl. To flag bruger dem bevidst: `delistd update --check` afslutter med 1, når en opdatering er tilgængelig, og `audit-brokers --fail-on-dead` afslutter med en kode forskellig fra 0, når en mægler er død. `fill` og `confirm` afslutter med en kode forskellig fra 0, når hvert element i en kørsel mislykkedes, og `delistd update` afslutter med en kode forskellig fra 0, når den afviser en liste, hvor mere end 20 % af posterne har ændret mailadresse, `opt_out_url`, webstedsdomæne eller id (`--force` anvender den).
  - Et flag, der udgår, bliver ved med at virke med en advarsel om udfasning indtil den næste hovedversion. (`monitor --once` udgik i 1.x og blev fjernet i 2.0; `auto --once` er et andet, aktuelt flag.)
- **`history.db`**: opgraderinger migrerer automatisk ved første kørsel uden manuelt trin. Kolonner tilføjes kun; `broker_responses.reviewed`, `broker_responses.unverified` og `removal_requests.minimal` (0 for rækker fra før, den fandtes) er sådanne tilføjelser. At gå tilbage til en ældre version efter en opgradering understøttes ikke.
- **Formatet for `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` og de valgfrie `countries`, `language` og `search_url`): `delistd update` på enhver 3.x-udgivelse henter den aktuelle liste fra `main`, så formatet kun kan få valgfrie felter. Et `id` matcher `[A-Za-z0-9][A-Za-z0-9._-]*` (de medfølgende er med små bogstaver); filnavnet for udkast og skærmbilleder for et id med store bogstaver er id'et med små bogstaver plus en kort hash. Deres egne `options.broker_file`-lister forbliver gyldige. `delistd update` installerer kun signerede udgivelser af listerne; med `--url` accepteres også en usigneret `brokers.yaml` efter eget valg.
- **Feltnavne i `delistd export --format json`**: felter kan tilføjes, aldrig omdøbes eller fjernes. Værktøjer, der behandler bevisrapporten, kan stole på dem. 1.3 tilføjede `pipeline_set_by` og svar- og pipeline-værdien `no_data_held`; hver anmodning har `minimal` (om brevet blev sendt med `minimal_details`; false for ældre rækker); forbrugere bør ignorere værdier, de ikke kender.
- **`delistd mcp`**: værktøjernes navne, argumenter og resultater samt underkommandoerne `approve`/`pending`. Nye værktøjer, valgfrie argumenter og resultatfelter kan komme til.

## Ikke dækket: kan ændres i enhver udgivelse

- Webgrænsefladen: dens sider, ruter, HTMX-endpoints og layout. Det er en lokal brugerflade, ikke et API.
- Menneskelæsbart CLI-output: tabeller, emoji og ordlyd. Brug `export --format json` til alt, der læses maskinelt.
- Ordlyden i skabelonerne til anmodninger om sletning og i klagebrevene samt deres oversættelser og webgrænsefladens oversatte tekst. Den forbedres, efterhånden som mæglersvar lærer os, hvad der virker.
- Indholdet af mæglerlisterne, af `data/social.yaml` (tjeklisten til sletning af konti), af `data/authorities.yaml` og af forvalgene for mailudbydere i opsætningen. Forvalg udfylder kun felter på forhånd, så et ændret forvalg ændrer aldrig en gemt konfiguration.
- Skjulte kommandoer, såsom `guides`, projektwebstedets sidegenerator.
- Go-pakker under `internal/`. Delistd er et program, ikke et bibliotek.

## Fjernet i 4.0

[upgrading-to-4.0.md](upgrading-to-4.0.md) viser, hvad 4.0 fjernede, og hvad De skal ændre.

## Omdøbningen Eraser → Delistd

Projektet blev omdøbt fra Eraser til Delistd i 2.3. Alle gamle navne blev ved med at virke gennem 2.x. 3.0 fjernede kommandoen `eraser`, miljøvariablerne `ERASER_*` og image-tagget `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) lister, hvad der skal ændres. To omdirigeringer består: `eraser.drumandbytes.dev` til `delistd.dev` (stien bevares) og Homebrew-cask'en `eraser`, som tap'en omdøber til `delistd`.

Den gamle Go-modulsti `github.com/drumandbytes/eraser/cmd/eraser@latest` virkede aldrig for 2.x (Go ignorerer v2+-tags uden et `/v2`-modulsuffiks), og under den gamle sti installerede den stille og roligt v1.8.0. Brug `@main`, Homebrew, Docker eller en download af en udgivelse. Der er ingen omdirigering for Go-modulstier.

Hvad der fik nye navne, og hvordan eksisterende opsætninger føres over, står i [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
