---
title: "Privatnost"
description: "Što ova web-stranica prikuplja (bez kolačića, zbirni brojevi posjeta), što alat Delistd na vašem računalu ne prikuplja (ništa o vašoj upotrebi ne dolazi do nas) i što Drumandbytes OÜ zadržava kada zatražite plaćenu pomoć pri postavljanju."
---

Ovaj prijevod služi radi lakšeg razumijevanja; mjerodavna je engleska verzija.

Pod ovim imenom žive tri različite stvari s vrlo različitim odgovorima: alat i ova web-stranica, koji prikupljaju gotovo ništa, te neobvezna plaćena usluga postavljanja, koja doista zadržava neke vaše podatke.

## Alat

Delistd radi na vašem vlastitom računalu. Vaš profil, posrednici kojima ste pisali i svaki primljeni odgovor ostaju u lokalnoj bazi podataka na tom računalu. Zahtjevi za uklanjanje idu izravno s vašeg poštanskog računa posredniku.

Ništa se ne šalje nama. Nema računa, sinkronizacije ni telemetrije, a nijedan naš poslužitelj nije na putu. Ne bismo vam mogli reći koliko ljudi koristi Delistd niti kojim su posrednicima pisali jer ništa od toga nikad ne primamo.

To proizlazi iz načina na koji je alat izgrađen i možete to provjeriti u izvornom kodu.

### Što napušta vaše računalo

Ovo su jedine veze koje Delistd uspostavlja. Svaka je vidljiva u izvornom kodu.

| Kamo | Što prima | Kada |
| --- | --- | --- |
| Vaš pružatelj e-pošte | Zahtjevi za brisanje koje šaljete (SMTP) i prijava za čitanje odgovora (IMAP). Ako uključite kopije (zadano isključene), svaka e-poruka šalje se i na vašu vlastitu adresu | Kada šaljete ili tražite odgovore |
| Posrednici podataka | Sam zahtjev: vaše ime i podaci koje ste unijeli, e-poštom iz vašeg sandučića. Obrasci za odjavu i poveznice za potvrdu otvaraju se na web-stranici posrednika | Kada šaljete, ispunjavate obrazac ili potvrđujete poveznicu |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Preuzimanje javnog popisa posrednika. Nijedan vaš podatak; zahtjev navodi samo `delistd-update-brokers` | Samo kada pokrenete `delistd update` ili pritisnete gumb u Postavkama. Ako uključite obavijest o novim popisima (zadano je isključena), Delistd pita i jednom dnevno. Upit može poslati i AI asistent povezan s Delistdom. |
| Microsoft | Prijava, za račune Outlook.com, Hotmail i Live | Pri prijavi i kada se token obnavlja |
| Vaš AI asistent | Ono što alati vraćaju, ako pokrenete `delistd mcp` i odobrite skupinu | Samo dok `delistd mcp` radi |

Ništa se drugo ne kontaktira. Delistd ne provjerava ima li novih verzija, ne učitava fontove ni skripte s drugih stranica i ne šalje izvješća o rušenju. [Model sigurnosti i privatnosti](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) navodi gdje se svaka od ovih točaka provodi u kodu.

### Prijava u Outlook.com

Microsoft za račune Outlook.com, Hotmail i Live prihvaća samo OAuth. Ako koristite tu prijavu, Delistd odobravate na Microsoftovoj vlastitoj stranici, a vaše računalo komunicira izravno s Microsoftom. Prijava (token za osvježavanje) pohranjuje se na vašem računalu, šifrirana poput lozinke, i koristi se samo za slanje vaših zahtjeva i čitanje odgovora. Drumandbytes je aplikaciju "Delistd" registrirao kod Microsofta, ali ne prima nikakve tokene, poštu ni popis tko se prijavio. Microsoft, kao pružatelj vašeg računa, obrađuje prijavu prema vlastitim uvjetima privatnosti. Microsoft na svojoj stranici za odobrenje prikazuje aplikaciju kao aplikaciju provjerenog izdavača (Drumandbytes OÜ). Delistd možete opozvati u bilo kojem trenutku u dozvolama aplikacija svog Microsoftova računa.

## Ova web-stranica

Stranica se sastoji od statičnih stranica koje poslužuje Cloudflare Pages. Cloudflare stoji ispred nje i vodi dvije vrste zbirnih brojeva:

- Prikazi stranica (Cloudflare Web Analytics): koje se stranice posjećuju, otprilike koliko puta, i stranice s kojih posjeti dolaze.
- Upućivanja: koja je stranica ili poveznica dovela posjet: naziv stranice koja upućuje (ili kratka oznaka koju dodajemo vlastitim poveznicama) i putanja stranice, bez upitnog niza. Čuva se tri mjeseca.

Nijedno ne postavlja kolačiće, ne koristi međustranični identifikator niti pohranjuje vašu IP adresu. Nemamo načina da vas u njima izdvojimo, zbog čega nema ni natpisa o kolačićima koji biste morali klikom odobriti.

Jedan izvršitelj obrade sudjeluje u posluživanju ove stranice:

| Tko | Što vidi | Zašto |
| --- | --- | --- |
| Cloudflare | Vašu IP adresu i zaglavlja zahtjeva, kao i svaki web-poslužitelj | Posluživanje stranice, zbirni brojevi posjetitelja |

## Plaćeno postavljanje i podrška

Alat i ova web-stranica nikad ne vide vaše vjerodajnice ni odgovore posrednika. Ako od [Drumandbytes OÜ](/hr/support/) zatražite ponudu ili platite pomoć pri postavljanju, to je zaseban odnos, a Drumandbytes OÜ (Estonija, podaci niže) voditelj je obrade svega što on uključuje.

Što od vas prikupljamo: vaše ime i e-adresu, ono što nam kažete o svom postavljanju (operacijski sustav, zemlja, pružatelj e-pošte), odabrani termin i podatke za naplatu na računu. Te nam podatke morate dati da bismo mogli dati ponudu i obaviti posao.

| Što | Zašto | Koliko dugo |
| --- | --- | --- |
| Ime, e-adresa i ono što ste nam napisali | Da vam odgovorimo, damo ponudu i obavimo posao | Dok je upit ili posao otvoren; ako ne postanete kupac, briše se |
| Korespondencija s kupcima | Da vam pružimo podršku i riješimo eventualni zahtjev | Do tri godine nakon posla, zatim se briše |
| Podaci za naplatu na računu | Da vam naplatimo i ispunimo računovodstvene obveze | Sedam godina, kako zahtijeva estonski Zakon o računovodstvu |

Sesije postavljanja uživo ne snimaju se. Tijekom sesije možemo vidjeti vaš zaslon, na kojem se mogu vidjeti vaš profil ili odgovori posrednika, ali ništa od toga ne zadržavamo. Lozinku sandučića upisujete na svom računalu; mi je nikada ne primamo, ne zapisujemo niti poslije zadržavamo bilo kakav pristup vašem računalu.

Tko još to obrađuje: za ovo koristimo nekoliko pružatelja usluga koji postupaju prema našim uputama:

| Tko | Što obrađuje | Zašto |
| --- | --- | --- |
| Stripe | Vaše podatke o plaćanju i račun | Naplata, potvrde i eventualni porez |
| Naš pružatelj e-pošte | Vaše poruke nama i od nas | Odgovaranje vama |

Neki od ovih pružatelja mogu obrađivati podatke izvan EGP-a. Kada to čine, oslanjaju se na zaštitne mjere koje zakon priznaje, poput odluke o primjerenosti ili standardnih ugovornih klauzula. Vaše podatke ne prodajemo niti ih koristimo za marketing i o vama ne donosimo automatizirane odluke.

[Uvjeti plaćenog postavljanja](/support/terms/) pokrivaju ostalo.

## Pravna osnova

Zbirna analitika bez kolačića na javnoj stranici: legitimni interes, članak
6. stavak 1. točka (f) GDPR-a. Znati otprilike koliko ljudi pronalazi projekt
razmjerno je i ne može nikoga identificirati.

Plaćeno postavljanje i podrška: poduzimanje radnji koje tražite prije sklapanja
ugovora i izvršenje ugovora (članak 6. stavak 1. točka (b)) te čuvanje računa jer
to zakon zahtijeva (članak 6. stavak 1. točka (c)).

## Vaša prava

O vama s ove web-stranice ne držimo nikakve osobne podatke; ne pohranjuje se ništa
osim zbirnih brojeva i onoga što gore navedeni izvršitelji obrade čuvaju u
vlastitim zapisnicima. Zato nema ničega vašeg što bismo mogli izvesti ili
izbrisati.

Ako ste nam pisali ili ste bili kupac, možete tražiti da vam kažemo što držimo,
da se ispravi ili izbriše, da ograničimo način korištenja, da ga primite u
upotrebljivom formatu ili da prigovorite našem korištenju. Brisanje ne obuhvaća
račune koje po zakonu moramo čuvati. Ondje gdje se oslanjamo na vašu privolu,
možete je povući u bilo kojem trenutku. Pišite na <privacy@drumandbytes.com> i
odgovaramo u roku od mjesec dana.

Ako koristite alat, podaci su na vašem računalu, pod vašom kontrolom. Izbrišite
bazu podataka i nestali su.

## Tko je odgovoran

Delistd vodi Drumandbytes OÜ (registarski kod 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estonija. Pišite na <privacy@drumandbytes.com> o svemu na ovoj
stranici, uključujući bilo koje od gore navedenih prava.

Sve možete iznijeti i javno kao
[GitHub issue](https://github.com/drumandbytes/delistd/issues/new).

Ako smatrate da smo pogriješili, možete podnijeti pritužbu estonskoj Inspekciji za zaštitu
podataka (Andmekaitse Inspektsioon, <https://www.aki.ee>) ili, ako ste drugdje u
EU-u ili EGP-u, svom nacionalnom tijelu za zaštitu podataka; vidi [Tijela za zaštitu privatnosti](/hr/authorities/).
