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
- Een optionele melding dat er een nieuwe lijst is. Standaard staat die uit en er wordt één keer gevraagd. Aanzetten betekent dat de app hooguit één keer per dag een klein bestand ophaalt, en de [privacypagina](/nl/privacy/) zal dat vermelden. Zonder melding wordt er niets benaderd tenzij je op de updateknop drukt.

**De MCP-server niet langer experimenteel.** `delistd mcp` wordt stabiel zodra de toolnamen en argumenten meerdere kleine releases ongewijzigd zijn gebleven. Tot die tijd valt hij buiten het contract.

## Niet gepland

- **Een gehoste versie.** Er is geen account, synchronisatie of telemetrie, en het project ontvangt nooit je gegevens. Een dienst die je gegevens bewaarde zou dat breken, dus Delistd blijft iets wat je zelf draait.
- **Alles wat uit zichzelf contact opneemt met het project.** De enige optionele uitgaande controle op de roadmap is de melding over de brokerlijst hierboven, en die staat standaard uit.

## Wordt overwogen

- **Een designsysteem.** Een gedocumenteerde set componenten en tokens, een stijlgidspagina die elk onderdeel in elke toestand toont, en een toegankelijkheidscontrole in de CI. De interface heeft de onderdelen al; dit zou ze vastleggen en consistent houden.
- **Interfacevoorkeuren.** Meer keuzes over hoe de interface eruitziet en zich gedraagt. Welke is nog open; vertel het ons in de Discussions.
- **Mac App Store, iPhone en iPad.** Wordt onderzocht. Een Mac-app in een sandbox rond de webinterface kan browserautomatisering en geplande runs beperken. iPhone en iPad zijn lastiger: iOS laat een app niet op de achtergrond draaien zoals Delistd je inbox in de gaten houdt, dus het zou een andere app zijn, geen port. Voorlopig is het onderzoek.

## Recent uitgebracht

- Antwoorden die om een mobiel advertentie-ID vragen worden gemarkeerd, en je kunt antwoorden zonder het naar iemand anders te sturen (3.5).
- De checklist voor het verwijderen van accounts, met een link naar de verwijderpagina van elke dienst.
- Een [interactieve demo](/try/nl/) met verzonnen gegevens, in 35 talen.
