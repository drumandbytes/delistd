---
title: "Privacy"
description: "Cosa raccoglie questo sito web (conteggi aggregati delle visite, senza cookie), cosa non raccoglie lo strumento Delistd sul suo computer (nulla sul suo utilizzo ci raggiunge) e cosa conserva Drumandbytes OÜ quando richiede aiuto a pagamento per la configurazione."
---

Questa è una traduzione fornita per comodità; fa fede la versione inglese.

Sotto questo nome convivono tre cose diverse, con risposte molto diverse: lo strumento e questo sito web, che raccolgono quasi nulla, e il servizio facoltativo di configurazione a pagamento, che invece conserva alcuni dei suoi dati.

## Lo strumento

Delistd funziona sul suo computer. Il suo profilo, i broker che ha contattato e
ogni risposta ricevuta restano in un database locale su quella macchina. Le
richieste di cancellazione vanno direttamente dal suo account di posta al broker.

Nulla ci viene inviato. Non c'è alcun account, alcuna sincronizzazione, alcuna
telemetria e nessun nostro server nel percorso. Non potremmo dirle quante
persone usano Delistd, né a quali broker hanno scritto, perché non riceviamo
nulla di tutto ciò.

Deriva da come è costruito lo strumento, e può verificarlo nel codice
sorgente.

### Che cosa lascia il suo computer

Queste sono le uniche connessioni che Delistd stabilisce. Ciascuna è visibile nel codice sorgente.

| A | Che cosa riceve | Quando |
| --- | --- | --- |
| Il suo provider di posta | Le email di cancellazione che lei invia (SMTP) e un accesso per leggere le risposte (IMAP). Se attiva le copie (disattivate per impostazione predefinita), ogni email viene inviata anche al suo indirizzo | Quando invia o cerca risposte |
| I data broker | La richiesta stessa: il suo nome e i dati che ha inserito, via email dalla sua casella. I moduli di opt-out e i link di conferma si aprono sul sito del broker | Quando invia, compila un modulo o conferma un link |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Un download dell'elenco pubblico dei broker. Nessuno dei suoi dati; la richiesta indica solo `delistd-update-brokers` | Solo quando esegue `delistd update` o preme il pulsante nelle Impostazioni. Se attiva l'avviso sui nuovi elenchi (disattivato per impostazione predefinita), Delistd lo chiede anche una volta al giorno. Anche un assistente IA collegato a Delistd può fare questa richiesta. |
| Microsoft | L'accesso, per gli account Outlook.com, Hotmail e Live | All'accesso e quando il token viene rinnovato |
| Il suo assistente IA | Ciò che restituiscono gli strumenti, se esegue `delistd mcp` e approva un batch | Solo mentre `delistd mcp` è in esecuzione |

Non viene contattato nient'altro. Delistd non controlla la presenza di nuove versioni, non carica font o script da altri siti e non invia segnalazioni di crash. Il [modello di sicurezza e privacy](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) indica dove ciascuno di questi punti è applicato nel codice.

### Accesso a Outlook.com

Microsoft accetta solo OAuth per gli account Outlook.com, Hotmail e Live. Se usa quell'accesso, approva Delistd sulla pagina di Microsoft e il suo computer comunica direttamente con Microsoft. L'accesso (un refresh token) viene memorizzato sul suo computer, cifrato come una password, e usato solo per inviare le sue richieste e leggere le risposte. Drumandbytes ha registrato l'app «Delistd» presso Microsoft ma non riceve token, posta né un elenco di chi ha effettuato l'accesso. Microsoft, in quanto fornitore del suo account, tratta l'accesso secondo le proprie condizioni sulla privacy. Microsoft mostra l'app nella sua pagina di approvazione come proveniente da un editore verificato (Drumandbytes OÜ). Può revocare Delistd in qualsiasi momento nelle autorizzazioni delle app del suo account Microsoft.

## Questo sito web

Il sito è composto da pagine statiche servite da Cloudflare Pages. Cloudflare si
trova davanti ad esso e conserva due tipi di conteggi aggregati:

- Visualizzazioni di pagina (Cloudflare Web Analytics): quali pagine vengono
  visitate, all'incirca quante volte, e i referrer.
- Provenienze: quale sito o link ha inviato una visita: il nome del sito di
  provenienza (o una breve etichetta che aggiungiamo ai nostri link) e il
  percorso della pagina, senza la query string. Conservate per tre mesi.

Nessuno dei due imposta cookie, usa un identificatore tra siti o memorizza il
suo indirizzo IP. Non c'è modo per noi di isolarla al loro interno, ed è anche
per questo che non c'è alcun banner dei cookie da superare.

Per servirle questa pagina interviene un solo responsabile del trattamento:

| Chi | Cosa vede | Perché |
| --- | --- | --- |
| Cloudflare | Il suo indirizzo IP e le intestazioni della richiesta, come qualsiasi server web | Servire il sito, conteggi aggregati dei visitatori |

