<!-- description: Så hanterar du databrokers svar på dina raderingsbegäranden: bekräftelser, ID-kontroller, avslag och vad Delistd klassificerar automatiskt. -->

# Hantera brokersvar

Vad du gör när en databroker svarar på en raderingsbegäran. De flesta svar kräver
ingen ändring i repot; de som gör det är fakta på brokernivå, som registreras i `data/brokers.yaml`.

## Hur svar når dig

Svar landar i den brevlåda du skickade från. `delistd monitor` hämtar e-post från
brokerdomäner över IMAP, klassificerar varje mejl (`internal/inbox/classify.go`) och skriver
historik- och pipeline-raderna; `delistd pipeline` visar vad som fortfarande kräver en människa.
Att läsa inkorgen för hand är samma jobb utan skrivningarna till databasen.

Status per begäran (skickad, bekräftad, mottagen, försenad) finns i din brevlåda och i
SQLite-historiken; inte i det här repot. Bara fakta om *själva brokern* hamnar i
`data/brokers.yaml`. Se [EU-NOTES.md](../EU-NOTES.md) för varför det inte finns någon
fil för granskningsstatus här.

**Overifierade avsändare.** Headern `From` kan förfalskas, så ett svar som läses som lyckat eller "inga data lagras" litas på bara när den mottagande servern intygat avsändaren (`dmarc=pass`, eller `dkim=pass` för avsändarens domän) eller svaret citerar `Message-ID` från ett mejl som Delistd skickat till den brokern. Annars lagras det, markeras "needs review" med säkerhet begränsad till 0,5, och flyttar inte fram pipeline-steget; sidan Pipeline visar det så att du kan läsa det. Post utan headern `Authentication-Results` räknas som overifierad, inte som förfalskad. Studsmeddelanden får samma kontroll: ett för en riktig brokeradress utan godkänt DMARC- eller DKIM-resultat rapporteras som overifierat och rensas aldrig automatiskt.

**Vilken profil får ett svar.** När flera profiler delar en brevlåda läggs ett svar under den profil vars mejl bar den `Message-ID` som svaret citerar (`In-Reply-To` eller `References`). Ett svar som inte citerar någon går till den profil som senast mejlade den brokern.

**Anslutningsgränser.** `monitor` ger varje inkorg 30 sekunder att ansluta, 60 sekunder per IMAP-kommando och 5 minuter totalt, så att en hängd server inte kan stoppa en skanning.

När du har åtgärdat ett svar, flytta det ut ur inkorgen (Papperskorgen går bra: det är
reversibelt, och inget här tömmer papperskorgen).

## Svar → åtgärd

Klassificeringarna motsvarar `ResponseType` i `internal/inbox/response.go`.

| Svaret säger | Typ | Åtgärd |
|---|---|---|
| Radering klar / undertryckt / "vi har inte längre dina uppgifter" | `success` | ingen: arkivera mejlet |
| "Ingen post / ingen matchning för dig" från en genuin broker | `no_data_held` (No data held) | ingen: de är fortfarande en riktig broker, en framtida omskrapning kan lista dig igen |
| "Vi är ingen databroker" / "endast B2B, utanför omfattningen" | `rejected` | ta bort posten från `data/brokers.yaml`, kontrollera sedan antalsgolvet (nedan) |
| "Vi behandlar inte detta via e-post - använd vårt webbformulär / vår portal" | `form_required` | sätt `email: ""`, sätt/uppdatera `opt_out_url` till formuläret de anger, lägg till en daterad `notes:`-rad |
| "Vi har bara uppgifter om land X; sluta skicka begäranden till oss från andra håll" | - | sätt `countries: [XX]` (ISO-kod) och lägg till en daterad `notes:`-rad; ta i stället bort posten om de ber om borttagning |
| Agerar inte utan en statlig ID-handling | - | sätt `category: requires-id`, lägg till en daterad `notes:`-rad (användare utesluter den kategorin i bulk) |
| Bekräftelse- / identitetslänk att klicka på | `confirmation_required` | klicka på den (eller kör `delistd confirm`): ingen dataändring. `confirm` öppnar bara `https`-länkar på brokerns egen domän |
| Studs / död adress | `bounced` | `delistd mark-bounced <id>`, eller sätt `email: ""` + daterad anteckning för hand. Ta aldrig bort en riktig broker på grund av en studs: `MarkEmailUnreachable` i `internal/broker/broker.go` finns så att posten överlever till en senare fungerande adress |
| Vägrar med hänvisning till ett verkligt lagstadgat undantag (FCRA / GLBA / DPPA), genuin återvändsgränd | `rejected` | sätt `email: ""`, lägg till en daterad `notes:`-rad som anger grunden; behåll raden (se posten `goodhire`) |

Ett `no_data_held`-svar kräver ingen åtgärd, men kontrollera det först: begäran flyttas till "No data held" bara när svaret är säkert (minst 0,7) och inte flaggat för granskning. Ämnesrader som "not found" eller "no record" räknas inte som avslag i sig; brödtexten avgör. Använd åtgärden omklassificera (`monitor --reclassify`) på ett äldre svar som fortfarande visar `rejected` och läses som ingen post. Villkorliga svar och begäranden om identitetsverifiering kräver fortfarande granskning.

Omklassificering arbetar utifrån den lagrade texten, utan att hämta e-post. Den löser den aktuella begäran och ersatt väntande arbete bara när det senaste svaret är säkert, och behåller nyare begäranden och uppgifter, slutfört eller överhoppat arbete, manuell pipeline-framsteg, originalmeddelandena och uppgiftsanteckningarna.

"Ta bort posten" kontra "töm e-postadressen" är en bedömningsfråga: ta bort när
företaget genuint inte är en broker och det inte finns något att återkomma till; töm + anteckna
när de är en broker som du bara inte når via e-post, eller en återvändsgränd värd att minnas.

## Redigera `data/brokers.yaml`

- **Daterade anteckningar**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Lägg till i en befintlig anteckning i stället för att ersätta dess historik.
- **Commits**: en posts förändring per commit där det är praktiskt, med omfattningen `fix(brokers):` eller `chore(brokers):`. Conventional Commits; release-please läser dem.
- **Genererade filer**: `site/data/brokers.json` och `site/data/guides.json` skapas av `delistd guides` och är git-ignorerade; Hugo bygger guidesidorna av dem (`site/content/brokers/_content.gotmpl`). Generera inte om dem för en dataändring.
- **Antalsgolv**: efter varje tillägg/borttagning, kör `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, webbplatsen och webbens installationssida påstår alla "1,300+": håll det verkliga antalet vid eller över 1 300 eller rätta alla ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker`-CI misslyckas också under `MinSaneBrokerCount` (200).
