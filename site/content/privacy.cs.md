---
title: "Ochrana soukromí"
description: "Co tento web shromažďuje (agregované počty návštěv bez cookies), co nástroj Delistd na vašem počítači neshromažďuje (nic o vašem používání k nám nedorazí) a co si Drumandbytes OÜ uchovává, když požádáte o placenou pomoc s nastavením."
---

Toto je překlad pro pohodlí; rozhodující je anglická verze.

Pod tímto názvem existují tři různé věci a odpovědi na ně jsou velmi odlišné: nástroj a tento web, které shromažďují téměř nic, a volitelná placená služba nastavení, která některé vaše údaje uchovává.

## Nástroj

Delistd běží na vašem vlastním počítači. Váš profil, zprostředkovatelé, které jste oslovili, i každá přijatá odpověď zůstávají v místní databázi na tomto počítači. Žádosti o výmaz odcházejí přímo z vaší e-mailové schránky ke zprostředkovateli.

Nic se nám neodesílá. Neexistuje účet, synchronizace ani telemetrie a v cestě není žádný náš server. Nemohli bychom vám říct, kolik lidí Delistd používá ani které zprostředkovatele oslovili, protože nic z toho nikdy nedostáváme.

Vyplývá to z toho, jak je nástroj postaven, a můžete si to ověřit ve zdrojovém kódu.

### Co opouští váš počítač

Toto jsou jediná spojení, která Delistd navazuje. Každé je vidět ve zdrojovém kódu.

| Kam | Co dostane | Kdy |
| --- | --- | --- |
| Váš poskytovatel e-mailu | Žádosti o výmaz, které odesíláte (SMTP), a přihlášení ke čtení odpovědí (IMAP). Pokud zapnete kopie (ve výchozím nastavení vypnuté), každý e-mail jde i na vaši vlastní adresu | Když odesíláte nebo hledáte odpovědi |
| Zprostředkovatelé dat | Samotná žádost: vaše jméno a údaje, které jste zadali, e-mailem z vaší vlastní schránky. Formuláře pro odhlášení a potvrzovací odkazy se otevírají na webu zprostředkovatele | Když odesíláte, vyplňujete formulář nebo potvrzujete odkaz |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Stažení veřejného seznamu zprostředkovatelů. Žádné vaše údaje; požadavek uvádí jen `delistd-update-brokers` | Jen když spustíte `delistd update` nebo stisknete tlačítko v Nastavení. Pokud zapnete upozornění na nové seznamy (ve výchozím stavu vypnuté), Delistd se ptá také jednou denně. Dotaz může odeslat také AI asistent připojený k Delistd. |
| Microsoft | Přihlášení u účtů Outlook.com, Hotmail a Live | Při přihlášení a při obnově tokenu |
| Váš AI asistent | Co vracejí nástroje, pokud spustíte `delistd mcp` a schválíte dávku | Jen dokud běží `delistd mcp` |

Nic dalšího se nekontaktuje. Delistd nekontroluje nové verze, nenačítá písma ani skripty z jiných webů a neodesílá zprávy o pádech. [Model zabezpečení a soukromí](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) uvádí, kde se každý z těchto bodů vynucuje v kódu.

### Přihlášení k Outlook.com

Microsoft u účtů Outlook.com, Hotmail a Live přijímá pouze OAuth. Pokud toto přihlášení použijete, schválíte Delistd na stránce samotného Microsoftu a váš počítač komunikuje přímo s Microsoftem. Přihlášení (obnovovací token) je uloženo ve vašem počítači, šifrované jako heslo, a používá se jen k odesílání vašich žádostí a čtení odpovědí. Drumandbytes zaregistrovalo aplikaci „Delistd“ u Microsoftu, ale nedostává žádné tokeny, žádnou poštu ani seznam toho, kdo se přihlásil. Microsoft jako poskytovatel vašeho účtu zpracovává přihlášení podle vlastních zásad ochrany soukromí. Microsoft na schvalovací stránce zobrazuje aplikaci jako od ověřeného vydavatele (Drumandbytes OÜ). Delistd můžete kdykoli odvolat v oprávněních aplikací svého účtu Microsoft.

## Tento web

Web tvoří statické stránky obsluhované přes Cloudflare Pages. Cloudflare stojí před
ním a vede dva druhy agregovaných počtů:

- Zobrazení stránek (Cloudflare Web Analytics): které stránky se navštěvují,
  zhruba kolikrát, a odkazující zdroje.
- Odkazy: který web nebo odkaz návštěvu přivedl: název odkazujícího webu (nebo
  krátká značka, kterou přidáváme do vlastních odkazů) a cesta stránky bez
  řetězce dotazu. Uchovává se tři měsíce.

Žádný z nich nenastavuje cookies, nepoužívá identifikátor napříč weby ani neukládá
vaši IP adresu. Nemáme žádnou možnost vás v nich vyčlenit, a proto také není
potřeba klikat přes cookie lištu.

Při poskytnutí této stránky je zapojen jeden zpracovatel:

