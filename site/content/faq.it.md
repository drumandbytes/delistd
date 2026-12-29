---
title: "Domande e risposte"
description: "Risposte chiare su Delistd: cosa fa, cosa serve da parte sua, dove vanno i suoi dati, cosa aspettarsi dai broker e cosa preparare per una sessione di configurazione a pagamento."
---

## Le basi

### Cosa fa Delistd?

Invia richieste di cancellazione dei dati ai data broker del suo elenco, dal suo account di posta, con una formulazione adatta al luogo in cui vive (articolo 17 del GDPR per UE, Regno Unito e SEE; CCPA per la California). Legge le risposte, le smista e le indica quali richiedono un suo intervento. Conserva una traccia di cosa è stato inviato e quando.

### È davvero gratuito?

Sì. Lo strumento, l'elenco dei broker e la documentazione sono rilasciati con licenza MIT. Esiste un [aiuto a pagamento per la configurazione](/it/support/) per chi preferisce non fare da solo, e nessuna funzione dello strumento è riservata ai clienti.

### Dove vanno i miei dati?

I suoi dati restano sul suo computer finché non li invia a un broker. Le richieste partono dal suo account di posta e arrivano ai broker. Nulla arriva al progetto Delistd: nessun account, nessuna sincronizzazione, nessuna telemetria. La [pagina sulla privacy](/it/privacy/) contiene i dettagli.

### Servono competenze tecniche?

No. La [guida passo passo](/docs/) è scritta per chi non ha mai usato una riga di comando e richiede circa 15 minuti. Se preferisce avere qualcuno al suo fianco, veda la [configurazione a pagamento](/it/support/).

## Cosa serve

### Di cosa ho bisogno?

