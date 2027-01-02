---
title: "Opt-out från reklammäklare"
description: "Den långa svansen av adtech- och databerikningsmäklare som köper och säljer era enhets-ID:n och kontaktuppgifter, och varför ett välskrivet mejl täcker de flesta av dem."
---

De flesta företagen i [datamäklarkatalogen](/sv/brokers/) är inte personsökningssajter;
de är **reklam- och databerikningsmäklare**: de köper, berikar och säljer vidare
marknadsföringsprofiler (intressen, köpavsikt, ungefärlig plats, hushållsattribut)
till annonsörer och andra dataföretag.

De har sällan en snygg sida för "ta bort mig". Men samma lagar gäller, och samma
mejl fungerar för nästan alla.

## Tillvägagångssättet

Skicka var och en en begäran om radering enligt GDPR (EU/EES) eller en begäran
om borttagning enligt CCPA (Kalifornien). Delistd gör det i bulk: det är poängen
med `delistd send`, eller så kan ni skicka dem för hand med `delistd draft` /
`delistd send --manual`.

För en mäklare där Delistd saknar en fungerande e-postadress, titta på företagets
webbplats efter en sida om integritet eller "era integritetsval"; adtech-företag
som omfattas av amerikanska delstatslagar har allt oftare en sådan.

## Vad ni kan vänta er

- Många svarar inte alls, men är ändå skyldiga att agera.
- Vissa säger att de "inte känner igen" er eftersom de utgår från cookies eller
  enhets-ID:n, inte ert namn. Om ni inte har deras spårningsidentifierare
  (t.ex. för att ni blockerar tredjepartscookies) kan det faktiskt vara så att
  ingenting är kopplat till ert namn, men begäran tvingar dem ändå att kontrollera.
- Några ber er använda ett särskilt formulär. Följ det.

## Enhets- och annons-ID {#device-ids}

Vissa annonsföretag känner till er telefon, tv eller webbläsare främst genom ett ID-nummer. De uppger inte att de sparar ert namn eller er e-postadress, så Delistd mejlar dem inte. Ni måste agera från själva enheten, i denna ordning.

1. För att få uppgifter raderade öppnar ni först företagets länk nedan på den aktuella enheten eller webbläsaren. Formuläret läser ID:t där eller ber er skriva in ert annons-ID.
2. Stoppa sedan fortsatt spårning. iPhone: Inställningar → Integritet och säkerhet → Spårning, stäng av ”Tillåt att appar ber att få spåra”. Android: Inställningar → Integritet → Annonser, radera annons-ID:t.
3. På en smart-tv stänger ni av annonsanpassning och tittardata. I webbläsaren blockerar ni tredjepartskakor och rensar de befintliga.

Raderar ni ID:t eller kakorna först kanske företaget inte längre hittar de gamla uppgifterna. Vissa företag erbjuder bara att avböja, inte radering.

### Företag

{{< device-id-vendors >}}
