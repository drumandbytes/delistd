---
title: "Kad brokeris jūs ignorē"
description: "Kad datu brokeris ignorē jūsu pieprasījumu: termiņi, kādi pierādījumi jāglabā un kā iesniegt sūdzību uzraudzības iestādei, kā arī ko sagaidīt."
---

Lielākā daļa brokeru izpilda pieprasījumu, tiklīdz tas ir saņemts: darbu padara pats pieprasījums un atbildība, ko tas rada. Daži neizpilda, un šis ir eskalācijas ceļš.

## 1. Uzziniet termiņu

- VDAR (ES/EEZ): viens mēnesis no dienas, kad pārzinis saņēmis pieprasījumu.
  Var pagarināt par vēl diviem mēnešiem tikai tad, ja viņi to paziņojuši
  jums ar pamatojumu pirmā mēneša laikā.
- UK GDPR (Apvienotā Karaliste): tas pats, viens mēnesis, pagarināms par diviem.
- CCPA (Kalifornija): 45 dienas, ar paziņojumu vienreiz pagarināmas līdz
  kopumā 90.
- Citu ASV štatu likumi: parasti 45 dienas (dažos 30), bieži ar vienu pagarinājumu.

Automātisks “mēs saņēmām jūsu e-pastu” nav atbilde. Termiņš ir nokavēts, kad
periods beidzies bez atbildes pēc būtības, bez dzēšanas apstiprinājuma un bez
pamatota atteikuma.

## 2. Glabājiet pierādījumus

Palaidiet `delistd export`. Tas izveido vienu dokumentu par katru brokeri: kas
un kad nosūtīts, pieprasījuma kopiju, katru atbildi un tās datumu, pašreizējo
procesa posmu un skaidru to pārziņu sarakstu, kuri ir **nokavējuši termiņu un
nav snieguši atbildi pēc būtības**. Termiņš tiek skaitīts no pirmās nosūtīšanas pēc brokera pēdējās atbildes pēc būtības; automātiska atkārtota nosūtīšana to nesāk no jauna. `--format html` izdrukājas tīri kā PDF, ko
pievienot sūdzībai.

Sūdzība ir pārliecinošāka, ja varat uzrādīt:

- sākotnējo pieprasījumu (datums, saņēmējs, pilns teksts);
- pierādījumu, ka tas ir piegādāts (nav atlēkušā ziņojuma vai ir atbilde, kas
  to citē);
- jebkuru apstiprinājumu vai daļēju atbildi ar datumiem;
- datumu, kad termiņš beidzās;
- atteikuma gadījumā: viņu norādīto iemeslu, lai varat pamatot, kāpēc tas
  neiztur kritiku.

`delistd export` apkopo visu šo, izņemot neapstrādāto piegādes kvīti no jūsu
pasta pakalpojumu sniedzēja; glabājiet arī to.

## 3. Izvēlieties pareizo uzraudzības iestādi

Saskaņā ar VDAR 77. pantu varat iesniegt sūdzību tās ES/EEZ valsts datu
aizsardzības iestādei, kurā dzīvojat, kurā strādājat vai kurā noticis pārkāpums,
pēc jūsu izvēles. [Iestāžu lapā](/lv/authorities/) ir uzskaitītas visas;
`delistd export` arī norāda jūsu valsts iestādi.

- Pārrobežu brokeri: jūs tik un tā vēršaties pie savas *vietējās* iestādes.
  Uzņēmumam, kas darbojas vairākās ES valstīs, šī iestāde sadarbojas ar
  brokera vadošo uzraudzības iestādi saskaņā ar vienas pieturas aģentūras mehānismu; jums
  nav jāizdomā, kura tā ir, un nav jāvēršas ārvalstīs.
- Vācija: sūdzībai pret privātu uzņēmumu vērsieties savas federālās zemes
  (Land) uzraudzības iestādē, nevis federālajā BfDI. BfDI vietnē ir saite uz
  16 zemju iestāžu sarakstu.
- Apvienotā Karaliste: sūdzieties ICO vietnē
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Iesniedziet sūdzību

Katra iestāde pieņem sūdzības bez maksas, lielākā daļa ar tiešsaistes veidlapu.
Norādiet:

- savu identifikāciju un kontaktinformāciju;
- brokera nosaukumu un (ja zināma) adresi;
- ko jūs lūdzāt un kad, un ka atsaucāties uz 17. pantu;
- ko viņi darīja vai nedarīja, ar datumiem;
- `delistd export` PDF un savus pasta ierakstus kā pielikumus;
- ko vēlaties: rīkojumu izdzēst jūsu datus un to apstiprināt.

Jums nav vajadzīgs jurists, un nav jāpierāda konkrēts kaitējums.

## 5. Ko sagaidīt

- Ja iestāde trīs mēnešu laikā neizskata sūdzību vai neinformē jūs par tās
  izskatīšanas virzību vai rezultātiem, jums ir tiesības uz efektīvu
  tiesību aizsardzību tiesā (78. pants).
- Iznākumi svārstās no vēstules brokerim (bieži vien pietiek ar to vien), līdz
  saistošam dzēšanas rīkojumam un naudas sodam.
- Lielākā daļa iestāžu ir lēnas; lietas var ilgt no viena gada līdz vairākiem.
  Taču atvērta sūdzība pati par sevi ir spiediens uz uzņēmumu, un daudzi brokeri
  individuālo pieprasījumu nokārto, tiklīdz iestāde sazinās.

## 6. Kompensācija

VDAR 82. pants dod tiesības uz kompensāciju par materiālu *vai* nemateriālu
kaitējumu (tostarp emocionālām ciešanām), ko radījis pārkāpums. Prasības tiek
izskatītas jūsu valsts parastajās civiltiesās, bieži vien ar vienkāršotu
procedūru maznozīmīgām prasībām. Par vienu ignorētu dzēšanas pieprasījumu
piešķirtās summas ir pieticīgas, taču šāda iespēja pastāv.

## 7. noyb un kolektīvie ceļi

[noyb.eu](https://noyb.eu) publicē gatavas sūdzību veidnes un dažkārt tieši
ņem stratēģiskas lietas. Dažās valstīs arī bezpeļņas struktūras, organizācijas vai apvienības
(piemēram, patērētāju vai privātuma aizsardzības) drīkst jūsu vārdā iesniegt
sūdzību vai celt prasību saskaņā ar 80. pantu.

## 8. Amerikas Savienotās Valstis

- Kalifornija: par nereaģējošu uzņēmumu ziņojiet Kalifornijas Privātuma
  aizsardzības aģentūrai (CPPA) vai štata ģenerālprokuroram.
- Citi štati: sūdzības tiek iesniegtas štata ģenerālprokurora birojam; par
  dzēšanas neizpildi parasti nav privātas prasības tiesību.
- Kalifornijas DELETE likums: iedzīvotāji var nosūtīt vienu dzēšanas
  pieprasījumu visiem reģistrētajiem datu brokeriem ar štata DROP platformu
  ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Brokeriem
  pieprasījumi bija jāapstrādā kopš 2026. gada 1. augusta, un pēc atbilstības
  konstatēšanas dzēšanai ir 45 dienas. Izmantojiet to vispirms, pēc tam
  mudiniet atsevišķus brokerus, kas jūs ignorē.

---

*Nekas no šī nav juridisks padoms. Jūs esat atbildīgs par to, ko iesniedzat
jebkurai iestādei.*
