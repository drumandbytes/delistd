<!-- description: Invii e tracci le richieste di cancellazione per più persone da una sola installazione di Delistd, con una cronologia completamente separata per ogni profilo. -->

# Profili multipli

Una sola installazione può inviare e tracciare richieste di cancellazione per più di un'identità (un coniuge, un familiare) dalla stessa configurazione, dallo stesso elenco di broker e dalla stessa casella di posta, mantenendo separati cronologia, stato della pipeline e lavori di invio di ciascun profilo. La maggior parte delle installazioni ha bisogno solo del profilo creato da `delistd init`; tutto ciò che segue conta quando si esegue `delistd profile add`.

Un'installazione con un solo profilo non richiede alcuna modifica. `config.Load` sposta un blocco `profile:` di primo livello precedente (anteriore alla 0.11) in `profiles:` come `id: default` e conserva l'originale come `config.yaml.1x.bak`. Nella cronologia è stata aggiunta una colonna `profile_id TEXT NOT NULL DEFAULT 'default'` a `removal_requests`, `broker_responses` e `pending_tasks`, che riempie tutte le righe vecchie; `TestMigrationBackfillsExistingRowsToDefaultProfile` lo verifica.

## Configurazione

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` è l'elenco risolto (un `default` vuoto prima della configurazione); `PrimaryProfile()` è la voce `default`, altrimenti la prima, ed è ciò che modifica `init`.
- `GetProfile(id)` ne risolve uno: un `id` vuoto con un solo profilo è quel profilo, un `id` vuoto con più profili è un errore che elenca gli ID (è per questo che `--profile` è «obbligatorio se ambiguo»), e un `id` non vuoto corrisponde senza distinguere maiuscole e minuscole, oppure dà errore.
- `Validate()` controlla ogni profilo (ID univoci senza distinguere maiuscole e minuscole, nome ed email obbligatori).

Il codice si trova in `internal/config/profiles.go` e `mail.go`.

### Account email per profilo

Per impostazione predefinita ogni profilo condivide i blocchi `email:` (SMTP) e `inbox:` (IMAP) di primo livello. Un profilo può invece impostare un proprio blocco `mail:`, in modo che le richieste di ciascuna persona non si accumulino su un solo indirizzo, il che abbassa i limiti di invio per broker e rende più facile attribuire le risposte ([#75](https://github.com/drumandbytes/delistd/issues/75)):

```yaml
profiles:
  - id: spouse
    first_name: ...
    mail:
      email:               # replaces the shared email: block for this profile's sends
        from: spouse@example.org
        smtp: { host: smtp.fastmail.com, port: 465, username: spouse@example.org, password: app-password }
      inbox:               # replaces the shared inbox: block for this profile's replies
        enabled: true
        provider: fastmail # a preset id fills server and port, or set them directly
        email: spouse@example.org
        password: app-password
```

Entrambi i campi sono facoltativi: un profilo può inviare dal proprio account e continuare a condividere la casella di posta predefinita, o viceversa. I provider solo per l'invio (Amazon SES) ricevono solo `email`, quindi le loro risposte ricadono sulla casella condivisa.

`EmailForProfile(p)` e `InboxForProfile(p)` restituiscono l'account effettivo (la sostituzione, altrimenti il blocco condiviso); ogni percorso di invio passa da `EmailForProfile`. `ConfiguredInboxes()` elenca ogni casella abilitata distinta tra i profili, senza duplicati per indirizzo: `delistd monitor` le scansiona tutte (in parallelo solo con `--watch`; ogni casella ha un timeout di scansione di 5 minuti), mentre la scansione, la ri-scansione e la riclassificazione dell'interfaccia web riguardano solo la casella del profilo attivo, quindi esegua `monitor` per tutte. `delistd profile add|edit` e i moduli profilo dell'interfaccia web (`partials/mail-account.html`, `mailform.go`) impostano la sostituzione con gli stessi preset della configurazione iniziale.

## Separazione della cronologia

Quasi ogni metodo di `history.Store` accetta un `profileID` e filtra in base a esso. Uno è deliberatamente globale, `GetAllBrokerResponses`, perché agisce sull'unica casella condivisa.

**Casella condivisa.** Una casella di posta condivisa da più profili contiene insieme tutte le loro risposte, quindi una risposta viene attribuita al profilo che ha effettivamente scritto a quel broker, non a quello attivo nella sessione che esegue la scansione. `Store.ResolveProfileForReply(brokerID, refs)` cerca prima la riga `removal_requests` il cui `Message-ID` è citato dalla risposta (`In-Reply-To`, poi `References`, senza distinzione tra maiuscole e minuscole, ignorando le parentesi angolari). Solo se nessuna corrisponde, ripiega su `ResolveProfileForBroker`, la richiesta più recente a quel broker tra tutti i profili (poi `default`). `inbox.RecordReply` lo chiama per ogni email prima di memorizzare la risposta classificata. Due profili che hanno scritto allo stesso broker ricevono quindi ciascuno la propria risposta quando questa cita il loro messaggio.

**Limite giornaliero condiviso.** Il limite di invio del provider appartiene all'account, quindi `options.daily_send_limit` viene conteggiato per casella: `Config.MailboxProfileIDs` elenca ogni profilo che invia tramite lo stesso host SMTP e lo stesso nome utente (senza distinzione tra maiuscole e minuscole), e `send` conta le ultime 24 ore di invii di tutti. Un profilo con un proprio account `mail.email` conta solo sé stesso. Le email di cancellazione dell'account rientrano nello stesso totale. I profili che condividono un account condividono quindi un solo limite, non uno ciascuno.

## CLI

Il flag globale `--profile <id>` passa da `resolveProfile(cfg)` e si applica a `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` e `mark-sent`. `profile list|add|edit|remove` gestiscono le voci. Rieseguire `init` su una configurazione esistente mantiene i profili aggiunti con `profile add` e mantiene allineata una voce `default` con i campi appena reinseriti.

## Interfaccia web

- Il profilo attivo è un semplice cookie, `delistd_profile`, non il `SessionStore`, che esiste solo per la procedura guidata di configurazione. `Server.activeProfile(r)` lo convalida rispetto ai profili configurati e ripiega sul primo.
- `POST /api/profile` (`handleAPISwitchProfile`) convalida `profile_id`, imposta il cookie e reindirizza a un valore `redirect` della stessa origine.
- I dati del template di ogni pagina contengono `Profiles`, `ActiveProfile` e `CurrentPath`, così la barra di navigazione può mostrare il selettore (un `<select>` che si invia automaticamente, mostrato solo con più di un profilo) senza che ogni handler debba collegarlo.
- I lavori di invio hanno un `ProfileID`, e `JobManager.GetActive(profileID)` e `CreateIfNoActive(total, profileID)` sono limitati al profilo, così due profili possono inviare contemporaneamente senza un conflitto «lavoro già attivo».

## Aggiungere un percorso dati per profilo

Un nuovo metodo di `history.Store` o un nuovo percorso web o CLI che tocca dati specifici dell'utente accetta un `profileID` e filtra in base a esso, come quelli esistenti. Se i dati provengono dalla casella condivisa, risolva il proprietario con `ResolveProfileForBroker` anziché usare il profilo attivo.
