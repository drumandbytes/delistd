<!-- description: Fiecare comandă, opțiune și cheie config.yaml din Delistd: trimiterea cererilor de ștergere, monitorizarea căsuței de e-mail și rularea interfeței web locale. -->

# Comenzi și configurare

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Comenzi

Fiecare comandă, cu excepția `profile`, `add-broker` și `list-brokers`, acceptă un `--profile <id>` global; omiteți-l când aveți un singur profil, iar când există mai multe devine obligatoriu ([multi-profile.md](multi-profile.md)). `--config <path>` și `--brokers <path>` sunt, de asemenea, globale.

| Comandă | Ce face |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Interfața web (ceea ce rulează dublu clic pe binar). `--listen` și `--allowed-hosts` sunt pentru containere și rețele locale ([docker.md](docker.md)) |
| `init` | Configurare interactivă |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Trimite cererile de ștergere; `--manual` parcurge lista pentru ca dvs. să trimiteți fiecare cerere singur |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Generează e-mailurile, la stdout sau câte un `.eml` per broker |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Înregistrează o cerere trimisă manual |
| `monitor [--days 7] [--watch] [--reclassify]` | Scanează căsuța de e-mail după răspunsuri; `--reclassify` rulează din nou clasificatorul peste fiecare răspuns salvat |
| `status [--limit 50]` / `pipeline` | Istoric și statistici; brokerii care necesită o continuare |
| `confirm` / `fill` | Apasă linkurile de confirmare din e-mailurile brokerilor; completează formularele de dezabonare cu un browser. `DELISTD_CHROME_URL=http://host:9222` se atașează la un Chrome existent ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Raport de dovezi pentru o plângere către o autoritate de protecție a datelor sau către noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Redactează câte o plângere conform art. 77 din GDPR pentru fiecare operator care a depășit termenul (sau pentru cei indicați), în limba autorității (24 de limbi; `--lang en` forțează engleza). Fișiere text, mod 0600; doar pentru autoritățile GDPR/UK GDPR |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Lista de brokeri, fără brokerii care se ocupă doar de alte țări decât cea a profilului dvs. |
| `add-broker` | Adaugă un broker al dvs. |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Corectează evidența când un e-mail a fost respins; găsește și șterge adresele respinse |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Verificare a funcționării MX și a site-ului web; `--fix` șterge domeniile de e-mail inactive |
| `validate-brokers [file]` | Verificare structurală (id-uri, nume, regiuni, e-mailuri, URL-uri; cod de ieșire nenul la o problemă); fără argument verifică ambele liste încorporate |
| `update-brokers [--check]` | Descarcă cea mai recentă listă (condiționat; scrie `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Ciclu automat: trimite ce este scadent pentru fiecare profil, apoi scanează căsuțele de e-mail |
| `schedule install\|remove\|status` | Pune launchd sau systemd să ruleze `auto --once` la fiecare 6 ore |
| `passphrase set\|clear` | Protecție suplimentară pentru parolele de e-mail stocate ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Profiluri denumite |
| `oauth login [--client-id ID] [--email ADDRESS]` | Autentifică-te la Outlook.com cu un cod de dispozitiv și îl stochează drept cont de trimitere și de căsuță de e-mail ([outlook.md](outlook.md)); necesită o configurație existentă. Folosește aplicația Microsoft partajată a Delistd, cu excepția cazului în care `--client-id`, un `client_id` din config sau `DELISTD_OAUTH_CLIENT_ID` indică altceva |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Server MCP local prin stdio (experimental); aprobă sau listează loturile agentului ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Pentru mentenanță: scrie datele din care site-ul web își construiește paginile de ghiduri |

**Lista de brokeri.** Este încorporată în binar. Pentru `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` și `serve` ordinea este: `--brokers <path>`, apoi `options.broker_file`, apoi `options.broker_list: verified` (lista mai mică, provenită din registre, `data/brokers-verified.yaml`), apoi `~/.delistd/brokers.yaml` (din `update-brokers`), apoi lista completă încorporată. `send --list full|verified` suprascrie `options.broker_list` pentru o singură rulare. Alte comenzi (`audit-brokers`, `guides`, `list-brokers`) folosesc întotdeauna lista completă. `add-broker` și `cleanup-bounces` editează `./data/brokers.yaml` într-un checkout al sursei (sau fișierul `--brokers`); o copie instalată scrie intrările dvs. în `~/.delistd/brokers.local.yaml`, îmbinat peste oricare listă este în uz (același id: câștigă al dvs.) și neatins vreodată de `update-brokers`. Un `cleanup-bounces --remove` instalat (și Clear din interfața web) înregistrează doar adresa respinsă, în `~/.delistd/dead-emails.yaml`: orice broker al cărui e-mail curent se află în ea se încarcă cu e-mailul șters și o notă datată, iar restul intrării continuă să urmeze actualizările listei; dacă o listă ulterioară dă brokerului o adresă nouă, se folosește cea nouă. Versiunile mai vechi copiau în `brokers.local.yaml` întreaga intrare curățată; la încărcarea listei, astfel de copii neatinse sunt transformate în intrări `dead-emails.yaml`, iar tot ce ați editat rămâne neatins.

**Opțiuni de selecție.** `--region` și `--category` se repetă sau acceptă virgule la `send`, `draft`, `mark-sent`, `list-brokers` și `audit-brokers` (valorile se combină cu SAU în cadrul unei opțiuni și cu ȘI între opțiuni); `send` acceptă și `--broker` și `--exclude`. `--status eligible` (implicit) înseamnă niciodată trimis, eșuat sau ultima trimitere reușită de cel puțin 25 de zile.

**Automatizare.** `auto --once` rulează un singur ciclu; fără el, `auto` rulează în buclă la fiecare `--every` (minimum 1h) în prim-plan și refuză să pornească cât timp jobul OS este instalat. `schedule install` scrie un agent launchd (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, ieșirea în `auto.log` lângă config) sau un timer systemd de utilizator (`delistd-auto.timer`, ieșirea în journal) care rulează `auto --once --config <abs path>` la 00:07, 06:07, 12:07 și 18:07; intervalele ratate rulează la reactivare. Este la fiecare 6 ore, nu zilnic, deoarece `daily_send_limit` este o fereastră glisantă de 24h: o rulare exact peste 24h ar găsi plafonul încă epuizat. Toate modurile împart `auto.lock` din directorul de configurare, așa că ciclurile nu se suprapun niciodată, și scriu ultimul rezultat în `auto-state.json` (afișat de `schedule status`).

Cardul Settings → Automation din interfața web face același lucru fără terminal: instalează sau elimină jobul OS, activează planificatorul din aplicație (`schedule.enabled`: cât timp `serve` este deschis, rulează `auto --once` ca proces copil la fiecare 6 ore) sau rulează un ciclu imediat. Acoperă fiecare profil. „Send all” refuză cât timp un ciclu ține blocarea, iar un job oprit de plafonul zilnic și reluat la pornire sare peste brokerii cărora li s-a trimis de la oprire.

**Echivalente în interfața web.** `export` este History → Export evidence; `complaint` este History → Complaint letters (un .zip, aceleași reguli de limbă); `mark-bounced` este linkul „bounced?” de lângă o stare Sent din Brokers; `update-brokers` este Settings → Broker List (reîncarcă și lista serverului care rulează); `add-broker` este Brokers → + Add broker. Mentenanța listei partajate (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) și automatizarea browserului (`fill`, `confirm`) rămân doar în CLI. Corespondența completă: [ui-cli-parity.md](ui-cli-parity.md).

## Configurare

`delistd mcp` partajează configurația, lista de brokeri, profilurile și istoricul interfeței web; loturile pornesc doar după ce le aprobați ([mcp.md](mcp.md)). Este experimental și în afara contractului de stabilitate ([stability.md](stability.md)).

Configurația utilizatorului este stocată în `~/.delistd/config.yaml` (vedeți `config.example.yaml` pentru schema completă). Secțiuni principale:

- `profiles`: câte o intrare pentru fiecare persoană: `id` (stabil, stocat în istoric, `default` pentru cel creat de `delistd init`) + nume/adresă/e-mail + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` pentru a prinde înregistrări indexate sub identități vechi (editabile în `delistd init` / `delistd profile edit` și în formularul de profil din interfața web, câte unul pe linie). Fiecare intrare poate seta propriile `mail.email`/`mail.inbox` pentru a trimite/monitoriza printr-un cont dedicat în loc de blocurile partajate de mai jos; vedeți [multi-profile.md](multi-profile.md). `passphrase_protected` (la nivel superior) este setat de `delistd passphrase set` și marchează parolele de e-mail ca protejate prin frază-parolă. `country` este un cod ISO 3166-1 alpha-2 (`init` și formularul web acceptă un nume și stochează codul). O configurație 1.x (bloc `profile:` la nivel superior, țară în text liber, `email.provider`) este migrată la prima încărcare, iar originalul este salvat cu parolele șterse
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS este activat implicit: portul 465 = TLS implicit, orice alt port = STARTTLS obligatoriu; `use_tls: false` este acceptat doar fără `username` (un releu local). Gazdele loopback (Proton Mail Bridge) sar peste verificarea certificatului. `provider:` este opțional (se acceptă doar `smtp`). Presetările de configurare se află în `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic` sau `custom` pentru a folosi propriul text `custom_template`: șablon Go cu câmpurile încorporate, prima linie opțională `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (calea către propria listă), `regions`, `excluded_brokers`, `excluded_categories` (sare peste fiecare broker dintr-o categorie, de exemplu `requires-id`), `send_mode` (`manual` = Delistd nu trimite niciodată; generați cu `draft` / `send --manual`, înregistrați cu `mark-sent`; nu este nevoie de blocul `email:`)
- `email.smtp` / `inbox` acceptă și `auth: oauth2` și `client_id` pentru Outlook.com, scrise de `delistd oauth login` (token-ul de reîmprospătare este păstrat, criptat, în `password`). Vedeți [outlook.md](outlook.md)
- `inbox`: setări IMAP (`provider` = un id de presetare care completează `server`/`port`, sau le setați direct; 993 = TLS, alte porturi = STARTTLS), pentru `monitor`/`pipeline`/scanarea căsuței din interfața web. Partajat implicit între toate profilurile care nu își setează propria suprascriere `mail.inbox` (vedeți [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` scanează fiecare căsuță distinctă într-o singură rulare, scanarea/rescanarea din interfața web doar căsuța proprie a profilului activ
- `pipeline`: setările de automatizare a browserului pentru `fill`
- `schedule`: `enabled: true` face ca un `delistd serve` în execuție să ruleze un ciclu automat la fiecare 6 ore (varianta de rezervă din aplicație când jobul OS din `schedule install` nu este configurat; ignorată cât timp acesta este). Se setează și din cardul Settings → Automation din interfața web
