---
title: "Saugumo ir privatumo modelis"
description: "Ką Delistd saugo, kas palieka jūsų kompiuterį, kaip apsaugomi el. pašto slaptažodžiai ir kokie patikrinimai taikomi tarpininkų atsakymams, nuorodoms ir sąrašo atnaujinimams."
---

Tai vertimas patogumui; autoritetinga yra versija anglų kalba.

Delistd veikia jūsų pačių kompiuteryje. Šis puslapis aprašo, ką jis saugo, ką siunčia ir kaip elgiasi su duomenimis, kuriais negali pasitikėti. Aprašyti patikrinimai yra kode.

## Kas palieka jūsų kompiuterį

- Prašymai ištrinti duomenis iš jūsų el. pašto paskyros siunčiami tarpininkams. Atsakymus Delistd skaito prisijungdamas prie jūsų paties pašto dėžutės. Jei įjungsite kopijas (pagal numatytuosius nustatymus išjungtos), kiekvienas el. laiškas bus siunčiamas ir jūsų pačių adresu.
- Atsisakymo formos ir patvirtinimo nuorodos atidaromos paties tarpininko svetainėje.
- „GitHub“ gauna užklausą dėl viešo tarpininkų sąrašo, kai prašote atnaujinimo. Jokie jūsų duomenys nesiunčiami. Jei įjungsite pranešimą apie naujus sąrašus (pagal numatytuosius nustatymus išjungtas), Delistd taip pat klaus kartą per dieną. Užklausą gali pateikti ir prie Delistd prijungtas DI asistentas.
- „Outlook.com“ paskyros prisijungia tiesiogiai prie „Microsoft“.
- Delistd projektui nesiunčiama nieko. Nėra paskyros, sinchronizavimo ar telemetrijos.

## Kas saugoma

Jūsų profilis, nustatymai ir istorija yra failai aplanke `~/.delistd`. Konfigūracijos failą gali skaityti tik jūs. El. pašto slaptažodžiai šifruojami raktu, susietu su jūsų kompiuteriu ir naudotoju, todėl nukopijuotas failas kitur neveikia. Galite pridėti slaptafrazę; tada slaptažodžių be jos iššifruoti neįmanoma, o jei ją pamiršite, atkurti nepavyks. Jūsų žymos paskyrų ištrynimo kontroliniame sąraše saugomos istorijos duomenų bazėje, o ne konfigūracijos faile.

## Žiniatinklio sąsaja

Ji klauso tik localhost ir neturi prisijungimo. Atmeta užklausas kitiems pagrindinio kompiuterio vardams ir kitų svetainių pradėtas užklausas. Jei ją paleidžiate konteineryje, prievadą skelbkite tik adresu `127.0.0.1`.

## Atsakymais nepasitikima

- Atsakymas, skambantis kaip „atlikta“ arba „apie jus duomenų neturime“, keičia prašymo būseną tik tada, kai priimantis pašto serveris už siuntėją laidavo (sėkmingas DMARC arba DKIM rezultatas) arba atsakyme cituojamas jūsų išsiųstas laiškas. Kitu atveju jis išsaugomas, kad jį perskaitytumėte, ir pažymimas peržiūrai.
- Pranešimas apie grįžusį (nepristatytą) laišką be tokio įrodymo niekada nenaudojamas tarpininko adresui automatiškai pašalinti.
- Kai vienoje pašto dėžutėje yra keli profiliai, atsakymas priskiriamas profiliui, kurio laišką jis cituoja.
- Patvirtinimo nuorodos atidaromos tik jei naudoja `https`, nukreipia į siunčiančio tarpininko domeną ir per kiekvieną peradresavimą lieka jame. Formos pildomos tik paties tarpininko `https` puslapiuose.

## Tarpininkų sąrašas

Naujiniai yra pasirašyti. Delistd atmeta sąrašus, kurie nepasirašyti jo raktu, ir šios patikros išjungti negalima. Sąrašas nusprendžia, kur siunčiami jūsų duomenys. Atnaujinimas patikrinamas prieš ką nors pakeičiant, o Delistd atmeta atnaujinimą, kuriame daugiau nei 20 % esamų tarpininkų pakeitė el. pašto adresą, atsisakymo nuorodą ar svetainę (arba buvo pridėti ar pašalinti), nebent nurodytumėte `--force`. Atnaujinus Delistd, į naują versiją įtrauktas sąrašas turi pirmenybę prieš senesnį atsisiuntimą, kol vėl atnaujinsite.

## Siuntimo apribojimai

Dienos riba (pagal numatytuosius nustatymus 450) skaičiuojama visai pašto dėžutei: ją dalijasi iš tos pačios paskyros siunčiantys profiliai, taip pat paskyrų ištrynimo laiškai. Delistd sustoja po trijų iš eilės nepavykusių autentifikavimų.

Visa informacija pateikta [saugumo dokumentacijoje](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Apie problemą pranešti galite atidarę [„GitHub“ issue](https://github.com/drumandbytes/delistd/issues) arba parašę adresu {{< param supportEmail >}}.

## Pranešimas apie pažeidžiamumą

Dėl saugumo pažeidžiamumo neatidarykite viešo issue. Naudokite „GitHub“ [privatų pranešimą apie pažeidžiamumus](https://github.com/drumandbytes/delistd/security/advisories/new) arba rašykite adresu contact@drumandbytes.com. Patvirtinimą gausite per 5 darbo dienas, pirminį vertinimą – per 10. Pataisos minimos leidimo pastabose. Visa politika pateikta [„Drumandbytes“ saugumo politikoje](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Niekada nepridėkite slaptažodžio ar prieigos rakto.
