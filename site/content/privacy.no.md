---
title: "Personvern"
description: "Hva dette nettstedet samler inn (uten informasjonskapsler, kun samlede besøkstall), hva Delistd-verktøyet på maskinen Deres ikke samler inn (ingenting om hvordan De bruker det når oss), og hva Drumandbytes OÜ oppbevarer når De ber om betalt oppsettshjelp."
---

Dette er en oversettelse for å gjøre det lettere å lese; den engelske versjonen er den gjeldende.

Tre ulike ting ligger under dette navnet, og de har svært ulike svar: verktøyet og dette nettstedet, som samler inn nesten ingenting, og den valgfrie betalte oppsettstjenesten, som oppbevarer noen av opplysningene Deres.

## Verktøyet

Delistd kjører på Deres egen maskin. Profilen Deres, meglerne De har kontaktet og
alle svarene De har mottatt blir i en lokal database på den maskinen.
Forespørslene om sletting går rett fra e-postkontoen Deres til megleren.

Ingenting sendes til oss. Det finnes ingen konto, ingen synkronisering, ingen
telemetri og ingen av våre servere på veien. Vi kunne ikke fortalt Dem hvor mange
som bruker Delistd, eller hvilke meglere de har skrevet til, fordi vi aldri
mottar noe av det.

Dette følger av hvordan verktøyet er bygget, og De kan kontrollere det i
kildekoden.

### Hva som forlater maskinen Deres

Dette er de eneste tilkoblingene Delistd oppretter. Hver av dem kan sees i kildekoden.

| Til | Hva den får | Når |
| --- | --- | --- |
| E-postleverandøren Deres | Slettingsforespørslene De sender (SMTP), og en pålogging for å lese svarene (IMAP). Hvis De slår på kopier (av som standard), sendes hver e-post også til Deres egen adresse | Når De sender eller søker etter svar |
| Datameglerne | Selve forespørselen: navnet Deres og opplysningene De har skrevet inn, på e-post fra Deres egen postboks. Reservasjonsskjemaer og bekreftelseslenker åpnes på meglerens eget nettsted | Når De sender, fyller ut et skjema eller bekrefter en lenke |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | En nedlasting av den offentlige meglerlisten. Ingen av opplysningene Deres; forespørselen sier bare `delistd-update-brokers` | Bare når De kjører `delistd update` eller trykker på knappen i Innstillinger. Hvis De slår på varselet om nye lister (av som standard), spør Delistd også én gang om dagen. En AI-assistent som er koblet til Delistd, kan også spørre. |
| Microsoft | Påloggingen, for Outlook.com-, Hotmail- og Live-kontoer | Ved pålogging og når tokenet fornyes |
| AI-assistenten Deres | Det verktøyene returnerer, hvis De kjører `delistd mcp` og godkjenner en batch | Bare mens `delistd mcp` kjører |

Ingenting annet kontaktes. Delistd sjekker ikke etter nye versjoner, laster ikke skrifter eller skript fra andre nettsteder og sender ikke krasjrapporter. [Sikkerhets- og personvernmodellen](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) viser hvor hvert av disse punktene håndheves i koden.

### Pålogging til Outlook.com

Microsoft godtar bare OAuth for Outlook.com-, Hotmail- og Live-kontoer. Hvis De
bruker denne påloggingen, godkjenner De Delistd på Microsofts egen side, og
datamaskinen Deres snakker direkte med Microsoft. Påloggingen (et oppdateringstoken)
lagres på datamaskinen Deres, kryptert som et passord, og brukes bare til å sende
forespørslene Deres og lese svar. Drumandbytes har registrert «Delistd»-appen hos
Microsoft, men mottar ingen tokens, ingen e-post og ingen liste over hvem som har
logget inn. Microsoft, som leverandør av kontoen Deres, behandler påloggingen etter
sine egne personvernvilkår. Microsoft viser appen på godkjenningssiden sin som fra en bekreftet utgiver (Drumandbytes OÜ). De kan når som helst trekke tilbake Delistd i
apptillatelsene til Microsoft-kontoen Deres.

## Dette nettstedet

Nettstedet består av statiske sider som leveres av Cloudflare Pages. Cloudflare
står foran det og fører to slags samlede tall:

- Sidevisninger (Cloudflare Web Analytics): hvilke sider som besøkes, omtrent
  hvor mange ganger, og henvisende nettsteder.
- Henvisninger: hvilket nettsted eller hvilken lenke som sendte et besøk: navnet
  på det henvisende nettstedet (eller en kort merkelapp vi legger til på våre egne
  lenker) og sidestien, uten spørringsstrengen. Oppbevares i tre måneder.

Ingen av dem setter informasjonskapsler, bruker en identifikator på tvers av
nettsteder eller lagrer IP-adressen Deres. Vi har ingen mulighet til å utpeke Dem i
dem, og det er også grunnen til at det ikke er noe banner om
informasjonskapsler De må klikke Dem gjennom.

