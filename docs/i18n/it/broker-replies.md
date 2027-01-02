<!-- description: Come gestire le risposte dei data broker alle sue richieste di cancellazione: conferme, verifiche d'identità, rifiuti e cosa classifica automaticamente Delistd. -->

# Gestire le risposte dei broker

Cosa fare quando un data broker risponde a una richiesta di cancellazione. La maggior parte delle risposte non richiede modifiche al repository; quelle che le richiedono sono fatti riguardanti il broker, registrati in `data/brokers.yaml`.

## Come le risposte arrivano a lei

Le risposte arrivano nella casella da cui ha inviato. `delistd monitor` preleva via IMAP la posta dei domini dei broker, classifica ciascun messaggio (`internal/inbox/classify.go`) e scrive le righe della cronologia e della pipeline; `delistd pipeline` mostra cosa richiede ancora un intervento umano. Leggere la posta in arrivo a mano è lo stesso lavoro senza le scritture nel database.

Lo stato di ogni richiesta (inviata, confermata come ricevuta, confermata, in ritardo) si trova nella sua casella di posta e nella cronologia SQLite; non in questo repository. Solo i fatti sul *broker stesso* vanno in `data/brokers.yaml`. Veda [EU-NOTES.md](../EU-NOTES.md) per capire perché qui non c'è alcun file sullo stato delle revisioni.

**Mittenti non verificati.** L'intestazione `From` può essere falsificata, quindi una risposta che appare come riuscita o «Nessun dato conservato» è considerata attendibile solo se il server ricevente ha garantito per il mittente (`dmarc=pass`, oppure `dkim=pass` per il dominio del mittente) o se la risposta cita il `Message-ID` di un'email che Delistd ha inviato a quel broker. Altrimenti viene trattenuta: salvata come «Da verificare», con confidenza limitata a 0,5 e senza alcuna modifica allo stato della richiesta; la pagina Pipeline la mostra perché lei la legga. L'intestazione `Authentication-Results` è considerata attendibile solo quando il suo authserv-id corrisponde al dominio dell'host della casella, a un provider noto o a `inbox.auth_server_id`, e DKIM deve essere firmato dal dominio del mittente (`header.d`; `header.i` solo come ripiego; allineamento relaxed). La posta senza un'intestazione attendibile conta come non verificata, non come falsificata. «Segna come rivisto» rimuove il contrassegno e, per una risposta di successo o di assenza di dati, applica lo stato; una risposta già rivista non viene contrassegnata di nuovo da una nuova scansione o da `monitor --reclassify`. Le notifiche di rimbalzo subiscono lo stesso controllo, e anche un rimbalzo che cita un `Message-ID` inviato da Delistd conta come verificato; ogni altro, per un indirizzo di broker reale, viene segnalato come non verificato e cancellato solo con `bounces clear --include-unverified`. La pagina della risposta e `delistd pipeline replies` indicano perché il mittente non è stato verificato.

