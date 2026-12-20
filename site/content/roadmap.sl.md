---
title: "Načrt razvoja"
description: "Na čem Delistd dela naprej, kaj se preudarja in kaj je že izšlo. Teme brez datumov."
---

To je seznam namer brez datumov in nič od tega ni obljuba. Zajema, kaj projekt namerava početi in česa ne, približno v prihodnjem letu. Kar je že izšlo, je v [dnevniku sprememb](/changelog/). Ideje in glasovi so dobrodošli v [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Naslednje: različica 4.0

Večja izdaja, ker bosta obe točki spodaj postali del [pogodbe o stabilnosti](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**Seznam posrednikov kot podatkovna izdaja.** Danes je seznam datoteka YAML, ki se prenese z glavne veje. Načrt:

- Seznam posrednikov, kontrolni seznam za brisanje računov in seznam organov za varstvo podatkov se bodo objavljali kot datirane, različicirane, podpisane izdaje. YAML ostane vir, ki ga urejajo sodelavci; CI iz njega sestavi kompakten paket.
- Posodobitev postane „prenesi novo izdajo“ z opombo o spremembah in ne potrebuje več nove različice aplikacije.
- Neobvezno obvestilo, da je izšel nov seznam. Privzeto je izklopljeno in vpraša enkrat. Vklop pomeni, da aplikacija prenese eno majhno datoteko največ enkrat na dan, [stran o zasebnosti](/sl/privacy/) pa bo to navedla. Brez njega se nič ne kontaktira, dokler ne pritisnete gumba za posodobitev.

**Strežnik MCP ni več eksperimentalen.** `delistd mcp` postane stabilen, ko ga zaklene test in zdrži eno izdajo: test vmesnika in test prenosljivosti shem utrdita imena orodij, argumente in sheme, naloga CI pa ga preveri z drugim odjemalcem. Do takrat je zunaj pogodbe.

## Ni v načrtu

- **Gostovana različica.** Ni računa, sinhronizacije ali telemetrije, projekt pa nikoli ne prejme vaših podatkov. Storitev, ki bi hranila vaše podatke, bi to kršila, zato Delistd ostaja nekaj, kar poganjate sami.
- **Vse, kar samo vzpostavi stik s projektom.** Edino izbirno odhodno preverjanje na načrtu je zgoraj omenjeno obvestilo o seznamu posrednikov in je privzeto izklopljeno.

## V preudarku

- **Oblikovalski sistem.** Dokumentiran nabor komponent in žetonov, stran s slogovnim vodnikom, ki vsako prikaže v vseh stanjih, in preverjanje dostopnosti v CI. Vmesnik ima dele že zdaj; to bi jih zapisalo in ohranjalo skladne.
- **Nastavitve vmesnika.** Več izbir o videzu in obnašanju vmesnika. Katere, je odprto; povejte nam v Discussions.
- **Mac App Store, iPhone in iPad.** Raziskujemo. Aplikacija za Mac v peskovniku okoli spletnega vmesnika lahko omeji avtomatizacijo brskalnika in načrtovane zagone. iPhone in iPad sta težja: iOS ne dovoli, da aplikacija teče v ozadju tako, kot Delistd spremlja vaš nabiralnik, zato bi bila to druga aplikacija, ne prenos. Zaenkrat je to raziskava. Najprej pridejo podpisani in notarizirani prenosi zunaj trgovine; sama trgovina ostaja raziskava.

## Nedavno izšlo

- Pisma za Združeno kraljestvo in Hongkong, tako da vsaka od 19 držav z lokalnim zakonom o varstvu podatkov dobi pismo za svoj zakon (3.7).
- Opomnik, ko posrednik do roka ni odgovoril, tudi v turški različici za KVKK, in možnost pošiljanja samo vašega imena, e-pošte in države.
- Odgovori iz druge domene ali iz poddomene posrednika samega se povežejo s pravo zahtevo. Odgovori, ki ne ustrezajo ničemur, so navedeni na seznamu, da jih lahko ročno uvrstite k posredniku, v aplikaciji in prek MCP.
- Več britanskih posrednikov, še trije organi (Indonezija, Tajvan, Hongkong) in opozorila o pritožbah, na primer turška in japonska pravila vložitve, v vašem jeziku.
- Preverjanje postavitve v CI, ki naloži spletno mesto in aplikacijo v vseh 35 jezikih in spodleti pri odrezanem ali prelivajočem se besedilu.
- Odgovori, ki zahtevajo mobilni oglaševalski ID, so označeni, odgovorite pa lahko, ne da bi ga poslali komurkoli drugemu (3.5).
- Kontrolni seznam za brisanje računov s povezavo na stran za izbris vsake storitve.
- [Interaktivni demo](/try/sl/) z izmišljenimi podatki v 35 jezikih.
