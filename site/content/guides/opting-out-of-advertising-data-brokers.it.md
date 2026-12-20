---
title: "Opt-out dai data broker pubblicitari"
description: "La lunga coda di broker di adtech e di arricchimento dati che comprano e vendono gli ID dei suoi dispositivi e i suoi recapiti, e perché una sola email ben scritta basta per la maggior parte."
---

La maggior parte delle aziende nell'[elenco dei broker](/it/brokers/) non sono siti
di ricerca di persone; sono **broker pubblicitari e di arricchimento dati**:
acquistano, arricchiscono e rivendono profili di marketing (interessi,
intenzione di acquisto, posizione approssimativa, caratteristiche del nucleo
familiare) a inserzionisti e ad altre aziende di dati.

Raramente hanno una pagina «rimuovimi» curata. Ma valgono le stesse leggi, e la
stessa email funziona per quasi tutti.

## L'approccio

Invii a ciascuno una richiesta di cancellazione ai sensi del GDPR (UE/SEE) o una
richiesta di eliminazione ai sensi del CCPA (California). Delistd lo fa in
blocco: è lo scopo di `delistd send`, oppure può inviarle a mano con
`delistd draft` / `delistd send --manual`.

Per un broker di cui Delistd non ha un indirizzo email funzionante, controlli
sul sito dell'azienda una pagina sulla privacy o sulle «scelte sulla privacy»;
le aziende di adtech soggette alle leggi dei singoli Stati USA ne hanno sempre
più spesso una.

## Cosa aspettarsi

- Molti non risponderanno affatto, ma sono comunque tenuti ad agire.
- Alcuni diranno di «non riconoscerla», perché si basano su cookie o ID dei
  dispositivi, non sul suo nome. Se non porta con sé i loro identificatori di
  tracciamento (ad esempio perché blocca i cookie di terze parti), può darsi
  che non ci sia davvero nulla collegato al suo nome, ma la richiesta li
  costringe comunque a verificare.
- Alcuni le chiederanno di usare un modulo specifico. Lo segua.

## ID dei dispositivi / ID pubblicitari

Per i broker contrassegnati **device-id-only**, l'azione utile non è un'email: è
reimpostare l'identificatore pubblicitario sul suo telefono (iOS: Impostazioni →
Privacy e sicurezza → Tracciamento / Pubblicità Apple; Android: Impostazioni → Privacy →
Annunci) e rifiutare la personalizzazione degli annunci. Quelle pagine hanno i
dettagli.
