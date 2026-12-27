<!-- description: Configurare pas cu pas pentru utilizatorii noi: descărcați Delistd, creați o parolă de aplicație Gmail, rulați expertul de configurare și trimiteți primele cereri de ștergere. -->

# Primii pași, pas cu pas

Acest ghid este pentru persoanele care nu au folosit niciodată o linie de comandă sau un instrument găzduit local. Durează aproximativ 15 minute. Dacă vă blocați, treceți direct la [Depanare](#depanare).

Delistd rulează pe propriul dvs. computer și nu are un server de-al nostru. Încotro merg datele dvs.:

- **Furnizorul dvs. de e-mail** (Gmail etc.): primește e-mailurile trimise de Delistd și îi permite acestuia să citească răspunsurile, folosind parola dvs. de aplicație.
- **Brokerii de date**: primesc cererile dvs. de ștergere, care conțin numele dvs. și orice detalii ați introdus. Formularele de renunțare și linkurile de confirmare deschid, de asemenea, site-urile brokerilor. Fiecare broker căruia îi scrieți le primește, inclusiv cei care se dovedesc a nu avea nimic despre dvs.
- **GitHub**: doar dacă apăsați „Actualizați lista de brokeri” (sau rulați `delistd update-brokers`), iar atunci Delistd descarcă un fișier public. Nu se trimite niciun detaliu al dvs.
- **Agentul dvs. AI**: doar dacă activați [funcția MCP](mcp.md) experimentală.

Nimic nu ajunge la proiectul Delistd și nu există urmărire sau telemetrie.

## Înainte de a începe

Aveți nevoie de:

- Un computer cu macOS, Windows sau Linux. Delistd nu este o aplicație pentru telefon.
- O adresă de e-mail de la care sunteți dispus să trimiteți (Gmail, iCloud, Fastmail și altele funcționează). Delistd trimite fiecare cerere de ștergere de la ea, așa că răspunsurile brokerilor ajung în căsuța dvs.
- Numele dvs. și, dacă doriți ca brokerii să vă găsească în mod fiabil, adresa dvs. poștală.

**Nu** trebuie să știți să programați.

## Pasul 1: Decideți cum se trimit e-mailurile

Delistd poate trimite e-mailurile în locul dvs. sau vi le poate da să le trimiteți dvs. Alegeți acum, pentru că de asta depinde ce introduceți mai târziu.

| | Delistd le trimite | Le trimiteți dvs. |
|---|---|---|
| Configurare | Un pas suplimentar: crearea unei parole de aplicație (mai jos) | Nimic de configurat |
| Parola dată către Delistd | O parolă de aplicație, nu cea reală | Niciuna |
| Efort per broker | Niciunul pentru trimitere; unele răspunsuri necesită intervenția dvs. | Deschideți, verificați și trimiteți fiecare e-mail manual |
| Potrivit pentru | Majoritatea persoanelor | Persoanele care nu vor să dea niciunui instrument acces la e-mail |

Dacă alegeți „le trimiteți dvs.”, săriți la [Pasul 5](#pasul-5-rulați-expertul-de-configurare) și alegeți opțiunea **Omiteți** de pe pagina de e-mail. Vedeți [Trimiterea manuală](#trimiterea-manuală) pentru modul în care funcționează.

## Pasul 2: Obțineți o parolă de aplicație (Gmail)

Delistd nu vă cere parola Google. Cere o **parolă de aplicație**, o parolă separată de 16 caractere pe care Google o generează pentru o singură aplicație. Poate doar să trimită și să citească mesaje, o puteți șterge oricând, iar parola dvs. Google reală rămâne privată.

Delistd nu folosește „Sign in with Google” (OAuth). Google cere pentru aceasta o verificare a aplicației, pe care un instrument open source, găzduit local, nu o poate trece în mod rezonabil. O parolă de aplicație este alternativa acceptată.

1. Mergeți la [myaccount.google.com/security](https://myaccount.google.com/security) și autentificați-vă.
2. Găsiți **2-Step Verification**. Dacă scrie **Off**, activați-o și urmați pașii (un număr de telefon sau o aplicație de autentificare este suficientă). Parolele de aplicație nu sunt disponibile fără ea.
3. Deschideți [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Dacă pagina spune că setarea „nu este disponibilă pentru contul dvs.”, vedeți [Depanare](#depanare).
4. Introduceți un nume, de exemplu `Delistd`, și apăsați **Create**.
5. Google afișează o parolă de 16 caractere într-o casetă galbenă, de forma `abcd efgh ijkl mnop`. Copiați-o acum. Google nu o va mai afișa. Spațiile nu contează când o lipiți în Delistd.

Țineți fereastra deschisă sau lipiți parola undeva temporar până la Pasul 5.

Folosiți alt furnizor? [Tabelul furnizorilor](email-providers.md) listează ce are nevoie fiecare (iCloud și Fastmail folosesc, de asemenea, parole de aplicație; Proton Mail are nevoie de aplicația sa Bridge).

## Pasul 3: Descărcați Delistd

Alegeți linia care se potrivește computerului dvs.

**macOS sau Linux cu Homebrew** (deschideți aplicația Terminal și lipiți aceste două linii):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows sau macOS/Linux fără Homebrew:**

1. Deschideți [pagina Releases](https://github.com/drumandbytes/delistd/releases/latest).
2. La **Assets**, descărcați fișierul pentru sistemul dvs.:
   - Windows: fișierul care se termină în `_windows_amd64.exe` (de exemplu `delistd_<version>_windows_amd64.exe`)
   - Mac cu cip Apple (M1 sau mai nou): `_darwin_arm64.tar.gz`
   - Mac cu cip Intel: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (sau `_arm64` pe ARM)
3. Puneți-l într-un loc ușor de găsit, de exemplu în folderul Downloads. Pe Mac sau Linux, faceți dublu clic pe `.tar.gz` pentru a-l dezarhiva.

Nu sunteți sigur ce Mac aveți? Meniul Apple > **About This Mac**: „Chip: Apple M…” înseamnă cip Apple, „Processor: Intel” înseamnă Intel.

Windows poate afișa prima dată un ecran albastru „Windows protected your PC”, deoarece fișierul nu este semnat digital. Apăsați **More info**, apoi **Run anyway**. Pe Mac, dacă spune că aplicația nu poate fi deschisă, vedeți [Depanare](#depanare).

## Pasul 4: Porniți Delistd

**Windows:** faceți dublu clic pe fișierul `.exe` descărcat. Se deschide o fereastră neagră, iar browserul dvs. deschide Delistd. Lăsați fereastra neagră deschisă: dacă o închideți, Delistd se oprește.

**macOS (fișier descărcat):** faceți dublu clic pe fișierul `delistd` dezarhivat. Se deschide Terminal, iar browserul dvs. deschide Delistd. Dacă macOS refuză, vedeți [Depanare](#depanare).

**macOS sau Linux cu Homebrew:** deschideți aplicația **Terminal** (apăsați Cmd+Space, tastați `Terminal`, apăsați Enter), tastați `delistd` și apăsați Enter.

**Linux (fișier descărcat):** deschideți un terminal în folderul cu fișierul și rulați `./delistd`.

Dacă browserul nu se deschide singur, deschideți **<http://localhost:8080>**. Această adresă funcționează doar pe propriul dvs. computer. Pentru a folosi alt port, rulați în schimb `delistd serve -p 3000`.

## Pasul 5: Rulați expertul de configurare

Pagina vă conduce prin trei ecrane.

**1. Bun venit.** Apăsați **Începeți**. Dacă preferați altă limbă, selectorul din subsolul paginii schimbă întreaga interfață (35 de limbi, vedeți [languages.md](languages.md)); alegerea este reținută în browser.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-ro-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-ro-light.webp" alt="Ecranul Informațiile dvs." width="420">
</picture>

**2. Informațiile dvs.** Introduceți numele, adresa de e-mail și, de preferat, adresa și țara. Brokerii potrivesc cererile cu înregistrările folosind aceste date, așa că cu cât sunt mai exacte, cu atât se găsesc mai multe înregistrări. Acestea rămân pe computerul dvs. Câmpurile opționale (telefon, data nașterii, nume anterioare) ajută, dar nu sunt obligatorii. Fiecare companie căreia îi scrieți primește câmpurile completate, deci câmpurile opționale sunt un compromis.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-ro-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-ro-light.webp" alt="Ecranul Conectați-vă e-mailul cu Gmail selectat" width="420">
</picture>

**3. Conectați-vă e-mailul.**

- **Furnizor de e-mail:** alegeți **Gmail** (sau al dvs.). Setările serverului se completează automat. Ignorați lista derulantă **Setări server**.
- **Adresă de e-mail:** adresa dvs. Gmail.
- **Parolă de aplicație:** lipiți codul de 16 caractere de la Pasul 2.
- Apăsați **Continuați**.

Pentru a trimite manual, apăsați în schimb **Omiteți — voi trimite eu e-mailurile** sub butonul Continuați și lăsați câmpurile goale.

Delistd vă propune apoi să trimiteți un **e-mail de test** către dvs. înșivă. Apăsați, verificați căsuța (și folderul de spam) și continuați. Dacă testul eșuează, vedeți [Depanare](#depanare).

## Pasul 6: Trimiteți primele cereri

1. Deschideți **Brokeri** din meniul de sus. Citiți **Înainte de prima trimitere**: acolo vedeți câte companii ar primi un e-mail și ce date ale dvs. conține fiecare scrisoare. Delistd nu știe care dintre ele vă dețin datele: multe vor răspunde că nu au nimic, iar un e-mail trimis nu mai poate fi retras.
2. Alegeți cine primește cererile dvs., bifați opțional „Trimiteți doar datele necesare pentru a-mi găsi înregistrările” și apăsați **Salvați și permiteți trimiterea**. Pentru a verifica mai întâi, deschideți **Filtre avansate de trimitere** și apăsați **Previzualizați Trimiteți tuturor**.
3. Apăsați **Trimiteți tuturor**. Mai întâi vi se cere să confirmați câte companii vor primi acum un e-mail. Delistd trimite până la 450 de e-mailuri pe zi (puțin sub limita Gmail) și continuă la următoarea rulare până când a fost contactat fiecare broker.
4. Lăsați-l în pace câteva zile. **Panou de control** arată cine a răspuns și ce are nevoie de dvs.

**Trimiteți tuturor** trimite e-mail brokerilor care primesc cereri prin e-mail (peste 1.000 din cei peste 1.400 din listă). Ceilalți acceptă doar un formular de renunțare pe propriul site; pagina **Brokeri** îi marchează și oferă linkul către formular, pe care îl completați dvs.

Unii brokeri răspund cu un link pe care trebuie să dați clic sau cu un formular de completat. Delistd le listează pe pagina **Flux**, așa că puteți vedea ce are nevoie de dvs. [Răspunsurile brokerilor](broker-replies.md) explică ce înseamnă fiecare tip de răspuns.

Țara dvs. stabilește scrisoarea. Profilurile din UE și SEE trimit scrisoarea GDPR, în limba brokerului acolo unde există traducere. Cele 20 de țări cu o scrisoare conform legii locale, de la Regatul Unit, Brazilia și Mexic până la Turcia, Arabia Saudită și Singapore, primesc o scrisoare scrisă pentru propria lege (scrisoarea UK GDPR este în engleză), iar rezidenții din Colorado pot alege scrisoarea Colorado Privacy Act la **Setări**. [templates.md](templates.md) conține lista.

Brokerii înscriu persoanele din nou în timp, deci repetați la câteva săptămâni. Pentru ca Delistd să facă asta automat, deschideți **Setări > Automatizare** și instalați programarea.

## Trimiterea manuală

Cu opțiunea Omiteți aleasă, Delistd nu trimite niciodată nimic. Pe pagina **Brokeri**, fiecare broker are un link **E-mail** care afișează mesajul gata de trimis, cu un buton **Deschideți în aplicația de e-mail**. Trimiteți-l din aplicația dvs. obișnuită de e-mail, apoi apăsați **Marcați ca trimis**, astfel încât Delistd să îl urmărească. Este mai lent pentru peste 1.400 de brokeri, așa că mulți oameni îl folosesc pentru câțiva importanți și lasă restul în seama Delistd.

## Depanare

**Pagina „App passwords” spune că nu este disponibilă.** Google o ascunde când 2-Step Verification este dezactivată, pentru conturile din Advanced Protection și pentru multe conturi de serviciu sau de școală (Google Workspace) la care administratorul a dezactivat-o. Soluție: activați 2-Step Verification, folosiți o adresă Gmail personală sau folosiți opțiunea Omiteți și trimiteți manual.

**E-mailul de test eșuează cu „authentication failed” sau „username and password not accepted”.** Parola de aplicație a fost scrisă greșit sau a fost revocată. Creați una nouă conform Pasului 2 și lipiți-o din nou la **Setări**. Folosiți parola de aplicație, nu parola dvs. Google.

**Trimiterea se oprește cu „says the sending limit was reached”.** Furnizorul dvs. de e-mail v-a limitat pentru moment (o limită zilnică sau prea multe încercări de autentificare la rând). Setările sunt în regulă: nu recreați parola de aplicație. Limitele se resetează de obicei în 24 de ore, iar Delistd reia de unde a rămas la următoarea rulare. Dacă se tot repetă, scădeți `daily_send_limit` sub limita furnizorului dvs.

**E-mailul de test nu ajunge niciodată.** Verificați spamul. Apoi verificați folderul **Sent** din Gmail: dacă e acolo, trimiterea a funcționat.

**macOS: „can't be opened because Apple cannot check it for malicious software”.** Fișierul nu este semnat. Fie faceți clic dreapta pe el, alegeți **Open**, apoi din nou **Open**, fie rulați o dată în Terminal, din folderul care conține fișierul:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` nu se încarcă.** Asigurați-vă că fereastra neagră sau fereastra Terminal de la Pasul 4 este încă deschisă. Dacă un alt program folosește portul 8080, rulați `delistd serve -p 3000` și accesați `http://localhost:3000`.

**Am închis fereastra și Delistd s-a oprit.** Porniți-l din nou ca la Pasul 4. Setările și istoricul dvs. sunt salvate și reapar.

**Prefer să nu las o fereastră deschisă.** Folosiți **Setări > Automatizare** pentru ca computerul dvs. să ruleze Delistd după un program, în fundal.

Tot blocat? [Deschideți un issue](https://github.com/drumandbytes/delistd/issues/new) și spuneți ce pas a eșuat și ce arăta ecranul. Nu lipiți niciodată parola de aplicație într-un issue.

## Și mai departe

- Fila **Conturi** arată unde să vă ștergeți contul pe rețele sociale, în magazine online, pe site-uri de dating și în alte servicii care nu acceptă e-mailuri de ștergere: [account-checklist.md](account-checklist.md)
- [security.md](security.md): unde sunt păstrate datele și parolele dvs. și ce va face și ce nu va face Delistd cu ele
- [broker-replies.md](broker-replies.md): ce să faceți cu fiecare tip de răspuns
- [multi-profile.md](multi-profile.md): trimiterea și pentru un partener sau o rudă
- [commands.md](commands.md): referința completă a comenzilor și setărilor, pentru când doriți mai mult control
