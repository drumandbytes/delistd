---
title: "Mainonnan tietovälittäjistä poisjääminen"
description: "Mainonnan ja tietojen täydentämisen välittäjien pitkä häntä, joka ostaa ja myy laitetunnisteitanne ja yhteystietojanne, ja miksi yksi hyvin kirjoitettu sähköposti riittää useimpiin niistä."
---

Useimmat [tietovälittäjähakemiston](/fi/brokers/) yrityksistä eivät ole
henkilöhakusivustoja vaan **mainonnan ja tietojen täydentämisen välittäjiä**: ne ostavat,
rikastavat ja jälleenmyyvät markkinointiprofiileja (kiinnostuksen kohteita, ostoaikeita,
likimääräistä sijaintia, kotitalouden ominaisuuksia) mainostajille ja muille
datayrityksille.

Niillä on harvoin sujuvaa "poista minut" -sivua. Silti samat lait koskevat niitä, ja sama
sähköposti toimii lähes kaikille.

## Toimintatapa

Lähettäkää jokaiselle GDPR:n mukainen poistopyyntö (EU/ETA) tai CCPA:n mukainen
poistopyyntö (Kalifornia). Delistd tekee tämän massana: `delistd send` on juuri sitä
varten, tai voitte lähettää pyynnöt käsin komennoilla `delistd draft` / `delistd send --manual`.

Jos Delistdillä ei ole välittäjästä toimivaa sähköpostiosoitetta, etsikää yrityksen
verkkosivuilta tietosuoja- tai "tietosuojavalintanne" -sivu; Yhdysvaltain osavaltioiden
lakien piiriin kuuluvilla mainontayrityksillä sellainen on yhä useammin.

## Mitä odottaa

- Monet eivät vastaa lainkaan, mutta niiden on silti toimittava.
- Osa kertoo, ettei "tunnista" Teitä, koska ne tunnistavat ihmiset evästeiden tai
  laitetunnisteiden eikä nimen perusteella. Jos Teillä ei ole niiden seurantatunnisteita
  (esimerkiksi estätte kolmansien osapuolten evästeet), nimeenne ei välttämättä ole yhdistetty
  mitään, mutta pyyntö pakottaa ne silti tarkistamaan asian.
- Muutama pyytää käyttämään tiettyä lomaketta. Käyttäkää sitä.

## Laite- ja mainostunnisteet {#device-ids}

Jotkin mainosyritykset tuntevat puhelimenne, televisionne tai selaimenne pääasiassa tunnistenumeron perusteella. Ne eivät ilmoita säilyttävänsä nimeänne tai sähköpostiosoitettanne, joten Delistd ei lähetä niille sähköpostia. Teidän on toimittava itse laitteelta, tässä järjestyksessä.

1. Jos haluatte tietojen poistamista, avatkaa ensin alla oleva yrityksen linkki kyseisellä laitteella tai selaimella. Sen lomake lukee tunnisteen sieltä tai pyytää kirjoittamaan mainostunnisteenne.
2. Estäkää sitten seuranta jatkossa. iPhone: Asetukset → Tietosuoja ja turvallisuus → Seuranta, poistakaa käytöstä ”Salli appien pyytää lupaa seurata”. Android: Asetukset → Tietosuoja → Mainokset, poistakaa mainostunnus.
3. Poistakaa älytelevisiosta käytöstä mainosten personointi ja katselutiedot. Estäkää selaimessa kolmannen osapuolen evästeet ja tyhjentäkää nykyiset.

Jos poistatte tunnisteen tai evästeet ensin, yritys ei ehkä enää löydä vanhoja tietoja. Jotkin yritykset tarjoavat vain kieltäytymismahdollisuuden, eivät poistoa.

### Yritykset

{{< device-id-vendors >}}
