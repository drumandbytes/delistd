<!-- description: Jak zacházet s odpověďmi zprostředkovatelů dat na vaše žádosti o výmaz: potvrzení, ověření totožnosti, odmítnutí a co Delistd klasifikuje automaticky. -->

# Zpracování odpovědí zprostředkovatelů

Co dělat, když zprostředkovatel dat odpoví na žádost o výmaz. Většina odpovědí
nevyžaduje změnu v repozitáři; ty, které ano, jsou fakta o samotném zprostředkovateli
zaznamenaná v `data/brokers.yaml`.

## Jak odpovědi k vám přicházejí

Odpovědi přistávají ve schránce, ze které jste odesílali. `delistd monitor` stahuje
poštu z domén zprostředkovatelů přes IMAP, každou klasifikuje (`internal/inbox/classify.go`)
a zapisuje řádky historie a pipeline; `delistd pipeline` ukazuje, co ještě vyžaduje
člověka. Číst doručenou poštu ručně je táž práce bez zápisů do databáze.

Stav každé žádosti (odeslána, přijetí potvrzeno, potvrzena, po lhůtě) žije ve vaší schránce
a v historii SQLite; ne v tomto repozitáři. Do `data/brokers.yaml` patří jen fakta
o *samotném zprostředkovateli*. Proč tu není soubor se stavem kontrol, viz
[EU-NOTES.md](../EU-NOTES.md).

**Neověření odesílatelé.** Hlavičku `From` lze zfalšovat, takže odpovědi, která vypadá jako úspěch nebo „Žádná uchovávaná data“, se věří jen tehdy, když za odesílatele ručil přijímající server (`dmarc=pass`, nebo `dkim=pass` pro doménu odesílatele) nebo odpověď cituje `Message-ID` e-mailu, který Delistd tomuto zprostředkovateli poslal. Jinak se uloží, označí jako „Vyžaduje kontrolu“ s jistotou omezenou na 0,5 a neposune stav žádosti; stránka „Průběh“ ji ukáže, abyste si ji přečetli. Hlavičce `Authentication-Results` se věří jen tehdy, když její authserv-id odpovídá doméně hostitele schránky, známému poskytovateli nebo `inbox.auth_server_id`, a DKIM musí být podepsán doménou odesílatele (`header.d`; `header.i` jen jako záloha; uvolněné zarovnání). Pošta bez důvěryhodné hlavičky se počítá jako neověřená, ne jako zfalšovaná. „Označit jako zkontrolované“ příznak smaže a u odpovědi s úspěchem nebo bez dat použije stav; zkontrolovaná odpověď se při novém prohledání ani při `monitor --reclassify` znovu neoznačí. Zprávy o nedoručení procházejí stejnou kontrolou a zpráva o nedoručení, která cituje `Message-ID` odeslané Delistd, se také počítá jako ověřená; jakákoli jiná pro skutečnou adresu zprostředkovatele se hlásí jako neověřená a vymaže se jen příkazem `bounces clear --include-unverified`. Stránka odpovědi a `delistd pipeline replies` uvádějí, proč její odesílatel nebyl ověřen.

**Nastavení typu odpovědi ručně.** Když klasifikátor nepozná, co odpověď znamená („We do not hold any personal data about you“, „The data related to the details you provided has been deleted“), otevřete ji z „Vyžaduje kontrolu“ a na stránce kontroly použijte „Typ nastavte sami“: dokončeno, žádná data nevedena, vyžadován formulář, vyžadováno potvrzení nebo odmítnuto. Typ se uloží s plnou jistotou, příznaky se smažou, nové prohledání ani `delistd monitor --reclassify` ho nezmění a poslední žádost zprostředkovatele přejde do odpovídající fáze, stejně jako kdyby odpověď přišla takto klasifikovaná (u odpovědi starší než poslední odeslání se fáze nemění). CLI dělá totéž: `delistd pipeline replies --needs-review` je vypíše a `delistd pipeline review <id> [--type t]` jednu vyřídí.

