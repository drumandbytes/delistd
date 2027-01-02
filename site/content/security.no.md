---
title: "Sikkerhets- og personvernmodell"
description: "Hva Delistd lagrer, hva som forlater datamaskinen Deres, hvordan e-postpassord beskyttes, og kontrollene som gjelder for svar fra meglere, lenker og listeoppdateringer."
---

Dette er en oversettelse for å gjøre det lettere å lese; den engelske versjonen er den gjeldende.

Delistd kjører på Deres egen datamaskin. Denne siden forklarer hva det lagrer, hva det sender og hvordan det behandler input det ikke kan stole på. Kontrollene som beskrives, ligger i koden.

## Hva som forlater datamaskinen Deres

- Slettingsforespørslene sendes fra e-postkontoen Deres til meglerne. Delistd leser svar med en pålogging til Deres egen postboks. Hvis De slår på kopier (av som standard), sendes hver e-post også til Deres egen adresse.
- Reservasjonsskjemaer og bekreftelseslenker åpnes på meglerens eget nettsted.
- GitHub mottar en forespørsel om den offentlige meglerlisten når De ber om en oppdatering. Ingen av opplysningene Deres sendes. Hvis De slår på varselet om nye lister (av som standard), spør Delistd også én gang om dagen. En AI-assistent som er koblet til Delistd, kan også spørre.
- Outlook.com-kontoer logger inn direkte hos Microsoft.
- Ingenting sendes til Delistd-prosjektet. Det finnes ingen konto, synkronisering eller telemetri.

## Hva som lagres

Profilen, innstillingene og historikken Deres er filer under `~/.delistd`. Konfigurasjonsfilen kan bare leses av Dem. E-postpassord krypteres med en nøkkel som er knyttet til maskinen og brukeren Deres, så en kopiert fil virker ikke andre steder. De kan legge til en passfrase; deretter kan passordene ikke dekrypteres uten den, og det finnes ingen gjenoppretting hvis De glemmer den. Avmerkingene Deres på sjekklisten for sletting av kontoer lagres i historikkdatabasen og aldri i konfigurasjonsfilen.

## Nettgrensesnittet

Det lytter bare på localhost og har ingen pålogging. Det avviser forespørsler til andre vertsnavn og forespørsler som er startet av andre nettsteder. Kjører De det i en container, publiser porten bare på `127.0.0.1`.

## Svar er ikke til å stole på

- Et svar som lyder som «ferdig» eller «vi har ingen data om Dem» endrer bare statusen til en forespørsel hvis den mottakende e-postserveren sto inne for avsenderen (et bestått DMARC- eller DKIM-resultat) eller svaret siterer meldingen De sendte. Ellers lagres det slik at De kan lese det, og markeres for gjennomgang.
- En returmelding uten slikt bevis brukes aldri til å fjerne en megleradresse automatisk.
- Med flere profiler på én postboks arkiveres et svar under profilen hvis melding det siterer.
- Bekreftelseslenker åpnes bare hvis de bruker `https`, peker til den sendende meglerens eget domene og blir der gjennom hver omdirigering. Skjemaer fylles bare ut på meglerens egne `https`-sider.

## Meglerlisten

Oppdateringer er signert. Delistd avviser lister som ikke er signert med nøkkelen dens, og denne kontrollen kan ikke slås av. Listen avgjør hvor dataene Deres sendes. En oppdatering valideres før den erstatter noe, og Delistd avviser en oppdatering der mer enn 20 % av de eksisterende meglerne har endret e-postadresse, reservasjonslenke eller nettsted (eller er lagt til eller fjernet), med mindre De oppgir `--force`. Etter en oppgradering av Delistd har listen som er innebygd i den nye versjonen, forrang over en eldre nedlasting til De oppdaterer igjen.

## Sendegrenser

Den daglige grensen (450 som standard) telles for hele postboksen: profiler som sender fra samme konto deler den, og det samme gjør e-poster om sletting av kontoer. Delistd stopper etter tre mislykkede autentiseringer på rad.

Alle detaljer står i [sikkerhetsdokumentasjonen](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). For å melde fra om et problem kan De opprette en [GitHub-issue](https://github.com/drumandbytes/delistd/issues) eller skrive til {{< param supportEmail >}}.

## Meld fra om en sårbarhet

Ikke opprett en offentlig issue for en sikkerhetssårbarhet. Bruk [privat rapportering av sårbarheter](https://github.com/drumandbytes/delistd/security/advisories/new) på GitHub, eller skriv til contact@drumandbytes.com. De får en bekreftelse innen 5 virkedager og en første vurdering innen 10. Rettelser krediteres i utgivelsesnotatene. Den fullstendige retningslinjen står i [sikkerhetspolicyen til Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Ta aldri med et passord eller token.
