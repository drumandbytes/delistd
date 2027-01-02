<!-- description: Så hanterar du datamäklares svar på dina raderingsbegäranden: bekräftelser, ID-kontroller, avslag och vad Delistd klassificerar automatiskt. -->

# Hantera mäklarsvar

Vad du gör när en datamäklare svarar på en raderingsbegäran. De flesta svar kräver
ingen ändring i repot; de som gör det är fakta på mäklarnivå, som registreras i `data/brokers.yaml`.

## Hur svar når dig

Svar landar i den brevlåda du skickade från. `delistd monitor` hämtar e-post från
mäklardomäner över IMAP, klassificerar varje mejl (`internal/inbox/classify.go`) och skriver
historik- och pipeline-raderna; `delistd pipeline` visar vad som fortfarande kräver en människa.
Att läsa inkorgen för hand är samma jobb utan skrivningarna till databasen.

Status per begäran (skickad, kvitterad, bekräftad, försenad) finns i din brevlåda och i
SQLite-historiken; inte i det här repot. Bara fakta om *själva mäklaren* hamnar i
`data/brokers.yaml`. Se [EU-NOTES.md](../EU-NOTES.md) för varför det inte finns någon
fil för granskningsstatus här.

**Overifierade avsändare.** Headern `From` kan förfalskas, så ett svar som läses som lyckat eller "Inga uppgifter lagras" litas på bara när den mottagande servern intygat avsändaren (`dmarc=pass`, eller `dkim=pass` för avsändarens domän) eller svaret citerar `Message-ID` från ett mejl som Delistd skickat till den mäklaren. Annars hålls det kvar: det sparas med "Behöver granskas" och säkerheten begränsad till 0,5, utan att begärans status ändras; sidan Flöde visar det så att du kan läsa det. Headern `Authentication-Results` godtas bara när dess authserv-id matchar inkorgsvärdens domän, en känd leverantör eller `inbox.auth_server_id`, och DKIM måste vara signerad av avsändarens domän (`header.d`; `header.i` bara som reserv; relaxed alignment). Post utan någon betrodd header räknas som overifierad, inte som förfalskad. "Markera som granskad" tar bort flaggan och tillämpar statusen för ett svar om lyckad radering eller inga uppgifter; ett granskat svar flaggas inte igen av en omskanning eller `monitor --reclassify`. Studsmeddelanden får samma kontroll, och en studs som citerar ett `Message-ID` som Delistd skickat räknas också som verifierad; alla andra för en riktig mäklaradress rapporteras som overifierade och rensas bara med `bounces clear --include-unverified`. Svarets sida och `delistd pipeline replies` visar varför avsändaren inte är verifierad.

**Ange ett svars typ själv.** När klassificeraren inte kan avgöra vad ett svar betyder ("We do not hold any personal data about you", "The data related to the details you provided has been deleted"), öppna det från Behöver granskas och använd "Ange typen själv" på granskningssidan: completed, no data held, form required, confirmation required eller rejected. Typen sparas med full säkerhet, flaggorna tas bort, en omskanning eller `delistd monitor --reclassify` lämnar den ifred, och mäklarens senaste begäran flyttas till motsvarande steg, precis som om svaret hade kommit in klassificerat så (ett svar som är äldre än det senaste utskicket lämnar steget orört). I CLI gör du samma sak med `delistd pipeline replies --needs-review` för att lista dem och `delistd pipeline review <id> [--type t]` för att avgöra ett.

