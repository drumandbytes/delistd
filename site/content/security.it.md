---
title: "Modello di sicurezza e privacy"
description: "Che cosa conserva Delistd, che cosa lascia il Suo computer, come sono protette le password di posta e i controlli applicati a risposte dei broker, link e aggiornamenti dell'elenco."
---

Questa è una traduzione fornita per comodità; fa fede la versione inglese.

Delistd gira sul Suo computer. Questa pagina spiega che cosa conserva, che cosa invia e come tratta i dati di cui non può fidarsi. I controlli descritti sono nel codice.

## Che cosa lascia il Suo computer

- Le email di richiesta di cancellazione partono dal Suo account di posta verso i broker. Delistd legge le risposte con un accesso alla Sua casella.
- I moduli di opt-out e i link di conferma si aprono sul sito del broker stesso.
- GitHub riceve una richiesta dell'elenco pubblico dei broker quando Lei chiede un aggiornamento. Nessuno dei Suoi dati viene inviato.
- Gli account Outlook.com accedono direttamente con Microsoft.
- Nulla va al progetto Delistd. Non ci sono account, sincronizzazione o telemetria.

## Che cosa viene conservato

Il Suo profilo, le impostazioni e la cronologia sono file in `~/.delistd`. Il file di configurazione è leggibile solo da Lei. Le password di posta sono cifrate con una chiave legata al Suo computer e al Suo utente, quindi un file copiato non funziona altrove. Può aggiungere una passphrase: da quel momento le password non si possono decifrare senza di essa e, se la dimentica, non c'è modo di recuperarle. I Suoi segni sulla checklist di eliminazione degli account sono conservati nel database della cronologia e mai nel file di configurazione.

## L'interfaccia web

Ascolta solo su localhost e non ha un login. Rifiuta le richieste per altri nomi host e quelle avviate da altri siti web. Se la esegue in un container, pubblichi la porta solo su `127.0.0.1`.

## Le risposte non sono attendibili

- Una risposta che dice «fatto» o «non abbiamo dati su di Lei» cambia lo stato di una richiesta solo se il server di posta ricevente ha garantito per il mittente (un esito DMARC o DKIM positivo) o se la risposta cita il messaggio da Lei inviato. Altrimenti viene conservata perché Lei la legga e segnalata per la revisione.
- Una notifica di mancato recapito senza tale prova non viene mai usata per rimuovere automaticamente l'indirizzo di un broker.
- Con più profili sulla stessa casella, una risposta viene archiviata sotto il profilo il cui messaggio cita.
- I link di conferma si aprono solo se usano `https`, puntano al dominio del broker mittente e vi restano a ogni reindirizzamento. I moduli vengono compilati solo sulle pagine `https` del broker stesso.

## L'elenco dei broker

L'elenco decide dove vengono spediti i Suoi dati. Un aggiornamento viene convalidato prima di sostituire qualsiasi cosa e Delistd rifiuta un aggiornamento in cui più del 20% dei broker esistenti ha cambiato indirizzo email, link di opt-out o sito web (o è stato aggiunto o rimosso), a meno che Lei non passi `--force`. Dopo un aggiornamento di Delistd, l'elenco incluso nella nuova versione prevale su un download più vecchio finché non aggiorna di nuovo.

## Limiti di invio

Il limite giornaliero (450 per impostazione predefinita) è conteggiato per l'intera casella: i profili che inviano dallo stesso account lo condividono, così come le email di eliminazione degli account. Delistd si ferma dopo tre errori di autenticazione consecutivi.

Tutti i dettagli sono nella [documentazione sulla sicurezza](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Per segnalare un problema, apra una [issue su GitHub](https://github.com/drumandbytes/delistd/issues) o scriva a {{< param supportEmail >}}.

## Segnalare una vulnerabilità

Non apra una issue pubblica per una vulnerabilità di sicurezza. Usi la [segnalazione privata delle vulnerabilità](https://github.com/drumandbytes/delistd/security/advisories/new) di GitHub o scriva a contact@drumandbytes.com. Riceve una conferma di ricezione entro 5 giorni lavorativi e una prima valutazione entro 10. Le correzioni sono citate nelle note di rilascio. La politica completa è nella [politica di sicurezza di Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Non includa mai una password o un token.
