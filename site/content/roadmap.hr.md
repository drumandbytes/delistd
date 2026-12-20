---
title: "Plan razvoja"
description: "Na čemu Delistd radi dalje, što se razmatra i što je već objavljeno. Teme bez datuma."
---

Ovo je popis namjera bez datuma i ništa u njemu nije obećanje. Obuhvaća što projekt namjerava raditi, a što ne, otprilike u sljedećoj godini. Ono što je već objavljeno nalazi se u [popisu promjena](/changelog/). Ideje i glasovi dobrodošli su u [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Sljedeće: verzija 4.0

Veliko izdanje, jer obje točke u nastavku postaju dio [ugovora o stabilnosti](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**Popis posrednika kao podatkovno izdanje.** Danas je popis YAML datoteka koja se preuzima s glavne grane. Plan:

- Popis posrednika, popis za brisanje računa i popis tijela za zaštitu podataka objavljivat će se kao datirana, verzionirana, potpisana izdanja. YAML ostaje izvor koji uređuju suradnici; CI iz njega gradi kompaktan paket.
- Ažuriranje postaje „preuzmite novo izdanje” s napomenom što se promijenilo i više ne zahtijeva novu verziju aplikacije.
- Neobvezna obavijest da je izašao novi popis. Zadano je isključena i pita jednom. Uključivanje znači da aplikacija preuzima jednu malu datoteku najviše jednom dnevno, a [stranica o privatnosti](/hr/privacy/) to će navesti. Bez toga se ništa ne kontaktira dok ne pritisnete gumb za ažuriranje.

**MCP poslužitelj izlazi iz eksperimentalne faze.** `delistd mcp` postaje stabilan kad je zaključan testom i izdrži jedno izdanje: test sučelja i test prenosivosti shema učvršćuju nazive alata, argumente i sheme, a CI zadatak ga provjerava drugim klijentom. Do tada je izvan ugovora.

## Nije planirano

- **Hostirana verzija.** Nema računa, sinkronizacije ni telemetrije, a projekt nikada ne prima vaše podatke. Usluga koja bi čuvala vaše podatke to bi narušila, pa Delistd ostaje nešto što pokrećete sami.
- **Sve što samo kontaktira projekt.** Jedina neobvezna odlazna provjera na planu je gore navedena obavijest o popisu posrednika, a prema zadanim je postavkama isključena.

## Razmatra se

- **Dizajnerski sustav.** Dokumentiran skup komponenti i tokena, stranica sa stilskim vodičem koja prikazuje svaku u svim stanjima i provjera pristupačnosti u CI-ju. Sučelje već ima dijelove; ovo bi ih zapisalo i održavalo dosljednima.
- **Postavke sučelja.** Više izbora o tome kako sučelje izgleda i ponaša se. Koji, još je otvoreno; recite nam u Discussions.
- **Mac App Store, iPhone i iPad.** Istražuje se. Mac aplikacija u izoliranom okruženju oko web sučelja mogla bi ograničiti automatizaciju preglednika i zakazana pokretanja. iPhone i iPad su teži: iOS ne dopušta aplikaciji da radi u pozadini onako kako Delistd nadzire vaš sandučić, pa bi to bila druga aplikacija, a ne prijenos. Za sada je to istraživanje. Najprije dolaze potpisana i notarizirana preuzimanja izvan trgovine; sama trgovina ostaje istraživanje.

## Nedavno objavljeno

- Pisma za Ujedinjeno Kraljevstvo i Hong Kong, tako da svaka od 19 zemalja s lokalnim zakonom o zaštiti podataka dobije pismo za svoj zakon (3.7).
- Pismo podsjetnik kada posrednik nije odgovorio do roka, uključujući tursku verziju za KVKK, i mogućnost slanja samo vašeg imena, e-pošte i zemlje.
- Odgovori s druge domene ili s poddomene samog posrednika povezuju se s pravim zahtjevom. Odgovori koji ne odgovaraju ničemu prikazuju se na popisu, pa ih možete ručno pridružiti posredniku, u aplikaciji i putem MCP-a.
- Više britanskih posrednika, još tri tijela (Indonezija, Tajvan, Hong Kong) i upozorenja o pritužbama, na primjer turska i japanska pravila podnošenja, na vašem jeziku.
- Provjera rasporeda u CI-ju koja učitava web-mjesto i aplikaciju na svih 35 jezika i pada kod odsječenog ili preljevnog teksta.
- Odgovori koji traže mobilni oglasni ID označavaju se, a možete odgovoriti bez slanja bilo kome drugome (3.5).
- Popis za brisanje računa s poveznicom na stranicu za brisanje svake usluge.
- [Interaktivni demo](/try/hr/) s izmišljenim podacima, na 35 jezika.
