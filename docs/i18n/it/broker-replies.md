<!-- description: Come gestire le risposte dei data broker alle sue richieste di cancellazione: conferme, verifiche d'identità, rifiuti e cosa classifica automaticamente Delistd. -->

# Gestire le risposte dei broker

Cosa fare quando un data broker risponde a una richiesta di cancellazione. La maggior parte delle risposte non richiede modifiche al repository; quelle che le richiedono sono fatti riguardanti il broker, registrati in `data/brokers.yaml`.

## Come le risposte arrivano a lei

Le risposte arrivano nella casella da cui ha inviato. `delistd monitor` preleva via IMAP la posta dei domini dei broker, classifica ciascun messaggio (`internal/inbox/classify.go`) e scrive le righe della cronologia e della pipeline; `delistd pipeline` mostra cosa richiede ancora un intervento umano. Leggere la posta in arrivo a mano è lo stesso lavoro senza le scritture nel database.

Lo stato di ogni richiesta (inviata, confermata come ricevuta, confermata, in ritardo) si trova nella sua casella di posta e nella cronologia SQLite; non in questo repository. Solo i fatti sul *broker stesso* vanno in `data/brokers.yaml`. Veda [EU-NOTES.md](../EU-NOTES.md) per capire perché qui non c'è alcun file sullo stato delle revisioni.

**Mittenti non verificati.** L'intestazione `From` può essere falsificata, quindi una risposta che appare come riuscita o «nessun dato detenuto» è considerata attendibile solo se il server ricevente ha garantito per il mittente (`dmarc=pass`, oppure `dkim=pass` per il dominio del mittente) o se la risposta cita il `Message-ID` di un'email che Delistd ha inviato a quel broker. Altrimenti viene salvata, contrassegnata «needs review» con confidenza limitata a 0,5, e non fa avanzare la fase della pipeline; la pagina Pipeline la mostra perché la legga. La posta senza intestazione `Authentication-Results` conta come non verificata, non come falsificata. Le notifiche di rimbalzo subiscono lo stesso controllo: quella per un indirizzo di broker reale senza un risultato DMARC o DKIM valido viene segnalata come non verificata e mai cancellata automaticamente.

**Quale profilo riceve una risposta.** Quando più profili condividono una casella, una risposta viene archiviata sotto il profilo la cui email portava il `Message-ID` che cita (`In-Reply-To` o `References`). Una risposta che non ne cita nessuno va al profilo che ha scritto più di recente a quel broker.

**Limiti di connessione.** `monitor` concede a ogni casella 30 secondi per connettersi, 60 secondi per comando IMAP e 5 minuti in tutto, così un server bloccato non può bloccare una scansione.

Una volta gestita una risposta, la sposti fuori dalla posta in arrivo (il Cestino va bene: è reversibile, e nulla qui lo svuota).

## Risposta → azione

Le classificazioni corrispondono a `ResponseType` in `internal/inbox/response.go`.

| La risposta dice | Tipo | Azione |
|---|---|---|
| Cancellazione eseguita / soppressione / «non deteniamo più i suoi dati» | `success` | nessuna: archiviare la posta |
| «Nessun record / nessuna corrispondenza» da un broker autentico | `no_data_held` (nessun dato detenuto) | nessuna: resta un vero broker, una futura nuova raccolta potrebbe elencarla di nuovo |
| «Non siamo un data broker» / «solo B2B, fuori ambito» | `rejected` | rimuovere la voce da `data/brokers.yaml`, poi controllare la soglia minima del conteggio (sotto) |
| «Non elaboriamo questo per email - usi il nostro modulo web / portale» | `form_required` | impostare `email: ""`, impostare/aggiornare `opt_out_url` con il modulo indicato, aggiungere una riga `notes:` datata |
| «Deteniamo dati solo per il Paese X; smettete di inviarci richieste da altrove» | - | impostare `countries: [XX]` (codice ISO) e aggiungere una riga `notes:` datata; rimuovere invece la voce se chiedono la rimozione |
| Non agiscono senza un documento d'identità governativo | - | impostare `category: requires-id`, aggiungere una riga `notes:` datata (gli utenti escludono questa categoria in blocco) |
| Link di conferma / identità da cliccare | `confirmation_required` | cliccarlo (o eseguire `delistd confirm`): nessuna modifica ai dati. `confirm` apre solo link `https` sul dominio del broker stesso |
| Rimbalzo / indirizzo non più attivo | `bounced` | `delistd mark-bounced <id>`, oppure impostare a mano `email: ""` + nota datata. Non eliminare mai un vero broker per un rimbalzo: `MarkEmailUnreachable` in `internal/broker/broker.go` esiste perché il record sopravviva fino a un indirizzo funzionante successivo |
| Rifiuta in base a una vera deroga di legge (FCRA / GLBA / DPPA), vicolo cieco autentico | `rejected` | impostare `email: ""`, aggiungere una riga `notes:` datata che cita il fondamento; mantenere la riga (veda la voce `goodhire`) |

Una risposta `no_data_held` non richiede azioni, ma la controlli prima: la richiesta passa a «Nessun dato detenuto» solo quando la risposta è attendibile (almeno 0,7) e non è contrassegnata per la revisione. Oggetti come «not found» o «no record» non contano da soli come rifiuti; decide il corpo del messaggio. Usi l'azione di riclassificazione (`monitor --reclassify`) su una risposta più vecchia che risulta ancora `rejected` ma che si legge come assenza di record. Le risposte condizionali e le richieste di verifica dell'identità richiedono comunque una revisione.

La riclassificazione lavora sul testo memorizzato, senza scaricare la posta. Risolve la richiesta corrente e il lavoro in sospeso superato solo quando l'ultima risposta è attendibile, e conserva le richieste e le attività più recenti, il lavoro completato o saltato, l'avanzamento manuale della pipeline, i messaggi originali e le note delle attività.

«Rimuovere la voce» o «svuotare l'email» è una scelta di giudizio: si elimina quando l'azienda non è davvero un broker e non c'è nulla a cui tornare; si svuota l'email e si aggiunge una nota quando è un broker che semplicemente non si riesce a raggiungere per email, o un vicolo cieco da ricordare.

## Modificare `data/brokers.yaml`

- **Note datate**: `notes: '<riepilogo> (YYYY-MM-DD): <dettaglio, citando la risposta quando utile>'`. Aggiunga a una nota esistente anziché sostituirne la cronologia.
- **Commit**: se possibile, la modifica di una sola voce per commit, con scope `fix(brokers):` o `chore(brokers):`. Conventional Commits; release-please li legge.
- **File generati**: `site/data/brokers.json` e `site/data/guides.json` sono prodotti da `delistd guides` e ignorati da git; Hugo costruisce le pagine delle guide a partire da essi (`site/content/brokers/_content.gotmpl`). Non li rigeneri per una modifica ai dati.
- **Soglia minima del conteggio**: dopo ogni aggiunta/rimozione, esegua `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, il sito web e la pagina di configurazione web dichiarano tutti «1.300+»: mantenga il conteggio reale a 1.300 o più, oppure corregga tutto ([auditing.md](auditing.md#the-public-count-claim)). Anche la CI di `internal/broker` fallisce sotto `MinSaneBrokerCount` (200).
