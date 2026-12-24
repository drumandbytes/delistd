---
title: "Opt-out från reklammäklare"
description: "Den långa svansen av adtech- och databerikningsmäklare som köper och säljer dina enhets-ID:n och kontaktuppgifter, och varför ett välskrivet mejl täcker de flesta av dem."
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
med `delistd send`, eller så kan du skicka dem för hand med `delistd draft` /
`delistd send --manual`.

För en mäklare där Delistd saknar en fungerande e-postadress, titta på företagets
webbplats efter en sida om integritet eller "dina integritetsval"; adtech-företag
som omfattas av amerikanska delstatslagar har allt oftare en sådan.

## Vad du kan vänta dig

- Många svarar inte alls, men är ändå skyldiga att agera.
- Vissa säger att de "inte känner igen" dig eftersom de utgår från cookies eller
  enhets-ID:n, inte ditt namn. Om du inte har deras spårningsidentifierare
  (t.ex. för att du blockerar tredjepartscookies) kan det faktiskt vara så att
  ingenting är kopplat till ditt namn, men begäran tvingar dem ändå att kontrollera.
- Några ber dig använda ett särskilt formulär. Följ det.

## Enhets- och annons-ID {#device-ids}

Vissa annonsföretag känner till din telefon, tv eller webbläsare främst genom ett ID-nummer. De uppger inte att de sparar ditt namn eller din e-postadress, så Delistd mejlar dem inte. Du måste agera från själva enheten, i denna ordning.

1. För att få uppgifter raderade öppnar du först företagets länk nedan på den aktuella enheten eller webbläsaren. Formuläret läser ID:t där eller ber dig skriva in ditt annons-ID.
2. Stoppa sedan fortsatt spårning. iPhone: Inställningar → Integritet och säkerhet → Spårning, stäng av ”Tillåt att appar ber att få spåra”. Android: Inställningar → Integritet → Annonser, radera annons-ID:t.
3. På en smart-tv stänger du av annonsanpassning och tittardata. I webbläsaren blockerar du tredjepartskakor och rensar de befintliga.

Raderar du ID:t eller kakorna först kanske företaget inte längre hittar de gamla uppgifterna. Vissa företag erbjuder bara att avböja, inte radering.

### Företag

{{< device-id-vendors >}}
