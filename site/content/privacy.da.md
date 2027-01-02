---
title: "Privatliv"
description: "Hvad dette websted indsamler (cookiefri, samlede besøgstal), hvad Delistd-værktøjet på din maskine ikke indsamler (intet om din brug når os), og hvad Drumandbytes OÜ opbevarer, når du beder om betalt opsætningshjælp."
---

*Dette er en oversættelse af hensyn til læsbarheden; den engelske version er den gældende.*

Tre forskellige ting findes under dette navn, og de har meget forskellige svar: værktøjet og dette websted, som næsten ikke indsamler noget, og den valgfri betalte opsætningstjeneste, som opbevarer nogle af dine oplysninger.

## Værktøjet

Delistd kører på din egen maskine. Din profil, de mæglere, du har kontaktet, og
hvert svar, du har modtaget, bliver i en lokal database på den maskine.
Anmodninger om sletning går direkte fra din mailkonto til mægleren.

Intet sendes til os. Der er ingen konto, ingen synkronisering, ingen telemetri og
ingen server hos os på vejen. Vi kunne ikke fortælle dig, hvor mange der bruger
Delistd, eller hvilke mæglere de har skrevet til, fordi vi aldrig modtager noget
af det.

Det følger af, hvordan
værktøjet er bygget, og du kan efterprøve det i kildekoden.

### Hvad der forlader din maskine

Det er de eneste forbindelser, Delistd opretter. Hver enkelt kan ses i kildekoden.

| Til | Hvad den får | Hvornår |
| --- | --- | --- |
| Din mailudbyder | De sletningsanmodninger, du sender (SMTP), og et login til at læse svarene (IMAP). Hvis du slår kopier til (slået fra som standard), sendes hver e-mail også til din egen adresse | Når du sender eller søger efter svar |
| Datamæglerne | Selve anmodningen: dit navn og de oplysninger, du har indtastet, pr. mail fra din egen postkasse. Opt-out-formularer og bekræftelseslinks åbnes på mæglerens eget websted | Når du sender, udfylder en formular eller bekræfter et link |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Et download af den offentlige mæglerliste. Ingen af dine oplysninger; anmodningen siger kun `delistd-update-brokers` | Kun når du kører `delistd update` eller trykker på knappen i Indstillinger. Hvis beskeden om nye lister slås til (den er slået fra som standard), spørger Delistd også én gang om dagen. En AI-assistent, der er forbundet med Delistd, kan også spørge. |
| Microsoft | Login, for Outlook.com-, Hotmail- og Live-konti | Ved login og når tokenet fornyes |
| Din AI-assistent | Hvad værktøjerne returnerer, hvis du kører `delistd mcp` og godkender en batch | Kun mens `delistd mcp` kører |

Intet andet kontaktes. Delistd tjekker ikke for nye versioner, indlæser ikke skrifttyper eller scripts fra andre websteder og sender ikke nedbrudsrapporter. [Sikkerheds- og privatlivsmodellen](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) oplister, hvor hvert af disse punkter håndhæves i koden.

### Login til Outlook.com

Microsoft accepterer kun OAuth for Outlook.com-, Hotmail- og Live-konti. Hvis du bruger det login, godkender du Delistd på Microsofts egen side, og din computer taler direkte med Microsoft. Loginet (et refresh-token) gemmes på din computer, krypteret som en adgangskode, og bruges kun til at sende dine anmodninger og læse svar. Drumandbytes har registreret appen "Delistd" hos Microsoft, men modtager hverken tokens, mail eller en liste over, hvem der har logget ind. Microsoft, som udbyder af din konto, behandler loginet efter sine egne privatlivsvilkår. Microsoft viser på sin godkendelsesside appen som fra en bekræftet udgiver (Drumandbytes OÜ). Tilbagekald Delistd når som helst under din Microsoft-kontos apptilladelser.

## Dette websted

Webstedet består af statiske sider, der leveres af Cloudflare Pages. Cloudflare
sidder foran det og fører to slags samlede tal:

- Sidevisninger (Cloudflare Web Analytics): hvilke sider der besøges, nogenlunde
  hvor mange gange, og henvisende kilder.
- Henvisninger: hvilket websted eller link der sendte et besøg: det henvisende
  steds navn (eller et kort mærke, vi tilføjer til vores egne links) og
  sidestien, uden query-strengen. Opbevares i tre måneder.

Ingen af dem sætter cookies, bruger en identifikator på tværs af websteder eller gemmer din
IP-adresse. Vi har ingen mulighed for at udpege dig i dem, og det er også derfor,
der ikke er noget cookiebanner at klikke igennem.

Én databehandler er involveret i at levere denne side til dig:

