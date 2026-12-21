---
title: "Otázky a odpovede"
description: "Jasné odpovede o Delistd: čo robí, čo od vás potrebuje, kam idú vaše údaje, čo môžete od sprostredkovateľov očakávať a čo si pripraviť na platenú inštalačnú reláciu."
---

## Základy

### Čo Delistd robí?

Posiela žiadosti o odstránenie údajov sprostredkovateľom zo svojho zoznamu, z vášho vlastného e-mailového účtu, formulované podľa toho, kde bývate (článok 17 GDPR pre EÚ, Spojené kráľovstvo a EHP; CCPA pre Kaliforniu). Číta odpovede, triedi ich a povie vám, ktoré od vás niečo vyžadujú. Vedie záznam o tom, čo sa odoslalo a kedy.

### Je to naozaj zadarmo?

Áno. Nástroj, zoznam sprostredkovateľov aj dokumentácia sú pod licenciou MIT. [Platená pomoc s inštaláciou](/sk/support/) je pre ľudí, ktorí by to radšej nerobili sami, a nič v nástroji nie je zadržiavané pre zákazníkov.

### Kam idú moje údaje?

Vaše údaje zostávajú na vašom počítači, kým ich neodošlete sprostredkovateľovi. Žiadosti idú z vášho e-mailového účtu sprostredkovateľom. Projektu Delistd sa nič neposiela: žiadny účet, žiadna synchronizácia, žiadna telemetria. Podrobnosti nájdete na [stránke o ochrane súkromia](/sk/privacy/).

### Musím byť technicky zdatný?

Nie. [Podrobný návod](/docs/) je napísaný pre ľudí, ktorí nikdy nepoužívali príkazový riadok, a zaberie asi 15 minút. Ak by ste radšej mali niekoho pri sebe, pozrite si [platenú inštaláciu](/sk/support/).

## Čo potrebuje

### Čo potrebujem?

Počítač s macOS, Windows alebo Linuxom (nie je to aplikácia pre telefón), e-mailovú adresu, z ktorej sa bude odosielať, a vaše meno a ideálne aj poštovú adresu, pretože podľa nich sprostredkovatelia priraďujú žiadosti k záznamom.

### Prečo heslo aplikácie a nie moje bežné heslo?

Heslo aplikácie je samostatné 16-znakové heslo, ktoré váš poskytovateľ vytvorí pre jednu aplikáciu. Môže len odosielať a čítať poštu a môžete ho kedykoľvek zrušiť. Vaše skutočné heslo sa Delistd nikdy nedá. Gmail, iCloud a Fastmail fungujú takto; Outlook.com, Hotmail a Live používajú prihlásenie cez Microsoft; Proton Mail vyžaduje aplikáciu Bridge.

### Mám použiť svoju hlavnú e-mailovú adresu?

Môžete, ale samostatná adresa pre žiadosti o odstránenie drží odpovede a prípadný nový spam mimo vašej hlavnej schránky. Odporúčame ju a ak chcete, vytvoríme ju spolu s vami počas inštalačnej relácie.

### Nechcem dať žiadnemu nástroju prístup k e-mailu.

Potom použite možnosť „E-maily odosielam sám“. Delistd pripraví každý e-mail a vy ho odošlete z vlastnej poštovej aplikácie a potom ho označíte ako odoslaný. Je to pomalšie, preto mnohí ľudia niekoľko e-mailov odošlú ručne a zvyšok nechajú na Delistd.

## Čo očakávať

### Vymažú sprostredkovatelia všetko?

Nie všetci a nikto nemôže sľúbiť, že áno. Niektorí konajú rýchlo, niektorí žiadajú formulár alebo doklad totožnosti, niektorí neodpovedia nikdy. Delistd zaznamenáva, čo každý odpovedal, a odosiela žiadosti znova podľa plánu, pretože sprostredkovatelia ľudí zaraďujú späť. Ak sprostredkovateľ ignoruje lehotu, exportovaná správa je vaším dôkazom pre sťažnosť na úrade na ochranu údajov. Pozrite si [Keď vás sprostredkovateľ ignoruje](/sk/guides/when-a-broker-ignores-you/).

