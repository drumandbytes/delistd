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

I suoi dati restano sul suo computer. Le richieste partono dal suo account di posta e arrivano ai broker, che è lo scopo dello strumento. Nulla arriva al progetto Delistd: nessun account, nessuna sincronizzazione, nessuna telemetria. La [pagina sulla privacy](/it/privacy/) contiene i dettagli.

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

Non tutti, e nessuno può prometterlo. Alcuni agiscono in fretta, altri chiedono un modulo o un documento d'identità, altri non rispondono mai. Delistd registra cosa ha risposto ciascuno e invia di nuovo la richiesta a intervalli regolari, perché i broker reinseriscono le persone. Se un broker ignora la scadenza, il rapporto di esportazione è la sua prova per un reclamo all'autorità per la protezione dei dati. Veda [quando un broker la ignora](/it/guides/when-a-broker-ignores-you/).

### Quanto tempo ci vuole?

Ai sensi del GDPR un broker deve rispondere entro un mese, termine prorogabile nei casi complessi. La legge californiana concede 45 giorni. Le risposte arrivano nell'arco di settimane, quindi il primo invio è l'inizio, non la fine.

### Delistd trova dove si trovano i miei dati?

No. Invia richieste ai broker del suo elenco. Non cerca i suoi dati sul web e non può verificare che un broker abbia davvero cancellato qualcosa: può solo registrare ciò che ha dichiarato.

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

No, ed è una scelta deliberata. Una copia in hosting significherebbe custodire le credenziali della sua casella e i suoi dati personali. Farlo sul suo computer lascia entrambi a lei.

Manca qualcosa in questa pagina, o vuole dirci in poche parole come le è andata con Delistd? Usi il [modulo di feedback su GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), oppure scriva a [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) se non usa GitHub. Se Delistd le è stato utile, una stella su [GitHub](https://github.com/drumandbytes/delistd) o una condivisione aiuta a farlo conoscere a più persone.
