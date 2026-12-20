---
title: "Opt-out bij databrokers voor advertentiedata"
description: "De lange staart van adtech- en data-append-brokers die uw apparaat-ID's en contactgegevens kopen en verkopen, en waarom één goed geschreven e-mail de meeste ervan dekt."
---

De meeste bedrijven in de [brokerlijst](/nl/brokers/) zijn geen zoekwebsites voor personen; het zijn **advertentie- en data-append-brokers**: ze kopen, verrijken en verkopen marketingprofielen door (interesses, koopintentie, bij benadering de locatie, huishoudkenmerken) aan adverteerders en andere databedrijven.

Ze hebben zelden een nette "verwijder mij"-pagina. Maar dezelfde wetten gelden, en dezelfde e-mail werkt voor bijna alle.

## De aanpak

Stuur elk van hen een AVG-wissingsverzoek (EU/EER) of een CCPA-verwijderverzoek (Californië). Delistd doet dit in bulk: daar dient `delistd send` voor, of u verstuurt ze met de hand met `delistd draft` / `delistd send --manual`.

Heeft Delistd voor een broker geen werkend e-mailadres, kijk dan op de website van het bedrijf naar een privacypagina of een pagina met "uw privacykeuzes"; adtechbedrijven die onder de Amerikaanse staatswetten vallen hebben die steeds vaker.

## Wat u kunt verwachten

- Veel brokers reageren helemaal niet, maar zijn toch verplicht gevolg te geven aan het verzoek.
- Sommige zeggen dat ze u "niet herkennen", omdat ze werken met cookies of apparaat-ID's, niet met uw naam. Draagt u hun trackingidentificatoren niet bij u (bijvoorbeeld omdat u cookies van derden blokkeert), dan is er mogelijk echt niets aan uw naam gekoppeld, maar het verzoek dwingt hen wel om te controleren.
- Een paar vragen u een specifiek formulier te gebruiken. Volg dat.

## Apparaat- en advertentie-ID's

Voor brokers met het label **device-id-only** is e-mail niet de nuttigste actie; dat is het resetten van de advertentie-ID op uw telefoon (iOS: Instellingen → Privacy en beveiliging → Tracking / Apple reclame; Android: Instellingen → Privacy → Advertenties) en het uitschakelen van gepersonaliseerde advertenties. Die pagina's bevatten de details.
