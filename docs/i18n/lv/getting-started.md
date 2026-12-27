<!-- description: Iestatīšana soli pa solim pirmreizējiem lietotājiem: lejupielādējiet Delistd, izveidojiet Gmail lietotnes paroli, palaidiet iestatīšanas vedni un nosūtiet pirmos dzēšanas pieprasījumus. -->

# Darba sākšana, soli pa solim

Šī pamācība ir paredzēta cilvēkiem, kuri nekad nav lietojuši komandrindu vai pašmitinātu rīku. Tā aizņem apmēram 15 minūtes. Ja iestrēgstat, pārejiet uz [Problēmu novēršana](#troubleshooting).

Delistd darbojas jūsu pašu datorā, un mums nav sava servera. Kur nonāk jūsu dati:

- **Jūsu e-pasta pakalpojumu sniedzējs** (Gmail u. c.): saņem e-pastus, ko sūta Delistd, un ļauj tam lasīt atbildes, izmantojot jūsu lietotnes paroli.
- **Datu brokeri**: saņem jūsu dzēšanas pieprasījumus, kuros ir jūsu vārds un visi jūsu ievadītie dati. Atteikšanās veidlapas un apstiprinājuma saites arī atver brokeru vietnes. Tos saņem katrs brokeris, kuram rakstāt, arī tie, kuru rīcībā par jums nekā nav.
- **GitHub**: tikai tad, ja noklikšķināt uz “Atjaunināt brokeru sarakstu” (vai palaižat `delistd update-brokers`), un tad Delistd lejupielādē publisku failu. Neviens jūsu datu elements netiek nosūtīts.
- **Jūsu AI aģents**: tikai tad, ja ieslēdzat eksperimentālo [MCP funkciju](mcp.md).

Delistd projektam netiek nosūtīts nekas, un nav ne izsekošanas, ne telemetrijas.

## Pirms sākat

Jums vajag:

- Datoru ar macOS, Windows vai Linux. Delistd nav tālruņa lietotne.
- E-pasta adresi, no kuras labprāt sūtīsiet (der Gmail, iCloud, Fastmail un citi). Delistd katru dzēšanas pieprasījumu sūta no tās, tāpēc brokeru atbildes nonāk jūsu iesūtnē.
- Savu vārdu un, ja vēlaties, lai brokeri jūs droši atrastu, pasta adresi.

Jums **nav** jāprot programmēt.

## 1. solis: izlemiet, kā tiks sūtīti e-pasti

Delistd var sūtīt e-pastus jūsu vietā vai nodot tos jums, lai sūtāt paši. Izvēlieties tagad, jo no tā atkarīgs, ko ievadīsiet vēlāk.

| | Delistd sūta | Jūs sūtāt paši |
|---|---|---|
| Iestatīšana | Viens papildu solis: izveidot lietotnes paroli (tālāk) | Nekas nav jāiestata |
| Delistd nododamā parole | Lietotnes parole, nevis jūsu īstā | Nav |
| Piepūle par brokeri | Sūtīšanai nekādas; dažām atbildēm nepieciešama jūsu rīcība | Katrs e-pasts jāatver, jāpārskata un jānosūta ar roku |
| Piemērots | Lielākajai daļai cilvēku | Cilvēkiem, kuri nevēlas dot nevienam rīkam piekļuvi e-pastam |

Ja izvēlaties “jūs sūtāt paši”, pārejiet uz [5. soli](#step-5-run-the-setup-wizard) un e-pasta lapā izvēlieties opciju **Izlaist**. Kā tas darbojas, skatiet [Sūtīšana ar roku](#sending-by-hand).

## 2. solis: iegūstiet lietotnes paroli (Gmail)

Delistd neprasa jūsu Google paroli. Tas lūdz **lietotnes paroli**, atsevišķu 16 rakstzīmju paroli, ko Google izveido vienai lietotnei. Ar to var tikai sūtīt un lasīt pastu, jūs varat to dzēst jebkurā laikā, un jūsu īstā Google parole paliek privāta.

Delistd neizmanto “Sign in with Google” (OAuth). Google tam pieprasa lietotnes pārskatīšanu, ko pašmitināts atvērtā pirmkoda rīks saprātīgi nevar nokārtot. Lietotnes parole ir atbalstītā alternatīva.

1. Atveriet [myaccount.google.com/security](https://myaccount.google.com/security) un pierakstieties.
2. Atrodiet **2-Step Verification**. Ja tur ir **Off**, ieslēdziet to un izpildiet norādījumus (der tālruņa numurs vai autentifikatora lietotne). Bez tā lietotņu paroles nav pieejamas.
3. Atveriet [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Ja lapā teikts, ka iestatījums “isn't available for your account”, skatiet [Problēmu novēršana](#troubleshooting).
4. Ierakstiet nosaukumu, piemēram, `Delistd`, un noklikšķiniet uz **Create**.
5. Google dzeltenā lodziņā parāda 16 rakstzīmju paroli, piemēram, `abcd efgh ijkl mnop`. Nokopējiet to tagad. Google to vairs nerādīs. Atstarpēm nav nozīmes, kad to ielīmējat Delistd.

Atstājiet šo logu atvērtu vai ielīmējiet paroli kaut kur uz laiku līdz 5. solim.

Lietojat citu pakalpojumu sniedzēju? [Pakalpojumu sniedzēju tabulā](email-providers.md) ir norādīts, ko katram vajag (iCloud un Fastmail arī izmanto lietotņu paroles; Proton Mail nepieciešama tā Bridge lietotne).

## 3. solis: lejupielādējiet Delistd

Izvēlieties rindu, kas atbilst jūsu datoram.

**macOS vai Linux ar Homebrew** (atveriet lietotni Terminal un ielīmējiet šīs divas rindas):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows vai macOS/Linux bez Homebrew:**

1. Atveriet [izlaižu lapu](https://github.com/drumandbytes/delistd/releases/latest).
2. Sadaļā **Assets** lejupielādējiet failu savai sistēmai:
   - Windows: fails, kas beidzas ar `_windows_amd64.exe` (piemēram, `delistd_<version>_windows_amd64.exe`)
   - Mac ar Apple mikroshēmu (M1 vai jaunāka): `_darwin_arm64.tar.gz`
   - Mac ar Intel mikroshēmu: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (vai `_arm64` uz ARM)
3. Novietojiet to vietā, kur viegli atrast, piemēram, mapē Downloads. Mac vai Linux datorā veiciet dubultklikšķi uz `.tar.gz`, lai to izpakotu.

Neesat pārliecināts, kāds ir jūsu Mac? Apple izvēlne > **About This Mac**: “Chip: Apple M…” nozīmē Apple mikroshēmu, “Processor: Intel” nozīmē Intel.

Windows pirmajā reizē var parādīt zilu ekrānu “Windows protected your PC”, jo fails nav parakstīts ar kodu. Noklikšķiniet uz **More info**, pēc tam uz **Run anyway**. Mac datorā, ja tiek parādīts, ka lietotni nevar atvērt, skatiet [Problēmu novēršana](#troubleshooting).

## 4. solis: startējiet Delistd

**Windows:** veiciet dubultklikšķi uz lejupielādētā `.exe`. Atveras melns logs, un pārlūkprogramma atver Delistd. Atstājiet melno logu atvērtu: to aizverot, Delistd apstājas.

**macOS (lejupielādēts fails):** veiciet dubultklikšķi uz izpakotā faila `delistd`. Atveras Terminal, un pārlūkprogramma atver Delistd. Ja macOS atsakās, skatiet [Problēmu novēršana](#troubleshooting).

**macOS vai Linux ar Homebrew:** atveriet lietotni **Terminal** (nospiediet Cmd+Space, ierakstiet `Terminal`, nospiediet Enter), ierakstiet `delistd` un nospiediet Enter.

**Linux (lejupielādēts fails):** atveriet termināli mapē ar failu un palaidiet `./delistd`.

Ja pārlūkprogramma neatveras pati, atveriet **<http://localhost:8080>**. Šī adrese darbojas tikai jūsu pašu datorā. Lai izmantotu citu portu, tā vietā palaidiet `delistd serve -p 3000`.

## 5. solis: palaidiet iestatīšanas vedni {#step-5-run-the-setup-wizard}

Lapa jūs ved cauri trim ekrāniem.

**1. Laipni lūdzam.** Noklikšķiniet uz **Sākt**. Ja vēlaties izmantot citu valodu, lapas kājenē esošā izvēle pārslēdz visu saskarni (35 valodas, skatiet [languages.md](languages.md)); izvēle tiek atcerēta jūsu pārlūkā.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-lv-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-lv-light.webp" alt="Ekrāns Your Information" width="420">
</picture>

**2. Jūsu informācija.** Ievadiet savu vārdu, e-pasta adresi un, ja iespējams, adresi un valsti. Brokeri pēc šiem datiem saskaņo pieprasījumus ar ierakstiem, tāpēc, jo precīzāki tie ir, jo vairāk ierakstu tiek atrasts. Tas paliek jūsu datorā. Neobligātie lauki (tālrunis, dzimšanas datums, agrākie vārdi) palīdz, bet nav obligāti. Katrs uzņēmums, kuram rakstāt, saņem jūsu aizpildītos laukus, tāpēc neobligātie lauki ir jāizsver.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-lv-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-lv-light.webp" alt="Ekrāns Connect Your Email ar izvēlētu Gmail" width="420">
</picture>

**3. Pievienojiet savu e-pastu.**

- **E-pasta pakalpojumu sniedzējs:** izvēlieties **Gmail** (vai savu). Servera iestatījumi aizpildās automātiski. Ignorējiet nolaižamo izvēlni **Servera iestatījumi**.
- **E-pasta adrese:** jūsu Gmail adrese.
- **Lietotnes parole:** ielīmējiet 16 rakstzīmju kodu no 2. soļa.
- Noklikšķiniet uz **Turpināt**.

Lai tā vietā sūtītu ar roku, noklikšķiniet uz **Izlaist — e-pastus nosūtīšu patstāvīgi** zem pogas Turpināt un atstājiet laukus tukšus.

Pēc tam Delistd piedāvā nosūtīt **testa e-pastu** jums pašam. Noklikšķiniet uz tā, pārbaudiet savu iesūtni (un surogātpasta mapi) un turpiniet. Ja tests neizdodas, skatiet [Problēmu novēršana](#troubleshooting).

## 6. solis: nosūtiet pirmos pieprasījumus

1. Augšējā izvēlnē atveriet **Brokeri**. Izlasiet **Pirms pirmās sūtīšanas**: tur redzams, cik uzņēmumu saņemtu e-pastu un kuri jūsu dati ir katrā vēstulē. Delistd nezina, kuru no tiem rīcībā ir jūsu dati: daudzi atbildēs, ka viņiem nekā nav, un nosūtītu e-pastu nevar atsaukt.
2. Izvēlieties, kam jāsaņem jūsu pieprasījumi, pēc izvēles atzīmējiet „Sūtīt tikai datus, kas nepieciešami manu ierakstu atrašanai” un nospiediet **Saglabāt un atļaut sūtīšanu**. Lai vispirms apskatītu, atveriet **Papildu sūtīšanas filtri** un nospiediet **Priekšskatīt „Sūtīt visiem”**.
3. Noklikšķiniet uz **Sūtīt visiem**. Vispirms jums jāapstiprina, cik uzņēmumu tagad saņems e-pastu. Delistd nosūta līdz 450 e-pastiem dienā (nedaudz zem Gmail limita) un nākamajā palaišanas reizē turpina, līdz sazinājies ar katru brokeri.
4. Atstājiet to uz dažām dienām. **Informācijas panelis** rāda, kas atbildējis un kam vajadzīga jūsu rīcība.

“Sūtīt visiem” sūta e-pastus brokeriem, kas pieņem pieprasījumus pa e-pastu (vairāk nekā 1 000 no sarakstā esošajiem 1 400+). Pārējie pieņem tikai atteikšanās veidlapu savā vietnē; lapa Brokeri tos atzīmē un norāda veidlapas saiti, un šīs veidlapas aizpildāt jūs paši.

Daži brokeri atbild ar saiti, uz kuras jānoklikšķina, vai veidlapu, kas jāaizpilda. Delistd uzskaita tos lapā **Process**, lai redzētu, kam vajadzīga jūsu uzmanība. [Brokeru atbildes](broker-replies.md) izskaidro, ko nozīmē katrs atbildes veids.

Vēstules veidu nosaka jūsu valsts. ES un EEZ profili sūta VDAR vēstuli, un brokera valodā, ja ir tulkojums. 20 valstis ar vietējā likuma vēstuli (no Apvienotās Karalistes, Brazīlijas un Meksikas līdz Turcijai, Saūda Arābijai un Singapūrai) saņem vēstuli, kas rakstīta pēc to pašu valstu likumiem (UK GDPR vēstule ir angļu valodā), un Kolorādo iedzīvotāji sadaļā **Iestatījumi** var izvēlēties Colorado Privacy Act vēstuli. Saraksts ir [templates.md](templates.md).

Brokeri laika gaitā cilvēkus ieraksta atkal, tāpēc atkārtojiet ik pēc dažām nedēļām. Lai Delistd to dara automātiski, atveriet **Iestatījumi > Automatizācija** un instalējiet grafiku.

## Sūtīšana ar roku {#sending-by-hand}

Ja izvēlēta opcija “Izlaist”, Delistd nekad neko nesūta. Lapā **Brokeri** katram brokerim ir saite **E-pasts**, kas rāda gatavo ziņojumu ar pogu **Atvērt pasta lietotnē**. Nosūtiet to no savas parastās pasta lietotnes, pēc tam nospiediet **Atzīmēt kā nosūtītu**, lai Delistd to izsekotu. Ar 1400+ brokeriem tas ir lēnāk, tāpēc daudzi cilvēki izmanto to dažiem svarīgiem un pārējos uztic Delistd.

## Problēmu novēršana {#troubleshooting}

**Lapā “App passwords” teikts, ka tā nav pieejama.** Google to paslēpj, ja 2-Step Verification ir izslēgta, kontiem ar Advanced Protection un daudziem darba vai skolas (Google Workspace) kontiem, kuros administrators to izslēdzis. Risinājums: ieslēdziet 2-Step Verification vai izmantojiet personīgu Gmail adresi, vai izmantojiet opciju “Izlaist” un sūtiet ar roku.

**Testa e-pasts neizdodas ar “authentication failed” vai “username and password not accepted”.** Lietotnes parole ir ierakstīta nepareizi vai atsaukta. Izveidojiet jaunu 2. solī un ielīmējiet to vēlreiz sadaļā **Iestatījumi**. Izmantojiet lietotnes paroli, nevis savu Google paroli.

**Sūtīšana apstājas ar “says the sending limit was reached”.** Jūsu e-pasta pakalpojumu sniedzējs jūs uz laiku ierobežojis (dienas limits vai pārāk daudz pierakstīšanās mēģinājumu pēc kārtas). Iestatījumi ir kārtībā: neveidojiet lietotnes paroli no jauna. Ierobežojumi parasti atjaunojas 24 stundu laikā, un Delistd nākamajā palaišanas reizē turpina no vietas, kur apstājās. Ja tas atkārtojas, samaziniet `daily_send_limit` zem sava pakalpojumu sniedzēja limita.

**Testa e-pasts nekad nepienāk.** Pārbaudiet surogātpastu. Pēc tam pārbaudiet savu Gmail mapi **Sent**: ja tas ir tur, sūtīšana izdevās.

**macOS: “can't be opened because Apple cannot check it for malicious software”.** Fails nav parakstīts. Vai nu noklikšķiniet uz tā ar peles labo pogu, izvēlieties **Open**, pēc tam vēlreiz **Open**, vai vienreiz palaidiet Terminal mapē, kurā ir fails:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` neielādējas.** Pārliecinieties, ka melnais vai Terminal logs no 4. soļa joprojām ir atvērts. Ja portu 8080 izmanto cita programma, palaidiet `delistd serve -p 3000` un apmeklējiet `http://localhost:3000`.

**Es aizvēru logu, un Delistd apstājās.** Startējiet to vēlreiz, kā 4. solī. Jūsu iestatījumi un vēsture ir saglabāti un atgriežas.

**Es nevēlos atstāt logu atvērtu.** Izmantojiet **Iestatījumi > Automatizācija**, lai jūsu dators palaistu Delistd pēc grafika fonā.

Joprojām iestrēdzis? [Atveriet problēmu](https://github.com/drumandbytes/delistd/issues/new) un norādiet, kurš solis neizdevās un ko rādīja ekrāns. Nekad neielīmējiet savu lietotnes paroli problēmā.

## Kas tālāk

- Cilne **Konti** uzskaita, kur dzēst savu kontu sociālajos tīklos, veikalos, iepazīšanās un citos pakalpojumos, kas nepieņem dzēšanas e-pastus: [account-checklist.md](account-checklist.md)
- [security.md](security.md): kur tiek glabāti jūsu dati un paroles un ko Delistd ar tiem darīs un nedarīs
- [broker-replies.md](broker-replies.md): ko darīt ar katru atbildes veidu
- [multi-profile.md](multi-profile.md): sūtīšana arī partnerim vai radiniekam
- [commands.md](commands.md): pilna komandu un iestatījumu atsauce, ja vēlaties lielāku kontroli
