<!-- description: Tutti i comandi, i flag e le chiavi di config.yaml di Delistd: inviare richieste di cancellazione, monitorare la posta in arrivo ed eseguire l'interfaccia web locale. -->

# Comandi e configurazione

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Comandi

Ogni comando tranne `profile`, `add-broker` e `list-brokers` accetta un `--profile <id>` globale; lo ometta se ha un solo profilo, ed è obbligatorio quando ce ne sono diversi ([multi-profile.md](multi-profile.md)). Anche `--config <path>` e `--brokers <path>` sono globali.

| Comando | Cosa fa |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | L'interfaccia web (ciò che esegue il doppio clic sul binario). `--listen` e `--allowed-hosts` servono per container e LAN ([docker.md](docker.md)) |
| `init` | Configurazione interattiva |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Invia le richieste di cancellazione; `--manual` percorre l'elenco in modo che lei invii ciascuna personalmente |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Genera le email, su stdout o un `.eml` per broker |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Registra una richiesta inviata a mano |
| `monitor [--days 7] [--watch] [--reclassify]` | Scansiona la posta in arrivo alla ricerca di risposte; `--reclassify` riesegue il classificatore su ogni risposta salvata |
| `status [--limit 50]` / `pipeline` | Cronologia e statistiche; quali broker richiedono un seguito |
| `confirm` / `fill` | Clicca i link di conferma nelle email dei broker; compila i moduli di opt-out con un browser. `DELISTD_CHROME_URL=http://host:9222` si collega a un Chrome esistente ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Rapporto delle prove per un reclamo a un'autorità per la protezione dei dati o a noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Redige un reclamo ai sensi dell'art. 77 del GDPR per ogni titolare oltre il termine (o per quelli indicati), nella lingua dell'autorità (24 lingue; `--lang en` forza l'inglese). File di testo, modalità 0600; solo autorità GDPR/UK GDPR |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | L'elenco dei broker, esclusi quelli che gestiscono solo Paesi diversi da quello del suo profilo |
| `add-broker` | Aggiunge un broker personale |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Corregge la registrazione quando un'email è rimbalzata; trova e cancella gli indirizzi rimbalzati |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Verifica di MX e di attività del sito web; `--fix` cancella i domini email non più attivi |
| `validate-brokers [file]` | Controllo strutturale (id, nomi, regioni, email, URL; uscita diversa da zero in caso di problema); senza argomenti controlla entrambi gli elenchi integrati |
| `update-brokers [--check]` | Scarica l'elenco più recente (condizionale; scrive `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Ciclo non presidiato: invia ciò che è dovuto per ogni profilo, poi scansiona le caselle di posta |
| `schedule install\|remove\|status` | Fa eseguire `auto --once` ogni 6 ore da launchd o systemd |
| `passphrase set\|clear` | Protezione aggiuntiva sulle password di posta memorizzate ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Profili con nome |
| `oauth login [--client-id ID] [--email ADDRESS]` | Accede a Outlook.com con un codice dispositivo e lo memorizza come account di invio e di posta in arrivo ([outlook.md](outlook.md)); richiede una configurazione esistente. Usa l'app Microsoft condivisa di Delistd, a meno che `--client-id`, un `client_id` della configurazione o `DELISTD_OAUTH_CLIENT_ID` indichino altro |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Server MCP locale su stdio (sperimentale); approva o elenca i batch dell'agente ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Per i manutentori: scrive i dati da cui il sito web costruisce le sue pagine delle guide |

**Elenco dei broker.** È incorporato nel binario. Per `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` e `serve` l'ordine è: `--brokers <path>`, poi `options.broker_file`, poi `options.broker_list: verified` (l'elenco più piccolo derivato dai registri, `data/brokers-verified.yaml`), poi `~/.delistd/brokers.yaml` (da `update-brokers`), poi l'elenco completo incorporato. `send --list full|verified` sostituisce `options.broker_list` per una singola esecuzione. Gli altri comandi (`audit-brokers`, `guides`, `list-brokers`) usano sempre l'elenco completo. `add-broker` e `cleanup-bounces` modificano `./data/brokers.yaml` in un checkout del sorgente (o il file indicato con `--brokers`); una copia installata scrive le sue voci in `~/.delistd/brokers.local.yaml`, unito all'elenco in uso (stesso id: prevale il suo) e mai toccato da `update-brokers`. Un `cleanup-bounces --remove` su una copia installata (e il pulsante Cancella dell'interfaccia web) registra solo l'indirizzo rimbalzato, in `~/.delistd/dead-emails.yaml`: qualsiasi broker la cui email attuale è presente lì viene caricato con l'email cancellata e una nota datata, mentre il resto della voce continua a seguire gli aggiornamenti dell'elenco; se un elenco successivo assegna a quel broker un nuovo indirizzo, viene usato il nuovo. Le versioni precedenti copiavano l'intera voce cancellata in `brokers.local.yaml`; il caricamento dell'elenco trasforma tali copie non modificate in voci di `dead-emails.yaml` e lascia stare tutto ciò che lei ha modificato.

