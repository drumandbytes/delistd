---
title: "Sikkerheds- og privatlivsmodel"
description: "Hvad Delistd gemmer, hvad der forlader Deres computer, hvordan mailadgangskoder beskyttes, og de kontroller der gælder for svar fra mæglere, links og listeopdateringer."
---

*Dette er en oversættelse af hensyn til læsbarheden; den engelske version er den gældende.*

Delistd kører på Deres egen computer. Denne side beskriver, hvad det gemmer, hvad det sender, og hvordan det behandler input, det ikke kan stole på. De beskrevne kontroller findes i koden.

## Hvad der forlader Deres computer

- Sletningsanmodningerne sendes fra Deres mailkonto til mæglerne. Delistd læser svar med et login til Deres egen postkasse. Hvis De slår kopier til (slået fra som standard), sendes hver e-mail også til Deres egen adresse.
- Opt-out-formularer og bekræftelseslinks åbnes på mæglerens eget websted.
- GitHub modtager en anmodning om den offentlige mæglerliste, når De beder om en opdatering. Ingen af Deres oplysninger sendes. Hvis beskeden om nye lister slås til (den er slået fra som standard), spørger Delistd også én gang om dagen. En AI-assistent, der er forbundet med Delistd, kan også spørge.
- Outlook.com-konti logger ind direkte hos Microsoft.
- Intet sendes til Delistd-projektet. Der er ingen konto, synkronisering eller telemetri.

## Hvad der gemmes

Deres profil, Deres indstillinger og Deres historik er filer under `~/.delistd`. Konfigurationsfilen kan kun læses af Dem. Mailadgangskoder krypteres med en nøgle, der er knyttet til Deres maskine og Deres bruger, så en kopieret fil ikke virker andre steder. De kan tilføje en adgangssætning; derefter kan adgangskoderne ikke dekrypteres uden den, og der er ingen gendannelse, hvis De glemmer den. Deres markeringer på tjeklisten til sletning af konti gemmes i historikdatabasen og aldrig i konfigurationsfilen.

## Webgrænsefladen

Den lytter kun på localhost og har intet login. Den afviser anmodninger til andre værtsnavne og anmodninger, der er startet af andre websteder. Kører De den i en container, så udgiv kun porten på `127.0.0.1`.

## Svar er ikke til at stole på

- Et svar, der lyder som „færdig“ eller „vi har ingen data om Dem“, ændrer kun en anmodnings status, hvis den modtagende mailserver stod inde for afsenderen (et bestået DMARC- eller DKIM-resultat), eller svaret citerer den besked, De sendte. Ellers gemmes det, så De kan læse det, og markeres til gennemsyn.
- En returmail uden et sådant bevis bruges aldrig til automatisk at fjerne en mæglers adresse.
- Med flere profiler på én postkasse arkiveres et svar under den profil, hvis besked det citerer.
- Bekræftelseslinks åbnes kun, hvis de bruger `https`, peger på den afsendende mæglers eget domæne og bliver der ved hver omdirigering. Formularer udfyldes kun på mæglerens egne `https`-sider.

## Mæglerlisten

Opdateringer er signerede. Delistd afviser lister, der ikke er signeret med dets nøgle, og denne kontrol kan ikke slås fra. Listen afgør, hvor Deres data mailes hen. En opdatering valideres, før den erstatter noget, og Delistd afviser en opdatering, hvor mere end 20 % af de eksisterende mæglere har ændret mailadresse, opt-out-link eller websted (eller er tilføjet eller fjernet), medmindre De angiver `--force`. Efter en opgradering af Delistd har listen, der er indbygget i den nye version, forrang over en ældre download, indtil De opdaterer igen.

## Afsendelsesgrænser

Den daglige grænse (450 som standard) tælles for hele postkassen: profiler, der sender fra samme konto, deler den, og det gør mails om sletning af konti også. Delistd stopper efter tre mislykkede godkendelser i træk.

Alle detaljer findes i [sikkerhedsdokumentationen](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). For at rapportere et problem kan De oprette et [GitHub-issue](https://github.com/drumandbytes/delistd/issues) eller skrive til {{< param supportEmail >}}.

## Rapportér en sårbarhed

Opret ikke et offentligt issue for en sikkerhedssårbarhed. Brug [privat rapportering af sårbarheder](https://github.com/drumandbytes/delistd/security/advisories/new) på GitHub, eller skriv til contact@drumandbytes.com. De får en bekræftelse inden for 5 hverdage og en første vurdering inden for 10. Rettelser krediteres i udgivelsesnoterne. Den fulde politik findes i [Drumandbytes' sikkerhedspolitik](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Medsend aldrig en adgangskode eller et token.
