---
title: "Ceļvedis"
description: "Pie kā Delistd strādā tālāk, ko apsver un kas jau izdots. Tēmas bez datumiem."
---

Šis ir nodomu saraksts bez datumiem, un nekas tajā nav solījums. Tajā ir aprakstīts, ko projekts plāno darīt un ko ne, aptuveni nākamā gada laikā. Kas jau izdots, ir [izmaiņu žurnālā](/changelog/). Idejas un balsis laipni gaidītas [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Nākamais: versija 4.0

Lielais izdevums, jo abi punkti zemāk kļūst par daļu no [stabilitātes līguma](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**Brokeru saraksts kā datu izdevums.** Šobrīd saraksts ir YAML fails, ko lejupielādē no galvenā zara. Plāns:

- Brokeru saraksts, kontu dzēšanas kontrolsaraksts un datu aizsardzības iestāžu saraksts tiks publicēti kā datēti, versionēti, parakstīti izdevumi. YAML paliek avots, ko rediģē līdzstrādnieki; CI no tā sagatavo kompaktu paketi.
- Atjaunināšana kļūst par “lejupielādējiet jauno izdevumu” ar piezīmi par izmaiņām, un tai vairs nevajag jaunu lietotnes versiju.
- Izvēles paziņojums, ka iznācis jauns saraksts. Pēc noklusējuma tas ir izslēgts un pajautā vienu reizi. Ieslēdzot lietotne lejupielādē vienu nelielu failu ne biežāk kā reizi dienā, un [privātuma lapa](/lv/privacy/) to norādīs. Bez tā nekas netiek kontaktēts, kamēr nenospiežat atjaunināšanas pogu.

**MCP serveris vairs nav eksperimentāls.** `delistd mcp` kļūs stabils, kad to bloķēs tests un tas izturēs vienu izdevumu: virsmas tests un shēmu pārnesamības tests fiksē rīku nosaukumus, argumentus un shēmas, un CI uzdevums to pārbauda ar otru klientu. Līdz tam tas ir ārpus līguma.

## Nav plānots

- **Mitināta versija.** Nav konta, sinhronizācijas vai telemetrijas, un projekts nekad nesaņem jūsu datus. Pakalpojums, kas glabātu jūsu datus, to pārkāptu, tāpēc Delistd paliek kaut kas, ko darbināt paši.
- **Viss, kas pats sazinās ar projektu.** Vienīgā neobligātā izejošā pārbaude ceļvedī ir iepriekš minētais brokeru saraksta paziņojums, un tas pēc noklusējuma ir izslēgts.

## Apsvērumā

- **Dizaina sistēma.** Dokumentēts komponentu un tokenu kopums, stila rokasgrāmatas lapa, kas parāda katru visos stāvokļos, un pieejamības pārbaude CI. Saskarnei jau ir šīs daļas; tas tās pierakstītu un uzturētu vienotas.
- **Saskarnes preferences.** Vairāk izvēļu par to, kā saskarne izskatās un uzvedas. Kuras, vēl ir atklāts; pastāstiet mums Discussions.
- **Mac App Store, iPhone un iPad.** Tiek pētīts. Smilškastē darbināma Mac lietotne ap tīmekļa saskarni var ierobežot pārlūka automatizāciju un plānotās palaišanas. iPhone un iPad ir grūtāk: iOS neļauj lietotnei darboties fonā tā, kā Delistd uzrauga jūsu pastkasti, tāpēc tā būtu cita lietotne, nevis portēšana. Pagaidām tas ir pētījums. Vispirms nāk parakstītas un notarizētas lejupielādes ārpus veikala; pats veikals paliek pētījums.

## Nesen izdots

- Vēstules Apvienotajai Karalistei un Honkongai, lai katra no 19 valstīm ar vietējo datu aizsardzības likumu saņemtu vēstuli savam likumam (3.7).
- Atgādinājuma vēstule, ja brokeris nav atbildējis līdz termiņam, tostarp turku KVKK versija, un iespēja nosūtīt tikai jūsu vārdu, e-pastu un valsti.
- Atbildes no cita domēna vai no paša brokera apakšdomēna tiek piesaistītas pareizajam pieprasījumam. Atbildes, kas neatbilst nevienam, tiek uzskaitītas, lai jūs varētu vienu manuāli piesaistīt brokerim, lietotnē un caur MCP.
- Vairāk Apvienotās Karalistes brokeru, vēl trīs iestādes (Indonēzija, Taivāna, Honkonga) un sūdzību brīdinājumi, piemēram, Turcijas un Japānas iesniegšanas noteikumi, jūsu valodā.
- Izkārtojuma pārbaude CI, kas ielādē vietni un lietotni visās 35 valodās un neizdodas, ja teksts ir nogriezts vai pārsniedz malu.
- Atbildes, kas prasa mobilo reklāmas ID, tiek atzīmētas, un varat atbildēt, nesūtot to nevienam citam (3.5).
- Kontu dzēšanas kontrolsaraksts ar saiti uz katra pakalpojuma dzēšanas lapu.
- [Interaktīva demonstrācija](/try/lv/) ar izdomātiem datiem 35 valodās.
