---
title: "Privatliv"
description: "Hvad dette websted indsamler (cookiefri, samlede besøgstal), hvad Delistd-værktøjet på Deres maskine ikke indsamler (intet om Deres brug når os), og hvad Drumandbytes OÜ opbevarer, når De beder om betalt opsætningshjælp."
---

*Dette er en oversættelse af hensyn til læsbarheden; den engelske version er den gældende.*

Tre forskellige ting findes under dette navn, og de har meget forskellige svar: værktøjet og dette websted, som næsten ikke indsamler noget, og den valgfri betalte opsætningstjeneste, som opbevarer nogle af Deres oplysninger.

## Værktøjet

Delistd kører på Deres egen maskine. Deres profil, de mæglere, De har kontaktet, og
hvert svar, De har modtaget, bliver i en lokal database på den maskine.
Anmodninger om sletning går direkte fra Deres mailkonto til mægleren.

Intet sendes til os. Der er ingen konto, ingen synkronisering, ingen telemetri og
ingen server hos os på vejen. Vi kunne ikke fortælle Dem, hvor mange der bruger
Delistd, eller hvilke mæglere de har skrevet til, fordi vi aldrig modtager noget
af det.

Det følger af, hvordan
værktøjet er bygget, og De kan efterprøve det i kildekoden.

### Hvad der forlader Deres maskine

Det er de eneste forbindelser, Delistd opretter. Hver enkelt kan ses i kildekoden.

| Til | Hvad den får | Hvornår |
| --- | --- | --- |
| Deres mailudbyder | De sletningsanmodninger, De sender (SMTP), og et login til at læse svarene (IMAP). Hvis De slår kopier til (slået fra som standard), sendes hver e-mail også til Deres egen adresse | Når De sender eller søger efter svar |
| Datamæglerne | Selve anmodningen: Deres navn og de oplysninger, De har indtastet, pr. mail fra Deres egen postkasse. Opt-out-formularer og bekræftelseslinks åbnes på mæglerens eget websted | Når De sender, udfylder en formular eller bekræfter et link |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Et download af den offentlige mæglerliste. Ingen af Deres oplysninger; anmodningen siger kun `delistd-update-brokers` | Kun når De kører `delistd update` eller trykker på knappen i Indstillinger. Hvis beskeden om nye lister slås til (den er slået fra som standard), spørger Delistd også én gang om dagen. En AI-assistent, der er forbundet med Delistd, kan også spørge. |
| Microsoft | Login, for Outlook.com-, Hotmail- og Live-konti | Ved login og når tokenet fornyes |
| Deres AI-assistent | Hvad værktøjerne returnerer, hvis De kører `delistd mcp` og godkender en batch | Kun mens `delistd mcp` kører |

Intet andet kontaktes. Delistd tjekker ikke for nye versioner, indlæser ikke skrifttyper eller scripts fra andre websteder og sender ikke nedbrudsrapporter. [Sikkerheds- og privatlivsmodellen](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) oplister, hvor hvert af disse punkter håndhæves i koden.

### Login til Outlook.com

Microsoft accepterer kun OAuth for Outlook.com-, Hotmail- og Live-konti. Hvis De bruger det login, godkender De Delistd på Microsofts egen side, og Deres computer taler direkte med Microsoft. Loginet (et refresh-token) gemmes på Deres computer, krypteret som en adgangskode, og bruges kun til at sende Deres anmodninger og læse svar. Drumandbytes har registreret appen "Delistd" hos Microsoft, men modtager hverken tokens, mail eller en liste over, hvem der har logget ind. Microsoft, som udbyder af Deres konto, behandler loginet efter sine egne privatlivsvilkår. Microsoft viser på sin godkendelsesside appen som fra en bekræftet udgiver (Drumandbytes OÜ). Tilbagekald Delistd når som helst under Deres Microsoft-kontos apptilladelser.

## Dette websted

Webstedet består af statiske sider, der leveres af Cloudflare Pages. Cloudflare
sidder foran det og fører to slags samlede tal:

- Sidevisninger (Cloudflare Web Analytics): hvilke sider der besøges, nogenlunde
  hvor mange gange, og henvisende kilder.
- Henvisninger: hvilket websted eller link der sendte et besøg: det henvisende
  steds navn (eller et kort mærke, vi tilføjer til vores egne links) og
  sidestien, uden query-strengen. Opbevares i tre måneder.

Ingen af dem sætter cookies, bruger en identifikator på tværs af websteder eller gemmer Deres
IP-adresse. Vi har ingen mulighed for at udpege Dem i dem, og det er også derfor,
der ikke er noget cookiebanner at klikke igennem.

Én databehandler er involveret i at levere denne side til Dem:

