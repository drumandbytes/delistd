---
title: "Spørsmål og svar"
description: "Klare svar om Delistd: hva verktøyet gjør, hva det trenger fra deg, hvor dataene dine havner, hva du kan vente av datameglerne, og hva du bør forberede til en betalt oppsettsøkt."
---

## Det grunnleggende

### Hva gjør Delistd?

Delistd sender forespørsler om sletting av data til datameglerne i listen sin, fra din egen e-postkonto, formulert etter hvor du bor (GDPR artikkel 17 for EU, Storbritannia og EØS; CCPA for California). Verktøyet leser svarene, sorterer dem og forteller deg hvilke som krever noe av deg. Det fører logg over hva som er sendt og når.

### Er det virkelig gratis?

Ja. Verktøyet, meglerlisten og dokumentasjonen har MIT-lisens. [Betalt oppsettshjelp](/no/support/) finnes for dem som helst ikke vil gjøre det alene, og ingenting i verktøyet er holdt tilbake for kunder.

### Hvor havner dataene mine?

Opplysningene dine blir på din egen datamaskin. Forespørslene går fra e-postkontoen din til meglerne, og det er hele poenget med verktøyet. Ingenting går til Delistd-prosjektet: ingen konto, ingen synkronisering, ingen telemetri. [Personvernsiden](/no/privacy/) har detaljene.

### Må jeg være teknisk anlagt?

Nei. [Trinn-for-trinn-veiledningen](/docs/) er skrevet for folk som aldri har brukt kommandolinjen, og tar omtrent 15 minutter. Hvis du heller vil ha noen med deg, se [betalt oppsett](/no/support/).

## Hva det trenger

### Hva trenger jeg?

En datamaskin med macOS, Windows eller Linux (det er ikke en mobilapp), en e-postadresse å sende fra, og navnet ditt og helst postadressen din, siden meglerne bruker dem til å finne frem til oppføringene dine.

### Hvorfor et app-passord og ikke det vanlige passordet?

Et app-passord er et eget passord på 16 tegn som e-postleverandøren din lager for én enkelt app. Det kan bare sende og lese e-post, og du kan slette det når som helst. Det virkelige passordet ditt blir aldri gitt til Delistd. Gmail, iCloud og Fastmail fungerer slik; Outlook.com, Hotmail og Live bruker Microsoft-pålogging; Proton Mail krever Bridge-appen sin.

### Bør jeg bruke hovedadressen min?

Du kan, men en egen adresse til slettingsforespørsler holder svar og eventuell ny spam unna hovedinnboksen. Vi anbefaler det, og vi oppretter gjerne en sammen med deg i en oppsettsøkt.

### Jeg vil ikke gi noe verktøy tilgang til e-posten min.

Bruk da alternativet «send dem selv». Delistd gjør hver e-post klar, du sender den fra din egen e-postapp og markerer den som sendt. Det går tregere, og derfor sender mange noen få selv og lar Delistd ta resten.

## Hva du kan vente

### Vil meglerne slette alt?

Ikke alle, og ingen kan love at de gjør det. Noen handler raskt, noen ber om et skjema eller legitimasjon, og noen svarer aldri. Delistd registrerer hva hver enkelt har svart og sender på nytt etter en tidsplan, fordi meglere legger folk inn igjen. Hvis en megler overser fristen, er eksportrapporten beviset ditt i en klage til personvernmyndigheten. Se [når en megler ignorerer deg](/no/guides/when-a-broker-ignores-you/).

### Hvor lang tid tar det?

Etter GDPR må en megler svare innen en måned, og fristen kan forlenges i kompliserte saker. Californias lov gir 45 dager. Svarene kommer over flere uker, så den første utsendelsen er starten, ikke slutten.

### Finner Delistd ut hvor dataene mine er?

Nei. Verktøyet sender forespørsler til meglerne i listen sin. Det søker ikke på nettet etter opplysningene dine og kan ikke bekrefte at en megler faktisk har slettet noe, bare registrere hva de har sagt.

## Betalte oppsettsøkter

### Hva må jeg ha klart til en økt?

- En datamaskin du kan installere programvare på (macOS, Linux eller Windows).
- En e-postkonto du gjerne vil bruke utelukkende til slettingsforespørsler, eller vi oppretter en sammen.
- Telefonen din, hvis e-postleverandøren sender en kode når du logger inn.
- Navnet ditt og postadressen du vil at meglerne skal bruke.

Du trenger ikke legitimasjon eller tekniske kunnskaper.

### Hva ser og beholder dere?

Under økten kan vi se skjermen din. Ingenting tas opp. Du skriver inn passordet til e-postkontoen selv, på din egen maskin, og vi mottar det aldri og beholder ingen tilgang etterpå.

### Hvordan bestiller og betaler jeg, og hvordan endrer jeg en bestilling?

Du får et tilbud med endelig pris, så avtaler vi et tidspunkt på e-post, og du betaler med kort. Tidspunkter tilbys minst 24 timer i forveien. Alt som er kortere varsel, er bare etter avtale, mot et tillegg på 10 €. Du kan flytte en økt uten kostnad med 24 timers varsel. Hele ordlyden står i [vilkårene](/support/terms/).

### Tilbyr dere en driftet versjon?

Nei, og det er bevisst. En driftet kopi ville bety at vi oppbevarer innloggingsopplysningene til e-postkontoen din og personopplysningene dine. Når du kjører det på din egen maskin, har du begge deler hos deg selv.

Mangler noe på denne siden, eller vil du si noen ord om hvordan Delistd fungerte for deg? Bruk [tilbakemeldingsskjemaet på GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), eller skriv til [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) hvis du ikke bruker GitHub. Hvis Delistd har vært nyttig, hjelper en stjerne på [GitHub](https://github.com/drumandbytes/delistd) eller en deling at det når flere.