**Uppföljningsbrev.** Med `options.followup` påslaget får en mäklare som inte har svarat alls efter fristen ett uppföljningsbrev (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`) vid nästa utskick; det visas i historiken och i underlagsrapporten under det mallnamnet. Varje svar, även en studs eller ett oklassificerat svar, gör att nästa utskick åter blir en vanlig begäran, så klassificera svaren före nästa cykel. En mäklare som fortfarande är tyst efter sitt uppföljningsbrev tillfrågas inte igen förrän efter `resend_after_days`; utarbeta i stället ett klagomål med `delistd complaint`.

**Minimala brev.** Med `options.minimal_details` påslaget innehåller breven bara namn, e-postadress och land, så räkna med fler svar av typen "vi behöver mer information för att hitta dig". Besvara dem för hand med de extra uppgifter som mäklaren ber om; det är den avsedda avvägningen, inte ett fel hos mäklaren.

**Svar från en annan domän.** Ett svar matchas mot en mäklare först på avsändarens domän, sedan på en underdomän till den (`mg.mailer.intelius.com` för `intelius.com`). Den närmaste indexerade överordnade domänen vinner, och delade plattformar som `hubspot.com` äger inga underdomäner.

En integritetsplattform eller helpdesk (OneTrust, Zendesk, Jira) som svarar från sin egen domän matchas via det `Message-ID` som den citerar i `In-Reply-To` eller `References`: mäklaren är den vars begäran bar det id:t. Det citerade id:t är sättet svaret hittades på, så ett svar om lyckad radering eller "Inga uppgifter lagras" från en sådan avsändare behöver fortfarande ett godkänt `dmarc`- eller `dkim`-resultat, annars hålls det kvar för granskning.

När inget av det matchar listar `delistd monitor --unmatched` nyligen inkommen e-post som ser ut som ett svar (en integritetsplattforms domän eller en ämnesrad som rör integritet), och `delistd monitor --attach <message-id> --broker <id>` lägger ett av dem under den mäklare du anger. Du har läst det, så det räknas som intygat, och dess eget `Message-ID` sparas så att plattformens nästa svar i den tråden matchar av sig självt. Ingenting sparas förrän du kopplar det.

Fortfarande utan matchning: ett svar från en annan domän som inte citerar något av vårt (många ärendesystem skickar sin första kvittens som en ny tråd), och ett svar på en begäran utan sparat `Message-ID`, till exempel en som markerats som skickad för hand.

**Vilken profil får ett svar.** När flera profiler delar en brevlåda läggs ett svar under den profil vars mejl bar den `Message-ID` som svaret citerar (`In-Reply-To` eller `References`). Ett svar som inte citerar någon går till den profil som senast mejlade den mäklaren.

**Anslutningsgränser.** `monitor` ger varje inkorg 30 sekunder att ansluta, 60 sekunder per IMAP-kommando och 5 minuter totalt, så att en hängd server inte kan stoppa en skanning.

När du har åtgärdat ett svar, flytta det ut ur inkorgen (Papperskorgen går bra: det är
reversibelt, och inget här tömmer papperskorgen).

## Svar → åtgärd

Klassificeringarna motsvarar `ResponseType` i `internal/inbox/response.go`.

| Svaret säger | Typ | Åtgärd |
|---|---|---|
| Radering klar / undertryckt / "vi har inte längre dina uppgifter" | `success` | ingen: arkivera mejlet |
| "Ingen post / ingen matchning för dig" från en genuin mäklare | `no_data_held` (Inga uppgifter lagras) | ingen: de är fortfarande en riktig mäklare, en framtida omskrapning kan lista dig igen |
| "Vi är ingen datamäklare" / "endast B2B, utanför omfattningen" | `rejected` | kontrollera företagets integritetspolicy. Om det inte har uppgifter om andra än sina egna kunder: ta bort posten från `data/brokers.yaml`, kontrollera sedan antalsgolvet (nedan). Om det bara har personer i deras yrkesroll: sätt `b2b: true` och lägg till en daterad anteckning. Om ett B2B-företag ber att få tas bort från listan: ta bort det och notera det i [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| "Vi behandlar inte detta via e-post - använd vårt webbformulär / vår portal" | `form_required` | sätt `email: ""`, sätt/uppdatera `opt_out_url` till formuläret de anger, lägg till en daterad `notes:`-rad |
| "Vi har bara uppgifter om land X; sluta skicka begäranden till oss från andra håll" | - | sätt `countries: [XX]` (ISO-kod) och lägg till en daterad `notes:`-rad; ta i stället bort posten om de ber om borttagning |
| Agerar inte utan en statlig ID-handling | - | neka först med `delistd pipeline refuse-id <id> --send` (begäranden enligt GDPR och UK GDPR). Om de står fast vid kravet: sätt `category: requires-id`, lägg till en daterad `notes:`-rad (användare utesluter den kategorin i bulk) |
| Bekräftelse- / identitetslänk att klicka på | `confirmation_required` | klicka på den (eller kör `delistd confirm`): ingen dataändring. `confirm` öppnar bara `https`-länkar på mäklarens egen domän |
| "Vi har bara mobila reklam-ID:n; skicka ditt MAID / IDFA / AAID" | vilken som helst (en flagga, inte en typ) | Flaggas "Ber om ett reklam-ID". Svara med `delistd pipeline reply-adid <id> [--label phone] --send` eller rutan "Svara med reklam-ID" på granskningssidan. ID:t hämtas från profilens `advertising_ids` och skickas en gång, till mäklarens egen adress. Lägg det aldrig i en mall för begäran eller i `notes:`. Svar som sparats tidigare får flaggan efter `delistd monitor --reclassify` |
| Studs / död adress | `bounced` | `delistd bounces mark <id>`, eller sätt `email: ""` + daterad anteckning för hand. Ta aldrig bort en riktig mäklare på grund av en studs: `MarkEmailUnreachable` i `internal/broker/broker.go` finns så att posten överlever till en senare fungerande adress |
| Vägrar med hänvisning till ett verkligt lagstadgat undantag (FCRA / GLBA / DPPA), genuin återvändsgränd | `rejected` | sätt `email: ""`, lägg till en daterad `notes:`-rad som anger grunden; behåll raden (se posten `goodhire`) |

Ett `no_data_held`-svar kräver ingen åtgärd, men kontrollera det först: begäran flyttas till "Inga uppgifter lagras" bara när svaret är säkert (minst 0,7) och inte flaggat för granskning. Ämnesrader som "not found" eller "no record" räknas inte som avslag i sig; brödtexten avgör. Använd åtgärden "Klassificera om" (`monitor --reclassify`) på ett äldre svar som fortfarande visar `rejected` och läses som ingen post. Villkorliga svar och begäranden om identitetsverifiering kräver fortfarande granskning.

Omklassificering arbetar utifrån den lagrade texten, utan att hämta e-post. Den löser den aktuella begäran och ersatt väntande arbete bara när det senaste svaret är säkert, och behåller nyare begäranden och uppgifter, slutfört eller överhoppat arbete, manuell pipeline-framsteg, originalmeddelandena och uppgiftsanteckningarna.

"Ta bort posten" kontra "töm e-postadressen" är en bedömningsfråga: ta bort när
företaget genuint inte är en mäklare och det inte finns något att återkomma till; töm + anteckna
när de är en mäklare som du bara inte når via e-post, eller en återvändsgränd värd att minnas.

## Redigera `data/brokers.yaml`

- **Daterade anteckningar**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Lägg till i en befintlig anteckning i stället för att ersätta dess historik.
- **Commits**: en posts förändring per commit där det är praktiskt, med omfattningen `fix(brokers):` eller `chore(brokers):`. Conventional Commits; release-please läser dem.
- **Genererade filer**: `site/data/brokers.json` och `site/data/guides.json` skapas av `delistd guides` och är git-ignorerade; Hugo bygger guidesidorna av dem (`site/content/brokers/_content.gotmpl`). Generera inte om dem för en dataändring.
- **Antalsgolv**: efter varje tillägg/borttagning, kör `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, webbplatsen och webbens installationssida påstår alla "1,400+": håll det verkliga antalet vid eller över 1 400 eller rätta alla ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker`-CI misslyckas också under `MinSaneBrokerCount` (200).
