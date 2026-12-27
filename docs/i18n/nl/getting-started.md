<!-- description: Stapsgewijze installatie voor nieuwe gebruikers: Delistd downloaden, een Gmail-app-wachtwoord aanmaken, de installatiewizard doorlopen en uw eerste verwijderverzoeken versturen. -->

# Aan de slag, stap voor stap

Deze handleiding is voor mensen die nog nooit een opdrachtregel of een zelfgehoste tool hebben gebruikt. Ze kost ongeveer 15 minuten. Komt u er niet uit, ga dan naar [Problemen oplossen](#problemen-oplossen).

Delistd draait op uw eigen computer en heeft geen server van ons. Waar uw gegevens naartoe gaan:

- **Uw e-mailprovider** (Gmail enzovoort): ontvangt de e-mails die Delistd verstuurt en laat Delistd met uw app-wachtwoord de reacties lezen.
- **De databrokers**: ontvangen uw verwijderverzoeken, die uw naam en alle gegevens bevatten die u hebt ingevuld. Opt-outformulieren en bevestigingslinks openen ook websites van brokers. Elke broker die u mailt, ontvangt ze, ook de brokers die niets over u blijken te hebben.
- **GitHub**: alleen als u op **Databrokerlijst bijwerken** klikt (of `delistd update-brokers` uitvoert); Delistd downloadt dan een openbaar bestand. Er worden geen gegevens van u meegestuurd.
- **Uw AI-agent**: alleen als u de experimentele [MCP-functie](mcp.md) inschakelt.

Er gaat niets naar het Delistd-project, en er is geen tracking of telemetrie.

## Voordat u begint

U hebt nodig:

- Een computer met macOS, Windows of Linux. Delistd is geen app voor telefoons.
- Een e-mailadres waarvandaan u graag verstuurt (Gmail, iCloud, Fastmail en andere werken). Delistd verstuurt elk verwijderverzoek daarvandaan, zodat de reacties van brokers in uw inbox terechtkomen.
- Uw naam en, als u wilt dat brokers u betrouwbaar vinden, uw postadres.

U hoeft niet te kunnen programmeren.

## Stap 1: Kies hoe e-mails worden verstuurd

Delistd kan de e-mails voor u versturen of ze aan u overhandigen om zelf te versturen. Kies nu, want dit bepaalt wat u later invoert.

| | Delistd verstuurt ze | U verstuurt ze zelf |
|---|---|---|
| Installatie | Eén extra stap: een app-wachtwoord aanmaken (hieronder) | Niets in te stellen |
| Wachtwoord dat aan Delistd wordt gegeven | Een app-wachtwoord, niet uw echte | Geen |
| Moeite per broker | Geen voor het verzenden; sommige antwoorden vragen iets van u | Elke e-mail met de hand openen, nalopen en versturen |
| Geschikt voor | De meeste mensen | Mensen die geen enkele tool toegang tot hun e-mail geven |

Kiest u "zelf versturen", ga dan door naar [Stap 5](#stap-5-doorloop-de-installatiewizard) en kies op de e-mailpagina de optie **Overslaan**. Zie [Met de hand versturen](#met-de-hand-versturen) voor hoe dat werkt.

## Stap 2: Een app-wachtwoord aanmaken (Gmail)

Delistd vraagt niet om uw Google-wachtwoord. Het vraagt om een **app-wachtwoord**, een apart wachtwoord van 16 tekens dat Google voor één app aanmaakt. Het kan alleen e-mail versturen en lezen, u kunt het op elk moment verwijderen en uw echte Google-wachtwoord blijft privé.

Delistd gebruikt geen "Inloggen met Google" (OAuth). Google eist daarvoor een app-beoordeling, die een zelfgehoste open-sourcetool redelijkerwijs niet kan doorstaan. Een app-wachtwoord is het ondersteunde alternatief.

1. Ga naar [myaccount.google.com/security](https://myaccount.google.com/security) en meld u aan.
2. Zoek **Verificatie in twee stappen**. Staat die op **Uit**, zet hem dan aan en volg de aanwijzingen (een telefoonnummer of authenticator-app is prima). Zonder deze verificatie zijn app-wachtwoorden niet beschikbaar.
3. Open [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Zegt de pagina dat de instelling "niet beschikbaar is voor uw account", zie dan [Problemen oplossen](#problemen-oplossen).
4. Typ een naam zoals `Delistd` en klik op **Maken**.
5. Google toont een wachtwoord van 16 tekens in een geel vak, zoals `abcd efgh ijkl mnop`. Kopieer het nu. Google toont het niet opnieuw. Spaties maken niet uit als u het in Delistd plakt.

Houd dat venster open of plak het wachtwoord ergens tijdelijk tot Stap 5.

Gebruikt u een andere provider? De [providertabel](email-providers.md) laat zien wat elke nodig heeft (iCloud en Fastmail gebruiken ook app-wachtwoorden; Proton Mail heeft zijn Bridge-app nodig).

## Stap 3: Delistd downloaden

Kies de regel die bij uw computer past.

**macOS of Linux met Homebrew** (open de Terminal-app en plak deze twee regels):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, of macOS/Linux zonder Homebrew:**

1. Open de [Releases-pagina](https://github.com/drumandbytes/delistd/releases/latest).
2. Download onder **Assets** het bestand voor uw systeem:
   - Windows: het bestand dat eindigt op `_windows_amd64.exe` (bijvoorbeeld `delistd_<version>_windows_amd64.exe`)
   - Mac met Apple-chip (M1 of nieuwer): `_darwin_arm64.tar.gz`
   - Mac met Intel-chip: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (of `_arm64` op ARM)
3. Zet het ergens waar u het makkelijk terugvindt, zoals uw map Downloads. Dubbelklik op een Mac of Linux op de `.tar.gz` om uit te pakken.

Weet u niet welke Mac u hebt? Appelmenu > **Over deze Mac**: "Chip: Apple M…" betekent Apple-chip, "Processor: Intel" betekent Intel.

Windows kan de eerste keer een blauw scherm "Windows heeft uw pc beveiligd" tonen, omdat het bestand niet is ondertekend. Klik op **Meer informatie** en dan op **Toch uitvoeren**. Zegt een Mac dat de app niet kan worden geopend, zie dan [Problemen oplossen](#problemen-oplossen).

## Stap 4: Delistd starten

**Windows:** dubbelklik op de `.exe` die u hebt gedownload. Er opent een zwart venster en uw browser opent Delistd. Laat het zwarte venster open: als u het sluit, stopt Delistd.

**macOS (gedownload bestand):** dubbelklik op het uitgepakte bestand `delistd`. Terminal opent en uw browser opent Delistd. Weigert macOS dit, zie dan [Problemen oplossen](#problemen-oplossen).

**macOS of Linux met Homebrew:** open de app **Terminal** (druk op Cmd+spatie, typ `Terminal`, druk op Enter), typ `delistd` en druk op Enter.

**Linux (gedownload bestand):** open een terminal in de map met het bestand en voer `./delistd` uit.

Opent uw browser niet vanzelf, open dan **<http://localhost:8080>**. Dit adres werkt alleen op uw eigen computer. Wilt u een andere poort gebruiken, voer dan `delistd serve -p 3000` uit.

## Stap 5: Doorloop de installatiewizard

De pagina leidt u door drie schermen.

**1. Welkom.** Klik op **Aan de slag**. Wilt u liever een andere taal, dan schakelt de keuzelijst in de voettekst van de pagina de hele interface om (35 talen, zie [languages.md](languages.md)); de keuze wordt onthouden in uw browser.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-nl-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-nl-light.webp" alt="Scherm Uw gegevens" width="420">
</picture>

**2. Uw gegevens.** Voer uw naam, e-mailadres en bij voorkeur uw adres en land in. Brokers koppelen verzoeken aan dossiers met behulp hiervan, dus hoe nauwkeuriger ze zijn, hoe meer dossiers worden gevonden. Dit blijft op uw computer. Optionele velden (telefoon, geboortedatum, vorige namen) helpen maar zijn niet verplicht. Elk bedrijf dat u mailt, ontvangt de velden die u invult; de optionele velden zijn dus een afweging.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-nl-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-nl-light.webp" alt="Scherm Koppel uw e-mail met Gmail geselecteerd" width="420">
</picture>

**3. Koppel uw e-mail.**

- **E-mailprovider:** kies **Gmail** (of de uwe). De serverinstellingen worden automatisch ingevuld. Negeer de keuzelijst **Serverinstellingen**.
- **E-mailadres:** uw Gmail-adres.
- **App-wachtwoord:** plak de code van 16 tekens uit Stap 2.
- Klik op **Doorgaan**.

Wilt u in plaats daarvan met de hand versturen, klik dan onder de knop Doorgaan op **Overslaan - ik verstuur de e-mails zelf** en laat de velden leeg.

Delistd biedt dan aan een **testmail** naar uzelf te sturen. Klik erop, controleer uw inbox (en spammap) en ga verder. Mislukt de test, zie dan [Problemen oplossen](#problemen-oplossen).

## Stap 6: Verstuur uw eerste verzoeken

1. Open **Databrokers** in het bovenste menu. Lees **Vóór uw eerste verzending**: daar ziet u hoeveel bedrijven een e-mail zouden krijgen en welke van uw gegevens elke brief bevat. Delistd weet niet welke daarvan gegevens over u hebben: veel zullen antwoorden dat ze niets hebben, en een verzonden e-mail kunt u niet terughalen.
2. Kies wie uw verzoeken ontvangt, vink eventueel 'Alleen de gegevens versturen die nodig zijn om mijn gegevens te vinden' aan en klik op **Opslaan en verzenden toestaan**. Wilt u eerst kijken, open dan **Geavanceerde verzendfilters** en klik op **Voorbeeld van Naar alle verzenden**.
3. Klik op **Naar alle verzenden**. U bevestigt eerst hoeveel bedrijven nu een e-mail krijgen. Delistd verstuurt tot 450 e-mails per dag (net onder de limiet van Gmail) en gaat bij de volgende run verder tot elke broker is aangeschreven.
4. Laat het een paar dagen met rust. Het **Dashboard** toont wie heeft gereageerd en wat uw aandacht nodig heeft.

Naar alle verzenden mailt de brokers die verzoeken per e-mail accepteren (meer dan 1.000 van de 1.400+ in de lijst). De rest accepteert alleen een opt-outformulier op de eigen site; de pagina **Databrokers** markeert ze en linkt het formulier, en die vult u zelf in.

Sommige brokers antwoorden met een link om op te klikken of een formulier om in te vullen. Delistd toont die op de pagina **Pipeline**, zodat u kunt zien wat iets van u vraagt. [Brokerreacties](broker-replies.md) legt uit wat elk type reactie betekent.

Uw land bepaalt de brief. Profielen in de EU en de EER sturen de AVG-brief, en in de taal van de broker als er een vertaling is. De 20 landen met een brief volgens lokaal recht, van het Verenigd Koninkrijk, Brazilië en Mexico tot Turkije, Saoedi-Arabië en Singapore, krijgen een brief die voor hun eigen wetgeving is geschreven (de UK GDPR-brief is in het Engels), en inwoners van Colorado kunnen onder **Instellingen** de Colorado Privacy Act-brief kiezen. [templates.md](templates.md) heeft de lijst.

Brokers nemen mensen na verloop van tijd opnieuw op, dus herhaal dit om de paar weken. Wilt u dat Delistd dat automatisch doet, open dan **Instellingen → Automatisering** en installeer het schema.

## Met de hand versturen

Met de optie Overslaan verstuurt Delistd nooit iets. Op de pagina **Databrokers** heeft elke broker een link **E-mail** die het verzendklare bericht toont met een knop **Openen in mailprogramma**. Verstuur het vanuit uw gewone mailprogramma en druk dan op **Markeren als verzonden**, zodat Delistd het bijhoudt. Bij 1.400+ brokers gaat dat trager, daarom gebruiken veel mensen het voor een handvol belangrijke en laten ze Delistd de rest versturen.

## Problemen oplossen

**De pagina "App-wachtwoorden" zegt dat die niet beschikbaar is.** Google verbergt de pagina als verificatie in twee stappen uit staat, voor accounts met Geavanceerde beveiliging en voor veel werk- of schoolaccounts (Google Workspace) waar de beheerder het heeft uitgezet. Oplossing: zet verificatie in twee stappen aan, gebruik een persoonlijk Gmail-adres, of gebruik de optie Overslaan en verstuur met de hand.

**De testmail mislukt met "authentication failed" of "username and password not accepted".** Het app-wachtwoord is verkeerd getypt of ingetrokken. Maak in Stap 2 een nieuw aan en plak het opnieuw onder **Instellingen**. Gebruik het app-wachtwoord, niet uw Google-wachtwoord.

**Het versturen stopt met "says the sending limit was reached".** Uw e-mailprovider heeft u voorlopig begrensd (een daglimiet, of te veel inlogpogingen achter elkaar). De instellingen zijn in orde: maak het app-wachtwoord niet opnieuw aan. Limieten worden meestal binnen 24 uur opgeheven, en Delistd gaat bij de volgende run verder waar het was gebleven. Blijft het gebeuren, verlaag dan `daily_send_limit` tot onder de limiet van uw provider.

**De testmail komt nooit aan.** Controleer de spam. Kijk dan in uw Gmail-map **Verzonden**: staat hij daar, dan is het versturen gelukt.

**macOS: "can't be opened because Apple cannot check it for malicious software".** Het bestand is niet ondertekend. Klik met de rechtermuisknop erop, kies **Open** en dan nogmaals **Open**, of voer dit eenmalig uit in Terminal vanuit de map met het bestand:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` laadt niet.** Zorg dat het zwarte venster of Terminal-venster uit Stap 4 nog open is. Gebruikt een ander programma poort 8080, voer dan `delistd serve -p 3000` uit en ga naar `http://localhost:3000`.

**Ik heb het venster gesloten en Delistd stopte.** Start het opnieuw zoals in Stap 4. Uw instellingen en geschiedenis zijn opgeslagen en komen terug.

**Ik laat liever geen venster open staan.** Gebruik **Instellingen → Automatisering** om uw computer Delistd volgens een schema op de achtergrond te laten draaien.

Komt u er nog niet uit? [Open een issue](https://github.com/drumandbytes/delistd/issues/new) en vermeld welke stap mislukte en wat het scherm toonde. Plak uw app-wachtwoord nooit in een issue.

## Wat nu

- Het tabblad **Accounts** toont waar u uw account verwijdert bij sociale media, webwinkels, datingdiensten en andere diensten die geen verwijdermails accepteren: [account-checklist.md](account-checklist.md)
- [security.md](security.md): waar uw gegevens en wachtwoorden worden bewaard en wat Delistd er wel en niet mee doet
- [broker-replies.md](broker-replies.md): wat u met elk soort reactie doet
- [multi-profile.md](multi-profile.md): ook versturen voor een partner of familielid
- [commands.md](commands.md): de volledige referentie van opdrachten en instellingen voor als u meer controle wilt
