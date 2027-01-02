<!-- description: Trin-for-trin-opsætning for førstegangsbrugere: download Delistd, opret en Gmail-app-adgangskode, kør opsætningsguiden og send Deres første anmodninger om sletning. -->

# Kom i gang, trin for trin

Denne vejledning er til folk, der aldrig har brugt en kommandolinje eller et selvhostet værktøj. Den tager omkring 15 minutter. Hvis De går i stå, så spring til [Fejlfinding](#fejlfinding).

Delistd kører på Deres egen computer og har ingen server hos os. Hvor Deres data havner:

- **Deres mailudbyder** (Gmail osv.): modtager de mails, Delistd sender, og lader det læse svar ved hjælp af Deres app-adgangskode.
- **Datamæglerne**: modtager Deres anmodninger om sletning, som indeholder Deres navn og de oplysninger, De har indtastet. Afmeldingsformularer og bekræftelseslinks åbner også mæglernes websteder. Alle mæglere, De skriver til, modtager dem, også dem der viser sig ikke at have noget om Dem.
- **GitHub**: kun hvis De klikker på „Opdatér mæglerlisten“ (eller kører `delistd update`), og så henter Delistd en offentlig fil. Ingen af Deres oplysninger sendes.
- **Deres AI-agent**: kun hvis De slår [MCP-funktionen](mcp.md) til.

Intet sendes til Delistd-projektet, og der er ingen sporing eller telemetri.

## Før De starter

De skal bruge:

- En computer med macOS, Windows eller Linux. Delistd er ikke en telefon-app.
- En mailadresse, De gerne vil sende fra (Gmail, iCloud, Fastmail og andre virker). Delistd sender hver anmodning om sletning derfra, så mæglernes svar lander i Deres indbakke.
- Deres navn og, hvis De vil have mæglerne til at finde Dem pålideligt, Deres postadresse.

De behøver **ikke** kunne programmere.

## Trin 1: Beslut, hvordan mails sendes

Delistd kan sende mails for Dem eller give dem til Dem, så De selv sender dem. Vælg nu, for det afgør, hvad De skal indtaste senere.

| | Delistd sender dem | De sender dem selv |
|---|---|---|
| Opsætning | Ét ekstra trin: opret en app-adgangskode (nedenfor) | Intet at sætte op |
| Adgangskode givet til Delistd | En app-adgangskode, ikke Deres rigtige | Ingen |
| Indsats pr. mægler | Intet ved afsendelse; nogle svar kræver, at De gør noget | Åbn, gennemgå og send hver mail manuelt |
| Velegnet til | De fleste | Folk, der ikke vil give noget værktøj adgang til mail |

Hvis De vælger "send dem selv", så spring frem til [Trin 5](#trin-5-brug-setup-guiden) og vælg indstillingen **Spring over** på mailsiden. Se [Send manuelt](#send-manuelt) for, hvordan det fungerer.

## Trin 2: Hent en app-adgangskode (Gmail)

Delistd beder ikke om Deres Google-adgangskode. Det beder om en **app-adgangskode**, en separat adgangskode på 16 tegn, som Google genererer til én app. Den kan kun sende og læse mail, De kan slette den når som helst, og Deres rigtige Google-adgangskode forbliver privat.

Delistd bruger ikke "Log ind med Google" (OAuth). Google kræver en app-gennemgang til det, som et selvhostet open source-værktøj rimeligvis ikke kan bestå. En app-adgangskode er det understøttede alternativ.

1. Gå til [myaccount.google.com/security](https://myaccount.google.com/security) og log ind.
2. Find **2-trinsbekræftelse** (2-Step Verification). Hvis der står **Fra** (Off), så slå den til og følg vejledningen (et telefonnummer eller en autentificeringsapp er fint). App-adgangskoder er ikke tilgængelige uden den.
3. Åbn [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Hvis siden siger, at indstillingen "isn't available for your account", så se [Fejlfinding](#fejlfinding).
4. Skriv et navn som `Delistd` og klik på **Create**.
5. Google viser en adgangskode på 16 tegn i en gul boks, f.eks. `abcd efgh ijkl mnop`. Kopier den nu. Google viser den ikke igen. Mellemrum gør ingen forskel, når De indsætter den i Delistd.

Lad det vindue stå åbent, eller indsæt adgangskoden et midlertidigt sted indtil Trin 5.

Bruger De en anden udbyder? [Udbydertabellen](email-providers.md) viser, hvad hver enkelt kræver (iCloud og Fastmail bruger også app-adgangskoder; Proton Mail kræver sin Bridge-app).

## Trin 3: Download Delistd

Vælg den linje, der passer til Deres computer.

**macOS eller Linux med Homebrew** (åbn appen Terminal og indsæt disse to linjer):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, eller macOS/Linux uden Homebrew:**

1. Åbn [siden Releases](https://github.com/drumandbytes/delistd/releases/latest).
2. Under **Assets** skal De downloade filen til Deres system:
   - Windows: filen, der ender på `_windows_amd64.exe` (for eksempel `delistd_<version>_windows_amd64.exe`)
   - Mac med Apple-chip (M1 eller nyere): `_darwin_arm64.tar.gz`
   - Mac med Intel-chip: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (eller `_arm64` på ARM)
3. Læg den et sted, der er nemt at finde, for eksempel i mappen Downloads. På en Mac eller Linux dobbeltklikker De på `.tar.gz` for at pakke den ud.

Er De ikke sikker på, hvilken Mac De har? Apple-menuen > **Om denne Mac**: "Chip: Apple M…" betyder Apple-chip, "Processor: Intel" betyder Intel.

Windows kan vise en blå skærm med "Windows protected your PC" første gang, fordi filen ikke er kodesigneret. Klik på **More info** og derefter **Run anyway**. Hvis en Mac siger, at appen ikke kan åbnes, så se [Fejlfinding](#fejlfinding).

## Trin 4: Start Delistd

**Windows:** dobbeltklik på den `.exe`, De downloadede. Et sort vindue åbnes, og Deres browser åbner Delistd. Lad det sorte vindue stå åbent: lukker De det, stopper Delistd.

**macOS (downloadet fil):** dobbeltklik på den udpakkede `delistd`-fil. Terminal åbnes, og Deres browser åbner Delistd. Hvis macOS nægter, så se [Fejlfinding](#fejlfinding).

**macOS eller Linux med Homebrew:** åbn appen **Terminal** (tryk Cmd+mellemrum, skriv `Terminal`, tryk Enter), skriv `delistd` og tryk Enter.

**Linux (downloadet fil):** åbn en terminal i mappen med filen og kør `./delistd`.

Hvis Deres browser ikke åbner af sig selv, så åbn **<http://localhost:8080>**. Den adresse virker kun på Deres egen computer. Vil De bruge en anden port, så kør `delistd serve -p 3000` i stedet.

## Trin 5: Brug setup-guiden

Siden fører Dem gennem tre skærmbilleder.

**1. Velkommen.** Klik på **Kom i gang**. Foretrækker De et andet sprog, skifter vælgeren i sidens sidefod hele grænsefladen (35 sprog, se [languages.md](languages.md)); valget huskes i Deres browser.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-da-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-da-light.webp" alt="Skærmbilledet Deres oplysninger" width="420">
</picture>

**2. Deres oplysninger.** Indtast Deres navn, Deres mailadresse og helst Deres adresse og Deres land. Mæglerne matcher anmodninger med poster ud fra disse, så jo mere præcise de er, desto flere poster bliver fundet. Det bliver på Deres computer. Valgfrie felter (telefon, fødselsdato, tidligere navne) hjælper, men er ikke påkrævet. Hver virksomhed, De skriver til, modtager de felter, De udfylder, så de valgfrie felter er en afvejning.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-da-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-da-light.webp" alt="Skærmbilledet Tilslut Deres mail med Gmail valgt" width="420">
</picture>

**3. Tilslut Deres mail.**

- **Mailudbyder:** vælg **Gmail** (eller Deres). Serverindstillingerne udfyldes automatisk. Ignorer rullemenuen **Serverindstillinger**.
- **Mailadresse:** Deres Gmail-adresse.
- **App-adgangskode:** indsæt koden på 16 tegn fra Trin 2.
- Klik på **Fortsæt**.

Vil De sende manuelt i stedet, så klik på **Spring over – jeg sender mailene selv** under knappen Fortsæt og lad felterne stå tomme.

Delistd tilbyder derefter at sende en **testmail** til Dem selv. Klik på den, tjek Deres indbakke (og spam-mappen), og fortsæt. Hvis testen fejler, så se [Fejlfinding](#fejlfinding).

## Trin 6: Send Deres første anmodninger

1. Åbn **Mæglere** i topmenuen. Læs **Før Deres første afsendelse**: her kan De se, hvor mange virksomheder der ville få en mail, og hvilke af Deres oplysninger hvert brev indeholder. Delistd ved ikke, hvem af dem der har Deres oplysninger: mange vil svare, at de intet har, og en sendt mail kan ikke kaldes tilbage.
2. Vælg, hvem der skal have Deres anmodninger, sæt eventuelt hak ved “Send kun de oplysninger, der er nødvendige for at finde mine poster”, og tryk på **Gem og tillad afsendelse**. Vil De se først, så åbn **Avancerede afsendelsesfiltre** og tryk på **Forhåndsvis Send til alle**.
3. Klik på **Send til alle**. De bliver først bedt om at bekræfte, hvor mange virksomheder der får en mail nu. Delistd sender op til 450 mails om dagen (lige under Gmails grænse) og fortsætter ved næste kørsel, indtil alle mæglere er kontaktet.
4. Lad det være i nogle dage. **Oversigt** viser, hvem der har svaret, og hvad der kræver Dem.

Send til alle sender mail til de mæglere, der tager imod anmodninger pr. mail (over 750 med hele listen). De øvrige tager kun imod en afmeldingsformular på deres eget websted; siden Mæglere markerer dem og linker til formularen, og dem udfylder De selv.

Nogle mæglere svarer med et link, De skal klikke på, eller en formular, De skal udfylde. Delistd lister dem på siden **Pipeline**, så De kan se, hvad der kræver Dem. [Mæglersvar](broker-replies.md) forklarer, hvad hver svartype betyder.

Deres land afgør brevet. EU- og EØS-profiler sender GDPR-brevet, og på mæglerens sprog, hvor der findes en oversættelse. De 20 lande med et brev efter lokal lov, fra Storbritannien, Brasilien og Mexico til Tyrkiet, Saudi-Arabien og Singapore, får et brev skrevet til deres egen lov (UK GDPR-brevet er på engelsk), og beboere i Colorado kan under **Indstillinger** vælge brevet efter Colorado Privacy Act. [templates.md](templates.md) har listen.

Mæglere lægger folk på deres lister igen med tiden, så gentag med få ugers mellemrum. Vil De have Delistd til at gøre det automatisk, så åbn **Indstillinger → Automatisering** og installer tidsplanen.

## Send manuelt

Når indstillingen Spring over er valgt, sender Delistd aldrig noget. På siden **Mæglere** har hver mægler et **Mail**-link, der viser den færdige besked med en knap **Åbn i mailapp**. Send den fra Deres sædvanlige mailprogram, og tryk derefter på **Markér som sendt**, så Delistd holder styr på den. Det går langsommere med over 1.400 mæglere, så mange bruger det til en håndfuld vigtige og lader Delistd sende resten.

## Fejlfinding

**Siden "App passwords" siger, at den ikke er tilgængelig.** Google skjuler den, når 2-trinsbekræftelse er slået fra, for konti med Advanced Protection og for mange arbejds- eller skolekonti (Google Workspace), hvor administratoren har slået den fra. Løsning: slå 2-trinsbekræftelse til, eller brug en personlig Gmail-adresse, eller brug indstillingen Spring over og send manuelt.

**Testmailen fejler med "authentication failed" eller "username and password not accepted".** App-adgangskoden blev tastet forkert eller er tilbagekaldt. Opret en ny i Trin 2 og indsæt den igen under **Indstillinger**. Brug app-adgangskoden, ikke Deres Google-adgangskode.

**Afsendelsen stopper med "says the sending limit was reached".** Deres mailudbyder har sat en grænse for Dem for en stund (en daglig grænse eller for mange loginforsøg i træk). Indstillingerne er i orden: opret ikke app-adgangskoden igen. Grænser nulstilles normalt inden for 24 timer, og Delistd genoptager, hvor det slap, næste gang det kører. Hvis det bliver ved, så sæt `daily_send_limit` lavere end Deres udbyders grænse.

**Testmailen kommer aldrig frem.** Tjek spam. Tjek derefter Deres Gmail-mappe **Sendt**: hvis den ligger der, virkede afsendelsen.

**macOS: "can't be opened because Apple cannot check it for malicious software".** Filen er usigneret. Enten højreklikker De på den, vælger **Åbn** og derefter **Åbn** igen, eller De kører dette én gang i Terminal fra mappen med filen:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` indlæses ikke.** Sørg for, at det sorte vindue eller Terminal-vinduet fra Trin 4 stadig er åbent. Hvis et andet program bruger port 8080, så kør `delistd serve -p 3000` og besøg `http://localhost:3000`.

**Jeg lukkede vinduet, og Delistd stoppede.** Start det igen som i Trin 4. Deres indstillinger og Deres historik er gemt og kommer tilbage.

**Jeg vil helst ikke lade et vindue stå åbent.** Brug **Indstillinger → Automatisering** til at få Deres computer til at køre Delistd efter en tidsplan i baggrunden.

Går De stadig i stå? [Opret en issue](https://github.com/drumandbytes/delistd/issues/new) og skriv, hvilket trin der fejlede, og hvad skærmen viste. Indsæt aldrig Deres app-adgangskode i en issue.

## Hvad så

- Fanen **Konti** viser, hvor De sletter Deres konto på sociale medier, i butikker, på datingsider og andre tjenester, der ikke tager imod fjernelsesmails: [account-checklist.md](account-checklist.md)
- [security.md](security.md): hvor Deres data og adgangskoder opbevares, og hvad Delistd vil og ikke vil gøre med dem
- [broker-replies.md](broker-replies.md): hvad De gør med hver slags svar
- [multi-profile.md](multi-profile.md): at sende for en partner eller et familiemedlem også
- [commands.md](commands.md): den fulde kommando- og indstillingsreference, når De vil have mere kontrol
