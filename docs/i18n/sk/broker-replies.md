<!-- description: Ako vybaviť odpovede sprostredkovateľov údajov na vaše žiadosti o odstránenie: potvrdenia, overenie totožnosti, odmietnutia a čo Delistd klasifikuje automaticky. -->

# Spracovanie odpovedí sprostredkovateľov

Čo robiť, keď sprostredkovateľ údajov odpovie na žiadosť o odstránenie. Väčšina odpovedí
nevyžaduje zmenu v repozitári; tie, ktoré áno, sú fakty o samotnom sprostredkovateľovi,
zaznamenané v `data/brokers.yaml`.

## Ako sa odpovede k vám dostanú

Odpovede prichádzajú do schránky, z ktorej ste odosielali. `delistd monitor` stiahne
poštu z domén sprostredkovateľov cez IMAP, klasifikuje každú (`internal/inbox/classify.go`)
a zapíše riadky histórie a pipeline; `delistd pipeline` ukazuje, čo ešte vyžaduje človeka.
Ručné čítanie schránky je tá istá práca bez zápisov do databázy.

Stav jednotlivých žiadostí (odoslaná, potvrdená, prijatá, po lehote) žije vo vašej schránke a v
histórii SQLite; nie v tomto repozitári. Do `data/brokers.yaml` patria len fakty o *samotnom
sprostredkovateľovi*. Prečo tu nie je súbor so stavom kontroly, nájdete v
[EU-NOTES.md](../EU-NOTES.md).

**Neoverení odosielatelia.** Hlavičku `From` možno sfalšovať, preto odpoveď, ktorá vyzerá ako úspech alebo „údaje sa nevedú“, sa považuje za dôveryhodnú, len keď prijímajúci server odosielateľa overil (`dmarc=pass`, alebo `dkim=pass` pre doménu odosielateľa) alebo keď odpoveď cituje `Message-ID` e-mailu, ktorý Delistd tomuto sprostredkovateľovi poslal. Inak sa uloží, označí „vyžaduje kontrolu“ s istotou obmedzenou na 0,5 a neposunie fázu pipeline; stránka Pipeline ju zobrazí, aby ste si ju prečítali. Pošta bez hlavičky `Authentication-Results` sa počíta ako neoverená, nie ako sfalšovaná. Oznámenia o nedoručení prechádzajú rovnakou kontrolou: oznámenie o adrese skutočného sprostredkovateľa bez úspešného výsledku DMARC alebo DKIM sa hlási ako neoverené a nikdy sa automaticky nevymaže.

**Ktorý profil dostane odpoveď.** Keď si schránku zdieľa viac profilov, odpoveď sa zaradí k profilu, ktorého e-mail niesol `Message-ID`, ktorý cituje (`In-Reply-To` alebo `References`). Odpoveď, ktorá necituje žiadny, ide k profilu, ktorý tomuto sprostredkovateľovi písal naposledy.

**Limity pripojenia.** `monitor` dáva každej schránke 30 sekúnd na pripojenie, 60 sekúnd na príkaz IMAP a 5 minút celkovo, aby zaseknutý server nemohol zablokovať prehľadávanie.

Keď odpoveď vybavíte, presuňte ju zo schránky (kôš je v poriadku: je to
vratné a nič tu kôš nevyprázdňuje).

## Odpoveď → akcia

Klasifikácie zodpovedajú `ResponseType` v `internal/inbox/response.go`.

