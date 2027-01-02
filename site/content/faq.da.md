---
title: "Spørgsmål og svar"
description: "Klare svar om Delistd: hvad det gør, hvad det kræver af Dem, hvor Deres data havner, hvad De kan forvente af mæglerne, og hvad De skal have klar til en betalt opsætningssession."
---

## Det grundlæggende

### Hvad gør Delistd?

Det sender anmodninger om sletning til datamæglerne på sin liste fra Deres egen e-mailkonto, formuleret efter det sted, hvor De bor (GDPR artikel 17 for EU, Storbritannien og EØS; CCPA for Californien). Det læser svarene, sorterer dem og fortæller Dem, hvilke der kræver noget af Dem. Det fører en oversigt over, hvad der er sendt og hvornår.

### Er det virkelig gratis?

Ja. Værktøjet, mæglerlisten og dokumentationen er MIT-licenseret. [Betalt opsætningshjælp](/da/support/) findes til dem, der helst ikke vil gøre det alene, og intet i værktøjet er holdt tilbage for kunder.

### Hvor havner mine data?

Deres oplysninger bliver på Deres computer, indtil De sender dem til en mægler. Anmodningerne går fra Deres mailkonto til mæglerne. Intet sendes til Delistd-projektet: ingen konto, ingen synkronisering, ingen telemetri. [Privatlivssiden](/da/privacy/) har detaljerne.

### Skal jeg være teknisk?

Nej. [Trin-for-trin-guiden](/docs/) er skrevet til folk, der aldrig har brugt en kommandolinje, og tager omkring 15 minutter. Hvis De hellere vil have en med ved Deres side, se [betalt opsætning](/da/support/).

## Hvad det kræver

### Hvad skal jeg bruge?

En computer med macOS, Windows eller Linux (det er ikke en telefon-app), en e-mailadresse at sende fra og Deres navn og helst Deres postadresse, fordi mæglerne bruger dem til at matche anmodninger med poster.

### Hvorfor en app-adgangskode og ikke min almindelige adgangskode?

En app-adgangskode er en separat adgangskode på 16 tegn, som Deres udbyder laver til én app. Den kan kun sende og læse mail, og De kan slette den når som helst. Deres rigtige adgangskode bliver aldrig givet til Delistd. Gmail, iCloud og Fastmail fungerer sådan; Outlook.com, Hotmail og Live bruger et Microsoft-login; Proton Mail kræver sin Bridge-app.

### Skal jeg bruge min primære e-mailadresse?

Det kan De, men en dedikeret adresse til sletningsanmodninger holder svar og eventuel ny spam væk fra Deres primære indbakke. Vi anbefaler en, og vi opretter den sammen med Dem i en opsætningssession, hvis De vil.

### Jeg vil ikke give noget værktøj adgang til min e-mail.

Så brug muligheden "send dem selv". Delistd forbereder hver e-mail, og De sender den fra Deres egen mailapp og markerer den derefter som sendt. Det går langsommere, og derfor sender mange nogle få i hånden og lader Delistd sende resten.

## Hvad De kan forvente

### Sletter mæglerne alt?

Ikke alle, og ingen kan love, at de gør det. Nogle handler hurtigt, nogle beder om en formular eller legitimation, nogle svarer aldrig. Delistd registrerer, hvad hver enkelt svarede, og sender igen efter en tidsplan, fordi mæglerne lægger folk på deres lister igen. Hvis en mægler ignorerer fristen, er eksportrapporten Deres bevis i en klage til Deres databeskyttelsesmyndighed. Se [når en mægler ignorerer Dem](/da/guides/when-a-broker-ignores-you/).

### Hvor lang tid tager det?

Efter GDPR skal en mægler svare inden for en måned, hvilket kan forlænges i komplekse sager. Californiens lov giver 45 dage. Svarene kommer over uger, så regn med at skulle sende igen.

### Finder Delistd ud af, hvor mine data er?

Nej. Det sender anmodninger til de mæglere på listen, der passer til Deres land og Deres indstillinger. Det søger ikke på nettet efter Deres oplysninger og ved ikke, hvilke mæglere der har dem. Mange vil derfor svare, at de intet har, og hver af dem har så set oplysningerne i Deres brev. Før Deres første afsendelse viser det, hvor mange virksomheder det drejer sig om, og lader Dem indsnævre udvalget. Det kan ikke kontrollere, at en mægler faktisk har slettet noget, kun registrere, hvad den har svaret.

## Listen og brevene

### Hvor mange mæglere er der på listen?

Over 1.400. Med hele listen valgt sender Delistd mail til over 750 af dem og linker til fravalgsformularer for over 200 mere, som De selv udfylder. De fleste af resten dækker kun andre lande eller kender kun folk via cookie- eller enheds-id, så en anmodning med navn finder ingenting. En mindre, håndkontrolleret liste med over 300 mæglere fås med `send --list verified`. [Mæglerregisteret](/da/brokers/) viser dem alle.

### Hvilket brev sendes?

Det, der gælder for Deres land: GDPR-brevet for EU, EØS og Storbritannien, ellers den skabelon, De har valgt. Californien og Colorado har deres egne (CCPA og Colorado Privacy Act), og hvert af de 20 lande med en lokal databeskyttelseslov, fra Brasilien, Mexico og Argentina til Japan, Tyrkiet, Saudi-Arabien og Singapore, får et brev efter sin egen lov. Se [breve og myndigheder](/templates/).

