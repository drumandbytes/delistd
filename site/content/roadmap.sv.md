---
title: "Färdplan"
description: "Vad Delistd arbetar med härnäst, vad som övervägs och vad som redan har släppts. Teman utan datum."
---

Det här är en lista över avsikter utan datum, och inget av det är ett löfte. Den täcker vad projektet tänker göra, och inte göra, under ungefär det kommande året. Det som redan har släppts finns i [ändringsloggen](/changelog/). Idéer och röster är välkomna i [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Nästa: version 4.0

En större version, eftersom båda punkterna nedan blir en del av [stabilitetskontraktet](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**Datamäklarlistan som datautgåva.** Idag är listan en YAML-fil som hämtas från huvudgrenen. Planen:

- Datamäklarlistan, checklistan för att radera konton och listan över dataskyddsmyndigheter publiceras som daterade, versionerade, signerade utgåvor. YAML förblir källan som bidragsgivare redigerar; CI bygger ett kompakt paket av den.
- Att uppdatera blir ”hämta den nya utgåvan”, med en anteckning om vad som har ändrats, och kräver ingen ny appversion längre.
- En valfri avisering om att en ny lista finns. Den är avstängd som standard och frågar en gång. Slår du på den hämtar appen en liten fil högst en gång per dag, och [integritetssidan](/sv/privacy/) kommer att säga det. Utan den kontaktas inget om du inte trycker på uppdateringsknappen.

**MCP-servern inte längre experimentell.** `delistd mcp` blir stabil när den är låst av ett test och har hållit genom en version: ett yttest och ett test av schemaportabilitet låser verktygsnamn, argument och scheman, och ett CI-jobb kontrollerar den med en andra klient. Tills dess står den utanför kontraktet.

## Inte planerat

- **En molnbaserad version.** Det finns inget konto, ingen synkronisering och ingen telemetri, och projektet tar aldrig emot dina data. En tjänst som lagrade dina uppgifter skulle bryta mot det, så Delistd förblir något du kör själv.
- **Allt som kontaktar projektet av sig självt.** Den enda valfria utgående kontrollen på färdplanen är aviseringen om datamäklarlistan ovan, och den är avstängd som standard.

## Övervägs

- **Ett designsystem.** En dokumenterad uppsättning komponenter och tokens, en stilguidesida som visar var och en i alla tillstånd och en tillgänglighetskontroll i CI. Gränssnittet har redan delarna; det här skulle skriva ner dem och hålla dem enhetliga.
- **Gränssnittsinställningar.** Fler val om hur gränssnittet ser ut och beter sig. Vilka är öppet; berätta i Discussions.
- **Mac App Store, iPhone och iPad.** Undersöks. En sandlådad Mac-app runt webbgränssnittet kan begränsa webbläsarautomation och schemalagda körningar. iPhone och iPad är svårare: iOS låter inte en app köra i bakgrunden så som Delistd bevakar din inkorg, så det skulle bli en annan app, inte en portning. Än så länge är det research. Signerade och notariserade nedladdningar utanför Store kommer först; själva Store förblir research.

## Nyligen släppt

- Brev för Storbritannien och Hongkong, så att vart och ett av de 19 länderna med en lokal dataskyddslag får ett brev för sin egen lag (3.7).
- Ett påminnelsebrev när en mäklare inte har svarat inom tidsfristen, även som turkisk KVKK-version, och ett val att bara skicka ditt namn, din e-post och ditt land.
- Svar från en annan domän, eller från en underdomän till mäklarens egen, kopplas till rätt begäran. Svar som inte matchar något visas i en lista, så att du kan lägga ett under en mäklare för hand, i appen och via MCP.
- Fler brittiska mäklare, ytterligare tre myndigheter (Indonesien, Taiwan, Hongkong) och klagomålsvarningar, som de turkiska och japanska ingivningsreglerna, på ditt eget språk.
- En layoutkontroll i CI som läser in webbplatsen och appen på alla 35 språk och misslyckas vid avklippt eller överfylld text.
- Svar som ber om ett mobilt reklam-ID flaggas, och du kan svara utan att skicka det till någon annan (3.5).
- Checklistan för att radera konton, med en länk till varje tjänsts egen raderingssida.
- En [interaktiv demo](/try/sv/) med påhittade uppgifter, på 35 språk.
