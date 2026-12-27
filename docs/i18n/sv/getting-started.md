<!-- description: Steg-för-steg-installation för förstagångsanvändare: ladda ned Delistd, skapa ett Gmail-applösenord, kör installationsguiden och skicka dina första raderingsbegäranden. -->

# Kom igång, steg för steg

Den här guiden är till för dig som aldrig använt en kommandorad eller ett verktyg som du kör själv. Den tar ungefär 15 minuter. Kör du fast, hoppa till [Felsökning](#felsökning).

Delistd körs på din egen dator och har ingen server från oss. Så här tar dina uppgifter vägen:

- **Din e-postleverantör** (Gmail m.fl.): tar emot de mejl som Delistd skickar och låter det läsa svar, med hjälp av ditt applösenord.
- **Datamäklarna**: tar emot dina raderingsbegäranden, som innehåller ditt namn och alla uppgifter du angett. Avregistreringsformulär och bekräftelselänkar öppnar också mäklarnas webbplatser. Varje mäklare du skriver till får dem, även de som visar sig inte ha något om dig.
- **GitHub**: bara om du klickar på "Uppdatera datamäklarlistan" (eller kör `delistd update-brokers`), och då laddar Delistd ned en offentlig fil. Inga av dina uppgifter skickas.
- **Din AI-agent**: bara om du slår på den experimentella [MCP-funktionen](mcp.md).

Ingenting går till Delistd-projektet, och det finns ingen spårning eller telemetri.

## Innan du börjar

Du behöver:

- En dator med macOS, Windows eller Linux. Delistd är ingen mobilapp.
- En e-postadress som du gärna skickar från (Gmail, iCloud, Fastmail och andra fungerar). Delistd skickar varje raderingsbegäran därifrån, så mäklarnas svar hamnar i din inkorg.
- Ditt namn och, om du vill att mäklarna ska hitta dig pålitligt, din postadress.

Du behöver **inte** kunna programmera.

## Steg 1: Bestäm hur mejlen skickas

Delistd kan skicka mejlen åt dig eller lämna över dem till dig så att du skickar dem själv. Välj nu, eftersom det avgör vad du anger senare.

| | Delistd skickar dem | Du skickar dem själv |
|---|---|---|
| Installation | Ett extra steg: skapa ett applösenord (se nedan) | Inget att ställa in |
| Lösenord som ges till Delistd | Ett applösenord, inte ditt riktiga | Inget |
| Arbete per mäklare | Inget för utskicket; vissa svar kräver att du agerar | Öppna, granska och skicka varje mejl för hand |
| Passar | De flesta | Den som inte vill ge något verktyg åtkomst till e-posten |

Väljer du "skicka själv", hoppa vidare till [Steg 5](#steg-5-kör-installationsguiden) och välj alternativet **Hoppa över** på e-postsidan. Se [Skicka för hand](#skicka-för-hand) för hur det fungerar.

## Steg 2: Skaffa ett applösenord (Gmail)

Delistd ber inte om ditt Google-lösenord. Det ber om ett **applösenord**, ett separat lösenord på 16 tecken som Google skapar för en enda app. Det kan bara skicka och läsa e-post, du kan ta bort det när som helst och ditt riktiga Google-lösenord förblir privat.

Delistd använder inte "Logga in med Google" (OAuth). Google kräver en appgranskning för det, vilket ett verktyg med öppen källkod som användaren kör själv rimligen inte kan klara. Ett applösenord är det stödda alternativet.

1. Gå till [myaccount.google.com/security](https://myaccount.google.com/security) och logga in.
2. Hitta **2-Step Verification**. Om det står **Off**, slå på det och följ anvisningarna (ett telefonnummer eller en autentiseringsapp går bra). Applösenord är inte tillgängliga utan det.
3. Öppna [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Om sidan säger att inställningen "isn't available for your account", se [Felsökning](#felsökning).
4. Skriv ett namn som `Delistd` och klicka på **Create**.
5. Google visar ett lösenord på 16 tecken i en gul ruta, som `abcd efgh ijkl mnop`. Kopiera det nu. Google visar det inte igen. Mellanslag spelar ingen roll när du klistrar in det i Delistd.

Behåll fönstret öppet eller klistra in lösenordet någonstans tillfälligt till Steg 5.

Använder du en annan leverantör? [Leverantörstabellen](email-providers.md) listar vad var och en kräver (iCloud och Fastmail använder också applösenord; Proton Mail kräver sin Bridge-app).

## Steg 3: Ladda ned Delistd

Välj raden som passar din dator.

**macOS eller Linux med Homebrew** (öppna appen Terminal och klistra in de här två raderna):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, eller macOS/Linux utan Homebrew:**

1. Öppna [sidan Releases](https://github.com/drumandbytes/delistd/releases/latest).
2. Under **Assets**, ladda ned filen för ditt system:
   - Windows: filen som slutar på `_windows_amd64.exe` (till exempel `delistd_<version>_windows_amd64.exe`)
   - Mac med Apple-chip (M1 eller nyare): `_darwin_arm64.tar.gz`
   - Mac med Intel-chip: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (eller `_arm64` på ARM)
3. Lägg den någonstans lättillgängligt, till exempel i mappen Hämtade filer. På Mac eller Linux, dubbelklicka på `.tar.gz` för att packa upp den.

Osäker på vilken Mac du har? Äppelmenyn > **Om den här datorn**: "Chip: Apple M…" betyder Apple-chip, "Processor: Intel" betyder Intel.

Windows kan visa en blå skärm med "Windows protected your PC" första gången eftersom filen inte är kodsignerad. Klicka på **More info** och sedan **Run anyway**. Om det på en Mac står att appen inte kan öppnas, se [Felsökning](#felsökning).

## Steg 4: Starta Delistd

**Windows:** dubbelklicka på den `.exe` du laddade ned. Ett svart fönster öppnas och din webbläsare öppnar Delistd. Låt det svarta fönstret vara öppet: stänger du det stoppas Delistd.

**macOS (nedladdad fil):** dubbelklicka på den uppackade filen `delistd`. Terminal öppnas och din webbläsare öppnar Delistd. Om macOS vägrar, se [Felsökning](#felsökning).

**macOS eller Linux med Homebrew:** öppna appen **Terminal** (tryck Cmd+Mellanslag, skriv `Terminal`, tryck Enter), skriv `delistd` och tryck Enter.

**Linux (nedladdad fil):** öppna en terminal i mappen med filen och kör `./delistd`.

Om webbläsaren inte öppnas av sig själv, öppna **<http://localhost:8080>**. Den adressen fungerar bara på din egen dator. Vill du använda en annan port, kör `delistd serve -p 3000` i stället.

## Steg 5: Kör installationsguiden

Sidan leder dig genom tre skärmar.

**1. Välkommen.** Klicka på **Kom igång**. Vill du hellre använda ett annat språk byter språkväljaren i sidfoten hela gränssnittet (35 språk, se [languages.md](languages.md)); valet kommer ihåg i din webbläsare.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-sv-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-sv-light.webp" alt="Skärmen Dina uppgifter" width="420">
</picture>

**2. Dina uppgifter.** Ange ditt namn, din e-postadress och helst din adress och ditt land. Mäklarna använder dem för att koppla begäranden till poster, så ju mer korrekta de är, desto fler poster hittas. Det stannar på din dator. Valfria fält (telefon, födelsedatum, tidigare namn) hjälper men krävs inte. Varje företag du skriver till får de fält du fyller i, så de valfria fälten är en avvägning.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-sv-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-sv-light.webp" alt="Skärmen Anslut din e-post med Gmail valt" width="420">
</picture>

**3. Anslut din e-post.**

- **E-postleverantör:** välj **Gmail** (eller din). Serverinställningarna fylls i automatiskt. Ignorera rullgardinsmenyn **Serverinställningar**.
- **E-postadress:** din Gmail-adress.
- **Applösenord:** klistra in koden på 16 tecken från Steg 2.
- Klicka på **Fortsätt**.

Vill du i stället skicka för hand, klicka på **Hoppa över – jag skickar mejlen själv** under knappen Fortsätt och lämna fälten tomma.

Delistd erbjuder sedan att skicka ett **testmejl** till dig själv. Klicka på det, kontrollera din inkorg (och skräpposten) och fortsätt. Om testet misslyckas, se [Felsökning](#felsökning).

## Steg 6: Skicka dina första begäranden

1. Öppna **Datamäklare** i toppmenyn. Läs **Före ditt första utskick**: där ser du hur många företag som skulle få ett e-postmeddelande och vilka av dina uppgifter varje brev innehåller. Delistd vet inte vilka av dem som har dina uppgifter: många kommer att svara att de inte har något, och ett skickat meddelande kan inte tas tillbaka.
2. Välj vilka som ska få dina begäranden, kryssa vid behov i ”Skicka bara de uppgifter som behövs för att hitta mina poster” och tryck på **Spara och tillåt utskick**. Vill du titta först, öppna **Avancerade sändningsfilter** och tryck på **Förhandsgranska Skicka till alla**.
3. Klicka på **Skicka till alla**. Först ombeds du bekräfta hur många företag som får mejl nu. Delistd skickar upp till 450 mejl per dag (strax under Gmails gräns) och fortsätter vid nästa körning tills varje mäklare har kontaktats.
4. Låt det vara i några dagar. **Översikt** visar vem som svarat och vad som kräver dig.

Skicka till alla mejlar de mäklare som tar emot begäranden via e-post (över 1 000 av de 1 400+ i listan). Resten tar bara emot ett avregistreringsformulär på sin egen webbplats; sidan Datamäklare markerar dem och länkar formuläret, och dem fyller du i själv.

Vissa mäklare svarar med en länk att klicka på eller ett formulär att fylla i. Delistd listar dessa på sidan **Flöde**, så att du ser vad som kräver dig. [Mäklarsvar](broker-replies.md) förklarar vad varje svarstyp betyder.

Ditt land avgör brevet. Profiler i EU och EES skickar GDPR-brevet, på mäklarens språk där en översättning finns. De 20 länderna med ett brev enligt lokal lag, från Storbritannien, Brasilien och Mexiko till Turkiet, Saudiarabien och Singapore, får ett brev skrivet för sin egen lag (UK GDPR-brevet är på engelska), och invånare i Colorado kan välja brevet enligt Colorado Privacy Act under **Inställningar**. [templates.md](templates.md) har listan.

Mäklare lägger upp människor igen med tiden, så upprepa med några veckors mellanrum. För att Delistd ska göra det automatiskt, öppna **Inställningar → Automatisering** och installera schemat.

## Skicka för hand

Med alternativet Hoppa över valt skickar Delistd aldrig något. På sidan **Datamäklare** har varje mäklare en länk **E-post** som visar det färdiga meddelandet med en knapp **Öppna i e-postprogram**. Skicka det från din vanliga e-postapp och tryck sedan på **Markera som skickad** så att Delistd håller reda på det. Det går långsammare för över 1 400 mäklare, så många använder det för en handfull viktiga och låter Delistd skicka resten.

## Felsökning

**Sidan "App passwords" säger att den inte är tillgänglig.** Google döljer den när 2-Step Verification är avstängd, för konton i Advanced Protection och för många arbets- eller skolkonton (Google Workspace) där administratören stängt av den. Lösning: slå på 2-Step Verification, eller använd en personlig Gmail-adress, eller använd alternativet Hoppa över och skicka för hand.

**Testmejlet misslyckas med "authentication failed" eller "username and password not accepted".** Applösenordet har skrivits fel eller återkallats. Skapa ett nytt i Steg 2 och klistra in det igen under **Inställningar**. Använd applösenordet, inte ditt Google-lösenord.

**Utskicket stoppas med "says the sending limit was reached".** Din e-postleverantör har satt tak för tillfället (en daglig gräns, eller för många inloggningsförsök i rad). Inställningarna är rätt: skapa inte om applösenordet. Taken återställs oftast inom 24 timmar, och Delistd fortsätter där det slutade nästa gång det körs. Om det fortsätter, sänk `daily_send_limit` under din leverantörs tak.

**Testmejlet kommer aldrig fram.** Kontrollera skräpposten. Kontrollera sedan mappen **Sent** i Gmail: finns det där fungerade utskicket.

**macOS: "can't be opened because Apple cannot check it for malicious software".** Filen är osignerad. Antingen högerklickar du på den, väljer **Open** och sedan **Open** igen, eller kör detta en gång i Terminal från mappen som innehåller filen:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` laddas inte.** Se till att det svarta fönstret eller Terminal-fönstret från Steg 4 fortfarande är öppet. Om ett annat program använder port 8080, kör `delistd serve -p 3000` och besök `http://localhost:3000`.

**Jag stängde fönstret och Delistd stoppades.** Starta det igen som i Steg 4. Dina inställningar och din historik är sparade och kommer tillbaka.

**Jag vill helst inte ha ett fönster öppet.** Använd **Inställningar → Automatisering** så att din dator kör Delistd enligt schema i bakgrunden.

Kör du fortfarande fast? [Öppna ett ärende](https://github.com/drumandbytes/delistd/issues/new) och berätta vilket steg som misslyckades och vad skärmen visade. Klistra aldrig in ditt applösenord i ett ärende.

## Vad nu

- Fliken **Konton** listar var du raderar ditt konto på sociala medier, i butiker, på dejtingtjänster och andra tjänster som inte tar emot raderingsmejl: [account-checklist.md](account-checklist.md)
- [security.md](security.md): var dina data och lösenord lagras, och vad Delistd gör och inte gör med dem

- [broker-replies.md](broker-replies.md): vad du ska göra med varje sorts svar
- [multi-profile.md](multi-profile.md): skicka för en partner eller släkting också
- [commands.md](commands.md): den fullständiga kommando- och inställningsreferensen när du vill ha mer kontroll
