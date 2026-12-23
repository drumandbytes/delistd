---
title: "Frågor och svar"
description: "Raka svar om Delistd: vad verktyget gör, vad det kräver av dig, vart dina uppgifter tar vägen, vad du kan vänta dig av datamäklare och vad du bör förbereda inför en betald installationssession."
---

## Grunderna

### Vad gör Delistd?

Delistd skickar begäran om radering till datamäklarna i sin lista, från ditt eget e-postkonto och formulerad efter var du bor (artikel 17 i GDPR för EU, Storbritannien och EES, CCPA för Kalifornien). Verktyget läser svaren, sorterar dem och talar om vilka som kräver något av dig. Det för också ett register över vad som skickats och när.

### Är det verkligen gratis?

Ja. Verktyget, mäklarlistan och dokumentationen har MIT-licens. [Betald installationshjälp](/sv/support/) finns för dem som hellre inte gör det på egen hand, och inget i verktyget är undanhållet för kunder.

### Vart tar mina uppgifter vägen?

Dina uppgifter stannar på din dator tills du skickar dem till en mäklare. Begäranden skickas från ditt e-postkonto till mäklarna. Ingenting skickas till Delistd-projektet: inget konto, ingen synkronisering, ingen telemetri. På [integritetssidan](/sv/privacy/) finns detaljerna.

### Måste jag vara tekniskt kunnig?

Nej. [Steg-för-steg-guiden](/docs/) är skriven för människor som aldrig använt en kommandorad och tar ungefär 15 minuter. Vill du hellre ha någon vid din sida, se [betald installation](/sv/support/).

## Vad som krävs

### Vad behöver jag?

En dator med macOS, Windows eller Linux (det är ingen mobilapp), en e-postadress att skicka från samt ditt namn och helst din postadress, eftersom mäklarna använder dem för att koppla begäran till rätt post.

### Varför ett applösenord och inte mitt vanliga lösenord?

Ett applösenord är ett separat lösenord på 16 tecken som din leverantör skapar för en enda app. Det kan bara skicka och läsa e-post, och du kan ta bort det när som helst. Ditt riktiga lösenord lämnas aldrig till Delistd. Gmail, iCloud och Fastmail fungerar på det sättet; Outlook.com, Hotmail och Live använder en Microsoft-inloggning; Proton Mail kräver sin Bridge-app.

### Bör jag använda min vanliga e-postadress?

Det går, men en särskild adress för raderingsbegäranden håller svar och eventuell ny skräppost borta från din huvudinkorg. Vi rekommenderar en sådan och skapar gärna en tillsammans med dig i en installationssession.

### Jag vill inte ge något verktyg tillgång till min e-post.

Använd då alternativet "skicka själv". Delistd förbereder varje mejl, du skickar det från din egen e-postapp och markerar det sedan som skickat. Det går långsammare, och därför skickar många några för hand och låter Delistd sköta resten.

## Vad du kan vänta dig

### Raderar mäklarna allt?

Inte alla, och ingen kan lova att de gör det. Vissa agerar snabbt, vissa begär ett formulär eller leg, vissa svarar aldrig. Delistd registrerar vad varje mäklare svarade och skickar om begäran enligt schema, eftersom mäklare lägger upp folk igen. Om en mäklare ignorerar tidsfristen är exportrapporten ditt underlag för ett klagomål till din dataskyddsmyndighet. Se [när en mäklare ignorerar dig](/sv/guides/when-a-broker-ignores-you/).

### Hur lång tid tar det?

Enligt GDPR måste en mäklare svara inom en månad, vilket kan förlängas i komplicerade fall. Kaliforniens lag ger 45 dagar. Svaren kommer under flera veckor, så räkna med att behöva skicka igen.

### Hittar Delistd var mina uppgifter finns?

Nej. Det skickar begäranden till de mäklare i listan som matchar ditt land och dina inställningar. Det söker inte på webben efter dina uppgifter och vet inte vilka mäklare som har dem. Många kommer därför att svara att de inte har något, och var och en av dem har då sett uppgifterna i ditt brev. Före ditt första utskick visar det hur många företag det gäller och låter dig begränsa urvalet. Det kan inte kontrollera att en mäklare verkligen har raderat något, bara registrera vad den svarat.

## Listan och breven

### Hur många mäklare finns i listan?

Över 1 300: 1 371 poster i version 3.7. 1 093 har en e-postadress som Delistd skickar till. 278 saknar e-postadress: 229 av dem har ett opt-out-formulär som du fyller i själv, och 49 har i dag ingen fungerande väg. Omkring 260 poster har uppgifter om ett enda land och hoppas över för profiler i andra länder. En mindre, handkontrollerad lista med 81 mäklare finns via `send --list verified`. [Datamäklarkatalogen](/sv/brokers/) visar alla.

### Vilket brev skickas?

Det som gäller för ditt land: GDPR-brevet för EU, EES och Storbritannien, annars den mall du har valt. Kalifornien och Colorado har egna brev (CCPA och Colorado Privacy Act), och vart och ett av de 19 länderna med en lokal dataskyddslag, från Brasilien, Mexiko och Argentina till Japan, Turkiet, Saudiarabien och Singapore, får ett brev enligt sin egen lag. Se [brev och myndigheter](/templates/).

