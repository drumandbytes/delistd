---
title: "Integritet"
description: "Vad den här webbplatsen samlar in (cookiefria, sammanställda besöksantal), vad Delistd-verktyget på er dator inte samlar in (inget om er användning når oss) och vad Drumandbytes OÜ sparar när ni ber om betald installationshjälp."
---

Detta är en översättning för bekvämlighets skull; den engelska versionen är den som gäller.

Tre olika saker finns under det här namnet, och svaren skiljer sig mycket åt: verktyget och den här webbplatsen, som samlar in nästan ingenting, och den frivilliga betalda installationstjänsten, som faktiskt sparar en del av era uppgifter.

## Verktyget

Delistd körs på er egen dator. Er profil, de datamäklare ni kontaktat och varje
svar ni fått stannar i en lokal databas på den datorn. Raderingsbegäranden går
direkt från ert e-postkonto till datamäklaren.

Ingenting skickas till oss. Det finns inget konto, ingen synkronisering, ingen
telemetri och ingen server från oss i kedjan. Vi kan inte säga hur många som
använder Delistd eller vilka datamäklare de har skrivit till, eftersom vi aldrig
får något av det.

Det följer av hur verktyget är
byggt, och ni kan kontrollera det i källkoden.

### Vad som lämnar er maskin

Det här är de enda anslutningar Delistd gör. Var och en syns i källkoden.

| Till | Vad den får | När |
| --- | --- | --- |
| Er e-postleverantör | De raderingsbegäranden ni skickar (SMTP) och en inloggning för att läsa svaren (IMAP). Om ni slår på kopior (avstängt som standard) skickas varje e-postmeddelande även till er egen adress | När ni skickar eller söker efter svar |
| Datamäklarna | Själva begäran: ert namn och de uppgifter ni angav, med e-post från er egen brevlåda. Opt out-formulär och bekräftelselänkar öppnas på mäklarens egen webbplats | När ni skickar, fyller i ett formulär eller bekräftar en länk |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | En nedladdning av den offentliga mäklarlistan. Inga av era uppgifter; förfrågan anger bara `delistd-update-brokers` | Bara när ni kör `delistd update` eller trycker på knappen i Inställningar. Om ni slår på meddelandet om nya listor (avstängt som standard) frågar Delistd också en gång om dagen. Även en AI-assistent som är ansluten till Delistd kan fråga. |
| Microsoft | Inloggningen, för Outlook.com-, Hotmail- och Live-konton | Vid inloggning och när token förnyas |
| Er AI-assistent | Det verktygen returnerar, om ni kör `delistd mcp` och godkänner en batch | Bara medan `delistd mcp` körs |

Inget annat kontaktas. Delistd söker inte efter nya versioner, laddar inte typsnitt eller skript från andra webbplatser och skickar inte kraschrapporter. [Säkerhets- och integritetsmodellen](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) anger var var och en av dessa punkter upprätthålls i koden.

### Inloggning med Outlook.com

Microsoft accepterar bara OAuth för konton på Outlook.com, Hotmail och Live. Om ni använder den inloggningen godkänner ni Delistd på Microsofts egen sida och er dator pratar direkt med Microsoft. Inloggningen (en refresh token) lagras på er dator, krypterad som ett lösenord, och används bara för att skicka era begäranden och läsa svar. Drumandbytes registrerade appen "Delistd" hos Microsoft men får inga token, ingen e-post och ingen lista över vem som loggat in. Microsoft, som leverantör av ert konto, behandlar inloggningen enligt sina egna integritetsvillkor. Microsoft visar appen på sin godkännandesida som från en verifierad utgivare (Drumandbytes OÜ). Ni kan när som helst återkalla Delistd under appbehörigheterna i ert Microsoft-konto.

## Den här webbplatsen

Webbplatsen består av statiska sidor som levereras av Cloudflare Pages. Cloudflare
sitter framför den och för två slags sammanställda räkningar:

- Sidvisningar (Cloudflare Web Analytics): vilka sidor som besöks, ungefär
  hur många gånger, och hänvisare.
- Hänvisningar: vilken webbplats eller länk som skickade ett besök: den
  hänvisande webbplatsens namn (eller en kort tagg som vi lägger till i våra
  egna länkar) och sidans sökväg, utan frågesträngen. Sparas i tre månader.

Ingen av dem sätter cookies, använder någon identifierare över flera webbplatser
eller lagrar er IP-adress. Vi har inget sätt att peka ut er i dem, och därför
finns det heller ingen cookiebanner att klicka sig igenom.

Ett personuppgiftsbiträde är inblandat när ni får den här sidan levererad:

