---
title: "Frågor och svar"
description: "Raka svar om Delistd: vad verktyget gör, vad det kräver av dig, vart dina uppgifter tar vägen, vad du kan vänta dig av databrokers och vad du bör förbereda inför en betald installationssession."
---

## Grunderna

### Vad gör Delistd?

Delistd skickar begäran om radering till databrokerna i sin lista, från ditt eget e-postkonto och formulerad efter var du bor (artikel 17 i GDPR för EU, Storbritannien och EES, CCPA för Kalifornien). Verktyget läser svaren, sorterar dem och talar om vilka som kräver något av dig. Det för också ett register över vad som skickats och när.

### Är det verkligen gratis?

Ja. Verktyget, broker-listan och dokumentationen har MIT-licens. [Betald installationshjälp](/sv/support/) finns för dem som hellre inte gör det på egen hand, och inget i verktyget är undanhållet för kunder.

### Vart tar mina uppgifter vägen?

Dina uppgifter stannar på din dator. Begäranden skickas från ditt e-postkonto till brokerna, vilket är hela poängen med verktyget. Ingenting skickas till Delistd-projektet: inget konto, ingen synkronisering, ingen telemetri. På [integritetssidan](/sv/privacy/) finns detaljerna.

### Måste jag vara tekniskt kunnig?

Nej. [Steg-för-steg-guiden](/docs/) är skriven för människor som aldrig använt en kommandorad och tar ungefär 15 minuter. Vill du hellre ha någon vid din sida, se [betald installation](/sv/support/).

## Vad som krävs

### Vad behöver jag?

En dator med macOS, Windows eller Linux (det är ingen mobilapp), en e-postadress att skicka från samt ditt namn och helst din postadress, eftersom brokerna använder dem för att koppla begäran till rätt post.

### Varför ett applösenord och inte mitt vanliga lösenord?

Ett applösenord är ett separat lösenord på 16 tecken som din leverantör skapar för en enda app. Det kan bara skicka och läsa e-post, och du kan ta bort det när som helst. Ditt riktiga lösenord lämnas aldrig till Delistd. Gmail, iCloud och Fastmail fungerar på det sättet; Outlook.com, Hotmail och Live använder en Microsoft-inloggning; Proton Mail kräver sin Bridge-app.

### Bör jag använda min vanliga e-postadress?

Det går, men en särskild adress för raderingsbegäranden håller svar och eventuell ny skräppost borta från din huvudinkorg. Vi rekommenderar en sådan och skapar gärna en tillsammans med dig i en installationssession.

### Jag vill inte ge något verktyg tillgång till min e-post.

Använd då alternativet "skicka själv". Delistd förbereder varje mejl, du skickar det från din egen e-postapp och markerar det sedan som skickat. Det går långsammare, och därför skickar många några för hand och låter Delistd sköta resten.

## Vad du kan vänta dig

### Raderar brokerna allt?

Inte alla, och ingen kan lova att de gör det. Vissa agerar snabbt, vissa begär ett formulär eller leg, vissa svarar aldrig. Delistd registrerar vad varje broker svarade och skickar om begäran enligt schema, eftersom brokers lägger upp folk igen. Om en broker ignorerar tidsfristen är exportrapporten ditt underlag för ett klagomål till din dataskyddsmyndighet. Se [när en broker ignorerar dig](/sv/guides/when-a-broker-ignores-you/).

### Hur lång tid tar det?

Enligt GDPR måste en broker svara inom en månad, vilket kan förlängas i komplicerade fall. Kaliforniens lag ger 45 dagar. Svaren kommer under flera veckor, så den första utskicksomgången är början, inte slutet.

### Hittar Delistd var mina uppgifter finns?

Nej. Det skickar begäranden till brokerna i sin lista. Det söker inte på webben efter dina uppgifter och kan inte kontrollera att en broker verkligen raderat något, bara registrera vad de har sagt.

## Betalda installationssessioner

### Vad behöver jag ha redo inför en session?

- En dator där du kan installera program (macOS, Linux eller Windows).
- Ett e-postkonto som du gärna ägnar åt raderingsbegäranden, eller så skapar vi ett tillsammans.
- Din telefon, om din e-postleverantör skickar en kod när du loggar in.
- Ditt namn och den postadress du vill att brokerna ska använda.

Du behöver varken ID-handling eller några tekniska kunskaper.

### Vad ser och sparar ni?

Under sessionen kan vi se din skärm. Ingenting spelas in. Du skriver själv in ditt brevlådelösenord på din egen dator, vi får aldrig del av det och behåller ingen åtkomst efteråt.

### Hur bokar och betalar jag, och hur ändrar jag en bokning?

Du får en offert med slutpris, sedan kommer vi överens om en tid via e-post och du betalar med kort. Tider erbjuds minst 24 timmar i förväg. Allt kortare varsel sker bara efter överenskommelse, mot en extra avgift på 10 €. Du kan flytta en session utan kostnad med 24 timmars varsel. Den fullständiga formuleringen finns i [villkoren](/support/terms/).

### Erbjuder ni en molnbaserad version?

Nej, och det är medvetet. En molnbaserad kopia skulle innebära att vi förvarar dina inloggningsuppgifter till brevlådan och dina personuppgifter. Genom att köra det på din egen dator stannar båda hos dig.

Saknas något på den här sidan, eller vill du säga några ord om hur Delistd fungerade för dig? Använd [feedbackformuläret på GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), eller skriv till [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) om du inte använder GitHub. Har Delistd varit till nytta hjälper en stjärna på [GitHub](https://github.com/drumandbytes/delistd) eller en delning det att nå fler människor.