| Odpoveď hovorí | Typ | Akcia |
|---|---|---|
| Vymazanie hotové / potlačené / „už o vás neuchovávame údaje“ | `success` | žiadna: archivujte e-mail |
| „Žiadny záznam / žiadna zhoda s vami“ od skutočného sprostredkovateľa | `no_data_held` (No data held) | žiadna: stále je to skutočný sprostredkovateľ, budúce nové zozbieranie vás môže znova uviesť |
| „Nie sme sprostredkovateľ údajov“ / „len B2B, mimo rozsahu“ | `rejected` | odstráňte záznam z `data/brokers.yaml` a potom skontrolujte spodnú hranicu počtu (nižšie) |
| „Týmto e-mailom to nespracujeme - použite náš webový formulár / portál“ | `form_required` | nastavte `email: ""`, nastavte/obnovte `opt_out_url` na formulár, ktorý uvádzajú, pridajte riadok `notes:` s dátumom |
| „Uchovávame údaje len pre krajinu X; prestaňte nám posielať žiadosti z iných krajín“ | - | nastavte `countries: [XX]` (kód ISO) a pridajte riadok `notes:` s dátumom; ak žiadajú odstránenie, záznam radšej odstráňte |
| Nekoná bez dokladu totožnosti vydaného štátom | - | nastavte `category: requires-id`, pridajte riadok `notes:` s dátumom (používatelia túto kategóriu hromadne vylučujú) |
| Potvrdzovací / overovací odkaz na kliknutie | `confirmation_required` | kliknite naň (alebo spustite `delistd confirm`): žiadna zmena údajov. `confirm` otvára len odkazy `https` na vlastnej doméne sprostredkovateľa |
| Vrátený e-mail / mŕtva adresa | `bounced` | `delistd mark-bounced <id>`, alebo ručne nastavte `email: ""` + poznámku s dátumom. Nikdy neodstraňujte skutočného sprostredkovateľa kvôli vrátenému e-mailu: `MarkEmailUnreachable` v `internal/broker/broker.go` existuje preto, aby záznam prežil pre neskoršiu funkčnú adresu |
| Odmieta na základe skutočnej zákonnej výnimky (FCRA / GLBA / DPPA), skutočná slepá ulička | `rejected` | nastavte `email: ""`, pridajte riadok `notes:` s dátumom s uvedením základu; riadok ponechajte (pozri záznam `goodhire`) |

Odpoveď `no_data_held` nevyžaduje akciu, ale najprv ju skontrolujte: žiadosť sa presunie do „No data held“ iba vtedy, keď je odpoveď istá (aspoň 0,7) a nie je označená na kontrolu. Predmety ako „not found“ alebo „no record“ sa samy osebe nepovažujú za odmietnutia; rozhoduje telo správy. Použite akciu reklasifikácie (`monitor --reclassify`) na staršiu odpoveď, ktorá stále ukazuje `rejected` a číta sa ako „žiadny záznam“. Podmienené odpovede a žiadosti o overenie totožnosti stále vyžadujú kontrolu.

Reklasifikácia pracuje z uloženého textu, bez sťahovania pošty. Vyrieši aktuálnu žiadosť a nahradenú čakajúcu prácu iba vtedy, keď je posledná odpoveď istá, a zachová novšie žiadosti a úlohy, dokončenú alebo preskočenú prácu, ručný postup v pipeline, pôvodné správy a poznámky k úlohám.

„Odstrániť záznam“ vs. „vymazať e-mail“ je vec úsudku: odstráňte, keď
spoločnosť skutočne nie je sprostredkovateľ a nie je k čomu sa vracať; vymažte e-mail + pridajte
poznámku, keď je to sprostredkovateľ, ktorého e-mailom nezastihnete, alebo slepá ulička, ktorú stojí za to
si pamätať.

## Úprava `data/brokers.yaml`

- **Poznámky s dátumom**: `notes: '<zhrnutie> (YYYY-MM-DD): <detail, podľa potreby s citáciou odpovede>'`. K existujúcej poznámke pripíšte, nenahrádzajte jej históriu.
- **Commity**: pokiaľ je to praktické, jedna zmena jedného záznamu na commit, s rozsahom `fix(brokers):` alebo `chore(brokers):`. Conventional Commits; release-please ich číta.
- **Generované súbory**: `site/data/brokers.json` a `site/data/guides.json` vytvára `delistd guides` a sú ignorované v gite; Hugo z nich zostavuje stránky návodov (`site/content/brokers/_content.gotmpl`). Pri úprave údajov ich nepregenerujte.
- **Spodná hranica počtu**: po každom pridaní/odstránení spustite `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, web a webová stránka nastavenia všetky tvrdia „1,300+“: udržte skutočný počet na úrovni aspoň 1 300 alebo ich všetky opravte ([auditing.md](auditing.md#the-public-count-claim)). CI `internal/broker` tiež zlyhá pod `MinSaneBrokerCount` (200).
