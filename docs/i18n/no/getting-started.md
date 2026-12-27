<!-- description: Trinn-for-trinn-oppsett for førstegangsbrukere: last ned Delistd, lag et app-passord for Gmail, kjør oppsettsveiviseren og send de første forespørslene om sletting. -->

# Kom i gang, steg for steg

Denne veiledningen er for folk som aldri har brukt en kommandolinje eller et selvdriftet verktøy. Den tar omtrent 15 minutter. Hvis du setter deg fast, gå til [Feilsøking](#feilsøking).

Delistd kjører på din egen datamaskin og har ingen server hos oss. Slik går dataene dine:

- **E-postleverandøren din** (Gmail osv.): mottar e-postene Delistd sender og lar det lese svar, ved hjelp av app-passordet ditt.
- **Datameglerne**: mottar forespørslene dine om sletting, som inneholder navnet ditt og eventuelle opplysninger du har lagt inn. Reservasjonsskjemaer og bekreftelseslenker åpner også meglernes nettsteder. Alle meglere du skriver til får dem, også de som viser seg ikke å ha noe om deg.
- **GitHub**: bare hvis du klikker «Oppdater datameglerlisten» (eller kjører `delistd update-brokers`), og da laster Delistd ned en offentlig fil. Ingen av opplysningene dine sendes.
- **KI-agenten din**: bare hvis du slår på den eksperimentelle [MCP-funksjonen](mcp.md).

Ingenting går til Delistd-prosjektet, og det finnes ingen sporing eller telemetri.

## Før du begynner

Du trenger:

- En datamaskin med macOS, Windows eller Linux. Delistd er ikke en mobilapp.
- En e-postadresse du gjerne vil sende fra (Gmail, iCloud, Fastmail og andre fungerer). Delistd sender hver forespørsel om sletting herfra, slik at svarene fra meglerne havner i innboksen din.
- Navnet ditt og, hvis du vil at meglerne skal finne deg pålitelig, postadressen din.

Du trenger **ikke** kunne programmere.

## Steg 1: Bestem hvordan e-postene sendes

Delistd kan sende e-postene for deg, eller gi dem til deg slik at du sender dem selv. Velg én nå, for det avgjør hva du skriver inn senere.

| | Delistd sender dem | Du sender dem selv |
|---|---|---|
| Oppsett | Ett ekstra steg: lag et app-passord (nedenfor) | Ingenting å sette opp |
| Passord gitt til Delistd | Et app-passord, ikke det virkelige | Ingen |
| Innsats per megler | Ingenting for utsendingen; noen svar krever noe av deg | Åpne, se over og send hver e-post for hånd |
| Passer for | De fleste | Folk som ikke vil gi noe verktøy tilgang til e-posten |

Hvis du velger «send dem selv», hopp videre til [Steg 5](#steg-5-kjør-oppsettsveiviseren) og velg alternativet **Hopp over** på e-postsiden. Se [Sende manuelt](#sende-manuelt) for hvordan det fungerer.

## Steg 2: Hent et app-passord (Gmail)

Mange spør: «Må jeg skrive inn Google-passordet mitt?» Nei. Delistd ber om et **app-passord**, et eget passord på 16 tegn som Google lager for én enkelt app. Det kan bare sende og lese e-post, du kan slette det når som helst, og det virkelige Google-passordet ditt forblir privat.

Delistd bruker ikke «Logg inn med Google» (OAuth). Google krever en appgjennomgang for det, som et selvdriftet verktøy med åpen kildekode ikke rimelig kan bestå. Et app-passord er det støttede alternativet.

1. Gå til [myaccount.google.com/security](https://myaccount.google.com/security) og logg inn.
2. Finn **2-trinns bekreftelse** (2-Step Verification). Hvis det står **Av**, slå det på og følg veiledningen (et telefonnummer eller en autentiseringsapp går fint). App-passord er ikke tilgjengelige uten det.
3. Åpne [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Hvis siden sier at innstillingen «ikke er tilgjengelig for kontoen din», se [Feilsøking](#feilsøking).
4. Skriv inn et navn som `Delistd` og klikk **Create**.
5. Google viser et passord på 16 tegn i en gul boks, for eksempel `abcd efgh ijkl mnop`. Kopier det nå. Google viser det ikke igjen. Mellomrom spiller ingen rolle når du limer det inn i Delistd.

Hold det vinduet åpent, eller lim passordet inn et midlertidig sted, til Steg 5.

Bruker du en annen leverandør? [Leverandørtabellen](email-providers.md) viser hva hver enkelt trenger (iCloud og Fastmail bruker også app-passord; Proton Mail trenger Bridge-appen sin).

## Steg 3: Last ned Delistd

Velg linjen som passer til datamaskinen din.

**macOS eller Linux med Homebrew** (åpne Terminal-appen og lim inn disse to linjene):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, eller macOS/Linux uten Homebrew:**

1. Åpne [utgivelsessiden](https://github.com/drumandbytes/delistd/releases/latest).
2. Under **Assets** laster du ned filen for systemet ditt:
   - Windows: filen som slutter på `_windows_amd64.exe` (for eksempel `delistd_<version>_windows_amd64.exe`)
   - Mac med Apple-brikke (M1 eller nyere): `_darwin_arm64.tar.gz`
   - Mac med Intel-brikke: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (eller `_arm64` på ARM)
3. Legg den et sted som er lett å finne, for eksempel i Nedlastinger-mappen. På Mac eller Linux dobbeltklikker du på `.tar.gz`-filen for å pakke den ut.

Usikker på hvilken Mac du har? Apple-menyen > **Om denne Macen**: «Brikke: Apple M…» betyr Apple-brikke, «Prosessor: Intel» betyr Intel.

Windows kan vise en blå skjerm med «Windows har beskyttet PC-en» første gang, fordi filen ikke er kodesignert. Klikk **Mer informasjon**, og deretter **Kjør likevel**. Hvis en Mac sier at appen ikke kan åpnes, se [Feilsøking](#feilsøking).

## Steg 4: Start Delistd

**Windows:** dobbeltklikk på `.exe`-filen du lastet ned. Et svart vindu åpnes, og nettleseren din åpner Delistd. La det svarte vinduet stå åpent: lukker du det, stopper Delistd.

**macOS (nedlastet fil):** dobbeltklikk på den utpakkede `delistd`-filen. Terminal åpnes, og nettleseren din åpner Delistd. Hvis macOS nekter, se [Feilsøking](#feilsøking).

**macOS eller Linux med Homebrew:** åpne **Terminal**-appen (trykk Cmd+mellomrom, skriv `Terminal`, trykk Enter), skriv `delistd` og trykk Enter.

**Linux (nedlastet fil):** åpne en terminal i mappen med filen og kjør `./delistd`.

Hvis nettleseren ikke åpnes av seg selv, åpne **<http://localhost:8080>**. Denne adressen fungerer bare på din egen datamaskin. Hvis du vil bruke en annen port, kjør `delistd serve -p 3000` i stedet.

## Steg 5: Kjør oppsettsveiviseren

Siden leder deg gjennom tre skjermbilder.

**1. Velkommen.** Klikk **Kom i gang**. Hvis du heller vil bruke et annet språk, bytter språkvelgeren i bunnteksten på siden hele grensesnittet (35 språk, se [languages.md](languages.md)); valget huskes i nettleseren din.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-no-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-no-light.webp" alt="Skjermbildet Opplysningene dine" width="420">
</picture>

**2. Opplysningene dine.** Skriv inn navnet ditt, e-postadressen din og helst adressen og landet ditt. Meglerne bruker disse til å finne frem til oppføringene dine, så jo mer nøyaktige de er, desto flere oppføringer blir funnet. Dette blir på datamaskinen din. Valgfrie felt (telefon, fødselsdato, tidligere navn) hjelper, men er ikke påkrevd. Hvert selskap du skriver til, får feltene du fyller ut, så de valgfrie feltene er en avveining.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-no-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-no-light.webp" alt="Skjermbildet Koble til e-posten din med Gmail valgt" width="420">
</picture>

**3. Koble til e-posten din.**

- **E-postleverandør:** velg **Gmail** (eller din). Serverinnstillingene fylles ut automatisk. Ignorer nedtrekkslisten **Serverinnstillinger**.
- **E-postadresse:** Gmail-adressen din.
- **App-passord:** lim inn koden på 16 tegn fra Steg 2.
- Klikk **Fortsett**.

For å sende manuelt i stedet klikker du **Hopp over - jeg sender e-postene selv** under Fortsett-knappen og lar feltene stå tomme.

Delistd tilbyr deretter å sende en **test-e-post** til deg selv. Klikk på den, sjekk innboksen (og søppelpostmappen), og fortsett. Hvis testen mislykkes, se [Feilsøking](#feilsøking).

## Steg 6: Send de første forespørslene

1. Åpne **Datameglere** i toppmenyen. Les **Før din første utsending**: der ser du hvor mange selskaper som ville fått en e-post, og hvilke av opplysningene dine hvert brev inneholder. Delistd vet ikke hvilke av dem som har opplysningene dine: mange vil svare at de ikke har noe, og en sendt e-post kan ikke kalles tilbake.
2. Velg hvem som skal få forespørslene dine, kryss eventuelt av for «Send bare opplysningene som trengs for å finne dataene mine», og trykk på **Lagre og tillat utsending**. Vil du se først, åpner du **Avanserte sendefiltre** og trykker på **Forhåndsvis Send til alle**.
3. Klikk **Send til alle**. Først blir du bedt om å bekrefte hvor mange selskaper som får e-post nå. Delistd sender inntil 450 e-poster per dag (like under Gmails grense) og fortsetter ved neste kjøring til alle meglerne er kontaktet.
4. La det være i noen dager. **Oversikt** viser hvem som har svart og hva som krever noe av deg.

Send til alle sender e-post til meglerne som tar imot forespørsler på e-post (over 1 000 av de 1 400+ i listen). Resten tar bare imot et reservasjonsskjema på sitt eget nettsted; siden Datameglere markerer dem og lenker til skjemaet, og dem fyller du ut selv.

Noen meglere svarer med en lenke du må klikke på eller et skjema du må fylle ut. Delistd lister disse på siden **Pipeline**, slik at du ser hva som krever noe av deg. [Svar fra meglere](broker-replies.md) forklarer hva hver type svar betyr.

Landet ditt avgjør brevet. Profiler i EU og EØS sender GDPR-brevet, og på meglerens språk der det finnes en oversettelse. De 20 landene med et lokallovsbrev, fra Storbritannia, Brasil og Mexico til Tyrkia, Saudi-Arabia og Singapore, får et brev skrevet for sin egen lov (UK GDPR-brevet er på engelsk), og innbyggere i Colorado kan velge brevet etter Colorado Privacy Act under **Innstillinger**. [templates.md](templates.md) har listen.

Meglere legger folk inn igjen over tid, så gjenta omtrent hver fjerde uke. For at Delistd skal gjøre det automatisk, åpne **Innstillinger → Automatisering** og installer tidsplanen.

## Sende manuelt

Når du har valgt Hopp over, sender Delistd aldri noe. På siden **Datameglere** har hver megler en **E-post**-lenke som viser den ferdige meldingen med en knapp **Åpne i e-postapp**. Send den fra den vanlige e-postappen din, og trykk deretter **Merk som sendt** slik at Delistd holder oversikt. Det går tregere med over 1 400 meglere, så mange bruker det til en håndfull viktige og lar Delistd sende resten.

## Feilsøking

**Siden «App-passord» sier at den ikke er tilgjengelig.** Google skjuler den når 2-trinns bekreftelse er av, for kontoer med avansert beskyttelse (Advanced Protection), og for mange jobb- eller skolekontoer (Google Workspace) der administratoren har slått den av. Løsning: slå på 2-trinns bekreftelse, eller bruk en personlig Gmail-adresse, eller bruk Hopp over-alternativet og send manuelt.

**Test-e-posten mislykkes med «authentication failed» eller «username and password not accepted».** App-passordet ble skrevet feil eller er trukket tilbake. Lag et nytt i Steg 2 og lim det inn igjen under **Innstillinger**. Bruk app-passordet, ikke Google-passordet ditt.

**Sendingen stopper med «says the sending limit was reached».** E-postleverandøren din har satt en midlertidig grense for deg (en daglig grense, eller for mange påloggingsforsøk på rad). Innstillingene er i orden: ikke lag app-passordet på nytt. Grenser nullstilles vanligvis innen 24 timer, og Delistd fortsetter der det stoppet neste gang det kjører. Hvis det fortsetter å skje, sett `daily_send_limit` lavere enn leverandørens grense.

**Test-e-posten kommer aldri frem.** Sjekk søppelposten. Sjekk deretter **Sendt**-mappen i Gmail: hvis den ligger der, fungerte sendingen.

**macOS: «kan ikke åpnes fordi Apple ikke kan sjekke den for skadelig programvare».** Filen er usignert. Enten høyreklikker du på den, velger **Åpne**, og deretter **Åpne** igjen, eller du kjører dette én gang i Terminal fra mappen som inneholder filen:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` lastes ikke.** Pass på at det svarte vinduet eller Terminal-vinduet fra Steg 4 fortsatt er åpent. Hvis et annet program bruker port 8080, kjør `delistd serve -p 3000` og gå til `http://localhost:3000`.

**Jeg lukket vinduet og Delistd stoppet.** Start det på nytt som i Steg 4. Innstillingene og historikken din er lagret og kommer tilbake.

**Jeg vil helst ikke ha et vindu stående åpent.** Bruk **Innstillinger → Automatisering** for å la datamaskinen kjøre Delistd etter en tidsplan i bakgrunnen.

Står du fortsatt fast? [Opprett en sak](https://github.com/drumandbytes/delistd/issues/new) og si hvilket steg som mislyktes og hva skjermen viste. Lim aldri app-passordet ditt inn i en sak.

## Hva nå

- Fanen **Kontoer** viser hvor du sletter kontoen din på sosiale medier, nettbutikker, datingtjenester og andre tjenester som ikke tar imot slettings-e-poster: [account-checklist.md](account-checklist.md)
- [security.md](security.md): hvor dataene og passordene dine lagres, og hva Delistd vil og ikke vil gjøre med dem
- [broker-replies.md](broker-replies.md): hva du gjør med hver type svar
- [multi-profile.md](multi-profile.md): å sende for en partner eller et familiemedlem også
- [commands.md](commands.md): den fullstendige kommando- og innstillingsreferansen når du vil ha mer kontroll
