<!-- description: Navodila po korakih za nove uporabnike: prenesite Delistd, ustvarite geslo za aplikacijo v Gmailu, zaženite čarovnika za nastavitev in pošljite prve zahteve za izbris. -->

# Začetek, korak za korakom

Ta vodnik je namenjen ljudem, ki še nikoli niso uporabljali ukazne vrstice ali samogostovanega orodja. Vzame približno 15 minut. Če se zatakne, skočite na [Odpravljanje težav](#odpravljanje-težav).

Delistd teče na vašem računalniku in nima našega strežnika. Kam gredo vaši podatki:

- **Vaš ponudnik e-pošte** (Gmail itd.): prejme e-pošto, ki jo pošlje Delistd, in mu omogoča branje odgovorov z vašim geslom za aplikacijo.
- **Posredniki podatkov**: prejmejo vaše zahteve za izbris, ki vsebujejo vaše ime in vse podatke, ki ste jih vnesli. Obrazci za odjavo in potrditvene povezave odprejo tudi spletne strani posrednikov. Prejme jih vsak posrednik, ki mu pišete, tudi tisti, za katere se izkaže, da o vas nimajo ničesar.
- **GitHub**: samo če kliknete »Posodobite seznam posrednikov« (ali zaženete `delistd update-brokers`), in tedaj Delistd prenese javno datoteko. Nobeni vaši podatki se ne pošljejo.
- **Vaš agent z umetno inteligenco**: samo če vklopite eksperimentalno [funkcijo MCP](mcp.md).

Nič ne gre projektu Delistd in ni sledenja ali telemetrije.

## Preden začnete

Potrebujete:

- Računalnik z macOS, Windows ali Linux. Delistd ni mobilna aplikacija.
- E-poštni naslov, s katerega z veseljem pošiljate (Gmail, iCloud, Fastmail in drugi delujejo). Delistd z njega pošlje vsako zahtevo za izbris, zato odgovori posrednikov pristanejo v vašem nabiralniku.
- Svoje ime in, če želite, da vas posredniki zanesljivo najdejo, poštni naslov.

Znanja programiranja ne potrebujete.

## Korak 1: Odločite se, kako se pošilja e-pošta

Delistd lahko e-pošto pošlje namesto vas ali pa vam jo preda, da jo pošljete sami. Izberite zdaj, ker to določa, kaj boste vnesli pozneje.

| | Delistd jih pošlje | Vi jih pošljete sami |
|---|---|---|
| Nastavitev | En dodaten korak: ustvarite geslo za aplikacijo (spodaj) | Ni ničesar za nastaviti |
| Geslo, dano Delistdu | Geslo za aplikacijo, ne vaše pravo | Nobeno |
| Trud na posrednika | Nobenega pri pošiljanju; nekateri odgovori zahtevajo vaše ukrepanje | Vsako e-pošto odprete, pregledate in pošljete ročno |
| Primerno za | Večino ljudi | Ljudi, ki nobenemu orodju ne dajo dostopa do e-pošte |

Če izberete »pošljite sami«, preskočite na [Korak 5](#korak-5-zaženite-čarovnika-za-nastavitev) in na strani za e-pošto izberite možnost **Preskočite**. Kako to deluje, preberite v razdelku [Ročno pošiljanje](#ročno-pošiljanje).

## Korak 2: Pridobite geslo za aplikacijo (Gmail)

Delistd ne zahteva vašega gesla za Google. Zahteva **geslo za aplikacijo**, ločeno 16-mestno geslo, ki ga Google ustvari za eno aplikacijo. Z njim je mogoče le pošiljati in brati pošto, izbrišete ga lahko kadar koli, vaše pravo geslo za Google pa ostane zasebno.

Delistd ne uporablja »Sign in with Google« (OAuth). Google za to zahteva pregled aplikacije, ki ga samogostovano odprtokodno orodje ne more razumno opraviti. Geslo za aplikacijo je podprta alternativa.

1. Pojdite na [myaccount.google.com/security](https://myaccount.google.com/security) in se prijavite.
2. Poiščite **2-Step Verification**. Če piše **Off**, jo vklopite in sledite navodilom (telefonska številka ali aplikacija za overjanje je v redu). Brez nje gesla za aplikacije niso na voljo.
3. Odprite [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Če stran pove, da nastavitev »isn't available for your account«, glejte [Odpravljanje težav](#odpravljanje-težav).
4. Vpišite ime, na primer `Delistd`, in kliknite **Create**.
5. Google v rumenem okvirju prikaže 16-mestno geslo, na primer `abcd efgh ijkl mnop`. Kopirajte ga zdaj. Google ga ne bo več prikazal. Presledki ne štejejo, ko ga prilepite v Delistd.

To okno pustite odprto ali geslo začasno prilepite kam drugam do 5. koraka.

Uporabljate drugega ponudnika? [Tabela ponudnikov](email-providers.md) navaja, kaj potrebuje vsak (iCloud in Fastmail prav tako uporabljata gesla za aplikacije; Proton Mail potrebuje aplikacijo Bridge).

## Korak 3: Prenesite Delistd

Izberite vrstico, ki ustreza vašemu računalniku.

**macOS ali Linux s Homebrew** (odprite aplikacijo Terminal in prilepite ti dve vrstici):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows ali macOS/Linux brez Homebrew:**

1. Odprite [stran Releases](https://github.com/drumandbytes/delistd/releases/latest).
2. Pod **Assets** prenesite datoteko za svoj sistem:
   - Windows: datoteka, ki se konča z `_windows_amd64.exe` (na primer `delistd_<version>_windows_amd64.exe`)
   - Mac s čipom Apple (M1 ali novejši): `_darwin_arm64.tar.gz`
   - Mac s čipom Intel: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (ali `_arm64` na ARM)
3. Shranite jo nekam, kjer jo zlahka najdete, na primer v mapo Prenosi. Na Macu ali Linuxu z dvoklikom na `.tar.gz` datoteko razpakirate.

Ne veste, kakšen Mac imate? Meni Apple > **About This Mac**: »Chip: Apple M…« pomeni čip Apple, »Processor: Intel« pomeni Intel.

Windows ob prvem zagonu morda prikaže modri zaslon »Windows protected your PC«, ker datoteka ni podpisana s kodnim podpisom. Kliknite **More info**, nato **Run anyway**. Če na Macu piše, da aplikacije ni mogoče odpreti, glejte [Odpravljanje težav](#odpravljanje-težav).

## Korak 4: Zaženite Delistd

**Windows:** dvokliknite preneseni `.exe`. Odpre se črno okno in brskalnik odpre Delistd. Črno okno pustite odprto: če ga zaprete, se Delistd ustavi.

**macOS (prenesena datoteka):** dvokliknite razpakirano datoteko `delistd`. Odpre se Terminal in brskalnik odpre Delistd. Če macOS zavrne, glejte [Odpravljanje težav](#odpravljanje-težav).

**macOS ali Linux s Homebrew:** odprite aplikacijo **Terminal** (pritisnite Cmd+Space, vpišite `Terminal`, pritisnite Enter), vpišite `delistd` in pritisnite Enter.

**Linux (prenesena datoteka):** odprite terminal v mapi z datoteko in zaženite `./delistd`.

Če se brskalnik ne odpre sam, odprite **<http://localhost:8080>**. Ta naslov deluje samo na vašem računalniku. Za druga vrata zaženite `delistd serve -p 3000`.

## Korak 5: Zaženite čarovnika za nastavitev

Stran vas vodi skozi tri zaslone.

**1. Dobrodošli.** Kliknite **Začnite**. Če želite drug jezik, izbirnik v nogi strani zamenja ves vmesnik (35 jezikov, glejte [languages.md](languages.md)); izbira se zapomni v vašem brskalniku.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-sl-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-sl-light.webp" alt="Zaslon Vaši podatki" width="420">
</picture>

**2. Vaši podatki.** Vnesite ime, e-poštni naslov in po možnosti naslov ter državo. Posredniki z njimi povežejo zahteve z zapisi, zato več zapisov najdejo, čim natančnejši so. To ostane na vašem računalniku. Neobvezna polja (telefon, datum rojstva, prejšnja imena) pomagajo, a niso obvezna. Vsako podjetje, ki mu pišete, prejme izpolnjena polja, zato so neobvezna polja stvar tehtanja.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-sl-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-sl-light.webp" alt="Zaslon Povežite svojo e-pošto z izbranim Gmailom" width="420">
</picture>

**3. Povežite svojo e-pošto.**

- **Ponudnik e-pošte:** izberite **Gmail** (ali svojega). Nastavitve strežnika se izpolnijo samodejno. Spustni meni **Nastavitve strežnika** prezrite.
- **E-poštni naslov:** vaš naslov Gmail.
- **Geslo za aplikacijo:** prilepite 16-mestno kodo iz 2. koraka.
- Kliknite **Nadaljujte**.

Če želite pošiljati ročno, kliknite **Preskočite — e-pošto pošljem ročno** pod gumbom Nadaljujte in polja pustite prazna.

Delistd vam nato ponudi, da sebi pošlje **preizkusno e-pošto**. Kliknite jo, preverite nabiralnik (in mapo z nezaželeno pošto) ter nadaljujte. Če test ne uspe, glejte [Odpravljanje težav](#odpravljanje-težav).

## Korak 6: Pošljite prve zahteve

1. V zgornjem meniju odprite **Posredniki**. Preberite **Pred prvim pošiljanjem**: tam vidite, koliko podjetij bi prejelo e-sporočilo in kateri vaši podatki so v vsakem pismu. Delistd ne ve, katera od njih imajo vaše podatke: mnoga bodo odgovorila, da nimajo ničesar, poslanega e-sporočila pa ni mogoče preklicati.
2. Izberite, kdo naj prejme vaše zahteve, po želji označite »Pošljite samo podatke, potrebne za iskanje mojih zapisov« in pritisnite **Shrani in dovoli pošiljanje**. Če želite najprej preveriti, odprite **Napredni filtri pošiljanja** in pritisnite **Predogled: Pošljite vsem**.
3. Kliknite **Pošljite vsem**. Najprej morate potrditi, koliko podjetij bo zdaj prejelo e-pošto. Delistd pošlje do 450 e-poštnih sporočil na dan (tik pod Gmailovo omejitvijo) in ob naslednjem zagonu nadaljuje, dokler ni kontaktiran vsak posrednik.
4. Pustite ga nekaj dni pri miru. **Nadzorna plošča** prikaže, kdo je odgovoril in kaj čaka na vas.

**Pošljite vsem** piše posrednikom, ki sprejemajo zahteve po e-pošti (več kot 1000 od več kot 1400 na seznamu). Drugi sprejemajo le obrazec za odjavo na svojem spletnem mestu; stran **Posredniki** jih označi in poveže na obrazec, ki ga izpolnite sami.

Nekateri posredniki odgovorijo s povezavo, na katero morate klikniti, ali obrazcem, ki ga morate izpolniti. Delistd jih našteje na strani **Potek**, tako da vidite, kaj čaka na vas. [Odgovori posrednikov](broker-replies.md) razloži, kaj pomeni posamezna vrsta odgovora.

Pismo določa vaša država. Profili iz EU in EGP pošljejo pismo po GDPR, in sicer v jeziku posrednika, kjer prevod obstaja. Teh 20 držav s pismom po lokalnem zakonu, od Združenega kraljestva, Brazilije in Mehike do Turčije, Saudove Arabije in Singapurja, dobi pismo, napisano za njihovo lastno zakonodajo (pismo po UK GDPR je v angleščini), prebivalci Colorada pa lahko v **Nastavitve** izberejo pismo po Colorado Privacy Act. Seznam je v [templates.md](templates.md).

Posredniki ljudi sčasoma znova uvrstijo, zato ponavljajte vsakih nekaj tednov. Če želite, da to počne Delistd samodejno, odprite **Nastavitve > Avtomatizacija** in namestite urnik.

## Ročno pošiljanje

Z izbrano možnostjo Preskočite Delistd nikoli ničesar ne pošlje. Na strani **Posredniki** ima vsak posrednik povezavo **E-pošta**, ki prikaže pripravljeno sporočilo z gumbom **Odprite v poštni aplikaciji**. Pošljite ga iz svoje običajne poštne aplikacije, nato pritisnite **Označite kot poslano**, da ga Delistd spremlja. Pri več kot 1400 posrednikih je počasneje, zato jo mnogi uporabijo za peščico pomembnih in ostale prepustijo Delistdu.

## Odpravljanje težav

**Stran »App passwords« pravi, da ni na voljo.** Google jo skrije, ko je 2-Step Verification izklopljena, za račune z Advanced Protection in za mnoge službene ali šolske račune (Google Workspace), kjer jo je skrbnik izklopil. Rešitev: vklopite 2-Step Verification, uporabite osebni naslov Gmail ali uporabite možnost Preskočite in pošiljajte ročno.

**Preizkusna e-pošta spodleti z »authentication failed« ali »username and password not accepted«.** Geslo za aplikacijo je bilo napačno vpisano ali preklicano. Ustvarite novega v 2. koraku in ga znova prilepite pod **Nastavitve**. Uporabite geslo za aplikacijo, ne gesla za Google.

**Pošiljanje se ustavi z »says the sending limit was reached«.** Vaš ponudnik e-pošte vas je za zdaj omejil (dnevna omejitev ali preveč zaporednih poskusov prijave). Nastavitve so v redu: gesla za aplikacijo ne ustvarjajte znova. Omejitve se običajno ponastavijo v 24 urah in Delistd ob naslednjem zagonu nadaljuje, kjer se je ustavil. Če se to ponavlja, znižajte `daily_send_limit` pod omejitev svojega ponudnika.

**Preizkusna e-pošta nikoli ne prispe.** Preverite nezaželeno pošto. Nato preverite Gmailovo mapo **Sent**: če je tam, je pošiljanje delovalo.

**macOS: »can't be opened because Apple cannot check it for malicious software«.** Datoteka ni podpisana. Z desnim klikom izberite **Open** in nato znova **Open**, ali pa to enkrat zaženite v Terminalu iz mape z datoteko:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` se ne naloži.** Poskrbite, da je črno okno ali okno Terminal iz 4. koraka še odprto. Če vrata 8080 uporablja drug program, zaženite `delistd serve -p 3000` in obiščite `http://localhost:3000`.

**Zaprl sem okno in Delistd se je ustavil.** Znova ga zaženite kot v 4. koraku. Vaše nastavitve in zgodovina so shranjene in se vrnejo.

**Rajši ne bi pustil odprtega okna.** Uporabite **Nastavitve > Avtomatizacija**, da vaš računalnik Delistd v ozadju zaganja po urniku.

Še vedno obtičite? [Odprite issue](https://github.com/drumandbytes/delistd/issues/new) in napišite, kateri korak je spodletel in kaj je prikazoval zaslon. Gesla za aplikacijo nikoli ne prilepite v issue.

## Kaj sledi

- Zavihek **Računi** našteje, kje izbrisati račun na družbenih omrežjih, v spletnih trgovinah, zmenkarskih in drugih storitvah, ki ne sprejemajo e-pošte za odstranitev: [account-checklist.md](account-checklist.md)
- [security.md](security.md): kje so shranjeni vaši podatki in gesla ter kaj bo in česa ne bo Delistd storil z njimi
- [broker-replies.md](broker-replies.md): kaj storiti z vsako vrsto odgovora
- [multi-profile.md](multi-profile.md): pošiljanje tudi za partnerja ali sorodnika
- [commands.md](commands.md): celoten pregled ukazov in nastavitev, kadar želite več nadzora
