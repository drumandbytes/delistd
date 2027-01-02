---
title: "Frågor och svar"
description: "Raka svar om Delistd: vad verktyget gör, vad det kräver av er, vart era uppgifter tar vägen, vad ni kan vänta er av datamäklare och vad ni bör förbereda inför en betald installationssession."
---

## Grunderna

### Vad gör Delistd?

Delistd skickar begäran om radering till datamäklarna i sin lista, från ert eget e-postkonto och formulerad efter var ni bor (artikel 17 i GDPR för EU, Storbritannien och EES, CCPA för Kalifornien). Verktyget läser svaren, sorterar dem och talar om vilka som kräver något av er. Det för också ett register över vad som skickats och när.

### Är det verkligen gratis?

Ja. Verktyget, mäklarlistan och dokumentationen har MIT-licens. [Betald installationshjälp](/sv/support/) finns för dem som hellre inte gör det på egen hand, och inget i verktyget är undanhållet för kunder.

### Vart tar mina uppgifter vägen?

Era uppgifter stannar på er dator tills ni skickar dem till en mäklare. Begäranden skickas från ert e-postkonto till mäklarna. Ingenting skickas till Delistd-projektet: inget konto, ingen synkronisering, ingen telemetri. På [integritetssidan](/sv/privacy/) finns detaljerna.

### Måste jag vara tekniskt kunnig?

Nej. [Steg-för-steg-guiden](/docs/) är skriven för människor som aldrig använt en kommandorad och tar ungefär 15 minuter. Vill ni hellre ha någon vid er sida, se [betald installation](/sv/support/).

## Vad som krävs

### Vad behöver jag?

En dator med macOS, Windows eller Linux (det är ingen mobilapp), en e-postadress att skicka från samt ert namn och helst er postadress, eftersom mäklarna använder dem för att koppla begäran till rätt post.

### Varför ett applösenord och inte mitt vanliga lösenord?

Ett applösenord är ett separat lösenord på 16 tecken som er leverantör skapar för en enda app. Det kan bara skicka och läsa e-post, och ni kan ta bort det när som helst. Ert riktiga lösenord lämnas aldrig till Delistd. Gmail, iCloud och Fastmail fungerar på det sättet; Outlook.com, Hotmail och Live använder en Microsoft-inloggning; Proton Mail kräver sin Bridge-app.

### Bör jag använda min vanliga e-postadress?

Det går, men en särskild adress för raderingsbegäranden håller svar och eventuell ny skräppost borta från er huvudinkorg. Vi rekommenderar en sådan och skapar gärna en tillsammans med er i en installationssession.

### Jag vill inte ge något verktyg tillgång till min e-post.

Använd då alternativet "skicka själv". Delistd förbereder varje mejl, ni skickar det från er egen e-postapp och markerar det sedan som skickat. Det går långsammare, och därför skickar många några för hand och låter Delistd sköta resten.

## Vad ni kan vänta er

### Raderar mäklarna allt?

Inte alla, och ingen kan lova att de gör det. Vissa agerar snabbt, vissa begär ett formulär eller leg, vissa svarar aldrig. Delistd registrerar vad varje mäklare svarade och skickar om begäran enligt schema, eftersom mäklare lägger upp folk igen. Om en mäklare ignorerar tidsfristen är exportrapporten ert underlag för ett klagomål till er dataskyddsmyndighet. Se [när en mäklare ignorerar er](/sv/guides/when-a-broker-ignores-you/).

### Hur lång tid tar det?

Enligt GDPR måste en mäklare svara inom en månad, vilket kan förlängas i komplicerade fall. Kaliforniens lag ger 45 dagar. Svaren kommer under flera veckor, så räkna med att behöva skicka igen.

### Hittar Delistd var mina uppgifter finns?

Nej. Det skickar begäranden till de mäklare i listan som matchar ert land och era inställningar. Det söker inte på webben efter era uppgifter och vet inte vilka mäklare som har dem. Många kommer därför att svara att de inte har något, och var och en av dem har då sett uppgifterna i ert brev. Före ert första utskick visar det hur många företag det gäller och låter er begränsa urvalet. Det kan inte kontrollera att en mäklare verkligen har raderat något, bara registrera vad den svarat.

## Listan och breven

### Hur många mäklare finns i listan?

Över 1 400. Med hela listan vald mejlar Delistd över 750 av dem och länkar till opt-out-formulär för över 200 till, som ni fyller i själv. De flesta övriga hanterar bara andra länder, eller känner bara till personer via kakor eller enhets-ID, så en begäran med namn hittar ingenting. En mindre, handkontrollerad lista med över 300 mäklare finns via `send --list verified`. [Datamäklarkatalogen](/sv/brokers/) visar alla.

### Vilket brev skickas?

Det som gäller för ert land: GDPR-brevet för EU, EES och Storbritannien, annars den mall ni har valt. Kalifornien och Colorado har egna brev (CCPA och Colorado Privacy Act), och vart och ett av de 20 länderna med en lokal dataskyddslag, från Brasilien, Mexiko och Argentina till Japan, Turkiet, Saudiarabien och Singapore, får ett brev enligt sin egen lag. Se [brev och myndigheter](/templates/).

