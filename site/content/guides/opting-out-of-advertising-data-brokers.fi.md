---
title: "Mainonnan tietovälittäjistä poisjääminen"
description: "Mainonnan ja tietojen täydentämisen välittäjien pitkä häntä, joka ostaa ja myy laitetunnisteitasi ja yhteystietojasi, ja miksi yksi hyvin kirjoitettu sähköposti riittää useimpiin niistä."
---

Useimmat [tietovälittäjähakemiston](/fi/brokers/) yrityksistä eivät ole
henkilöhakusivustoja vaan **mainonnan ja tietojen täydentämisen välittäjiä**: ne ostavat,
rikastavat ja jälleenmyyvät markkinointiprofiileja (kiinnostuksen kohteita, ostoaikeita,
likimääräistä sijaintia, kotitalouden ominaisuuksia) mainostajille ja muille
datayrityksille.

Niillä on harvoin sujuvaa "poista minut" -sivua. Silti samat lait koskevat niitä, ja sama
sähköposti toimii lähes kaikille.

## Toimintatapa

Lähetä jokaiselle GDPR:n mukainen poistopyyntö (EU/ETA) tai CCPA:n mukainen
poistopyyntö (Kalifornia). Delistd tekee tämän massana: `delistd send` on juuri sitä
varten, tai voit lähettää pyynnöt käsin komennoilla `delistd draft` / `delistd send --manual`.

Jos Delistdillä ei ole välittäjästä toimivaa sähköpostiosoitetta, etsi yrityksen
verkkosivuilta tietosuoja- tai "tietosuojavalintasi" -sivu; Yhdysvaltain osavaltioiden
lakien piiriin kuuluvilla mainontayrityksillä sellainen on yhä useammin.

## Mitä odottaa

- Monet eivät vastaa lainkaan, mutta niiden on silti toimittava.
- Osa kertoo, ettei "tunnista" sinua, koska ne tunnistavat ihmiset evästeiden tai
  laitetunnisteiden eikä nimen perusteella. Jos sinulla ei ole niiden seurantatunnisteita
  (esimerkiksi estät kolmansien osapuolten evästeet), nimeesi ei välttämättä ole yhdistetty
  mitään, mutta pyyntö pakottaa ne silti tarkistamaan asian.
- Muutama pyytää käyttämään tiettyä lomaketta. Käytä sitä.

## Laite- ja mainostunnisteet

Välittäjillä, joilla on tunniste **device-id-only**, hyödyllisin toimi ei ole sähköposti
vaan puhelimen mainostunnisteen nollaaminen (iOS: Asetukset → Tietosuoja ja suojaus →
Seuranta / Applen mainonta; Android: Asetukset → Yksityisyys → Mainokset) ja
mainosten personoinnista kieltäytyminen. Näillä sivuilla on tarkemmat ohjeet.
