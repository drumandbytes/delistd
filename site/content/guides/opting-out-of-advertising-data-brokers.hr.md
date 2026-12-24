---
title: "Odjava iz baza oglašivačkih posrednika podataka"
description: "Dugi rep posrednika za oglašavanje i dopunu podataka koji kupuju i prodaju ID-ove vaših uređaja i kontaktne podatke te zašto jedna dobro napisana poruka pokriva većinu njih."
---

Većina tvrtki u [imeniku posrednika](/hr/brokers/) nisu stranice za pretragu
osoba, nego **posrednici za oglašavanje i dopunu podataka**: kupuju, obogaćuju i
preprodaju marketinške profile (interese, namjeru kupnje, približnu lokaciju,
obilježja kućanstva) oglašivačima i drugim tvrtkama koje trguju podacima.

Rijetko imaju uglađenu stranicu "ukloni me". No vrijede isti zakoni, a ista
poruka djeluje na gotovo sve njih.

## Pristup

Svakom pošaljite zahtjev za brisanje prema GDPR-u (EU/EGP) ili zahtjev za
brisanje prema CCPA-u (Kalifornija). Delistd to radi skupno: za to služi
`delistd send`, a možete ih poslati i ručno pomoću `delistd draft` /
`delistd send --manual`.

Ako za nekog posrednika Delistd nema ispravnu e-adresu, potražite na web-stranici
tvrtke stranicu o privatnosti ili "your privacy choices"; oglašivačke tvrtke na
koje se odnose zakoni američkih saveznih država sve ih češće imaju.

## Što očekivati

- Mnogi uopće neće odgovoriti, ali su svejedno dužni postupiti.
- Neki će reći da vas "ne prepoznaju" jer se oslanjaju na kolačiće ili ID-ove
  uređaja, a ne na vaše ime. Ako ne nosite njihove identifikatore za praćenje
  (npr. blokirate kolačiće trećih strana), doista možda nema ničega povezanog s
  vašim imenom, no zahtjev ih ipak prisiljava da provjere.
- Poneki će tražiti da upotrijebite određeni obrazac. Slijedite ga.

## Identifikatori uređaja i oglašavanja {#device-ids}

Neke oglašivačke tvrtke Vaš telefon, televizor ili preglednik poznaju uglavnom po identifikacijskom broju. Ne navode da pohranjuju Vaše ime ili adresu e-pošte, pa im Delistd ne šalje e-poštu. Morate djelovati sa samog uređaja, ovim redoslijedom.

1. Da bi se podaci izbrisali, najprije na dotičnom uređaju ili pregledniku otvorite poveznicu tvrtke u nastavku. Njezin obrazac ondje čita identifikator ili traži da upišete svoj oglašivački ID.
2. Zatim zaustavite daljnje praćenje. iPhone: Postavke → Privatnost i sigurnost → Praćenje, isključite „Dozvoli aplikacijama da traže praćenje“. Android: Postavke → Privatnost → Oglasi, izbrišite oglašivački ID.
3. Na pametnom televizoru isključite personalizaciju oglasa i podatke o gledanju. U pregledniku blokirajte kolačiće trećih strana i izbrišite postojeće.

Ako najprije izbrišete ID ili kolačiće, tvrtka možda više neće moći pronaći stare podatke. Neke tvrtke nude samo isključivanje, a ne brisanje.

### Tvrtke

{{< device-id-vendors >}}
