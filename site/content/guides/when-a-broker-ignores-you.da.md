---
title: "Når en mægler ignorerer dig"
description: "Når en datamægler ignorerer din anmodning: frister, beviser du bør gemme, og hvordan du klager til en tilsynsmyndighed, samt hvad du kan forvente."
---

De fleste mæglere efterkommer en anmodning, når den er landet: selve anmodningen og det ansvar, den skaber, gør arbejdet. Nogle gør ikke, og dette er eskalationsvejen.

## 1. Kend fristen

- GDPR (EU/EØS): en måned fra den dag, den dataansvarlige modtog anmodningen.
  Kan forlænges med op til to måneder mere, men kun hvis de har givet dig besked
  herom med begrundelse inden for den første måned.
- UK GDPR: det samme, en måned, kan forlænges med to.
- CCPA (Californien): 45 dage, kan forlænges én gang til i alt 90 med varsel.
- Andre amerikanske delstatslove: typisk 45 dage (nogle 30), ofte med én
  forlængelse.

En automatisk "vi har modtaget din e-mail" er ikke et svar. Fristen er
overskredet, når perioden udløber uden en reel besvarelse, uden bekræftelse på
sletning og uden en begrundet afvisning.

## 2. Gem beviserne

Kør `delistd export`. Det laver ét dokument pr. mægler: hvad der blev sendt og
hvornår, en kopi af anmodningen, hvert svar og dets dato, det nuværende trin i
forløbet og en udtrykkelig liste over de dataansvarlige, der er **forbi fristen
uden en reel besvarelse**. Fristen løber fra den første afsendelse efter mæglerens
seneste reelle svar; automatiske gensendelser starter den ikke forfra.
`--format html` kan udskrives pænt til PDF og vedhæftes en klage.

En klage står stærkere, hvis du kan vise:

- den oprindelige anmodning (dato, modtager, fuld tekst);
- bevis for, at den blev leveret (en mail uden returmail, eller et svar, der
  citerer den);
- eventuelle kvitteringer eller delvise svar med datoer;
- datoen, hvor fristen udløb;
- ved en afvisning: deres angivne begrundelse, så du kan sige, hvorfor den ikke
  holder.

`delistd export` samler alt dette bortset fra selve leveringskvitteringen fra din
mailudbyder; gem også den.

## 3. Vælg den rette tilsynsmyndighed

Efter GDPR artikel 77 kan du indgive en klage til databeskyttelsesmyndigheden i
det EU/EØS-land, hvor du bor, hvor du arbejder, eller hvor overtrædelsen fandt
sted, efter eget valg. [Siden om myndigheder](/da/authorities/) lister dem alle;
`delistd export` angiver også den for dit land.

- Grænseoverskridende mæglere: du indgiver stadig klagen til din *lokale*
  myndighed. For en virksomhed, der opererer i flere EU-lande, samarbejder den
  myndighed med mæglerens "ledende" tilsynsmyndighed efter one-stop-shop-mekanismen; du
  behøver ikke finde ud af, hvilken det er, eller klage i udlandet.
- Tyskland: ved en klage over en privat virksomhed skal du gå til tilsynsmyndigheden
  i din egen delstat (Land), ikke den føderale BfDI. BfDI's websted linker til
  listen over de 16 delstatsmyndigheder.
- Storbritannien: klag til ICO på
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Indgiv klagen

Alle myndigheder tager imod klager gratis, de fleste via en onlineformular. Medtag:

- dine identifikations- og kontaktoplysninger;
- mæglerens navn og (hvis kendt) adresse;
- hvad du bad om og hvornår, og at du støttede dig til artikel 17;
- hvad de gjorde eller ikke gjorde, med datoer;
- PDF'en fra `delistd export` og dine mailoptegnelser som bilag;
- hvad du ønsker: et påbud om, at de skal slette dine personoplysninger og bekræfte det.

Du behøver ingen advokat, og du behøver ikke have lidt en bestemt skade.

## 5. Hvad du kan forvente

- Myndigheden skal underrette dig om klagens forløb inden for tre måneder, og du kan
  indbringe den for domstolene (artikel 78), hvis den bliver tavs eller afviser
  sagen uden god grund.
- Udfaldene spænder fra et brev til mægleren (ofte nok i sig selv) over et
  bindende påbud om sletning til en bøde.
- De fleste myndigheder er langsomme; sager kan tage et til flere år. Men en åben
  klage er i sig selv et pres på virksomheden, og mange mæglere ordner den
  enkelte anmodning, så snart myndigheden tager kontakt.

## 6. Erstatning

GDPR artikel 82 giver ret til erstatning for materiel *eller* immateriel skade
(herunder ulempe og lidelse) forårsaget af en overtrædelse. Krav går gennem dit
lands almindelige civile domstole, ofte via en småsagsprocedure. Beløbene for én
ignoreret anmodning om sletning er beskedne, men muligheden findes.

## 7. noyb og kollektive veje

[noyb.eu](https://noyb.eu) udgiver færdige skabeloner til klager og tager
undertiden strategiske sager direkte. Nogle lande tillader også, at
forbruger- eller privatlivsorganisationer anlægger repræsentative sager efter
artikel 80.

## 8. USA

- Californien: anmeld en virksomhed, der ikke svarer, til California Privacy
  Protection Agency (CPPA) eller delstatens Attorney General.
- Andre delstater: klager går til delstatens Attorney General; der er generelt
  ingen privat søgsmålsret for manglende sletning.
- Californiens DELETE Act: indbyggere kan sende én anmodning om sletning til
  alle registrerede datamæglere via delstatens DROP-platform
  ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Mæglerne har skullet
  behandle anmodninger siden 1. august 2026 og har 45 dage til at slette efter
  matchning. Brug den først, og forfølg derefter de enkelte mæglere, der
  ignorerer dig.

---

*Intet af dette er juridisk rådgivning. Du er selv ansvarlig for det, du
indsender til en myndighed.*
