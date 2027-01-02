<!-- description: Hoe u omgaat met reacties van databrokers op uw verwijderverzoeken: bevestigingen, identiteitscontroles, weigeringen en wat Delistd automatisch classificeert. -->

# Brokerreacties afhandelen

Wat u doet als een databroker een verwijderverzoek beantwoordt. De meeste reacties vragen geen wijziging in de repo; de reacties die dat wel doen, zijn feiten over de broker zelf, vastgelegd in `data/brokers.yaml`.

## Hoe reacties bij u aankomen

Reacties komen terecht in de mailbox waarvandaan u hebt verstuurd. `delistd monitor` haalt e-mail van brokerdomeinen op via IMAP, classificeert elke e-mail (`internal/inbox/classify.go`) en schrijft de rijen voor geschiedenis en pipeline; `delistd pipeline` toont wat nog een mens nodig heeft. De inbox met de hand lezen is hetzelfde werk zonder de schrijfacties naar de database.

De status per verzoek (verstuurd, ontvangstbevestigd, bevestigd, te laat) leeft in uw mailbox en de SQLite-geschiedenis; niet in deze repo. Alleen feiten over de *broker zelf* gaan in `data/brokers.yaml`. Zie [EU-NOTES.md](../EU-NOTES.md) voor waarom hier geen bestand met beoordelingsstatus is.

**Niet-geverifieerde afzenders.** De header `From` kan vervalst zijn, dus een reactie die klinkt als succes of "geen gegevens in bezit" wordt alleen vertrouwd als de ontvangende server voor de afzender instond (`dmarc=pass`, of `dkim=pass` voor het domein van de afzender) of de reactie het `Message-ID` citeert van een e-mail die Delistd naar die broker stuurde. Anders wordt de reactie vastgehouden: opgeslagen met "Controle nodig" en een betrouwbaarheid begrensd op 0,5, zonder wijziging van de status van het verzoek; de pagina **Pipeline** toont de reactie zodat u die kunt lezen. De header `Authentication-Results` wordt alleen geloofd als de authserv-id overeenkomt met het domein van de inboxhost, een bekende provider of `inbox.auth_server_id`, en DKIM moet zijn ondertekend door het domein van de afzender (`header.d`; `header.i` alleen als terugvaloptie; relaxed alignment). Mail zonder vertrouwde header telt als niet-geverifieerd, niet als vervalst. "Markeren als beoordeeld" haalt de markering weg en past, bij een succes- of geen-gegevens-reactie, de status toe; een beoordeelde reactie wordt door een nieuwe scan of `monitor --reclassify` niet opnieuw gemarkeerd. Bounce-meldingen krijgen dezelfde controle, en een bounce die een door Delistd verstuurd `Message-ID` citeert telt ook als geverifieerd; elke andere voor een echt brokeradres wordt als niet-geverifieerd gemeld en alleen gewist met `bounces clear --include-unverified`. De pagina van het antwoord en `delistd pipeline replies` vermelden waarom de afzender niet is geverifieerd.

**Zelf het type van een reactie instellen.** Als de classificator niet kan bepalen wat een reactie betekent ("We do not hold any personal data about you", "The data related to the details you provided has been deleted"), open die dan vanuit Controle nodig en gebruik "Stel het type zelf in" op de controlepagina: voltooid, geen gegevens in bezit, formulier vereist, bevestiging vereist of afgewezen. Het type wordt met volledige betrouwbaarheid opgeslagen, de markeringen verdwijnen, een nieuwe scan of `delistd monitor --reclassify` laat het ongemoeid, en het laatste verzoek aan de broker gaat naar de bijbehorende fase, net alsof de reactie zo geclassificeerd was binnengekomen (een reactie die ouder is dan de laatste verzending laat de fase ongemoeid). De CLI doet hetzelfde met `delistd pipeline replies --needs-review` om ze te tonen en `delistd pipeline review <id> [--type t]` om er een af te handelen.