| Kdo | Co vidí | Proč |
| --- | --- | --- |
| Cloudflare | Vaši IP adresu a hlavičky požadavku, jako každý webový server | Obsluha webu, agregované počty návštěvníků |

## Placené nastavení a podpora

Nástroj ani tento web nikdy nevidí vaše přihlašovací údaje ani odpovědi zprostředkovatelů. Pokud požádáte [Drumandbytes OÜ](/cs/support/) o nabídku nebo zaplatíte za pomoc s nastavením, jde o samostatný vztah a Drumandbytes OÜ (Estonsko, podrobnosti níže) je správcem údajů, které se ho týkají.

Co od vás shromažďujeme: vaše jméno a e-mailovou adresu, co nám sdělíte o svém nastavení (operační systém, země, poskytovatel pošty), zvolený čas a fakturační údaje na faktuře. Tyto údaje nám musíte poskytnout, abychom mohli vypracovat nabídku a odvést práci.

| Co | Proč | Jak dlouho |
| --- | --- | --- |
| Jméno, e-mailová adresa a to, co jste nám napsali | Abychom vám odpověděli, vypracovali nabídku a odvedli práci | Dokud je poptávka nebo práce otevřená; pokud se nestanete zákazníkem, poté smazáno |
| Korespondence se zákazníky | Abychom vám poskytli podporu a vyřídili případný nárok | Až tři roky po dokončení práce, poté smazáno |
| Fakturační údaje na faktuře | Abychom vám fakturovali a splnili své účetní povinnosti | Sedm let, jak vyžaduje estonský zákon o účetnictví |

Živé instalační schůzky se nenahrávají. Během schůzky můžeme vidět vaši obrazovku, která může zobrazovat váš profil nebo odpovědi zprostředkovatelů, ale nic z toho si neuchováváme. Heslo ke schránce zadáváte na svém vlastním počítači; nikdy ho nedostaneme, nezapisujeme si ho ani si po schůzce nezachováváme žádný přístup k vašemu stroji.

Kdo s tím dále nakládá: K provozu používáme několik poskytovatelů, kteří jednají podle našich pokynů:

| Kdo | S čím nakládají | Proč |
| --- | --- | --- |
| Stripe | Vaše platební údaje a faktura | Přijetí platby, doklady a případná daň |
| Náš poskytovatel e-mailu | Vaše zprávy k nám a od nás | Odpovídání vám |

Někteří z těchto poskytovatelů mohou údaje zpracovávat mimo EHP. Pokud tak činí, opírají se o záruky, které právo uznává, například rozhodnutí o odpovídající ochraně nebo standardní smluvní doložky. Vaše údaje neprodáváme ani je nepoužíváme k marketingu a neprovádíme o vás žádná automatizovaná rozhodnutí.

Zbytek upravují [podmínky placeného nastavení](/support/terms/).

## Právní základ

Agregovaná analytika bez cookies na veřejném webu: oprávněný zájem,
článek 6 odst. 1 písm. f) GDPR. Vědět zhruba, kolik lidí projekt najde, je
přiměřené a nelze tím nikoho identifikovat.

Placené nastavení a podpora: kroky, o které požádáte před uzavřením smlouvy,
a plnění smlouvy (článek 6 odst. 1 písm. b)), a uchovávání faktur, protože to
vyžaduje zákon (článek 6 odst. 1 písm. c)).

## Vaše práva

Z tohoto webu o vás neuchováváme žádné osobní údaje; nic se neukládá kromě
agregovaných počtů a toho, co si zpracovatelé uvedení výše uchovávají ve svých
vlastních protokolech. Není tedy co exportovat ani mazat.

Pokud jste nám psali nebo jste byli zákazníkem, můžete požádat, abychom sdělili,
co o vás uchováváme, abychom údaje opravili nebo smazali, omezili jejich
používání, poskytli vám je v použitelném formátu, nebo vznést námitku proti
jejich používání. Výmaz se netýká faktur, které musíme uchovávat ze zákona.
Tam, kde se opíráme o váš souhlas, ho můžete kdykoli odvolat. Napište na
<privacy@drumandbytes.com> a odpovíme do měsíce.

Pokud nástroj používáte, data jsou ve vašem počítači, pod vaší kontrolou. Smažte
databázi a jsou pryč.

## Kdo je odpovědný

Delistd provozuje Drumandbytes OÜ (registrační kód 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estonsko. S čímkoli na této stránce, včetně výše uvedených práv,
pište na <privacy@drumandbytes.com>.

Cokoli můžete také vznést veřejně jako
[issue na GitHubu](https://github.com/drumandbytes/delistd/issues/new).

Pokud se domníváte, že jsme to pochopili špatně, můžete si stěžovat u estonského
úřadu pro ochranu osobních údajů (Andmekaitse Inspektsioon, <https://www.aki.ee>) nebo,
pokud jste jinde v EU či EHP, u svého národního úřadu pro ochranu osobních údajů; viz [Úřady pro ochranu soukromí](/cs/authorities/).