Di un computer con macOS, Windows o Linux (non è un'app per smartphone), di un indirizzo email da cui inviare e del suo nome e, se possibile, del suo indirizzo postale, perché i broker li usano per associare le richieste ai loro archivi.

### Perché una password per app e non la mia password normale?

Una password per app è una password separata, di 16 caratteri, che il suo provider crea per una sola app. Può soltanto inviare e leggere la posta e può essere eliminata in qualsiasi momento. La sua vera password non viene mai consegnata a Delistd. Gmail, iCloud e Fastmail funzionano così; Outlook.com, Hotmail e Live usano un accesso Microsoft; Proton Mail richiede l'app Bridge.

### Devo usare il mio indirizzo email principale?

Può farlo, ma un indirizzo dedicato alle richieste di cancellazione tiene le risposte e il nuovo spam lontani dalla sua casella principale. Ne consigliamo uno, e lo creiamo insieme a lei in una sessione di configurazione, se lo desidera.

### Non voglio dare a nessuno strumento l'accesso alla mia posta.

Allora usi l'opzione «inviare da sé». Delistd prepara ogni email e lei la invia dalla sua app di posta, poi la segna come inviata. È più lento, ed è per questo che molti ne inviano a mano alcune e lasciano che Delistd invii le altre.

## Cosa aspettarsi

### I broker cancelleranno tutto?

Non tutti, e nessuno può prometterlo. Alcuni agiscono in fretta, altri chiedono un modulo o un documento d'identità, altri non rispondono mai. Delistd registra cosa ha risposto ciascuno e invia di nuovo la richiesta a intervalli regolari, perché i broker reinseriscono le persone. Se un broker ignora il termine, il rapporto di esportazione è la sua prova per un reclamo all'autorità per la protezione dei dati. Veda [quando un broker la ignora](/it/guides/when-a-broker-ignores-you/).

### Quanto tempo ci vuole?

Ai sensi del GDPR un broker deve rispondere entro un mese, termine prorogabile nei casi complessi. La legge californiana concede 45 giorni. Le risposte arrivano nell'arco di settimane, quindi metta in conto di dover inviare di nuovo.

### Delistd trova dove si trovano i miei dati?

No. Invia richieste ai broker del suo elenco che corrispondono al suo Paese e alle sue impostazioni. Non cerca i suoi dati sul web e non sa quali broker li detengono, quindi molti risponderanno di non avere nulla, e ognuno di loro avrà visto i dati della sua lettera. Prima del suo primo invio mostra quante sono queste aziende e le permette di ridurle. Non può verificare che un broker abbia davvero cancellato qualcosa, può solo registrare la risposta.

## L'elenco e le lettere

### Quanti broker ci sono nell'elenco?

Più di 1.400. Con l'intero elenco selezionato, Delistd scrive a più di 800 di loro e fornisce i link ai moduli di opt-out di oltre 200 altri, che compila lei. La maggior parte dei restanti tratta solo altri Paesi, oppure conosce le persone solo tramite cookie o ID del dispositivo, quindi una richiesta con il nome non trova nulla. Un elenco più piccolo, controllato a mano, di oltre 300 broker è disponibile con `send --list verified`. L'[elenco dei broker](/it/brokers/) li mostra tutti.

### Quale lettera viene inviata?

Quella del suo Paese: la lettera GDPR per UE, SEE e Regno Unito, altrimenti il modello che ha scelto. California e Colorado hanno la propria (CCPA e Colorado Privacy Act), e ciascuno dei 20 Paesi con una legge locale sulla protezione dei dati, dal Brasile, dal Messico e dall'Argentina fino a Giappone, Turchia, Arabia Saudita e Singapore, riceve una lettera basata sulla propria legge. Veda [lettere e autorità](/templates/).

### Quali lingue sono supportate?

L'interfaccia è disponibile in 35 lingue. Le lettere GDPR partono nella lingua del broker quando esiste una traduzione (24 lingue, inglese compreso), e le lettere di reclamo sono redatte in 24 lingue. Veda [lingue](/languages/).

### A chi propongo reclamo se un broker mi ignora?

Alla sua autorità per la protezione dei dati. Delistd ne elenca 61 in tutto il mondo, e `delistd export` e `delistd complaint` usano quella del suo Paese. Veda [quando un broker la ignora](/it/guides/when-a-broker-ignores-you/).

### Posso fidarmi di una risposta che dice che i miei dati sono stati cancellati?

Solo nella misura in cui il mittente può essere verificato. Una risposta che dichiara l'avvenuta cancellazione o «nessun dato conservato» modifica lo stato della richiesta solo se il server di posta ricevente ha garantito per il mittente o se la risposta cita il suo messaggio. Altrimenti Delistd la conserva, la segnala perché lei la legga e lascia lo stato invariato. Inoltre non può confermare che un broker abbia davvero cancellato qualcosa.

### C'è un limite al numero di email inviate?

Sì. 450 per ogni periodo mobile di 24 ore per impostazione predefinita, contate per l'intera casella: due profili che inviano dallo stesso account condividono il limite. I broker ancora nel periodo di attesa vengono saltati (31 giorni se non hanno risposto, 180 se hanno confermato la cancellazione o non detengono dati), e rieseguendo `delistd send` si riprende da dove ci si era fermati.

### Perché un aggiornamento dell'elenco è stato rifiutato?

Un aggiornamento dell'elenco dei broker in cui più del 20% delle voci ha cambiato indirizzo email, link di opt-out o sito web, oppure è stato aggiunto o rimosso, viene rifiutato, perché è l'elenco a decidere dove vengono spediti i suoi dati personali. Se se lo aspetta (vale anche per un aggiornamento legittimo di grandi dimensioni), esegua `delistd update --force`; il pulsante dell'interfaccia web non forza mai l'aggiornamento.

## Account che elimina lei

### Delistd elimina il mio account Facebook, Amazon o Spotify?

No. Questi servizi non accettano email di rimozione. La [checklist degli account](/accounts/) comprende 1.589 servizi, con la pagina in cui si elimina l'account o si chiede la cancellazione dei propri dati, per categoria e per Paese. Ogni link lo apre lei.

### Può scrivere a un servizio al posto mio?

Per dieci servizi la cui pagina indica di inviare la richiesta via email, sì, ma solo se lo attiva (Impostazioni, Checklist degli account), solo per gli account che ha segnato come suoi e solo dopo che ha letto e inviato la bozza. L'indirizzo è quello fissato nella checklist, un servizio riceve al massimo un'email ogni 25 giorni e l'automazione non le invia mai. Le risposte vengono associate all'account e mostrate lì.

### Che cosa succede a quelle risposte nella mia casella?

Lo decide lei: archiviarle nella cartella Delistd (impostazione predefinita), segnarle come lette, etichettarle in Gmail lasciandole nella posta in arrivo, oppure lasciarle dove sono.

## Sicurezza

### È sicuro lasciare in esecuzione l'interfaccia web?

Ascolta solo su localhost e non ha un login, quindi la lasci così. Le password di posta sono cifrate con una chiave legata al suo computer e possono essere protette da una passphrase. La [pagina sulla sicurezza](/it/security/) spiega che cosa viene conservato e a che cosa serve ciascun controllo.

## Sessioni di configurazione a pagamento

### Cosa devo avere pronto per una sessione?

- Un computer su cui può installare software (macOS, Linux o Windows).
- Un account email che è disposto a dedicare alle richieste di cancellazione, oppure ne creiamo uno insieme.
- Il suo telefono, se il provider di posta invia un codice all'accesso.
- Il suo nome e l'indirizzo postale che vuole far usare ai broker.

Non servono documenti d'identità né competenze tecniche.

### Cosa vedete e cosa conservate?

Durante la sessione possiamo vedere il suo schermo. Nulla viene registrato. La password della sua casella la digita lei stesso sul suo computer, noi non la riceviamo mai e dopo non conserviamo alcun accesso.

### Come prenoto, pago e modifico una prenotazione?

Riceve un preventivo con il prezzo finale, poi concordiamo una data via email e paga con carta. Le date vengono proposte con almeno 24 ore di anticipo. Qualsiasi cosa prima è possibile solo previo accordo, con un supplemento di 10 €. Può spostare una sessione gratuitamente con 24 ore di preavviso. Il testo completo è nelle [condizioni](/support/terms/).

### Offrite una versione in hosting?

No. Una copia in hosting significherebbe custodire le credenziali della sua casella e i suoi dati personali, quindi Delistd funziona sul suo computer.

Manca qualcosa in questa pagina, o vuole dirci in poche parole come le è andata con Delistd? Usi il [modulo di feedback su GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), oppure scriva a [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) se non usa GitHub.
