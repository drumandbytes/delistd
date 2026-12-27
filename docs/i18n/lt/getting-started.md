<!-- description: Žingsnis po žingsnio diegimas pirmą kartą naudojantiems: atsisiųskite Delistd, sukurkite Gmail programos slaptažodį, paleiskite sąrankos vedlį ir išsiųskite pirmuosius pašalinimo prašymus. -->

# Darbo pradžia žingsnis po žingsnio

Šis vadovas skirtas žmonėms, kurie niekada nenaudojo komandų eilutės ar savarankiškai talpinamų įrankių. Jis užtrunka apie 15 minučių. Jei kur nors strigsite, pereikite prie [Problemų sprendimo](#problemų-sprendimas).

Delistd veikia jūsų pačių kompiuteryje ir neturi mūsų serverio. Kur keliauja jūsų duomenys:

- **Jūsų el. pašto paslaugų teikėjas** (Gmail ir kt.): gauna Delistd siunčiamus laiškus ir leidžia jam skaityti atsakymus, naudojant jūsų programos slaptažodį.
- **Duomenų tarpininkai**: gauna jūsų pašalinimo prašymus, kuriuose yra jūsų vardas ir bet kokie jūsų įvesti duomenys. Atsisakymo formos ir patvirtinimo nuorodos taip pat atveria tarpininkų svetaines. Juos gauna kiekvienas tarpininkas, kuriam rašote, taip pat ir tie, kurie, kaip paaiškėja, apie jus nieko neturi.
- **GitHub**: tik jei spustelėsite „Atnaujinti tarpininkų sąrašą“ (arba paleisite `delistd update-brokers`), ir tada Delistd atsisiunčia viešą failą. Jokie jūsų duomenys nesiunčiami.
- **Jūsų DI agentas**: tik jei įjungsite eksperimentinę [MCP funkciją](mcp.md).

Delistd projektui nekeliauja nieko, nėra jokio sekimo ar telemetrijos.

## Prieš pradedant

Jums reikia:

- Kompiuterio su macOS, Windows ar Linux. Delistd nėra telefono programėlė.
- El. pašto adreso, iš kurio norite siųsti (tinka Gmail, iCloud, Fastmail ir kiti). Delistd siunčia kiekvieną pašalinimo prašymą iš jo, todėl tarpininkų atsakymai patenka į jūsų gautuosius.
- Jūsų vardo ir, jei norite, kad tarpininkai jus patikimai rastų, pašto adreso.

Programuoti mokėti **nereikia**.

## 1 žingsnis: nuspręskite, kaip bus siunčiami laiškai

Delistd gali siųsti laiškus už jus arba perduoti juos jums, kad išsiųstumėte patys. Pasirinkite dabar, nes nuo to priklauso, ką įvesite vėliau.

| | Delistd siunčia juos | Jūs siunčiate patys |
|---|---|---|
| Sąranka | Vienas papildomas žingsnis: sukurti programos slaptažodį (žemiau) | Nieko nereikia nustatyti |
| Delistd perduodamas slaptažodis | Programos slaptažodis, ne tikrasis | Jokio |
| Pastangos vienam tarpininkui | Siunčiant jokių; kai kuriems atsakymams reikia jūsų veiksmų | Kiekvieną laišką atidaryti, peržiūrėti ir išsiųsti rankomis |
| Tinka | Daugumai žmonių | Žmonėms, kurie nenori jokiam įrankiui suteikti prieigos prie pašto |

Jei pasirinksite „siųsti patys“, pereikite prie [5 žingsnio](#5-žingsnis-paleiskite-sąrankos-vedlį) ir el. pašto puslapyje pasirinkite parinktį **Praleisti**. Kaip tai veikia, žr. [Siuntimas rankiniu būdu](#siuntimas-rankiniu-būdu).

## 2 žingsnis: gaukite programos slaptažodį (Gmail)

Delistd neprašo jūsų Google slaptažodžio. Jis prašo **programos slaptažodžio** – atskiro 16 simbolių slaptažodžio, kurį Google sugeneruoja vienai programai. Jis leidžia tik siųsti ir skaityti laiškus, jį galite ištrinti bet kada, o tikrasis jūsų Google slaptažodis lieka privatus.

Delistd nenaudoja „Sign in with Google“ (OAuth). Google tam reikalauja programos peržiūros, kurios savarankiškai talpinamas atviro kodo įrankis pagrįstai pereiti negali. Programos slaptažodis yra palaikoma alternatyva.

1. Eikite į [myaccount.google.com/security](https://myaccount.google.com/security) ir prisijunkite.
2. Raskite **2-Step Verification**. Jei rašoma **Off**, įjunkite ir vykdykite nurodymus (tinka telefono numeris ar autentifikavimo programa). Be to programos slaptažodžių nėra.
3. Atidarykite [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Jei puslapyje rašoma, kad nustatymas „jūsų paskyrai nepasiekiamas“, žr. [Problemų sprendimas](#problemų-sprendimas).
4. Įveskite pavadinimą, pvz., `Delistd`, ir spustelėkite **Create**.
5. Google geltoname langelyje parodo 16 simbolių slaptažodį, pvz., `abcd efgh ijkl mnop`. Nukopijuokite jį dabar. Google jo daugiau nerodys. Tarpai nesvarbūs, kai įklijuojate jį į Delistd.

Laikykite tą langą atidarytą arba laikinai kur nors įklijuokite slaptažodį iki 5 žingsnio.

Naudojate kitą paslaugų teikėją? [Teikėjų lentelėje](email-providers.md) nurodyta, ko reikia kiekvienam (iCloud ir Fastmail taip pat naudoja programos slaptažodžius; Proton Mail reikia jos programos Bridge).

## 3 žingsnis: atsisiųskite Delistd

Pasirinkite eilutę, atitinkančią jūsų kompiuterį.

**macOS arba Linux su Homebrew** (atidarykite programą Terminal ir įklijuokite šias dvi eilutes):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows arba macOS/Linux be Homebrew:**

1. Atidarykite [Releases puslapį](https://github.com/drumandbytes/delistd/releases/latest).
2. Skiltyje **Assets** atsisiųskite savo sistemai skirtą failą:
   - Windows: failas, besibaigiantis `_windows_amd64.exe` (pavyzdžiui, `delistd_<version>_windows_amd64.exe`)
   - Mac su Apple lustu (M1 ar naujesnis): `_darwin_arm64.tar.gz`
   - Mac su Intel lustu: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (arba `_arm64` ARM architektūrai)
3. Padėkite jį lengvai randamoje vietoje, pavyzdžiui, aplanke Downloads. Mac ar Linux sistemoje dukart spustelėkite `.tar.gz`, kad išpakuotumėte.

Nežinote, kokį Mac turite? Apple meniu > **About This Mac**: „Chip: Apple M…“ reiškia Apple lustą, „Processor: Intel“ reiškia Intel.

Windows pirmą kartą gali parodyti mėlyną langą „Windows protected your PC“, nes failas nėra pasirašytas kodo parašu. Spustelėkite **More info**, tada **Run anyway**. Mac sistemoje, jei rašoma, kad programos neįmanoma atidaryti, žr. [Problemų sprendimas](#problemų-sprendimas).

## 4 žingsnis: paleiskite Delistd

**Windows:** dukart spustelėkite atsisiųstą `.exe`. Atsidaro juodas langas, o naršyklė atveria Delistd. Juodą langą palikite atidarytą: jį uždarius Delistd sustoja.

**macOS (atsisiųstas failas):** dukart spustelėkite išpakuotą `delistd` failą. Atsidaro Terminal, o naršyklė atveria Delistd. Jei macOS atsisako, žr. [Problemų sprendimas](#problemų-sprendimas).

**macOS arba Linux su Homebrew:** atidarykite programą **Terminal** (paspauskite Cmd+Space, įveskite `Terminal`, paspauskite Enter), įveskite `delistd` ir paspauskite Enter.

**Linux (atsisiųstas failas):** atidarykite terminalą aplanke su failu ir paleiskite `./delistd`.

Jei naršyklė neatsidaro pati, atidarykite **<http://localhost:8080>**. Šis adresas veikia tik jūsų pačių kompiuteryje. Norėdami naudoti kitą prievadą, vietoj to paleiskite `delistd serve -p 3000`.

## 5 žingsnis: paleiskite sąrankos vedlį

Puslapis veda jus per tris ekranus.

**1. Sveiki.** Spustelėkite **Pradėti**. Jei norite naudoti kitą kalbą, puslapio apačioje esantis pasirinkimas perjungia visą sąsają (35 kalbos, žr. [languages.md](languages.md)); pasirinkimas įsimenamas jūsų naršyklėje.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-lt-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-lt-light.webp" alt="Ekranas „Jūsų duomenys“" width="420">
</picture>

**2. Jūsų duomenys.** Įveskite savo vardą, el. pašto adresą ir, geriausia, adresą bei šalį. Tarpininkai pagal juos suderina prašymus su įrašais, todėl kuo tikslesni duomenys, tuo daugiau įrašų randama. Tai lieka jūsų kompiuteryje. Neprivalomi laukai (telefonas, gimimo data, buvę vardai) padeda, bet nėra būtini. Kiekviena įmonė, kuriai rašote, gauna jūsų užpildytus laukus, todėl neprivalomus laukus verta apsvarstyti.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-lt-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-lt-light.webp" alt="Ekranas „Prijunkite savo el. paštą“ su pasirinktu Gmail" width="420">
</picture>

**3. Prijunkite savo el. paštą.**

- **El. pašto paslaugų teikėjas:** pasirinkite **Gmail** (arba savo). Serverio nustatymai užsipildo automatiškai. Ignoruokite išskleidžiamąjį sąrašą **Serverio nustatymai**.
- **El. pašto adresas:** jūsų Gmail adresas.
- **Programos slaptažodis:** įklijuokite 16 simbolių kodą iš 2 žingsnio.
- Spustelėkite **Tęsti**.

Jei vietoj to norite siųsti patys, po mygtuku **Tęsti** spustelėkite **Praleisti – laiškus išsiųsiu savarankiškai** ir laukus palikite tuščius.

Tada Delistd pasiūlo išsiųsti **bandomąjį laišką** jums pačiam. Spustelėkite jį, patikrinkite gautuosius (ir šlamšto aplanką) ir tęskite. Jei bandymas nepavyksta, žr. [Problemų sprendimas](#problemų-sprendimas).

## 6 žingsnis: išsiųskite pirmuosius prašymus

1. Viršutiniame meniu atidarykite **Tarpininkai**. Perskaitykite **Prieš pirmąjį siuntimą**: ten matyti, kiek įmonių gautų el. laišką ir kurie jūsų duomenys yra kiekviename laiške. Delistd nežino, kurios iš jų turi jūsų duomenų: daugelis atsakys, kad nieko neturi, o išsiųsto laiško atšaukti negalima.
2. Pasirinkite, kas turėtų gauti jūsų prašymus, jei norite, pažymėkite „Siųsti tik duomenis, reikalingus mano įrašams rasti“ ir spauskite **Įrašyti ir leisti siųsti**. Norėdami pirmiausia peržiūrėti, atverkite **Išplėstiniai siuntimo filtrai** ir spauskite **Peržiūrėti „Siųsti visiems“**.
3. Spustelėkite **Siųsti visiems**. Pirmiausia paprašoma patvirtinti, kiek įmonių dabar gaus laišką. Delistd per dieną išsiunčia iki 450 laiškų (kiek mažiau nei Gmail riba) ir kitą kartą paleistas tęsia, kol bus susisiekta su kiekvienu tarpininku.
4. Kelias dienas palikite ramybėje. **Skydelis** parodo, kas atsakė ir kam reikia jūsų.

„Siųsti visiems“ išsiunčia laiškus tarpininkams, kurie priima prašymus el. paštu (daugiau nei 1 000 iš 1 400+ sąraše). Likusieji priima tik atsisakymo formą savo svetainėje; puslapis „Tarpininkai“ juos pažymi ir nurodo formos nuorodą, o tokias formas užpildote patys.

Kai kurie tarpininkai atsako nuoroda, kurią reikia spustelėti, arba forma, kurią reikia užpildyti. Delistd išvardija juos puslapyje **Eiga**, kad matytumėte, ko reikia iš jūsų. [Tarpininkų atsakymai](broker-replies.md) paaiškina, ką reiškia kiekvienas atsakymo tipas.

Jūsų šalis lemia laišką. ES ir EEE profiliai siunčia BDAR laišką, o jei yra vertimas, tarpininko kalba. 20 šalių, turinčių vietos teisės laišką (nuo Jungtinės Karalystės, Brazilijos ir Meksikos iki Turkijos, Saudo Arabijos ir Singapūro), gauna laišką, parašytą pagal jų pačių įstatymus (UK GDPR laiškas anglų kalba), o Kolorado gyventojai gali pasirinkti Colorado Privacy Act laišką skiltyje **Nustatymai**. Sąrašas pateiktas [templates.md](templates.md).

Tarpininkai laikui bėgant vėl įtraukia žmones į sąrašus, todėl kartokite kas kelias savaites. Kad Delistd tai darytų automatiškai, atidarykite **Nustatymai → Automatizavimas** ir įdiekite tvarkaraštį.

## Siuntimas rankiniu būdu

Pasirinkus parinktį **Praleisti**, Delistd niekada nieko nesiunčia. Puslapyje **Tarpininkai** prie kiekvieno tarpininko yra nuoroda **El. paštas**, rodanti paruoštą išsiųsti žinutę su mygtuku **Atidaryti pašto programoje**. Išsiųskite ją iš savo įprastos pašto programos, tada paspauskite **Pažymėti išsiųstu**, kad Delistd tai sektų. Tai lėčiau, kai tarpininkų yra 1 400+, todėl daugelis žmonių taip siunčia kelis svarbius, o likusius palieka Delistd.

## Problemų sprendimas

**Puslapyje „App passwords“ rašoma, kad jis nepasiekiamas.** Google jį paslepia, kai 2-Step Verification išjungtas, Advanced Protection paskyroms ir daugeliui darbo ar mokyklos (Google Workspace) paskyrų, kuriose administratorius jį išjungė. Sprendimas: įjunkite 2-Step Verification, arba naudokite asmeninį Gmail adresą, arba pasirinkite parinktį **Praleisti** ir siųskite rankiniu būdu.

**Bandomasis laiškas nepavyksta su „authentication failed“ arba „username and password not accepted“.** Programos slaptažodis įvestas neteisingai arba atšauktas. Sukurkite naują 2 žingsnyje ir įklijuokite dar kartą skiltyje **Nustatymai**. Naudokite programos slaptažodį, ne savo Google slaptažodį.

**Siuntimas sustoja su „says the sending limit was reached“.** Jūsų el. pašto paslaugų teikėjas laikinai jus apribojo (dienos riba arba per daug iš eilės bandytų prisijungimų). Nustatymai tinkami: nekurkite programos slaptažodžio iš naujo. Apribojimai paprastai atsistato per 24 valandas, o Delistd kitą kartą paleistas tęsia nuo vietos, kur sustojo. Jei tai kartojasi, sumažinkite `daily_send_limit` žemiau savo teikėjo ribos.

**Bandomasis laiškas niekada neatkeliauja.** Patikrinkite šlamštą. Tada patikrinkite savo Gmail aplanką **Sent**: jei jis ten, siuntimas pavyko.

**macOS: „can't be opened because Apple cannot check it for malicious software“.** Failas nepasirašytas. Arba dešiniuoju pelės mygtuku spustelėkite jį, pasirinkite **Open**, tada dar kartą **Open**, arba vieną kartą Terminal aplanke su failu paleiskite:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` neįsikelia.** Įsitikinkite, kad juodas arba Terminal langas iš 4 žingsnio vis dar atidarytas. Jei prievadą 8080 naudoja kita programa, paleiskite `delistd serve -p 3000` ir apsilankykite `http://localhost:3000`.

**Uždariau langą ir Delistd sustojo.** Paleiskite jį iš naujo, kaip 4 žingsnyje. Jūsų nustatymai ir istorija išsaugoti ir sugrįžta.

**Nenoriu palikti atidaryto lango.** Naudokite **Nustatymai → Automatizavimas**, kad jūsų kompiuteris paleistų Delistd pagal tvarkaraštį fone.

Vis dar strigote? [Atidarykite issue](https://github.com/drumandbytes/delistd/issues/new) ir nurodykite, kuris žingsnis nepavyko ir ką rodė ekranas. Niekada neįklijuokite savo programos slaptažodžio į issue.

## Kas toliau

- Skirtuke **Paskyros** išvardyta, kur ištrinti paskyrą socialiniuose tinkluose, parduotuvėse, pažinčių ir kitose paslaugose, kurios nepriima pašalinimo laiškų: [account-checklist.md](account-checklist.md)
- [security.md](security.md): kur laikomi jūsų duomenys ir slaptažodžiai ir ką Delistd su jais darys ar nedarys
- [broker-replies.md](broker-replies.md): ką daryti su kiekvienos rūšies atsakymu
- [multi-profile.md](multi-profile.md): siuntimas ir už partnerį ar giminaitį
- [commands.md](commands.md): visa komandų ir nustatymų nuoroda, kai norite daugiau kontrolės