Én databehandler er involvert i å levere denne siden til Dem:

| Hvem | Hva de ser | Hvorfor |
| --- | --- | --- |
| Cloudflare | IP-adressen Deres og forespørselshodene, slik enhver webserver gjør | Levere nettstedet, samlede besøkstall |

## Betalt oppsett og støtte

Verktøyet og dette nettstedet ser aldri innloggingsopplysningene Deres eller svarene fra meglerne. Hvis De ber [Drumandbytes OÜ](/no/support/) om et tilbud, eller betaler for oppsettshjelp, er det et eget forhold, og Drumandbytes OÜ (Estland, detaljer nedenfor) er behandlingsansvarlig for det som inngår.

Hva vi samler inn fra Dem: navnet og e-postadressen Deres, det De forteller oss om oppsettet Deres (operativsystem, land, e-postleverandør), tidspunktet De velger, og faktureringsopplysningene på en faktura. De må gi oss disse for at vi skal kunne gi tilbud og utføre arbeidet.

| Hva | Hvorfor | Hvor lenge |
| --- | --- | --- |
| Navn, e-postadresse og det De skrev til oss | For å svare Dem, gi tilbud og utføre arbeidet | Så lenge henvendelsen eller arbeidet er åpent; hvis De ikke blir kunde, slettes det |
| Korrespondanse med kunder | For å støtte Dem og håndtere eventuelle krav | Inntil tre år etter arbeidet, deretter slettet |
| Faktureringsopplysninger på en faktura | For å fakturere Dem og oppfylle regnskapspliktene våre | Sju år, slik den estiske regnskapsloven krever |

Direkte oppsettsøkter tas ikke opp. Under en økt kan vi se skjermen Deres, som kan vise profilen Deres eller svar fra meglere, men vi beholder ingenting av det. De skriver inn passordet til e-postkontoen på Deres egen datamaskin; vi mottar det aldri, skriver det ikke ned og beholder ingen tilgang til maskinen Deres etterpå.

Hvem andre som håndterer det: Vi bruker noen få leverandører til å drifte dette, og de handler etter våre instruksjoner:

| Hvem | Hva de håndterer | Hvorfor |
| --- | --- | --- |
| Stripe | Betalingsopplysningene Deres og fakturaen | Ta betaling, kvitteringer og eventuell skatt |
| E-postleverandøren vår | Meldingene Deres til og fra oss | Svare Dem |

Noen av disse leverandørene kan behandle opplysninger utenfor EØS. Når de gjør det, støtter de seg på garantier som loven anerkjenner, for eksempel en beslutning om tilstrekkelig beskyttelsesnivå eller standardkontraktsbestemmelser. Vi selger ikke opplysningene Deres og bruker dem ikke til markedsføring, og vi tar ingen automatiserte avgjørelser om Dem.

[Vilkårene for betalt oppsett](/support/terms/) dekker resten.

## Behandlingsgrunnlag

Samlet analyse uten informasjonskapsler på et offentlig nettsted: berettiget
interesse, artikkel 6 nr. 1 bokstav f i GDPR. Å vite omtrent hvor mange som finner prosjektet
er forholdsmessig, og det kan ikke identifisere noen.

Betalt oppsett og støtte: å ta skritt De ber om før en avtale og å oppfylle den
(artikkel 6 nr. 1 bokstav b), og å oppbevare fakturaer fordi loven krever det
(artikkel 6 nr. 1 bokstav c).

## Rettighetene Deres

Vi har ingen personopplysninger om Dem fra dette nettstedet; ingenting lagres
utover de samlede tallene og det databehandlerne ovenfor oppbevarer i sine egne
logger. Det er altså ingenting av Deres vi kan eksportere eller slette.

Hvis De har skrevet til oss eller vært kunde, kan De be om å få vite hva vi har,
få det rettet eller slettet, be oss begrense bruken, motta det i et brukbart
format, eller protestere mot at vi bruker det. Sletting omfatter ikke fakturaer vi
er pålagt å beholde ved lov. Der vi støtter oss på samtykket Deres, kan De trekke
det tilbake når som helst. Skriv til <privacy@drumandbytes.com>, så svarer vi
innen en måned.

Hvis De bruker verktøyet, ligger dataene på datamaskinen Deres, under Deres kontroll.
Slett databasen, så er de borte.

## Hvem som er ansvarlig

Delistd drives av Drumandbytes OÜ (registerkode 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estland. Skriv til <privacy@drumandbytes.com> om alt på denne
siden, inkludert rettighetene ovenfor.

De kan også ta opp hva som helst offentlig som en
[sak på GitHub](https://github.com/drumandbytes/delistd/issues/new).

Hvis De mener vi har gjort dette feil, kan De klage til den estiske
personvernmyndigheten (Andmekaitse Inspektsioon, <https://www.aki.ee>) eller, hvis
De er et annet sted i EU eller EØS, til Deres nasjonale personvernmyndighet; se [Personvernmyndigheter](/no/authorities/).
