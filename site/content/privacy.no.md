---
title: "Personvern"
description: "Hva dette nettstedet samler inn (uten informasjonskapsler, kun samlede besøkstall), hva Delistd-verktøyet på maskinen din ikke samler inn (ingenting om hvordan du bruker det når oss), og hva Drumandbytes OÜ oppbevarer når du ber om betalt oppsettshjelp."
---

Dette er en oversettelse for å gjøre det lettere å lese; den engelske versjonen er den gjeldende.

Tre ulike ting ligger under dette navnet, og de har svært ulike svar: verktøyet og dette nettstedet, som samler inn nesten ingenting, og den valgfrie betalte oppsettstjenesten, som oppbevarer noen av opplysningene dine.

## Verktøyet

Delistd kjører på din egen maskin. Profilen din, meglerne du har kontaktet og
alle svarene du har mottatt blir i en lokal database på den maskinen.
Forespørslene om sletting går rett fra e-postkontoen din til megleren.

Ingenting sendes til oss. Det finnes ingen konto, ingen synkronisering, ingen
telemetri og ingen av våre servere på veien. Vi kunne ikke fortalt deg hvor mange
som bruker Delistd, eller hvilke meglere de har skrevet til, fordi vi aldri
mottar noe av det.

Dette følger av hvordan verktøyet er bygget, og du kan kontrollere det i
kildekoden.

### Hva som forlater maskinen din

Dette er de eneste tilkoblingene Delistd oppretter. Hver av dem kan sees i kildekoden.

| Til | Hva den får | Når |
| --- | --- | --- |
| E-postleverandøren din | Slettingsforespørslene du sender (SMTP), og en pålogging for å lese svarene (IMAP). Hvis du slår på kopier (av som standard), sendes hver e-post også til din egen adresse | Når du sender eller søker etter svar |
| Datameglerne | Selve forespørselen: navnet ditt og opplysningene du har skrevet inn, på e-post fra din egen postboks. Reservasjonsskjemaer og bekreftelseslenker åpnes på meglerens eget nettsted | Når du sender, fyller ut et skjema eller bekrefter en lenke |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | En nedlasting av den offentlige meglerlisten. Ingen av opplysningene dine; forespørselen sier bare `delistd-update-brokers` | Bare når du kjører `delistd update` eller trykker på knappen i Innstillinger. Hvis du slår på varselet om nye lister (av som standard), spør Delistd også én gang om dagen. En AI-assistent som er koblet til Delistd, kan også spørre. |
| Microsoft | Påloggingen, for Outlook.com-, Hotmail- og Live-kontoer | Ved pålogging og når tokenet fornyes |
| AI-assistenten din | Det verktøyene returnerer, hvis du kjører `delistd mcp` og godkjenner en batch | Bare mens `delistd mcp` kjører |

Ingenting annet kontaktes. Delistd sjekker ikke etter nye versjoner, laster ikke skrifter eller skript fra andre nettsteder og sender ikke krasjrapporter. [Sikkerhets- og personvernmodellen](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) viser hvor hvert av disse punktene håndheves i koden.

### Pålogging til Outlook.com

Microsoft godtar bare OAuth for Outlook.com-, Hotmail- og Live-kontoer. Hvis du
bruker denne påloggingen, godkjenner du Delistd på Microsofts egen side, og
datamaskinen din snakker direkte med Microsoft. Påloggingen (et oppdateringstoken)
lagres på datamaskinen din, kryptert som et passord, og brukes bare til å sende
forespørslene dine og lese svar. Drumandbytes har registrert «Delistd»-appen hos
Microsoft, men mottar ingen tokens, ingen e-post og ingen liste over hvem som har
logget inn. Microsoft, som leverandør av kontoen din, behandler påloggingen etter
sine egne personvernvilkår. Microsoft viser appen på godkjenningssiden sin som fra en bekreftet utgiver (Drumandbytes OÜ). Du kan når som helst trekke tilbake Delistd i
apptillatelsene til Microsoft-kontoen din.

## Dette nettstedet

Nettstedet består av statiske sider som leveres av Cloudflare Pages. Cloudflare
står foran det og fører to slags samlede tall:

- Sidevisninger (Cloudflare Web Analytics): hvilke sider som besøkes, omtrent
  hvor mange ganger, og henvisende nettsteder.
- Henvisninger: hvilket nettsted eller hvilken lenke som sendte et besøk: navnet
  på det henvisende nettstedet (eller en kort merkelapp vi legger til på våre egne
  lenker) og sidestien, uten spørringsstrengen. Oppbevares i tre måneder.

Ingen av dem setter informasjonskapsler, bruker en identifikator på tvers av
nettsteder eller lagrer IP-adressen din. Vi har ingen mulighet til å utpeke deg i
dem, og det er også grunnen til at det ikke er noe banner om
informasjonskapsler du må klikke deg gjennom.

