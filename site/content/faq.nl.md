---
title: "Vragen en antwoorden"
description: "Heldere antwoorden over Delistd: wat het doet, wat het van u vraagt, waar uw gegevens naartoe gaan, wat u van brokers kunt verwachten en wat u klaar moet hebben voor een betaalde installatiesessie."
---

## De basis

### Wat doet Delistd?

Het stuurt verwijderverzoeken naar de databrokers in de lijst, vanuit uw eigen e-mailaccount, geformuleerd voor de plek waar u woont (artikel 17 AVG voor de EU, het VK en de EER; CCPA voor Californië). Het leest de reacties, sorteert ze en laat u weten welke iets van u vragen. Het houdt bij wat er wanneer is verstuurd.

### Is het echt gratis?

Ja. De tool, de brokerlijst en de documentatie vallen onder de MIT-licentie. [Betaalde installatiehulp](/nl/support/) bestaat voor wie het liever niet alleen doet, en niets in de tool wordt achtergehouden voor klanten.

### Waar gaan mijn gegevens naartoe?

Uw gegevens blijven op uw computer totdat u ze naar een broker stuurt. De verzoeken gaan van uw mailaccount naar de brokers. Er gaat niets naar het Delistd-project: geen account, geen synchronisatie, geen telemetrie. De [privacypagina](/nl/privacy/) geeft de details.

### Moet ik technisch zijn?

Nee. De [stapsgewijze handleiding](/docs/) is geschreven voor mensen die nog nooit een opdrachtregel hebben gebruikt en kost ongeveer 15 minuten. Wilt u liever dat iemand met u meekijkt, zie dan [betaalde installatie](/nl/support/).

## Wat u nodig hebt

### Wat heb ik nodig?

Een computer met macOS, Windows of Linux (het is geen app voor telefoons), een e-mailadres om vanaf te versturen, en uw naam en bij voorkeur uw postadres, omdat brokers daarmee verzoeken aan dossiers koppelen.

### Waarom een app-wachtwoord en niet mijn gewone wachtwoord?

Een app-wachtwoord is een apart wachtwoord van 16 tekens dat uw provider voor één app aanmaakt. Het kan alleen e-mail versturen en lezen, en u kunt het op elk moment verwijderen. Uw echte wachtwoord wordt nooit aan Delistd gegeven. Gmail, iCloud en Fastmail werken zo; Outlook.com, Hotmail en Live gebruiken een Microsoft-aanmelding; Proton Mail heeft de Bridge-app nodig.

### Moet ik mijn hoofdmailadres gebruiken?

Dat kan, maar met een apart adres voor verwijderverzoeken blijven antwoorden en nieuwe spam uit uw hoofdinbox. Wij raden er een aan en maken het op verzoek samen met u aan in een installatiesessie.

### Ik wil geen enkele tool toegang geven tot mijn e-mail.

Gebruik dan de optie "zelf versturen". Delistd bereidt elke e-mail voor en u verstuurt hem vanuit uw eigen mailprogramma, waarna u hem als verzonden markeert. Dat gaat trager, daarom versturen veel mensen er een paar met de hand en laten ze Delistd de rest doen.

## Wat u kunt verwachten

### Gaan brokers alles verwijderen?

Niet allemaal, en niemand kan beloven dat ze het doen. Sommigen handelen snel, sommigen vragen om een formulier of identiteitsbewijs, sommigen reageren nooit. Delistd legt vast wat elk heeft geantwoord en verstuurt volgens een schema opnieuw, omdat brokers mensen opnieuw opnemen. Negeert een broker de termijn, dan is het exportrapport uw bewijs voor een klacht bij uw gegevensbeschermingsautoriteit. Zie [als een broker u negeert](/nl/guides/when-a-broker-ignores-you/).

### Hoe lang duurt het?

Onder de AVG moet een broker binnen een maand antwoorden, wat in complexe gevallen kan worden verlengd. De Californische wet staat 45 dagen toe. Reacties komen over weken binnen, dus reken erop dat u opnieuw moet versturen.

### Vindt Delistd waar mijn gegevens staan?

Nee. Het stuurt verzoeken naar de brokers in zijn lijst die bij uw land en instellingen passen. Het doorzoekt het web niet op uw gegevens en weet niet welke brokers ze hebben. Veel zullen daarom antwoorden dat ze niets hebben, en elk van hen heeft dan de gegevens in uw brief gezien. Vóór uw eerste verzending laat het zien hoeveel bedrijven dat zijn en kunt u de selectie beperken. Het kan niet controleren of een broker echt iets heeft verwijderd, alleen vastleggen wat die heeft geantwoord.

## De lijst en de brieven

### Hoeveel brokers staan er in de lijst?

Meer dan 1.300: 1.371 vermeldingen in versie 3.7. 1.093 hebben een e-mailadres waarnaar Delistd verstuurt. 278 hebben er geen: 229 daarvan hebben een opt-outformulier dat u zelf invult, en voor 49 is er op dit moment geen werkende route. Ongeveer 260 vermeldingen bevatten alleen gegevens uit één land en worden overgeslagen voor profielen in andere landen. Een kleinere, met de hand gecontroleerde lijst van 81 brokers is beschikbaar via `send --list verified`. De [brokerlijst](/nl/brokers/) toont ze allemaal.

### Welke brief wordt verstuurd?

De brief voor uw land: de AVG-brief voor de EU, de EER en het VK, en anders het sjabloon dat u hebt gekozen. Californië en Colorado hebben een eigen brief (CCPA en de Colorado Privacy Act), en elk van de 20 landen met een eigen wet voor gegevensbescherming, van Brazilië, Mexico en Argentinië tot Japan, Turkije, Saoedi-Arabië en Singapore, krijgt een brief volgens de eigen wet. Zie [brieven en autoriteiten](/templates/).