### Ako dlho to trvá?

Podľa GDPR musí sprostredkovateľ odpovedať do jedného mesiaca, čo sa dá v zložitých prípadoch predĺžiť. Kalifornský zákon dáva 45 dní. Odpovede prichádzajú v priebehu týždňov, takže počítajte s opakovaným odosielaním.

### Nájde Delistd, kde sú moje údaje?

Nie. Posiela žiadosti sprostredkovateľom zo svojho zoznamu, ktorí zodpovedajú vašej krajine a nastaveniam. Nehľadá vaše údaje na webe a nevie, ktorí sprostredkovatelia ich majú. Mnohí preto odpovedia, že nič nemajú, a každý z nich potom údaje z vášho listu videl. Pred prvým odoslaním ukáže, o koľko firiem ide, a umožní výber zúžiť. Nemôže overiť, že sprostredkovateľ skutočne niečo vymazal, iba zaznamenať, čo odpovedal.

## Zoznam a listy

### Koľko sprostredkovateľov je v zozname?

Viac ako 1 300: 1 371 záznamov vo verzii 3.7. 1 093 má e-mailovú adresu, na ktorú Delistd posiela žiadosti. 278 ju nemá: 229 z nich má formulár na odhlásenie, ktorý vyplníte sami, a 49 dnes nemá žiadnu funkčnú cestu. Približne 260 záznamov uchováva údaje jedinej krajiny a pri profiloch z iných krajín sa preskakujú. Menší, ručne overený zoznam 81 sprostredkovateľov je dostupný cez `send --list verified`. Všetkých zobrazuje [adresár sprostredkovateľov](/brokers/).

### Ktorý list sa odosiela?

Ten, ktorý patrí k vašej krajine: list podľa GDPR pre EÚ, EHP a Spojené kráľovstvo, inak šablóna, ktorú si zvolíte. Kalifornia a Colorado majú vlastné listy (CCPA a Colorado Privacy Act) a každá z 20 krajín s miestnym zákonom o ochrane údajov, od Brazílie, Mexika a Argentíny po Japonsko, Turecko, Saudskú Arábiu a Singapur, dostane list podľa vlastného zákona. Pozrite si [listy a úrady](/templates/).

### Ktoré jazyky podporuje?

Rozhranie je v 35 jazykoch. Listy podľa GDPR sa odosielajú v jazyku sprostredkovateľa, ak existuje preklad (24 jazykov vrátane angličtiny), a sťažnosti sa píšu v 24 jazykoch. Pozrite si [jazyky](/languages/).

### Komu sa sťažovať, ak ma sprostredkovateľ ignoruje?

Svojmu úradu na ochranu osobných údajov. Delistd ich uvádza 61 z celého sveta a `delistd export` a `delistd complaint` použijú ten, ktorý patrí k vašej krajine. Pozrite si [Keď vás sprostredkovateľ ignoruje](/sk/guides/when-a-broker-ignores-you/).

### Môžem veriť odpovedi, že moje údaje boli vymazané?

Len do tej miery, do akej sa dá overiť odosielateľ. Odpoveď, ktorá tvrdí úspech alebo „žiadne údaje nevedieme“, zmení váš stav iba vtedy, ak za odosielateľa ručil prijímajúci poštový server alebo ak odpoveď cituje vašu správu. Inak ju Delistd uloží, označí, aby ste si ju prečítali, a stav nechá bez zmeny. Nedokáže ani potvrdiť, že sprostredkovateľ naozaj niečo vymazal.

### Je počet odoslaných e-mailov obmedzený?

Áno. Predvolene 450 za kĺzavých 24 hodín, počítané pre celú schránku, takže dva profily odosielajúce z jedného účtu sa o limit delia. Sprostredkovatelia, ktorým ešte plynie čakacia doba, sa preskakujú (31 dní, ak neodpovedali, 180, ak potvrdili vymazanie alebo nemajú žiadne údaje), a opätovné spustenie `delistd send` pokračuje tam, kde sa zastavilo.

