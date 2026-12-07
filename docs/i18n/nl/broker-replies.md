<!-- description: Hoe u omgaat met reacties van databrokers op uw verwijderverzoeken: bevestigingen, identiteitscontroles, weigeringen en wat Delistd automatisch classificeert. -->

# Brokerreacties afhandelen

Wat u doet als een databroker een verwijderverzoek beantwoordt. De meeste reacties vragen geen wijziging in de repo; de reacties die dat wel doen, zijn feiten over de broker zelf, vastgelegd in `data/brokers.yaml`.

## Hoe reacties bij u aankomen

Reacties komen terecht in de mailbox waarvandaan u hebt verstuurd. `delistd monitor` haalt e-mail van brokerdomeinen op via IMAP, classificeert elke e-mail (`internal/inbox/classify.go`) en schrijft de rijen voor geschiedenis en pipeline; `delistd pipeline` toont wat nog een mens nodig heeft. De inbox met de hand lezen is hetzelfde werk zonder de schrijfacties naar de database.

De status per verzoek (verstuurd, ontvangstbevestigd, bevestigd, te laat) leeft in uw mailbox en de SQLite-geschiedenis; niet in deze repo. Alleen feiten over de *broker zelf* gaan in `data/brokers.yaml`. Zie [EU-NOTES.md](../EU-NOTES.md) voor waarom hier geen bestand met beoordelingsstatus is.

Zodra u een reactie hebt afgehandeld, verplaats hem dan uit de inbox (de prullenbak is prima: dat is omkeerbaar, en niets hier leegt de prullenbak).

## Reactie → actie

De classificaties komen overeen met `ResponseType` in `internal/inbox/response.go`.

| De reactie zegt | Type | Actie |
|---|---|---|
| Verwijdering gedaan / onderdrukt / "wij bewaren uw gegevens niet meer" | `success` | geen: archiveer de e-mail |
| "Geen dossier / geen match voor u" van een echte broker | `no_data_held` (Geen gegevens aanwezig) | geen: het blijft een echte broker, een latere scrape kan u opnieuw opnemen |
| "Wij zijn geen databroker" / "alleen B2B, buiten bereik" | `rejected` | verwijder de vermelding uit `data/brokers.yaml` en controleer dan de ondergrens van het aantal (hieronder) |
| "Wij verwerken dit niet per e-mail - gebruik ons webformulier / portaal" | `form_required` | zet `email: ""`, stel `opt_out_url` in of ververs het naar het formulier dat ze noemen en voeg een gedateerde `notes:`-regel toe |
| "Wij bewaren alleen gegevens voor land X; stop met het sturen van verzoeken van elders" | - | zet `countries: [XX]` (ISO-code) en voeg een gedateerde `notes:`-regel toe; verwijder de vermelding in plaats daarvan als ze om verwijdering vragen |
| Handelt niet zonder een overheidsidentiteitsbewijs | - | zet `category: requires-id`, voeg een gedateerde `notes:`-regel toe (gebruikers sluiten deze categorie in bulk uit) |
| Bevestigings- / identiteitslink om op te klikken | `confirmation_required` | klik erop (of voer `delistd confirm` uit): geen wijziging in de gegevens |
| Bounce / dood adres | `bounced` | `delistd mark-bounced <id>`, of zet met de hand `email: ""` + gedateerde notitie. Verwijder nooit een echte broker vanwege een bounce: `MarkEmailUnreachable` in `internal/broker/broker.go` bestaat zodat het dossier behouden blijft voor een later werkend adres |
| Weigert op grond van een echte wettelijke uitzondering (FCRA / GLBA / DPPA), echte doodlopende weg | `rejected` | zet `email: ""`, voeg een gedateerde `notes:`-regel toe met de grondslag; behoud de rij (zie de vermelding `goodhire`) |

Een reactie `no_data_held` vraagt geen actie, maar controleer hem eerst: het verzoek gaat pas naar "Geen gegevens aanwezig" als de reactie zeker is (minstens 0,7) en niet is gemarkeerd voor controle. Onderwerpregels als "not found" of "no record" tellen op zichzelf niet als weigering; de tekst beslist. Gebruik de actie herclassificeren (`monitor --reclassify`) op een oudere reactie die nog `rejected` toont en leest als geen-dossier. Voorwaardelijke reacties en verzoeken om identiteitsverificatie vragen nog steeds controle.

Herclassificeren werkt vanuit de opgeslagen tekst, zonder e-mail op te halen. Het sluit het huidige verzoek en vervangen openstaand werk alleen af als de laatste reactie zeker is, en behoudt nieuwere verzoeken en taken, voltooid of overgeslagen werk, handmatige pipelinevoortgang, de oorspronkelijke berichten en de taaknotities.

"De vermelding verwijderen" versus "het e-mailadres leegmaken" is een afweging: verwijder als het bedrijf echt geen broker is en er niets is om op terug te komen; leegmaken + notitie als ze een broker zijn die u alleen niet per e-mail kunt bereiken, of een doodlopende weg die het onthouden waard is.

## `data/brokers.yaml` bewerken

- **Gedateerde notities**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Voeg toe aan een bestaande notitie in plaats van de geschiedenis ervan te vervangen.
- **Commits**: waar praktisch de wijziging van één vermelding per commit, met scope `fix(brokers):` of `chore(brokers):`. Conventional Commits; release-please leest ze.
- **Gegenereerde bestanden**: `site/data/brokers.json` en `site/data/guides.json` worden geproduceerd door `delistd guides` en staan in .gitignore; Hugo bouwt de handleidingspagina's ervan (`site/content/brokers/_content.gotmpl`). Regenereer ze niet voor een gegevenswijziging.
- **Ondergrens van het aantal**: voer na elke toevoeging of verwijdering `grep -c '^    - id:' data/brokers.yaml` uit. `README.md`, `docs/architecture.md` en `EU-NOTES.md` beweren allemaal "1.000+": houd het werkelijke aantal op of boven 1.000 of corrigeer die documenten. `internal/broker` CI faalt ook onder `MinSaneBrokerCount` (200).
