---
title: "Spørsmål og svar"
description: "Klare svar om Delistd: hva verktøyet gjør, hva det trenger fra Dem, hvor dataene Deres havner, hva De kan vente av datameglerne, og hva De bør forberede til en betalt oppsettsøkt."
---

## Det grunnleggende

### Hva gjør Delistd?

Delistd sender forespørsler om sletting av data til datameglerne i listen sin, fra Deres egen e-postkonto, formulert etter hvor De bor (GDPR artikkel 17 for EU, Storbritannia og EØS; CCPA for California). Verktøyet leser svarene, sorterer dem og forteller Dem hvilke som krever noe av Dem. Det fører logg over hva som er sendt og når.

### Er det virkelig gratis?

Ja. Verktøyet, meglerlisten og dokumentasjonen har MIT-lisens. [Betalt oppsettshjelp](/no/support/) finnes for dem som helst ikke vil gjøre det alene, og ingenting i verktøyet er holdt tilbake for kunder.

### Hvor havner dataene mine?

Opplysningene Deres blir på Deres egen datamaskin til De sender dem til en megler. Forespørslene går fra e-postkontoen Deres til meglerne. Ingenting går til Delistd-prosjektet: ingen konto, ingen synkronisering, ingen telemetri. [Personvernsiden](/no/privacy/) har detaljene.

### Må jeg være teknisk anlagt?

Nei. [Trinn-for-trinn-veiledningen](/docs/) er skrevet for folk som aldri har brukt kommandolinjen, og tar omtrent 15 minutter. Hvis De heller vil ha noen med Dem, se [betalt oppsett](/no/support/).

## Hva det trenger

### Hva trenger jeg?

En datamaskin med macOS, Windows eller Linux (det er ikke en mobilapp), en e-postadresse å sende fra, og navnet Deres og helst postadressen Deres, siden meglerne bruker dem til å finne frem til oppføringene Deres.

### Hvorfor et app-passord og ikke det vanlige passordet?

Et app-passord er et eget passord på 16 tegn som e-postleverandøren Deres lager for én enkelt app. Det kan bare sende og lese e-post, og De kan slette det når som helst. Det virkelige passordet Deres blir aldri gitt til Delistd. Gmail, iCloud og Fastmail fungerer slik; Outlook.com, Hotmail og Live bruker Microsoft-pålogging; Proton Mail krever Bridge-appen sin.

### Bør jeg bruke hovedadressen min?

De kan, men en egen adresse til slettingsforespørsler holder svar og eventuell ny spam unna hovedinnboksen. Vi anbefaler det, og vi oppretter gjerne en sammen med Dem i en oppsettsøkt.

### Jeg vil ikke gi noe verktøy tilgang til e-posten min.

Bruk da alternativet «send dem selv». Delistd gjør hver e-post klar, De sender den fra Deres egen e-postapp og markerer den som sendt. Det går tregere, og derfor sender mange noen få selv og lar Delistd ta resten.

## Hva De kan vente

### Vil meglerne slette alt?

Ikke alle, og ingen kan love at de gjør det. Noen handler raskt, noen ber om et skjema eller legitimasjon, og noen svarer aldri. Delistd registrerer hva hver enkelt har svart og sender på nytt etter en tidsplan, fordi meglere legger folk inn igjen. Hvis en megler overser fristen, er eksportrapporten beviset Deres i en klage til personvernmyndigheten. Se [når en megler ignorerer Dem](/no/guides/when-a-broker-ignores-you/).

### Hvor lang tid tar det?

Etter GDPR må en megler svare innen en måned, og fristen kan forlenges i kompliserte saker. Californias lov gir 45 dager. Svarene kommer over flere uker, så regn med å sende på nytt.

### Finner Delistd ut hvor dataene mine er?

Nei. Det sender forespørsler til meglerne på listen som passer til landet og innstillingene Deres. Det søker ikke på nettet etter opplysningene Deres og vet ikke hvilke meglere som har dem. Mange vil derfor svare at de ikke har noe, og hver av dem har da sett opplysningene i brevet Deres. Før Deres første utsending viser det hvor mange selskaper det gjelder, og lar Dem snevre inn utvalget. Det kan ikke kontrollere at en megler faktisk har slettet noe, bare registrere hva den har svart.

## Listen og brevene

### Hvor mange meglere er det i listen?

Over 1 400. Med hele listen valgt sender Delistd e-post til over 750 av dem og lenker til reservasjonsskjemaer for over 200 til, som De fyller ut selv. De fleste av resten gjelder bare andre land, eller kjenner folk bare via informasjonskapsel eller enhets-ID, så en forespørsel med navn finner ingenting. En mindre, håndkontrollert liste med over 300 meglere er tilgjengelig med `send --list verified`. [Megleroversikten](/no/brokers/) viser dem alle.

### Hvilket brev sendes?

Det som gjelder for landet Deres: GDPR-brevet for EU, EØS og Storbritannia, ellers malen De har valgt. California og Colorado har egne (CCPA og Colorado Privacy Act), og hvert av de 20 landene med en egen personvernlov, fra Brasil, Mexico og Argentina til Japan, Tyrkia, Saudi-Arabia og Singapore, får et brev etter sin egen lov. Se [brev og myndigheter](/templates/).

