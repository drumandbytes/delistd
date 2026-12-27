<!-- description: Podrobný návod pre nových používateľov: stiahnutie Delistd, vytvorenie hesla aplikácie pre Gmail, spustenie sprievodcu nastavením a odoslanie prvých žiadostí o odstránenie. -->

# Začíname, krok za krokom

Tento návod je pre ľudí, ktorí nikdy nepoužívali príkazový riadok ani samostatne hostovaný nástroj. Zaberie asi 15 minút. Ak sa zaseknete, prejdite na [Riešenie problémov](#riešenie-problémov).

Delistd beží na vašom vlastnom počítači a nemá náš server. Kam idú vaše údaje:

- **Váš poskytovateľ e-mailu** (Gmail atď.): prijíma e-maily, ktoré Delistd odosiela, a umožňuje mu čítať odpovede pomocou vášho hesla aplikácie.
- **Sprostredkovatelia údajov**: prijímajú vaše žiadosti o odstránenie, ktoré obsahujú vaše meno a všetky údaje, ktoré ste zadali. Formuláre na odhlásenie a potvrdzovacie odkazy tiež otvárajú weby sprostredkovateľov. Dostane ich každý sprostredkovateľ, ktorému píšete, aj tí, pri ktorých sa ukáže, že o vás nič nemajú.
- **GitHub**: len ak kliknete na „Aktualizovať zoznam sprostredkovateľov“ (alebo spustíte `delistd update-brokers`), a vtedy Delistd stiahne verejný súbor. Neodosielajú sa žiadne vaše údaje.
- **Váš AI agent**: len ak zapnete experimentálnu [funkciu MCP](mcp.md).

Projektu Delistd sa nič neposiela a neexistuje žiadne sledovanie ani telemetria.

## Skôr než začnete

Potrebujete:

- Počítač s macOS, Windows alebo Linuxom. Delistd nie je aplikácia pre telefón.
- E-mailovú adresu, z ktorej radi odosielate (funguje Gmail, iCloud, Fastmail a ďalšie). Delistd z nej odosiela každú žiadosť o odstránenie, takže odpovede sprostredkovateľov prídu do vašej schránky.
- Vaše meno a, ak chcete, aby vás sprostredkovatelia spoľahlivo našli, vašu poštovú adresu.

Programovať vedieť **nemusíte**.

## Krok 1: Rozhodnite sa, ako sa budú e-maily odosielať

Delistd môže e-maily odosielať za vás, alebo vám ich odovzdať, aby ste ich odoslali sami. Vyberte si teraz, pretože to určuje, čo zadáte neskôr.

| | Odosiela ich Delistd | Odosielate ich sami |
|---|---|---|
| Nastavenie | Jeden krok navyše: vytvorenie hesla aplikácie (nižšie) | Netreba nič nastavovať |
| Heslo poskytnuté Delistd | Heslo aplikácie, nie vaše skutočné | Žiadne |
| Námaha na sprostredkovateľa | Žiadna pri odosielaní; niektoré odpovede vyžadujú váš krok | Každý e-mail otvoriť, skontrolovať a odoslať ručne |
| Vhodné pre | Väčšinu ľudí | Ľudí, ktorí nechcú dať žiadnemu nástroju prístup k e-mailu |

Ak si vyberiete „odosielate ich sami“, preskočte na [Krok 5](#krok-5-spustite-sprievodcu-nastavením) a na stránke e-mailu zvoľte možnosť **Preskočiť**. Ako to funguje, nájdete v časti [Ručné odosielanie](#ručné-odosielanie).

## Krok 2: Získajte heslo aplikácie (Gmail)

Delistd od vás nežiada heslo do Googlu. Žiada **heslo aplikácie**, samostatné 16-znakové heslo, ktoré Google vytvorí pre jednu aplikáciu. Môže len odosielať a čítať poštu, môžete ho kedykoľvek zrušiť a vaše skutočné heslo do Googlu zostáva súkromné.

Delistd nepoužíva „Prihlásiť sa cez Google“ (OAuth). Google na to vyžaduje kontrolu aplikácie, ktorú samostatne hostovaný open-source nástroj rozumne prejsť nemôže. Heslo aplikácie je podporovaná alternatíva.

1. Prejdite na [myaccount.google.com/security](https://myaccount.google.com/security) a prihláste sa.
2. Nájdite **2-Step Verification** (dvojstupňové overenie). Ak je tam **Off**, zapnite ho a postupujte podľa pokynov (stačí telefónne číslo alebo autentifikačná aplikácia). Bez neho nie sú heslá aplikácií dostupné.
3. Otvorte [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Ak stránka hlási, že nastavenie „nie je pre váš účet dostupné“, pozrite si [Riešenie problémov](#riešenie-problémov).
4. Zadajte názov, napríklad `Delistd`, a kliknite na **Create**.
5. Google zobrazí 16-znakové heslo v žltom poli, napríklad `abcd efgh ijkl mnop`. Skopírujte si ho hneď. Google ho znova nezobrazí. Medzery nehrajú rolu, keď ho vložíte do Delistd.

Nechajte okno otvorené alebo si heslo dočasne uložte inam až do Kroku 5.

Používate iného poskytovateľa? [Tabuľka poskytovateľov](email-providers.md) uvádza, čo ktorý potrebuje (iCloud a Fastmail tiež používajú heslá aplikácií; Proton Mail potrebuje svoju aplikáciu Bridge).

## Krok 3: Stiahnite Delistd

Vyberte riadok, ktorý zodpovedá vášmu počítaču.

**macOS alebo Linux s Homebrew** (otvorte aplikáciu Terminal a vložte tieto dva riadky):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows alebo macOS/Linux bez Homebrew:**

1. Otvorte [stránku Releases](https://github.com/drumandbytes/delistd/releases/latest).
2. V časti **Assets** stiahnite súbor pre váš systém:
   - Windows: súbor končiaci na `_windows_amd64.exe` (napríklad `delistd_<version>_windows_amd64.exe`)
   - Mac s čipom Apple (M1 alebo novší): `_darwin_arm64.tar.gz`
   - Mac s čipom Intel: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (alebo `_arm64` na ARM)
3. Uložte ho niekam, kde ho ľahko nájdete, napríklad do priečinka Stiahnuté súbory. Na Macu alebo Linuxe súbor `.tar.gz` rozbalíte dvojklikom.

Neviete, aký Mac máte? Ponuka Apple > **O tomto Macu**: „Čip: Apple M…“ znamená čip Apple, „Procesor: Intel“ znamená Intel.

Windows môže pri prvom spustení zobraziť modrú obrazovku „Windows ochránil váš počítač“, pretože súbor nie je podpísaný kódom. Kliknite na **Ďalšie informácie** a potom na **Napriek tomu spustiť**. Ak na Macu hlási, že aplikáciu nemožno otvoriť, pozrite si [Riešenie problémov](#riešenie-problémov).

## Krok 4: Spustite Delistd

**Windows:** dvakrát kliknite na stiahnutý súbor `.exe`. Otvorí sa čierne okno a prehliadač otvorí Delistd. Čierne okno nechajte otvorené: jeho zatvorením sa Delistd zastaví.

**macOS (stiahnutý súbor):** dvakrát kliknite na rozbalený súbor `delistd`. Otvorí sa Terminal a prehliadač otvorí Delistd. Ak macOS odmietne, pozrite si [Riešenie problémov](#riešenie-problémov).

**macOS alebo Linux s Homebrew:** otvorte aplikáciu **Terminal** (stlačte Cmd+medzerník, napíšte `Terminal`, stlačte Enter), napíšte `delistd` a stlačte Enter.

**Linux (stiahnutý súbor):** otvorte terminál v priečinku so súborom a spustite `./delistd`.

Ak sa prehliadač neotvorí sám, otvorte **<http://localhost:8080>**. Táto adresa funguje iba na vašom vlastnom počítači. Ak chcete použiť iný port, spustite namiesto toho `delistd serve -p 3000`.

## Krok 5: Spustite sprievodcu nastavením

Stránka vás prevedie tromi obrazovkami.

**1. Uvítanie.** Kliknite na **Začať**. Ak chcete iný jazyk, výber v pätičke stránky prepne celé rozhranie (35 jazykov, pozri [languages.md](languages.md)); voľba sa zapamätá vo vašom prehliadači.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-sk-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-sk-light.webp" alt="Obrazovka Vaše údaje" width="420">
</picture>

**2. Vaše údaje.** Zadajte svoje meno, e-mailovú adresu a ideálne aj adresu a krajinu. Sprostredkovatelia podľa nich priraďujú žiadosti k záznamom, takže čím sú presnejšie, tým viac záznamov sa nájde. Zostáva to na vašom počítači. Voliteľné polia (telefón, dátum narodenia, predchádzajúce mená) pomáhajú, ale nie sú povinné. Každá firma, ktorej píšete, dostane vyplnené polia, takže nepovinné polia sú vecou zváženia.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-sk-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-sk-light.webp" alt="Obrazovka Pripojte svoj e-mail s vybraným Gmailom" width="420">
</picture>

**3. Pripojte svoj e-mail.**

- **Poskytovateľ e-mailu:** vyberte **Gmail** (alebo svojho). Nastavenia servera sa vyplnia automaticky. Rozbaľovaciu ponuku **Nastavenia servera** ignorujte.
- **E-mailová adresa:** vaša adresa v Gmaile.
- **Heslo aplikácie:** vložte 16-znakový kód z Kroku 2.
- Kliknite na **Pokračovať**.

Ak chcete namiesto toho odosielať ručne, kliknite pod tlačidlom Pokračovať na **Preskočiť — e-maily odošlem ručne** a polia nechajte prázdne.

Delistd vám potom ponúkne odoslanie **testovacieho e-mailu** sebe. Kliknite naň, skontrolujte schránku (aj priečinok so spamom) a pokračujte. Ak test zlyhá, pozrite si [Riešenie problémov](#riešenie-problémov).

## Krok 6: Odošlite prvé žiadosti

1. V hornej ponuke otvorte **Sprostredkovatelia**. Prečítajte si **Pred prvým odoslaním**: uvidíte, koľko firiem by dostalo e-mail a ktoré vaše údaje každý list obsahuje. Delistd nevie, ktoré z nich majú vaše údaje: mnohé odpovedia, že nič nemajú, a odoslaný e-mail sa nedá vziať späť.
2. Vyberte, kto má vaše žiadosti dostať, prípadne zaškrtnite „Odosielať iba údaje potrebné na nájdenie mojich záznamov“ a stlačte **Uložiť a povoliť odosielanie**. Ak sa chcete najprv pozrieť, otvorte **Rozšírené filtre odosielania** a stlačte **Náhľad: Odoslať všetkým**.
3. Kliknite na **Odoslať všetkým**. Najprv budete požiadaní o potvrdenie, koľko spoločností teraz dostane e-mail. Delistd odošle až 450 e-mailov denne (tesne pod limitom Gmailu) a pri ďalšom spustení pokračuje, kým nie je oslovený každý sprostredkovateľ.
4. Niekoľko dní to nechajte tak. **Nástenka** zobrazuje, kto odpovedal a čo vyžaduje vás.

**Odoslať všetkým** píše sprostredkovateľom, ktorí prijímajú žiadosti e-mailom (viac ako 1 000 z viac ako 1 400 v zozname). Ostatní prijímajú len formulár na odhlásenie na vlastnom webe; stránka **Sprostredkovatelia** ich označí a odkáže na formulár, ktorý vyplníte sami.

Niektorí sprostredkovatelia odpovedajú odkazom na kliknutie alebo formulárom na vyplnenie. Delistd ich uvádza na stránke **Priebeh**, takže vidíte, čo vyžaduje vás. [Odpovede sprostredkovateľov](broker-replies.md) vysvetľujú, čo jednotlivé typy odpovedí znamenajú.

O liste rozhoduje vaša krajina. Profily z EÚ a EHP posielajú list podľa GDPR, a to v jazyku sprostredkovateľa, ak existuje preklad. 20 krajín s listom podľa miestneho práva, od Spojeného kráľovstva, Brazílie a Mexika po Turecko, Saudskú Arábiu a Singapur, dostanú list napísaný pre ich vlastný zákon (list podľa UK GDPR je v angličtine) a obyvatelia Colorada si môžu v **Nastaveniach** zvoliť list podľa Colorado Privacy Act. Zoznam je v [templates.md](templates.md).

Sprostredkovatelia ľudí časom zaraďujú späť, preto postup opakujte každých pár týždňov. Ak chcete, aby to Delistd robil automaticky, otvorte **Nastavenia > Automatizácia** a nainštalujte plán.

## Ručné odosielanie

Pri zvolenej možnosti **Preskočiť** Delistd nikdy nič neodosiela. Na stránke **Sprostredkovatelia** má každý sprostredkovateľ odkaz **E-mail**, ktorý zobrazí hotovú správu s tlačidlom **Otvoriť v poštovej aplikácii**. Odošlite ju zo svojej bežnej poštovej aplikácie a potom stlačte **Označiť ako odoslané**, aby to Delistd sledoval. Pri viac ako 1 400 sprostredkovateľoch je to pomalšie, preto to mnohí ľudia používajú pri hŕstke dôležitých a zvyšok nechajú na Delistd.

## Riešenie problémov

**Stránka „App passwords“ hlási, že nie je dostupná.** Google ju skrýva, keď je dvojstupňové overenie vypnuté, pri účtoch s rozšírenou ochranou (Advanced Protection) a pri mnohých pracovných alebo školských účtoch (Google Workspace), kde to administrátor vypol. Riešenie: zapnite dvojstupňové overenie, použite osobnú adresu v Gmaile alebo použite možnosť Skip a odosielajte ručne.

**Testovací e-mail zlyhá s „authentication failed“ alebo „username and password not accepted“.** Heslo aplikácie bolo zadané nesprávne alebo zrušené. Vytvorte nové podľa Kroku 2 a vložte ho znova v **Nastaveniach**. Použite heslo aplikácie, nie heslo do Googlu.

**Odosielanie sa zastaví s „says the sending limit was reached“.** Váš poskytovateľ e-mailu vás zatiaľ obmedzil (denný limit alebo príliš veľa po sebe idúcich pokusov o prihlásenie). Nastavenia sú v poriadku: heslo aplikácie nevytvárajte znova. Obmedzenia sa zvyčajne obnovia do 24 hodín a Delistd pri ďalšom spustení pokračuje tam, kde skončil. Ak sa to opakuje, znížte `daily_send_limit` pod limit svojho poskytovateľa.

**Testovací e-mail nikdy nepríde.** Skontrolujte spam. Potom skontrolujte priečinok **Sent** v Gmaile: ak je tam, odoslanie fungovalo.

**macOS: „can't be opened because Apple cannot check it for malicious software“.** Súbor nie je podpísaný. Buď naň kliknite pravým tlačidlom, zvoľte **Open** a potom znova **Open**, alebo raz spustite v Terminale z priečinka so súborom:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` sa nenačíta.** Uistite sa, že čierne okno alebo okno Terminalu z Kroku 4 je stále otvorené. Ak port 8080 používa iný program, spustite `delistd serve -p 3000` a navštívte `http://localhost:3000`.

**Zatvoril som okno a Delistd sa zastavil.** Spustite ho znova podľa Kroku 4. Vaše nastavenia a história sú uložené a vrátia sa.

**Nechcem nechávať otvorené okno.** Použite **Nastavenia > Automatizácia**, aby váš počítač spúšťal Delistd podľa plánu na pozadí.

Stále ste zaseknutí? [Otvorte issue](https://github.com/drumandbytes/delistd/issues/new) a napíšte, ktorý krok zlyhal a čo zobrazovala obrazovka. Heslo aplikácie nikdy nevkladajte do issue.

## Čo ďalej

- Karta **Účty** uvádza, kde zrušiť účet na sociálnych sieťach, v obchodoch, zoznamkách a ďalších službách, ktoré neprijímajú e-maily o odstránení: [account-checklist.md](account-checklist.md)
- [security.md](security.md): kde sa ukladajú vaše údaje a heslá a čo s nimi Delistd urobí a neurobí
- [broker-replies.md](broker-replies.md): čo robiť pri jednotlivých druhoch odpovedí
- [multi-profile.md](multi-profile.md): odosielanie aj za partnera alebo príbuzného
- [commands.md](commands.md): úplný prehľad príkazov a nastavení, keď chcete väčšiu kontrolu
