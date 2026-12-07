<!-- description: Elke Delistd-opdracht, vlag en config.yaml-sleutel: verwijderverzoeken versturen, uw inbox bewaken en de lokale webinterface draaien. -->

# Opdrachten en configuratie

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Opdrachten

Elke opdracht behalve `profile`, `add-broker` en `list-brokers` accepteert een globale `--profile <id>`; laat die weg met één profiel, en hij is verplicht zodra er meerdere zijn ([multi-profile.md](multi-profile.md)). `--config <path>` en `--brokers <path>` zijn ook globaal.

| Opdracht | Wat het doet |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | De webinterface (wat dubbelklikken op het binaire bestand uitvoert). `--listen` en `--allowed-hosts` zijn voor containers en lokale netwerken ([docker.md](docker.md)) |
| `init` | Interactieve configuratie |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Verwijderverzoeken versturen; `--manual` loopt de lijst af zodat u elk verzoek zelf verstuurt |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | De e-mails opstellen, naar stdout of als één `.eml` per broker |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Een met de hand verstuurd verzoek vastleggen |
| `monitor [--days 7] [--watch] [--reclassify]` | De inbox op reacties doorzoeken; `--reclassify` laat de classificator opnieuw over elke opgeslagen reactie lopen |
| `status [--limit 50]` / `pipeline` | Geschiedenis en statistieken; welke brokers opvolging nodig hebben |
| `confirm` / `fill` | Bevestigingslinks uit e-mails van brokers aanklikken; opt-outformulieren met een browser invullen. `DELISTD_CHROME_URL=http://host:9222` koppelt aan een bestaande Chrome ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Bewijsrapport voor een klacht bij een gegevensbeschermingsautoriteit of noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Een GDPR-klacht op grond van art. 77 opstellen per verwerkingsverantwoordelijke die de termijn heeft overschreden (of de genoemde), in de taal van de autoriteit (24 talen; `--lang en` forceert Engels). Tekstbestanden, modus 0600; alleen GDPR/UK GDPR-autoriteiten |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | De brokerlijst, zonder brokers die alleen andere landen dan dat van uw profiel afhandelen |
| `add-broker` | Een eigen broker toevoegen |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | De administratie corrigeren als een e-mail is gebounced; gebounced adressen vinden en wissen |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Controle of MX en website nog leven; `--fix` wist dode e-maildomeinen |
| `validate-brokers [file]` | Structurele controle (id's, namen, regio's, e-mailadressen, URL's; afsluitcode ongelijk aan nul bij een probleem); zonder argument worden beide ingebouwde lijsten gecontroleerd |
| `update-brokers [--check]` | De nieuwste lijst ophalen (voorwaardelijk; schrijft `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Onbemande cyclus: verstuur wat aan de beurt is voor elk profiel en doorzoek daarna de inboxen |
| `schedule install\|remove\|status` | Laat launchd of systemd elke 6 uur `auto --once` uitvoeren |
| `passphrase set\|clear` | Extra slot op opgeslagen mailwachtwoorden ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Benoemde profielen |
| `oauth login [--client-id ID] [--email ADDRESS]` | Met een apparaatcode aanmelden bij Outlook.com en dat opslaan als verzend- en inboxaccount ([outlook.md](outlook.md)); vereist een bestaande configuratie. Gebruikt de gedeelde Microsoft-app van Delistd, tenzij `--client-id`, een `client_id` in de configuratie of `DELISTD_OAUTH_CLIENT_ID` anders bepaalt |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Lokale MCP-server via stdio (experimenteel); batches van de agent goedkeuren of weergeven ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Beheerders: schrijf de gegevens waaruit de website zijn handleidingspagina's bouwt |

**Brokerlijst.** Die is in het binaire bestand ingebouwd. Voor `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` en `serve` is de volgorde: `--brokers <path>`, dan `options.broker_file`, dan `options.broker_list: verified` (de kleinere, uit registers afkomstige lijst, `data/brokers-verified.yaml`), dan `~/.delistd/brokers.yaml` (van `update-brokers`), dan de ingebouwde volledige lijst. `send --list full|verified` overschrijft `options.broker_list` voor één run. Andere opdrachten (`audit-brokers`, `guides`, `list-brokers`) gebruiken altijd de volledige lijst. `add-broker` en `cleanup-bounces` bewerken `./data/brokers.yaml` in een bronuitcheck (of het `--brokers`-bestand); een geïnstalleerde kopie schrijft uw eigen vermeldingen naar `~/.delistd/brokers.local.yaml`, samengevoegd over de gebruikte lijst (zelfde id: de uwe wint) en nooit aangeraakt door `update-brokers`. Een geïnstalleerde `cleanup-bounces --remove` (en Wissen in de webinterface) legt alleen het gebounced adres vast, in `~/.delistd/dead-emails.yaml`: elke broker waarvan het huidige e-mailadres daarin staat, wordt geladen met een leeg e-mailadres en een gedateerde notitie, en de rest van de vermelding blijft lijstupdates volgen; krijgt die broker in een latere lijst een nieuw adres, dan wordt het nieuwe gebruikt. Oudere versies kopieerden de hele gewiste vermelding naar `brokers.local.yaml`; bij het laden van de lijst worden zulke onaangeroerde kopieën omgezet in vermeldingen in `dead-emails.yaml`, en alles wat u hebt bewerkt blijft ongemoeid.

**Selectievlaggen.** `--region` en `--category` kunnen worden herhaald of kommagescheiden worden opgegeven bij `send`, `draft`, `mark-sent`, `list-brokers` en `audit-brokers` (waarden binnen één vlag zijn OF, tussen vlaggen EN); `send` accepteert ook `--broker` en `--exclude`. `--status eligible` (de standaard) betekent nooit verstuurd, mislukt, of laatste succes minstens 25 dagen geleden.

**Automatisering.** `auto --once` voert één cyclus uit; zonder die vlag herhaalt `auto` zich elke `--every` (minimaal 1h) op de voorgrond en weigert te starten zolang de OS-taak is geïnstalleerd. `schedule install` schrijft een launchd-agent (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, uitvoer in `auto.log` naast de configuratie) of een systemd-gebruikerstimer (`delistd-auto.timer`, uitvoer in het journal) die `auto --once --config <abs path>` uitvoert om 00:07, 06:07, 12:07 en 18:07; gemiste momenten worden uitgevoerd bij het ontwaken. Het is elke 6 uur, niet dagelijks, omdat `daily_send_limit` een voortschrijdend venster van 24 uur is: een run precies 24 uur later zou de limiet nog opgebruikt vinden. Alle modi delen `auto.lock` in de configuratiemap, zodat cycli elkaar nooit overlappen, en schrijven het laatste resultaat naar `auto-state.json` (getoond door `schedule status`).

De kaart Instellingen → Automatisering van de webinterface doet hetzelfde zonder terminal: de OS-taak installeren of verwijderen, de ingebouwde planner inschakelen (`schedule.enabled`: zolang `serve` open is, voert die elke 6 uur `auto --once` uit als kindproces), of nu een cyclus uitvoeren. Dit geldt voor elk profiel. "Naar alle verzenden" weigert zolang een cyclus de lock vasthoudt, en een taak die door de daglimiet is gepauzeerd en bij het opstarten wordt hervat, slaat brokers over die zijn verstuurd sinds de pauze.

**Equivalenten in de webinterface.** `export` is Geschiedenis → Bewijs exporteren; `complaint` is Geschiedenis → Klachtbrieven (een .zip, dezelfde taalregels); `mark-bounced` is de link "gebounced?" naast een status Verzonden bij Databrokers; `update-brokers` is Instellingen → Brokerlijst (het herlaadt ook de lijst van de draaiende server); `add-broker` is Databrokers → + Broker toevoegen. Onderhoud van de gedeelde lijst (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) en browserautomatisering (`fill`, `confirm`) blijven alleen in de CLI. De volledige toewijzing: [ui-cli-parity.md](ui-cli-parity.md).

## Configuratie

`delistd mcp` deelt de configuratie, brokerlijst, profielen en geschiedenis van de webinterface; batches starten pas nadat u ze goedkeurt ([mcp.md](mcp.md)). Het is experimenteel en valt buiten het stabiliteitscontract ([stability.md](stability.md)).

De gebruikersconfiguratie staat in `~/.delistd/config.yaml` (zie `config.example.yaml` voor het volledige schema). Belangrijkste secties:

- `profiles`: één vermelding per persoon: `id` (stabiel, opgeslagen in de geschiedenis, `default` voor het profiel dat `delistd init` aanmaakt) + naam/adres/e-mailadres + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` om dossiers te vangen die onder oude identiteiten zijn geïndexeerd (te bewerken in `delistd init` / `delistd profile edit` en in het profielformulier van de webinterface, één per regel). Elke vermelding kan een eigen `mail.email`/`mail.inbox` instellen om via een apart account te versturen/bewaken in plaats van de gedeelde blokken hieronder; zie [multi-profile.md](multi-profile.md). `passphrase_protected` (bovenste niveau) wordt gezet door `delistd passphrase set` en markeert mailwachtwoorden als met een wachtzin beveiligd. `country` is een ISO 3166-1 alpha-2-code (`init` en het webformulier accepteren een naam en slaan de code op). Een 1.x-configuratie (blok `profile:` op het bovenste niveau, land als vrije tekst, `email.provider`) wordt bij het eerste laden gemigreerd en het origineel wordt bewaard met leeggemaakte wachtwoorden
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS staat standaard aan: poort 465 = impliciete TLS, elke andere poort = verplichte STARTTLS; `use_tls: false` wordt alleen geaccepteerd zonder gebruikersnaam (een lokaal relay). Loopback-hosts (Proton Mail Bridge) slaan certificaatverificatie over. `provider:` is optioneel (alleen `smtp` wordt geaccepteerd). Installatiepresets staan in `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, of `custom` om uw eigen `custom_template`-tekst te gebruiken: Go-sjabloon met de ingebouwde velden, optionele eerste regel `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (pad naar uw eigen lijst), `regions`, `excluded_brokers`, `excluded_categories` (sla elke broker in een categorie over, bijvoorbeeld `requires-id`), `send_mode` (`manual` = Delistd verstuurt nooit; opstellen met `draft` / `send --manual`, vastleggen met `mark-sent`; geen `email:`-blok nodig)
- `email.smtp` / `inbox` accepteren voor Outlook.com ook `auth: oauth2` en `client_id`, geschreven door `delistd oauth login` (het refresh token wordt versleuteld bewaard in `password`). Zie [outlook.md](outlook.md)
- `inbox`: IMAP-instellingen (`provider` = een preset-id die `server`/`port` invult, of stel ze rechtstreeks in; 993 = TLS, andere poorten = STARTTLS), voor `monitor`/`pipeline`/de inboxscan van de webinterface. Standaard gedeeld door elk profiel dat geen eigen `mail.inbox`-override instelt (zie [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` doorzoekt in één run elke afzonderlijke inbox, de scan/herscan van de webinterface alleen de eigen inbox van het actieve profiel
- `pipeline`: instellingen voor browserautomatisering voor `fill`
- `schedule`: `enabled: true` laat een draaiende `delistd serve` elke 6 uur een geautomatiseerde cyclus uitvoeren (de terugvaloptie in de app wanneer de OS-taak van `schedule install` niet is ingesteld; genegeerd zolang die er is). Ook in te stellen via de kaart Instellingen → Automatisering van de webinterface