| Hvem | Hvad de ser | Hvorfor |
| --- | --- | --- |
| Cloudflare | Deres IP-adresse og request-headere, som enhver webserver gør | Levering af webstedet, samlede besøgstal |

## Betalt opsætning og support

Værktøjet og dette websted ser aldrig Deres adgangsoplysninger eller Deres mæglersvar. Hvis De beder [Drumandbytes OÜ](/da/support/) om et tilbud eller betaler for opsætningshjælp, er det et separat forhold, og Drumandbytes OÜ (Estland, oplysninger nedenfor) er dataansvarlig for det, det indebærer.

Hvad vi indsamler fra Dem: Deres navn og Deres e-mailadresse, hvad De fortæller os om Deres opsætning (operativsystem, land, mailudbyder), Deres valgte tidspunkt og faktureringsoplysningerne på en faktura. De skal give os disse for, at vi kan give et tilbud og udføre arbejdet.

| Hvad | Hvorfor | Hvor længe |
| --- | --- | --- |
| Navn, e-mailadresse og det, De skrev til os | For at besvare Dem, give et tilbud og udføre arbejdet | Så længe henvendelsen eller arbejdet er åbent; hvis De ikke bliver kunde, slettes det |
| Korrespondance med kunder | For at hjælpe Dem og håndtere eventuelle krav | Op til tre år efter arbejdet, derefter slettet |
| Faktureringsoplysninger på en faktura | For at fakturere Dem og opfylde vores bogføringspligt | Syv år, som den estiske bogføringslov kræver |

Live-opsætningssessioner optages ikke. Under en session kan vi se Deres skærm, som kan vise Deres profil eller mæglersvar, men vi beholder intet af det. De taster Deres postkasses adgangskode på Deres egen computer; vi modtager den aldrig, skriver den ikke ned og beholder ingen adgang til Deres maskine bagefter.

Hvem der ellers håndterer det: Vi bruger nogle få udbydere til at drive dette, og de handler efter vores instrukser:

| Hvem | Hvad de håndterer | Hvorfor |
| --- | --- | --- |
| Stripe | Deres betalingsoplysninger og fakturaen | Betaling, kvitteringer og eventuel moms |
| Vores e-mailudbyder | Deres beskeder til og fra os | At besvare Dem |

Nogle af disse udbydere kan behandle data uden for EØS. Hvor de gør det, støtter de sig til sikkerhedsforanstaltninger, som loven anerkender, såsom en tilstrækkelighedsafgørelse eller standardkontraktbestemmelser. Vi sælger ikke Deres oplysninger og bruger dem ikke til markedsføring, og vi træffer ingen automatiske afgørelser om Dem.

[Vilkårene for betalt opsætning](/support/terms/) dækker resten.

## Retsgrundlag

Samlet, cookiefri statistik på et offentligt websted: legitim interesse,
GDPR artikel 6, stk. 1, litra f. At vide nogenlunde hvor mange der finder
projektet er proportionalt, og det kan ikke identificere nogen.

Betalt opsætning og support: skridt, De beder om forud for en kontrakt, og
opfyldelse af den (artikel 6, stk. 1, litra b), og opbevaring af fakturaer, fordi
loven kræver det (artikel 6, stk. 1, litra c).

## Deres rettigheder

Vi har ingen personoplysninger om Dem fra dette websted; intet gemmes ud over de
samlede tal og det, som databehandlerne ovenfor opbevarer i deres egne logfiler.
Så der er intet af Deres, vi kan eksportere eller slette.

Hvis De har skrevet til os eller har været kunde, kan De bede om at få at vide,
hvad vi har, få det rettet eller slettet, bede os begrænse brugen, modtage det i
et brugbart format eller gøre indsigelse mod vores brug af det. Sletning rækker
ikke til fakturaer, som vi er forpligtet til at gemme efter loven. Hvor vi støtter
os til Deres samtykke, kan De trække det tilbage når som helst. Skriv til
<privacy@drumandbytes.com>, så svarer vi inden for en måned.

Hvis De bruger værktøjet, ligger dataene på Deres computer under Deres kontrol. Slet
databasen, og de er væk.

## Hvem er ansvarlig

Delistd drives af Drumandbytes OÜ (registreringskode 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estland. Skriv til <privacy@drumandbytes.com> om alt på denne
side, herunder alle rettighederne ovenfor.

De kan også rejse noget offentligt som en
[GitHub-issue](https://github.com/drumandbytes/delistd/issues/new).

Hvis De mener, at vi har det forkert, kan De klage til den estiske
databeskyttelsesmyndighed (Andmekaitse Inspektsioon, <https://www.aki.ee>) eller,
hvis De er andre steder i EU eller EØS, til Deres nationale databeskyttelsesmyndighed; se [Tilsynsmyndigheder for privatliv](/da/authorities/).
