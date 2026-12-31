<!-- description: Hva Delistds semantiske versjonering lover: konfigurasjonen, CLI-en, dataene og formatene som ikke brytes innenfor en hovedversjon. -->

# Stabilitet og versjonering

Delistd følger [semantisk versjonering](https://semver.org/). En endring som kan ødelegge et fungerende oppsett krever en ny hovedversjon; nye funksjoner kommer i mindre versjoner, og rettelser og oppdateringer av meglerlisten i patch-versjoner.

Denne siden definerer hva som regnes som «et fungerende oppsett».

## Stabilt: brytes ikke innenfor en hovedversjon

- **`config.yaml`**: hver nøkkel i skjemaet i [configuration.md](configuration.md#every-key) og [commands.md](commands.md#konfigurasjon), inkludert `social.*`, `inbox.account_replies` og `options.no_local_law`. En konfigurasjon som fungerer på 3.0 fortsetter å laste og oppføre seg likt på alle 3.x. Nye nøkler er valgfrie og har den gamle oppførselen som standard; `inbox.auth_server_id` er en slik additiv nøkkel. Eldre formater lastes fortsatt og skrives om til gjeldende form ved neste lagring:
  - 1.x-formater migreres ved første lasting (originalen beholdes som `config.yaml.1x.bak`): `profile:`-blokken på toppnivå fra før 0.11 blir `profiles: [{id: default}]`, og et fritekst-`country` blir en ISO-kode
  - `email.provider` leses ikke lenger; den faller ut ved neste lagring
  - `smtp.use_tls` kan settes eksplisitt
  - fjernede nøkler som `pipeline.auto_confirm` ignoreres
  - `options.english_copy` (valgfri liste, additiv): fraværende eller tom beholder de gamle brevene med bare lokal tekst
- **CLI-kommandoer og flagg** som vises av `delistd --help` og `delistd <command> --help`:
  - Navn, argumenter og betydning forblir de samme.
  - Avslutningskoder: 0 betyr suksess og alt annet enn 0 betyr feil. To flagg bruker dem bevisst: `delistd update --check` avslutter med 1 når en oppdatering er tilgjengelig, og `audit-brokers --fail-on-dead` avslutter med noe annet enn 0 når en megler er død. `fill` og `confirm` avslutter med noe annet enn 0 når hvert element i en kjøring feilet, og `delistd update` avslutter med noe annet enn 0 når den avviser en liste der mer enn 20 % av oppføringene har endret e-postadresse, `opt_out_url`, nettsteddomener eller id (`--force` bruker den).
  - Et flagg som utfases fortsetter å virke, med en advarsel om utfasing, til neste hovedversjon. (`monitor --once` ble utfaset i 1.x og fjernet i 2.0; `auto --once` er et annet, gjeldende flagg.)
- **`history.db`**: oppgraderinger migrerer automatisk ved første kjøring uten manuelle steg. Kolonner legges bare til; `broker_responses.reviewed`, `broker_responses.unverified` og `removal_requests.minimal` (0 for rader fra før den fantes) er slike tillegg. Å nedgradere til en eldre versjon etter en oppgradering støttes ikke.
- **`brokers.yaml`-formatet** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes`, og de valgfrie `countries`, `language` og `search_url`): `delistd update` på en hvilken som helst 3.x-utgivelse henter den gjeldende listen fra `main`, så formatet kan bare få valgfrie felt. En `id` samsvarer med `[A-Za-z0-9][A-Za-z0-9._-]*` (de medfølgende er med små bokstaver); filnavnet på utkastet og skjermbildet for en id med store bokstaver er id-en med små bokstaver pluss en kort hash. Dine egne lister i `options.broker_file` forblir gyldige.
- **Feltnavnene i `delistd export --format json`**: felt kan legges til, aldri omdøpes eller fjernes. Verktøy som behandler bevisrapporten kan stole på dem. 1.3 la til `pipeline_set_by` og svaret og pipeline-verdien `no_data_held`; hver forespørsel har `minimal` (om brevet ble sendt med `minimal_details`; false for eldre rader); forbrukere bør ignorere verdier de ikke kjenner.

## Ikke dekket: kan endres i enhver utgivelse

- Nettgrensesnittet: sidene, rutene, HTMX-endepunktene og utformingen. Det er et lokalt grensesnitt, ikke et API.
- Lesbar CLI-utdata: tabeller, emoji og ordlyd. Bruk `export --format json` for alt som skal leses maskinelt.
- Ordlyden i brevene med forespørsel om sletting og klagebrevene og oversettelsene av dem, og den oversatte teksten i nettgrensesnittet. Den forbedres etter hvert som svar fra meglere lærer oss hva som virker.
- `delistd mcp` (MCP-serveren, verktøynavnene og argumentene, og underkommandoene `approve`/`pending`). Den er eksperimentell og utenfor stabilitetskontrakten til den løftes hit.
- Innholdet i meglerlistene, i `data/social.yaml` (sjekklisten for kontosletting), i `data/authorities.yaml` og i forhåndsinnstillingene for e-postleverandører i oppsettet. Forhåndsinnstillinger fyller bare ut felt, så en endret forhåndsinnstilling endrer aldri en lagret konfigurasjon.
- Skjulte kommandoer, som `guides`, sidegeneratoren til prosjektets nettsted.
- Go-pakker under `internal/`. Delistd er et program, ikke et bibliotek.

## Fjernes i Delistd 4.0

Disse tingene fungerer fortsatt i 3.x. Delistd skriver ut et varsel om hver av dem, og bare når det gjelder oppsettet ditt (Innstillinger-siden viser også det første og det tredje). Et oppsett som allerede er oppdatert, ser ingenting.

- **`global` ved siden av andre regioner** i `options.regions` eller `--region`, for eksempel `[eu, global]`. I dag får `global` listen til å samsvare med alle datameglere. I 4.0 gjør den ikke det lenger, så `[eu, global]` oppfører seg som `[eu]`. `[global]` alene velger bare de globale datameglerne. Fjern `global` hvis du bare mente EU; globale datameglere er allerede inkludert for ethvert regionsett, og en tom liste betyr fortsatt alle.
- **1.x-konfigurasjonsfiler og det gamle Eraser-navnet.** 4.0 slutter å konvertere en 1.x-`config.yaml` (enhver 3.x-lasting gjør det allerede og beholder `config.yaml.1x.bak`), slutter å lese et e-postpassord forseglet under den gamle nøkkelen `eraser/config-secret/v1`, og slutter å oppdage en OS-tidsplan installert under Eraser-navnet. En 3.x-lasting lagrer et slikt passord på nytt under gjeldende nøkkel av seg selv; hvis den ikke kan (skrivebeskyttet eller passordfrasebeskyttet konfigurasjon), skriv inn passordet på nytt i Innstillinger eller med `delistd init`. Erstatt en gammel tidsplan med `delistd schedule install`.
- **Datamappen `~/.eraser`.** 4.0 ser bare i `~/.delistd`. Hvis varselet sier at dataene dine ligger i `~/.eraser`, kjør `mv ~/.eraser ~/.delistd`.
- **De gamle kommandonavnene.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. De gamle navnene gjør det samme til 4.0 fjerner dem; endre dem i skriptene dine. `audit-brokers` og `validate-brokers` forsvinner ikke: de vises bare ikke lenger i `--help`.

## Omdøpingen Eraser → Delistd

Prosjektet ble omdøpt fra Eraser til Delistd i 2.3. Alle gamle navn fortsatte å virke gjennom hele 2.x. 3.0 fjernet kommandoen `eraser`, miljøvariablene `ERASER_*` og image-taggen `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) lister hva du må endre. To viderekoblinger består: `eraser.drumandbytes.dev` til `delistd.dev` (stien bevares) og Homebrew-cask'en `eraser`, som tapen omdøper til `delistd`.

Den gamle Go-modulstien `github.com/drumandbytes/eraser/cmd/eraser@latest` fungerte aldri for 2.x (Go ignorerer v2+-tagger uten et `/v2`-modulsuffiks), og under den gamle stien installerte den i stillhet v1.8.0. Bruk `@main`, Homebrew, Docker eller en nedlasting fra en utgivelse. Det finnes ingen viderekobling for Go-modulstier.

Hva som fikk nye navn og hvordan eksisterende oppsett tas med videre, står i [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
