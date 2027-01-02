---
title: "Privacy"
description: "Wat deze website verzamelt (cookieloze, geaggregeerde bezoekcijfers), wat de Delistd-tool op uw computer niet verzamelt (niets over uw gebruik bereikt ons) en wat Drumandbytes OÜ bewaart als u om betaalde installatiehulp vraagt."
---

Dit is een vertaling voor het gemak; de Engelse versie is leidend.

Onder deze naam vallen drie verschillende zaken, met zeer verschillende antwoorden: de tool en deze website, die vrijwel niets verzamelen, en de optionele betaalde installatiedienst, die wel enkele van uw gegevens bewaart.

## De tool

Delistd draait op uw eigen computer. Uw profiel, de brokers die u hebt benaderd en elke reactie die u hebt ontvangen blijven in een lokale database op die computer. Verwijderverzoeken gaan rechtstreeks van uw mailaccount naar de broker.

Er wordt niets naar ons gestuurd. Er is geen account, geen synchronisatie, geen telemetrie en geen server van ons in het pad. Wij kunnen u niet zeggen hoeveel mensen Delistd gebruiken, of welke brokers ze hebben aangeschreven, omdat we daar niets van ontvangen.

Dat volgt uit hoe de tool is gebouwd, en u kunt het controleren in de broncode.

### Wat uw machine verlaat

Dit zijn de enige verbindingen die Delistd maakt. Elke is zichtbaar in de broncode.

| Naar | Wat het krijgt | Wanneer |
| --- | --- | --- |
| Uw e-mailprovider | De verwijderverzoeken die u verstuurt (SMTP) en een login om de reacties te lezen (IMAP). Als u kopieën inschakelt (standaard uit), gaat elke e-mail ook naar uw eigen adres | Wanneer u verstuurt of naar reacties zoekt |
| De databrokers | Het verzoek zelf: uw naam en de gegevens die u invulde, per e-mail vanuit uw eigen mailbox. Opt-outformulieren en bevestigingslinks openen op de eigen site van de broker | Wanneer u verstuurt, een formulier invult of een link bevestigt |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Een download van de openbare brokerlijst. Geen gegevens van u; het verzoek bevat alleen `delistd-update-brokers` | Alleen wanneer u `delistd update` uitvoert of op de knop in Instellingen drukt. Als u de melding over nieuwe lijsten inschakelt (standaard uit), vraagt Delistd dit ook één keer per dag. Ook een met Delistd verbonden AI-assistent kan dit opvragen. |
| Microsoft | De aanmelding, voor Outlook.com-, Hotmail- en Live-accounts | Bij het aanmelden en wanneer het token wordt vernieuwd |
| Uw AI-assistent | Wat de tools teruggeven, als u `delistd mcp` uitvoert en een batch goedkeurt | Alleen zolang `delistd mcp` draait |

Er wordt niets anders gecontacteerd. Delistd controleert niet op nieuwe versies, laadt geen lettertypen of scripts van andere sites en verstuurt geen crashrapporten. Het [beveiligings- en privacymodel](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) noemt waar elk van deze punten in de code wordt afgedwongen.

### Aanmelden bij Outlook.com

Microsoft accepteert voor Outlook.com-, Hotmail- en Live-accounts alleen OAuth. Gebruikt u die aanmelding, dan keurt u Delistd goed op de eigen pagina van Microsoft en praat uw computer rechtstreeks met Microsoft. De aanmelding (een refresh token) wordt op uw computer opgeslagen, versleuteld zoals een wachtwoord, en alleen gebruikt om uw verzoeken te versturen en reacties te lezen. Drumandbytes heeft de app "Delistd" bij Microsoft geregistreerd, maar ontvangt geen tokens, geen e-mail en geen lijst van wie zich heeft aangemeld. Microsoft, als aanbieder van uw account, verwerkt de aanmelding onder zijn eigen privacyvoorwaarden. Microsoft toont de app op zijn goedkeuringspagina als afkomstig van een geverifieerde uitgever (Drumandbytes OÜ). U kunt Delistd op elk moment intrekken in de app-machtigingen van uw Microsoft-account.

## Deze website

De site bestaat uit statische pagina's die worden geleverd door Cloudflare Pages. Cloudflare staat ervoor en houdt twee soorten geaggregeerde tellingen bij:

- Paginaweergaven (Cloudflare Web Analytics): welke pagina's worden bezocht, ongeveer hoe vaak, en verwijzers.
- Verwijzingen: welke site of link een bezoek stuurde: de naam van de verwijzende site (of een korte tag die wij aan onze eigen links toevoegen) en het paginapad, zonder de querystring. Drie maanden bewaard.

Geen van beide plaatst cookies, gebruikt een identificator over sites heen of slaat uw IP-adres op. Wij kunnen u daarin niet individueel herkennen, en daarom is er ook geen cookiebanner om doorheen te klikken.

Eén verwerker is betrokken bij het aan u leveren van deze pagina:

| Wie | Wat zij zien | Waarom |
| --- | --- | --- |
| Cloudflare | Uw IP-adres en request-headers, zoals elke webserver | De site leveren, geaggregeerde bezoekerstellingen |

## Betaalde installatie en ondersteuning

De tool en deze website zien nooit uw inloggegevens of uw brokerreacties. Vraagt u [Drumandbytes OÜ](/nl/support/) om een offerte, of betaalt u voor installatiehulp, dan is dat een aparte relatie, en Drumandbytes OÜ (Estland, gegevens hieronder) is de verwerkingsverantwoordelijke voor wat daarbij hoort.

Wat wij van u verzamelen: uw naam en e-mailadres, wat u ons vertelt over uw opzet (besturingssysteem, land, mailprovider), het door u gekozen tijdstip en de factuurgegevens op een factuur. U moet ons deze geven om een offerte te kunnen maken en het werk te kunnen doen.

| Wat | Waarom | Hoe lang |
| --- | --- | --- |
| Naam, e-mailadres en wat u ons schreef | Om u te antwoorden, een offerte te maken en het werk te doen | Zolang de aanvraag of het werk loopt; wordt u geen klant, dan verwijderd |
| Correspondentie met klanten | Om u te ondersteunen en eventuele claims af te handelen | Tot drie jaar na het werk, daarna verwijderd |
| Factuurgegevens op een factuur | Om u te factureren en aan onze boekhoudplicht te voldoen | Zeven jaar, zoals de Estse boekhoudwet vereist |

Live installatiesessies worden niet opgenomen. Tijdens een sessie kunnen wij uw scherm zien, waarop uw profiel of brokerreacties kunnen staan, maar wij bewaren er niets van. U typt uw mailboxwachtwoord op uw eigen computer; wij ontvangen het nooit, schrijven het niet op en houden daarna geen toegang tot uw machine.

Wie het verder verwerkt: wij gebruiken enkele aanbieders om dit te laten werken, en zij handelen in opdracht van ons:

| Wie | Wat zij verwerken | Waarom |
| --- | --- | --- |
| Stripe | Uw betaalgegevens en de factuur | Betaling, bonnen en eventuele belasting |
| Onze e-mailprovider | Uw berichten van en naar ons | U antwoorden |

Sommige van deze aanbieders verwerken mogelijk gegevens buiten de EER. Waar ze dat doen, vertrouwen ze op waarborgen die de wet erkent, zoals een adequaatheidsbesluit of standaardcontractbepalingen. Wij verkopen uw gegevens niet en gebruiken ze niet voor marketing, en wij nemen geen geautomatiseerde besluiten over u.

De [voorwaarden voor betaalde installatie](/support/terms/) regelen de rest.

## Rechtsgrond

Geaggregeerde, cookieloze analyse op een openbare site: gerechtvaardigd belang, artikel 6, lid 1, onder f, AVG. Ruwweg weten hoeveel mensen het project vinden is evenredig, en het kan niemand identificeren.

Betaalde installatie en ondersteuning: het nemen van stappen op uw verzoek vóór een overeenkomst en het uitvoeren ervan (artikel 6, lid 1, onder b), en het bewaren van facturen omdat de wet dat vereist (artikel 6, lid 1, onder c).

## Uw rechten

Wij bewaren via deze website geen persoonsgegevens over u; er wordt niets opgeslagen behalve de geaggregeerde tellingen en wat de hierboven genoemde verwerkers in hun eigen logs bewaren. Er is dus niets van u dat wij kunnen exporteren of verwijderen.

Hebt u ons geschreven of bent u klant geweest, dan kunt u vragen wat wij bewaren, het laten corrigeren of verwijderen, vragen om beperking van het gebruik ervan, het in een bruikbaar formaat ontvangen of bezwaar maken tegen het gebruik. Verwijdering reikt niet tot facturen die wij wettelijk moeten bewaren. Waar wij op uw toestemming steunen, kunt u die op elk moment intrekken. Schrijf naar <privacy@drumandbytes.com> en wij antwoorden binnen een maand.

Gebruikt u de tool, dan staan de gegevens op uw computer, onder uw controle. Verwijder de database en ze zijn weg.

## Wie verantwoordelijk is

Delistd wordt beheerd door Drumandbytes OÜ (registratiecode 17599202), Uus-Sadama tn 21-207, 10120 Tallinn, Estland. Schrijf naar <privacy@drumandbytes.com> over alles op deze pagina, inclusief de hierboven genoemde rechten.

U kunt ook alles openbaar aankaarten als [GitHub-issue](https://github.com/drumandbytes/delistd/issues/new).

Denkt u dat wij het bij het verkeerde eind hebben, dan kunt u een klacht indienen bij de Estse gegevensbeschermingsautoriteit (Andmekaitse Inspektsioon, <https://www.aki.ee>) of, als u elders in de EU of de EER woont, bij uw nationale gegevensbeschermingsautoriteit; zie [Privacytoezichthouders](/nl/authorities/).
