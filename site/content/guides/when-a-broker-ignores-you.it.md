---
title: "Quando un broker la ignora"
description: "Quando un data broker ignora la sua richiesta: termini, prove da conservare e come proporre reclamo a un’autorità di controllo, con cosa aspettarsi."
---

La maggior parte dei broker si adegua appena riceve una richiesta: bastano la richiesta stessa e la responsabilità che ne deriva. Alcuni no, e questo è il percorso di escalation.

## 1. Conosca il termine

- GDPR (UE/SEE): un mese dal giorno in cui il titolare ha ricevuto la richiesta.
  Prorogabile di altri due mesi al massimo, solo se glielo hanno comunicato, con
  i motivi, entro il primo mese.
- GDPR del Regno Unito: lo stesso, un mese, prorogabile di due.
- CCPA (California): 45 giorni, prorogabili una sola volta fino a un totale di
  90 previa comunicazione.
- Altre leggi statali USA: in genere 45 giorni (alcune 30), spesso con una
  proroga.

Un messaggio automatico del tipo «abbiamo ricevuto la sua email» non è una risposta. Il termine è
scaduto quando il periodo trascorre senza una risposta di merito, senza
conferma di cancellazione e senza un rifiuto motivato.

## 2. Conservi le prove

Esegua `delistd export`. Produce un unico documento per ogni broker: cosa è
stato inviato e quando, una copia della richiesta, ogni risposta con la sua
data, la fase attuale della pipeline e un elenco esplicito dei titolari che sono
**oltre il termine senza una risposta di merito**. Il termine decorre dal primo invio successivo all'ultima risposta di merito del broker; i reinvii automatici non lo fanno ripartire. `--format html` si stampa
bene in PDF, da allegare a un reclamo.

Un reclamo è più solido se può mostrare:

- la richiesta originale (data, destinatario, testo completo);
- la prova che è stata recapitata (nessun rimbalzo, o una risposta che la
  cita);
- eventuali conferme di ricezione o risposte parziali, con le date;
- la data in cui il termine è scaduto;
- in caso di rifiuto: il motivo dichiarato, in modo da poter spiegare perché non
  regge.

`delistd export` raccoglie tutto questo, tranne la ricevuta di recapito grezza
del suo provider di posta; conservi anche quella.

## 3. Scelga l'autorità di controllo giusta

Ai sensi dell'articolo 77 del GDPR può proporre reclamo all'autorità per la
protezione dei dati del Paese UE/SEE in cui risiede, in cui lavora o in cui si è
verificata la violazione, a sua scelta. La [pagina delle autorità](/it/authorities/)
le elenca tutte; `delistd export` indica anche quella del suo Paese.

- Broker transfrontalieri: propone comunque il reclamo alla sua autorità
  *locale*. Per un'azienda che opera in più Paesi UE, quell'autorità si
  coordina con l'autorità «capofila» del broker secondo il meccanismo dello
  sportello unico; non deve scoprire quale sia né proporre reclamo all'estero.
- Germania: per un reclamo contro un'azienda privata, ci si rivolge
  all'autorità di controllo del proprio Land, non al BfDI federale. Il sito del
  BfDI rimanda all'elenco delle 16 autorità dei Länder.
- Regno Unito: proponga reclamo all'ICO su
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Proponga il reclamo

Ogni autorità accetta reclami gratuitamente, per lo più tramite un modulo
online. Includa:

- i suoi dati identificativi e di contatto;
- il nome e (se noto) l'indirizzo del broker;
- cosa ha chiesto e quando, e che si è basato sull'articolo 17;
- cosa hanno fatto o non hanno fatto, con le date;
- il PDF di `delistd export` e i suoi registri di posta come allegati;
- cosa chiede: un ordine di cancellare i suoi dati e di confermarlo.

Non serve un avvocato, e non serve aver subìto un danno specifico.

## 5. Cosa aspettarsi

- L'autorità deve informarla sullo stato del reclamo entro tre mesi, e può
  impugnarne l'operato davanti a un giudice (articolo 78) se tace o archivia il
  caso senza una buona ragione.
- Gli esiti vanno da una lettera al broker (spesso già sufficiente), a un ordine
  vincolante di cancellazione, fino a una sanzione.
- La maggior parte delle autorità è lenta; i casi possono durare da uno a
  diversi anni. Ma un reclamo aperto è di per sé una pressione sull'azienda, e
  molti broker risolvono la singola richiesta non appena l'autorità li contatta.

## 6. Risarcimento

L'articolo 82 del GDPR riconosce il diritto al risarcimento per i danni
materiali *o* immateriali (compreso il disagio) causati da una violazione. Le
domande si presentano ai tribunali civili ordinari del suo Paese, spesso con un
procedimento semplificato per le controversie di modesto valore. Gli importi
riconosciuti per una singola richiesta di cancellazione ignorata sono modesti,
ma la possibilità esiste.

## 7. noyb e strumenti collettivi

[noyb.eu](https://noyb.eu) pubblica modelli di reclamo pronti all'uso e a volte
porta avanti direttamente cause strategiche. Alcuni Paesi consentono inoltre ad
associazioni di consumatori o per la privacy di promuovere azioni
rappresentative ai sensi dell'articolo 80.

## 8. Stati Uniti

- California: segnali un'azienda che non risponde alla California Privacy
  Protection Agency (CPPA) o al procuratore generale dello Stato.
- Altri Stati: i reclami vanno all'ufficio del procuratore generale dello Stato;
  in genere non esiste un diritto di azione privata per la mancata
  cancellazione.
- California DELETE Act: i residenti possono inviare un'unica richiesta di
  cancellazione a tutti i data broker registrati tramite la piattaforma DROP
  dello Stato ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). I broker
  devono elaborare le richieste dal 1° agosto 2026 e hanno 45 giorni per
  cancellare dopo aver trovato la corrispondenza. La usi per prima, poi solleciti i
  singoli broker che la ignorano.

---

*Nulla di tutto questo è consulenza legale. È responsabile di ciò che presenta a
qualsiasi autorità.*