### Hvilke språk støttes?

Grensesnittet finnes på 35 språk. GDPR-brev sendes på meglerens språk der det finnes en oversettelse (24 språk, inkludert engelsk), og klagebrev skrives på 24. Se [språk](/languages/).

### Hvem klager jeg til hvis en megler ignorerer meg?

Personvernmyndigheten Deres. Delistd har med 61 i hele verden, og `delistd export` og `delistd complaint` bruker den som gjelder for landet Deres. Se [når en megler ignorerer Dem](/no/guides/when-a-broker-ignores-you/).

### Kan jeg stole på et svar som sier at dataene mine er slettet?

Bare så langt avsenderen kan kontrolleres. Et svar som hevder at alt er gjort, eller at megleren ikke har data, endrer statusen Deres bare hvis mottakerens e-postserver stod inne for avsenderen, eller svaret siterer meldingen Deres. Ellers beholder Delistd det, merker det så De kan lese det, og lar statusen stå. Delistd kan heller ikke bekrefte at en megler faktisk har slettet noe.

### Er det en grense for hvor mange e-poster som sendes?

Ja. 450 per rullerende 24 timer som standard, regnet for hele postkassen, så to profiler som sender fra samme konto deler grensen. Meglere som fortsatt er innenfor ventetiden, hoppes over (31 dager hvis de ikke har svart, 180 hvis de har bekreftet sletting eller ikke har data), og hvis De kjører `delistd send` på nytt, fortsetter det der det stoppet.

### Hvorfor ble en listeoppdatering avvist?

En oppdatering av meglerlisten der mer enn 20 % av oppføringene har fått ny e-postadresse, ny reservasjonslenke eller nytt nettsted, eller er lagt til eller fjernet, avvises, fordi listen bestemmer hvor personopplysningene Deres sendes. Hvis De venter en slik oppdatering (en stor, legitim oppdatering teller), kjør `delistd update --force`; knappen i nettgrensesnittet tvinger den aldri gjennom.

## Kontoer De sletter selv

### Sletter Delistd Facebook-, Amazon- eller Spotify-kontoen min?

Nei. Disse tjenestene tar ikke imot slettingsforespørsler på e-post. [Kontosjekklisten](/accounts/) har 1 589 tjenester med siden der De sletter kontoen eller ber om at dataene Deres slettes, sortert etter kategori og land. De åpner hver lenke selv.

### Kan det sende e-post til en tjeneste for meg?

For ti tjenester som selv oppgir på siden sin at De skal sende en forespørsel på e-post: ja, men bare hvis De slår det på (Innstillinger, Kontosjekkliste), bare for kontoer De har merket som Deres, og bare etter at De har lest og sendt utkastet. Adressen er fastlagt i sjekklisten, en tjeneste får høyst én e-post per 25 dager, og automatisering sender dem aldri. Svarene knyttes til kontoen og vises der.

### Hva skjer med disse svarene i innboksen min?

De velger selv: legg dem i Delistd-mappen (standard), marker dem som lest, gi dem en etikett i Gmail og la dem ligge i innboksen, eller la dem være.

## Sikkerhet

### Er det trygt å la nettgrensesnittet stå på?

Det lytter bare på localhost og har ingen innlogging, så la det være slik. E-postpassord krypteres med en nøkkel knyttet til maskinen Deres og kan låses bak en passfrase. [Sikkerhetssiden](/no/security/) forklarer hva som lagres og hva hver kontroll gjør.

## Betalte oppsettsøkter

### Hva må jeg ha klart til en økt?

- En datamaskin De kan installere programvare på (macOS, Linux eller Windows).
- En e-postkonto De gjerne vil bruke utelukkende til slettingsforespørsler, eller vi oppretter en sammen.
- Telefonen Deres, hvis e-postleverandøren sender en kode når De logger inn.
- Navnet Deres og postadressen De vil at meglerne skal bruke.

De trenger ikke legitimasjon eller tekniske kunnskaper.

### Hva ser og beholder dere?

Under økten kan vi se skjermen Deres. Ingenting tas opp. De skriver inn passordet til e-postkontoen selv, på Deres egen maskin, og vi mottar det aldri og beholder ingen tilgang etterpå.

### Hvordan bestiller og betaler jeg, og hvordan endrer jeg en bestilling?

De får et tilbud med endelig pris, så avtaler vi et tidspunkt på e-post, og De betaler med kort. Tidspunkter tilbys minst 24 timer i forveien. Alt som er kortere varsel, er bare etter avtale, mot et tillegg på 10 €. De kan flytte en økt uten kostnad med 24 timers varsel. Hele ordlyden står i [vilkårene](/support/terms/).

### Tilbyr dere en driftet versjon?

Nei. En driftet kopi ville bety at vi oppbevarer innloggingsopplysningene til e-postkontoen Deres og personopplysningene Deres, så Delistd kjører på Deres egen maskin.

Mangler noe på denne siden, eller vil De si noen ord om hvordan Delistd fungerte for Dem? Bruk [tilbakemeldingsskjemaet på GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), eller skriv til [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) hvis De ikke bruker GitHub.
