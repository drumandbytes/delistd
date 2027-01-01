---
title: "Jautājumi un atbildes"
description: "Skaidras atbildes par Delistd: ko tas dara, kas no jums nepieciešams, kur nonāk jūsu dati, ko sagaidīt no brokeriem un kas jāsagatavo maksas iestatīšanas sesijai."
---

## Pamati

### Ko dara Delistd?

Tas no jūsu pašu e-pasta konta nosūta datu dzēšanas pieprasījumus brokeriem savā sarakstā, formulētus atbilstoši jūsu dzīvesvietai (VDAR 17. pants ES, Apvienotajai Karalistei un EEZ; CCPA Kalifornijai). Tas nolasa atbildes, sakārto tās un norāda, kurām no tām nepieciešama jūsu rīcība. Tas glabā ierakstu par to, kas un kad nosūtīts.

### Vai tas tiešām ir bezmaksas?

Jā. Rīks, brokeru saraksts un dokumentācija ir licencēti ar MIT licenci. [Maksas palīdzība iestatīšanā](/lv/support/) ir paredzēta tiem, kas to nevēlas darīt vieni, un neviena rīka funkcija netiek paturēta tikai klientiem.

### Kur nonāk mani dati?

Jūsu dati paliek jūsu datorā, līdz jūs tos nosūtāt brokerim. Pieprasījumi no jūsu pasta konta nonāk pie brokeriem. Delistd projektam netiek nosūtīts nekas: nav konta, sinhronizācijas un telemetrijas. [Privātuma lapā](/lv/privacy/) ir sīkāka informācija.

### Vai man jābūt tehniski zinošam?

Nē. [Soli pa solim sniegtā pamācība](/docs/) ir rakstīta cilvēkiem, kuri nekad nav lietojuši komandrindu, un aizņem apmēram 15 minūtes. Ja vēlaties, lai kāds ir līdzās, skatiet [maksas iestatīšanu](/lv/support/).

## Kas nepieciešams

### Kas man vajadzīgs?

Dators ar macOS, Windows vai Linux (tā nav tālruņa lietotne), e-pasta adrese, no kuras sūtīt, kā arī jūsu vārds un, ja iespējams, pasta adrese, jo brokeri pēc tiem atrod jūsu ierakstus.

### Kāpēc lietotnes parole, nevis mana parastā parole?

Lietotnes parole ir atsevišķa 16 rakstzīmju parole, ko jūsu pakalpojumu sniedzējs izveido vienai lietotnei. Ar to var tikai sūtīt un lasīt pastu, un jūs varat to dzēst jebkurā laikā. Jūsu īstā parole Delistd nekad netiek nodota. Tā darbojas Gmail, iCloud un Fastmail; Outlook.com, Hotmail un Live izmanto Microsoft pierakstīšanos; Proton Mail nepieciešama tā Bridge lietotne.

### Vai man izmantot savu galveno e-pasta adresi?

Varat, taču atsevišķa adrese dzēšanas pieprasījumiem neļauj atbildēm un jebkādam jaunam surogātpastam nonākt galvenajā iesūtnē. Mēs iesakām izveidot atsevišķu adresi, un, ja vēlaties, to izveidojam kopā ar jums iestatīšanas sesijā.

### Es nevēlos dot nekādam rīkam piekļuvi savam e-pastam.

Tad izmantojiet opciju “nosūtīt pašam”. Delistd sagatavo katru e-pastu, un jūs to nosūtāt no savas pasta lietotnes, pēc tam atzīmējat kā nosūtītu. Tas ir lēnāk, tāpēc daudzi cilvēki dažus nosūta paši, bet pārējos uztic Delistd.

## Ko sagaidīt

### Vai brokeri izdzēsīs visu?

Ne visi, un neviens nevar apsolīt, ka izdzēsīs. Daži rīkojas ātri, daži pieprasa veidlapu vai personu apliecinošu dokumentu, daži nekad neatbild. Delistd reģistrē, ko katrs atbildēja, un nosūta pieprasījumus atkārtoti pēc grafika, jo brokeri cilvēkus ieraksta atkal. Ja brokeris ignorē termiņu, eksporta pārskats ir jūsu pierādījums sūdzībai jūsu datu aizsardzības iestādei. Skatiet [kad brokeris jūs ignorē](/lv/guides/when-a-broker-ignores-you/).

