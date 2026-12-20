---
title: "Roadmap"
description: "Waar Delistd hierna aan werkt, wat wordt overwogen en wat al is uitgebracht. Thema's zonder data."
---

Dit is een lijst van voornemens zonder data, en niets ervan is een belofte. Er staat in wat het project van plan is te doen, en niet te doen, in ongeveer het komende jaar. Wat al is uitgebracht staat in het [wijzigingslog](/changelog/). Ideeën en stemmen zijn welkom in de [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Hierna: versie 4.0

Een grote release, omdat beide punten hieronder onderdeel worden van het [stabiliteitscontract](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**De brokerlijst als datarelease.** Nu is de lijst een YAML-bestand dat van de hoofdtak wordt gehaald. Het plan:

- De brokerlijst, de checklist voor het verwijderen van accounts en de lijst van gegevensbeschermingsautoriteiten worden gepubliceerd als gedateerde, genummerde, ondertekende releases. YAML blijft de bron die bijdragers bewerken; de CI maakt er een compact pakket van.
- Bijwerken wordt “de nieuwe release ophalen”, met een notitie over wat er veranderd is, en vraagt geen nieuwe appversie meer.
- Een optionele melding dat er een nieuwe lijst is. Standaard staat die uit en er wordt één keer gevraagd. Aanzetten betekent dat de app hooguit één keer per dag een klein bestand ophaalt, en de [privacypagina](/nl/privacy/) zal dat vermelden. Zonder melding wordt er niets benaderd tenzij u op de updateknop drukt.

**De MCP-server niet langer experimenteel.** `delistd mcp` wordt stabiel zodra hij door een test is vastgelegd en een release heeft doorstaan: een oppervlaktetest en een schema-portabiliteitstest leggen de toolnamen, argumenten en schema's vast, en een CI-job controleert hem met een tweede client. Tot die tijd valt hij buiten het contract.

## Niet gepland

- **Een gehoste versie.** Er is geen account, synchronisatie of telemetrie, en het project ontvangt nooit uw gegevens. Een dienst die uw gegevens bewaarde zou dat breken, dus Delistd blijft iets wat u zelf draait.
- **Alles wat uit zichzelf contact opneemt met het project.** De enige optionele uitgaande controle op de roadmap is de melding over de brokerlijst hierboven, en die staat standaard uit.

## Wordt overwogen

- **Een designsysteem.** Een gedocumenteerde set componenten en tokens, een stijlgidspagina die elk onderdeel in elke toestand toont, en een toegankelijkheidscontrole in de CI. De interface heeft de onderdelen al; dit zou ze vastleggen en consistent houden.
- **Interfacevoorkeuren.** Meer keuzes over hoe de interface eruitziet en zich gedraagt. Welke is nog open; vertel het ons in de Discussions.
- **Mac App Store, iPhone en iPad.** Wordt onderzocht. Een Mac-app in een sandbox rond de webinterface kan browserautomatisering en geplande runs beperken. iPhone en iPad zijn lastiger: iOS laat een app niet op de achtergrond draaien zoals Delistd uw inbox in de gaten houdt, dus het zou een andere app zijn, geen port. Voorlopig is het onderzoek. Ondertekende en genotariseerde downloads buiten de Store komen eerst; de Store zelf blijft onderzoek.

## Recent uitgebracht

- Brieven voor het Verenigd Koninkrijk en Hongkong, zodat elk van de 19 landen met een lokale gegevensbeschermingswet een brief voor de eigen wet krijgt (3.7).
- Een herinneringsbrief wanneer een broker de termijn heeft laten verstrijken zonder te antwoorden, ook als Turkse KVKK-versie, en een optie om alleen uw naam, e-mailadres en land te versturen.
- Antwoorden van een ander domein, of van een subdomein van de broker zelf, worden aan het juiste verzoek gekoppeld. Antwoorden die nergens bij passen worden getoond, zodat u er met de hand een bij een broker kunt onderbrengen, in de app en via MCP.
- Meer Britse brokers, drie extra autoriteiten (Indonesië, Taiwan, Hongkong) en klachtwaarschuwingen, zoals de Turkse en Japanse indieningsregels, in uw eigen taal.
- Een lay-outcontrole in de CI die de site en de app in alle 35 talen laadt en faalt bij afgekapte of overlopende tekst.
- Antwoorden die om een mobiel advertentie-ID vragen worden gemarkeerd, en u kunt antwoorden zonder het naar iemand anders te sturen (3.5).
- De checklist voor het verwijderen van accounts, met een link naar de verwijderpagina van elke dienst.
- Een [interactieve demo](/try/nl/) met verzonnen gegevens, in 35 talen.