### Hvilke sprog understøtter det?

Brugerfladen findes på 35 sprog. GDPR-breve sendes på mæglerens sprog, hvor der findes en oversættelse (24 sprog inklusive engelsk), og klagebreve skrives på 24. Se [sprog](/languages/).

### Hvem klager jeg til, hvis en mægler ignorerer mig?

Deres databeskyttelsesmyndighed. Delistd har en liste med 61 i hele verden, og `delistd export` og `delistd complaint` bruger den for Deres land. Se [når en mægler ignorerer Dem](/da/guides/when-a-broker-ignores-you/).

### Kan jeg stole på et svar, der siger, at mine data er slettet?

Kun så langt afsenderen kan kontrolleres. Et svar, der melder succes eller "ingen data om Dem", får kun lov til at ændre Deres status, hvis den modtagende mailserver har stået inde for afsenderen, eller svaret citerer Deres besked. Ellers gemmer Delistd det, markerer det, så De kan læse det, og lader status være. Det kan heller ikke bekræfte, at en mægler faktisk har slettet noget.

### Er der en grænse for, hvor mange e-mails det sender?

Ja. 450 pr. rullende 24 timer som standard, talt for hele postkassen, så to profiler, der sender fra samme konto, deler grænsen. Mæglere, der stadig er inden for deres ventetid, springes over (31 dage, hvis de ikke har svaret, 180, hvis de har bekræftet sletning eller ikke har nogen data), og når De kører `delistd send` igen, fortsætter det, hvor det stoppede.

### Hvorfor blev en listeopdatering afvist?

En opdatering af mæglerlisten, hvor mere end 20 % af posterne har ændret e-mailadresse, fravalgslink eller websted eller er blevet tilføjet eller fjernet, afvises, fordi listen afgør, hvor Deres personoplysninger sendes hen. Hvis De forventer det (en stor, legitim opdatering tæller også), så kør `delistd update --force`; knappen i webgrænsefladen gennemtvinger aldrig.

## Konti, De selv sletter

### Sletter Delistd min Facebook-, Amazon- eller Spotify-konto?

Nej. De tjenester tager ikke imod sletningsmails. [Kontotjeklisten](/accounts/) har 1.589 tjenester med den side, hvor De sletter kontoen eller beder om at få Deres data slettet, efter kategori og land. De åbner selv hvert link.

### Kan det sende en e-mail til en tjeneste for mig?

For ti tjenester, hvis egen side siger, at man skal sende en anmodning pr. e-mail, ja, men kun hvis De slår det til (Indstillinger, Konto-tjekliste), kun for konti, De har markeret som Deres, og kun efter at De har læst og sendt udkastet. Adressen er fastlagt af tjeklisten, en tjeneste får højst én e-mail pr. 25 dage, og automatiseringen sender dem aldrig. Svar knyttes til kontoen og vises der.

### Hvad sker der med de svar i min indbakke?

De vælger: læg dem i mappen Delistd (standard), markér dem som læst, giv dem en etiket i Gmail og lad dem blive i indbakken, eller lad dem være.

## Sikkerhed

### Er det sikkert at lade webgrænsefladen køre?

Den lytter kun på localhost og har intet login, så lad det blive ved det. Mailadgangskoder krypteres med en nøgle, der er knyttet til Deres maskine, og kan låses bag en adgangssætning. [Sikkerhedssiden](/da/security/) forklarer, hvad der gemmes, og hvad hver kontrol gør.

## Betalte opsætningssessioner

### Hvad skal jeg have klar til en session?

- En computer, De kan installere software på (macOS, Linux eller Windows).
- En e-mailkonto, De gerne vil dedikere til sletningsanmodninger, eller vi opretter en sammen.
- Deres telefon, hvis Deres e-mailudbyder sender en kode, når De logger ind.
- Deres navn og den postadresse, De vil have mæglerne til at bruge.

De behøver hverken legitimation eller tekniske kundskaber.

### Hvad ser og beholder I?

Under sessionen kan vi se Deres skærm. Intet bliver optaget. De taster selv Deres postkasses adgangskode på Deres egen maskine, og vi modtager den aldrig og beholder ingen adgang bagefter.

### Hvordan booker og betaler jeg, og hvordan ændrer jeg en booking?

De får et tilbud med den endelige pris, derefter aftaler vi en tid pr. e-mail, og De betaler med kort. Tider tilbydes mindst 24 timer i forvejen. Alt tidligere sker kun efter aftale, mod et tillæg på 10 €. De kan flytte en session gratis med 24 timers varsel. Den fulde ordlyd står i [vilkårene](/support/terms/).

### Tilbyder I en hostet version?

Nej. En hostet kopi ville betyde, at vi opbevarede Deres postkasses loginoplysninger og Deres personlige oplysninger, så det kører på Deres egen maskine.

Mangler der noget på denne side, eller har De et par ord om, hvordan Delistd virkede for Dem? Brug [feedbackformularen på GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), eller skriv blot til [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}), hvis De ikke bruger GitHub.