### Welke talen worden ondersteund?

De interface is er in 35 talen. AVG-brieven gaan uit in de taal van de broker als er een vertaling is (24 talen, Engels meegerekend), en klachtbrieven worden in 24 talen geschreven. Zie [talen](/languages/).

### Bij wie dien ik een klacht in als een broker mij negeert?

Bij uw gegevensbeschermingsautoriteit. Delistd kent er wereldwijd 61, en `delistd export` en `delistd complaint` gebruiken die van uw land. Zie [als een broker u negeert](/nl/guides/when-a-broker-ignores-you/).

### Kan ik een antwoord vertrouwen waarin staat dat mijn gegevens zijn verwijderd?

Alleen voor zover de afzender te controleren is. Een antwoord dat succes of "geen gegevens in bezit" meldt, mag uw status alleen wijzigen als de ontvangende mailserver voor de afzender instond of als het antwoord uw bericht citeert. Anders bewaart Delistd het, markeert het zodat u het kunt lezen en laat de status ongemoeid. Delistd kan ook niet bevestigen dat een broker werkelijk iets heeft verwijderd.

### Is er een limiet aan het aantal e-mails dat wordt verstuurd?

Ja. Standaard 450 per voortschrijdende 24 uur, geteld voor de hele mailbox, dus twee profielen die vanaf één account versturen delen die limiet. Brokers waarvan de wachttijd nog loopt, worden overgeslagen (31 dagen als ze niet hebben gereageerd, 180 als ze de verwijdering hebben bevestigd of geen gegevens hebben), en als u `delistd send` opnieuw uitvoert, gaat het verder waar het was gebleven.

### Waarom is een update van de lijst geweigerd?

Een update van de brokerlijst waarin meer dan 20% van de vermeldingen een ander e-mailadres, een andere opt-outlink of een andere website kreeg, of is toegevoegd of verwijderd, wordt geweigerd, omdat de lijst bepaalt waarheen uw persoonsgegevens worden gemaild. Verwacht u dit (een grote, legitieme update telt ook), voer dan `delistd update-brokers --force` uit; de knop in de webinterface forceert nooit.

## Accounts die u zelf verwijdert

### Verwijdert Delistd mijn Facebook-, Amazon- of Spotify-account?

Nee. Die diensten accepteren geen verwijderverzoeken per e-mail. De [accountchecklist](/accounts/) bevat 1.589 diensten met de pagina waar u het account verwijdert of om wissing van uw gegevens vraagt, per categorie en land. U opent elke link zelf.

### Kan Delistd een dienst voor mij mailen?

Voor tien diensten waarvan de eigen pagina zegt dat u een verzoek moet mailen: ja, maar alleen als u het inschakelt (Instellingen, Accountchecklist), alleen voor accounts die u als de uwe hebt gemarkeerd, en pas nadat u het concept hebt gelezen en verstuurd. Het adres ligt vast in de checklist, een dienst krijgt hoogstens één e-mail per 25 dagen, en de automatisering verstuurt deze e-mails nooit. Antwoorden worden aan het account gekoppeld en daar getoond.

### Wat gebeurt er met die antwoorden in mijn inbox?

U kiest: ze naar de map Delistd verplaatsen (de standaard), ze als gelezen markeren, ze in Gmail een label geven en in de inbox laten, of ze met rust laten.

## Beveiliging

### Is het veilig om de webinterface te laten draaien?

De webinterface luistert alleen op localhost en heeft geen login, dus laat dat zo. E-mailwachtwoorden worden versleuteld met een sleutel die aan uw computer is gekoppeld en kunnen achter een wachtwoordzin worden vergrendeld. De [beveiligingspagina](/nl/security/) legt uit wat er wordt opgeslagen en wat elke controle doet.

## Betaalde installatiesessies

### Wat moet ik klaar hebben voor een sessie?

- Een computer waarop u software mag installeren (macOS, Linux of Windows).
- Een e-mailaccount dat u wilt wijden aan verwijderverzoeken, of we maken er samen een.
- Uw telefoon, als uw e-mailprovider bij het aanmelden een code stuurt.
- Uw naam en het postadres dat brokers moeten gebruiken.

U hebt geen identiteitsbewijs of technische kennis nodig.

### Wat zien en bewaren jullie?

Tijdens de sessie kunnen wij uw scherm zien. Er wordt niets opgenomen. U typt uw mailboxwachtwoord zelf in op uw eigen computer, en wij ontvangen het nooit en houden daarna geen toegang.

### Hoe boek en betaal ik, en hoe wijzig ik een boeking?

U krijgt een offerte met de eindprijs, daarna spreken we per e-mail een moment af en betaalt u met een kaart. Momenten worden minstens 24 uur van tevoren aangeboden. Alles wat eerder is, kan alleen in overleg, tegen € 10 extra. U kunt een sessie kosteloos verplaatsen met 24 uur opzegtermijn. De volledige tekst staat in de [voorwaarden](/support/terms/).

### Bieden jullie een gehoste versie aan?

Nee. Een gehoste kopie zou betekenen dat wij de inloggegevens van uw mailbox en uw persoonlijke gegevens bewaren; daarom draait Delistd op uw eigen computer.

Mist u iets op deze pagina, of wilt u een paar woorden kwijt over hoe Delistd voor u werkte? Gebruik het [feedbackformulier op GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), of schrijf naar [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) als u GitHub niet gebruikt.
