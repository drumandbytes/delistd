<!-- description: Sve Delistdove naredbe, zastavice i ključevi config.yaml: slanje zahtjeva za uklanjanje, nadzor sandučića i pokretanje lokalnog web-sučelja. -->

# Naredbe i konfiguracija

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Naredbe

Svaka naredba osim `profile`, `add-broker` i `list-brokers` prihvaća globalnu zastavicu `--profile <id>`; izostavite je s jednim profilom, a obavezna je čim ih ima više ([multi-profile.md](multi-profile.md)). `--config <path>` i `--brokers <path>` također su globalne.

| Naredba | Što radi |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Web-sučelje (ono što pokreće dvostruki klik na izvršnu datoteku). `--listen` i `--allowed-hosts` namijenjeni su kontejnerima i lokalnim mrežama ([docker.md](docker.md)) |
| `init` | Interaktivno postavljanje konfiguracije |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Slanje zahtjeva za uklanjanje; `--manual` vodi vas kroz popis da svaki pošaljete sami |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Izrada e-poruka, na stdout ili kao jedna `.eml` datoteka po posredniku |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Bilježenje ručno poslanog zahtjeva |
| `monitor [--days 7] [--watch] [--reclassify]` | Pretraživanje sandučića u potrazi za odgovorima; `--reclassify` ponovno pokreće klasifikator nad svakim spremljenim odgovorom |
| `status [--limit 50]` / `pipeline` | Povijest i statistika; koji posrednici trebaju daljnje praćenje |
| `confirm` / `fill` | Klikanje poveznica za potvrdu iz e-poruka posrednika; popunjavanje obrazaca za odjavu pomoću preglednika. `DELISTD_CHROME_URL=http://host:9222` povezuje se na postojeći Chrome ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Izvješće s dokazima za pritužbu tijelu za zaštitu podataka (DPA) ili udruzi noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Priprema po jedne pritužbe prema čl. 77. GDPR-a za svakog voditelja obrade koji je prekoračio rok (ili za imenovane), na jeziku tijela (24 jezika; `--lang en` forsira engleski). Tekstualne datoteke, način 0600; samo tijela za GDPR/UK GDPR |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Popis posrednika, bez onih koji obrađuju samo druge zemlje, a ne zemlju vašeg profila |
| `add-broker` | Dodavanje vlastitog posrednika |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Ispravljanje zapisa kad se e-poruka vratila; pronalaženje i brisanje adresa koje se vraćaju |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Provjera MX zapisa i dostupnosti web-stranice; `--fix` briše mrtve domene e-pošte |
| `validate-brokers [file]` | Strukturna provjera (ID-ovi, nazivi, regije, e-adrese, URL-ovi; kôd izlaza različit od nule pri problemu); bez argumenta provjerava oba ugrađena popisa |
| `update-brokers [--check]` | Dohvaća najnoviji popis (uvjetno; piše u `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Ciklus bez nadzora: šalje što je na redu za svaki profil, zatim pretražuje sandučiće |
| `schedule install\|remove\|status` | Neka launchd ili systemd pokreće `auto --once` svakih 6 sati |
| `passphrase set\|clear` | Dodatna zaštita pohranjenih lozinki za poštu ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Imenovani profili |
| `oauth login [--client-id ID] [--email ADDRESS]` | Prijava u Outlook.com pomoću kôda uređaja i pohrana kao račun za slanje i sandučić ([outlook.md](outlook.md)); potrebna je postojeća konfiguracija. Koristi Delistdovu zajedničku Microsoftovu aplikaciju osim ako `--client-id`, `client_id` u konfiguraciji ili `DELISTD_OAUTH_CLIENT_ID` ne kažu drugačije |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Lokalni MCP poslužitelj preko stdio (eksperimentalno); odobravanje ili popis serija agenata ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Za održavatelje: piše podatke iz kojih web-stranica gradi stranice vodiča |

**Popis posrednika.** Ugrađen je u izvršnu datoteku. Za `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` i `serve` redoslijed je: `--brokers <path>`, zatim `options.broker_file`, zatim `options.broker_list: verified` (manji popis iz registara, `data/brokers-verified.yaml`), zatim `~/.delistd/brokers.yaml` (iz `update-brokers`), zatim ugrađeni cjeloviti popis. `send --list full|verified` nadjačava `options.broker_list` za jedno pokretanje. Ostale naredbe (`audit-brokers`, `guides`, `list-brokers`) uvijek koriste cjeloviti popis. `add-broker` i `cleanup-bounces` uređuju `./data/brokers.yaml` u izvornom checkoutu (ili datoteku `--brokers`); instalirana kopija upisuje vaše vlastite unose u `~/.delistd/brokers.local.yaml`, spojene preko popisa koji je u upotrebi (isti id: pobjeđuje vaš) i `update-brokers` ih nikad ne dira. Instalirani `cleanup-bounces --remove` (i Clear u web-sučelju) bilježi samo adresu koja se vraća, u `~/.delistd/dead-emails.yaml`: svaki posrednik čija se trenutačna e-adresa nalazi na njemu učitava se s izbrisanom e-adresom i datiranom bilješkom, a ostatak unosa i dalje prati ažuriranja popisa; ako novi popis tom posredniku da novu adresu, koristi se nova. Starije verzije kopirale su cijeli očišćeni unos u `brokers.local.yaml`; učitavanje popisa pretvara takve neizmijenjene kopije u unose u `dead-emails.yaml`, a sve što ste uredili ostavlja na miru.

**Zastavice za odabir.** `--region` i `--category` ponavljaju se ili primaju zareze u `send`, `draft`, `mark-sent`, `list-brokers` i `audit-brokers` (vrijednosti se unutar jedne zastavice povezuju s ILI, a između zastavica s I); `send` prima i `--broker` i `--exclude`. `--status eligible` (zadano) znači nikad poslano, neuspjelo ili posljednji uspjeh prije najmanje 25 dana.

**Automatizacija.** `auto --once` pokreće jedan ciklus; bez toga `auto` petlja svakih `--every` (najmanje 1h) u prvom planu i odbija se pokrenuti dok je instaliran posao operacijskog sustava. `schedule install` piše launchd agent (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, izlaz u `auto.log` pokraj konfiguracije) ili systemd korisnički timer (`delistd-auto.timer`, izlaz u journalu) koji pokreće `auto --once --config <abs path>` u 00:07, 06:07, 12:07 i 18:07; propušteni termini pokreću se pri buđenju. Radi se svakih 6 sati, a ne dnevno, jer je `daily_send_limit` klizni prozor od 24 sata: pokretanje točno 24 sata poslije zateklo bi ograničenje još iskorišteno. Svi načini dijele `auto.lock` u direktoriju konfiguracije pa se ciklusi nikad ne preklapaju, a posljednji rezultat upisuju u `auto-state.json` (prikazuje ga `schedule status`).

Kartica Settings → Automation u web-sučelju radi isto bez terminala: instalira ili uklanja posao operacijskog sustava, uključuje raspored unutar aplikacije (`schedule.enabled`: dok je `serve` otvoren, pokreće `auto --once` kao podređeni proces svakih 6 sati) ili odmah pokreće ciklus. Obuhvaća svaki profil. "Send all" odbija se dok ciklus drži zaključavanje, a posao zaustavljen dnevnim ograničenjem i nastavljen pri pokretanju preskače posrednike kojima je poslano otkako je zaustavljen.

**Ekvivalenti u web-sučelju.** `export` je History → Export evidence; `complaint` je History → Complaint letters (.zip, ista pravila o jeziku); `mark-bounced` je poveznica "bounced?" pokraj statusa Sent na stranici Brokers; `update-brokers` je Settings → Broker List (ponovno učitava i popis pokrenutog poslužitelja); `add-broker` je Brokers → + Add broker. Održavanje zajedničkog popisa (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) i automatizacija preglednika (`fill`, `confirm`) ostaju samo u CLI-ju. Cjelovito preslikavanje: [ui-cli-parity.md](ui-cli-parity.md).

## Konfiguracija

`delistd mcp` dijeli konfiguraciju, popis posrednika, profile i povijest s web-sučeljem; serije počinju tek nakon što ih odobrite ([mcp.md](mcp.md)). Eksperimentalan je i izvan ugovora o stabilnosti ([stability.md](stability.md)).

Korisnička konfiguracija pohranjena je u `~/.delistd/config.yaml` (cjelovitu shemu vidi u `config.example.yaml`). Ključni odjeljci:

- `profiles`: jedan unos po osobi: `id` (stabilan, sprema se u povijest, `default` za onaj koji izrađuje `delistd init`) + ime/adresa/e-adresa + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` za hvatanje zapisa indeksiranih pod starim identitetima (uređuju se u `delistd init` / `delistd profile edit` i u web-obrascu profila, jedan po retku). Svaki unos može postaviti vlastiti `mail.email`/`mail.inbox` za slanje/nadzor preko posebnog računa umjesto zajedničkih blokova niže; vidi [multi-profile.md](multi-profile.md). `passphrase_protected` (na vrhnjoj razini) postavlja `delistd passphrase set` i označava da su lozinke za poštu zaštićene zaporkom. `country` je kôd ISO 3166-1 alpha-2 (`init` i web-obrazac prihvaćaju naziv i pohranjuju kôd). Konfiguracija 1.x (vrhnji blok `profile:`, slobodni tekst za zemlju, `email.provider`) migrira se pri prvom učitavanju, a original se sprema s izbrisanim lozinkama
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS je zadano uključen: port 465 = implicitni TLS, svaki drugi port = obavezni STARTTLS; `use_tls: false` prihvaća se samo bez korisničkog imena (lokalni relay). Loopback hostovi (Proton Mail Bridge) preskaču provjeru certifikata. `provider:` je neobavezan (prihvaća se samo `smtp`). Unaprijed zadane postavke nalaze se u `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, ili `custom` za vlastiti tekst `custom_template`: Go predložak s ugrađenim poljima, neobavezni prvi redak `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (putanja do vlastitog popisa), `regions`, `excluded_brokers`, `excluded_categories` (preskače svakog posrednika u kategoriji, npr. `requires-id`), `send_mode` (`manual` = Delistd nikad ne šalje; izrada pomoću `draft` / `send --manual`, bilježenje pomoću `mark-sent`; blok `email:` nije potreban)
- `email.smtp` / `inbox` također primaju `auth: oauth2` i `client_id` za Outlook.com, koje upisuje `delistd oauth login` (token za osvježavanje čuva se, šifriran, u `password`). Vidi [outlook.md](outlook.md)
- `inbox`: IMAP postavke (`provider` = id unaprijed zadane postavke koji popunjava `server`/`port`, ili ih postavite izravno; 993 = TLS, ostali portovi = STARTTLS), za `monitor`/`pipeline`/pretraživanje sandučića u web-sučelju. Zadano zajednički za svaki profil koji nema vlastito nadjačavanje `mail.inbox` (vidi [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` u jednom pokretanju pretražuje svaki zasebni sandučić, a pretraživanje/ponovno pretraživanje u web-sučelju samo vlastiti sandučić aktivnog profila
- `pipeline`: postavke automatizacije preglednika za `fill`
- `schedule`: `enabled: true` čini da pokrenuti `delistd serve` izvodi automatizirani ciklus svakih 6 sati (rezerva unutar aplikacije kada posao OS-a iz `schedule install` nije postavljen; zanemaruje se dok jest). Postavlja se i iz kartice Settings → Automation u web-sučelju
