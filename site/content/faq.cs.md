---
title: "Otázky a odpovědi"
description: "Srozumitelné odpovědi o Delistd: co dělá, co od vás potřebuje, kam míří vaše data, co od zprostředkovatelů čekat a co si připravit na placenou instalační schůzku."
---

## Základy

### Co Delistd dělá?

Z vašeho vlastního e-mailového účtu odesílá žádosti o výmaz dat zprostředkovatelům na svém seznamu, formulované podle toho, kde žijete (článek 17 GDPR pro EU, Spojené království a EHP; CCPA pro Kalifornii). Čte odpovědi, třídí je a ukazuje, které od vás něco vyžadují. Uchovává záznam o tom, co bylo odesláno a kdy.

### Je to opravdu zdarma?

Ano. Nástroj, seznam zprostředkovatelů i dokumentace jsou pod licencí MIT. [Placená pomoc s nastavením](/cs/support/) existuje pro ty, kdo by to nechtěli dělat sami, a nic v nástroji se zákazníkům nezadržuje.

### Kam moje data putují?

Vaše údaje zůstávají ve vašem počítači, dokud je neodešlete zprostředkovateli. Žádosti odcházejí z vaší e-mailové schránky zprostředkovatelům. Nic nejde projektu Delistd: žádný účet, žádná synchronizace, žádná telemetrie. Podrobnosti jsou na [stránce o ochraně soukromí](/cs/privacy/).

### Musím být technicky zdatný?

Ne. [Návod krok za krokem](/docs/) je psaný pro lidi, kteří nikdy nepoužívali příkazový řádek, a zabere asi 15 minut. Pokud byste chtěli mít někoho po boku, podívejte se na [placené nastavení](/cs/support/).

## Co potřebuje

### Co potřebuji?

Počítač s macOS, Windows nebo Linuxem (není to mobilní aplikace), e-mailovou adresu, ze které se bude odesílat, a své jméno a ideálně i poštovní adresu, protože podle nich zprostředkovatelé přiřazují žádosti k záznamům.

### Proč heslo aplikace a ne moje běžné heslo?

Heslo aplikace je samostatné 16místné heslo, které váš poskytovatel vytvoří pro jednu aplikaci. Umí jen odesílat a číst poštu a můžete ho kdykoli smazat. Vaše skutečné heslo se Delistd nikdy nepředává. Takto fungují Gmail, iCloud a Fastmail; Outlook.com, Hotmail a Live používají přihlášení Microsoft; Proton Mail vyžaduje aplikaci Bridge.

### Mám použít svou hlavní e-mailovou adresu?

Můžete, ale samostatná adresa pro žádosti o výmaz drží odpovědi i případný nový spam mimo vaši hlavní schránku. Doporučujeme ji, a pokud chcete, vytvoříme ji s vámi na instalační schůzce.

### Nechci žádnému nástroji dávat přístup ke své poště.

Pak použijte možnost „odeslat si je sám“. Delistd každý e-mail připraví a vy ho odešlete ze své poštovní aplikace a označíte jako odeslaný. Je to pomalejší, a proto spousta lidí pár žádostí odešle ručně a zbytek nechá na Delistd.

## Co čekat

### Smažou zprostředkovatelé všechno?

Ne všichni a nikdo nemůže slíbit, že ano. Někteří jednají rychle, někteří žádají formulář nebo doklad totožnosti, někteří neodpoví nikdy. Delistd zaznamenává, co kdo odpověděl, a v pravidelných intervalech žádosti odesílá znovu, protože zprostředkovatelé lidi zapisují opakovaně. Pokud zprostředkovatel lhůtu ignoruje, je exportovaná zpráva vaším důkazem pro stížnost u úřadu pro ochranu osobních údajů. Viz [Když vás zprostředkovatel ignoruje](/cs/guides/when-a-broker-ignores-you/).

### Jak dlouho to trvá?

Podle GDPR musí zprostředkovatel odpovědět do jednoho měsíce, což lze ve složitých případech prodloužit. Kalifornský zákon dává 45 dní. Odpovědi přicházejí v průběhu týdnů, takže počítejte s opakovaným odesláním.

### Zjistí Delistd, kde se moje data nacházejí?

Ne. Posílá žádosti zprostředkovatelům ze svého seznamu, kteří odpovídají vaší zemi a nastavení. Nehledá vaše údaje na webu a neví, kteří zprostředkovatelé je mají. Mnozí proto odpovědí, že nic nemají, a každý z nich pak údaje z vašeho dopisu viděl. Před prvním odesláním ukáže, o kolik firem jde, a umožní výběr zúžit. Nemůže ověřit, že zprostředkovatel skutečně něco smazal, pouze zaznamenat, co odpověděl.

## Seznam a dopisy

### Kolik zprostředkovatelů je na seznamu?

Přes 1 300: ve verzi 3.7 je to 1 371 záznamů. 1 093 má e-mailovou adresu, na kterou Delistd odesílá. 278 žádnou nemá: 229 z nich má formulář pro odhlášení, který vyplníte sami, a 49 dnes nemá žádnou funkční cestu. Asi 260 záznamů uchovává údaje jen z jedné země a pro profily z jiných zemí se přeskakují. Menší, ručně zkontrolovaný seznam 81 zprostředkovatelů je dostupný přes `send --list verified`. Všechny ukazuje [adresář zprostředkovatelů](/cs/brokers/).

### Který dopis se odesílá?