**Urgence.** Když je zapnuto `options.followup`, zprostředkovatel, který po lhůtě vůbec neodpověděl, dostane při dalším odeslání urgenci (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`); v historii a ve zprávě s důkazy se zobrazí pod názvem této šablony. Jakákoli odpověď, včetně zprávy o nedoručení nebo neklasifikované, způsobí, že další odeslání je opět běžná žádost, proto odpovědi před dalším cyklem klasifikujte. Zprostředkovatel, který po urgenci stále mlčí, se znovu neoslovuje až do `resend_after_days`; místo toho připravte stížnost pomocí `delistd complaint`.

**Minimální dopisy.** Když je zapnuto `options.minimal_details`, dopisy obsahují jen jméno, e-mail a zemi, takže počítejte s více odpověďmi typu „potřebujeme více informací, abychom vás našli“. Odpovězte na ně ručně dalšími údaji, které zprostředkovatel žádá; je to záměrná výměna, ne chyba zprostředkovatele.

**Odpovědi z jiné domény.** Odpověď se ke zprostředkovateli přiřadí nejprve podle domény odesílatele, poté podle její subdomény (`mg.mailer.intelius.com` pro `intelius.com`). Vyhrává nejbližší indexovaný rodič a sdílené platformy jako `hubspot.com` žádné subdomény nevlastní.

Platforma pro ochranu soukromí nebo helpdesk (OneTrust, Zendesk, Jira), který odpovídá ze své vlastní domény, se přiřadí přes `Message-ID`, které cituje v `In-Reply-To` nebo `References`: zprostředkovatel je ten, jehož žádost toto id nesla. Citované id je způsob, jak se odpověď našla, takže úspěch nebo „Žádná uchovávaná data“ od takového odesílatele stále potřebuje úspěšný výsledek `dmarc` nebo `dkim`, jinak se drží ke kontrole.

Když nic z toho nesedí, `delistd monitor --unmatched` vypíše nedávnou poštu, která vypadá jako odpověď (doména platformy pro ochranu soukromí nebo předmět týkající se soukromí), a `delistd monitor --attach <message-id> --broker <id>` ji zařadí ke zprostředkovateli, kterého uvedete. Čtete ji vy, takže se počítá jako ověřená, a její vlastní `Message-ID` se uchová, aby další odpověď platformy ve stejném vlákně sedla sama. Dokud nepřipojíte, nic se neukládá.

Stále nepřiřazená zůstává odpověď z jiné domény, která necituje nic z našeho (mnoho systémů ticketů posílá první potvrzení jako nové vlákno), a odpověď na žádost bez uloženého `Message-ID`, například označenou jako odeslanou ručně.

**Který profil dostane odpověď.** Když si schránku sdílí několik profilů, odpověď se zařadí k profilu, jehož e-mail nesl citované `Message-ID` (`In-Reply-To` nebo `References`). Odpověď, která žádné necituje, jde k profilu, který tomuto zprostředkovateli psal naposledy.

**Limity připojení.** `monitor` dává každé schránce 30 sekund na připojení, 60 sekund na jeden příkaz IMAP a celkem 5 minut, aby zaseknutý server nemohl zablokovat prohledávání.

Jakmile odpověď vyřídíte, přesuňte ji z doručené pošty (Koš je v pořádku: je to
vratné a nic tu koš nevyprazdňuje).

## Odpověď → akce

Klasifikace odpovídají `ResponseType` v `internal/inbox/response.go`.

| Odpověď říká | Typ | Akce |
|---|---|---|
| Výmaz proveden / potlačeno / „už o vás data nevedeme“ | `success` | žádná: poštu archivujte |
| „Žádný záznam / žádná shoda s vámi“ od skutečného zprostředkovatele | `no_data_held` (Žádná uchovávaná data) | žádná: stále jde o skutečného zprostředkovatele, budoucí nové stažení vás může znovu zapsat |
| „Nejsme zprostředkovatel dat“ / „jen B2B, mimo rozsah“ | `rejected` | zkontrolujte jeho zásady ochrany osobních údajů. Pokud nemá údaje o lidech kromě vlastních zákazníků: odeberte záznam z `data/brokers.yaml` a pak zkontrolujte spodní hranici počtu (níže). Pokud má lidi jen v jejich pracovní roli: nastavte `b2b: true` a přidejte datovanou poznámku. Pokud B2B společnost žádá o vyřazení ze seznamu: odeberte ji a zapište ji do [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| „Tohle e-mailem nezpracujeme - použijte náš webový formulář / portál“ | `form_required` | nastavte `email: ""`, nastavte/obnovte `opt_out_url` na formulář, který uvedli, přidejte datovaný řádek `notes:` |
| „Máme data jen pro zemi X; přestaňte nám posílat žádosti odjinud“ | - | nastavte `countries: [XX]` (kód ISO) a přidejte datovaný řádek `notes:`; pokud žádají o odstranění, odeberte raději záznam |
| Bez dokladu totožnosti vydaného státem nejednají | - | nejprve odmítněte pomocí `delistd pipeline refuse-id <id> --send` (žádosti podle GDPR a UK GDPR). Pokud trvají na svém: nastavte `category: requires-id`, přidejte datovaný řádek `notes:` (uživatelé tuto kategorii hromadně vylučují) |
| Potvrzovací / ověřovací odkaz ke kliknutí | `confirmation_required` | klikněte na něj (nebo spusťte `delistd confirm`): žádná změna dat. `confirm` otevírá jen odkazy `https` na vlastní doméně zprostředkovatele |
| „Máme jen mobilní reklamní identifikátory; pošlete svůj MAID / IDFA / AAID“ | jakýkoli (příznak, ne typ) | Označeno „Žádá o reklamní identifikátor“. Odpovězte `delistd pipeline reply-adid <id> [--label phone] --send` nebo polem „Odpovědět reklamním identifikátorem“ na stránce kontroly. ID pochází z `advertising_ids` profilu a odchází jednou, na vlastní adresu zprostředkovatele. Nikdy ho nevkládejte do šablony žádosti ani do `notes:`. Dříve uložené odpovědi příznak dostanou po `delistd monitor --reclassify` |
| Vrácená zpráva / mrtvá adresa | `bounced` | `delistd bounces mark <id>`, nebo ručně nastavte `email: ""` + datovaná poznámka. Skutečného zprostředkovatele kvůli vrácené zprávě nikdy nemažte: `MarkEmailUnreachable` v `internal/broker/broker.go` existuje, aby záznam přežil pro pozdější funkční adresu |
| Odmítnutí na základě skutečné zákonné výjimky (FCRA / GLBA / DPPA), skutečná slepá ulička | `rejected` | nastavte `email: ""`, přidejte datovaný řádek `notes:` s uvedením právního základu; řádek ponechte (viz záznam `goodhire`) |

Odpověď `no_data_held` nevyžaduje žádnou akci, ale nejdřív ji zkontrolujte: žádost přejde do stavu „Žádná uchovávaná data“ jen tehdy, když je odpověď jistá (alespoň 0,7) a není označena ke kontrole. Předměty jako „not found“ nebo „no record“ samy o sobě neplatí za odmítnutí; rozhoduje tělo zprávy. U starší odpovědi, která stále ukazuje `rejected` a čte se jako „žádný záznam“, použijte akci reklasifikace (`monitor --reclassify`). Podmíněné odpovědi a žádosti o ověření totožnosti stále vyžadují kontrolu.

Reklasifikace pracuje z uloženého textu, bez stahování pošty. Vyřeší aktuální žádost a nahrazené čekající práce jen tehdy, když je nejnovější odpověď jistá, a ponechá novější žádosti a úkoly, dokončenou nebo přeskočenou práci, ruční postup v pipeline, původní zprávy a poznámky k úkolům.

„Odebrat záznam“ oproti „vymazat e-mail“ je věc úsudku: odstraňte, když
firma skutečně není zprostředkovatel a není k čemu se vracet; vymažte
e-mail a přidejte poznámku, když jde o zprostředkovatele, kterého e-mailem
prostě nezastihnete, nebo o slepou uličku, kterou stojí za to si pamatovat.

## Úprava `data/brokers.yaml`

- **Datované poznámky**: `notes: '<shrnutí> (YYYY-MM-DD): <detail, případně s citací odpovědi>'`. K existující poznámce připisujte, historii nenahrazujte.
- **Commity**: pokud je to praktické, jedna změna jednoho záznamu na commit, s rozsahem `fix(brokers):` nebo `chore(brokers):`. Conventional Commits; release-please je čte.
- **Generované soubory**: `site/data/brokers.json` a `site/data/guides.json` vytváří `delistd guides` a jsou ignorovány gitem; Hugo z nich sestavuje stránky průvodců (`site/content/brokers/_content.gotmpl`). Kvůli úpravě dat je negenerujte znovu.
- **Spodní hranice počtu**: po každém přidání či odebrání spusťte `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, web a stránka nastavení ve webovém rozhraní všechny uvádějí „1,400+“: udržujte skutečný počet na 1 400 nebo výše, nebo je všechny opravte ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI také selže pod `MinSaneBrokerCount` (200).
