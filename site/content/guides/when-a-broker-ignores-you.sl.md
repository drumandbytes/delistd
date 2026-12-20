---
title: "Ko vas posrednik ignorira"
description: "Ko posrednik podatkov prezre vašo zahtevo: roki, dokazi, ki jih hranite, kako se pritožiti nadzornemu organu in kaj pričakovati."
---

Večina posrednikov ugodi, ko zahteva prispe: delo opravi že sama zahteva in odgovornost, ki jo prinaša. Nekateri ne, in to je pot stopnjevanja.

## 1. Poznajte rok

- GDPR (EU/EGP): en mesec od dneva, ko je upravljavec zahtevo prejel.
  Lahko se podaljša za največ dva dodatna meseca, samo če vam je to z razlogi
  sporočil v prvem mesecu.
- UK GDPR: enako, en mesec, podaljšanje za dva.
- CCPA (Kalifornija): 45 dni, enkrat podaljšanje na skupno 90 z obvestilom.
- Zakoni drugih zveznih držav ZDA: običajno 45 dni (nekateri 30), pogosto z
  enim podaljšanjem.

Avtomatsko »prejeli smo vašo e-pošto« ni odgovor. Rok je zamujen, ko preteče,
ne da bi prišel vsebinski odgovor, potrditev izbrisa ali obrazložena zavrnitev.

## 2. Hranite dokaze

Zaženite `delistd export`. Za vsakega posrednika izdela en dokument: kaj je bilo
poslano in kdaj, kopijo zahteve, vsak odgovor z datumom, trenutno stopnjo
postopka in izrecen seznam upravljavcev, ki so **po izteku roka brez
vsebinskega odgovora**. Rok teče od prvega pošiljanja po zadnjem vsebinskem
odgovoru posrednika; samodejna ponovna pošiljanja ga ne začnejo znova.
`--format html` se lepo natisne v PDF za prilogo k pritožbi.

Pritožba je močnejša, če lahko pokažete:

- prvotno zahtevo (datum, prejemnik, celotno besedilo);
- dokaz o dostavi (sporočilo brez vrnitve ali odgovor, ki jo citira);
- vsako potrdilo ali delni odgovor z datumi;
- datum, ko je rok potekel;
- pri zavrnitvi: navedeni razlog, da lahko poveste, zakaj ne drži.

`delistd export` zbere vse to, razen izvirnega potrdila o dostavi vašega
poštnega ponudnika; hranite tudi to.

## 3. Izberite pravi nadzorni organ

Po 77. členu GDPR lahko vložite pritožbo pri organu za varstvo podatkov države
EU/EGP, kjer živite, kjer delate ali kjer je prišlo do kršitve, po vaši izbiri.
[Stran z organi](/sl/authorities/) jih našteva vse; `delistd export` navede
tudi organ za vašo državo.

- Čezmejni posredniki: pritožbo še vedno vložite pri *lokalnem* organu. Pri
  podjetju, ki deluje v več državah EU, ta organ sodeluje z »vodilnim nadzornim« organom
  posrednika po mehanizmu »vse na enem mestu«; vam ni treba ugotavljati, kateri
  je to, niti vlagati pritožbe v tujini.
- Nemčija: za pritožbo zoper zasebno podjetje se obrnite na nadzorni organ
  svoje zvezne dežele (Land), ne na zveznega BfDI. Spletna stran BfDI povezuje
  seznam 16 deželnih organov.
- Združeno kraljestvo: pritožite se pri ICO na
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Vložite pritožbo

Vsak organ sprejema pritožbe brezplačno, večina prek spletnega obrazca.
Navedite:

- svoje identifikacijske in kontaktne podatke;
- ime posrednika in (če je znan) naslov;
- kaj ste zahtevali in kdaj ter da ste se sklicevali na 17. člen;
- kaj je storil ali ni storil, z datumi;
- PDF iz `delistd export` in svoje poštne zapise kot priloge;
- kaj želite: odredbo, da izbrišejo vaše podatke in to potrdijo.

Odvetnika ne potrebujete in ni vam treba dokazati posebne škode.

## 5. Kaj pričakovati

- Organ vas mora o poteku obvestiti v treh mesecih, če pa pritožbe ne
  obravnava, imate pravico do učinkovitega pravnega sredstva pred sodiščem
  (78. člen).
- Izidi segajo od pisma posredniku (pogosto že samo to zadošča), prek
  zavezujoče odredbe o izbrisu do globe.
- Večina organov je počasnih; zadeve lahko trajajo od enega do več let. A
  odprta pritožba je sama po sebi pritisk na podjetje in mnogi posredniki
  posamično zahtevo rešijo takoj, ko organ vzpostavi stik.

## 6. Odškodnina

82. člen GDPR daje pravico do odškodnine za premoženjsko *ali* nepremoženjsko
škodo (vključno s stisko), ki jo povzroči kršitev. Zahtevki potekajo prek
rednih civilnih sodišč vaše države, pogosto po hitrem postopku v sporih
majhne vrednosti. Prisojeni zneski za eno samo prezrto zahtevo za izbris so
skromni, vendar možnost obstaja.

## 7. noyb in kolektivne poti

[noyb.eu](https://noyb.eu) objavlja takoj uporabne predloge pritožb in včasih
neposredno prevzame strateške primere. Nekatere države tudi dovoljujejo, da
potrošniške organizacije ali organizacije za zasebnost vložijo predstavniške
tožbe po 80. členu.

## 8. Združene države

- Kalifornija: neodzivno podjetje prijavite kalifornijski agenciji za varstvo
  zasebnosti (CPPA) ali generalnemu državnemu tožilcu.
- Druge zvezne države: pritožbe gredo uradu generalnega državnega tožilca;
  zasebne tožbe zaradi neizbrisa običajno niso mogoče.
- Kalifornijski DELETE Act: prebivalci lahko vsem registriranim posrednikom
  podatkov pošljejo eno zahtevo za izbris prek državne platforme DROP
  ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Posredniki morajo
  zahteve obdelovati od 1. avgusta 2026 in imajo po ujemanju 90 dni za izbris.
  Uporabite jo najprej, nato pa lovite posamezne posrednike, ki vas ignorirajo.

---

*Nič od tega ni pravni nasvet. Za vse, kar vložite pri kateremkoli organu,
odgovarjate sami.*
