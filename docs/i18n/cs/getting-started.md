<!-- description: Nastavení krok za krokem pro nové uživatele: stažení Delistd, vytvoření hesla aplikace pro Gmail, spuštění průvodce nastavením a odeslání prvních žádostí o výmaz. -->

# Začínáme krok za krokem

Tento návod je pro lidi, kteří nikdy nepoužívali příkazový řádek ani samostatně hostovaný nástroj. Zabere asi 15 minut. Pokud se zaseknete, přeskočte na [Řešení potíží](#troubleshooting).

Delistd běží na vašem vlastním počítači a nemá žádný náš server. Kam vaše data putují:

- **Váš poskytovatel e-mailu** (Gmail apod.): přijímá e-maily, které Delistd odesílá, a umožňuje mu číst odpovědi, a to pomocí vašeho hesla aplikace.
- **Zprostředkovatelé dat**: přijímají vaše žádosti o výmaz, které obsahují vaše jméno a všechny údaje, které jste zadali. Formuláře pro odhlášení a potvrzovací odkazy také otevírají weby zprostředkovatelů. Dostane je každý zprostředkovatel, kterému píšete, i ti, u nichž se ukáže, že o vás nic nemají.
- **GitHub**: jen pokud kliknete na „Aktualizovat seznam zprostředkovatelů“ (nebo spustíte `delistd update-brokers`); Delistd pak stáhne veřejný soubor. Žádné vaše údaje se neodesílají.
- **Váš AI agent**: jen pokud zapnete experimentální [funkci MCP](mcp.md).

Nic nejde projektu Delistd a neexistuje žádné sledování ani telemetrie.

## Než začnete

Potřebujete:

- Počítač s macOS, Windows nebo Linuxem. Delistd není mobilní aplikace.
- E-mailovou adresu, ze které rádi budete odesílat (funguje Gmail, iCloud, Fastmail a další). Delistd z ní odesílá každou žádost o výmaz, takže odpovědi zprostředkovatelů přijdou do vaší schránky.
- Své jméno a, pokud chcete, aby vás zprostředkovatelé spolehlivě našli, poštovní adresu.

Programovat **nemusíte** umět.

## Krok 1: Rozhodněte, jak se budou e-maily odesílat

Delistd může e-maily odeslat za vás, nebo vám je předat k odeslání vlastními silami. Vyberte si hned, protože to určuje, co budete zadávat později.

| | Delistd je odesílá | Odesíláte je sami |
|---|---|---|
| Nastavení | Jeden krok navíc: vytvoření hesla aplikace (viz níže) | Není co nastavovat |
| Heslo předané Delistd | Heslo aplikace, ne vaše skutečné | Žádné |
| Úsilí na zprostředkovatele | Žádná při odesílání; některé odpovědi vyžadují váš krok | E-mail otevřít, zkontrolovat a odeslat ručně |
| Vhodné pro | Většinu lidí | Lidi, kteří nechtějí žádnému nástroji dát přístup k poště |

Pokud zvolíte „odesílat ručně“, přeskočte na [Krok 5](#step-5-run-the-setup-wizard) a na stránce e-mailu vyberte možnost **Přeskočit**. Jak to funguje, viz [Ruční odesílání](#sending-by-hand).

## Krok 2: Získejte heslo aplikace (Gmail)

Delistd se neptá na vaše heslo ke Googlu. Žádá o **heslo aplikace**, samostatné 16místné heslo, které Google vygeneruje pro jednu aplikaci. Umí jen odesílat a číst poštu, můžete ho kdykoli smazat a vaše skutečné heslo ke Googlu zůstává soukromé.

Delistd nepoužívá „Přihlásit se přes Google“ (OAuth). Google k tomu vyžaduje kontrolu aplikace, kterou samostatně hostovaný open-source nástroj rozumně nemůže projít. Heslo aplikace je podporovaná alternativa.

1. Přejděte na [myaccount.google.com/security](https://myaccount.google.com/security) a přihlaste se.
2. Najděte **2-Step Verification** (dvoufázové ověření). Pokud je **Off**, zapněte ho a postupujte podle pokynů (stačí telefonní číslo nebo aplikace pro ověřování). Bez něj hesla aplikací nejsou dostupná.
3. Otevřete [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Pokud stránka uvádí, že nastavení „isn't available for your account“, viz [Řešení potíží](#troubleshooting).
4. Zadejte název, například `Delistd`, a klikněte na **Create**.
5. Google zobrazí 16znakové heslo ve žlutém rámečku, například `abcd efgh ijkl mnop`. Zkopírujte si ho hned. Google ho znovu neukáže. Mezery nevadí, když heslo vkládáte do Delistd.

Nechte to okno otevřené nebo si heslo dočasně vložte někam jinam, než dojdete ke Kroku 5.

Používáte jiného poskytovatele? [Tabulka poskytovatelů](email-providers.md) uvádí, co který potřebuje (iCloud a Fastmail také používají hesla aplikací; Proton Mail potřebuje aplikaci Bridge).

## Krok 3: Stáhněte Delistd

Vyberte řádek, který odpovídá vašemu počítači.

**macOS nebo Linux s Homebrew** (otevřete aplikaci Terminál a vložte tyto dva řádky):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, nebo macOS/Linux bez Homebrew:**

1. Otevřete [stránku Releases](https://github.com/drumandbytes/delistd/releases/latest).
2. V části **Assets** stáhněte soubor pro svůj systém:
   - Windows: soubor končící na `_windows_amd64.exe` (například `delistd_<version>_windows_amd64.exe`)
   - Mac s čipem Apple (M1 nebo novější): `_darwin_arm64.tar.gz`
   - Mac s čipem Intel: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (nebo `_arm64` na ARM)
3. Uložte ho někam, kde ho snadno najdete, například do složky Stažené soubory. Na Macu nebo Linuxu soubor `.tar.gz` rozbalíte dvojklikem.

Nevíte, jaký Mac máte? Nabídka Apple > **About This Mac**: „Chip: Apple M…“ znamená čip Apple, „Processor: Intel“ znamená Intel.

Windows může poprvé zobrazit modrou obrazovku „Windows protected your PC“, protože soubor není podepsaný kódem. Klikněte na **More info** a pak na **Run anyway**. Na Macu, pokud se zobrazí, že aplikaci nelze otevřít, viz [Řešení potíží](#troubleshooting).

## Krok 4: Spusťte Delistd

**Windows:** dvakrát klikněte na stažený soubor `.exe`. Otevře se černé okno a prohlížeč otevře Delistd. Černé okno nechte otevřené: jeho zavřením se Delistd zastaví.

**macOS (stažený soubor):** dvakrát klikněte na rozbalený soubor `delistd`. Otevře se Terminál a prohlížeč otevře Delistd. Pokud macOS odmítne, viz [Řešení potíží](#troubleshooting).

**macOS nebo Linux s Homebrew:** otevřete aplikaci **Terminál** (stiskněte Cmd+Mezerník, napište `Terminal`, stiskněte Enter), napište `delistd` a stiskněte Enter.

**Linux (stažený soubor):** otevřete terminál ve složce se souborem a spusťte `./delistd`.

Pokud se prohlížeč neotevře sám, otevřete **<http://localhost:8080>**. Tato adresa funguje jen na vašem vlastním počítači. Chcete-li použít jiný port, spusťte místo toho `delistd serve -p 3000`.

## Krok 5: Spusťte průvodce nastavením {#step-5-run-the-setup-wizard}

Stránka vás provede třemi obrazovkami.

**1. Welcome.** Klikněte na **Začít**. Pokud dáváte přednost jinému jazyku, výběr v patičce stránky přepne celé rozhraní (35 jazyků, viz [languages.md](languages.md)); volba se zapamatuje ve vašem prohlížeči.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-cs-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-cs-light.webp" alt="Obrazovka Vaše údaje" width="420">
</picture>

**2. Vaše údaje.** Zadejte své jméno, e-mailovou adresu a ideálně i adresu a zemi. Zprostředkovatelé podle nich přiřazují žádosti k záznamům, takže čím přesnější jsou, tím více záznamů se najde. Zůstává to ve vašem počítači. Nepovinná pole (telefon, datum narození, dřívější jména) pomáhají, ale nejsou nutná. Každá firma, které píšete, dostane vyplněná pole, takže nepovinná pole jsou věcí zvážení.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-cs-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-cs-light.webp" alt="Obrazovka Připojte svůj e-mail s vybraným Gmailem" width="420">
</picture>

**3. Připojte svůj e-mail.**

- **Poskytovatel e-mailu:** vyberte **Gmail** (nebo svého poskytovatele). Nastavení serveru se vyplní automaticky. Rozbalovací nabídku **Nastavení serveru** ignorujte.
- **E-mailová adresa:** vaše adresa Gmail.
- **Heslo aplikace:** vložte 16znakový kód z Kroku 2.
- Klikněte na **Pokračovat**.

Chcete-li místo toho odesílat ručně, klikněte pod tlačítkem Pokračovat na **Přeskočit – e-maily odešlu ručně** a pole nechte prázdná.

Delistd pak nabídne odeslání **zkušebního e-mailu** vám samotným. Klikněte na to, zkontrolujte schránku (a složku se spamem) a pokračujte. Pokud zkouška selže, viz [Řešení potíží](#troubleshooting).

## Krok 6: Odešlete první žádosti

1. V horní nabídce otevřete **Zprostředkovatelé**. Přečtěte si **Před prvním odesláním**: uvidíte, kolik firem by dostalo e-mail a které vaše údaje každý dopis obsahuje. Delistd neví, které z nich mají vaše údaje: mnohé odpovědí, že nic nemají, a odeslaný e-mail nelze vzít zpět.
2. Vyberte, kdo má vaše žádosti dostat, případně zaškrtněte „Odesílat jen údaje potřebné k nalezení mých záznamů“ a stiskněte **Uložit a povolit odesílání**. Chcete-li se nejprve podívat, otevřete **Rozšířené filtry odesílání** a stiskněte **Náhled „Odeslat všem“**.
3. Klikněte na **Odeslat všem**. Nejprve budete požádáni o potvrzení, kolik společností teď dostane e-mail. Delistd odešle až 450 e-mailů denně (těsně pod limitem Gmailu) a při dalším spuštění pokračuje, dokud nebyl osloven každý zprostředkovatel.
4. Nechte to několik dní být. **Přehled** ukazuje, kdo odpověděl a co potřebuje vás.

Odeslat všem pošle e-mail zprostředkovatelům, kteří přijímají žádosti e-mailem (přes 1 000 z 1 400+ v seznamu). Ostatní přijímají jen odhlašovací formulář na vlastním webu; stránka Zprostředkovatelé je označí a odkáže na formulář, který vyplníte sami.

Někteří zprostředkovatelé odpoví odkazem ke kliknutí nebo formulářem k vyplnění. Delistd je uvádí na stránce **Průběh**, takže vidíte, co vyžaduje vás. [Odpovědi zprostředkovatelů](broker-replies.md) vysvětlují, co znamená každý typ odpovědi.

O znění dopisu rozhoduje vaše země. Profily z EU a EHP posílají dopis podle GDPR, a pokud existuje překlad, v jazyce zprostředkovatele. Těchto 20 zemí s dopisem podle místního zákona, od Spojeného království, Brazílie a Mexika po Turecko, Saúdskou Arábii a Singapur, dostane dopis napsaný pro vlastní zákon (dopis podle UK GDPR je v angličtině) a obyvatelé Colorada si mohou v **Nastavení** zvolit dopis podle Colorado Privacy Act. Seznam je v [templates.md](templates.md).

Zprostředkovatelé lidi časem znovu zapisují, proto postup každých pár týdnů opakujte. Aby to Delistd dělal automaticky, otevřete **Nastavení > Automatizace** a nainstalujte plán.

## Ruční odesílání {#sending-by-hand}

Při zvolené možnosti Přeskočit Delistd nikdy nic neodesílá. Na stránce **Zprostředkovatelé** má každý zprostředkovatel odkaz **E-mail**, který zobrazí připravenou zprávu s tlačítkem **Otevřít v e-mailové aplikaci**. Odešlete ji ze své běžné poštovní aplikace a pak stiskněte **Označit jako odeslané**, aby to Delistd evidoval. U 1 400+ zprostředkovatelů je to pomalejší, a proto to mnoho lidí používá u několika důležitých a zbytek nechává na Delistd.

## Řešení potíží {#troubleshooting}

**Stránka „App passwords“ uvádí, že není dostupná.** Google ji skrývá, když je dvoufázové ověření vypnuté, u účtů v Advanced Protection a u mnoha pracovních či školních účtů (Google Workspace), kde to správce vypnul. Řešení: zapněte dvoufázové ověření, nebo použijte osobní adresu Gmail, nebo použijte možnost Skip a odesílejte ručně.

**Zkušební e-mail selže s „authentication failed“ nebo „username and password not accepted“.** Heslo aplikace bylo špatně zadáno nebo zrušeno. Vytvořte nové podle Kroku 2 a vložte ho znovu v **Nastavení**. Použijte heslo aplikace, ne své heslo ke Googlu.

**Odesílání se zastaví s „says the sending limit was reached“.** Váš poskytovatel e-mailu vás zatím omezil (denní limit, nebo příliš mnoho pokusů o přihlášení za sebou). Nastavení je v pořádku: heslo aplikace znovu nevytvářejte. Omezení se obvykle zruší do 24 hodin a Delistd při dalším spuštění pokračuje, kde skončil. Pokud se to opakuje, snižte `daily_send_limit` pod limit svého poskytovatele.

**Zkušební e-mail nikdy nedorazí.** Zkontrolujte spam. Pak zkontrolujte složku **Sent** (Odeslané) v Gmailu: pokud tam je, odeslání proběhlo.

**macOS: „can't be opened because Apple cannot check it for malicious software“.** Soubor není podepsaný. Buď na něj klikněte pravým tlačítkem, zvolte **Open** a pak znovu **Open**, nebo jednou spusťte v Terminálu ze složky se souborem:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` se nenačte.** Ověřte, že černé okno nebo okno Terminálu z Kroku 4 je stále otevřené. Pokud port 8080 používá jiný program, spusťte `delistd serve -p 3000` a navštivte `http://localhost:3000`.

**Zavřel jsem okno a Delistd se zastavil.** Spusťte ho znovu podle Kroku 4. Vaše nastavení a historie jsou uloženy a vrátí se.

**Nechci nechávat otevřené okno.** Použijte **Nastavení > Automatizace**, aby váš počítač spouštěl Delistd podle plánu na pozadí.

Pořád se nedaří? [Založte issue](https://github.com/drumandbytes/delistd/issues/new) a napište, který krok selhal a co obrazovka ukazovala. Nikdy do issue nevkládejte své heslo aplikace.

## Co dál

- Karta **Účty** uvádí, kde smazat účet na sociálních sítích, v obchodech, seznamkách a dalších službách, které nepřijímají e-maily o výmazu: [account-checklist.md](account-checklist.md)
- [security.md](security.md): kde jsou uloženy vaše údaje a hesla a co s nimi Delistd udělá a neudělá
- [broker-replies.md](broker-replies.md): co dělat s jednotlivými druhy odpovědí
- [multi-profile.md](multi-profile.md): odesílání i za partnera nebo příbuzného
- [commands.md](commands.md): úplný přehled příkazů a nastavení, když chcete větší kontrolu
