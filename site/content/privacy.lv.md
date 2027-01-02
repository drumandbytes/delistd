---
title: "Privātums"
description: "Ko vāc šī vietne (bez sīkdatnēm, apkopoti apmeklējumu skaitītāji), ko nevāc Delistd rīks jūsu datorā (nekas par jūsu lietošanu mums nenonāk) un ko Drumandbytes OÜ glabā, ja pieprasāt maksas iestatīšanas palīdzību."
---

*Šis ir tulkojums ērtības labad; noteicošā ir versija angļu valodā.*

Zem šī nosaukuma ir trīs dažādas lietas, un uz tām ir ļoti atšķirīgas atbildes: rīks un šī vietne, kas vāc gandrīz neko, un neobligātais maksas iestatīšanas pakalpojums, kas dažus jūsu datus tomēr glabā.

## Rīks

Delistd darbojas jūsu pašu datorā. Jūsu profils, brokeri, kuriem esat rakstījis, un
katra saņemtā atbilde paliek lokālā datubāzē šajā datorā. Dzēšanas
pieprasījumi no jūsu pasta konta dodas tieši pie brokera.

Mums netiek nosūtīts nekas. Nav konta, sinhronizācijas, telemetrijas un mūsu
servera ceļā. Mēs nevarētu pateikt, cik cilvēku lieto Delistd vai kuriem
brokeriem tie rakstījuši, jo mēs nekad to nesaņemam.

Tas izriet no tā, kā rīks ir uzbūvēts, un to var pārbaudīt pirmkodā.

### Kas atstāj jūsu datoru

Šie ir vienīgie savienojumi, ko izveido Delistd. Katrs ir redzams pirmkodā.

| Uz kurieni | Ko tas saņem | Kad |
| --- | --- | --- |
| Jūsu e-pasta pakalpojumu sniedzējs | Jūsu nosūtītie dzēšanas pieprasījumi (SMTP) un pieteikšanās atbilžu lasīšanai (IMAP). Ja ieslēdzat kopijas (pēc noklusējuma izslēgtas), katrs e-pasts tiek nosūtīts arī uz jūsu pašu adresi | Kad sūtāt vai meklējat atbildes |
| Datu brokeri | Pats pieprasījums: jūsu vārds un ievadītā informācija, pa e-pastu no jūsu pašu pastkastes. Atteikšanās veidlapas un apstiprinājuma saites tiek atvērtas brokera vietnē | Kad sūtāt, aizpildāt veidlapu vai apstiprināt saiti |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Publiskā brokeru saraksta lejupielāde. Nekādu jūsu datu; pieprasījumā norādīts tikai `delistd-update-brokers` | Tikai tad, kad palaižat `delistd update` vai nospiežat pogu Iestatījumos. Ja ieslēgsiet paziņojumu par jauniem sarakstiem (pēc noklusējuma izslēgts), Delistd vaicās arī reizi dienā. Vaicāt var arī ar Delistd savienots MI asistents. |
| Microsoft | Pieteikšanās Outlook.com, Hotmail un Live kontiem | Pieteikšanās brīdī un kad marķieris tiek atjaunots |
| Jūsu MI asistents | Ko atgriež rīki, ja palaižat `delistd mcp` un apstiprināt partiju | Tikai tik ilgi, kamēr darbojas `delistd mcp` |

Nekas cits netiek kontaktēts. Delistd nepārbauda jaunas versijas, neielādē fontus vai skriptus no citām vietnēm un nesūta avāriju pārskatus. [Drošības un privātuma modelis](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) norāda, kur katrs no šiem punktiem tiek nodrošināts kodā.

### Pierakstīšanās Outlook.com

Microsoft Outlook.com, Hotmail un Live kontiem pieņem tikai OAuth. Ja izmantojat šo pierakstīšanos, jūs apstiprināt Delistd Microsoft paša lapā, un jūsu dators sazinās tieši ar Microsoft. Pierakstīšanās (atjaunošanas marķieris) tiek glabāta jūsu datorā, šifrēta kā parole, un izmantota tikai jūsu pieprasījumu sūtīšanai un atbilžu lasīšanai. Drumandbytes reģistrēja lietotni “Delistd” pie Microsoft, bet nesaņem ne marķierus, ne pastu, ne sarakstu ar to, kas pierakstījies. Microsoft kā jūsu konta nodrošinātājs apstrādā pierakstīšanos saskaņā ar saviem privātuma noteikumiem. Microsoft savā apstiprināšanas lapā rāda lietotni kā verificēta izdevēja (Drumandbytes OÜ) lietotni. Delistd varat atsaukt jebkurā laikā sava Microsoft konta lietotņu atļaujās.

## Šī vietne

Vietne ir statiskas lapas, ko apkalpo Cloudflare Pages. Cloudflare atrodas tai
priekšā un glabā divu veidu apkopotus skaitītājus:

- Lapu skatījumi (Cloudflare Web Analytics): kuras lapas tiek apmeklētas,
  aptuveni cik reižu, un atsauču avoti.
- Atsauču avoti: kura vietne vai saite sūtīja apmeklējumu: norādošās vietnes
  nosaukums (vai īsa birka, ko mēs pievienojam savām saitēm) un lapas ceļš, bez
  vaicājuma virknes. Glabā trīs mēnešus.

Neviens no tiem neizmanto sīkdatnes, vietnēm kopīgu identifikatoru un neglabā jūsu
IP adresi. Mums nav iespējas jūs tajos izšķirt, tāpēc arī nav sīkdatņu
joslas, uz kuras jāklikšķina.

Šīs lapas apkalpošanā ir iesaistīts viens apstrādātājs:

| Kas | Ko redz | Kāpēc |
| --- | --- | --- |
| Cloudflare | Jūsu IP adresi un pieprasījuma galvenes, kā jebkurš tīmekļa serveris | Vietnes apkalpošana, apkopoti apmeklētāju skaitītāji |

## Maksas iestatīšana un atbalsts

Rīks un šī vietne nekad neredz jūsu piekļuves datus vai brokeru atbildes. Ja pieprasāt piedāvājumu [Drumandbytes OÜ](/lv/support/) vai maksājat par iestatīšanas palīdzību, tās ir atsevišķas attiecības, un Drumandbytes OÜ (Igaunija, dati zemāk) ir pārzinis tam, ko tās ietver.

Ko mēs no jums vācam: jūsu vārdu un e-pasta adresi, ko pastāstāt par savu iestatījumu (operētājsistēma, valsts, pasta pakalpojumu sniedzējs), izvēlēto laiku un norēķinu datus rēķinā. Jums tie jānorāda, lai mēs varētu sniegt piedāvājumu un veikt darbu.

| Ko | Kāpēc | Cik ilgi |
| --- | --- | --- |
| Vārds, e-pasta adrese un tas, ko mums rakstījāt | Lai atbildētu jums, sniegtu piedāvājumu un veiktu darbu | Kamēr pieprasījums vai darbs ir atvērts; ja neesat kļuvis par klientu, tad izdzēsts |
| Sarakste ar klientiem | Lai jūs atbalstītu un risinātu jebkādas prasības | Līdz trim gadiem pēc darba, pēc tam izdzēsta |
| Norēķinu dati rēķinā | Lai jums izrakstītu rēķinu un pildītu mūsu grāmatvedības pienākumus | Septiņus gadus, kā to prasa Igaunijas Grāmatvedības likums |

Tiešraides iestatīšanas sesijas netiek ierakstītas. Sesijas laikā mēs varam redzēt jūsu ekrānu, kurā var būt redzams jūsu profils vai brokeru atbildes, taču neko no tā neglabājam. Pastkastes paroli jūs ievadāt savā datorā; mēs to nekad nesaņemam, nepierakstām un pēc tam neglabājam nekādu piekļuvi jūsu ierīcei.

Kas vēl to apstrādā: mēs izmantojam dažus pakalpojumu sniedzējus, lai to nodrošinātu, un tie darbojas pēc mūsu norādījumiem:

| Kas | Ko apstrādā | Kāpēc |
| --- | --- | --- |
| Stripe | Jūsu maksājuma dati un rēķins | Maksājuma pieņemšana, kvītis un nodokļi, ja tādi ir |
| Mūsu e-pasta pakalpojumu sniedzējs | Jūsu ziņojumi mums un no mums | Atbildēšana jums |

Daži no šiem pakalpojumu sniedzējiem datus var apstrādāt ārpus EEZ. Ja tā notiek, tie paļaujas uz likuma atzītiem aizsardzības pasākumiem, piemēram, lēmumu par aizsardzības līmeņa pietiekamību vai standarta līguma klauzulām. Mēs nepārdodam jūsu datus un neizmantojam tos mārketingam, un mēs nepieņemam par jums automatizētus lēmumus.

[Maksas iestatīšanas noteikumi](/support/terms/) aptver pārējo.

## Tiesiskais pamats

Apkopota analītika bez sīkdatnēm publiskā vietnē: leģitīmās intereses,
VDAR 6. panta 1. punkta f) apakšpunkts. Aptuveni zināt, cik cilvēku atrod projektu,
ir samērīgi, un tas nevienu nevar identificēt.

Maksas iestatīšana un atbalsts: darbības, ko lūdzat pirms līguma noslēgšanas, un
tā izpilde (6. panta 1. punkta b) apakšpunkts), kā arī rēķinu glabāšana, jo to
prasa likums (6. panta 1. punkta c) apakšpunkts).

## Jūsu tiesības

Mēs no šīs vietnes neglabājam nekādus personas datus par jums; nekas netiek
glabāts, izņemot apkopotos skaitītājus un to, ko iepriekš minētie apstrādātāji
glabā savos žurnālos. Tātad mums nav nekā jūsu, ko eksportēt vai dzēst.

Ja esat mums rakstījis vai bijis klients, varat pieprasīt, lai pastāstītu, ko
glabājam, labot vai dzēst to, ierobežot tā izmantošanu, saņemt to izmantojamā
formātā vai iebilst pret tā izmantošanu. Dzēšana neattiecas uz rēķiniem, kas
mums jāglabā saskaņā ar likumu. Ja paļaujamies uz jūsu piekrišanu, varat to
atsaukt jebkurā laikā. Rakstiet uz <privacy@drumandbytes.com>, un mēs atbildēsim
mēneša laikā.

Ja lietojat rīku, dati ir jūsu datorā, jūsu kontrolē. Izdzēsiet datubāzi, un to
vairs nav.

## Kas ir atbildīgs

Delistd vada Drumandbytes OÜ (reģistrācijas kods 17599202), Uus-Sadama tn 21-207,
10120 Tallina, Igaunija. Rakstiet uz <privacy@drumandbytes.com> par visu šajā
lapā, tostarp par jebkurām iepriekš minētajām tiesībām.

Par jebko varat arī ziņot publiski, izveidojot
[GitHub pieteikumu](https://github.com/drumandbytes/delistd/issues/new).

Ja uzskatāt, ka esam rīkojušies nepareizi, varat sūdzēties Igaunijas Datu
aizsardzības inspekcijai (Andmekaitse Inspektsioon, <https://www.aki.ee>) vai, ja
atrodaties citur ES vai EEZ, savas valsts datu aizsardzības iestādei; skatiet [Privātuma uzraudzības iestādes](/lv/authorities/).
