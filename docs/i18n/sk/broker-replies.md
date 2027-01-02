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

Stav jednotlivých žiadostí (odoslaná, prijatie potvrdené, potvrdená, po lehote) žije vo vašej schránke a v
histórii SQLite; nie v tomto repozitári. Do `data/brokers.yaml` patria len fakty o *samotnom
sprostredkovateľovi*. Prečo tu nie je súbor so stavom kontroly, nájdete v
[EU-NOTES.md](../EU-NOTES.md).

**Neoverení odosielatelia.** Hlavičku `From` možno sfalšovať, preto odpoveď, ktorá vyzerá ako úspech alebo „Žiadne uchovávané údaje“, sa považuje za dôveryhodnú, len keď prijímajúci server odosielateľa overil (`dmarc=pass`, alebo `dkim=pass` pre doménu odosielateľa) alebo keď odpoveď cituje `Message-ID` e-mailu, ktorý Delistd tomuto sprostredkovateľovi poslal. Inak sa zadrží: uloží sa s označením „vyžaduje kontrolu“ a s istotou obmedzenou na 0,5, bez zmeny stavu žiadosti; stránka „Priebeh“ ju zobrazí, aby ste si ju prečítali. Hlavičke `Authentication-Results` sa verí, iba keď sa jej authserv-id zhoduje s doménou hostiteľa schránky, so známym poskytovateľom alebo s `inbox.auth_server_id`, a DKIM musí byť podpísaný doménou odosielateľa (`header.d`; `header.i` len ako záloha; uvoľnené zarovnanie). Pošta bez dôveryhodnej hlavičky sa počíta ako neoverená, nie ako sfalšovaná. „Označiť ako skontrolované“ označenie zruší a pri odpovedi o úspechu alebo „Žiadne uchovávané údaje“ použije stav; skontrolovaná odpoveď sa pri opätovnom prehľadaní ani pri `monitor --reclassify` znova neoznačí. Oznámenia o nedoručení prechádzajú rovnakou kontrolou, a nedoručenie, ktoré cituje `Message-ID` odoslané Delistd, sa tiež počíta ako overené; každé iné pre adresu skutočného sprostredkovateľa sa hlási ako neoverené a vymaže sa len pomocou `bounces clear --include-unverified`. Stránka odpovede a `delistd pipeline replies` uvádzajú, prečo jej odosielateľ nebol overený.

**Ručné určenie typu odpovede.** Keď klasifikátor nevie určiť, čo odpoveď znamená („We do not hold any personal data about you“, „The data related to the details you provided has been deleted“), otvorte ju z „Vyžaduje kontrolu“ a na stránke kontroly použite „Typ nastavte sami“: dokončené, žiadne údaje, vyžaduje formulár, vyžaduje potvrdenie alebo zamietnuté. Typ sa uloží s plnou istotou, príznaky sa zrušia, opätovné prehľadanie ani `delistd monitor --reclassify` ho nezmení a posledná žiadosť sprostredkovateľa sa presunie do zodpovedajúcej fázy, rovnako ako keby odpoveď prišla takto klasifikovaná (odpoveď staršia než posledné odoslanie fázu nemení). CLI robí to isté pomocou `delistd pipeline replies --needs-review` na vypísanie a `delistd pipeline review <id> [--type t]` na vyriešenie jednej.

