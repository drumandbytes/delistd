---
title: "Planas"
description: "Prie ko Delistd dirba toliau, ką svarsto ir kas jau išleista. Temos be datų."
---

Tai ketinimų sąrašas be datų ir niekas jame nėra pažadas. Jame aprašoma, ką projektas ketina daryti ir ko nedaryti maždaug per artimiausius metus. Kas jau išleista, yra [pakeitimų istorijoje](/changelog/). Idėjų ir balsų laukiame [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Toliau: 4.0 versija

Pagrindinis leidimas, nes abu punktai žemiau tampa [stabilumo sutarties](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md) dalimi.

**Tarpininkų sąrašas kaip duomenų leidimas.** Šiandien sąrašas yra YAML failas, atsisiunčiamas iš pagrindinės šakos. Planas:

- Tarpininkų sąrašas, paskyrų ištrynimo kontrolinis sąrašas ir duomenų apsaugos institucijų sąrašas bus skelbiami kaip datuoti, versijuoti, pasirašyti leidimai. YAML išlieka šaltiniu, kurį redaguoja bendradarbiai; CI iš jo sukuria kompaktišką paketą.
- Atnaujinimas tampa „atsisiųskite naują leidimą“ su pastaba, kas pasikeitė, ir nebereikalauja naujos programos versijos.
- Neprivalomas pranešimas, kad pasirodė naujas sąrašas. Pagal numatytuosius nustatymus išjungtas ir paklausia vieną kartą. Įjungus programa atsisiunčia vieną mažą failą ne dažniau kaip kartą per dieną, o [privatumo puslapis](/lt/privacy/) tai nurodys. Be jo su niekuo nesisiekiama, kol nepaspaudžiate atnaujinimo mygtuko.

**MCP serveris nebe eksperimentinis.** `delistd mcp` taps stabilus, kai jį užrakina testas ir jis išlaiko vieną leidimą: sąsajos testas ir schemų perkeliamumo testas užfiksuoja įrankių pavadinimus, argumentus ir schemas, o CI užduotis tikrina jį antruoju klientu. Iki tol jis lieka už sutarties ribų.

## Neplanuojama

- **Prieglobos versija.** Nėra paskyros, sinchronizavimo ar telemetrijos, o projektas niekada negauna jūsų duomenų. Paslauga, kuri saugotų jūsų duomenis, tai sulaužytų, todėl Delistd lieka tai, ką paleidžiate patys.
- **Viskas, kas savo iniciatyva jungiasi prie projekto serverių.** Vienintelis neprivalomas išorinis patikrinimas veiksmų plane yra aukščiau minėtas tarpininkų sąrašo pranešimas, ir jis pagal numatytuosius nustatymus išjungtas.

## Svarstoma

- **Dizaino sistema.** Dokumentuotas komponentų ir žetonų rinkinys, stiliaus vadovo puslapis, rodantis kiekvieną visomis būsenomis, ir prieinamumo patikra CI. Sąsaja jau turi šias dalis; tai jas užrašytų ir išlaikytų vienodas.
- **Sąsajos nuostatos.** Daugiau pasirinkimų, kaip sąsaja atrodo ir elgiasi. Kokių, dar atvira; pasakykite mums Discussions.
- **Mac App Store, iPhone ir iPad.** Tiriama. Smėlio dėžėje veikianti Mac programa aplink žiniatinklio sąsają gali apriboti naršyklės automatizavimą ir suplanuotus paleidimus. iPhone ir iPad sudėtingesni: iOS neleidžia programai veikti fone taip, kaip Delistd stebi jūsų pašto dėžutę, todėl tai būtų kita programa, o ne perkėlimas. Kol kas tai tyrimas. Pirmiausia ateina pasirašyti ir notarizuoti atsisiuntimai ne per parduotuvę; pati parduotuvė lieka tyrimu.

## Neseniai išleista

- Laiškai Jungtinei Karalystei ir Honkongui, kad kiekviena iš 19 šalių su vietiniu duomenų apsaugos įstatymu gautų laišką savo įstatymui (3.7).
- Priminimo laiškas, kai tarpininkas iki termino neatsakė, įskaitant turkišką KVKK versiją, ir galimybė siųsti tik jūsų vardą, el. paštą ir šalį.
- Atsakymai iš kito domeno arba iš paties tarpininko subdomeno priskiriami teisingam prašymui. Atsakymai, kurie niekam netinka, išvardijami, kad galėtumėte vieną rankiniu būdu priskirti tarpininkui, programoje ir per MCP.
- Daugiau Jungtinės Karalystės tarpininkų, dar trys institucijos (Indonezija, Taivanas, Honkongas) ir skundų įspėjimai, pavyzdžiui, Turkijos ir Japonijos pateikimo taisyklės, jūsų kalba.
- Išdėstymo patikra CI, kuri įkelia svetainę ir programą visomis 35 kalbomis ir nepavyksta, jei tekstas nukirstas ar išsiliejęs.
- Atsakymai, prašantys mobiliojo reklamos ID, pažymimi, o atsakyti galite jo niekam kitam nesiųsdami (3.5).
- Paskyrų ištrynimo kontrolinis sąrašas su nuoroda į kiekvienos paslaugos ištrynimo puslapį.
- [Interaktyvi demonstracija](/try/lt/) su išgalvotais duomenimis, 35 kalbomis.