**Flag di selezione.** `--region` e `--category` si ripetono o accettano virgole su `send`, `draft`, `mark-sent`, `list-brokers` e `audit-brokers` (i valori sono in OR all'interno di un flag, in AND tra flag diversi); `send` accetta anche `--broker` e `--exclude`. `--status eligible` (il predefinito) significa mai inviata, fallita, o ultimo successo almeno 25 giorni fa.

**Automazione.** `auto --once` esegue un ciclo; senza, `auto` ripete il ciclo ogni `--every` (minimo 1h) in primo piano e si rifiuta di avviarsi mentre il job del sistema operativo è installato. `schedule install` scrive un agente launchd (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, output in `auto.log` accanto alla configurazione) o un timer utente systemd (`delistd-auto.timer`, output nel journal) che esegue `auto --once --config <abs path>` alle 00:07, 06:07, 12:07 e 18:07; le esecuzioni saltate partono al risveglio. È ogni 6 ore, non quotidiano, perché `daily_send_limit` è una finestra mobile di 24 ore: un'esecuzione esattamente 24 ore dopo troverebbe il limite ancora esaurito. Tutte le modalità condividono `auto.lock` nella cartella della configurazione, così i cicli non si sovrappongono mai, e scrivono l'ultimo risultato in `auto-state.json` (mostrato da `schedule status`).

La scheda Impostazioni → Automazione dell'interfaccia web fa lo stesso senza terminale: installa o rimuove il job del sistema operativo, attiva lo scheduler interno all'app (`schedule.enabled`: finché `serve` è aperto esegue `auto --once` come processo figlio ogni 6 ore), oppure esegue subito un ciclo. Copre ogni profilo. «Invia a tutti» si rifiuta finché un ciclo detiene il lock, e un lavoro messo in pausa dal limite giornaliero e ripreso all'avvio salta i broker a cui è stato inviato qualcosa dopo la pausa.

**Equivalenti nell'interfaccia web.** `export` è Cronologia → Esporta prove; `complaint` è Cronologia → Lettere di reclamo (un .zip, stesse regole sulla lingua); `mark-bounced` è il link «rimbalzata?» accanto a uno stato Inviata nella pagina Broker; `update-brokers` è Impostazioni → Elenco dei broker (ricarica anche l'elenco del server in esecuzione); `add-broker` è Broker → + Aggiungi broker. La manutenzione dell'elenco condiviso (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) e l'automazione del browser (`fill`, `confirm`) restano solo da CLI. La mappatura completa: [ui-cli-parity.md](ui-cli-parity.md).

## Configurazione

`delistd mcp` condivide la configurazione, l'elenco dei broker, i profili e la cronologia dell'interfaccia web; i batch partono solo dopo la sua approvazione ([mcp.md](mcp.md)). È sperimentale e fuori dal contratto di stabilità ([stability.md](stability.md)).

La configurazione utente è memorizzata in `~/.delistd/config.yaml` (veda `config.example.yaml` per lo schema completo). Sezioni principali:

- `profiles`: una voce per persona: `id` (stabile, memorizzato nella cronologia, `default` per quello creato da `delistd init`) + nome/indirizzo/email + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` per individuare record indicizzati sotto vecchie identità (modificabili in `delistd init` / `delistd profile edit` e nel modulo profilo dell'interfaccia web, uno per riga). Ogni voce può impostare i propri `mail.email`/`mail.inbox` per inviare/monitorare tramite un account dedicato anziché i blocchi condivisi sotto; veda [multi-profile.md](multi-profile.md). `passphrase_protected` (a livello principale) è impostato da `delistd passphrase set` e indica che le password di posta sono protette da passphrase. `country` è un codice ISO 3166-1 alpha-2 (`init` e il modulo web accettano un nome e memorizzano il codice). Una configurazione 1.x (blocco `profile:` di primo livello, Paese in testo libero, `email.provider`) viene migrata al primo caricamento e l'originale viene salvato con le password oscurate
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS è attivo per impostazione predefinita: porta 465 = TLS implicito, qualsiasi altra porta = STARTTLS obbligatorio; `use_tls: false` è accettato solo senza un username (un relay locale). Gli host loopback (Proton Mail Bridge) saltano la verifica del certificato. `provider:` è facoltativo (è accettato solo `smtp`). I preset di configurazione si trovano in `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, oppure `custom` per usare il suo testo `custom_template`: un template Go con i campi integrati, prima riga facoltativa `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (percorso del suo elenco), `regions`, `excluded_brokers`, `excluded_categories` (salta ogni broker di una categoria, ad es. `requires-id`), `send_mode` (`manual` = Delistd non invia mai; generare con `draft` / `send --manual`, registrare con `mark-sent`; non serve alcun blocco `email:`)
- `email.smtp` / `inbox` accettano anche `auth: oauth2` e `client_id` per Outlook.com, scritti da `delistd oauth login` (il refresh token viene conservato, cifrato, in `password`). Veda [outlook.md](outlook.md)
- `inbox`: impostazioni IMAP (`provider` = un id di preset che compila `server`/`port`, oppure le imposti direttamente; 993 = TLS, altre porte = STARTTLS), per `monitor`/`pipeline`/la scansione della posta dell'interfaccia web. Condivisa per impostazione predefinita da ogni profilo che non imposta una propria sostituzione `mail.inbox` (veda [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` scansiona ogni casella distinta in una sola esecuzione, mentre la scansione/ri-scansione dell'interfaccia web solo la casella del profilo attivo
- `pipeline`: impostazioni dell'automazione del browser per `fill`
- `schedule`: `enabled: true` fa sì che un `delistd serve` in esecuzione avvii un ciclo automatico ogni 6 ore (il ripiego interno all'app quando il job del sistema operativo di `schedule install` non è configurato; ignorato finché lo è). Impostabile anche dalla scheda Impostazioni → Automazione dell'interfaccia web
