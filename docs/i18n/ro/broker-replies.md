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
un fișier cu starea de revizuire.

**Expeditori neverificați.** Antetul `From` poate fi falsificat, așa că un răspuns care sună a succes sau a „nu deținem date” este considerat de încredere doar dacă serverul de primire a garantat expeditorul (`dmarc=pass` sau `dkim=pass` pentru domeniul expeditorului) sau dacă răspunsul citează `Message-ID` al unui e-mail trimis de Delistd acelui broker. În caz contrar, este salvat, marcat „necesită verificare”, cu încrederea plafonată la 0,5, și nu avansează etapa din flux; pagina Pipeline îl afișează pentru a-l citi. Un e-mail fără antetul `Authentication-Results` este considerat neverificat, nu falsificat. Notificările de respingere trec prin aceeași verificare: una pentru adresa unui broker real, fără rezultat DMARC sau DKIM pozitiv, este raportată ca neverificată și nu este ștearsă niciodată automat.

**Ce profil primește un răspuns.** Când mai multe profiluri folosesc aceeași căsuță, răspunsul este arhivat la profilul al cărui e-mail purta `Message-ID`-ul citat (`In-Reply-To` sau `References`). Un răspuns care nu citează niciunul ajunge la profilul care a trimis cel mai recent e-mail acelui broker.

**Limite de conectare.** `monitor` acordă fiecărei căsuțe 30 de secunde pentru conectare, 60 de secunde pentru fiecare comandă IMAP și 5 minute în total, astfel încât un server blocat să nu poată bloca o scanare.

După ce ați tratat un răspuns, mutați-l din căsuța de intrare (Trash este în regulă: este
reversibil, iar nimic de aici nu golește coșul).

## Răspuns → acțiune

Clasificările corespund lui `ResponseType` din `internal/inbox/response.go`.

| Răspunsul spune | Tip | Acțiune |
|---|---|---|
| Ștergere făcută / suprimat / „nu mai deținem datele dvs.” | `success` | niciuna: arhivați mesajul |
| „Nu există înregistrare / nicio potrivire pentru dvs.” de la un broker autentic | `no_data_held` (No data held) | niciuna: rămâne un broker real, o viitoare re-colectare vă poate înscrie din nou |
| „Nu suntem un broker de date” / „doar B2B, în afara domeniului” | `rejected` | eliminați intrarea din `data/brokers.yaml`, apoi verificați pragul minim al numărului de brokeri (mai jos) |
| „Nu procesăm aceasta prin e-mail - folosiți formularul / portalul nostru web” | `form_required` | setați `email: ""`, setați/reîmprospătați `opt_out_url` la formularul indicat de ei, adăugați o linie `notes:` datată |
| „Deținem date doar pentru țara X; nu ne mai trimiteți cereri din altă parte” | - | setați `countries: [XX]` (cod ISO) și adăugați o linie `notes:` datată; eliminați în schimb intrarea dacă cer eliminarea |
| Nu acționează fără un document de identitate emis de stat | - | setați `category: requires-id`, adăugați o linie `notes:` datată (utilizatorii exclud această categorie în masă) |
| Link de confirmare / de identitate pe care trebuie să dați clic | `confirmation_required` | apăsați-l (sau rulați `delistd confirm`): nicio modificare de date. `confirm` deschide doar linkuri `https` de pe domeniul propriu al brokerului |
| Respingere / adresă inexistentă | `bounced` | `delistd mark-bounced <id>`, sau setați manual `email: ""` + notă datată. Nu ștergeți niciodată un broker real din cauza unei respingeri: `MarkEmailUnreachable` din `internal/broker/broker.go` există pentru ca înregistrarea să supraviețuiască până la o adresă funcțională ulterioară |
| Refuză pe baza unei excepții legale reale (FCRA / GLBA / DPPA), fundătură autentică | `rejected` | setați `email: ""`, adăugați o linie `notes:` datată care citează temeiul; păstrați rândul (vedeți intrarea `goodhire`) |

Un răspuns `no_data_held` nu necesită nicio acțiune, dar verificați-l mai întâi: cererea trece în „No data held” doar când răspunsul este sigur (cel puțin 0,7) și nu este marcat pentru revizuire. Subiectele de tipul „not found” sau „no record” nu contează ele singure ca refuzuri; corpul mesajului decide. Folosiți acțiunea de reclasificare (`monitor --reclassify`) pentru un răspuns mai vechi care încă apare ca `rejected` și se citește ca lipsă de înregistrare. Răspunsurile condiționale și cererile de verificare a identității necesită în continuare revizuire.

Reclasificarea lucrează pe textul stocat, fără a prelua mesaje. Rezolvă cererea curentă și lucrările în așteptare depășite doar când ultimul răspuns este sigur și păstrează cererile și sarcinile mai noi, lucrările finalizate sau omise, progresul manual din flux, mesajele originale și notele sarcinilor.

„Eliminați intrarea” față de „goliți e-mailul” este o chestiune de apreciere: ștergeți când
compania nu este cu adevărat un broker și nu există nimic la care să reveniți; goliți + adăugați
o notă când este un broker pe care pur și simplu nu îl puteți contacta prin e-mail sau o fundătură care merită ținută minte.

## Editarea `data/brokers.yaml`

- **Note datate**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Adăugați la o notă existentă în loc să îi înlocuiți istoricul.
- **Commit-uri**: modificarea unei singure intrări per commit, acolo unde este practic, cu scopul `fix(brokers):` sau `chore(brokers):`. Conventional Commits; release-please le citește.
- **Fișiere generate**: `site/data/brokers.json` și `site/data/guides.json` sunt produse de `delistd guides` și ignorate de git; Hugo construiește paginile de ghiduri din ele (`site/content/brokers/_content.gotmpl`). Nu le regenerați pentru o editare de date.
- **Pragul minim al numărului**: după orice adăugare/eliminare, rulați `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, site-ul și pagina web de configurare afirmă toate „1,300+”: păstrați numărul real la cel puțin 1.300 sau corectați-le pe toate ([auditing.md](auditing.md#the-public-count-claim)). CI-ul `internal/broker` eșuează, de asemenea, sub `MinSaneBrokerCount` (200).
