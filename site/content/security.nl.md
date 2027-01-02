---
title: "Beveiligings- en privacymodel"
description: "Wat Delistd bewaart, wat uw computer verlaat, hoe e-mailwachtwoorden worden beschermd en welke controles gelden voor reacties van brokers, links en lijstupdates."
---

Dit is een vertaling voor het gemak; de Engelse versie is leidend.

Delistd draait op uw eigen computer. Deze pagina legt uit wat het bewaart, wat het verstuurt en hoe het omgaat met invoer die het niet kan vertrouwen. De beschreven controles zitten in de code.

## Wat uw computer verlaat

- De verwijderverzoeken gaan vanaf uw e-mailaccount naar de brokers. Delistd leest reacties met een login op uw eigen mailbox. Als u kopieën inschakelt (standaard uit), gaat elke e-mail ook naar uw eigen adres.
- Opt-outformulieren en bevestigingslinks openen op de eigen website van de broker.
- GitHub ontvangt een verzoek om de openbare brokerlijst wanneer u een update opvraagt. Er worden geen gegevens van u meegestuurd. Als u de melding over nieuwe lijsten inschakelt (standaard uit), vraagt Delistd dit ook één keer per dag. Ook een met Delistd verbonden AI-assistent kan dit opvragen.
- Outlook.com-accounts melden zich rechtstreeks bij Microsoft aan.
- Er gaat niets naar het Delistd-project. Er is geen account, geen synchronisatie en geen telemetrie.

## Wat wordt opgeslagen

Uw profiel, instellingen en geschiedenis zijn bestanden in `~/.delistd`. Het configuratiebestand is alleen voor u leesbaar. E-mailwachtwoorden worden versleuteld met een sleutel die aan uw machine en gebruiker is gekoppeld, zodat een gekopieerd bestand elders niet werkt. U kunt een wachtwoordzin toevoegen; daarna zijn de wachtwoorden zonder die wachtwoordzin niet te ontsleutelen en is er geen herstel als u hem vergeet. Uw vinkjes op de checklist voor het verwijderen van accounts staan in de geschiedenisdatabase en nooit in het configuratiebestand.

## De webinterface

Ze luistert alleen op localhost en heeft geen login. Ze weigert verzoeken voor andere hostnamen en verzoeken die door andere websites zijn gestart. Draait u haar in een container, publiceer de poort dan alleen op `127.0.0.1`.

## Reacties zijn niet te vertrouwen

- Een reactie die luidt als „gedaan” of „wij hebben geen gegevens over u” wijzigt de status van een verzoek alleen als de ontvangende mailserver voor de afzender instond (een geslaagd DMARC- of DKIM-resultaat) of de reactie het bericht citeert dat u verstuurde. Anders wordt ze bewaard zodat u haar kunt lezen en gemarkeerd voor controle.
- Een bouncebericht zonder zo'n bewijs wordt nooit gebruikt om het adres van een broker automatisch te verwijderen.
- Bij meerdere profielen op één mailbox wordt een reactie ingedeeld bij het profiel waarvan ze het bericht citeert.
- Bevestigingslinks worden alleen geopend als ze `https` gebruiken, naar het eigen domein van de verzendende broker wijzen en daar bij elke omleiding blijven. Formulieren worden alleen ingevuld op de eigen `https`-pagina's van de broker.

## De brokerlijst

Updates zijn ondertekend. Delistd weigert lijsten die niet met zijn sleutel zijn ondertekend, en deze controle kan niet worden uitgeschakeld. De lijst bepaalt waarheen uw gegevens worden gemaild. Een update wordt gevalideerd voordat ze iets vervangt, en Delistd weigert een update waarin meer dan 20% van de bestaande brokers hun e-mailadres, opt-outlink of website hebben gewijzigd (of zijn toegevoegd of verwijderd), tenzij u `--force` meegeeft. Na een upgrade van Delistd gaat de lijst die in de nieuwe versie is ingebouwd voor op een oudere download, tot u opnieuw bijwerkt.

## Verzendlimieten

De daglimiet (standaard 450) wordt voor de hele mailbox geteld: profielen die vanaf hetzelfde account verzenden delen haar, en de e-mails voor het verwijderen van accounts ook. Delistd stopt na drie mislukte authenticaties achter elkaar.

Alle details staan in de [beveiligingsdocumentatie](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Om een probleem te melden, opent u een [GitHub-issue](https://github.com/drumandbytes/delistd/issues) of mailt u naar {{< param supportEmail >}}.

## Een kwetsbaarheid melden

Open geen openbaar issue voor een beveiligingskwetsbaarheid. Gebruik de [privémelding van kwetsbaarheden](https://github.com/drumandbytes/delistd/security/advisories/new) van GitHub of mail naar contact@drumandbytes.com. U krijgt binnen 5 werkdagen een bevestiging en binnen 10 werkdagen een eerste beoordeling. Oplossingen worden vermeld in de release notes. Het volledige beleid staat in het [beveiligingsbeleid van Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Voeg nooit een wachtwoord of token toe.