### Vilka språk stöds?

Gränssnittet finns på 35 språk. GDPR-brev skickas på mäklarens språk där det finns en översättning (24 språk inklusive engelska), och klagomål skrivs på 24 språk. Se [språk](/languages/).

### Vem klagar jag hos om en mäklare ignorerar mig?

Din dataskyddsmyndighet. Delistd listar 61 i hela världen, och `delistd export` och `delistd complaint` använder den som gäller för ditt land. Se [när en mäklare ignorerar dig](/sv/guides/when-a-broker-ignores-you/).

### Kan jag lita på ett svar som säger att mina uppgifter har raderats?

Bara så långt avsändaren går att kontrollera. Ett svar som påstår att raderingen är klar eller att "inga uppgifter lagras" får ändra din status bara om den mottagande e-postservern gick i god för avsändaren eller om svaret citerar ditt meddelande. Annars sparar Delistd svaret, flaggar det så att du kan läsa det och låter statusen vara. Delistd kan inte heller bekräfta att en mäklare verkligen har raderat något.

### Finns det en gräns för hur många mejl som skickas?

Ja. 450 per rullande 24 timmar som standard, räknat för hela brevlådan, så två profiler som skickar från samma konto delar på gränsen. Mäklare som fortfarande är inom sin väntetid hoppas över (31 dagar om de inte har svarat, 180 om de har bekräftat radering eller inte har några uppgifter), och när du kör `delistd send` igen fortsätter det där det slutade.

### Varför avvisades en listuppdatering?

En uppdatering av mäklarlistan där mer än 20 % av posterna har ändrat e-postadress, opt-out-länk eller webbplats, eller har lagts till eller tagits bort, avvisas, eftersom listan avgör vart dina personuppgifter mejlas. Om du väntar dig det (en stor legitim uppdatering räknas), kör `delistd update-brokers --force`; knappen i webbgränssnittet tvingar aldrig igenom en uppdatering.

## Konton som du raderar själv

### Raderar Delistd mitt Facebook-, Amazon- eller Spotify-konto?

Nej. De tjänsterna tar inte emot raderingsbegäranden via e-post. [Kontochecklistan](/accounts/) har 1 589 tjänster med sidan där du raderar kontot eller begär att dina uppgifter raderas, ordnade efter kategori och land. Du öppnar varje länk själv.

### Kan Delistd mejla en tjänst åt mig?

För tio tjänster vars egen sida säger att begäran ska mejlas, ja, men bara om du slår på det (Inställningar, Kontochecklista), bara för konton som du har markerat som dina och först när du har läst och skickat utkastet. Adressen är låst till den som står i checklistan, en tjänst får högst ett mejl per 25 dagar, och automatiseringen skickar dem aldrig. Svar kopplas till kontot och visas där.

### Vad händer med de svaren i min inkorg?

Du väljer: flytta dem till mappen Delistd (standard), markera dem som lästa, ge dem en etikett i Gmail och låta dem ligga kvar i inkorgen, eller lämna dem ifred.

## Säkerhet

### Är det säkert att låta webbgränssnittet stå på?

Det lyssnar bara på localhost och har ingen inloggning, så låt det förbli så. E-postlösenord krypteras med en nyckel som är knuten till din dator och kan låsas bakom en lösenfras. [Säkerhetssidan](/sv/security/) förklarar vad som sparas och vad varje kontroll gör.

## Betalda installationssessioner

### Vad behöver jag ha redo inför en session?

- En dator där du kan installera program (macOS, Linux eller Windows).
- Ett e-postkonto som du gärna ägnar åt raderingsbegäranden, eller så skapar vi ett tillsammans.
- Din telefon, om din e-postleverantör skickar en kod när du loggar in.
- Ditt namn och den postadress du vill att mäklarna ska använda.

Du behöver varken ID-handling eller några tekniska kunskaper.

### Vad ser och sparar ni?

Under sessionen kan vi se din skärm. Ingenting spelas in. Du skriver själv in ditt brevlådelösenord på din egen dator, vi får aldrig del av det och behåller ingen åtkomst efteråt.

### Hur bokar och betalar jag, och hur ändrar jag en bokning?

Du får en offert med slutpris, sedan kommer vi överens om en tid via e-post och du betalar med kort. Tider erbjuds minst 24 timmar i förväg. Allt kortare varsel sker bara efter överenskommelse, mot en extra avgift på 10 €. Du kan flytta en session utan kostnad med 24 timmars varsel. Den fullständiga formuleringen finns i [villkoren](/support/terms/).

### Erbjuder ni en molnbaserad version?

Nej. En molnbaserad kopia skulle innebära att vi förvarar dina inloggningsuppgifter till brevlådan och dina personuppgifter, så Delistd körs på din egen dator.

Saknas något på den här sidan, eller vill du säga några ord om hur Delistd fungerade för dig? Använd [feedbackformuläret på GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), eller skriv till [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) om du inte använder GitHub.
