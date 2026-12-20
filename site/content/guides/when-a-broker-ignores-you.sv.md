---
title: "När en mäklare ignorerar dig"
description: "När en datamäklare ignorerar din begäran: tidsfrister, vilket underlag du ska spara och hur du klagar hos en tillsynsmyndighet, med vad du kan vänta dig."
---

De flesta mäklare följer begäran när den väl landat: själva begäran, och det ansvar den medför, gör jobbet. Vissa gör det inte, och här är eskaleringsvägen.

## 1. Känn till tidsfristen

- GDPR (EU/EES): en månad från den dag den personuppgiftsansvarige tog emot
  begäran. Kan förlängas med upp till två månader till, bara om de meddelade dig
  det, med skäl, inom den första månaden.
- UK GDPR: detsamma, en månad, kan förlängas med två.
- CCPA (Kalifornien): 45 dagar, kan förlängas en gång till totalt 90 med
  underrättelse.
- Andra amerikanska delstatslagar: vanligtvis 45 dagar (vissa 30), ofta med en
  förlängning.

En automatisk "vi har fått ditt mejl" är inget svar. Tidsfristen är överskriden
när perioden löper ut utan ett svar i sak, utan bekräftelse på radering och
utan ett motiverat avslag.

## 2. Spara underlaget

Kör `delistd export`. Det skapar ett enda dokument per mäklare: vad som skickades
och när, en kopia av begäran, varje svar och dess datum, aktuellt steg i
processen och en uttrycklig lista över de personuppgiftsansvariga som är **förbi
tidsfristen utan svar i sak**. Tidsfristen löper från det första utskicket efter
mäklarens senaste svar i sak; automatiska omutskick startar inte om den.
`--format html` skrivs ut rent till PDF för att bifogas ett klagomål.

Ett klagomål blir starkare om du kan visa:

- den ursprungliga begäran (datum, mottagare, hela texten);
- bevis för att den levererats (att mejlet inte studsade, eller ett svar som citerar den);
- eventuella bekräftelser eller delsvar, med datum;
- datumet då tidsfristen löpte ut;
- vid ett avslag: deras angivna skäl, så att du kan förklara varför det inte håller.

`delistd export` sammanställer allt detta utom det råa leveranskvittot från din
e-postleverantör; spara det också.

## 3. Välj rätt tillsynsmyndighet

Enligt artikel 77 i GDPR kan du lämna in ett klagomål till dataskyddsmyndigheten
i det EU/EES-land där du bor, där du arbetar eller där överträdelsen skedde, du
väljer. [Sidan om myndigheter](/sv/authorities/) listar alla; `delistd export`
anger också den som gäller för ditt land.

- Gränsöverskridande mäklare: du klagar ändå hos din *lokala* myndighet. För ett
  företag som verkar i flera EU-länder samordnar den myndigheten med mäklarens
  "ansvariga" myndighet enligt mekanismen för en enda kontaktpunkt; du behöver
  inte lista ut vilken det är eller klaga utomlands.
- Tyskland: för ett klagomål mot ett privat företag, vänd dig till
  tillsynsmyndigheten i din egen delstat (Land), inte den federala BfDI.
  BfDI:s webbplats länkar till listan över de 16 delstatsmyndigheterna.
- Storbritannien: klaga hos ICO på
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Lämna in klagomålet

Varje myndighet tar emot klagomål gratis, de flesta via ett webbformulär. Ta med:

- uppgifter som identifierar dig och dina kontaktuppgifter;
- mäklarens namn och (om känd) adress;
- vad du begärde och när, och att du åberopade artikel 17;
- vad de gjorde eller inte gjorde, med datum;
- `delistd export`-PDF:en och dina e-postloggar som bilagor;
- vad du vill ha: ett föreläggande om att de raderar dina uppgifter och bekräftar det.

Du behöver ingen advokat, och du behöver inte ha lidit någon specifik skada.

## 5. Vad du kan vänta dig

- Myndigheten måste informera dig om hur ärendet går inom tre månader, och du kan
  vända dig till domstol (artikel 78) om den förblir tyst eller avvisar ärendet
  utan goda skäl.
- Utfallen sträcker sig från ett brev till mäklaren (ofta nog i sig), till ett
  bindande föreläggande om radering, till en sanktionsavgift.
- De flesta myndigheter är långsamma; ärenden kan ta från ett till flera år. Men
  ett öppet klagomål är i sig ett tryck på företaget, och många mäklare löser den
  enskilda begäran så fort myndigheten tar kontakt.

## 6. Skadestånd

Artikel 82 i GDPR ger rätt till ersättning för materiell *eller* immateriell
skada (inklusive obehag) som orsakats av en överträdelse. Anspråk drivs genom de
vanliga civildomstolarna i ditt land, ofta via ett förenklat förfarande för
mindre tvister. Beloppen som döms ut för en enskild ignorerad raderingsbegäran är
måttliga, men möjligheten finns.

## 7. noyb och kollektiva vägar

[noyb.eu](https://noyb.eu) publicerar färdiga klagomålsmallar och tar ibland
strategiska fall direkt. I vissa länder kan även konsument- eller
integritetsorganisationer föra talan för registrerades räkning enligt artikel 80.

## 8. USA

- Kalifornien: anmäl ett företag som inte svarar till California Privacy
  Protection Agency (CPPA) eller delstatens Attorney General.
- Andra delstater: klagomål går till delstatens Attorney General; det finns
  i allmänhet ingen privat talerätt när en radering uteblir.
- Kaliforniens DELETE Act: invånare kan skicka en enda raderingsbegäran till
  varje registrerad datamäklare via delstatens DROP-plattform
  ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Mäklare har sedan
  1 augusti 2026 varit skyldiga att behandla begäranden och har 90 dagar på sig
  att radera efter matchning. Använd den först, och jaga sedan enskilda mäklare
  som ignorerar dig.

---

*Inget av detta är juridisk rådgivning. Du ansvarar för det du skickar in till
någon myndighet.*
