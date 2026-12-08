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

Stav každé žádosti (odeslána, potvrzena, přijata, po lhůtě) žije ve vaší schránce
a v historii SQLite; ne v tomto repozitáři. Do `data/brokers.yaml` patří jen fakta
o *samotném zprostředkovateli*. Proč tu není soubor se stavem kontrol, viz
[EU-NOTES.md](../EU-NOTES.md).

**Neověření odesílatelé.** Hlavičku `From` lze zfalšovat, takže odpovědi, která vypadá jako úspěch nebo „žádná data nejsou vedena“, se věří jen tehdy, když za odesílatele ručil přijímající server (`dmarc=pass`, nebo `dkim=pass` pro doménu odesílatele) nebo odpověď cituje `Message-ID` e-mailu, který Delistd tomuto zprostředkovateli poslal. Jinak se uloží, označí jako „needs review“ s jistotou omezenou na 0,5 a neposune fázi pipeline; stránka Pipeline ji ukáže, abyste si ji přečetli. Pošta bez hlavičky `Authentication-Results` se počítá jako neověřená, ne jako zfalšovaná. Zprávy o nedoručení procházejí stejnou kontrolou: ta pro skutečnou adresu zprostředkovatele bez úspěšného výsledku DMARC nebo DKIM se hlásí jako neověřená a nikdy se automaticky nevymaže.

**Který profil dostane odpověď.** Když si schránku sdílí několik profilů, odpověď se zařadí k profilu, jehož e-mail nesl citované `Message-ID` (`In-Reply-To` nebo `References`). Odpověď, která žádné necituje, jde k profilu, který tomuto zprostředkovateli psal naposledy.

**Limity připojení.** `monitor` dává každé schránce 30 sekund na připojení, 60 sekund na jeden příkaz IMAP a celkem 5 minut, aby zaseknutý server nemohl zablokovat prohledávání.

Jakmile odpověď vyřídíte, přesuňte ji z doručené pošty (Koš je v pořádku: je to
vratné a nic tu koš nevyprazdňuje).

## Odpověď → akce

Klasifikace odpovídají `ResponseType` v `internal/inbox/response.go`.

| Odpověď říká | Typ | Akce |
|---|---|---|
| Výmaz proveden / potlačeno / „už o vás data nevedeme“ | `success` | žádná: poštu archivujte |
| „Žádný záznam / žádná shoda s vámi“ od skutečného zprostředkovatele | `no_data_held` (No data held) | žádná: stále jde o skutečného zprostředkovatele, budoucí nové stažení vás může znovu zapsat |
| „Nejsme zprostředkovatel dat“ / „jen B2B, mimo rozsah“ | `rejected` | odeberte záznam z `data/brokers.yaml` a pak zkontrolujte spodní hranici počtu (níže) |
| „Tohle e-mailem nezpracujeme - použijte náš webový formulář / portál“ | `form_required` | nastavte `email: ""`, nastavte/obnovte `opt_out_url` na formulář, který uvedli, přidejte datovaný řádek `notes:` |
| „Máme data jen pro zemi X; přestaňte nám posílat žádosti odjinud“ | - | nastavte `countries: [XX]` (kód ISO) a přidejte datovaný řádek `notes:`; pokud žádají o odstranění, odeberte raději záznam |
| Bez dokladu totožnosti vydaného státem nejednají | - | nastavte `category: requires-id`, přidejte datovaný řádek `notes:` (uživatelé tuto kategorii hromadně vylučují) |
| Potvrzovací / ověřovací odkaz ke kliknutí | `confirmation_required` | klikněte na něj (nebo spusťte `delistd confirm`): žádná změna dat. `confirm` otevírá jen odkazy `https` na vlastní doméně zprostředkovatele |
| Vrácená zpráva / mrtvá adresa | `bounced` | `delistd mark-bounced <id>`, nebo ručně nastavte `email: ""` + datovaná poznámka. Skutečného zprostředkovatele kvůli vrácené zprávě nikdy nemažte: `MarkEmailUnreachable` v `internal/broker/broker.go` existuje, aby záznam přežil pro pozdější funkční adresu |
| Odmítnutí na základě skutečné zákonné výjimky (FCRA / GLBA / DPPA), skutečná slepá ulička | `rejected` | nastavte `email: ""`, přidejte datovaný řádek `notes:` s uvedením právního základu; řádek ponechte (viz záznam `goodhire`) |

Odpověď `no_data_held` nevyžaduje žádnou akci, ale nejdřív ji zkontrolujte: žádost přejde do stavu „No data held“ jen tehdy, když je odpověď jistá (alespoň 0,7) a není označena ke kontrole. Předměty jako „not found“ nebo „no record“ samy o sobě neplatí za odmítnutí; rozhoduje tělo zprávy. U starší odpovědi, která stále ukazuje `rejected` a čte se jako „žádný záznam“, použijte akci reklasifikace (`monitor --reclassify`). Podmíněné odpovědi a žádosti o ověření totožnosti stále vyžadují kontrolu.

Reklasifikace pracuje z uloženého textu, bez stahování pošty. Vyřeší aktuální žádost a nahrazené čekající práce jen tehdy, když je nejnovější odpověď jistá, a ponechá novější žádosti a úkoly, dokončenou nebo přeskočenou práci, ruční postup v pipeline, původní zprávy a poznámky k úkolům.

„Odebrat záznam“ oproti „vymazat e-mail“ je věc úsudku: odstraňte, když
firma skutečně není zprostředkovatel a není k čemu se vracet; vymažte
e-mail a přidejte poznámku, když jde o zprostředkovatele, kterého e-mailem
prostě nezastihnete, nebo o slepou uličku, kterou stojí za to si pamatovat.

## Úprava `data/brokers.yaml`

- **Datované poznámky**: `notes: '<shrnutí> (YYYY-MM-DD): <detail, případně s citací odpovědi>'`. K existující poznámce připisujte, historii nenahrazujte.
- **Commity**: pokud je to praktické, jedna změna jednoho záznamu na commit, s rozsahem `fix(brokers):` nebo `chore(brokers):`. Conventional Commits; release-please je čte.
- **Generované soubory**: `site/data/brokers.json` a `site/data/guides.json` vytváří `delistd guides` a jsou ignorovány gitem; Hugo z nich sestavuje stránky průvodců (`site/content/brokers/_content.gotmpl`). Kvůli úpravě dat je negenerujte znovu.
- **Spodní hranice počtu**: po každém přidání či odebrání spusťte `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, web a stránka nastavení ve webovém rozhraní všechny uvádějí „1,300+“: udržujte skutečný počet na 1 300 nebo výše, nebo je všechny opravte ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI také selže pod `MinSaneBrokerCount` (200).
