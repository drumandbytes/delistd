---
title: "Säkerhets- och integritetsmodell"
description: "Vad Delistd sparar, vad som lämnar din dator, hur e-postlösenord skyddas och de kontroller som gäller för svar från mäklare, länkar och listuppdateringar."
---

Detta är en översättning för bekvämlighets skull; den engelska versionen är den som gäller.

Delistd körs på din egen dator. Den här sidan beskriver vad det sparar, vad det skickar och hur det hanterar indata det inte kan lita på. De kontroller som beskrivs finns i koden.

## Vad som lämnar din dator

- Raderingsbegäranden skickas från ditt e-postkonto till mäklarna. Delistd läser svar med en inloggning till din egen brevlåda. Om du slår på kopior (avstängt som standard) skickas varje e-postmeddelande även till din egen adress.
- Opt out-formulär och bekräftelselänkar öppnas på mäklarens egen webbplats.
- GitHub får en förfrågan om den offentliga mäklarlistan när du ber om en uppdatering. Inga av dina uppgifter skickas. Om du slår på meddelandet om nya listor (avstängt som standard) frågar Delistd också en gång om dagen. Även en AI-assistent som är ansluten till Delistd kan fråga.
- Outlook.com-konton loggar in direkt hos Microsoft.
- Ingenting skickas till Delistd-projektet. Det finns inget konto, ingen synkronisering och ingen telemetri.

## Vad som sparas

Din profil, dina inställningar och din historik är filer under `~/.delistd`. Konfigurationsfilen kan bara läsas av dig. E-postlösenord krypteras med en nyckel som är knuten till din maskin och din användare, så en kopierad fil fungerar inte någon annanstans. Du kan lägga till en lösenfras; därefter går lösenorden inte att dekryptera utan den, och det finns ingen återställning om du glömmer den. Dina markeringar i checklistan för radering av konton sparas i historikdatabasen och aldrig i konfigurationsfilen.

## Webbgränssnittet

Det lyssnar bara på localhost och har ingen inloggning. Det avvisar förfrågningar till andra värdnamn och förfrågningar som startats av andra webbplatser. Om du kör det i en container, publicera porten bara på `127.0.0.1`.

## Svar är inte att lita på

- Ett svar som låter som ”klart” eller ”vi har inga uppgifter om dig” ändrar en begärans status bara om den mottagande e-postservern gick i god för avsändaren (ett godkänt DMARC- eller DKIM-resultat) eller svaret citerar meddelandet du skickade. Annars sparas det så att du kan läsa det och markeras för granskning.
- Ett studsmeddelande utan sådant bevis används aldrig för att automatiskt ta bort en mäklares adress.
- Med flera profiler på en brevlåda arkiveras ett svar under den profil vars meddelande det citerar.
- Bekräftelselänkar öppnas bara om de använder `https`, pekar på den skickande mäklarens egen domän och stannar där vid varje omdirigering. Formulär fylls bara i på mäklarens egna `https`-sidor.

## Mäklarlistan

Uppdateringar är signerade. Delistd avvisar listor som inte är signerade med dess nyckel, och den här kontrollen kan inte stängas av. Listan avgör vart dina uppgifter mejlas. En uppdatering valideras innan den ersätter något, och Delistd avvisar en uppdatering där mer än 20 % av de befintliga mäklarna har ändrat e-postadress, opt out-länk eller webbplats (eller lagts till eller tagits bort), om du inte anger `--force`. Efter en uppgradering av Delistd har listan som är inbyggd i den nya versionen företräde framför en äldre nedladdning tills du uppdaterar igen.

## Sändningsgränser

Den dagliga gränsen (450 som standard) räknas för hela brevlådan: profiler som skickar från samma konto delar den, och det gör även e-post om radering av konton. Delistd stannar efter tre misslyckade autentiseringar i rad.

Alla detaljer finns i [säkerhetsdokumentationen](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Om du vill rapportera ett problem kan du öppna ett [GitHub-ärende](https://github.com/drumandbytes/delistd/issues) eller skriva till {{< param supportEmail >}}.

## Rapportera en sårbarhet

Öppna inte ett offentligt ärende för en säkerhetssårbarhet. Använd [privat rapportering av sårbarheter](https://github.com/drumandbytes/delistd/security/advisories/new) på GitHub eller skriv till contact@drumandbytes.com. Du får en bekräftelse inom 5 arbetsdagar och en första bedömning inom 10. Rättelser nämns i versionsanteckningarna. Hela policyn finns i [Drumandbytes säkerhetspolicy](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Ta aldrig med ett lösenord eller en token.
