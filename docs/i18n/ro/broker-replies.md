<!-- description: Cum să tratați răspunsurile brokerilor de date la cererile dvs. de ștergere: confirmări, verificări de identitate, refuzuri și ce clasifică Delistd automat. -->

# Tratarea răspunsurilor brokerilor

Ce faceți atunci când un broker de date răspunde la o cerere de ștergere. Majoritatea răspunsurilor nu necesită
nicio modificare în repo; cele care o necesită sunt fapte la nivel de broker, înregistrate în `data/brokers.yaml`.

## Cum ajung răspunsurile la dvs.

Răspunsurile ajung în căsuța de la care ați trimis. `delistd monitor` preia prin IMAP mesajele
de la domeniile brokerilor, clasifică fiecare mesaj (`internal/inbox/classify.go`) și scrie
rândurile din istoric și din flux; `delistd pipeline` arată ce mai necesită un om.
Citirea manuală a căsuței este aceeași muncă, fără scrierile în baza de date.

Starea fiecărei cereri (trimisă, confirmată de primire, confirmată, întârziată) se află în căsuța dvs. și în
istoricul SQLite; nu în acest repo. Doar faptele despre *brokerul însuși* ajung în
`data/brokers.yaml`. Vedeți [EU-NOTES.md](../EU-NOTES.md) pentru motivul pentru care aici nu există
un fișier cu starea de verificare.

**Expeditori neverificați.** Antetul `From` poate fi falsificat, așa că un răspuns care sună a succes sau a „nu deținem date” este considerat de încredere doar dacă serverul de primire a garantat pentru expeditor (`dmarc=pass` sau `dkim=pass` pentru domeniul expeditorului) sau dacă răspunsul citează `Message-ID`-ul unui e-mail trimis de Delistd acelui broker. În caz contrar este reținut: salvat cu „necesită verificare” și cu încrederea plafonată la 0,5, fără nicio schimbare a stării cererii; pagina Flux îl afișează ca să îl citiți. Antetul `Authentication-Results` este crezut doar când authserv-id-ul său corespunde domeniului gazdei căsuței, unui furnizor cunoscut sau cheii `inbox.auth_server_id`, iar DKIM trebuie să fie semnat de domeniul expeditorului (`header.d`; `header.i` doar ca rezervă; aliniere relaxată). Un mesaj fără niciun antet de încredere se consideră neverificat, nu falsificat. „Marcați ca verificat” elimină marcajul și, pentru un răspuns de succes sau de lipsă a datelor, aplică starea; un răspuns verificat nu mai este marcat din nou de o rescanare sau de `monitor --reclassify`. Notificările de returnare trec prin aceeași verificare, iar o returnare care citează un `Message-ID` trimis de Delistd se consideră și ea verificată; oricare alta pentru adresa unui broker real este raportată ca neverificată și ștearsă doar cu `bounces clear --include-unverified`. Pagina răspunsului și `delistd pipeline replies` arată de ce expeditorul acestuia nu a fost verificat.

**Stabilirea tipului unui răspuns de către dvs.** Când clasificatorul nu își dă seama ce înseamnă un răspuns („We do not hold any personal data about you”, „The data related to the details you provided has been deleted”), deschideți-l din Necesită verificare și folosiți „Setați tipul chiar dvs.” pe pagina de verificare: finalizat, nu deține date, formular necesar, confirmare necesară sau respins. Tipul este salvat cu încredere deplină, marcajele dispar, o rescanare sau `delistd monitor --reclassify` îl lasă neschimbat, iar ultima cerere către broker trece în etapa corespunzătoare, la fel ca atunci când răspunsul ar fi sosit clasificat astfel (un răspuns mai vechi decât ultima trimitere lasă etapa neschimbată). Din CLI obțineți același lucru cu `delistd pipeline replies --needs-review`, care le listează, și `delistd pipeline review <id> [--type t]`, care închide unul.