| Vem | Vad de ser | Varför |
| --- | --- | --- |
| Cloudflare | Er IP-adress och förfrågningshuvuden, som vilken webbserver som helst | Leverans av webbplatsen, sammanställda besöksantal |

## Betald installation och support

Verktyget och den här webbplatsen ser aldrig era inloggningsuppgifter eller era svar från datamäklare. Om ni ber [Drumandbytes OÜ](/sv/support/) om en offert, eller betalar för installationshjälp, är det ett separat förhållande, och Drumandbytes OÜ (Estland, uppgifter nedan) är personuppgiftsansvarig för det som det innebär.

Vad vi samlar in från er: ert namn och er e-postadress, det ni berättar om er uppsättning (operativsystem, land, e-postleverantör), er valda tid och faktureringsuppgifterna på en faktura. Ni behöver lämna dem för att vi ska kunna offerera och utföra arbetet.

| Vad | Varför | Hur länge |
| --- | --- | --- |
| Namn, e-postadress och det ni skrev till oss | För att svara er, offerera och utföra arbetet | Så länge förfrågan eller arbetet pågår; blir ni inte kund raderas det |
| Korrespondens med kunder | För att ge er support och hantera eventuella krav | Upp till tre år efter arbetet, därefter raderas den |
| Faktureringsuppgifter på en faktura | För att fakturera er och uppfylla våra bokföringsskyldigheter | Sju år, enligt vad den estniska bokföringslagen kräver |

Live-sessioner spelas inte in. Under en session kan vi se er skärm, som kan visa er profil eller svar från datamäklare, men vi sparar inget av det. Ni skriver brevlådans lösenord på er egen dator; vi får det aldrig, skriver inte ned det och behåller ingen åtkomst till er maskin efteråt.

Vilka andra som hanterar uppgifterna: Vi använder några leverantörer för detta, och de agerar enligt våra instruktioner:

| Vem | Vad de hanterar | Varför |
| --- | --- | --- |
| Stripe | Era betalningsuppgifter och fakturan | Betalning, kvitton och eventuell skatt |
| Vår e-postleverantör | Era meddelanden till och från oss | Att svara er |

Vissa av dessa leverantörer kan behandla uppgifter utanför EES. När de gör det förlitar de sig på skyddsåtgärder som lagen erkänner, till exempel ett beslut om adekvat skyddsnivå eller standardavtalsklausuler. Vi säljer inte era uppgifter och använder dem inte för marknadsföring, och vi fattar inga automatiserade beslut om er.

[Villkoren för betald installation](/support/terms/) reglerar resten.

## Rättslig grund

Sammanställd, cookiefri statistik på en offentlig webbplats: berättigat intresse,
artikel 6.1 f i GDPR. Att ungefär veta hur många som hittar projektet är
proportionerligt, och det kan inte identifiera någon.

Betald installation och support: åtgärder som ni begär före ett avtal och
fullgörande av det (artikel 6.1 b), samt bevarande av fakturor eftersom lagen
kräver det (artikel 6.1 c).

## Era rättigheter

Vi har inga personuppgifter om er från den här webbplatsen; ingenting lagras
utöver de sammanställda räkningarna och det som biträdena ovan sparar i sina
egna loggar. Det finns alltså inget av ert som vi kan exportera eller radera.

Om ni har skrivit till oss eller varit kund kan ni be oss om besked om vad vi
har, få det rättat eller raderat, begära att vi begränsar användningen, få det
i ett användbart format eller invända mot att vi använder det. Radering omfattar
inte fakturor som vi är skyldiga att spara enligt lag. Där vi förlitar oss på
ert samtycke kan ni när som helst återkalla det. Skriv till
<privacy@drumandbytes.com> så svarar vi inom en månad.

Använder ni verktyget finns uppgifterna på er dator, under er kontroll. Radera
databasen och de är borta.

## Vem som ansvarar

Delistd drivs av Drumandbytes OÜ (registerkod 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estland. Skriv till <privacy@drumandbytes.com> om allt på den här
sidan, inklusive någon av rättigheterna ovan.

Ni kan också ta upp vad som helst offentligt som ett
[ärende på GitHub](https://github.com/drumandbytes/delistd/issues/new).

Om ni anser att vi har fel kan ni klaga hos den estniska dataskyddsmyndigheten
(Andmekaitse Inspektsioon, <https://www.aki.ee>) eller, om ni befinner er någon
annanstans i EU eller EES, hos er nationella dataskyddsmyndighet; se [Dataskyddsmyndigheter](/sv/authorities/).