| Hvem | Hvad de ser | Hvorfor |
| --- | --- | --- |
| Cloudflare | Din IP-adresse og request-headere, som enhver webserver gør | Levering af webstedet, samlede besøgstal |

## Betalt opsætning og support

Værktøjet og dette websted ser aldrig dine adgangsoplysninger eller dine mæglersvar. Hvis du beder [Drumandbytes OÜ](/da/support/) om et tilbud eller betaler for opsætningshjælp, er det et separat forhold, og Drumandbytes OÜ (Estland, oplysninger nedenfor) er dataansvarlig for det, det indebærer.

Hvad vi indsamler fra dig: dit navn og din e-mailadresse, hvad du fortæller os om din opsætning (operativsystem, land, mailudbyder), dit valgte tidspunkt og faktureringsoplysningerne på en faktura. Du skal give os disse for, at vi kan give et tilbud og udføre arbejdet.

| Hvad | Hvorfor | Hvor længe |
| --- | --- | --- |
| Navn, e-mailadresse og det, du skrev til os | For at besvare dig, give et tilbud og udføre arbejdet | Så længe henvendelsen eller arbejdet er åbent; hvis du ikke bliver kunde, slettes det |
| Korrespondance med kunder | For at hjælpe dig og håndtere eventuelle krav | Op til tre år efter arbejdet, derefter slettet |
| Faktureringsoplysninger på en faktura | For at fakturere dig og opfylde vores bogføringspligt | Syv år, som den estiske bogføringslov kræver |

Live-opsætningssessioner optages ikke. Under en session kan vi se din skærm, som kan vise din profil eller mæglersvar, men vi beholder intet af det. Du taster din postkasses adgangskode på din egen computer; vi modtager den aldrig, skriver den ikke ned og beholder ingen adgang til din maskine bagefter.

Hvem der ellers håndterer det: Vi bruger nogle få udbydere til at drive dette, og de handler efter vores instrukser:

| Hvem | Hvad de håndterer | Hvorfor |
| --- | --- | --- |
| Stripe | Dine betalingsoplysninger og fakturaen | Betaling, kvitteringer og eventuel moms |
| Vores e-mailudbyder | Dine beskeder til og fra os | At besvare dig |

Nogle af disse udbydere kan behandle data uden for EØS. Hvor de gør det, støtter de sig til sikkerhedsforanstaltninger, som loven anerkender, såsom en tilstrækkelighedsafgørelse eller standardkontraktbestemmelser. Vi sælger ikke dine oplysninger og bruger dem ikke til markedsføring, og vi træffer ingen automatiske afgørelser om dig.

[Vilkårene for betalt opsætning](/support/terms/) dækker resten.

## Retsgrundlag

Samlet, cookiefri statistik på et offentligt websted: legitim interesse,
GDPR artikel 6, stk. 1, litra f. At vide nogenlunde hvor mange der finder
projektet er proportionalt, og det kan ikke identificere nogen.

Betalt opsætning og support: skridt, du beder om forud for en kontrakt, og
opfyldelse af den (artikel 6, stk. 1, litra b), og opbevaring af fakturaer, fordi
loven kræver det (artikel 6, stk. 1, litra c).

## Dine rettigheder

Vi har ingen personoplysninger om dig fra dette websted; intet gemmes ud over de
samlede tal og det, som databehandlerne ovenfor opbevarer i deres egne logfiler.
Så der er intet af dit, vi kan eksportere eller slette.

Hvis du har skrevet til os eller har været kunde, kan du bede om at få at vide,
hvad vi har, få det rettet eller slettet, bede os begrænse brugen, modtage det i
et brugbart format eller gøre indsigelse mod vores brug af det. Sletning rækker
ikke til fakturaer, som vi er forpligtet til at gemme efter loven. Hvor vi støtter
os til dit samtykke, kan du trække det tilbage når som helst. Skriv til
<privacy@drumandbytes.com>, så svarer vi inden for en måned.

Hvis du bruger værktøjet, ligger dataene på din computer under din kontrol. Slet
databasen, og de er væk.

## Hvem er ansvarlig

Delistd drives af Drumandbytes OÜ (registreringskode 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estland. Skriv til <privacy@drumandbytes.com> om alt på denne
side, herunder alle rettighederne ovenfor.

Du kan også rejse noget offentligt som en
[GitHub-issue](https://github.com/drumandbytes/delistd/issues/new).

Hvis du mener, at vi har det forkert, kan du klage til den estiske
databeskyttelsesmyndighed (Andmekaitse Inspektsioon, <https://www.aki.ee>) eller,
hvis du er andre steder i EU eller EØS, til din nationale databeskyttelsesmyndighed; se [Tilsynsmyndigheder for privatliv](/da/authorities/).
