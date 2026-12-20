---
title: "Když vás zprostředkovatel ignoruje"
description: "Když zprostředkovatel dat ignoruje vaši žádost: lhůty, důkazy, které si uchovat, a jak podat stížnost u dozorového úřadu, včetně toho, co čekat."
---

Většina zprostředkovatelů žádosti vyhoví, jakmile ji obdrží: práci odvede samotná žádost a odpovědnost, kterou zakládá. Někteří ne, a tohle je postup eskalace.

## 1. Znejte lhůtu

- GDPR (EU/EHP): jeden měsíc ode dne, kdy správce žádost obdržel. Lze prodloužit
  nejvýše o dva další měsíce, jen pokud vás o tom s uvedením důvodů informoval
  během prvního měsíce.
- UK GDPR: totéž, jeden měsíc, prodloužitelný o dva.
- CCPA (Kalifornie): 45 dní, jednou prodloužitelných na celkem 90 s upozorněním.
- Ostatní zákony amerických států: obvykle 45 dní (někde 30), často s jedním
  prodloužením.

Automatické „dostali jsme váš e-mail“ není odpověď. Lhůta je zmeškána, pokud
uplyne, aniž by přišla věcná odpověď, potvrzení výmazu nebo odůvodněné odmítnutí.

## 2. Uchovejte důkazy

Spusťte `delistd export`. Vytvoří jediný dokument pro každého zprostředkovatele:
co bylo odesláno a kdy, kopii žádosti, každou odpověď a její datum, aktuální fázi
zpracování a výslovný seznam správců, kteří jsou **po lhůtě bez věcné odpovědi**.
Lhůta běží od prvního odeslání po poslední věcné odpovědi zprostředkovatele; automatická opakovaná odeslání ji znovu nespouštějí.
`--format html` se čistě vytiskne do PDF, které můžete přiložit ke stížnosti.

Stížnost je silnější, pokud doložíte:

- původní žádost (datum, příjemce, plné znění);
- důkaz, že byla doručena (nevrácená zpráva nebo odpověď, která ji cituje);
- jakékoli potvrzení nebo částečnou odpověď s daty;
- datum, kdy lhůta uplynula;
- u odmítnutí: uvedený důvod, abyste mohli říct, proč neobstojí.

`delistd export` sestaví všechno z toho kromě surové doručenky od vašeho
poskytovatele pošty; uchovejte i ji.

## 3. Vyberte správný dozorový úřad

Podle článku 77 GDPR můžete podat stížnost u úřadu pro ochranu osobních údajů
země EU/EHP, kde žijete, kde pracujete nebo kde k porušení došlo, podle vlastní
volby. [Stránka úřadů](/cs/authorities/) je uvádí všechny; `delistd export`
také jmenuje úřad pro vaši zemi.

- Přeshraniční zprostředkovatelé: stále podáváte stížnost u *místního* úřadu.
  U firmy působící v několika zemích EU se tento úřad koordinuje s vedoucím
  dozorovým úřadem zprostředkovatele v rámci mechanismu jediného kontaktního místa;
  nemusíte zjišťovat, který to je, ani podávat stížnost v zahraničí.
- Německo: u stížnosti proti soukromé firmě se obraťte na dozorový úřad své
  vlastní spolkové země (Land), ne na spolkový BfDI. Web BfDI odkazuje na seznam
  16 zemských úřadů.
- Spojené království: stížnost podejte u ICO na
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Podejte stížnost

Každý úřad přijímá stížnosti zdarma, většina přes online formulář. Uveďte:

- své identifikační a kontaktní údaje;
- název zprostředkovatele a (pokud je znám) adresu;
- oč jste žádali a kdy a že jste se odvolali na článek 17;
- co udělali nebo neudělali, s daty;
- jako přílohy PDF z `delistd export` a záznamy své pošty;
- co požadujete: příkaz, aby vaše data vymazali a potvrdili to.

Nepotřebujete právníka a nemusíte prokazovat konkrétní újmu.

## 5. Co čekat

- Úřad vás musí do tří měsíců informovat o pokroku v řešení stížnosti, a pokud mlčí
  nebo případ bez řádného důvodu odloží, můžete se domáhat soudní ochrany (článek 78).
- Výsledky sahají od dopisu zprostředkovateli (často sám o sobě stačí), přes
  závazný příkaz k výmazu až po pokutu.
- Většina úřadů je pomalá; případy mohou trvat rok až několik let. Otevřená
  stížnost je ale sama o sobě tlakem na firmu a mnoho zprostředkovatelů
  individuální žádost vyřídí, jakmile se s nimi úřad spojí.

## 6. Odškodnění

Článek 82 GDPR dává právo na náhradu hmotné *i* nehmotné újmy (včetně strádání)
způsobené porušením. Nároky se uplatňují u běžných občanských soudů vaší země,
často ve zjednodušeném řízení o drobných nárocích. Částky přiznávané za jedinou
ignorovanou žádost o výmaz jsou skromné, ale možnost existuje.

## 7. noyb a kolektivní cesty

[noyb.eu](https://noyb.eu) zveřejňuje hotové vzory stížností a někdy přebírá
strategické případy přímo. Některé země také umožňují spotřebitelským organizacím
nebo organizacím na ochranu soukromí podávat zastupitelské žaloby podle článku 80.

## 8. Spojené státy

- Kalifornie: nereagující firmu nahlaste kalifornské agentuře na ochranu soukromí
  (CPPA) nebo generálnímu prokurátorovi státu.
- Ostatní státy: stížnosti jdou na úřad generálního prokurátora státu; právo
  na individuální žalobu za neprovedení výmazu obecně neexistuje.
- Kalifornský zákon DELETE Act: obyvatelé mohou poslat jednu žádost o výmaz
  každému registrovanému zprostředkovateli dat přes státní platformu DROP
  ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Zprostředkovatelé
  musejí žádosti zpracovávat od 1. srpna 2026 a po přiřazení mají 45 dní na
  smazání. Využijte ji jako první a pak se věnujte jednotlivým zprostředkovatelům,
  kteří vás ignorují.

---

*Nic z toho není právní poradenství. Za to, co jakémukoli úřadu předložíte, odpovídáte sami.*
