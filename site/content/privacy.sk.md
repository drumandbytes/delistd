---
title: "Ochrana súkromia"
description: "Čo zbiera tento web (bez cookies, súhrnné počty návštev), čo nezbiera nástroj Delistd na vašom počítači (k nám sa nedostane nič o vašom používaní) a čo uchováva Drumandbytes OÜ, keď požiadate o platenú pomoc s nastavením."
---

Toto je preklad pre pohodlie; autoritatívna je anglická verzia.

Pod týmto názvom sú tri rôzne veci a majú veľmi odlišné odpovede: nástroj a tento web, ktoré zbierajú takmer nič, a voliteľná platená služba nastavenia, ktorá niektoré vaše údaje uchováva.

## Nástroj

Delistd beží na vašom vlastnom počítači. Váš profil, sprostredkovatelia, ktorým ste písali, a každá odpoveď, ktorú ste dostali, zostávajú v lokálnej databáze na tomto počítači. Žiadosti o odstránenie idú priamo z vášho e-mailového účtu sprostredkovateľovi.

Nám sa neodosiela nič. Neexistuje žiadny účet, žiadna synchronizácia, žiadna telemetria a v ceste nie je žiadny náš server. Nevedeli by sme vám povedať, koľko ľudí Delistd používa ani ktorým sprostredkovateľom písali, pretože nič z toho nikdy nedostávame.

Vyplýva to z toho, ako je nástroj postavený, a môžete si to overiť v zdrojovom kóde.

### Čo opúšťa váš počítač

Toto sú jediné spojenia, ktoré Delistd nadväzuje. Každé je vidieť v zdrojovom kóde.

| Kam | Čo dostane | Kedy |
| --- | --- | --- |
| Váš poskytovateľ e-mailu | Žiadosti o odstránenie, ktoré odosielate (SMTP), a prihlásenie na čítanie odpovedí (IMAP). Ak zapnete kópie (predvolene vypnuté), každý e-mail sa odošle aj na vašu vlastnú adresu | Keď odosielate alebo hľadáte odpovede |
| Sprostredkovatelia údajov | Samotná žiadosť: vaše meno a údaje, ktoré ste zadali, e-mailom z vašej vlastnej schránky. Formuláre na odhlásenie a potvrdzovacie odkazy sa otvárajú na webe sprostredkovateľa | Keď odosielate, vypĺňate formulár alebo potvrdzujete odkaz |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Stiahnutie verejného zoznamu sprostredkovateľov. Žiadne vaše údaje; požiadavka uvádza iba `delistd-update-brokers` | Iba keď spustíte `delistd update` alebo stlačíte tlačidlo v Nastaveniach. Ak zapnete upozornenie na nové zoznamy (predvolene vypnuté), Delistd sa pýta aj raz denne. Dopyt môže odoslať aj AI asistent pripojený k Delistd. |
| Microsoft | Prihlásenie pre účty Outlook.com, Hotmail a Live | Pri prihlásení a pri obnove tokenu |
| Váš AI asistent | Čo vracajú nástroje, ak spustíte `delistd mcp` a schválite dávku | Iba kým beží `delistd mcp` |

Nič ďalšie sa nekontaktuje. Delistd nekontroluje nové verzie, nenačítava písma ani skripty z iných webov a neodosiela hlásenia o zlyhaniach. [Model zabezpečenia a ochrany súkromia](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) uvádza, kde sa každý z týchto bodov vynucuje v kóde.

### Prihlásenie do Outlook.com

Microsoft prijíma pre účty Outlook.com, Hotmail a Live iba OAuth. Ak toto prihlásenie používate, Delistd schvaľujete na stránke samotného Microsoftu a váš počítač komunikuje priamo s Microsoftom. Prihlásenie (refresh token) sa ukladá na vašom počítači, šifrované ako heslo, a používa sa len na odosielanie vašich žiadostí a čítanie odpovedí. Drumandbytes zaregistroval aplikáciu „Delistd“ u Microsoftu, ale nedostáva žiadne tokeny, žiadnu poštu ani zoznam toho, kto sa prihlásil. Microsoft ako poskytovateľ vášho účtu spracúva prihlásenie podľa vlastných zásad ochrany súkromia. Microsoft na stránke schvaľovania zobrazuje aplikáciu ako od overeného vydavateľa (Drumandbytes OÜ). Delistd môžete kedykoľvek odvolať v oprávneniach aplikácií vášho účtu Microsoft.

## Tento web

Web tvoria statické stránky poskytované cez Cloudflare Pages. Cloudflare stojí
pred ním a vedie dva druhy súhrnných počtov:

- Zobrazenia stránok (Cloudflare Web Analytics): ktoré stránky sa navštevujú,
  približne koľkokrát, a odkazujúce zdroje.
- Odporúčania: ktorý web alebo odkaz priniesol návštevu: názov odkazujúceho
  webu (alebo krátka značka, ktorú pridávame k vlastným odkazom) a cesta
  stránky, bez reťazca dotazu. Uchovávajú sa tri mesiace.

Ani jedno nenastavuje cookies, nepoužíva identifikátor naprieč webmi ani
neukladá vašu IP adresu. Nemáme spôsob, ako vás v nich jednotlivo označiť, čo
je aj dôvod, prečo tu nie je cookie lišta, cez ktorú by ste museli klikať.

Na poskytovaní tejto stránky sa podieľa jeden sprostredkovateľ v zmysle GDPR (subjekt, ktorý spracúva údaje v našom mene, nie sprostredkovateľ údajov):

