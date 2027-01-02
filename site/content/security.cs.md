---
title: "Model zabezpečení a soukromí"
description: "Co Delistd ukládá, co opouští váš počítač, jak jsou chráněna e-mailová hesla a jaké kontroly se uplatňují u odpovědí zprostředkovatelů, odkazů a aktualizací seznamu."
---

Toto je překlad pro pohodlí; rozhodující je anglická verze.

Delistd běží na vašem vlastním počítači. Tato stránka popisuje, co uchovává, co odesílá a jak zachází se vstupy, kterým nemůže důvěřovat. Popsané kontroly jsou v kódu.

## Co opouští váš počítač

- Žádosti o výmaz odcházejí z vašeho e-mailového účtu zprostředkovatelům. Odpovědi Delistd čte přihlášením do vaší vlastní schránky. Pokud zapnete kopie (ve výchozím nastavení vypnuté), každý e-mail jde i na vaši vlastní adresu.
- Formuláře pro odhlášení a potvrzovací odkazy se otevírají na webu samotného zprostředkovatele.
- GitHub obdrží požadavek na veřejný seznam zprostředkovatelů, když si vyžádáte aktualizaci. Žádné vaše údaje se neposílají. Pokud zapnete upozornění na nové seznamy (ve výchozím stavu vypnuté), Delistd se ptá také jednou denně. Dotaz může odeslat také AI asistent připojený k Delistd.
- Účty Outlook.com se přihlašují přímo u Microsoftu.
- Projektu Delistd se neposílá nic. Neexistuje účet, synchronizace ani telemetrie.

## Co se ukládá

Váš profil, nastavení a historie jsou soubory v `~/.delistd`. Konfigurační soubor je čitelný jen pro vás. E-mailová hesla jsou zašifrována klíčem vázaným na váš počítač a uživatele, takže zkopírovaný soubor jinde nefunguje. Můžete přidat přístupovou frázi; poté nelze hesla bez ní dešifrovat a pokud ji zapomenete, obnovení neexistuje. Vaše označení v kontrolním seznamu pro mazání účtů se ukládají do databáze historie, nikdy do konfiguračního souboru.

## Webové rozhraní

Naslouchá pouze na localhostu a nemá přihlášení. Odmítá požadavky na jiné názvy hostitelů a požadavky vyvolané jinými weby. Pokud jej provozujete v kontejneru, zveřejněte port jen na `127.0.0.1`.

## Odpovědím se nedůvěřuje

- Odpověď, která zní jako „hotovo“ nebo „nevedeme o vás žádná data“, změní stav žádosti jen tehdy, když za odesílatele ručil přijímající poštovní server (úspěšný výsledek DMARC nebo DKIM) nebo když odpověď cituje zprávu, kterou jste odeslali. Jinak se uchová, abyste si ji mohli přečíst, a označí se ke kontrole.
- Oznámení o nedoručení bez takového důkazu se nikdy nepoužije k automatickému odebrání adresy zprostředkovatele.
- Při více profilech na jedné schránce se odpověď zařadí k profilu, jehož zprávu cituje.
- Potvrzovací odkazy se otevřou, jen pokud používají `https`, míří na doménu odesílajícího zprostředkovatele a při každém přesměrování na ní zůstanou. Formuláře se vyplňují jen na stránkách `https` samotného zprostředkovatele.

## Seznam zprostředkovatelů

Aktualizace jsou podepsané. Delistd odmítne seznamy, které nejsou podepsané jeho klíčem, a tuto kontrolu nelze vypnout. Seznam určuje, kam se vaše údaje posílají e-mailem. Aktualizace se ověří dříve, než cokoli nahradí, a Delistd odmítne aktualizaci, v níž více než 20 % stávajících zprostředkovatelů změnilo e-mailovou adresu, odkaz pro odhlášení nebo web (nebo byli přidáni či odebráni), pokud nezadáte `--force`. Po upgradu Delistd má seznam zabudovaný v nové verzi přednost před starším stažením, dokud znovu neaktualizujete.

## Limity odesílání

Denní limit (výchozí 450) se počítá pro celou schránku: sdílejí ho profily odesílající ze stejného účtu a také e-maily o smazání účtu. Delistd se zastaví po třech po sobě jdoucích selháních ověření.

Všechny podrobnosti jsou v [dokumentaci zabezpečení](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Chcete-li nahlásit problém, otevřete [issue na GitHubu](https://github.com/drumandbytes/delistd/issues) nebo napište na {{< param supportEmail >}}.

## Nahlášení zranitelnosti

Pro bezpečnostní zranitelnost neotevírejte veřejné issue. Použijte [soukromé hlášení zranitelností](https://github.com/drumandbytes/delistd/security/advisories/new) na GitHubu nebo napište na contact@drumandbytes.com. Potvrzení přijetí dostanete do 5 pracovních dnů a první posouzení do 10. Opravy jsou uvedeny v poznámkách k vydání. Úplné zásady najdete v [bezpečnostní politice Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Nikdy nepřikládejte heslo ani token.
