---
title: "Privatumas"
description: "Ką renka ši svetainė (be slapukų, suvestiniai apsilankymų skaičiai), ko nerenka jūsų kompiuteryje veikiantis Delistd (mūsų nepasiekia niekas apie jūsų naudojimą) ir ką Drumandbytes OÜ saugo, kai užsisakote mokamą diegimo pagalbą."
---

Tai vertimas patogumui; autoritetinga yra versija anglų kalba.

Po šiuo pavadinimu telpa trys skirtingi dalykai, ir atsakymai į juos labai skirtingi: įrankis ir ši svetainė, kurie beveik nieko nerenka, bei pasirenkama mokama diegimo paslauga, kuri saugo dalį jūsų duomenų.

## Įrankis

Delistd veikia jūsų pačių kompiuteryje. Jūsų profilis, tarpininkai, kuriems rašėte, ir
kiekvienas gautas atsakymas lieka vietinėje duomenų bazėje tame kompiuteryje. Pašalinimo
prašymai keliauja tiesiai iš jūsų pašto paskyros tarpininkui.

Mums nesiunčiama nieko. Nėra paskyros, sinchronizacijos, telemetrijos ir
mūsų serverio kelyje. Negalėtume pasakyti, kiek žmonių naudoja Delistd ar
kuriems tarpininkams jie rašė, nes nieko iš to negauname.

Tai išplaukia iš to, kaip įrankis sukurtas, ir galite tai patikrinti šaltinio kode.

### Kas palieka jūsų kompiuterį

Tai vieninteliai ryšiai, kuriuos užmezga Delistd. Kiekvieną galima matyti šaltinio kode.

| Kam | Ką gauna | Kada |
| --- | --- | --- |
| Jūsų el. pašto paslaugų teikėjas | Jūsų siunčiami prašymai ištrinti duomenis (SMTP) ir prisijungimas atsakymams skaityti (IMAP). Jei įjungsite kopijas (pagal numatytuosius nustatymus išjungtos), kiekvienas el. laiškas bus siunčiamas ir jūsų pačių adresu | Kai siunčiate arba ieškote atsakymų |
| Duomenų tarpininkai | Pats prašymas: jūsų vardas ir įvesti duomenys, el. paštu iš jūsų pačių pašto dėžutės. Atsisakymo formos ir patvirtinimo nuorodos atidaromos tarpininko svetainėje | Kai siunčiate, pildote formą ar patvirtinate nuorodą |
| „GitHub“ (`github.com`, `release-assets.githubusercontent.com`) | Viešo tarpininkų sąrašo atsisiuntimas. Jokių jūsų duomenų; užklausoje nurodoma tik `delistd-update-brokers` | Tik kai paleidžiate `delistd update` arba paspaudžiate mygtuką Nustatymuose. Jei įjungsite pranešimą apie naujus sąrašus (pagal numatytuosius nustatymus išjungtas), Delistd taip pat klaus kartą per dieną. Užklausą gali pateikti ir prie Delistd prijungtas DI asistentas. |
| „Microsoft“ | Prisijungimas „Outlook.com“, „Hotmail“ ir „Live“ paskyroms | Prisijungiant ir atnaujinant prieigos raktą |
| Jūsų dirbtinio intelekto asistentas | Tai, ką grąžina įrankiai, jei paleidžiate `delistd mcp` ir patvirtinate partiją | Tik kol veikia `delistd mcp` |

Su niekuo kitu nesisiekiama. Delistd netikrina naujų versijų, neįkelia šriftų ar scenarijų iš kitų svetainių ir nesiunčia strigčių ataskaitų. [Saugumo ir privatumo modelis](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) nurodo, kur kiekvienas šių punktų užtikrinamas kode.

### Prisijungimas prie Outlook.com

Microsoft Outlook.com, Hotmail ir Live paskyroms priima tik OAuth. Jei naudojate šį prisijungimą, patvirtinate Delistd Microsoft puslapyje ir jūsų kompiuteris bendrauja tiesiai su Microsoft. Prisijungimas (atnaujinimo prieigos raktas) saugomas jūsų kompiuteryje, užšifruotas kaip slaptažodis, ir naudojamas tik jūsų prašymams siųsti bei atsakymams skaityti. Drumandbytes užregistravo programą „Delistd“ pas Microsoft, bet negauna jokių raktų, jokių laiškų ir jokio sąrašo, kas prisijungė. Microsoft, kaip jūsų paskyros teikėjas, tvarko prisijungimą pagal savo privatumo sąlygas. Patvirtinimo puslapyje Microsoft rodo programą kaip patikrinto leidėjo (Drumandbytes OÜ). Delistd galite bet kada atšaukti savo Microsoft paskyros programų leidimuose.

## Ši svetainė

Svetainė yra statiniai puslapiai, teikiami per Cloudflare Pages. Cloudflare yra prieš
ją ir kaupia dviejų rūšių suvestinius skaičius:

- Puslapių peržiūros (Cloudflare Web Analytics): kurie puslapiai lankomi, apytiksliai
  kiek kartų, ir nukreipiantys šaltiniai.
- Nukreipimai: kuri svetainė ar nuoroda atsiuntė apsilankymą: nukreipiančios svetainės pavadinimas (arba
  trumpa žyma, kurią pridedame prie savo nuorodų) ir puslapio kelias, be užklausos
  eilutės. Saugoma tris mėnesius.

Nei vienas nenustato slapukų, nenaudoja tarpsvetainio identifikatoriaus ir nesaugo jūsų IP
adreso. Mes neturime kaip jūsų juose išskirti, todėl
nėra ir slapukų juostos, kurią tektų spaudyti.

Šio puslapio pateikime dalyvauja vienas duomenų tvarkytojas:

