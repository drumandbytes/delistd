---
title: "Veikart"
description: "Hva Delistd jobber med videre, hva som vurderes, og hva som allerede er utgitt. Temaer uten datoer."
---

Dette er en liste over hensikter uten datoer, og ingenting av det er et løfte. Den dekker det prosjektet har tenkt å gjøre, og ikke gjøre, i løpet av omtrent det neste året. Det som allerede er utgitt, står i [endringsloggen](/changelog/). Ideer og stemmer er velkomne i [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Neste: versjon 4.0

En stor utgivelse, fordi begge punktene under blir en del av [stabilitetskontrakten](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**Meglerlisten som datautgivelse.** I dag er listen en YAML-fil som hentes fra hovedgrenen. Planen:

- Meglerlisten, sjekklisten for sletting av kontoer og listen over personvernmyndigheter utgis som daterte, versjonerte, signerte utgivelser. YAML er fortsatt kilden bidragsytere redigerer; CI bygger en kompakt pakke av den.
- Oppdatering blir til «hent den nye utgivelsen», med et notat om hva som har endret seg, og krever ikke lenger en ny appversjon.
- Et valgfritt varsel om at det finnes en ny liste. Det er av som standard og spør én gang. Slår du det på, henter appen en liten fil høyst én gang i døgnet, og [personvernsiden](/no/privacy/) vil si det. Uten det kontaktes ingenting med mindre du trykker på oppdateringsknappen.

**MCP-serveren ikke lenger eksperimentell.** `delistd mcp` blir stabil når den er låst av en test og har holdt gjennom én utgivelse: en overflatetest og en test av skjemaenes portabilitet fastlåser verktøynavn, argumenter og skjemaer, og en CI-jobb kontrollerer den med en annen klient. Til da står den utenfor kontrakten.

## Ikke planlagt

- **En driftet versjon.** Det finnes ingen konto, synkronisering eller telemetri, og prosjektet mottar aldri dataene dine. En tjeneste som lagret opplysningene dine, ville brutt med det, så Delistd forblir noe du kjører selv.
- **Alt som tar kontakt med prosjektet på egen hånd.** Den eneste valgfrie utgående sjekken på veikartet er varselet om meglerlisten ovenfor, og det er slått av som standard.

## Vurderes

- **Et designsystem.** Et dokumentert sett med komponenter og tokens, en stilguideside som viser hver enkelt i alle tilstander, og en tilgjengelighetssjekk i CI. Grensesnittet har allerede delene; dette ville skrive dem ned og holde dem helhetlige.
- **Grensesnittinnstillinger.** Flere valg for hvordan grensesnittet ser ut og oppfører seg. Hvilke er åpent; si fra i Discussions.
- **Mac App Store, iPhone og iPad.** Undersøkes. En sandkasset Mac-app rundt nettgrensesnittet kan begrense nettleserautomatisering og planlagte kjøringer. iPhone og iPad er vanskeligere: iOS lar ikke en app kjøre i bakgrunnen slik Delistd overvåker innboksen din, så det ville blitt en annen app, ikke en portering. Foreløpig undersøker vi bare. Signerte og notariserte nedlastinger utenfor Store kommer først; selve Store forblir research.

## Nylig utgitt

- Brev for Storbritannia og Hongkong, slik at hvert av de 19 landene med en lokal personvernlov får et brev for sin egen lov (3.7).
- Et oppfølgingsbrev når en megler ikke har svart innen fristen, også som tyrkisk KVKK-versjon, og et valg om å sende bare navn, e-post og land.
- Svar fra et annet domene, eller fra et underdomene til meglerens eget, knyttes til riktig forespørsel. Svar som ikke passer noe sted, vises i en liste, slik at du kan legge ett under en megler for hånd, i appen og gjennom MCP.
- Flere britiske meglere, tre myndigheter til (Indonesia, Taiwan, Hongkong) og klagevarsler, som de tyrkiske og japanske innsendingsreglene, på ditt eget språk.
- En layoutsjekk i CI som laster nettstedet og appen på alle 35 språk og feiler ved avkuttet eller overflytende tekst.
- Svar som ber om en mobil annonserings-ID flagges, og du kan svare uten å sende den til andre (3.5).
- Sjekklisten for sletting av kontoer, med lenke til hver tjenestes egen slettside.
- En [interaktiv demo](/try/no/) med oppdiktede data, på 35 språk.