### Cik ilgi tas aizņem?

Saskaņā ar VDAR brokerim jāatbild mēneša laikā, un sarežģītos gadījumos šo termiņu var pagarināt. Kalifornijas likums paredz 45 dienas. Atbildes ienāk vairāku nedēļu garumā, tāpēc rēķinieties ar atkārtotu sūtīšanu.

### Vai Delistd atrod, kur atrodas mani dati?

Nē. Tas sūta pieprasījumus tiem saraksta brokeriem, kas atbilst jūsu valstij un iestatījumiem. Tas nemeklē jūsu datus tīmeklī un nezina, kuriem brokeriem tie ir. Tāpēc daudzi atbildēs, ka viņiem nekā nav, un katrs no tiem būs redzējis jūsu vēstulē minētos datus. Pirms pirmās sūtīšanas tas parāda, cik uzņēmumu tas ir, un ļauj sašaurināt izvēli. Tas nevar pārbaudīt, vai brokeris tiešām kaut ko izdzēsa, tikai pierakstīt viņa atbildi.

## Saraksts un vēstules

### Cik brokeru ir sarakstā?

Vairāk nekā 1400. Ja izvēlēts viss saraksts, Delistd nosūta e-pastu vairāk nekā 750 no tiem un vēl vairāk nekā 200 norāda saiti uz atteikšanās veidlapu, ko aizpildāt paši. Lielākā daļa pārējo apstrādā tikai citu valstu datus vai pazīst cilvēkus tikai pēc sīkdatnes vai ierīces ID, tāpēc pieprasījums ar vārdu neko neatrod. Mazāks, ar roku pārbaudīts saraksts ar vairāk nekā 300 brokeriem ir pieejams ar `send --list verified`. [Brokeru katalogā](/lv/brokers/) ir redzami visi.

### Kura vēstule tiek sūtīta?

Jūsu valstij atbilstošā: VDAR vēstule ES, EEZ un Apvienotajai Karalistei, citur jūsu izvēlētā veidne. Kalifornijai un Kolorādo ir savas vēstules (CCPA un Colorado Privacy Act), un katra no 20 valstīm ar vietējo datu aizsardzības likumu (no Brazīlijas, Meksikas un Argentīnas līdz Japānai, Turcijai, Saūda Arābijai un Singapūrai) saņem vēstuli pēc sava likuma. Skatiet [vēstules un iestādes](/templates/).

### Kādas valodas tiek atbalstītas?

Saskarne ir pieejama 35 valodās. VDAR vēstules tiek sūtītas brokera valodā, ja ir tulkojums (24 valodas, ieskaitot angļu), un sūdzību vēstules tiek rakstītas 24 valodās. Skatiet [valodas](/languages/).

### Kam sūdzēties, ja brokeris mani ignorē?

Savai datu aizsardzības iestādei. Delistd sarakstā ir 61 iestādes visā pasaulē, un `delistd export` un `delistd complaint` izmanto jūsu valsts iestādi. Skatiet [kad brokeris jūs ignorē](/lv/guides/when-a-broker-ignores-you/).

### Vai var uzticēties atbildei, kurā teikts, ka mani dati ir dzēsti?

Tikai tiktāl, ciktāl sūtītāju var pārbaudīt. Atbildei, kurā apgalvots, ka dati ir dzēsti vai ka “datu nav”, uzticas statusa maiņai tikai tad, ja saņēmēja pasta serveris galvojis par sūtītāju vai atbilde citē jūsu vēstuli. Citādi Delistd to saglabā, atzīmē, lai jūs to izlasītu, un statusu nemaina. Tas arī nevar apstiprināt, ka brokeris tiešām kaut ko izdzēsis.

### Vai ir ierobežots nosūtāmo e-pastu skaits?

Jā. Pēc noklusējuma 450 slīdošās 24 stundās, skaitot visai pastkastei, tāpēc divi profili, kas sūta no viena konta, to dala. Brokeri, kuriem vēl nav beidzies gaidīšanas laiks, tiek izlaisti (31 diena, ja nav atbildējuši, 180, ja apstiprinājuši dzēšanu vai neglabā datus), un atkārtoti palaists `delistd send` turpina no vietas, kur apstājās.

### Kāpēc saraksta atjauninājums tika noraidīts?