### Vilka språk stöds?

Gränssnittet finns på 35 språk. GDPR-brev skickas på mäklarens språk där det finns en översättning (24 språk inklusive engelska), och klagomål skrivs på 24 språk. Se [språk](/languages/).

### Vem klagar jag hos om en mäklare ignorerar mig?

Er dataskyddsmyndighet. Delistd listar 61 i hela världen, och `delistd export` och `delistd complaint` använder den som gäller för ert land. Se [när en mäklare ignorerar er](/sv/guides/when-a-broker-ignores-you/).

### Kan jag lita på ett svar som säger att mina uppgifter har raderats?

Bara så långt avsändaren går att kontrollera. Ett svar som påstår att raderingen är klar eller att "inga uppgifter lagras" får ändra er status bara om den mottagande e-postservern gick i god för avsändaren eller om svaret citerar ert meddelande. Annars sparar Delistd svaret, flaggar det så att ni kan läsa det och låter statusen vara. Delistd kan inte heller bekräfta att en mäklare verkligen har raderat något.

### Finns det en gräns för hur många mejl som skickas?

Ja. 450 per rullande 24 timmar som standard, räknat för hela brevlådan, så två profiler som skickar från samma konto delar på gränsen. Mäklare som fortfarande är inom sin väntetid hoppas över (31 dagar om de inte har svarat, 180 om de har bekräftat radering eller inte har några uppgifter), och när ni kör `delistd send` igen fortsätter det där det slutade.

### Varför avvisades en listuppdatering?

En uppdatering av mäklarlistan där mer än 20 % av posterna har ändrat e-postadress, opt-out-länk eller webbplats, eller har lagts till eller tagits bort, avvisas, eftersom listan avgör vart era personuppgifter mejlas. Om ni väntar er det (en stor legitim uppdatering räknas), kör `delistd update --force`; knappen i webbgränssnittet tvingar aldrig igenom en uppdatering.

## Konton som ni raderar själv

### Raderar Delistd mitt Facebook-, Amazon- eller Spotify-konto?

Nej. De tjänsterna tar inte emot raderingsbegäranden via e-post. [Kontochecklistan](/accounts/) har 1 589 tjänster med sidan där ni raderar kontot eller begär att era uppgifter raderas, ordnade efter kategori och land. Ni öppnar varje länk själv.

### Kan Delistd mejla en tjänst åt mig?

För tio tjänster vars egen sida säger att begäran ska mejlas, ja, men bara om ni slår på det (Inställningar, Kontochecklista), bara för konton som ni har markerat som era och först när ni har läst och skickat utkastet. Adressen är låst till den som står i checklistan, en tjänst får högst ett mejl per 25 dagar, och automatiseringen skickar dem aldrig. Svar kopplas till kontot och visas där.

### Vad händer med de svaren i min inkorg?

Ni väljer: flytta dem till mappen Delistd (standard), markera dem som lästa, ge dem en etikett i Gmail och låta dem ligga kvar i inkorgen, eller lämna dem ifred.

## Säkerhet

### Är det säkert att låta webbgränssnittet stå på?

Det lyssnar bara på localhost och har ingen inloggning, så låt det förbli så. E-postlösenord krypteras med en nyckel som är knuten till er dator och kan låsas bakom en lösenfras. [Säkerhetssidan](/sv/security/) förklarar vad som sparas och vad varje kontroll gör.

## Betalda installationssessioner

### Vad behöver jag ha redo inför en session?

- En dator där ni kan installera program (macOS, Linux eller Windows).
- Ett e-postkonto som ni gärna ägnar åt raderingsbegäranden, eller så skapar vi ett tillsammans.
- Er telefon, om er e-postleverantör skickar en kod när ni loggar in.
- Ert namn och den postadress ni vill att mäklarna ska använda.

Ni behöver varken ID-handling eller några tekniska kunskaper.

### Vad ser och sparar ni?

Under sessionen kan vi se er skärm. Ingenting spelas in. Ni skriver själv in ert brevlådelösenord på er egen dator, vi får aldrig del av det och behåller ingen åtkomst efteråt.

### Hur bokar och betalar jag, och hur ändrar jag en bokning?

Ni får en offert med slutpris, sedan kommer vi överens om en tid via e-post och ni betalar med kort. Tider erbjuds minst 24 timmar i förväg. Allt kortare varsel sker bara efter överenskommelse, mot en extra avgift på 10 €. Ni kan flytta en session utan kostnad med 24 timmars varsel. Den fullständiga formuleringen finns i [villkoren](/support/terms/).

### Erbjuder ni en molnbaserad version?

Nej. En molnbaserad kopia skulle innebära att vi förvarar era inloggningsuppgifter till brevlådan och era personuppgifter, så Delistd körs på er egen dator.

Saknas något på den här sidan, eller vill ni säga några ord om hur Delistd fungerade för er? Använd [feedbackformuläret på GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), eller skriv till [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) om ni inte använder GitHub.
