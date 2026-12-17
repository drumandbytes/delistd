<!-- description: Trin-for-trin-opsætning for førstegangsbrugere: download Delistd, opret en Gmail-app-adgangskode, kør opsætningsguiden og send dine første anmodninger om sletning. -->

# Kom i gang, trin for trin

Denne vejledning er til folk, der aldrig har brugt en kommandolinje eller et selvhostet værktøj. Den tager omkring 15 minutter. Hvis du går i stå, så spring til [Fejlfinding](#fejlfinding).

Delistd kører på din egen computer og har ingen server hos os. Hvor dine data havner:

- **Din e-mailudbyder** (Gmail osv.): modtager de e-mails, Delistd sender, og lader det læse svar ved hjælp af din app-adgangskode.
- **Datamæglerne**: modtager dine anmodninger om sletning, som indeholder dit navn og de oplysninger, du har indtastet. Det er hele pointen med værktøjet. Fravalgsformularer og bekræftelseslinks åbner også mæglernes websteder.
- **GitHub**: kun hvis du klikker på "update broker list" (eller kører `delistd update-brokers`), og så henter Delistd en offentlig fil. Ingen af dine oplysninger sendes.
- **Din AI-agent**: kun hvis du slår den eksperimentelle [MCP-funktion](mcp.md) til.

Intet sendes til Delistd-projektet, og der er ingen sporing eller telemetri.

## Før du starter

Du skal bruge:

- En computer med macOS, Windows eller Linux. Delistd er ikke en telefon-app.
- En e-mailadresse, du gerne vil sende fra (Gmail, iCloud, Fastmail og andre virker). Delistd sender hver anmodning om sletning derfra, så mæglernes svar lander i din indbakke.
- Dit navn og, hvis du vil have mæglerne til at finde dig pålideligt, din postadresse.

Du behøver **ikke** kunne programmere.

## Trin 1: Beslut, hvordan e-mails sendes

Delistd kan sende e-mails for dig eller give dem til dig, så du selv sender dem. Vælg nu, for det afgør, hvad du skal indtaste senere.

| | Delistd sender dem | Du sender dem selv |
|---|---|---|
| Opsætning | Ét ekstra trin: opret en app-adgangskode (nedenfor) | Intet at sætte op |
| Adgangskode givet til Delistd | En app-adgangskode, ikke din rigtige | Ingen |
| Indsats pr. mægler | Ingen, fuldt automatisk | Åbn, gennemgå og send hver e-mail manuelt |
| Velegnet til | De fleste | Folk, der ikke vil give noget værktøj adgang til e-mail |

Hvis du vælger "send dem selv", så spring frem til [Trin 5](#trin-5-brug-setup-guiden) og vælg indstillingen **Skip** på e-mailsiden. Se [Send manuelt](#send-manuelt) for, hvordan det fungerer.

## Trin 2: Hent en app-adgangskode (Gmail)

Mange spørger: "Skal jeg indtaste min Google-adgangskode?" Nej. Delistd beder om en **app-adgangskode**, en separat adgangskode på 16 tegn, som Google genererer til én app. Den kan kun sende og læse mail, du kan slette den når som helst, og din rigtige Google-adgangskode forbliver privat.

Delistd bruger ikke "Log ind med Google" (OAuth). Google kræver en app-gennemgang til det, som et selvhostet open source-værktøj rimeligvis ikke kan bestå. En app-adgangskode er det understøttede alternativ.

1. Gå til [myaccount.google.com/security](https://myaccount.google.com/security) og log ind.
2. Find **2-trinsbekræftelse** (2-Step Verification). Hvis der står **Fra** (Off), så slå den til og følg vejledningen (et telefonnummer eller en autentificeringsapp er fint). App-adgangskoder er ikke tilgængelige uden den.
3. Åbn [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Hvis siden siger, at indstillingen "isn't available for your account", så se [Fejlfinding](#fejlfinding).
4. Skriv et navn som `Delistd` og klik på **Create**.
5. Google viser en adgangskode på 16 tegn i en gul boks, f.eks. `abcd efgh ijkl mnop`. Kopier den nu. Google viser den ikke igen. Mellemrum gør ingen forskel, når du indsætter den i Delistd.

Lad det vindue stå åbent, eller indsæt adgangskoden et midlertidigt sted indtil Trin 5.

Bruger du en anden udbyder? [Udbydertabellen](email-providers.md) viser, hvad hver enkelt kræver (iCloud og Fastmail bruger også app-adgangskoder; Proton Mail kræver sin Bridge-app).

## Trin 3: Download Delistd

Vælg den linje, der passer til din computer.

**macOS eller Linux med Homebrew** (åbn appen Terminal og indsæt disse to linjer):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, eller macOS/Linux uden Homebrew:**

1. Åbn [siden Releases](https://github.com/drumandbytes/delistd/releases/latest).
2. Under **Assets** skal du downloade filen til dit system:
   - Windows: filen, der ender på `_windows_amd64.exe` (for eksempel `delistd_<version>_windows_amd64.exe`)
   - Mac med Apple-chip (M1 eller nyere): `_darwin_arm64.tar.gz`
   - Mac med Intel-chip: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (eller `_arm64` på ARM)
3. Læg den et sted, der er nemt at finde, for eksempel i mappen Downloads. På en Mac eller Linux dobbeltklikker du på `.tar.gz` for at pakke den ud.

Er du ikke sikker på, hvilken Mac du har? Apple-menuen > **Om denne Mac**: "Chip: Apple M…" betyder Apple-chip, "Processor: Intel" betyder Intel.

Windows kan vise en blå skærm med "Windows protected your PC" første gang, fordi filen ikke er kodesigneret. Klik på **More info** og derefter **Run anyway**. Hvis en Mac siger, at appen ikke kan åbnes, så se [Fejlfinding](#fejlfinding).

## Trin 4: Start Delistd

**Windows:** dobbeltklik på den `.exe`, du downloadede. Et sort vindue åbnes, og din browser åbner Delistd. Lad det sorte vindue stå åbent: lukker du det, stopper Delistd.

**macOS (downloadet fil):** dobbeltklik på den udpakkede `delistd`-fil. Terminal åbnes, og din browser åbner Delistd. Hvis macOS nægter, så se [Fejlfinding](#fejlfinding).

**macOS eller Linux med Homebrew:** åbn appen **Terminal** (tryk Cmd+mellemrum, skriv `Terminal`, tryk Enter), skriv `delistd` og tryk Enter.

**Linux (downloadet fil):** åbn en terminal i mappen med filen og kør `./delistd`.

Hvis din browser ikke åbner af sig selv, så åbn **<http://localhost:8080>**. Den adresse virker kun på din egen computer. Vil du bruge en anden port, så kør `delistd serve -p 3000` i stedet.

## Trin 5: Brug setup-guiden

Siden fører dig gennem tre skærmbilleder.

**1. Welcome.** Klik på **Get Started**. Foretrækker du et andet sprog, skifter vælgeren i sidens sidefod hele grænsefladen (35 sprog, se [languages.md](languages.md)); valget huskes i din browser.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-da-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-da-light.webp" alt="Skærmbilledet Your Information" width="420">
</picture>

**2. Your Information.** Indtast dit navn, din e-mailadresse og helst din adresse og dit land. Mæglerne matcher anmodninger med poster ud fra disse, så jo mere præcise de er, desto flere poster bliver fundet. Det bliver på din computer. Valgfrie felter (telefon, fødselsdato, tidligere navne) hjælper, men er ikke påkrævet.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-da-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-da-light.webp" alt="Skærmbilledet Connect Your Email med Gmail valgt" width="420">
</picture>

**3. Connect Your Email.**

- **Email provider:** vælg **Gmail** (eller din). Serverindstillingerne udfyldes automatisk. Ignorer rullemenuen **Server settings**.
- **Email address:** din Gmail-adresse.
- **App password:** indsæt koden på 16 tegn fra Trin 2.
- Klik på **Continue**.

Vil du sende manuelt i stedet, så klik på **Skip — I'll send the emails myself** under knappen Continue og lad felterne stå tomme.

Delistd tilbyder derefter at sende en **testmail** til dig selv. Klik på den, tjek din indbakke (og spam-mappen), og fortsæt. Hvis testen fejler, så se [Fejlfinding](#fejlfinding).

## Trin 6: Send dine første anmodninger

1. Åbn **Brokers** i topmenuen.
2. Klik på **Send to All**. Delistd sender op til 450 e-mails om dagen (lige under Gmails grænse) og fortsætter ved næste kørsel, indtil alle mæglere er kontaktet.
3. Lad det være i nogle dage. **Dashboard** viser, hvem der har svaret, og hvad der kræver dig.

Send to All sender e-mail til de mæglere, der tager imod anmodninger pr. e-mail (over 1.000 af de 1.300+ på listen). De øvrige tager kun imod en fravalgsformular på deres eget websted; siden Brokers markerer dem og linker til formularen, og dem udfylder du selv.

Nogle mæglere svarer med et link, du skal klikke på, eller en formular, du skal udfylde. Delistd lister dem på siden **Pipeline**, så du kan se, hvad der kræver dig. [Mæglersvar](broker-replies.md) forklarer, hvad hver svartype betyder.

Dit land afgør brevet. EU- og EØS-profiler sender GDPR-brevet, og på mæglerens sprog, hvor der findes en oversættelse. Brasilien, Mexico, Argentina, Sydafrika og Storbritannien får et brev skrevet til deres egen lov (UK GDPR-brevet er på engelsk), og beboere i Colorado kan under **Settings** vælge brevet efter Colorado Privacy Act. [templates.md](templates.md) har listen.

Mæglere genindlæser folk over tid, så gentag hver få uger. Vil du have Delistd til at gøre det automatisk, så åbn **Settings > Automation** og installer tidsplanen.

## Send manuelt

Når indstillingen Skip er valgt, sender Delistd aldrig noget. På siden **Brokers** har hver mægler et **Email**-link, der viser den færdige besked med en knap **Open in mail app**. Send den fra dit sædvanlige mailprogram, og tryk derefter på **Mark sent**, så Delistd holder styr på den. Det går langsommere med over 1.300 mæglere, så mange bruger det til en håndfuld vigtige og lader Delistd sende resten.

## Fejlfinding

**Siden "App passwords" siger, at den ikke er tilgængelig.** Google skjuler den, når 2-trinsbekræftelse er slået fra, for konti med Advanced Protection og for mange arbejds- eller skolekonti (Google Workspace), hvor administratoren har slået den fra. Løsning: slå 2-trinsbekræftelse til, eller brug en personlig Gmail-adresse, eller brug indstillingen Skip og send manuelt.

**Testmailen fejler med "authentication failed" eller "username and password not accepted".** App-adgangskoden blev tastet forkert eller er tilbagekaldt. Opret en ny i Trin 2 og indsæt den igen under **Settings**. Brug app-adgangskoden, ikke din Google-adgangskode.

**Afsendelsen stopper med "says the sending limit was reached".** Din e-mailudbyder har sat en grænse for dig for en stund (en daglig grænse eller for mange loginforsøg i træk). Indstillingerne er i orden: opret ikke app-adgangskoden igen. Grænser nulstilles normalt inden for 24 timer, og Delistd genoptager, hvor det slap, næste gang det kører. Hvis det bliver ved, så sæt `daily_send_limit` lavere end din udbyders grænse.

**Testmailen kommer aldrig frem.** Tjek spam. Tjek derefter din Gmail-mappe **Sendt**: hvis den ligger der, virkede afsendelsen.

**macOS: "can't be opened because Apple cannot check it for malicious software".** Filen er usigneret. Enten højreklikker du på den, vælger **Åbn** og derefter **Åbn** igen, eller du kører dette én gang i Terminal fra mappen med filen:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` indlæses ikke.** Sørg for, at det sorte vindue eller Terminal-vinduet fra Trin 4 stadig er åbent. Hvis et andet program bruger port 8080, så kør `delistd serve -p 3000` og besøg `http://localhost:3000`.

**Jeg lukkede vinduet, og Delistd stoppede.** Start det igen som i Trin 4. Dine indstillinger og din historik er gemt og kommer tilbage.

**Jeg vil helst ikke lade et vindue stå åbent.** Brug **Settings > Automation** til at få din computer til at køre Delistd efter en tidsplan i baggrunden.

Går du stadig i stå? [Opret en issue](https://github.com/drumandbytes/delistd/issues/new) og skriv, hvilket trin der fejlede, og hvad skærmen viste. Indsæt aldrig din app-adgangskode i en issue.

## Hvad så

- Fanen **Accounts** viser, hvor du sletter din konto på sociale medier, i butikker, på datingsider og andre tjenester, der ikke tager imod fjernelsesmails: [account-checklist.md](account-checklist.md)
- [security.md](security.md): hvor dine data og adgangskoder opbevares, og hvad Delistd vil og ikke vil gøre med dem
- [broker-replies.md](broker-replies.md): hvad du gør med hver slags svar
- [multi-profile.md](multi-profile.md): at sende for en partner eller et familiemedlem også
- [commands.md](commands.md): den fulde kommando- og indstillingsreference, når du vil have mere kontrol
