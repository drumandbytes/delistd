---
title: "Roadmap"
description: "Su cosa lavora Delistd in seguito, cosa sta valutando e cosa è già uscito. Temi senza date."
---

Questo è un elenco di intenzioni senza date, e nulla è una promessa. Copre ciò che il progetto intende fare, e non fare, nel corso del prossimo anno circa. Ciò che è già uscito si trova nel [registro delle modifiche](/changelog/). Idee e voti sono benvenuti nelle [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Prossimo passo: versione 4.0

Una versione maggiore, perché i due punti qui sotto entrano nel [contratto di stabilità](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**L'elenco dei broker come rilascio di dati.** Oggi l'elenco è un file YAML scaricato dal ramo principale. Il piano:

- L'elenco dei broker, la checklist per eliminare gli account e l'elenco delle autorità per la protezione dei dati vengono pubblicati come rilasci datati, numerati e firmati. Lo YAML resta la fonte che i collaboratori modificano; la CI lo compila in un pacchetto compatto.
- Aggiornare diventa «scaricare il nuovo rilascio», con una nota su cosa è cambiato, senza bisogno di una nuova versione dell'app.
- Un avviso facoltativo quando esce un nuovo elenco. È disattivato per impostazione predefinita e chiede una sola volta. Attivarlo significa che l'app scarica un piccolo file al massimo una volta al giorno, e la [pagina sulla privacy](/it/privacy/) lo dirà. Senza, non viene contattato nulla finché non preme il pulsante di aggiornamento.

**Il server MCP esce dalla fase sperimentale.** `delistd mcp` diventa stabile quando è bloccato da un test e ha retto per una versione: un test di superficie e un test di portabilità degli schemi fissano i nomi degli strumenti, gli argomenti e gli schemi, e un job di CI lo verifica con un secondo client. Fino ad allora resta fuori dal contratto.

## Non previsto

- **Una versione ospitata.** Non ci sono account, sincronizzazione o telemetria, e il progetto non riceve mai i suoi dati. Un servizio che conservasse i suoi dati lo contraddirebbe, quindi Delistd resta qualcosa che esegue lei.
- **Qualsiasi cosa che contatti il progetto di propria iniziativa.** L'unico controllo in uscita facoltativo nella roadmap è l'avviso sull'elenco dei broker qui sopra, ed è disattivato per impostazione predefinita.

## In valutazione

- **Un design system.** Un insieme documentato di componenti e token, una pagina di guida di stile che li mostra in ogni stato e un controllo di accessibilità nella CI. L'interfaccia ha già i pezzi; questo li metterebbe per iscritto e li terrebbe coerenti.
- **Preferenze dell'interfaccia.** Più scelte su come l'interfaccia appare e si comporta. Quali è ancora aperto; ce lo dica nelle Discussions.
- **Mac App Store, iPhone e iPad.** In esplorazione. Un'app Mac in sandbox attorno all'interfaccia web potrebbe limitare l'automazione del browser e le esecuzioni pianificate. iPhone e iPad sono più difficili: iOS non lascia che un'app giri in background come Delistd controlla la sua casella, quindi sarebbe un'app diversa, non un porting. Per ora è ricerca. Prima vengono i download firmati e notarizzati fuori dallo Store; lo Store in sé resta ricerca.

## Uscito di recente

- Lettere per il Regno Unito e Hong Kong, così ciascuno dei 19 paesi con una legge locale sulla protezione dei dati riceve una lettera per la propria legge (3.7).
- Una lettera di sollecito quando un broker non ha risposto entro il termine, compresa una versione turca per la KVKK, e un'opzione per inviare solo nome, e-mail e paese.
- Le risposte da un altro dominio, o da un sottodominio del broker stesso, vengono abbinate alla richiesta giusta. Le risposte che non corrispondono a nulla sono elencate, così può archiviarne una sotto un broker a mano, nell'app e tramite MCP.
- Più broker britannici, altre tre autorità (Indonesia, Taiwan, Hong Kong) e avvisi sui reclami, come le regole di presentazione turche e giapponesi, nella sua lingua.
- Un controllo del layout nella CI che carica il sito e l'app in tutte le 35 lingue e fallisce se un testo è tagliato o trabocca.
- Le risposte che chiedono un ID pubblicitario mobile vengono segnalate e può rispondere senza inviarlo a nessun altro (3.5).
- La checklist per eliminare gli account, con un link alla pagina di eliminazione di ogni servizio.
- Una [demo interattiva](/try/it/) con dati fittizi, in 35 lingue.
