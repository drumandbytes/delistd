<!-- description: Configurazione passo passo per chi lo usa per la prima volta: scaricare Delistd, creare una password per app di Gmail, eseguire la procedura guidata e inviare le prime richieste di cancellazione. -->

# Per iniziare, passo dopo passo

Questa guida è pensata per chi non ha mai usato una riga di comando o uno strumento self-hosted. Richiede circa 15 minuti. Se si blocca, passi alla sezione [Risoluzione dei problemi](#risoluzione-dei-problemi).

Delistd funziona sul suo computer e non ha alcun nostro server. Ecco dove vanno i suoi dati:

- **Il suo provider di posta** (Gmail, ecc.): riceve le email inviate da Delistd e gli permette di leggere le risposte, tramite la sua password per app.
- **I data broker**: ricevono le sue richieste di cancellazione, che contengono il suo nome e gli eventuali dati inseriti. Anche i moduli di opt-out e i link di conferma aprono siti web dei broker. Ogni broker a cui scrive li riceve, compresi quelli che risultano non avere nulla su di lei.
- **GitHub**: solo se fa clic su «Aggiorna l'elenco dei broker» (o esegue `delistd update-brokers`); in quel caso Delistd scarica un file pubblico. Nessuno dei suoi dati viene inviato.
- **Il suo agente IA**: solo se attiva la [funzione MCP](mcp.md) sperimentale.

Nulla arriva al progetto Delistd, e non c'è alcun tracciamento né telemetria.

## Prima di iniziare

Servono:

- Un computer con macOS, Windows o Linux. Delistd non è un'app per smartphone.
- Un indirizzo email da cui è disposto a inviare (funzionano Gmail, iCloud, Fastmail e altri). Delistd invia ogni richiesta di cancellazione da quell'indirizzo, quindi le risposte dei broker arrivano nella sua posta in arrivo.
- Il suo nome e, se vuole che i broker la trovino in modo affidabile, il suo indirizzo postale.

**Non** serve saper programmare.

## Passo 1: Decida come inviare le email

Delistd può inviare le email al suo posto oppure consegnargliele perché le invii lei. Scelga ora, perché da questo dipende ciò che inserirà più avanti.

| | Delistd le invia | Le invia lei stesso |
|---|---|---|
| Configurazione | Un passaggio in più: creare una password per app (sotto) | Nulla da configurare |
| Password data a Delistd | Una password per app, non quella vera | Nessuna |
| Impegno per ogni broker | Nessuno per l'invio; alcune risposte richiedono il suo intervento | Aprire, rivedere e inviare a mano ogni email |
| Adatto a | La maggior parte delle persone | Chi non vuole dare a nessuno strumento l'accesso alla posta |

Se sceglie «le invio io», passi direttamente al [Passo 5](#passo-5-esegua-la-procedura-guidata) e selezioni l'opzione **Salta** nella pagina dell'email. Veda [Invio a mano](#invio-a-mano) per come funziona.

## Passo 2: Ottenga una password per app (Gmail)

Delistd non chiede la sua password di Google. Chiede una **password per app**, una password separata di 16 caratteri che Google genera per una singola app. Può soltanto inviare e leggere la posta, può essere eliminata in qualsiasi momento, e la sua vera password di Google resta privata.

Delistd non usa «Accedi con Google» (OAuth). Google richiede per questo una revisione dell'app, che uno strumento open source self-hosted non può ragionevolmente superare. La password per app è l'alternativa supportata.

1. Vada su [myaccount.google.com/security](https://myaccount.google.com/security) e acceda.
2. Trovi **Verifica in due passaggi**. Se indica **Disattivata**, la attivi e segua le istruzioni (va bene un numero di telefono o un'app di autenticazione). Senza di essa le password per app non sono disponibili.
3. Apra [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Se la pagina dice che l'impostazione «non è disponibile per il suo account», veda [Risoluzione dei problemi](#risoluzione-dei-problemi).
4. Digiti un nome come `Delistd` e faccia clic su **Crea**.
5. Google mostra una password di 16 caratteri in un riquadro giallo, come `abcd efgh ijkl mnop`. La copi subito. Google non la mostrerà più. Gli spazi non contano quando la incolla in Delistd.

Tenga aperta quella finestra o incolli la password in un posto temporaneo fino al Passo 5.

Usa un altro provider? La [tabella dei provider](email-providers.md) elenca ciò che serve a ciascuno (anche iCloud e Fastmail usano password per app; Proton Mail richiede la sua app Bridge).

## Passo 3: Scarichi Delistd

Scelga la riga che corrisponde al suo computer.

**macOS o Linux con Homebrew** (apra l'app Terminale e incolli queste due righe):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, oppure macOS/Linux senza Homebrew:**

1. Apra la [pagina delle Release](https://github.com/drumandbytes/delistd/releases/latest).
2. Sotto **Assets**, scarichi il file per il suo sistema:
   - Windows: il file che termina con `_windows_amd64.exe` (per esempio `delistd_<version>_windows_amd64.exe`)
   - Mac con chip Apple (M1 o successivo): `_darwin_arm64.tar.gz`
   - Mac con chip Intel: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (oppure `_arm64` su ARM)
3. Lo metta in un posto facile da trovare, come la cartella Download. Su Mac o Linux, faccia doppio clic sul `.tar.gz` per estrarlo.

Non sa che Mac ha? Menu Apple > **Informazioni su questo Mac**: «Chip: Apple M…» significa chip Apple, «Processore: Intel» significa Intel.

La prima volta Windows può mostrare una schermata blu «Windows ha protetto il PC» perché il file non è firmato. Faccia clic su **Ulteriori informazioni**, poi su **Esegui comunque**. Su Mac, se dice che l'app non può essere aperta, veda [Risoluzione dei problemi](#risoluzione-dei-problemi).

## Passo 4: Avvii Delistd

**Windows:** faccia doppio clic sul `.exe` scaricato. Si apre una finestra nera e il browser apre Delistd. Lasci aperta la finestra nera: chiuderla ferma Delistd.

**macOS (file scaricato):** faccia doppio clic sul file `delistd` estratto. Si apre il Terminale e il browser apre Delistd. Se macOS rifiuta, veda [Risoluzione dei problemi](#risoluzione-dei-problemi).

**macOS o Linux con Homebrew:** apra l'app **Terminale** (prema Cmd+Spazio, digiti `Terminale`, prema Invio), digiti `delistd` e prema Invio.

**Linux (file scaricato):** apra un terminale nella cartella con il file ed esegua `./delistd`.

Se il browser non si apre da solo, apra **<http://localhost:8080>**. Questo indirizzo funziona solo sul suo computer. Per usare una porta diversa, esegua `delistd serve -p 3000`.

## Passo 5: Esegua la procedura guidata

La pagina la accompagna attraverso tre schermate.

**1. Benvenuto.** Faccia clic su **Inizia**. Se preferisce un'altra lingua, il selettore nel piè di pagina cambia l'intera interfaccia (35 lingue, veda [languages.md](languages.md)); la scelta viene ricordata nel browser.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-it-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-it-light.webp" alt="Schermata I suoi dati" width="420">
</picture>

**2. I suoi dati.** Inserisca nome, indirizzo email e, idealmente, indirizzo e Paese. I broker usano questi dati per associare le richieste ai record, quindi più sono accurati, più record vengono trovati. Restano sul suo computer. I campi facoltativi (telefono, data di nascita, nomi precedenti) aiutano ma non sono obbligatori. Ogni azienda a cui scrive riceve i campi che compila, quindi quelli facoltativi sono un compromesso.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-it-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-it-light.webp" alt="Schermata Colleghi la sua email con Gmail selezionato" width="420">
</picture>

**3. Colleghi la sua email.**

- **Provider di posta:** scelga **Gmail** (o il suo). Le impostazioni del server si compilano da sole. Ignori il menu a tendina **Impostazioni del server**.
- **Indirizzo email:** il suo indirizzo Gmail.
- **Password per app:** incolli il codice di 16 caratteri del Passo 2.
- Faccia clic su **Continua**.

Per inviare a mano, faccia clic su **Salta: invierò io le email** sotto il pulsante Continua e lasci vuoti i campi.

Delistd propone poi di inviare un'**email di prova** a lei stesso. Ci faccia clic, controlli la posta in arrivo (e la cartella spam) e proceda. Se la prova fallisce, veda [Risoluzione dei problemi](#risoluzione-dei-problemi).

## Passo 6: Invii le prime richieste

1. Apra **Broker** nel menu in alto. Legga **Prima del suo primo invio**: mostra quante aziende riceverebbero un'e-mail e quali suoi dati contiene ogni lettera. Delistd non sa quali di esse detengono i suoi dati: molte risponderanno di non avere nulla, e un'e-mail inviata non si può richiamare.
2. Scelga chi deve ricevere le sue richieste, spunti se vuole «Invia solo i dati necessari per trovare i miei record» e prema **Salva e consenti l'invio**. Per controllare prima, apra **Filtri di invio avanzati** e prema **Anteprima di Invia a tutti**.
3. Faccia clic su **Invia a tutti**. Prima le viene chiesto di confermare quante aziende riceveranno un'email ora. Delistd invia fino a 450 email al giorno (appena sotto il limite di Gmail) e prosegue alla successiva esecuzione finché tutti i broker non sono stati contattati.
4. Lo lasci lavorare per qualche giorno. Il **Pannello** mostra chi ha risposto e cosa richiede il suo intervento.

Invia a tutti scrive via email ai broker che accettano richieste per email (oltre 1.000 dei 1.400+ dell'elenco). Gli altri accettano solo un modulo di opt-out sul proprio sito; la pagina **Broker** li segnala e collega il modulo, e lo compila lei stesso.

Alcuni broker rispondono con un link da cliccare o un modulo da compilare. Delistd li elenca nella pagina **Pipeline**, così può vedere cosa richiede il suo intervento. [Risposte dei broker](broker-replies.md) spiega cosa significa ogni tipo di risposta.

Il suo paese determina la lettera. I profili UE e SEE inviano la lettera GDPR, nella lingua del broker dove esiste una traduzione. I 20 paesi con una lettera secondo la legge locale, dal Regno Unito, dal Brasile e dal Messico fino a Turchia, Arabia Saudita e Singapore, ricevono una lettera scritta per la propria legge (la lettera UK GDPR è in inglese), e i residenti in Colorado possono scegliere la lettera del Colorado Privacy Act in **Impostazioni**. [templates.md](templates.md) ha l'elenco.

I broker reinseriscono le persone nel tempo, quindi ripeta ogni poche settimane. Per far sì che Delistd lo faccia automaticamente, apra **Impostazioni > Automazione** e installi la pianificazione.

## Invio a mano

Con l'opzione Salta scelta, Delistd non invia mai nulla. Nella pagina **Broker** ogni broker ha un link **Email** che mostra il messaggio pronto da inviare con un pulsante **Apri nell'app di posta**. Lo invii dalla sua normale app di posta, poi prema **Segna come inviata** così che Delistd lo tracci. Con più di 1.400 broker è più lento, quindi molti lo usano per una manciata di broker importanti e lasciano che Delistd invii il resto.

## Risoluzione dei problemi

**La pagina «Password per app» dice che non è disponibile.** Google la nasconde quando la Verifica in due passaggi è disattivata, per gli account con Protezione avanzata e per molti account di lavoro o scuola (Google Workspace) in cui l'amministratore l'ha disattivata. Soluzione: attivi la Verifica in due passaggi, oppure usi un indirizzo Gmail personale, oppure usi l'opzione Salta e invii a mano.

**L'email di prova fallisce con «authentication failed» o «username and password not accepted».** La password per app è stata digitata male o revocata. Ne crei una nuova al Passo 2 e la incolli di nuovo in **Impostazioni**. Usi la password per app, non la password di Google.

**L'invio si interrompe con «says the sending limit was reached».** Il suo provider di posta l'ha limitata per ora (un limite giornaliero, o troppi tentativi di accesso consecutivi). Le impostazioni sono a posto: non ricrei la password per app. I limiti di solito si azzerano entro 24 ore, e Delistd riprende da dove si era fermato alla successiva esecuzione. Se continua a succedere, abbassi `daily_send_limit` sotto il limite del suo provider.

**L'email di prova non arriva mai.** Controlli lo spam. Poi controlli la cartella **Posta inviata** di Gmail: se è lì, l'invio ha funzionato.

**macOS: «non può essere aperto perché Apple non può verificare l'assenza di software dannoso».** Il file non è firmato. Faccia clic con il tasto destro, scelga **Apri**, poi di nuovo **Apri**, oppure esegua questo comando una volta nel Terminale dalla cartella che contiene il file:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` non si carica.** Si assicuri che la finestra nera o del Terminale del Passo 4 sia ancora aperta. Se un altro programma usa la porta 8080, esegua `delistd serve -p 3000` e visiti `http://localhost:3000`.

**Ho chiuso la finestra e Delistd si è fermato.** Lo avvii di nuovo come al Passo 4. Le sue impostazioni e la cronologia sono salvate e tornano.

**Preferirei non lasciare una finestra aperta.** Usi **Impostazioni > Automazione** per far eseguire Delistd in background dal suo computer a intervalli pianificati.

Ancora bloccato? [Apra una issue](https://github.com/drumandbytes/delistd/issues/new) indicando quale passo è fallito e cosa mostrava lo schermo. Non incolli mai la sua password per app in una issue.

## Cosa fare dopo

- La scheda **Account** elenca dove cancellare il suo account su social media, shopping, incontri e altri servizi che non accettano email di rimozione: [account-checklist.md](account-checklist.md)
- [security.md](security.md): dove sono conservati i suoi dati e le sue password, e cosa Delistd farà e non farà con essi
- [broker-replies.md](broker-replies.md): cosa fare con ogni tipo di risposta
- [multi-profile.md](multi-profile.md): inviare anche per un partner o un familiare
- [commands.md](commands.md): il riferimento completo di comandi e impostazioni, per quando vuole più controllo