**Scrisori de reamintire.** Cu `options.followup` activat, un broker de la care nu a venit niciun răspuns după termen primește la următoarea trimitere o scrisoare de reamintire (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`); aceasta apare în istoric și în raportul de dovezi sub acel nume de șablon. Orice răspuns, inclusiv o returnare sau unul neclasificat, face ca următoarea trimitere să fie din nou o cerere obișnuită, așa că clasificați răspunsurile înainte de ciclul următor. Un broker care tace și după reamintire nu mai este întrebat până la `resend_after_days`; redactați în schimb o plângere cu `delistd complaint`.

**Scrisori minime.** Cu `options.minimal_details` activat, scrisorile conțin doar numele, e-mailul și țara, așa că așteptați-vă la mai multe răspunsuri de tipul „avem nevoie de mai multe informații ca să vă găsim”. Răspundeți-le manual, cu detaliul suplimentar cerut de broker; acesta este compromisul asumat, nu o greșeală a brokerului.

**Răspunsuri de pe alt domeniu.** Un răspuns este asociat unui broker mai întâi după domeniul expeditorului, apoi după un subdomeniu al acestuia (`mg.mailer.intelius.com` pentru `intelius.com`). Câștigă cel mai apropiat domeniu părinte indexat, iar platformele partajate, precum `hubspot.com`, nu dețin niciun subdomeniu.

O platformă de confidențialitate sau un helpdesk (OneTrust, Zendesk, Jira) care răspunde de pe propriul domeniu este asociat prin `Message-ID`-ul pe care îl citează în `In-Reply-To` sau `References`: brokerul este cel a cărui cerere purta acel id. Id-ul citat arată doar cum a fost găsit răspunsul, așa că un succes sau un „nu deținem date” de la un astfel de expeditor are în continuare nevoie de un rezultat `dmarc` sau `dkim` reușit; altfel este reținut pentru verificare.

Când nimic din toate acestea nu se potrivește, `delistd monitor --unmatched` listează mesajele recente care par a fi un răspuns (domeniul unei platforme de confidențialitate sau un subiect legat de confidențialitate), iar `delistd monitor --attach <message-id> --broker <id>` îl încadrează pe unul la brokerul pe care îl indicați. Pe pagina Flux, același lucru se face din Răspunsuri neasociate, apoi Arhivați la acest broker. L-ați citit dvs., așa că se consideră garantat, iar propriul său `Message-ID` este păstrat, pentru ca următorul răspuns al platformei din acel fir să fie asociat de la sine. Nu se salvează nimic până când nu îl atașați.

Rămân neasociate: un răspuns de pe alt domeniu care nu citează nimic de la noi (multe sisteme de tichete își trimit prima confirmare de primire ca fir nou) și unul la o cerere fără `Message-ID` salvat, de exemplu una marcată ca trimisă manual.

**Ce profil primește un răspuns.** Când mai multe profiluri folosesc aceeași căsuță, răspunsul este arhivat la profilul al cărui e-mail purta `Message-ID`-ul citat (`In-Reply-To` sau `References`). Un răspuns care nu citează niciunul ajunge la profilul care a trimis cel mai recent e-mail acelui broker.

**Limite de conectare.** `monitor` acordă fiecărei căsuțe 30 de secunde pentru conectare, 60 de secunde pentru fiecare comandă IMAP și 5 minute în total, astfel încât un server blocat să nu poată bloca o scanare.

După ce ați tratat un răspuns, mutați-l din căsuța de intrare (Trash este în regulă: este
reversibil, iar nimic de aici nu golește coșul).

## Răspuns → acțiune

Clasificările corespund lui `ResponseType` din `internal/inbox/response.go`.

| Răspunsul spune | Tip | Acțiune |
|---|---|---|
| Ștergere făcută / suprimat / „nu mai deținem datele dvs.” | `success` | niciuna: arhivați mesajul |
| „Nu există înregistrare / nicio potrivire pentru dvs.” de la un broker autentic | `no_data_held` („Nu deține date”) | niciuna: rămâne un broker real, o viitoare re-colectare vă poate înscrie din nou |
| „Nu suntem un broker de date” / „doar B2B, în afara domeniului” | `rejected` | verificați politica de confidențialitate. Dacă firma nu deține date despre persoane în afara propriilor clienți: eliminați intrarea din `data/brokers.yaml`, apoi verificați pragul minim al numărului de brokeri (mai jos). Dacă deține persoane doar în rolul lor profesional: setați `b2b: true` și adăugați o notă datată. Dacă o firmă B2B cere să fie scoasă din listă: eliminați-o și consemnați-o în [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| „Nu procesăm aceasta prin e-mail - folosiți formularul / portalul nostru web” | `form_required` | setați `email: ""`, setați/reîmprospătați `opt_out_url` la formularul indicat de ei, adăugați o linie `notes:` datată |
| „Deținem date doar pentru țara X; nu ne mai trimiteți cereri din altă parte” | - | setați `countries: [XX]` (cod ISO) și adăugați o linie `notes:` datată; eliminați în schimb intrarea dacă cer eliminarea |
| Nu acționează fără un document de identitate emis de stat | - | refuzați mai întâi cu `delistd pipeline refuse-id <id> --send` (cereri în temeiul GDPR și UK GDPR). Dacă insistă: setați `category: requires-id`, adăugați o linie `notes:` datată (utilizatorii exclud această categorie în masă) |
| Link de confirmare / de identitate pe care trebuie să dați clic | `confirmation_required` | apăsați-l (sau rulați `delistd confirm`): nicio modificare de date. `confirm` deschide doar linkuri `https` de pe domeniul propriu al brokerului |
| „Deținem doar identificatori de publicitate mobili; trimiteți-ne MAID / IDFA / AAID” | oricare (un marcaj, nu un tip) | Marcat „Cere un identificator de publicitate”. Răspundeți cu `delistd pipeline reply-adid <id> [--label phone] --send` sau din caseta „Răspundeți cu identificatorul de publicitate” de pe pagina de verificare. ID-ul provine din `advertising_ids` al profilului și se trimite o singură dată, la adresa proprie a brokerului. Nu îl puneți niciodată într-un șablon de cerere sau în `notes:`. Răspunsurile salvate anterior primesc marcajul după `delistd monitor --reclassify` |
| Returnare / adresă inexistentă | `bounced` | `delistd bounces mark <id>`, sau setați manual `email: ""` + notă datată. Nu ștergeți niciodată un broker real din cauza unei returnări: `MarkEmailUnreachable` din `internal/broker/broker.go` există pentru ca înregistrarea să supraviețuiască până la o adresă funcțională ulterioară |
| Refuză pe baza unei excepții legale reale (FCRA / GLBA / DPPA), fundătură autentică | `rejected` | setați `email: ""`, adăugați o linie `notes:` datată care citează temeiul; păstrați rândul (vedeți intrarea `goodhire`) |

Un răspuns `no_data_held` nu necesită nicio acțiune, dar verificați-l mai întâi: cererea trece în „Nu deține date” doar când răspunsul este sigur (cel puțin 0,7) și nu este marcat pentru verificare. Subiectele de tipul „not found” sau „no record” nu contează ele singure ca refuzuri; corpul mesajului decide. Folosiți acțiunea de reclasificare (`monitor --reclassify`) pentru un răspuns mai vechi care încă apare ca `rejected` și se citește ca lipsă de înregistrare. Răspunsurile condiționale și cererile de verificare a identității necesită în continuare verificare.

Reclasificarea lucrează pe textul stocat, fără a prelua mesaje. Rezolvă cererea curentă și lucrările în așteptare depășite doar când ultimul răspuns este sigur și păstrează cererile și sarcinile mai noi, lucrările finalizate sau omise, progresul manual din flux, mesajele originale și notele sarcinilor.

„Eliminați intrarea” față de „goliți e-mailul” este o chestiune de apreciere: ștergeți când
compania nu este cu adevărat un broker și nu există nimic la care să reveniți; goliți + adăugați
o notă când este un broker pe care pur și simplu nu îl puteți contacta prin e-mail sau o fundătură care merită ținută minte.

## Editarea `data/brokers.yaml`

- **Note datate**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Adăugați la o notă existentă în loc să îi înlocuiți istoricul.
- **Commit-uri**: modificarea unei singure intrări per commit, acolo unde este practic, cu scopul `fix(brokers):` sau `chore(brokers):`. Conventional Commits; release-please le citește.
- **Fișiere generate**: `site/data/brokers.json` și `site/data/guides.json` sunt produse de `delistd guides` și ignorate de git; Hugo construiește paginile de ghiduri din ele (`site/content/brokers/_content.gotmpl`). Nu le regenerați pentru o editare de date.
- **Pragul minim al numărului**: după orice adăugare/eliminare, rulați `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, site-ul și pagina web de configurare afirmă toate „1,400+”: păstrați numărul real la cel puțin 1.400 sau corectați-le pe toate ([auditing.md](auditing.md#the-public-count-claim)). CI-ul `internal/broker` eșuează, de asemenea, sub `MinSaneBrokerCount` (200).
