---
title: "Model sigurnosti i privatnosti"
description: "Što Delistd pohranjuje, što napušta vaše računalo, kako su zaštićene lozinke e-pošte i koje se provjere primjenjuju na odgovore posrednika, poveznice i ažuriranja popisa."
---

Ovaj prijevod služi radi lakšeg razumijevanja; mjerodavna je engleska verzija.

Delistd radi na vašem računalu. Ova stranica opisuje što čuva, što šalje i kako postupa s ulaznim podacima kojima ne može vjerovati. Opisane provjere nalaze se u kodu.

## Što napušta vaše računalo

- Zahtjevi za brisanje šalju se s vašeg računa e-pošte posrednicima. Delistd čita odgovore prijavom u vaš poštanski sandučić. Ako uključite kopije (zadano isključene), svaka e-poruka šalje se i na vašu vlastitu adresu.
- Obrasci za odjavu i poveznice za potvrdu otvaraju se na web-stranici samog posrednika.
- GitHub prima zahtjev za javni popis posrednika kada zatražite ažuriranje. Nijedan vaš podatak se ne šalje. Ako uključite obavijest o novim popisima (zadano je isključena), Delistd pita i jednom dnevno. Upit može poslati i AI asistent povezan s Delistdom.
- Računi Outlook.com prijavljuju se izravno kod Microsofta.
- Ništa se ne šalje projektu Delistd. Nema računa, sinkronizacije ni telemetrije.

## Što se pohranjuje

Vaš profil, postavke i povijest datoteke su u `~/.delistd`. Konfiguracijsku datoteku može čitati samo vaš korisnik. Lozinke e-pošte šifriraju se ključem vezanim uz vaše računalo i korisnika, pa kopirana datoteka drugdje ne radi. Možete dodati zaporku; nakon toga se lozinke ne mogu dešifrirati bez nje, a ako je zaboravite, oporavka nema. Vaše oznake na kontrolnom popisu za brisanje računa spremaju se u bazu povijesti, nikada u konfiguracijsku datoteku.

## Web-sučelje

Sluša samo na localhostu i nema prijavu. Odbija zahtjeve za druge nazive hostova i zahtjeve koje su pokrenule druge web-stranice. Ako ga pokrećete u spremniku, objavite port samo na `127.0.0.1`.

## Odgovorima se ne vjeruje

- Odgovor koji zvuči kao „gotovo” ili „ne raspolažemo vašim podacima” mijenja status zahtjeva samo ako je primateljev poslužitelj e-pošte jamčio za pošiljatelja (uspješan DMARC ili DKIM rezultat) ili odgovor citira poruku koju ste poslali. Inače se čuva da ga pročitate i označava za pregled.
- Obavijest o nedostavljenoj poruci bez takvog dokaza nikada se ne koristi za automatsko uklanjanje adrese posrednika.
- Kod više profila na jednom sandučiću odgovor se pohranjuje pod profil čiju poruku citira.
- Poveznice za potvrdu otvaraju se samo ako koriste `https`, upućuju na domenu posrednika pošiljatelja i pri svakom preusmjeravanju ostaju na njoj. Obrasci se popunjavaju samo na `https` stranicama samog posrednika.

## Popis posrednika

Ažuriranja su potpisana. Delistd odbija popise koji nisu potpisani njegovim ključem i ta se provjera ne može isključiti. Popis određuje kamo se šalju vaši podaci. Ažuriranje se provjerava prije nego išta zamijeni, a Delistd odbija ažuriranje u kojem je više od 20 % postojećih posrednika promijenilo adresu e-pošte, poveznicu za odjavu ili web-stranicu (ili je dodano ili uklonjeno), osim ako navedete `--force`. Nakon nadogradnje Delistda popis ugrađen u novu verziju ima prednost pred starijim preuzimanjem dok ponovno ne ažurirate.

## Ograničenja slanja

Dnevno ograničenje (zadano 450) računa se za cijeli sandučić: dijele ga profili koji šalju s istog računa, kao i e-poruke o brisanju računa. Delistd staje nakon tri uzastopne neuspjele provjere autentičnosti.

Sve pojedinosti nalaze se u [sigurnosnoj dokumentaciji](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Za prijavu problema otvorite [issue na GitHubu](https://github.com/drumandbytes/delistd/issues) ili pišite na {{< param supportEmail >}}.

## Prijava ranjivosti

Za sigurnosnu ranjivost nemojte otvarati javni issue. Koristite [privatnu prijavu ranjivosti](https://github.com/drumandbytes/delistd/security/advisories/new) na GitHubu ili pišite na contact@drumandbytes.com. Potvrdu primitka dobivate u roku od 5 radnih dana, a prvu procjenu u roku od 10. Zasluga za prijavu navodi se u bilješkama o izdanju. Cjelovita politika je u [sigurnosnoj politici Drumandbytesa](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Nikada ne prilažite lozinku ni token.