| Kas | Ką mato | Kodėl |
| --- | --- | --- |
| Cloudflare | Jūsų IP adresą ir užklausos antraštes, kaip bet kuris žiniatinklio serveris | Svetainės teikimas, suvestiniai lankytojų skaičiai |

## Mokamas diegimas ir pagalba

Įrankis ir ši svetainė niekada nemato jūsų prisijungimo duomenų ar tarpininkų atsakymų. Jei prašote [Drumandbytes OÜ](/lt/support/) pasiūlymo arba mokate už diegimo pagalbą, tai atskiri santykiai, o Drumandbytes OÜ (Estija, išsami informacija toliau) yra to, ką jie apima, duomenų valdytojas.

Ką renkame iš jūsų: jūsų vardą ir el. pašto adresą, ką pasakote apie savo sąranką (operacinė sistema, šalis, pašto paslaugų teikėjas), pasirinktą laiką ir sąskaitoje faktūroje nurodytus atsiskaitymo duomenis. Turite juos pateikti, kad galėtume pateikti pasiūlymą ir atlikti darbą.

| Ką | Kodėl | Kiek laiko |
| --- | --- | --- |
| Vardas, el. pašto adresas ir tai, ką mums parašėte | Kad jums atsakytume, pateiktume pasiūlymą ir atliktume darbą | Kol užklausa ar darbas atviri; jei netampate klientu, ištrinama |
| Susirašinėjimas su klientais | Kad jus palaikytume ir spręstume bet kokius reikalavimus | Iki trejų metų po darbo, tada ištrinama |
| Sąskaitoje faktūroje nurodyti atsiskaitymo duomenys | Kad jums išrašytume sąskaitą ir vykdytume buhalterinės apskaitos pareigas | Septynerius metus, kaip reikalauja Estijos apskaitos įstatymas |

Tiesioginės diegimo sesijos neįrašomos. Sesijos metu galime matyti jūsų ekraną, kuriame gali būti jūsų profilis ar tarpininkų atsakymai, bet nieko iš to nesaugome. Pašto dėžutės slaptažodį įvedate savo kompiuteryje; mes jo niekada negauname, neužsirašome ir vėliau neturime jokios prieigos prie jūsų kompiuterio.

Kas dar tai tvarko: tam naudojame kelis paslaugų teikėjus, kurie veikia pagal mūsų nurodymus:

| Kas | Ką tvarko | Kodėl |
| --- | --- | --- |
| Stripe | Jūsų mokėjimo duomenis ir sąskaitą faktūrą | Mokėjimo priėmimas, kvitai ir bet kokie mokesčiai |
| Mūsų el. pašto paslaugų teikėjas | Jūsų žinutes mums ir iš mūsų | Atsakymas jums |

Kai kurie iš šių teikėjų gali tvarkyti duomenis už EEE ribų. Tokiu atveju jie remiasi įstatymo pripažintomis apsaugos priemonėmis, pavyzdžiui, sprendimu dėl tinkamumo arba standartinėmis sutarčių sąlygomis. Mes neparduodame jūsų duomenų ir nenaudojame jų rinkodarai, ir nepriimame jokių automatizuotų sprendimų apie jus.

[Mokamo diegimo sąlygos](/support/terms/) apima likusią dalį.

## Teisėtas pagrindas

Suvestinė analitika be slapukų viešoje svetainėje: teisėtas interesas,
BDAR 6 straipsnio 1 dalies f punktas. Apytiksliai žinoti, kiek žmonių randa projektą, yra
proporcinga, ir tai negali nieko identifikuoti.

Mokamas diegimas ir pagalba: veiksmų, kurių prašote prieš sudarant sutartį, atlikimas ir
sutarties vykdymas (6 straipsnio 1 dalies b punktas), o sąskaitų faktūrų saugojimas, nes to reikalauja
įstatymas (6 straipsnio 1 dalies c punktas).

## Jūsų teisės

Iš šios svetainės apie jus nesaugome jokių asmens duomenų; nieko nesaugoma, išskyrus
suvestinius skaičius ir tai, ką pirmiau nurodyti tvarkytojai laiko savo žurnaluose.
Taigi nėra nieko jūsų, ką galėtume eksportuoti ar ištrinti.

Jei esate mums rašę ar buvote klientas, galite paklausti, ką saugome, reikalauti
ištaisyti ar ištrinti, prašyti apriboti jų naudojimą, gauti juos
naudojamu formatu arba prieštarauti, kad juos naudotume. Ištrynimas netaikomas sąskaitoms faktūroms, kurias privalome saugoti
pagal įstatymą. Kai remiamės jūsų sutikimu, galite jį atšaukti bet kada. Rašykite
adresu <privacy@drumandbytes.com>, ir atsakysime per mėnesį.

Jei naudojate įrankį, duomenys yra jūsų kompiuteryje, jūsų kontroliuojami. Ištrinkite
duomenų bazę ir jų nebeliks.

## Kas atsakingas

Delistd valdo Drumandbytes OÜ (registracijos kodas 17599202), Uus-Sadama tn 21-207,
10120 Talinas, Estija. Rašykite adresu <privacy@drumandbytes.com> dėl bet ko
šiame puslapyje, įskaitant bet kurią iš aukščiau nurodytų teisių.

Taip pat galite viešai pranešti apie bet ką per
[GitHub issue](https://github.com/drumandbytes/delistd/issues/new).

Jei manote, kad klystame, galite skųstis Estijos duomenų apsaugos
inspekcijai (Andmekaitse Inspektsioon, <https://www.aki.ee>) arba, jei
esate kitur ES ar EEE, savo nacionalinei duomenų apsaugos institucijai; žr. [Privatumo institucijos](/lt/authorities/).
