---
title: "Spørgsmål og svar"
description: "Klare svar om Delistd: hvad det gør, hvad det kræver af dig, hvor dine data havner, hvad du kan forvente af mæglerne, og hvad du skal have klar til en betalt opsætningssession."
---

## Det grundlæggende

### Hvad gør Delistd?

Det sender anmodninger om sletning til datamæglerne på sin liste fra din egen e-mailkonto, formuleret efter det sted, hvor du bor (GDPR artikel 17 for EU, Storbritannien og EØS; CCPA for Californien). Det læser svarene, sorterer dem og fortæller dig, hvilke der kræver noget af dig. Det fører en oversigt over, hvad der er sendt og hvornår.

### Er det virkelig gratis?

Ja. Værktøjet, mæglerlisten og dokumentationen er MIT-licenseret. [Betalt opsætningshjælp](/da/support/) findes til dem, der helst ikke vil gøre det alene, og intet i værktøjet er holdt tilbage for kunder.

### Hvor havner mine data?

Dine oplysninger bliver på din computer. Anmodningerne går fra din mailkonto til mæglerne, hvilket er hele pointen med værktøjet. Intet sendes til Delistd-projektet: ingen konto, ingen synkronisering, ingen telemetri. [Privatlivssiden](/da/privacy/) har detaljerne.

### Skal jeg være teknisk?

Nej. [Trin-for-trin-guiden](/docs/) er skrevet til folk, der aldrig har brugt en kommandolinje, og tager omkring 15 minutter. Hvis du hellere vil have en med ved din side, se [betalt opsætning](/da/support/).

## Hvad det kræver

### Hvad skal jeg bruge?

En computer med macOS, Windows eller Linux (det er ikke en telefon-app), en e-mailadresse at sende fra og dit navn og helst din postadresse, fordi mæglerne bruger dem til at matche anmodninger med poster.

### Hvorfor en app-adgangskode og ikke min almindelige adgangskode?

En app-adgangskode er en separat adgangskode på 16 tegn, som din udbyder laver til én app. Den kan kun sende og læse mail, og du kan slette den når som helst. Din rigtige adgangskode bliver aldrig givet til Delistd. Gmail, iCloud og Fastmail fungerer sådan; Outlook.com, Hotmail og Live bruger et Microsoft-login; Proton Mail kræver sin Bridge-app.

### Skal jeg bruge min primære e-mailadresse?

Det kan du, men en dedikeret adresse til sletningsanmodninger holder svar og eventuel ny spam væk fra din primære indbakke. Vi anbefaler en, og vi opretter den sammen med dig i en opsætningssession, hvis du vil.

### Jeg vil ikke give noget værktøj adgang til min e-mail.

Så brug muligheden "send dem selv". Delistd forbereder hver e-mail, og du sender den fra din egen mailapp og markerer den derefter som sendt. Det går langsommere, og derfor sender mange nogle få i hånden og lader Delistd sende resten.

## Hvad du kan forvente

### Sletter mæglerne alt?

Ikke alle, og ingen kan love, at de gør det. Nogle handler hurtigt, nogle beder om en formular eller et id, nogle svarer aldrig. Delistd registrerer, hvad hver enkelt svarede, og sender igen efter en tidsplan, fordi mæglerne genindlæser folk på deres lister. Hvis en mægler ignorerer fristen, er eksportrapporten dit bevis i en klage til din databeskyttelsesmyndighed. Se [når en mægler ignorerer dig](/da/guides/when-a-broker-ignores-you/).

### Hvor lang tid tager det?

Efter GDPR skal en mægler svare inden for en måned, hvilket kan forlænges i komplekse sager. Californiens lov giver 45 dage. Svarene kommer over uger, så den første afsendelse er begyndelsen, ikke slutningen.

### Finder Delistd ud af, hvor mine data er?

Nej. Det sender anmodninger til mæglerne på sin liste. Det søger ikke på nettet efter dine oplysninger og kan ikke kontrollere, at en mægler faktisk har slettet noget, kun registrere, hvad de sagde.

## Betalte opsætningssessioner

### Hvad skal jeg have klar til en session?

- En computer, du kan installere software på (macOS, Linux eller Windows).
- En e-mailkonto, du gerne vil dedikere til sletningsanmodninger, eller vi opretter en sammen.
- Din telefon, hvis din e-mailudbyder sender en kode, når du logger ind.
- Dit navn og den postadresse, du vil have mæglerne til at bruge.

Du behøver hverken legitimation eller tekniske kundskaber.

### Hvad ser og beholder I?

Under sessionen kan vi se din skærm. Intet bliver optaget. Du taster selv din postkasses adgangskode på din egen maskine, og vi modtager den aldrig og beholder ingen adgang bagefter.

### Hvordan booker og betaler jeg, og hvordan ændrer jeg en booking?

Du får et tilbud med den endelige pris, derefter aftaler vi en tid pr. e-mail, og du betaler med kort. Tider tilbydes mindst 24 timer i forvejen. Alt tidligere sker kun efter aftale, mod et tillæg på 10 €. Du kan flytte en session gratis med 24 timers varsel. Den fulde ordlyd står i [vilkårene](/support/terms/).

### Tilbyder I en hostet version?

Nej, og det er bevidst. En hostet kopi ville betyde, at vi opbevarede din postkasses loginoplysninger og dine personlige oplysninger. Når det foregår på din egen maskine, bliver begge dele hos dig.

Mangler der noget på denne side, eller har du et par ord om, hvordan Delistd virkede for dig? Brug [feedbackformularen på GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), eller skriv blot til [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}), hvis du ikke bruger GitHub. Hvis Delistd har været nyttigt, hjælper en stjerne på [GitHub](https://github.com/drumandbytes/delistd) eller en deling det med at nå ud til flere.
