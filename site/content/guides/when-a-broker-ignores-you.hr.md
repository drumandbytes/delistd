---
title: "Kada vas posrednik ignorira"
description: "Kada posrednik podataka ignorira vaš zahtjev: rokovi, dokazi koje valja sačuvati i kako podnijeti pritužbu nadzornom tijelu, uz ono što možete očekivati."
---

Većina posrednika postupi čim zahtjev stigne: sam zahtjev i odgovornost koju stvara odrade posao. Neki ne postupe, a ovo je put eskalacije.

## 1. Provjerite rok

- GDPR (EU/EGP): mjesec dana od dana kada je voditelj obrade primio zahtjev.
  Može se produljiti za najviše dva mjeseca samo ako vas je o tome, s
  obrazloženjem, obavijestio unutar prvog mjeseca.
- UK GDPR: isto, mjesec dana, uz mogućnost produljenja za dva.
- CCPA (Kalifornija): 45 dana, uz jedno produljenje do ukupno 90 uz obavijest.
- Ostali zakoni američkih saveznih država: obično 45 dana (negdje 30), često uz
  jedno produljenje.

Automatska poruka "primili smo vašu e-poštu" nije odgovor. Rok je propušten kada
razdoblje istekne bez sadržajnog odgovora, bez potvrde brisanja i bez
obrazloženog odbijanja.

## 2. Sačuvajte dokaze

Pokrenite `delistd export`. On izrađuje jedan dokument po posredniku: što je i
kada poslano, preslika zahtjeva, svaki odgovor i njegov datum, trenutačna faza
postupka te izričit popis voditelja obrade koji su **prekoračili rok bez
sadržajnog odgovora**. Rok teče od prvog slanja nakon posljednjeg sadržajnog
odgovora posrednika; automatska ponovna slanja ne pokreću ga iznova.
`--format html` ispisuje se čisto u PDF radi priloga uz pritužbu.

Pritužba je jača ako možete pokazati:

- izvorni zahtjev (datum, primatelj, cijeli tekst);
- dokaz da je isporučen (poruka koja se nije vratila ili odgovor koji ga citira);
- svaku potvrdu primitka ili djelomičan odgovor, s datumima;
- datum kada je rok istekao;
- kod odbijanja: navedeni razlog, kako biste mogli reći zašto ne stoji.

`delistd export` okuplja sve ovo osim izvorne potvrde o isporuci vašeg pružatelja
e-pošte; sačuvajte i nju.

## 3. Odaberite pravo nadzorno tijelo

Prema članku 77. GDPR-a pritužbu možete podnijeti tijelu za zaštitu podataka
zemlje EU-a/EGP-a u kojoj živite, radite ili u kojoj je došlo do povrede, po
vašem izboru. [Stranica s tijelima](/hr/authorities/) navodi sva; `delistd export`
također imenuje ono za vašu zemlju.

- Prekogranični posrednici: i dalje se obraćate *lokalnom* tijelu. Za tvrtku koja
  posluje u više zemalja EU-a to se tijelo usklađuje s "vodećim nadzornim
  tijelom" posrednika prema mehanizmu jedinstvene kontaktne točke; ne morate sami
  utvrđivati koje je to niti podnositi pritužbu u inozemstvu.
- Njemačka: za pritužbu protiv privatne tvrtke obratite se nadzornom tijelu
  svoje savezne zemlje (Land), a ne saveznom BfDI-ju. Web-stranica BfDI-ja
  povezuje popis 16 zemaljskih tijela.
- UK: pritužbu podnesite ICO-u na
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Podnesite pritužbu

Svako tijelo prima pritužbe besplatno, većina putem internetskog obrasca. Uključite:

- svoje identifikacijske i kontaktne podatke;
- naziv posrednika i (ako je poznata) adresu;
- što ste zatražili i kada te da ste se pozvali na članak 17.;
- što su učinili ili nisu učinili, s datumima;
- PDF iz `delistd export` i svoje zapise e-pošte kao priloge;
- što želite: nalog da izbrišu vaše podatke i to potvrde.

Ne treba vam odvjetnik niti morate dokazati da ste pretrpjeli konkretnu štetu.

## 5. Što očekivati

- Tijelo vas mora obavijestiti o napretku u roku od tri mjeseca, a ako zašuti ili
  odbaci predmet bez dobrog razloga, možete ga osporiti pred sudom (članak 78.).
- Ishodi se kreću od dopisa posredniku (često je to samo po sebi dovoljno), preko
  obvezujućeg naloga za brisanje, do kazne.
- Većina tijela je spora; predmeti mogu trajati od jedne do nekoliko godina. No
  otvorena pritužba sama je po sebi pritisak na tvrtku, a mnogi posrednici riješe
  pojedinačni zahtjev čim se tijelo javi.

## 6. Naknada štete

Članak 82. GDPR-a daje pravo na naknadu materijalne *ili* nematerijalne štete
(uključujući uznemirenost) uzrokovane kršenjem Uredbe. Zahtjevi idu preko redovnih
građanskih sudova vaše zemlje, često putem postupka u sporovima male vrijednosti.
Iznosi dosuđeni za jedan zanemaren zahtjev za brisanje skromni su, ali ta
mogućnost postoji.

## 7. noyb i kolektivni putovi

[noyb.eu](https://noyb.eu) objavljuje gotove predloške pritužbi, a ponekad izravno
preuzima strateške predmete. Neke zemlje također dopuštaju organizacijama za
zaštitu potrošača ili privatnosti da podnose predstavničke tužbe prema članku 80.

## 8. Sjedinjene Američke Države

- Kalifornija: poduzeće koje ne odgovara prijavite kalifornijskoj Agenciji za zaštitu
  privatnosti (CPPA) ili državnom glavnom odvjetniku (Attorney General).
- Ostale savezne države: pritužbe idu uredu državnog glavnog odvjetnika; općenito
  ne postoji privatno pravo na tužbu zbog nebrisanja.
- Kalifornijski DELETE Act: stanovnici mogu poslati jedan zahtjev za brisanje svim
  registriranim posrednicima podataka putem državne platforme DROP
  ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Posrednici su dužni
  obrađivati zahtjeve od 1. kolovoza 2026. i imaju 45 dana za brisanje nakon
  podudaranja. Prvo upotrijebite to, a zatim se zasebno obratite posrednicima koji
  vas ignoriraju.

---

*Ništa od ovoga nije pravni savjet. Odgovorni ste za ono što podnosite bilo kojem
tijelu.*