**Herinneringsbrieven.** Met `options.followup` aan krijgt een broker die na de termijn helemaal niet heeft gereageerd bij de volgende verzending een herinneringsbrief (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`); die staat in de geschiedenis en het bewijsrapport onder die sjabloonnaam. Elke reactie, ook een bounce of een niet-geclassificeerde, maakt van de volgende verzending weer een gewoon verzoek, dus classificeer reacties vóór de volgende cyclus. Een broker die na de herinnering nog steeds zwijgt, wordt pas na `resend_after_days` opnieuw aangeschreven; stel in plaats daarvan een klacht op met `delistd complaint`.

**Minimale brieven.** Met `options.minimal_details` aan bevatten brieven alleen naam, e-mailadres en land, dus reken op meer reacties als "we hebben meer informatie nodig om u te vinden". Beantwoord die met de hand met de extra gegevens waar de broker om vraagt; dat is de bedoelde afweging, geen fout van de broker.

**Reacties vanaf een ander domein.** Een reactie wordt eerst aan een broker gekoppeld via het domein van de afzender, daarna via een subdomein daarvan (`mg.mailer.intelius.com` voor `intelius.com`). Het dichtstbijzijnde geïndexeerde bovenliggende domein wint, en gedeelde platforms zoals `hubspot.com` bezitten geen subdomeinen.

Een privacyplatform of helpdesk (OneTrust, Zendesk, Jira) dat vanaf zijn eigen domein antwoordt, wordt gekoppeld via het `Message-ID` dat het citeert in `In-Reply-To` of `References`: de broker is degene wiens verzoek die id droeg. De geciteerde id is de manier waarop de reactie is gevonden, dus een succes of "geen gegevens in bezit" van zo'n afzender heeft nog steeds een geslaagd `dmarc`- of `dkim`-resultaat nodig, anders wordt de reactie vastgehouden voor controle.

Als niets daarvan past, toont `delistd monitor --unmatched` recente mail die op een reactie lijkt (het domein van een privacyplatform of een onderwerp dat over privacy lijkt te gaan), en deelt `delistd monitor --attach <message-id> --broker <id>` er een in bij de broker die u noemt. U leest de mail zelf, dus die telt als vertrouwd, en het eigen `Message-ID` ervan wordt bewaard zodat de volgende reactie van het platform in die thread vanzelf wordt gekoppeld. Er wordt niets opgeslagen totdat u koppelt.

Nog steeds niet gekoppeld: een reactie vanaf een ander domein die niets van ons citeert (veel ticketsystemen sturen hun eerste ontvangstbevestiging als nieuwe thread), en een reactie op een verzoek zonder opgeslagen `Message-ID`, zoals een verzoek dat als met de hand verzonden is gemarkeerd.

**Welk profiel een reactie krijgt.** Als meerdere profielen een mailbox delen, wordt een reactie ingedeeld bij het profiel waarvan de e-mail het geciteerde `Message-ID` droeg (`In-Reply-To` of `References`). Een reactie die niets citeert, gaat naar het profiel dat die broker het laatst heeft gemaild.

**Verbindingslimieten.** `monitor` geeft elke inbox 30 seconden om te verbinden, 60 seconden per IMAP-opdracht en in totaal 5 minuten, zodat een vastgelopen server een scan niet kan blokkeren.

Zodra u een reactie hebt afgehandeld, verplaats hem dan uit de inbox (de prullenbak is prima: dat is omkeerbaar, en niets hier leegt de prullenbak).

## Reactie → actie

De classificaties komen overeen met `ResponseType` in `internal/inbox/response.go`.

| De reactie zegt | Type | Actie |
|---|---|---|
| Verwijdering gedaan / onderdrukt / "wij bewaren uw gegevens niet meer" | `success` | geen: archiveer de e-mail |
| "Geen dossier / geen match voor u" van een echte broker | `no_data_held` (Geen gegevens in bezit) | geen: het blijft een echte broker, een latere scrape kan u opnieuw opnemen |
| "Wij zijn geen databroker" / "alleen B2B, buiten bereik" | `rejected` | controleer de privacyverklaring. Als het bedrijf geen gegevens heeft van mensen buiten de eigen klanten: verwijder de vermelding uit `data/brokers.yaml` en controleer dan de ondergrens van het aantal (hieronder). Als het mensen alleen in hun zakelijke rol bewaart: stel `b2b: true` in en voeg een gedateerde notitie toe. Als een B2B-bedrijf van de lijst wil: verwijder het en leg het vast in [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| "Wij verwerken dit niet per e-mail - gebruik ons webformulier / portaal" | `form_required` | zet `email: ""`, stel `opt_out_url` in of ververs het naar het formulier dat ze noemen en voeg een gedateerde `notes:`-regel toe |
| "Wij bewaren alleen gegevens voor land X; stop met het sturen van verzoeken van elders" | - | zet `countries: [XX]` (ISO-code) en voeg een gedateerde `notes:`-regel toe; verwijder de vermelding in plaats daarvan als ze om verwijdering vragen |
| Handelt niet zonder een overheidsidentiteitsbewijs | - | weiger eerst met `delistd pipeline refuse-id <id> --send` (verzoeken op grond van de AVG en de UK GDPR). Als ze blijven aandringen: zet `category: requires-id`, voeg een gedateerde `notes:`-regel toe (gebruikers sluiten deze categorie in bulk uit) |
| Bevestigings- / identiteitslink om op te klikken | `confirmation_required` | klik erop (of voer `delistd confirm` uit): geen wijziging in de gegevens. `confirm` opent alleen `https`-links op het eigen domein van de broker |
| "Wij bewaren alleen mobiele advertentie-ID's; stuur uw MAID / IDFA / AAID" | elk type (een markering, geen type) | Gemarkeerd als "Vraagt om een advertentie-ID". Antwoord met `delistd pipeline reply-adid <id> [--label phone] --send` of het vak "Antwoorden met advertentie-ID" op de controlepagina. De ID komt uit `advertising_ids` van het profiel en gaat één keer naar het eigen adres van de broker. Zet hem nooit in een verzoeksjabloon of in `notes:`. Eerder opgeslagen reacties krijgen de markering na `delistd monitor --reclassify` |
| Bounce / dood adres | `bounced` | `delistd bounces mark <id>`, of zet met de hand `email: ""` + gedateerde notitie. Verwijder nooit een echte broker vanwege een bounce: `MarkEmailUnreachable` in `internal/broker/broker.go` bestaat zodat het dossier behouden blijft voor een later werkend adres |
| Weigert op grond van een echte wettelijke uitzondering (FCRA / GLBA / DPPA), echte doodlopende weg | `rejected` | zet `email: ""`, voeg een gedateerde `notes:`-regel toe met de grondslag; behoud de rij (zie de vermelding `goodhire`) |

Een reactie `no_data_held` vraagt geen actie, maar controleer hem eerst: het verzoek gaat pas naar "Geen gegevens in bezit" als de reactie zeker is (minstens 0,7) en niet is gemarkeerd voor controle. Onderwerpregels als "not found" of "no record" tellen op zichzelf niet als weigering; de tekst beslist. Gebruik de actie herclassificeren (`monitor --reclassify`) op een oudere reactie die nog `rejected` toont en leest als geen-dossier. Voorwaardelijke reacties en verzoeken om identiteitsverificatie vragen nog steeds controle.

Herclassificeren werkt vanuit de opgeslagen tekst, zonder e-mail op te halen. Het sluit het huidige verzoek en vervangen openstaand werk alleen af als de laatste reactie zeker is, en behoudt nieuwere verzoeken en taken, voltooid of overgeslagen werk, handmatige pipelinevoortgang, de oorspronkelijke berichten en de taaknotities.

"De vermelding verwijderen" versus "het e-mailadres leegmaken" is een afweging: verwijder als het bedrijf echt geen broker is en er niets is om op terug te komen; leegmaken + notitie als ze een broker zijn die u alleen niet per e-mail kunt bereiken, of een doodlopende weg die het onthouden waard is.

## `data/brokers.yaml` bewerken

- **Gedateerde notities**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Voeg toe aan een bestaande notitie in plaats van de geschiedenis ervan te vervangen.
- **Commits**: waar praktisch de wijziging van één vermelding per commit, met scope `fix(brokers):` of `chore(brokers):`. Conventional Commits; release-please leest ze.
- **Gegenereerde bestanden**: `site/data/brokers.json` en `site/data/guides.json` worden geproduceerd door `delistd guides` en staan in .gitignore; Hugo bouwt de handleidingspagina's ervan (`site/content/brokers/_content.gotmpl`). Regenereer ze niet voor een gegevenswijziging.
- **Ondergrens van het aantal**: voer na elke toevoeging of verwijdering `grep -c '^    - id:' data/brokers.yaml` uit. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, de website en de installatiepagina van de webinterface beweren "1.400+": houd het werkelijke aantal op of boven 1.400 of corrigeer ze allemaal ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI faalt ook onder `MinSaneBrokerCount` (200).
