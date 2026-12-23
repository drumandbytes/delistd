---
title: "Kaip atsisakyti reklamos duomenų tarpininkų"
description: "Ilgoji reklamos technologijų ir duomenų papildymo tarpininkų uodega, kuri perka ir parduoda jūsų įrenginių ID bei kontaktinius duomenis, ir kodėl vienas gerai parašytas laiškas apima daugumą jų."
---

Dauguma [tarpininkų kataloge](/lt/brokers/) esančių įmonių nėra asmenų paieškos
svetainės; tai **reklamos ir duomenų papildymo tarpininkai**: jie perka, papildo ir
perparduoda rinkodaros profilius (pomėgius, pirkimo ketinimus, apytikslę vietą,
namų ūkio požymius) reklamuotojams ir kitoms duomenų įmonėms.

Retai kada jie turi gražų puslapį „pašalinkite mane“. Tačiau galioja tie patys įstatymai,
ir tas pats laiškas tinka beveik visiems.

## Metodas

Kiekvienam išsiųskite BDAR ištrynimo prašymą (ES/EEE) arba CCPA ištrynimo
prašymą (Kalifornija). Delistd tai daro masiškai: tam ir skirtas `delistd send`, arba
galite siųsti juos patys su `delistd draft` / `delistd send --manual`.

Jei Delistd neturi veikiančio el. pašto tarpininkui, įmonės svetainėje
suraskite privatumo arba „jūsų privatumo pasirinkimų“ puslapį; reklamos technologijų įmonės, kurioms
taikomi JAV valstijų įstatymai, tokių puslapių turi vis dažniau.

## Ko tikėtis

- Daugelis visai neatsakys, bet vis tiek privalo imtis veiksmų.
- Kai kurie sakys jūsų „neatpažįstantys“, nes remiasi slapukais arba
  įrenginių ID, o ne jūsų vardu. Jei neturite jų sekimo identifikatorių
  (pvz., blokuojate trečiųjų šalių slapukus), gali būti, kad su jūsų vardu iš tiesų nieko nesusieta,
  bet prašymas vis tiek priverčia juos patikrinti.
- Keli paprašys naudoti konkrečią formą. Tai ir padarykite.

## Įrenginio ir reklamos identifikatoriai {#device-ids}

Kai kurios reklamos įmonės Jūsų telefoną, televizorių ar naršyklę atpažįsta tik pagal identifikacinį numerį. Jos neturi vardo ar el. pašto adreso, pagal kurį galėtų sutikrinti, todėl Delistd joms laiškų nesiunčia. Veikti reikia iš paties įrenginio, tokia tvarka.

1. Kad duomenys būtų ištrinti, pirmiausia atitinkamame įrenginyje ar naršyklėje atverkite toliau pateiktą įmonės nuorodą. Jos forma ten nuskaito identifikatorių arba paprašo įrašyti reklamos ID.
2. Tada sustabdykite tolesnį sekimą. „iPhone“: Nustatymai → Privatumas ir sauga → Sekimas, išjunkite „Leisti programoms prašyti sekti“. „Android“: Nustatymai → Privatumas → Skelbimai, ištrinkite reklamos ID.
3. Išmaniajame televizoriuje išjunkite reklamos personalizavimą ir žiūrėjimo duomenis. Naršyklėje blokuokite trečiųjų šalių slapukus ir išvalykite esamus.

Jei pirma ištrinsite ID ar slapukus, įmonė gali neberasti senų duomenų. Kai kurios įmonės siūlo tik atsisakymą, o ne ištrynimą.

### Įmonės

{{< device-id-vendors >}}
