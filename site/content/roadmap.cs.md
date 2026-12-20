---
title: "Plán vývoje"
description: "Na čem Delistd pracuje dál, co se zvažuje a co už vyšlo. Témata bez termínů."
---

Toto je seznam záměrů bez termínů a nic z něj není slib. Zahrnuje to, co projekt hodlá dělat a co dělat nechce, zhruba na příští rok. Co už vyšlo, je v [seznamu změn](/changelog/). Nápady a hlasy uvítáme v [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Další: verze 4.0

Hlavní vydání, protože oba body níže se stanou součástí [smlouvy o stabilitě](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**Seznam zprostředkovatelů jako datové vydání.** Dnes je seznam soubor YAML stahovaný z hlavní větve. Plán:

- Seznam zprostředkovatelů, kontrolní seznam pro mazání účtů a seznam úřadů pro ochranu osobních údajů se budou vydávat jako datovaná, verzovaná a podepsaná vydání. YAML zůstane zdrojem, který upravují přispěvatelé; CI z něj sestaví kompaktní balíček.
- Aktualizace bude „stáhnout nové vydání“ s poznámkou, co se změnilo, a už nebude potřebovat novou verzi aplikace.
- Volitelné upozornění, že vyšel nový seznam. Je ve výchozím stavu vypnuté a zeptá se jednou. Zapnutí znamená, že aplikace stáhne jeden malý soubor nejvýše jednou denně, a [stránka o soukromí](/cs/privacy/) to uvede. Bez něj se nic nekontaktuje, dokud nestisknete tlačítko aktualizace.

**Server MCP opustí experimentální fázi.** `delistd mcp` se stane stabilním, až názvy nástrojů a argumenty vydrží několik menších vydání beze změny. Do té doby zůstává mimo smlouvu.

## Neplánuje se

- **Hostovaná verze.** Není tu účet, synchronizace ani telemetrie a projekt nikdy nedostane vaše údaje. Služba, která by vaše údaje držela, by to porušila, proto Delistd zůstává něčím, co provozujete sami.
- **Cokoli, co samo kontaktuje projekt.** Jediná volitelná odchozí kontrola v plánu je výše uvedené oznámení o seznamu zprostředkovatelů a ve výchozím stavu je vypnuté.

## Zvažuje se

- **Návrhový systém.** Zdokumentovaná sada komponent a tokenů, stránka stylového průvodce, která ukáže každou ve všech stavech, a kontrola přístupnosti v CI. Rozhraní už má potřebné díly; tohle by je sepsalo a udrželo jednotné.
- **Předvolby rozhraní.** Více voleb, jak rozhraní vypadá a chová se. Které, je otevřené; napište nám v Discussions.
- **Mac App Store, iPhone a iPad.** Zkoumá se. Mac aplikace v izolovaném prostředí kolem webového rozhraní může omezit automatizaci prohlížeče a plánovaná spuštění. iPhone a iPad jsou těžší: iOS nedovolí aplikaci běžet na pozadí tak, jak Delistd hlídá vaši schránku, takže by šlo o jinou aplikaci, ne o port. Zatím je to výzkum.

## Nedávno vydáno

- Odpovědi žádající mobilní reklamní ID se označují a můžete odpovědět, aniž byste ho poslali komukoli jinému (3.5).
- Kontrolní seznam pro mazání účtů s odkazem na stránku pro smazání každé služby.
- [Interaktivní ukázka](/try/cs/) s vymyšlenými daty, ve 35 jazycích.
