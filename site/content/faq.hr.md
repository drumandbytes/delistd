---
title: "Pitanja i odgovori"
description: "Jasni odgovori o Delistdu: što radi, što traži od vas, kamo idu vaši podaci, što očekivati od posrednika i što pripremiti za plaćenu sesiju postavljanja."
---

## Osnove

### Što Delistd radi?

Šalje zahtjeve za uklanjanje podataka posrednicima s popisa, s vašeg vlastitog računa e-pošte, formulirane prema mjestu u kojem živite (članak 17. GDPR-a za EU, UK i EGP; CCPA za Kaliforniju). Čita odgovore, razvrstava ih i kaže vam koji od vas nešto traže. Vodi evidenciju o tome što je i kada poslano.

### Je li doista besplatan?

Da. Alat, popis posrednika i dokumentacija licencirani su licencijom MIT. [Plaćena pomoć pri postavljanju](/hr/support/) postoji za one koji to radije ne bi radili sami, a ništa u alatu nije zadržano za kupce.

### Kamo idu moji podaci?

Vaši podaci ostaju na vašem računalu dok ih ne pošaljete posredniku. Zahtjevi idu s vašeg računa e-pošte posrednicima. Ništa ne odlazi projektu Delistd: nema računa, sinkronizacije ni telemetrije. Pojedinosti su na [stranici o privatnosti](/hr/privacy/).

### Moram li biti tehnički potkovan?

Ne. [Vodič korak po korak](/docs/) napisan je za ljude koji nikad nisu koristili naredbeni redak i traje oko 15 minuta. Ako biste radije da je netko s vama, pogledajte [plaćeno postavljanje](/hr/support/).

## Što je potrebno

### Što mi je potrebno?

Računalo s macOS-om, Windowsima ili Linuxom (nije aplikacija za telefon), e-adresa s koje ćete slati te vaše ime i, idealno, poštanska adresa, jer posrednici pomoću njih povezuju zahtjeve sa zapisima.

### Zašto lozinka za aplikaciju, a ne moja uobičajena lozinka?

Lozinka za aplikaciju zasebna je lozinka od 16 znakova koju vaš pružatelj usluge izrađuje za jednu aplikaciju. Može samo slati i čitati poštu, a možete je izbrisati u bilo kojem trenutku. Vaša prava lozinka nikada se ne daje Delistdu. Gmail, iCloud i Fastmail rade na taj način; Outlook.com, Hotmail i Live koriste Microsoftovu prijavu; Proton Mail zahtijeva svoju aplikaciju Bridge.

### Trebam li upotrijebiti svoju glavnu e-adresu?

Možete, ali zasebna adresa za zahtjeve za uklanjanje drži odgovore i eventualni novi spam podalje od glavnog sandučića. Preporučujemo je i, ako želite, izrađujemo je zajedno s vama na sesiji postavljanja.

### Ne želim nijednom alatu dati pristup svojoj e-pošti.

Onda upotrijebite opciju "pošaljite ih sami". Delistd priprema svaku poruku, a vi je šaljete iz vlastite aplikacije za poštu i zatim je označite kao poslanu. Sporije je, zbog čega mnogi ljudi nekoliko poruka pošalju ručno, a ostalo prepuste Delistdu.

## Što očekivati

### Hoće li posrednici izbrisati sve?

Ne svi i nitko ne može obećati da hoće. Neki djeluju brzo, neki traže obrazac ili osobnu iskaznicu, neki nikad ne odgovore. Delistd bilježi što je svaki odgovorio i ponovno šalje prema rasporedu jer posrednici ljude ponovno unose u baze. Ako posrednik ignorira rok, izvješće o izvozu vaš je dokaz za pritužbu tijelu za zaštitu podataka. Pogledajte [kada vas posrednik ignorira](/hr/guides/when-a-broker-ignores-you/).

### Koliko dugo traje?

Prema GDPR-u posrednik mora odgovoriti u roku od mjesec dana, što se u složenim slučajevima može produljiti. Kalifornijski zakon dopušta 45 dana. Odgovori stižu tjednima, pa računajte na ponovno slanje.

### Pronalazi li Delistd gdje se nalaze moji podaci?

Ne. Šalje zahtjeve posrednicima sa svog popisa koji odgovaraju vašoj zemlji i postavkama. Ne pretražuje web za vašim podacima i ne zna koji ih posrednici imaju. Mnogi će stoga odgovoriti da nemaju ništa, a svaki od njih tada je vidio podatke u vašem pismu. Prije prvog slanja pokazuje o koliko je tvrtki riječ i omogućuje vam da suzite odabir. Ne može provjeriti je li posrednik doista nešto izbrisao, može samo zabilježiti njegov odgovor.

## Popis i pisma

### Koliko je posrednika na popisu?

Više od 1400. Kad je odabran cijeli popis, Delistd šalje e-poštu na više od 800 njih i daje poveznice na obrasce za odjavu za još više od 200, koje ispunjavate sami. Većina ostalih obrađuje samo druge zemlje ili poznaje ljude samo po kolačiću ili ID-u uređaja, pa zahtjev s imenom ne pronalazi ništa. Manji, ručno provjeren popis s više od 300 posrednika dostupan je putem `send --list verified`. [Imenik posrednika](/hr/brokers/) prikazuje sve.

### Koje se pismo šalje?

Ono za vašu zemlju: pismo prema GDPR-u za EU, EGP i UK, a inače predložak koji odaberete. Kalifornija i Colorado imaju vlastita pisma (CCPA i Colorado Privacy Act), a svaka od 20 zemalja s lokalnim zakonom o zaštiti podataka, od Brazila, Meksika i Argentine do Japana, Turske, Saudijske Arabije i Singapura, dobiva pismo prema vlastitom zakonu. Pogledajte [pisma i tijela](/templates/).