### Prečo bola aktualizácia zoznamu odmietnutá?

Aktualizácia zoznamu sprostredkovateľov, v ktorej viac ako 20 % záznamov zmenilo e-mailovú adresu, odkaz na odhlásenie alebo web, alebo bolo pridaných či odstránených, sa odmietne, pretože zoznam určuje, kam sa posielajú vaše osobné údaje. Ak ju očakávate (ráta sa aj veľká oprávnená aktualizácia), spustite `delistd update-brokers --force`; tlačidlo na webe ju nikdy nevynúti.

## Účty, ktoré zmažete sami

### Zmaže Delistd môj účet na Facebooku, Amazone alebo Spotify?

Nie. Tieto služby neprijímajú žiadosti o odstránenie e-mailom. [Kontrolný zoznam účtov](/accounts/) obsahuje 1 589 služieb so stránkou, na ktorej účet zmažete alebo požiadate o vymazanie svojich údajov, podľa kategórie a krajiny. Každý odkaz otvárate sami.

### Môže za mňa službe napísať e-mail?

Pri desiatich službách, ktorých vlastná stránka uvádza, že žiadosť treba poslať e-mailom, áno, ale iba ak to zapnete (Nastavenia, Kontrolný zoznam účtov), iba pre účty, ktoré ste označili ako svoje, a až po tom, ako si koncept prečítate a odošlete. Adresa je pevne daná kontrolným zoznamom, služba dostane najviac jeden e-mail za 25 dní a automatizácia ich nikdy neodosiela. Odpovede sa priradia k účtu a zobrazia sa pri ňom.

### Čo sa stane s týmito odpoveďami v mojej schránke?

Vyberiete si: presunúť ich do priečinka Delistd (predvolené), označiť ako prečítané, pridať im v Gmaile štítok a nechať ich v schránke, alebo ich nechať tak.

## Zabezpečenie

### Je bezpečné nechať webové rozhranie spustené?

Počúva iba na localhoste a nemá prihlásenie, preto to tak nechajte. Heslá k pošte sú zašifrované kľúčom viazaným na váš počítač a dajú sa uzamknúť prístupovou frázou. [Stránka o zabezpečení](/sk/security/) vysvetľuje, čo sa ukladá a čo robí každá kontrola.

## Platené inštalačné relácie

### Čo musím mať pripravené na reláciu?

- Počítač, do ktorého môžete inštalovať softvér (macOS, Linux alebo Windows).
- E-mailový účet, ktorý ste ochotní vyhradiť pre žiadosti o odstránenie, alebo ho vytvoríme spolu.
- Telefón, ak vám poskytovateľ e-mailu posiela pri prihlasovaní kód.
- Vaše meno a poštovú adresu, ktorú majú sprostredkovatelia používať.

Doklad totožnosti ani technické znalosti nepotrebujete.

### Čo vidíte a uchovávate?

Počas relácie môžeme vidieť vašu obrazovku. Nič sa nenahráva. Heslo k schránke zadávate sami na vlastnom počítači, nikdy ho nedostaneme a po skončení si nenechávame žiadny prístup.

### Ako si rezervujem termín, platím a menia sa rezervácie?

Dostanete ponuku s konečnou cenou, potom sa e-mailom dohodneme na termíne a zaplatíte kartou. Termíny sa ponúkajú aspoň 24 hodín vopred. Čokoľvek skôr je len po dohode, za príplatok 10 €. Reláciu môžete presunúť bezplatne s oznámením 24 hodín vopred. Úplné znenie nájdete v [podmienkach](/support/terms/).

### Ponúkate hostovanú verziu?

Nie. Hostovaná kópia by znamenala uchovávať prihlasovacie údaje k vašej schránke a vaše osobné údaje, preto nástroj beží na vašom vlastnom počítači.

Chýba na tejto stránke niečo, alebo by ste chceli povedať pár slov o tom, ako vám Delistd fungoval? Použite [formulár spätnej väzby na GitHube](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) alebo jednoducho napíšte na [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}), ak GitHub nepoužívate.