**Impostare lei il tipo di una risposta.** Quando il classificatore non riesce a capire che cosa significa una risposta («We do not hold any personal data about you», «The data related to the details you provided has been deleted»), la apra da Da verificare e usi «Imposti il tipo manualmente» nella pagina di verifica: completata, nessun dato conservato, modulo richiesto, conferma richiesta o respinta. Il tipo viene salvato con confidenza piena, i contrassegni vengono rimossi, una nuova scansione o `delistd monitor --reclassify` non lo toccano, e la richiesta più recente al broker passa alla fase corrispondente, come se la risposta fosse arrivata già classificata così (una risposta più vecchia dell'ultimo invio lascia la fase invariata). La CLI fa lo stesso con `delistd pipeline replies --needs-review` per elencarle e `delistd pipeline review <id> [--type t]` per chiuderne una.

**Lettere di sollecito.** Con `options.followup` attivo, un broker che non ha dato alcuna risposta dopo la scadenza del termine riceve al prossimo invio una lettera di sollecito (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`); compare nella cronologia e nel rapporto delle prove con il nome di quel modello. Qualsiasi risposta, compresi un rimbalzo o una risposta non classificata, fa sì che l'invio successivo sia di nuovo una richiesta normale, quindi classifichi le risposte prima del ciclo successivo. Un broker ancora in silenzio dopo il sollecito non viene interpellato di nuovo fino a `resend_after_days`; rediga piuttosto un reclamo con `delistd complaint`.

**Lettere minime.** Con `options.minimal_details` attivo, le lettere contengono solo nome, email e Paese, quindi si aspetti più risposte del tipo «ci servono altre informazioni per trovarla». Risponda a mano con i dati aggiuntivi che il broker chiede; è il compromesso voluto, non un difetto del broker.

**Risposte da un altro dominio.** Una risposta viene associata a un broker prima in base al dominio del mittente, poi in base a un suo sottodominio (`mg.mailer.intelius.com` per `intelius.com`). Prevale il dominio padre indicizzato più vicino, e le piattaforme condivise come `hubspot.com` non possiedono sottodomini.

Una piattaforma per la privacy o un helpdesk (OneTrust, Zendesk, Jira) che risponde dal proprio dominio viene associato tramite il `Message-ID` che cita in `In-Reply-To` o `References`: il broker è quello la cui richiesta portava quell'id. L'id citato è il modo in cui la risposta è stata trovata, quindi una risposta di successo o «Nessun dato conservato» da un mittente di questo tipo richiede comunque un risultato `dmarc` o `dkim` superato, altrimenti viene trattenuta per la verifica.

Quando nulla di tutto ciò corrisponde, `delistd monitor --unmatched` elenca la posta recente che sembra una risposta (il dominio di una piattaforma per la privacy o un oggetto che riguarda la privacy), e `delistd monitor --attach <message-id> --broker <id>` ne archivia una sotto il broker che lei indica. L'ha letta lei, quindi conta come garantita, e il suo `Message-ID` viene conservato in modo che la risposta successiva della piattaforma in quella conversazione venga associata da sola. Nulla viene salvato finché non esegue l'associazione.

Restano non associate: una risposta da un altro dominio che non cita nulla di nostro (molti sistemi di ticket inviano la prima conferma di ricezione come nuova conversazione), e una risposta a una richiesta priva di `Message-ID` salvato, come una richiesta segnata come inviata a mano.

**Quale profilo riceve una risposta.** Quando più profili condividono una casella, una risposta viene archiviata sotto il profilo la cui email portava il `Message-ID` che cita (`In-Reply-To` o `References`). Una risposta che non ne cita nessuno va al profilo che ha scritto più di recente a quel broker.

**Limiti di connessione.** `monitor` concede a ogni casella 30 secondi per connettersi, 60 secondi per comando IMAP e 5 minuti in tutto, così un server bloccato non può bloccare una scansione.

Una volta gestita una risposta, la sposti fuori dalla posta in arrivo (il Cestino va bene: è reversibile, e nulla qui lo svuota).

## Risposta → azione

Le classificazioni corrispondono a `ResponseType` in `internal/inbox/response.go`.

| La risposta dice | Tipo | Azione |
|---|---|---|
| Cancellazione eseguita / soppressione / «non deteniamo più i suoi dati» | `success` | nessuna: archiviare la posta |
| «Nessun record / nessuna corrispondenza» da un broker autentico | `no_data_held` (Nessun dato conservato) | nessuna: resta un vero broker, una futura nuova raccolta potrebbe elencarla di nuovo |
| «Non siamo un data broker» / «solo B2B, fuori ambito» | `rejected` | controllare la sua informativa sulla privacy. Se non detiene dati di persone oltre ai propri clienti: rimuovere la voce da `data/brokers.yaml`, poi controllare la soglia minima del conteggio (sotto). Se detiene persone solo nel loro ruolo lavorativo: impostare `b2b: true` e aggiungere una nota datata. Se un'azienda B2B chiede di essere tolta dall'elenco: rimuoverla e annotarla in [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| «Non elaboriamo questo per email - usi il nostro modulo web / portale» | `form_required` | impostare `email: ""`, impostare/aggiornare `opt_out_url` con il modulo indicato, aggiungere una riga `notes:` datata |
| «Deteniamo dati solo per il Paese X; smettete di inviarci richieste da altrove» | - | impostare `countries: [XX]` (codice ISO) e aggiungere una riga `notes:` datata; rimuovere invece la voce se chiedono la rimozione |
| Non agiscono senza un documento d'identità governativo | - | prima rifiutare con `delistd pipeline refuse-id <id> --send` (richieste ai sensi del GDPR e del UK GDPR). Se insistono: impostare `category: requires-id`, aggiungere una riga `notes:` datata (gli utenti escludono questa categoria in blocco) |
| Link di conferma / identità da cliccare | `confirmation_required` | cliccarlo (o eseguire `delistd confirm`): nessuna modifica ai dati. `confirm` apre solo link `https` sul dominio del broker stesso |
| «Deteniamo solo ID pubblicitari mobili; ci invii il suo MAID / IDFA / AAID» | qualsiasi (un contrassegno, non un tipo) | Contrassegnata «Chiede un ID pubblicitario». Risponda con `delistd pipeline reply-adid <id> [--label phone] --send` oppure con il riquadro «Rispondi con l'ID pubblicitario» nella pagina di verifica. L'ID proviene dagli `advertising_ids` del profilo e va una volta sola, all'indirizzo del broker stesso. Non lo inserisca mai in un modello di richiesta né in `notes:`. Le risposte salvate in precedenza ricevono il contrassegno dopo `delistd monitor --reclassify` |
| Rimbalzo / indirizzo non più attivo | `bounced` | `delistd bounces mark <id>`, oppure impostare a mano `email: ""` + nota datata. Non eliminare mai un vero broker per un rimbalzo: `MarkEmailUnreachable` in `internal/broker/broker.go` esiste perché il record sopravviva fino a un indirizzo funzionante successivo |
| Rifiuta in base a una vera deroga di legge (FCRA / GLBA / DPPA), vicolo cieco autentico | `rejected` | impostare `email: ""`, aggiungere una riga `notes:` datata che cita il fondamento; mantenere la riga (veda la voce `goodhire`) |

Una risposta `no_data_held` non richiede azioni, ma la controlli prima: la richiesta passa a «Nessun dato conservato» solo quando la risposta è attendibile (almeno 0,7) e non è contrassegnata per la revisione. Oggetti come «not found» o «no record» non contano da soli come rifiuti; decide il corpo del messaggio. Usi l'azione di riclassificazione (`monitor --reclassify`) su una risposta più vecchia che risulta ancora `rejected` ma che si legge come assenza di record. Le risposte condizionali e le richieste di verifica dell'identità richiedono comunque una revisione.

La riclassificazione lavora sul testo memorizzato, senza scaricare la posta. Risolve la richiesta corrente e il lavoro in sospeso superato solo quando l'ultima risposta è attendibile, e conserva le richieste e le attività più recenti, il lavoro completato o saltato, l'avanzamento manuale della pipeline, i messaggi originali e le note delle attività.

«Rimuovere la voce» o «svuotare l'email» è una scelta di giudizio: si elimina quando l'azienda non è davvero un broker e non c'è nulla a cui tornare; si svuota l'email e si aggiunge una nota quando è un broker che semplicemente non si riesce a raggiungere per email, o un vicolo cieco da ricordare.

## Modificare `data/brokers.yaml`

- **Note datate**: `notes: '<riepilogo> (YYYY-MM-DD): <dettaglio, citando la risposta quando utile>'`. Aggiunga a una nota esistente anziché sostituirne la cronologia.
- **Commit**: se possibile, la modifica di una sola voce per commit, con scope `fix(brokers):` o `chore(brokers):`. Conventional Commits; release-please li legge.
- **File generati**: `site/data/brokers.json` e `site/data/guides.json` sono prodotti da `delistd guides` e ignorati da git; Hugo costruisce le pagine delle guide a partire da essi (`site/content/brokers/_content.gotmpl`). Non li rigeneri per una modifica ai dati.
- **Soglia minima del conteggio**: dopo ogni aggiunta/rimozione, esegua `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, il sito web e la pagina di configurazione web dichiarano tutti «1.400+»: mantenga il conteggio reale a 1.400 o più, oppure corregga tutto ([auditing.md](auditing.md#the-public-count-claim)). Anche la CI di `internal/broker` fallisce sotto `MinSaneBrokerCount` (200).