## Configurazione e assistenza a pagamento

Lo strumento e questo sito web non vedono mai le sue credenziali né le risposte dei suoi broker. Se chiede un preventivo a [Drumandbytes OÜ](/it/support/), o paga per l'aiuto alla configurazione, si tratta di un rapporto separato, e Drumandbytes OÜ (Estonia, dettagli più avanti) è il titolare del trattamento di ciò che esso comporta.

Cosa raccogliamo da lei: il suo nome e indirizzo email, ciò che ci comunica sulla sua configurazione (sistema operativo, Paese, provider di posta), l'orario scelto e i dati di fatturazione riportati in fattura. Deve fornirci questi dati affinché possiamo fare il preventivo e svolgere il lavoro.

| Cosa | Perché | Per quanto tempo |
| --- | --- | --- |
| Nome, indirizzo email e ciò che ci ha scritto | Per risponderle, fare un preventivo e svolgere il lavoro | Finché la richiesta o il lavoro sono aperti; se non diventa cliente, poi vengono cancellati |
| Corrispondenza con i clienti | Per assisterla e gestire eventuali reclami | Fino a tre anni dopo il lavoro, poi cancellata |
| Dati di fatturazione in fattura | Per fatturare e adempiere ai nostri obblighi contabili | Sette anni, come richiede l'Estonian Accounting Act |

Le sessioni di configurazione dal vivo non vengono registrate. Durante una sessione possiamo vedere il suo schermo, che può mostrare il suo profilo o le risposte dei broker, ma non ne conserviamo nulla. La password della sua casella la digita lei sul suo computer; noi non la riceviamo mai, non la annotiamo e non conserviamo alcun accesso alla sua macchina in seguito.

Chi altro se ne occupa: ci avvaliamo di alcuni fornitori per gestire il servizio, che agiscono secondo le nostre istruzioni:

| Chi | Cosa gestiscono | Perché |
| --- | --- | --- |
| Stripe | I suoi dati di pagamento e la fattura | Incassare il pagamento, ricevute ed eventuali imposte |
| Il nostro provider di posta | I suoi messaggi da e verso di noi | Risponderle |

Alcuni di questi fornitori possono trattare dati fuori dal SEE. In tal caso si basano su garanzie riconosciute dalla legge, come una decisione di adeguatezza o clausole contrattuali tipo. Non vendiamo i suoi dati né li usiamo per il marketing, e non prendiamo alcuna decisione automatizzata che la riguardi.

Le [condizioni per la configurazione a pagamento](/support/terms/) disciplinano il resto.

## Base giuridica

Analisi aggregate, senza cookie, su un sito pubblico: legittimo interesse,
articolo 6, paragrafo 1, lettera f), del GDPR. Sapere all'incirca quante persone
trovano il progetto è proporzionato, e non può identificare nessuno.

Configurazione e assistenza a pagamento: adottare le misure da lei richieste
prima di un contratto ed eseguirlo (articolo 6, paragrafo 1, lettera b), e
conservare le fatture perché la legge lo impone (articolo 6, paragrafo 1,
lettera c).

## I suoi diritti

Non deteniamo alcun dato personale che la riguardi tramite questo sito web;
nulla è conservato oltre ai conteggi aggregati e a ciò che i responsabili del
trattamento sopra indicati conservano nei propri log. Quindi non c'è nulla di
suo da esportare o cancellare per noi.

Se ci ha scritto o è stato nostro cliente, può chiederci quali dati conserviamo,
farli rettificare o cancellare, chiederci di limitarne l'uso, riceverli in un
formato utilizzabile o opporsi al nostro utilizzo. La cancellazione non riguarda
le fatture che siamo tenuti a conservare per legge. Dove ci basiamo sul suo
consenso, può revocarlo in qualsiasi momento. Scriva a
<privacy@drumandbytes.com> e risponderemo entro un mese.

Se usa lo strumento, i dati sono sul suo computer, sotto il suo controllo.
Elimini il database e spariscono.

## Chi è responsabile

Delistd è gestito da Drumandbytes OÜ (codice di registro 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estonia. Scriva a <privacy@drumandbytes.com> per qualsiasi cosa
riguardi questa pagina, compreso ciascuno dei diritti sopra elencati.

Può anche sollevare qualsiasi questione pubblicamente come
[issue su GitHub](https://github.com/drumandbytes/delistd/issues/new).

Se ritiene che ci siamo sbagliati, può proporre reclamo all'Ispettorato estone
per la protezione dei dati (Andmekaitse Inspektsioon, <https://www.aki.ee>) o, se
si trova altrove nell'UE o nel SEE, alla sua autorità nazionale per la protezione dei dati; veda [Autorità per la privacy](/it/authorities/).