| Kto | Čo vidí | Prečo |
| --- | --- | --- |
| Cloudflare | Vašu IP adresu a hlavičky požiadavky, ako každý webový server | Poskytovanie webu, súhrnné počty návštevníkov |

## Platené nastavenie a podpora

Nástroj ani tento web nikdy nevidia vaše prihlasovacie údaje ani odpovede sprostredkovateľov. Ak požiadate [Drumandbytes OÜ](/sk/support/) o ponuku alebo zaplatíte za pomoc s nastavením, ide o samostatný vzťah a Drumandbytes OÜ (Estónsko, podrobnosti nižšie) je prevádzkovateľom údajov, ktoré sa v ňom spracúvajú.

Čo od vás zbierame: vaše meno a e-mailovú adresu, to, čo nám poviete o svojom nastavení (operačný systém, krajina, poskytovateľ pošty), vami zvolený čas a fakturačné údaje na faktúre. Musíte nám ich poskytnúť, aby sme mohli vypracovať ponuku a vykonať prácu.

| Čo | Prečo | Ako dlho |
| --- | --- | --- |
| Meno, e-mailová adresa a to, čo ste nám napísali | Aby sme vám odpovedali, vypracovali ponuku a vykonali prácu | Kým je dopyt alebo práca otvorená; ak sa nestanete zákazníkom, potom sa vymažú |
| Korešpondencia so zákazníkmi | Aby sme vás podporili a vybavili prípadný nárok | Až tri roky po vykonaní práce, potom sa vymaže |
| Fakturačné údaje na faktúre | Aby sme vám vyúčtovali a splnili účtovné povinnosti | Sedem rokov, ako vyžaduje estónsky zákon o účtovníctve |

Živé inštalačné relácie sa nenahrávajú. Počas relácie môžeme vidieť vašu obrazovku, na ktorej sa môže zobraziť váš profil alebo odpovede sprostredkovateľov, ale nič z toho neuchovávame. Heslo k schránke zadávate na vlastnom počítači; nikdy ho nedostaneme, nezapisujeme si ho ani si po skončení nenechávame žiadny prístup k vášmu počítaču.

Kto ešte s údajmi nakladá: Na prevádzku používame niekoľko poskytovateľov a tí konajú podľa našich pokynov:

| Kto | S čím nakladá | Prečo |
| --- | --- | --- |
| Stripe | Vaše platobné údaje a faktúra | Prijímanie platby, potvrdenky a prípadná daň |
| Náš poskytovateľ e-mailu | Vaše správy nám a od nás | Odpovedanie vám |

Niektorí z týchto poskytovateľov môžu spracúvať údaje mimo EHP. Ak to robia, opierajú sa o záruky, ktoré právo uznáva, napríklad rozhodnutie o primeranosti alebo štandardné zmluvné doložky. Vaše údaje nepredávame ani ich nepoužívame na marketing a o vás nerobíme žiadne automatizované rozhodnutia.

Zvyšok upravujú [podmienky plateného nastavenia](/support/terms/).

## Právny základ

Súhrnná analytika bez cookies na verejnom webe: oprávnený záujem,
článok 6 ods. 1 písm. f) GDPR. Vedieť približne, koľko ľudí projekt nájde, je
primerané a nemôže to nikoho identifikovať.

Platené nastavenie a podpora: podniknutie krokov, o ktoré žiadate pred
uzavretím zmluvy, a jej plnenie (článok 6 ods. 1 písm. b)) a uchovávanie
faktúr, pretože to vyžaduje zákon (článok 6 ods. 1 písm. c)).

## Vaše práva

O vás z tohto webu nemáme žiadne osobné údaje; neukladá sa nič okrem
súhrnných počtov a toho, čo si ponechá vyššie uvedený sprostredkovateľ v zmysle GDPR vo
svojich vlastných záznamoch. Nemáme teda čo z vašich údajov exportovať ani
vymazať.

Ak ste nám písali alebo ste boli zákazníkom, môžete sa nás opýtať, čo
uchovávame, nechať to opraviť alebo vymazať, požiadať o obmedzenie spôsobu
použitia, získať to v použiteľnom formáte alebo namietať proti našemu použitiu.
Vymazanie sa nevzťahuje na faktúry, ktoré musíme uchovať podľa zákona. Tam, kde
sa opierame o váš súhlas, ho môžete kedykoľvek odvolať. Napíšte na
<privacy@drumandbytes.com> a odpovieme do mesiaca.

Ak používate nástroj, údaje sú na vašom počítači, pod vašou kontrolou. Zmažte
databázu a sú preč.

## Kto zodpovedá

Delistd prevádzkuje Drumandbytes OÜ (registračný kód 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estónsko. S čímkoľvek na tejto stránke, vrátane vyššie
uvedených práv, píšte na <privacy@drumandbytes.com>.

Môžete to tiež verejne nahlásiť ako
[issue na GitHube](https://github.com/drumandbytes/delistd/issues/new).

Ak sa domnievate, že sme sa pomýlili, môžete podať sťažnosť estónskemu úradu na
ochranu údajov (Andmekaitse Inspektsioon, <https://www.aki.ee>) alebo, ak ste
inde v EÚ alebo EHP, svojmu vnútroštátnemu orgánu na ochranu údajov; pozrite si [Orgány na ochranu osobných údajov](/sk/authorities/).
