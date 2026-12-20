---
title: "Køreplan"
description: "Hvad Delistd arbejder på næste gang, hvad der overvejes, og hvad der allerede er udgivet. Temaer uden datoer."
---

Det her er en liste over hensigter uden datoer, og intet af det er et løfte. Den dækker, hvad projektet vil gøre, og hvad det ikke vil gøre, over cirka det næste år. Det, der allerede er udgivet, står i [ændringsloggen](/changelog/). Idéer og stemmer er velkomne i [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Næste: version 4.0

En stor udgivelse, fordi begge punkter nedenfor bliver en del af [stabilitetskontrakten](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**Mæglerlisten som dataudgivelse.** I dag er listen en YAML-fil, der hentes fra hovedgrenen. Planen:

- Mæglerlisten, tjeklisten til sletning af konti og listen over databeskyttelsesmyndigheder udgives som daterede, versionerede, signerede udgivelser. YAML forbliver kilden, som bidragydere redigerer; CI bygger en kompakt pakke ud af den.
- Opdatering bliver til “hent den nye udgivelse”, med en note om, hvad der er ændret, og kræver ikke længere en ny appversion.
- En valgfri besked om, at der er en ny liste. Den er slået fra som standard og spørger én gang. Slår du den til, henter appen en lille fil højst én gang om dagen, og [privatlivssiden](/da/privacy/) kommer til at sige det. Uden den kontaktes intet, medmindre du trykker på opdateringsknappen.

**MCP-serveren ikke længere eksperimentel.** `delistd mcp` bliver stabil, når den er låst af en test og har holdt gennem en udgivelse: en overfladetest og en test af skemaernes portabilitet fastlåser værktøjsnavne, argumenter og skemaer, og et CI-job kontrollerer den med en anden klient. Indtil da står den uden for kontrakten.

## Ikke planlagt

- **En hostet version.** Der er ingen konto, synkronisering eller telemetri, og projektet modtager aldrig dine data. En tjeneste, der opbevarede dine oplysninger, ville bryde med det, så Delistd forbliver noget, du kører selv.
- **Alt, der kontakter projektet af sig selv.** Den eneste valgfrie udgående kontrol på køreplanen er meddelelsen om mæglerlisten ovenfor, og den er slået fra som standard.

## Overvejes

- **Et designsystem.** Et dokumenteret sæt komponenter og tokens, en stilguideside, der viser hver enkelt i alle tilstande, og en tilgængelighedskontrol i CI. Brugerfladen har allerede delene; det her ville skrive dem ned og holde dem ensartede.
- **Præferencer for brugerfladen.** Flere valg om, hvordan brugerfladen ser ud og opfører sig. Hvilke er åbent; fortæl os det i Discussions.
- **Mac App Store, iPhone og iPad.** Undersøges. En sandboxet Mac-app omkring webgrænsefladen kan begrænse browserautomatisering og planlagte kørsler. iPhone og iPad er sværere: iOS lader ikke en app køre i baggrunden, sådan som Delistd overvåger din indbakke, så det ville blive en anden app, ikke en portering. Foreløbig er det research. Signerede og notariserede downloads uden for Store kommer først; selve Store forbliver research.

## Nyligt udgivet

- Breve til Storbritannien og Hongkong, så hvert af de 19 lande med en lokal databeskyttelseslov får et brev til sin egen lov (3.7).
- Et opfølgningsbrev, når en mægler ikke har svaret inden fristen, også som tyrkisk KVKK-version, og en mulighed for kun at sende dit navn, din e-mail og dit land.
- Svar fra et andet domæne eller fra et underdomæne til mæglerens eget knyttes til den rigtige anmodning. Svar, der ikke passer til noget, vises på en liste, så du kan placere et under en mægler i hånden, i appen og gennem MCP.
- Flere britiske mæglere, tre myndigheder mere (Indonesien, Taiwan, Hongkong) og klageadvarsler, som de tyrkiske og japanske indgivelsesregler, på dit eget sprog.
- Et layouttjek i CI, der indlæser sitet og appen på alle 35 sprog og fejler ved afskåret eller overløbende tekst.
- Svar, der beder om et mobilt reklame-id, markeres, og du kan svare uden at sende det til andre (3.5).
- Tjeklisten til sletning af konti med et link til hver tjenestes egen sletteside.
- En [interaktiv demo](/try/da/) med opdigtede data på 35 sprog.