Én databehandler er involvert i å levere denne siden til deg:

| Hvem | Hva de ser | Hvorfor |
| --- | --- | --- |
| Cloudflare | IP-adressen din og forespørselshodene, slik enhver webserver gjør | Levere nettstedet, samlede besøkstall |

## Betalt oppsett og støtte

Verktøyet og dette nettstedet ser aldri innloggingsopplysningene dine eller svarene fra meglerne. Hvis du ber [Drumandbytes OÜ](/no/support/) om et tilbud, eller betaler for oppsettshjelp, er det et eget forhold, og Drumandbytes OÜ (Estland, detaljer nedenfor) er behandlingsansvarlig for det som inngår.

Hva vi samler inn fra deg: navnet og e-postadressen din, det du forteller oss om oppsettet ditt (operativsystem, land, e-postleverandør), tidspunktet du velger, og faktureringsopplysningene på en faktura. Du må gi oss disse for at vi skal kunne gi tilbud og utføre arbeidet.

| Hva | Hvorfor | Hvor lenge |
| --- | --- | --- |
| Navn, e-postadresse og det du skrev til oss | For å svare deg, gi tilbud og utføre arbeidet | Så lenge henvendelsen eller arbeidet er åpent; hvis du ikke blir kunde, slettes det |
| Korrespondanse med kunder | For å støtte deg og håndtere eventuelle krav | Inntil tre år etter arbeidet, deretter slettet |
| Faktureringsopplysninger på en faktura | For å fakturere deg og oppfylle regnskapspliktene våre | Sju år, slik den estiske regnskapsloven krever |

Direkte oppsettsøkter tas ikke opp. Under en økt kan vi se skjermen din, som kan vise profilen din eller svar fra meglere, men vi beholder ingenting av det. Du skriver inn passordet til e-postkontoen på din egen datamaskin; vi mottar det aldri, skriver det ikke ned og beholder ingen tilgang til maskinen din etterpå.

Hvem andre som håndterer det: Vi bruker noen få leverandører til å drifte dette, og de handler etter våre instruksjoner:

| Hvem | Hva de håndterer | Hvorfor |
| --- | --- | --- |
| Stripe | Betalingsopplysningene dine og fakturaen | Ta betaling, kvitteringer og eventuell skatt |
| E-postleverandøren vår | Meldingene dine til og fra oss | Svare deg |

Noen av disse leverandørene kan behandle opplysninger utenfor EØS. Når de gjør det, støtter de seg på garantier som loven anerkjenner, for eksempel en beslutning om tilstrekkelig beskyttelsesnivå eller standardkontraktsbestemmelser. Vi selger ikke opplysningene dine og bruker dem ikke til markedsføring, og vi tar ingen automatiserte avgjørelser om deg.

[Vilkårene for betalt oppsett](/support/terms/) dekker resten.

## Behandlingsgrunnlag

Samlet analyse uten informasjonskapsler på et offentlig nettsted: berettiget
interesse, artikkel 6 nr. 1 bokstav f i GDPR. Å vite omtrent hvor mange som finner prosjektet
er forholdsmessig, og det kan ikke identifisere noen.

Betalt oppsett og støtte: å ta skritt du ber om før en avtale og å oppfylle den
(artikkel 6 nr. 1 bokstav b), og å oppbevare fakturaer fordi loven krever det
(artikkel 6 nr. 1 bokstav c).

## Rettighetene dine

Vi har ingen personopplysninger om deg fra dette nettstedet; ingenting lagres
utover de samlede tallene og det databehandlerne ovenfor oppbevarer i sine egne
logger. Det er altså ingenting av ditt vi kan eksportere eller slette.

Hvis du har skrevet til oss eller vært kunde, kan du be om å få vite hva vi har,
få det rettet eller slettet, be oss begrense bruken, motta det i et brukbart
format, eller protestere mot at vi bruker det. Sletting omfatter ikke fakturaer vi
er pålagt å beholde ved lov. Der vi støtter oss på samtykket ditt, kan du trekke
det tilbake når som helst. Skriv til <privacy@drumandbytes.com>, så svarer vi
innen en måned.

Hvis du bruker verktøyet, ligger dataene på datamaskinen din, under din kontroll.
Slett databasen, så er de borte.

## Hvem som er ansvarlig

Delistd drives av Drumandbytes OÜ (registerkode 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estland. Skriv til <privacy@drumandbytes.com> om alt på denne
siden, inkludert rettighetene ovenfor.

Du kan også ta opp hva som helst offentlig som en
[sak på GitHub](https://github.com/drumandbytes/delistd/issues/new).

Hvis du mener vi har gjort dette feil, kan du klage til den estiske
personvernmyndigheten (Andmekaitse Inspektsioon, <https://www.aki.ee>) eller, hvis
du er et annet sted i EU eller EØS, til din nasjonale personvernmyndighet; se [Personvernmyndigheter](/no/authorities/).