Ten pro vaši zemi: dopis podle GDPR pro EU, EHP a Spojené království, jinak šablona, kterou si zvolíte. Kalifornie a Colorado mají vlastní (CCPA a Colorado Privacy Act) a každá z 20 zemí s místním zákonem o ochraně údajů, od Brazílie, Mexika a Argentiny po Japonsko, Turecko, Saúdskou Arábii a Singapur, dostává dopis podle vlastního zákona. Viz [dopisy a úřady](/templates/).

### Které jazyky podporuje?

Rozhraní je ve 35 jazycích. Dopisy podle GDPR odcházejí v jazyce zprostředkovatele, pokud existuje překlad (24 jazyků včetně angličtiny), a stížnosti se píší ve 24 jazycích. Viz [jazyky](/languages/).

### Komu si mám stěžovat, když mě zprostředkovatel ignoruje?

Svému úřadu pro ochranu osobních údajů. Delistd jich uvádí 61 z celého světa a příkazy `delistd export` a `delistd complaint` použijí ten pro vaši zemi. Viz [Když vás zprostředkovatel ignoruje](/cs/guides/when-a-broker-ignores-you/).

### Mohu věřit odpovědi, že moje data byla smazána?

Jen do té míry, do jaké lze ověřit odesílatele. Odpověď, která tvrdí úspěch nebo „žádná data nevedeme“, změní váš stav jen tehdy, když za odesílatele ručil přijímající poštovní server nebo když odpověď cituje vaši zprávu. Jinak ji Delistd uchová, označí k přečtení a stav nechá beze změny. Nemůže ani potvrdit, že zprostředkovatel opravdu cokoli smazal.

### Je počet odeslaných e-mailů omezen?

Ano. Ve výchozím stavu 450 za klouzavých 24 hodin, počítáno pro celou schránku, takže dva profily odesílající z jednoho účtu limit sdílejí. Zprostředkovatelé, u kterých ještě běží čekací doba, se přeskakují (31 dní, pokud neodpověděli, 180, pokud potvrdili smazání nebo žádná data nemají), a opětovné spuštění `delistd send` pokračuje tam, kde skončilo.

### Proč byla aktualizace seznamu odmítnuta?

Aktualizace seznamu zprostředkovatelů, ve které více než 20 % záznamů změnilo e-mailovou adresu, odkaz pro odhlášení nebo web, nebo bylo přidáno či odebráno, se odmítne, protože seznam určuje, kam se vaše osobní údaje posílají. Pokud to čekáte (velká oprávněná aktualizace se počítá také), spusťte `delistd update-brokers --force`; tlačítko ve webovém rozhraní ji nikdy nevynutí.

## Účty, které mažete sami

### Smaže Delistd můj účet na Facebooku, Amazonu nebo Spotify?

Ne. Tyto služby žádosti o výmaz e-mailem nepřijímají. [Kontrolní seznam účtů](/accounts/) obsahuje 1 589 služeb se stránkou, kde účet smažete nebo požádáte o výmaz svých údajů, podle kategorie a země. Každý odkaz otevíráte sami.

### Může službě napsat e-mail za mě?

U deseti služeb, jejichž vlastní stránka uvádí, že se má žádost poslat e-mailem, ano, ale jen pokud to zapnete (Nastavení, Kontrolní seznam účtů), jen u účtů, které jste označili jako své, a až poté, co si koncept přečtete a odešlete. Adresa je pevně daná kontrolním seznamem, služba dostane nejvýše jeden e-mail za 25 dní a automatizace je nikdy neodesílá. Odpovědi se přiřadí k účtu a zobrazí se u něj.

### Co se stane s těmito odpověďmi v mé schránce?

Vyberete si: přesunout je do složky Delistd (výchozí), označit jako přečtené, dát jim v Gmailu štítek a nechat je v doručené poště, nebo je nechat být.

## Zabezpečení

### Je bezpečné nechat webové rozhraní spuštěné?

Naslouchá pouze na localhostu a nemá přihlášení, takže to tak nechte. Hesla k poště jsou zašifrována klíčem vázaným na váš počítač a lze je zamknout přístupovou frází. [Stránka o zabezpečení](/cs/security/) vysvětluje, co se ukládá a co která kontrola dělá.

## Placené instalační schůzky

### Co mám mít na schůzku připraveno?

- Počítač, do kterého můžete instalovat software (macOS, Linux nebo Windows).
- E-mailový účet, který rádi věnujete žádostem o výmaz, nebo ho vytvoříme společně.
- Telefon, pokud vám poskytovatel e-mailu při přihlášení posílá kód.
- Své jméno a poštovní adresu, kterou mají zprostředkovatelé používat.

Doklad totožnosti ani technické znalosti nepotřebujete.

### Co vidíte a co si uchováváte?

Během schůzky můžeme vidět vaši obrazovku. Nic se nenahrává. Heslo ke schránce zadáváte sami na svém počítači, nikdy ho nedostaneme a po schůzce si nezachováváme žádný přístup.

### Jak se objednám, zaplatím a změním termín?

Dostanete nabídku s konečnou cenou, domluvíme termín e-mailem a zaplatíte kartou. Termíny se nabízejí nejméně 24 hodin předem. Cokoli dřívějšího je jen po dohodě, za příplatek 10 €. Schůzku můžete zdarma přesunout s upozorněním 24 hodin předem. Úplné znění je v [podmínkách](/support/terms/).

### Nabízíte hostovanou verzi?

Ne. Hostovaná kopie by znamenala uchovávat přihlašovací údaje k vaší schránce i vaše osobní údaje, proto nástroj běží na vašem vlastním počítači.

Něco na této stránce chybí, nebo byste rádi napsali pár slov o tom, jak vám Delistd fungoval? Použijte [formulář zpětné vazby na GitHubu](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), nebo pište na [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}), pokud GitHub nepoužíváte.