### Koje jezike podržava?

Sučelje je dostupno na 35 jezika. Pisma prema GDPR-u šalju se na jeziku posrednika ako prijevod postoji (24 jezika, uključujući engleski), a pritužbe se pišu na 24 jezika. Pogledajte [jezike](/languages/).

### Kome se žalim ako me posrednik ignorira?

Svom tijelu za zaštitu podataka. Delistd ih navodi 61 širom svijeta, a `delistd export` i `delistd complaint` koriste ono za vašu zemlju. Pogledajte [kada vas posrednik ignorira](/hr/guides/when-a-broker-ignores-you/).

### Mogu li vjerovati odgovoru koji kaže da su moji podaci izbrisani?

Samo onoliko koliko se pošiljatelj može provjeriti. Odgovoru koji tvrdi da je brisanje uspjelo ili da „ne čuvamo podatke” vjeruje se toliko da promijeni vaš status samo ako je poslužitelj koji je primio poruku jamčio za pošiljatelja ili ako odgovor citira vašu poruku. Inače ga Delistd sprema, označava da ga pročitate i ne dira status. Ne može ni potvrditi da je posrednik doista nešto izbrisao.

### Postoji li ograničenje broja e-poruka koje šalje?

Da. Zadano je 450 u pomičnom razdoblju od 24 sata, a računa se za cijeli sandučić, pa ga dva profila koja šalju s istog računa dijele. Posrednici kojima razdoblje čekanja još traje preskaču se (31 dan ako nisu odgovorili, 180 ako su potvrdili brisanje ili ne čuvaju podatke), a ponovno pokretanje `delistd send` nastavlja ondje gdje je stalo.

### Zašto je ažuriranje popisa odbijeno?

Ažuriranje popisa posrednika u kojem je više od 20 % unosa promijenilo e-adresu, poveznicu za odjavu ili web-stranicu, ili je dodano ili uklonjeno, odbija se jer popis određuje kamo se šalju vaši osobni podaci. Ako to očekujete (veliko legitimno ažuriranje također se računa), pokrenite `delistd update --force`; gumb u web-sučelju nikad ne forsira.

## Računi koje brišete sami

### Briše li Delistd moj račun na Facebooku, Amazonu ili Spotifyju?

Ne. Te usluge ne primaju e-poruke za uklanjanje. [Popis za brisanje računa](/accounts/) sadrži 1589 usluga sa stranicom na kojoj brišete račun ili tražite brisanje svojih podataka, po kategoriji i zemlji. Svaku poveznicu otvarate sami.

### Može li umjesto mene poslati e-poruku usluzi?

Za deset usluga čija vlastita stranica kaže da zahtjev treba poslati e-poštom, da, ali samo ako to uključite (Postavke, Popis računa), samo za račune koje ste označili kao svoje i tek nakon što pročitate i pošaljete nacrt. Adresa je zadana popisom, usluga dobiva najviše jednu e-poruku u 25 dana, a automatizacija ih nikad ne šalje. Odgovori se povezuju s računom i ondje prikazuju.

### Što se događa s tim odgovorima u mojem sandučiću?

Birate sami: spremite ih u mapu Delistd (zadano), označite ih kao pročitane, označite ih oznakom u Gmailu i ostavite u pristigloj pošti ili ih ostavite kakvi jesu.

## Sigurnost

### Je li sigurno ostaviti web-sučelje pokrenuto?

Sluša samo na localhostu i nema prijavu, pa neka tako i ostane. Lozinke e-pošte šifrirane su ključem vezanim uz vaše računalo i mogu se zaključati zaporkom. [Stranica o sigurnosti](/hr/security/) objašnjava što se pohranjuje i što radi svaka provjera.

## Plaćene sesije postavljanja

### Što trebam pripremiti za sesiju?

- Računalo na koje možete instalirati softver (macOS, Linux ili Windows).
- Račun e-pošte koji ste voljni posvetiti zahtjevima za uklanjanje ili ga izradimo zajedno.
- Telefon, ako vaš pružatelj e-pošte pri prijavi šalje kôd.
- Vaše ime i poštansku adresu koju želite da posrednici koriste.

Ne trebaju vam osobna isprava ni tehničko znanje.

### Što vidite i što zadržavate?

Tijekom sesije možemo vidjeti vaš zaslon. Ništa se ne snima. Lozinku sandučića upisujete sami na svom računalu, mi je nikada ne primamo niti poslije zadržavamo bilo kakav pristup.

### Kako rezervirati, platiti i promijeniti rezervaciju?

Dobivate ponudu s konačnom cijenom, zatim se e-poštom dogovorimo o terminu, a vi plaćate karticom. Termini se nude najmanje 24 sata unaprijed. Sve ranije moguće je samo uz dogovor, uz dodatnih 10 €. Sesiju možete besplatno premjestiti uz najavu 24 sata ranije. Cijeli tekst nalazi se u [uvjetima](/support/terms/).

### Nudite li hostiranu verziju?

Ne. Hostirana kopija značila bi da čuvamo vaše vjerodajnice za sandučić i vaše osobne podatke, pa alat radi na vašem računalu.

Nedostaje li nešto na ovoj stranici ili želite reći koju riječ o tome kako vam je Delistd poslužio? Upotrijebite [obrazac za povratne informacije na GitHubu](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) ili samo pišite na [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) ako ne koristite GitHub.
