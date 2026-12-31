<!-- description: Cosa promette il versionamento semantico di Delistd: la configurazione, la CLI, i dati e i formati che non cambieranno all'interno di una versione maggiore. -->

# Stabilità e versionamento

Delistd segue il [versionamento semantico](https://semver.org/). Una modifica che potrebbe compromettere una configurazione funzionante richiede una nuova versione maggiore; le nuove funzionalità arrivano nelle versioni minori, mentre correzioni e aggiornamenti dell'elenco dei broker arrivano nelle versioni patch.

Questa pagina definisce cosa si intende per «configurazione funzionante».

## Stabile: non cambia all'interno di una versione maggiore

- **`config.yaml`**: ogni chiave dello schema in [configuration.md](configuration.md#every-key) e [commands.md](commands.md#configurazione), incluse `social.*`, `inbox.account_replies` e `options.no_local_law`. Una configurazione che funziona con la 3.0 continua a essere caricata e a comportarsi allo stesso modo in ogni 3.x. Le nuove chiavi sono facoltative e hanno come valore predefinito il comportamento precedente; `inbox.auth_server_id` è una di queste chiavi additive. I formati più vecchi vengono ancora caricati e riscritti nella forma attuale al salvataggio successivo:
  - i formati 1.x vengono migrati al primo caricamento (l'originale viene conservato come `config.yaml.1x.bak`): il blocco `profile:` di primo livello precedente alla 0.11 diventa `profiles: [{id: default}]`, e un `country` in testo libero diventa un codice ISO
  - `email.provider` non viene più letto; sparisce al salvataggio successivo
  - `smtp.use_tls` può essere impostato esplicitamente
  - le chiavi rimosse, come `pipeline.auto_confirm`, vengono ignorate
- **Comandi e flag della CLI** mostrati da `delistd --help` e `delistd <command> --help`:
  - Nomi, argomenti e significato restano invariati.
  - Codici di uscita: 0 significa successo e un valore diverso da zero significa errore. Due flag li usano intenzionalmente: `delistd update --check` esce con 1 quando è disponibile un aggiornamento, e `audit-brokers --fail-on-dead` esce con un valore diverso da zero quando un broker non è più attivo. `fill` e `confirm` escono con un valore diverso da zero quando ogni elemento di un'esecuzione è fallito, e `delistd update` esce con un valore diverso da zero quando rifiuta un elenco in cui più del 20% delle voci ha cambiato email, `opt_out_url`, dominio del sito web o id (`--force` lo applica).
  - Un flag ritirato continua a funzionare, con un avviso di deprecazione, fino alla successiva versione maggiore. (`monitor --once` è stato ritirato nella 1.x e rimosso nella 2.0; `auto --once` è un flag diverso, attuale.)
- **`history.db`**: gli aggiornamenti eseguono la migrazione automaticamente al primo avvio, senza interventi manuali. Le colonne vengono solo aggiunte; `broker_responses.reviewed`, `broker_responses.unverified` e `removal_requests.minimal` (0 per le righe precedenti alla sua introduzione) sono aggiunte di questo tipo. Il downgrade a una versione precedente dopo un aggiornamento non è supportato.
- **Formato di `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` e i facoltativi `countries`, `language` e `search_url`): `delistd update` su qualsiasi release 3.x scarica da `main` l'elenco corrente, quindi il formato può solo acquisire campi facoltativi. Un `id` corrisponde a `[A-Za-z0-9][A-Za-z0-9._-]*` (quelli distribuiti sono in minuscolo); il nome del file della bozza e dello screenshot per un id con maiuscole è l'id in minuscolo più un breve hash. Le sue liste `options.broker_file` restano valide.
- **Nomi dei campi di `delistd export --format json`**: i campi possono essere aggiunti, mai rinominati o rimossi. Gli strumenti che elaborano il rapporto delle prove possono contare su di essi. La 1.3 ha aggiunto `pipeline_set_by` e la risposta e il valore di pipeline `no_data_held`; ogni richiesta riporta `minimal` (se la lettera è stata inviata con `minimal_details`; false per le righe più vecchie); chi li consuma deve ignorare i valori che non conosce.

## Non coperto: può cambiare in qualsiasi release

- L'interfaccia web: le sue pagine, i percorsi, gli endpoint HTMX e il layout. È un'interfaccia locale, non un'API.
- L'output della CLI leggibile dalle persone: tabelle, emoji e formulazioni. Usi `export --format json` per tutto ciò che deve essere letto da una macchina.
- La formulazione delle lettere di richiesta di cancellazione e di reclamo e delle loro traduzioni, e il testo tradotto dell'interfaccia web. Viene migliorata man mano che le risposte dei broker ci insegnano cosa funziona.
- `delistd mcp` (il server MCP, i nomi e gli argomenti dei suoi strumenti e i suoi sottocomandi `approve`/`pending`). È sperimentale ed è fuori dal contratto di stabilità finché non verrà promosso qui.
- Il contenuto degli elenchi dei broker, di `data/social.yaml` (la checklist per eliminare gli account), di `data/authorities.yaml` e dei preset dei provider di posta nella configurazione. I preset precompilano solo dei campi, quindi un preset modificato non altera mai una configurazione salvata.
- I comandi nascosti, come `guides`, il generatore di pagine del sito web del progetto.
- I pacchetti Go sotto `internal/`. Delistd è un programma, non una libreria.

## Non più disponibile in Delistd 4.0

Queste funzioni continuano a funzionare nella 3.x. Delistd stampa una nota per ciascuna, e solo quando riguarda la sua configurazione (la pagina Impostazioni mostra anche la prima e la terza). Una configurazione già aggiornata non vede nulla.

- **`global` accanto ad altre regioni** in `options.regions` o `--region`, ad esempio `[eu, global]`. Oggi `global` fa corrispondere l'elenco a tutti i broker. Nella 4.0 smette di farlo, quindi `[eu, global]` si comporta come `[eu]`. `[global]` da solo seleziona soltanto i broker globali. Rimuova `global` se intendeva solo l'UE; i broker globali sono già inclusi per qualsiasi impostazione di regione, e un elenco vuoto continua a significare tutti.
- **I file di configurazione 1.x e il vecchio nome Eraser.** La 4.0 smette di convertire un `config.yaml` 1.x (qualsiasi caricamento 3.x lo fa già e conserva `config.yaml.1x.bak`), smette di leggere una password di posta cifrata con la vecchia chiave `eraser/config-secret/v1` e smette di rilevare una pianificazione del sistema operativo installata con il nome Eraser. Un caricamento 3.x salva di nuovo da solo tale password con la chiave attuale; se non può (configurazione di sola lettura o protetta da passphrase), reinserisca la password nelle Impostazioni o con `delistd init`. Sostituisca una vecchia pianificazione con `delistd schedule install`.
- **La cartella dati `~/.eraser`.** La 4.0 cerca solo in `~/.delistd`. Se la nota indica che i suoi dati si trovano in `~/.eraser`, esegua `mv ~/.eraser ~/.delistd`.
- **I vecchi nomi dei comandi.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. I vecchi nomi fanno la stessa cosa finché la 4.0 non li rimuove; li cambi nei Suoi script. `audit-brokers` e `validate-brokers` non spariscono: semplicemente non compaiono più in `--help`.

## Il cambio di nome da Eraser a Delistd

Il progetto è stato rinominato da Eraser a Delistd nella 2.3. Tutti i vecchi nomi hanno continuato a funzionare per tutta la 2.x. La 3.0 ha rimosso il comando `eraser`, le variabili d'ambiente `ERASER_*` e il tag dell'immagine `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) elenca cosa modificare. Restano due reindirizzamenti: `eraser.drumandbytes.dev` verso `delistd.dev` (percorso preservato) e il cask Homebrew `eraser`, che il tap rinomina in `delistd`.

Il vecchio percorso del modulo Go `github.com/drumandbytes/eraser/cmd/eraser@latest` non ha mai funzionato per la 2.x (Go ignora i tag v2+ senza il suffisso di modulo `/v2`) e con il vecchio percorso installava silenziosamente la v1.8.0. Usi `@main`, Homebrew, Docker o un download della release. Non esiste alcun reindirizzamento per i percorsi dei moduli Go.

Cosa è cambiato nei nomi e come le configurazioni esistenti vengono portate avanti è descritto in [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
