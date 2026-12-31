<!-- description: Wat het semantische versiebeheer van Delistd belooft: de configuratie, CLI, gegevens en formaten die binnen een major versie niet breken. -->

# Stabiliteit en versiebeheer

Delistd volgt [semantische versies](https://semver.org/). Een wijziging die een werkende installatie kan breken, vraagt een nieuwe major versie; nieuwe functies komen in minor versies, en fixes en updates van de brokerlijst in patchversies.

Deze pagina definieert wat telt als "een werkende installatie".

## Stabiel: breekt niet binnen een major versie

- **`config.yaml`**: elke sleutel in het schema in [configuration.md](configuration.md#every-key) en [commands.md](commands.md#configuration), inclusief `social.*`, `inbox.account_replies` en `options.no_local_law`. Een configuratie die op 3.0 werkt, blijft op elke 3.x laden en zich hetzelfde gedragen. Nieuwe sleutels zijn optioneel en vallen standaard terug op het oude gedrag; `inbox.auth_server_id` is zo'n aanvullende sleutel. Oudere formaten worden nog steeds geladen en bij de volgende keer opslaan in de huidige vorm herschreven:
  - 1.x-formaten worden bij het eerste laden gemigreerd (het origineel wordt bewaard als `config.yaml.1x.bak`): het `profile:`-blok op het bovenste niveau van vóór 0.11 wordt `profiles: [{id: default}]`, en een `country` als vrije tekst wordt een ISO-code
  - `email.provider` wordt niet meer gelezen; het verdwijnt bij de volgende keer opslaan
  - `smtp.use_tls` kan expliciet worden ingesteld
  - verwijderde sleutels zoals `pipeline.auto_confirm` worden genegeerd
- **CLI-opdrachten en -vlaggen** zoals getoond door `delistd --help` en `delistd <command> --help`:
  - Namen, argumenten en betekenis blijven hetzelfde.
  - Afsluitcodes: 0 betekent succes en niet-nul betekent mislukking. Twee vlaggen gebruiken ze bewust: `delistd update --check` sluit af met 1 als er een update beschikbaar is, en `audit-brokers --fail-on-dead` sluit af met niet-nul als een broker dood is. `fill` en `confirm` sluiten af met niet-nul als elk item in een run is mislukt, en `delistd update` sluit af met niet-nul als het een lijst weigert waarin meer dan 20% van de vermeldingen een ander e-mailadres, een andere `opt_out_url`, andere websitedomeinen of een andere id kreeg (`--force` past de lijst toe).
  - Een vlag die buiten gebruik wordt gesteld, blijft werken, met een waarschuwing over het verouderen, tot de volgende major versie. (`monitor --once` is in 1.x buiten gebruik gesteld en in 2.0 verwijderd; `auto --once` is een andere, actuele vlag.)
- **`history.db`**: upgrades migreren automatisch bij de eerste run zonder handmatige stap. Kolommen worden alleen toegevoegd; `broker_responses.reviewed`, `broker_responses.unverified` en `removal_requests.minimal` (0 voor rijen van voordat de kolom bestond) zijn zulke toevoegingen. Terug naar een oudere versie na een upgrade wordt niet ondersteund.
- **Formaat van `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` en de optionele `countries`, `language` en `search_url`): `delistd update` haalt op elke 3.x-release de huidige lijst op van `main`, dus het formaat mag alleen optionele velden erbij krijgen. Een `id` voldoet aan `[A-Za-z0-9][A-Za-z0-9._-]*` (de meegeleverde zijn in kleine letters); de bestandsnaam van het concept en de schermafbeelding voor een id met hoofdletters is de id in kleine letters plus een korte hash. Uw eigen `options.broker_file`-lijsten blijven geldig.
- **Veldnamen van `delistd export --format json`**: er mogen velden worden toegevoegd, nooit hernoemd of verwijderd. Tools die het bewijsrapport verwerken kunnen erop vertrouwen. 1.3 voegde `pipeline_set_by` en de reactie- en pipelinewaarde `no_data_held` toe; elk verzoek bevat `minimal` (of de brief met `minimal_details` is verstuurd; false voor oudere rijen); consumenten moeten waarden negeren die ze niet kennen.

## Niet gedekt: kan in elke release veranderen

- De webinterface: haar pagina's, routes, HTMX-eindpunten en opmaak. Het is een lokale interface, geen API.
- Voor mensen leesbare CLI-uitvoer: tabellen, emoji en formuleringen. Gebruik `export --format json` voor alles wat door machines wordt gelezen.
- De formulering van de verwijderverzoeken en klachtbrieven en hun vertalingen, en de vertaalde tekst van de webinterface. Die wordt verbeterd naarmate brokerreacties ons leren wat werkt.
- `delistd mcp` (de MCP-server, zijn toolnamen en argumenten, en zijn subopdrachten `approve`/`pending`). Het is experimenteel en valt buiten het stabiliteitscontract tot het hier wordt opgenomen.
- De inhoud van de brokerlijsten, van `data/social.yaml` (de checklist voor accountverwijdering), van `data/authorities.yaml` en van de presets voor mailproviders in de installatie. Presets vullen alleen velden vooraf in, dus een gewijzigde preset verandert nooit een opgeslagen configuratie.
- Verborgen opdrachten, zoals `guides`, de paginagenerator van de projectwebsite.
- Go-pakketten onder `internal/`. Delistd is een programma, geen bibliotheek.

## Verdwijnt in Delistd 4.0

Deze dingen werken nog in 3.x. Delistd toont bij elk ervan een melding, en alleen wanneer die voor uw installatie geldt (de pagina Instellingen toont ook de eerste en de derde). Een installatie die al actueel is, ziet niets.

- **`global` naast andere regio's** in `options.regions` of `--region`, zoals `[eu, global]`. Nu laat `global` de lijst met elke databroker overeenkomen. In 4.0 doet het dat niet meer, dus `[eu, global]` gedraagt zich als `[eu]`. `[global]` alleen selecteert enkel de globale databrokers. Verwijder `global` als u alleen EU bedoelde; globale databrokers zijn al inbegrepen bij elke regioset, en een lege lijst betekent nog steeds iedereen.
- **1.x-configuratiebestanden en de oude naam Eraser.** 4.0 converteert een 1.x-`config.yaml` niet meer (elke 3.x-laadactie doet dat al en bewaart `config.yaml.1x.bak`), leest geen mailwachtwoord meer dat onder de oude sleutel `eraser/config-secret/v1` is verzegeld, en detecteert geen OS-planning meer die onder de naam Eraser is geïnstalleerd. Een 3.x-laadactie slaat zo'n wachtwoord zelf opnieuw op onder de huidige sleutel; lukt dat niet (alleen-lezen of met wachtwoordzin beveiligde configuratie), voer het wachtwoord dan opnieuw in bij Instellingen of met `delistd init`. Vervang een oude planning met `delistd schedule install`.
- **De gegevensmap `~/.eraser`.** 4.0 kijkt alleen in `~/.delistd`. Als de melding zegt dat uw gegevens in `~/.eraser` staan, voer dan `mv ~/.eraser ~/.delistd` uit.
- **De oude opdrachtnamen.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. De oude namen doen hetzelfde totdat 4.0 ze verwijdert; wijzig ze in uw scripts. `audit-brokers` en `validate-brokers` verdwijnen niet: ze staan alleen niet meer in `--help`.

## De hernoeming van Eraser naar Delistd

Het project is in 2.3 van Eraser naar Delistd hernoemd. Elke oude naam bleef werken gedurende 2.x. 3.0 verwijderde de opdracht `eraser`, de omgevingsvariabelen `ERASER_*` en de imagetag `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) noemt wat u moet wijzigen. Twee doorverwijzingen blijven: `eraser.drumandbytes.dev` naar `delistd.dev` (pad behouden) en de Homebrew-cask `eraser`, die de tap hernoemt naar `delistd`.

Het oude Go-modulepad `github.com/drumandbytes/eraser/cmd/eraser@latest` werkte voor 2.x nooit (Go negeert v2+-tags zonder het modulesuffix `/v2`) en installeerde onder het oude pad stilletjes v1.8.0. Gebruik `@main`, Homebrew, Docker of een release-download. Er is geen doorverwijzing voor Go-modulepaden.

Wat van naam is veranderd en hoe bestaande installaties meegaan staat in [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
