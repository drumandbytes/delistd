---
title: "Model zabezpečenia a ochrany súkromia"
description: "Čo Delistd ukladá, čo opúšťa váš počítač, ako sú chránené e-mailové heslá a aké kontroly sa uplatňujú pri odpovediach sprostredkovateľov, odkazoch a aktualizáciách zoznamu."
---

Toto je preklad pre pohodlie; autoritatívna je anglická verzia.

Delistd beží na vašom vlastnom počítači. Táto stránka popisuje, čo uchováva, čo odosiela a ako zaobchádza so vstupmi, ktorým nemôže dôverovať. Opísané kontroly sú v kóde.

## Čo opúšťa váš počítač

- Žiadosti o odstránenie odchádzajú z vášho e-mailového účtu sprostredkovateľom. Odpovede Delistd číta prihlásením do vašej vlastnej schránky. Ak zapnete kópie (predvolene vypnuté), každý e-mail sa odošle aj na vašu vlastnú adresu.
- Formuláre na odhlásenie a potvrdzovacie odkazy sa otvárajú na webe samotného sprostredkovateľa.
- GitHub dostane požiadavku na verejný zoznam sprostredkovateľov, keď si vyžiadate aktualizáciu. Neodosielajú sa žiadne vaše údaje. Ak zapnete upozornenie na nové zoznamy (predvolene vypnuté), Delistd sa pýta aj raz denne. Dopyt môže odoslať aj AI asistent pripojený k Delistd.
- Účty Outlook.com sa prihlasujú priamo u Microsoftu.
- Projektu Delistd sa neodosiela nič. Neexistuje účet, synchronizácia ani telemetria.

## Čo sa ukladá

Váš profil, nastavenia a história sú súbory v `~/.delistd`. Konfiguračný súbor je čitateľný iba pre vás. E-mailové heslá sú zašifrované kľúčom viazaným na váš počítač a používateľa, takže skopírovaný súbor inde nefunguje. Môžete pridať prístupovú frázu; potom sa heslá bez nej nedajú dešifrovať a ak ju zabudnete, obnova neexistuje. Vaše označenia v kontrolnom zozname na zmazanie účtov sa ukladajú do databázy histórie, nikdy nie do konfiguračného súboru.

## Webové rozhranie

Počúva iba na localhoste a nemá prihlásenie. Odmieta požiadavky na iné názvy hostiteľov a požiadavky spustené inými webmi. Ak ho prevádzkujete v kontajneri, zverejnite port iba na `127.0.0.1`.

## Odpovediam sa nedôveruje

- Odpoveď, ktorá znie ako „hotovo“ alebo „nevedieme o vás žiadne údaje“, zmení stav žiadosti, iba ak za odosielateľa ručil prijímajúci poštový server (úspešný výsledok DMARC alebo DKIM) alebo ak odpoveď cituje správu, ktorú ste odoslali. Inak sa uchová, aby ste si ju mohli prečítať, a označí sa na kontrolu.
- Oznámenie o nedoručení bez takéhoto dôkazu sa nikdy nepoužije na automatické odstránenie adresy sprostredkovateľa.
- Pri viacerých profiloch na jednej schránke sa odpoveď zaradí k profilu, ktorého správu cituje.
- Potvrdzovacie odkazy sa otvoria, iba ak používajú `https`, smerujú na doménu odosielajúceho sprostredkovateľa a pri každom presmerovaní na nej zostanú. Formuláre sa vypĺňajú iba na stránkach `https` samotného sprostredkovateľa.

## Zoznam sprostredkovateľov

Aktualizácie sú podpísané. Delistd odmietne zoznamy, ktoré nie sú podpísané jeho kľúčom, a túto kontrolu nemožno vypnúť. Zoznam určuje, kam sa vaše údaje posielajú e-mailom. Aktualizácia sa overí skôr, než čokoľvek nahradí, a Delistd odmietne aktualizáciu, v ktorej viac ako 20 % existujúcich sprostredkovateľov zmenilo e-mailovú adresu, odkaz na odhlásenie alebo web (alebo boli pridaní či odstránení), ak nezadáte `--force`. Po upgrade Delistd má zoznam zabudovaný v novej verzii prednosť pred starším stiahnutím, kým znova neaktualizujete.

## Limity odosielania

Denný limit (predvolene 450) sa počíta pre celú schránku: zdieľajú ho profily odosielajúce zo spoločného účtu, rovnako aj e-maily o zmazaní účtov. Delistd sa zastaví po troch po sebe idúcich zlyhaniach overenia.

Všetky podrobnosti sú v [dokumentácii zabezpečenia](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Ak chcete nahlásiť problém, otvorte [issue na GitHube](https://github.com/drumandbytes/delistd/issues) alebo napíšte na {{< param supportEmail >}}.

## Nahlásenie zraniteľnosti

Pre bezpečnostnú zraniteľnosť neotvárajte verejné issue. Použite [súkromné hlásenie zraniteľností](https://github.com/drumandbytes/delistd/security/advisories/new) na GitHube alebo napíšte na contact@drumandbytes.com. Potvrdenie prijatia dostanete do 5 pracovných dní a prvé posúdenie do 10. Pri oprave uvedieme v poznámkach k vydaniu, kto zraniteľnosť nahlásil. Úplné zásady nájdete v [bezpečnostnej politike Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Nikdy nepripájajte heslo ani token.
