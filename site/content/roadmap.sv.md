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

**MCP-servern inte längre experimentell.** `delistd mcp` blir stabil när verktygsnamn och argument har varit oförändrade under flera mindre versioner. Tills dess står den utanför kontraktet.

## Inte planerat

- **En molnbaserad version.** Det finns inget konto, ingen synkronisering och ingen telemetri, och projektet tar aldrig emot dina data. En tjänst som lagrade dina uppgifter skulle bryta mot det, så Delistd förblir något du kör själv.
- **Allt som kontaktar projektet av sig självt.** Den enda valfria utgående kontrollen på färdplanen är aviseringen om datamäklarlistan ovan, och den är avstängd som standard.

## Övervägs

- **Ett designsystem.** En dokumenterad uppsättning komponenter och tokens, en stilguidesida som visar var och en i alla tillstånd och en tillgänglighetskontroll i CI. Gränssnittet har redan delarna; det här skulle skriva ner dem och hålla dem enhetliga.
- **Gränssnittsinställningar.** Fler val om hur gränssnittet ser ut och beter sig. Vilka är öppet; berätta i Discussions.
- **Mac App Store, iPhone och iPad.** Undersöks. En sandlådad Mac-app runt webbgränssnittet kan begränsa webbläsarautomation och schemalagda körningar. iPhone och iPad är svårare: iOS låter inte en app köra i bakgrunden så som Delistd bevakar din inkorg, så det skulle bli en annan app, inte en portning. Än så länge är det research.

## Nyligen släppt

- Svar som ber om ett mobilt reklam-ID flaggas, och du kan svara utan att skicka det till någon annan (3.5).
- Checklistan för att radera konton, med en länk till varje tjänsts egen raderingssida.
- En [interaktiv demo](/try/sv/) med påhittade uppgifter, på 35 språk.