Brokeru saraksta atjauninājums, kurā vairāk nekā 20 % ierakstu mainījuši e-pasta adresi, atteikšanās saiti vai vietni vai ir pievienoti vai noņemti, tiek noraidīts, jo saraksts nosaka, kurp tiek sūtīti jūsu personas dati. Ja to gaidāt (tāds var būt arī liels likumīgs atjauninājums), palaidiet `delistd update --force`; tīmekļa poga atjauninājumu nekad nepiemēro piespiedu kārtā.

## Konti, ko dzēšat paši

### Vai Delistd dzēš manu Facebook, Amazon vai Spotify kontu?

Nē. Šie pakalpojumi nepieņem dzēšanas e-pastus. [Kontu kontrolsarakstā](/accounts/) ir 1589 pakalpojumi ar lapu, kurā dzēšat kontu vai lūdzat dzēst savus datus, sakārtoti pēc kategorijas un valsts. Katru saiti atverat paši.

### Vai tas var nosūtīt e-pastu pakalpojumam manā vietā?

Desmit pakalpojumiem, kuru pašu lapā teikts, ka pieprasījums jāsūta pa e-pastu, jā, bet tikai tad, ja to ieslēdzat (Iestatījumi, Kontu saraksts), tikai kontiem, ko atzīmējāt kā savus, un tikai pēc tam, kad izlasāt un nosūtāt melnrakstu. Adrese ir fiksēta kontrolsarakstā, viens pakalpojums saņem ne vairāk kā vienu e-pastu 25 dienās, un automatizācija tos nekad nesūta. Atbildes tiek piesaistītas kontam un parādītas pie tā.

### Kas notiek ar šīm atbildēm manā iesūtnē?

Izvēlaties paši: pārvietot uz mapi Delistd (noklusējums), atzīmēt kā izlasītas, pievienot Gmail etiķeti un atstāt iesūtnē vai neaiztikt.

## Drošība

### Vai tīmekļa saskarni ir droši atstāt darbojamies?

Tā klausās tikai localhost adresē, un tai nav pieteikšanās, tāpēc tā arī atstājiet. Pasta paroles tiek šifrētas ar atslēgu, kas piesaistīta jūsu datoram, un tās var papildus aizsargāt ar paroles frāzi. [Drošības lapā](/lv/security/) ir izskaidrots, kas tiek glabāts un ko dara katra pārbaude.

## Maksas iestatīšanas sesijas

### Kas man jāsagatavo sesijai?

- Dators, kurā varat instalēt programmatūru (macOS, Linux vai Windows).
- E-pasta konts, ko labprāt veltīsiet dzēšanas pieprasījumiem, vai arī to izveidojam kopā.
- Tālrunis, ja jūsu e-pasta pakalpojumu sniedzējs pierakstīšanās brīdī sūta kodu.
- Jūsu vārds un pasta adrese, ko vēlaties, lai izmanto brokeri.

Jums nav vajadzīgs personu apliecinošs dokuments vai tehniskas zināšanas.

### Ko jūs redzat un glabājat?

Sesijas laikā mēs varam redzēt jūsu ekrānu. Nekas netiek ierakstīts. Pastkastes paroli jūs ievadāt paši savā datorā, un mēs to nekad nesaņemam un pēc tam nesaglabājam nekādu piekļuvi.

### Kā pieteikties, samaksāt un mainīt rezervāciju?

Jūs saņemat piedāvājumu ar galīgo cenu, pēc tam e-pastā vienojamies par laiku, un jūs maksājat ar karti. Laiki tiek piedāvāti vismaz 24 stundas iepriekš. Jebkas ātrāk ir tikai pēc vienošanās, par papildu 10 €. Sesiju varat pārcelt bez maksas, ja par to paziņojat 24 stundas iepriekš. Pilns formulējums ir [noteikumos](/support/terms/).

### Vai piedāvājat mitinātu versiju?

Nē. Mitināta kopija nozīmētu glabāt jūsu pastkastes piekļuves datus un personas datus, tāpēc rīks darbojas jūsu pašu datorā.

Trūkst kaut kā šajā lapā vai vēlaties dažos vārdos pastāstīt, kā Delistd jums noderēja? Izmantojiet [atsauksmju veidlapu GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) vai vienkārši rakstiet uz [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}), ja GitHub nelietojat.
