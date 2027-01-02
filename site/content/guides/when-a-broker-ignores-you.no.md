---
title: "Når en megler ignorerer Dem"
description: "Når en datamegler ignorerer forespørselen Deres: frister, bevis De bør ta vare på, og hvordan De klager til en tilsynsmyndighet, med hva De kan vente."
---

De fleste meglere etterkommer forespørselen når den først er mottatt: selve forespørselen, og ansvaret den medfører, gjør jobben. Noen gjør det ikke, og da er dette veien videre.

## 1. Kjenn fristen

- GDPR (EU/EØS): én måned fra dagen den behandlingsansvarlige mottok
  forespørselen. Kan forlenges med inntil to måneder til, bare hvis de har sagt
  fra om det, med begrunnelse, i løpet av den første måneden.
- UK GDPR: det samme, én måned, med mulighet for to måneders forlengelse.
- CCPA (California): 45 dager, kan forlenges én gang, til i alt 90 dager, med
  varsel.
- Andre amerikanske delstatslover: vanligvis 45 dager (noen 30), ofte med én
  forlengelse.

En automatisk «vi har mottatt e-posten Deres» er ikke et svar. Fristen er oversittet
når perioden går ut uten et reelt svar, uten bekreftelse på sletting og uten et
begrunnet avslag.

## 2. Ta vare på bevisene

Kjør `delistd export`. Det lager ett enkelt dokument per megler: hva som ble sendt
og når, en kopi av forespørselen, hvert svar og datoen for det, nåværende trinn i
løpet, og en uttrykkelig liste over de behandlingsansvarlige som er **forbi fristen
uten reelt svar**. Fristen løper fra den første sendingen etter meglerens siste reelle svar; automatiske nye sendinger starter den ikke på nytt. `--format html` skrives ut pent til PDF som vedlegg til en
klage.

En klage står sterkere hvis De kan vise:

- den opprinnelige forespørselen (dato, mottaker, full tekst);
- bevis for at den ble levert (ingen returmelding, eller et svar som siterer den);
- eventuelle kvitteringer eller delvise svar, med datoer;
- datoen fristen gikk ut;
- for et avslag: den oppgitte grunnen, slik at De kan si hvorfor den ikke holder.

`delistd export` setter sammen alt dette bortsett fra selve leveringskvitteringen
fra e-postleverandøren Deres; ta vare på den også.

## 3. Velg riktig tilsynsmyndighet

Etter artikkel 77 i GDPR kan De sende en klage til personvernmyndigheten i
EU/EØS-landet der De bor, der De arbeider, eller der overtredelsen skjedde, De
velger. [Siden over myndigheter](/no/authorities/) viser dem alle; `delistd export`
nevner også den som gjelder for landet Deres.

- Meglere på tvers av landegrenser: De klager likevel til Deres *lokale* myndighet.
  For et selskap som opererer i flere EU-land samarbeider denne myndigheten med
  meglerens «ledende» myndighet etter ordningen med ett kontaktpunkt; De trenger
  ikke finne ut hvilken det er eller klage i utlandet.
- Tyskland: for en klage mot et privat selskap går De til tilsynsmyndigheten i Deres
  egen delstat (Land), ikke til den føderale BfDI. BfDIs nettsted lenker til
  listen over de 16 delstatsmyndighetene.
- Storbritannia: klag til ICO på
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Send inn klagen

Alle myndigheter tar imot klager gratis, de fleste gjennom et nettskjema. Ta med:

- identifikasjons- og kontaktopplysningene Deres;
- meglerens navn og (hvis kjent) adresse;
- hva De ba om og når, og at De støttet Dem på artikkel 17;
- hva de gjorde eller ikke gjorde, med datoer;
- PDF-en fra `delistd export` og e-postloggene Deres som vedlegg;
- hva De vil ha: et pålegg om at de sletter dataene Deres og bekrefter det.

De trenger ikke advokat, og De trenger ikke ha lidd noen bestemt skade.

## 5. Hva De kan vente

- Myndigheten må underrette Dem om fremdriften innen tre måneder, og De kan
  bringe saken inn for domstolene (artikkel 78) hvis den ikke svarer eller avviser saken uten god grunn.
- Utfallet spenner fra et brev til megleren (ofte nok i seg selv), via et
  bindende pålegg om sletting, til et gebyr.
- De fleste myndigheter er trege; saker kan ta fra ett til flere år. Men en åpen
  klage er i seg selv et press på selskapet, og mange meglere ordner den enkelte
  forespørselen så snart myndigheten tar kontakt.

## 6. Erstatning

Artikkel 82 i GDPR gir rett til erstatning for materiell *eller* ikke-materiell
skade (også ubehag) forårsaket av en overtredelse. Krav går gjennom de vanlige
sivile domstolene i landet Deres, ofte via en forenklet prosedyre for småkrav.
Beløpene som tilkjennes for én enkelt ignorert forespørsel om sletting er
beskjedne, men muligheten finnes.

## 7. noyb og kollektive veier

[noyb.eu](https://noyb.eu) publiserer ferdige klagemaler, og tar noen ganger opp
prinsipielle saker direkte. Noen land lar også forbruker- eller
personvernorganisasjoner opptre på vegne av registrerte etter artikkel 80.

## 8. USA

- California: meld fra til California Privacy Protection
  Agency (CPPA) eller delstatens justisminister (Attorney General) om et foretak
  som ikke svarer.
- Andre delstater: klager går til delstatens Attorney General; det finnes
  vanligvis ingen privat søksmålsrett ved manglende sletting.
- Californias DELETE Act: innbyggere kan sende én enkelt slettingsforespørsel til
  alle registrerte datameglere gjennom delstatens DROP-plattform
  ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Meglerne har måttet
  behandle forespørsler siden 1. august 2026 og har 45 dager på seg til å slette
  etter treff. Bruk den først, og følg deretter opp enkeltmeglere som ignorerer
  Dem.

---

*Ingenting av dette er juridisk rådgivning. De er selv ansvarlig for det De sender
til en myndighet.*
