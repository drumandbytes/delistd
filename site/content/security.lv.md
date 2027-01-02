---
title: "Drošības un privātuma modelis"
description: "Ko Delistd glabā, kas atstāj jūsu datoru, kā tiek aizsargātas e-pasta paroles un kādas pārbaudes tiek piemērotas brokeru atbildēm, saitēm un saraksta atjauninājumiem."
---

*Šis ir tulkojums ērtības labad; noteicošā ir versija angļu valodā.*

Delistd darbojas jūsu pašu datorā. Šī lapa izskaidro, ko tas glabā, ko sūta un kā izturas pret ievaddatiem, kuriem tas nevar uzticēties. Aprakstītās pārbaudes ir kodā.

## Kas atstāj jūsu datoru

- Dzēšanas pieprasījumi no jūsu e-pasta konta tiek nosūtīti brokeriem. Delistd lasa atbildes, pieslēdzoties jūsu pašu pastkastei. Ja ieslēdzat kopijas (pēc noklusējuma izslēgtas), katrs e-pasts tiek nosūtīts arī uz jūsu pašu adresi.
- Atteikšanās veidlapas un apstiprinājuma saites tiek atvērtas paša brokera tīmekļa vietnē.
- GitHub saņem pieprasījumu pēc publiskā brokeru saraksta, kad pieprasāt atjauninājumu. Neviena jūsu informācija netiek nosūtīta. Ja ieslēgsiet paziņojumu par jauniem sarakstiem (pēc noklusējuma izslēgts), Delistd vaicās arī reizi dienā. Vaicāt var arī ar Delistd savienots MI asistents.
- Outlook.com konti pierakstās tieši pie Microsoft.
- Delistd projektam netiek nosūtīts nekas. Nav konta, sinhronizācijas vai telemetrijas.

## Kas tiek glabāts

Jūsu profils, iestatījumi un vēsture ir faili mapē `~/.delistd`. Konfigurācijas failu var lasīt tikai jūs. E-pasta paroles tiek šifrētas ar atslēgu, kas piesaistīta jūsu datoram un lietotājam, tāpēc nokopēts fails citur nedarbojas. Varat pievienot paroles frāzi; pēc tam paroles bez tās nevar atšifrēt, un, ja to aizmirsīsit, atkopšanas nav. Jūsu atzīmes kontu dzēšanas kontrolsarakstā tiek glabātas vēstures datubāzē, nevis konfigurācijas failā.

## Tīmekļa saskarne

Tā klausās tikai localhost un tai nav pieteikšanās. Tā noraida pieprasījumus citiem resursdatoru nosaukumiem un pieprasījumus, ko sākušas citas vietnes. Ja to darbināt konteinerā, publicējiet portu tikai uz `127.0.0.1`.

## Atbildēm neuzticas

- Atbilde, kas skan kā „izdarīts” vai „mums nav datu par jums”, maina pieprasījuma statusu tikai tad, ja saņēmēja pasta serveris galvoja par sūtītāju (sekmīgs DMARC vai DKIM rezultāts) vai atbilde citē jūsu nosūtīto vēstuli. Pretējā gadījumā tā tiek saglabāta, lai jūs to varētu izlasīt, un atzīmēta pārskatīšanai.
- Paziņojums par nepiegādātu vēstuli bez šāda pierādījuma nekad netiek izmantots, lai automātiski noņemtu brokera adresi.
- Ja vienā pastkastē ir vairāki profili, atbilde tiek piešķirta profilam, kura vēstuli tā citē.
- Apstiprinājuma saites tiek atvērtas tikai tad, ja tās izmanto `https`, norāda uz sūtītāja brokera paša domēnu un katrā novirzīšanā paliek tajā. Veidlapas tiek aizpildītas tikai paša brokera `https` lapās.

## Brokeru saraksts

Atjauninājumi ir parakstīti. Delistd noraida sarakstus, kas nav parakstīti ar tā atslēgu, un šo pārbaudi nevar izslēgt. Saraksts nosaka, uz kurieni tiek sūtīti jūsu dati. Atjauninājums tiek pārbaudīts, pirms tas kaut ko aizstāj, un Delistd noraida atjauninājumu, kurā vairāk nekā 20 % esošo brokeru ir mainījuši e-pasta adresi, atteikšanās saiti vai vietni (vai ir pievienoti vai noņemti), ja vien nenorādāt `--force`. Pēc Delistd jaunināšanas jaunajā versijā iebūvētajam sarakstam ir priekšroka pār vecāku lejupielādi, līdz atkal atjaunināt.

## Sūtīšanas ierobežojumi

Dienas ierobežojums (pēc noklusējuma 450) tiek skaitīts visai pastkastei: to dala profili, kas sūta no viena konta, kā arī kontu dzēšanas e-pasti. Delistd apstājas pēc trim secīgām autentifikācijas kļūmēm.

Visa informācija ir [drošības dokumentācijā](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Lai ziņotu par problēmu, atveriet [GitHub issue](https://github.com/drumandbytes/delistd/issues) vai rakstiet uz {{< param supportEmail >}}.

## Ziņošana par ievainojamību

Neatveriet publisku issue par drošības ievainojamību. Izmantojiet GitHub [privāto ziņošanu par ievainojamībām](https://github.com/drumandbytes/delistd/security/advisories/new) vai rakstiet uz contact@drumandbytes.com. Apstiprinājumu saņemsit 5 darba dienu laikā, sākotnējo novērtējumu — 10 darba dienu laikā. Labojumi tiek minēti laidiena piezīmēs. Pilns noteikums ir [Drumandbytes drošības politikā](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Nekad nepievienojiet paroli vai pilnvaru.