**Urgenčné listy.** Keď je zapnuté `options.followup`, sprostredkovateľ, ktorý po uplynutí lehoty neodpovedal vôbec, dostane pri ďalšom odosielaní urgenčný list (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`); v histórii a v správe s dôkazmi sa zobrazí pod názvom tejto šablóny. Akákoľvek odpoveď, vrátane vráteného e-mailu alebo nezaradenej odpovede, spôsobí, že ďalšie odoslanie je opäť bežná žiadosť, preto odpovede klasifikujte pred ďalším cyklom. Sprostredkovateľovi, ktorý mlčí aj po urgencii, sa znova nepíše až do `resend_after_days`; namiesto toho pripravte sťažnosť pomocou `delistd complaint`.

**Minimálne listy.** Keď je zapnuté `options.minimal_details`, listy obsahujú iba meno, e-mail a krajinu, preto počítajte s väčším počtom odpovedí „na vyhľadanie potrebujeme viac údajov“. Odpovedzte na ne ručne s údajmi, ktoré sprostredkovateľ žiada; je to zamýšľaný kompromis, nie chyba sprostredkovateľa.

**Odpovede z inej domény.** Odpoveď sa priradí sprostredkovateľovi najprv podľa domény odosielateľa, potom podľa jej subdomény (`mg.mailer.intelius.com` pre `intelius.com`). Vyhráva najbližšia indexovaná nadradená doména a zdieľané platformy ako `hubspot.com` nevlastnia žiadne subdomény.

Platforma na ochranu súkromia alebo helpdesk (OneTrust, Zendesk, Jira), ktorá odpovedá zo svojej vlastnej domény, sa priradí cez `Message-ID`, ktoré cituje v `In-Reply-To` alebo `References`: sprostredkovateľ je ten, ktorého žiadosť niesla toto id. Citované id je spôsob, akým sa odpoveď našla, takže úspech alebo „Žiadne uchovávané údaje“ od takého odosielateľa stále vyžaduje úspešný výsledok `dmarc` alebo `dkim`, inak sa zadrží na kontrolu.

Keď nič z toho nezodpovedá, `delistd monitor --unmatched` vypíše nedávnu poštu, ktorá vyzerá ako odpoveď (doména platformy na ochranu súkromia alebo predmet súvisiaci so súkromím), a `delistd monitor --attach <message-id> --broker <id>` zaradí jednu z nich pod sprostredkovateľa, ktorého uvediete. Čítate ju vy, takže sa počíta ako overená, a jej vlastné `Message-ID` sa uchová, aby sa ďalšia odpoveď platformy v tom vlákne priradila sama. Nič sa neuloží, kým ju nepripojíte.

Stále nepriradené: odpoveď z inej domény, ktorá necituje nič naše (mnohé systémy tiketov posielajú prvé potvrdenie ako nové vlákno), a odpoveď na žiadosť bez uloženého `Message-ID`, napríklad takú, ktorú ste označili ako odoslanú ručne.

**Ktorý profil dostane odpoveď.** Keď si schránku zdieľa viac profilov, odpoveď sa zaradí k profilu, ktorého e-mail niesol `Message-ID`, ktorý cituje (`In-Reply-To` alebo `References`). Odpoveď, ktorá necituje žiadny, ide k profilu, ktorý tomuto sprostredkovateľovi písal naposledy.

**Limity pripojenia.** `monitor` dáva každej schránke 30 sekúnd na pripojenie, 60 sekúnd na príkaz IMAP a 5 minút celkovo, aby zaseknutý server nemohol zablokovať prehľadávanie.

Keď odpoveď vybavíte, presuňte ju zo schránky (kôš je v poriadku: je to
vratné a nič tu kôš nevyprázdňuje).

## Odpoveď → akcia

Klasifikácie zodpovedajú `ResponseType` v `internal/inbox/response.go`.

| Odpoveď hovorí | Typ | Akcia |
|---|---|---|
| Vymazanie hotové / potlačené / „už o vás neuchovávame údaje“ | `success` | žiadna: archivujte e-mail |
| „Žiadny záznam / žiadna zhoda s vami“ od skutočného sprostredkovateľa | `no_data_held` („Žiadne uchovávané údaje“) | žiadna: stále je to skutočný sprostredkovateľ, budúce nové zozbieranie vás môže znova uviesť |
| „Nie sme sprostredkovateľ údajov“ / „len B2B, mimo rozsahu“ | `rejected` | skontrolujte jeho zásady ochrany osobných údajov. Ak nemá údaje o ľuďoch okrem vlastných zákazníkov: odstráňte záznam z `data/brokers.yaml` a potom skontrolujte spodnú hranicu počtu (nižšie). Ak má ľudí len v ich pracovnej úlohe: nastavte `b2b: true` a pridajte datovanú poznámku. Ak B2B spoločnosť žiada o vyradenie zo zoznamu: odstráňte ju a zapíšte do [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| „Týmto e-mailom to nespracujeme - použite náš webový formulár / portál“ | `form_required` | nastavte `email: ""`, nastavte/obnovte `opt_out_url` na formulár, ktorý uvádzajú, pridajte riadok `notes:` s dátumom |
| „Uchovávame údaje len pre krajinu X; prestaňte nám posielať žiadosti z iných krajín“ | - | nastavte `countries: [XX]` (kód ISO) a pridajte riadok `notes:` s dátumom; ak žiadajú odstránenie, záznam radšej odstráňte |
| Nekoná bez dokladu totožnosti vydaného štátom | - | najprv odmietnite pomocou `delistd pipeline refuse-id <id> --send` (žiadosti podľa GDPR a UK GDPR). Ak trvajú na svojom: nastavte `category: requires-id`, pridajte riadok `notes:` s dátumom (používatelia túto kategóriu hromadne vylučujú) |
| Potvrdzovací / overovací odkaz na kliknutie | `confirmation_required` | kliknite naň (alebo spustite `delistd confirm`): žiadna zmena údajov. `confirm` otvára len odkazy `https` na vlastnej doméne sprostredkovateľa |
| „Uchovávame len mobilné reklamné identifikátory; pošlite svoje MAID / IDFA / AAID“ | ľubovoľný (príznak, nie typ) | Označené „Žiada o reklamný identifikátor“. Odpovedzte pomocou `delistd pipeline reply-adid <id> [--label phone] --send` alebo políčka „Odpovedať reklamným identifikátorom“ na stránke kontroly. Identifikátor pochádza z `advertising_ids` profilu a odíde raz, na vlastnú adresu sprostredkovateľa. Nikdy ho nevkladajte do šablóny žiadosti ani do `notes:`. Odpovede uložené skôr dostanú príznak po `delistd monitor --reclassify` |
| Vrátený e-mail / mŕtva adresa | `bounced` | `delistd bounces mark <id>`, alebo ručne nastavte `email: ""` + poznámku s dátumom. Nikdy neodstraňujte skutočného sprostredkovateľa kvôli vrátenému e-mailu: `MarkEmailUnreachable` v `internal/broker/broker.go` existuje preto, aby záznam prežil pre neskoršiu funkčnú adresu |
| Odmieta na základe skutočnej zákonnej výnimky (FCRA / GLBA / DPPA), skutočná slepá ulička | `rejected` | nastavte `email: ""`, pridajte riadok `notes:` s dátumom s uvedením základu; riadok ponechajte (pozri záznam `goodhire`) |

Odpoveď `no_data_held` nevyžaduje akciu, ale najprv ju skontrolujte: žiadosť sa presunie do „Žiadne uchovávané údaje“ iba vtedy, keď je odpoveď istá (aspoň 0,7) a nie je označená na kontrolu. Predmety ako „not found“ alebo „no record“ sa samy osebe nepovažujú za odmietnutia; rozhoduje telo správy. Použite akciu reklasifikácie (`monitor --reclassify`) na staršiu odpoveď, ktorá stále ukazuje `rejected` a číta sa ako „žiadny záznam“. Podmienené odpovede a žiadosti o overenie totožnosti stále vyžadujú kontrolu.

Reklasifikácia pracuje z uloženého textu, bez sťahovania pošty. Vyrieši aktuálnu žiadosť a nahradenú čakajúcu prácu iba vtedy, keď je posledná odpoveď istá, a zachová novšie žiadosti a úlohy, dokončenú alebo preskočenú prácu, ručný postup v pipeline, pôvodné správy a poznámky k úlohám.

„Odstrániť záznam“ vs. „vymazať e-mail“ je vec úsudku: odstráňte, keď
spoločnosť skutočne nie je sprostredkovateľ a nie je k čomu sa vracať; vymažte e-mail + pridajte
poznámku, keď je to sprostredkovateľ, ktorého e-mailom nezastihnete, alebo slepá ulička, ktorú stojí za to
si pamätať.

## Úprava `data/brokers.yaml`

- **Poznámky s dátumom**: `notes: '<zhrnutie> (YYYY-MM-DD): <detail, podľa potreby s citáciou odpovede>'`. K existujúcej poznámke pripíšte, nenahrádzajte jej históriu.
- **Commity**: pokiaľ je to praktické, jedna zmena jedného záznamu na commit, s rozsahom `fix(brokers):` alebo `chore(brokers):`. Conventional Commits; release-please ich číta.
- **Generované súbory**: `site/data/brokers.json` a `site/data/guides.json` vytvára `delistd guides` a sú ignorované v gite; Hugo z nich zostavuje stránky návodov (`site/content/brokers/_content.gotmpl`). Pri úprave údajov ich nepregenerujte.
- **Spodná hranica počtu**: po každom pridaní/odstránení spustite `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, web a webová stránka nastavenia všetky tvrdia „1,400+“: udržte skutočný počet na úrovni aspoň 1 400 alebo ich všetky opravte ([auditing.md](auditing.md#the-public-count-claim)). CI `internal/broker` tiež zlyhá pod `MinSaneBrokerCount` (200).
