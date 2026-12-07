<!-- description: Visas Delistd komandas, karodziņi un config.yaml atslēgas: dzēšanas pieprasījumu sūtīšana, iesūtnes uzraudzība un lokālās tīmekļa saskarnes darbināšana. -->

# Komandas un konfigurācija

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Komandas

Katra komanda, izņemot `profile`, `add-broker` un `list-brokers`, pieņem globālu `--profile <id>`; ar vienu profilu to var izlaist, bet, kad profilu ir vairāki, tas ir obligāts ([multi-profile.md](multi-profile.md)). Arī `--config <path>` un `--brokers <path>` ir globāli.

| Komanda | Ko dara |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Tīmekļa saskarne (to palaiž, veicot dubultklikšķi uz izpildāmā faila). `--listen` un `--allowed-hosts` paredzēti konteineriem un LAN ([docker.md](docker.md)) |
| `init` | Interaktīva konfigurācijas iestatīšana |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Nosūta dzēšanas pieprasījumus; `--manual` ved cauri sarakstam, lai katru nosūtītu pats |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Sagatavo e-pastus uz stdout vai vienu `.eml` katram brokerim |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Reģistrē ar roku nosūtītu pieprasījumu |
| `monitor [--days 7] [--watch] [--reclassify]` | Skenē iesūtni, meklējot atbildes; `--reclassify` no jauna palaiž klasifikatoru pār katru saglabāto atbildi |
| `status [--limit 50]` / `pipeline` | Vēsture un statistika; kuriem brokeriem nepieciešama turpmāka rīcība |
| `confirm` / `fill` | Noklikšķina apstiprinājuma saites brokeru e-pastos; aizpilda atteikšanās veidlapas ar pārlūku. `DELISTD_CHROME_URL=http://host:9222` pievienojas esošam Chrome ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Pierādījumu pārskats sūdzībai DPA vai noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Sagatavo vienu VDAR 77. panta sūdzību par katru pārzini, kas nokavējis termiņu (vai par nosauktajiem), iestādes valodā (24 valodas; `--lang en` piespiež angļu valodu). Teksta faili, režīms 0600; tikai VDAR/UK VDAR iestādēm |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Brokeru saraksts, izņemot brokerus, kas apstrādā tikai citas valstis, nevis jūsu profila valsti |
| `add-broker` | Pievieno savu brokeri |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Labo ierakstu, kad e-pasts atlēca; atrod un notīra atlēkušās adreses |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | MX un vietnes darbības pārbaude; `--fix` notīra nedarbojošos e-pasta domēnus |
| `validate-brokers [file]` | Strukturāla pārbaude (id, nosaukumi, reģioni, e-pasti, URL; problēmas gadījumā nenulles izejas kods); bez argumenta pārbauda abus iebūvētos sarakstus |
| `update-brokers [--check]` | Ielādē jaunāko sarakstu (nosacīti; raksta `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Automātisks cikls: nosūta visu, kas paredzēts katram profilam, pēc tam skenē iesūtnes |
| `schedule install\|remove\|status` | Liek launchd vai systemd palaist `auto --once` ik pēc 6 stundām |
| `passphrase set\|clear` | Papildu aizsardzība saglabātajām pasta parolēm ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Nosauktie profili |
| `oauth login [--client-id ID] [--email ADDRESS]` | Pierakstās Outlook.com ar ierīces kodu un saglabā to kā sūtīšanas un iesūtnes kontu ([outlook.md](outlook.md)); nepieciešama esoša konfigurācija. Izmanto Delistd kopīgo Microsoft lietotni, ja vien `--client-id`, konfigurācijas `client_id` vai `DELISTD_OAUTH_CLIENT_ID` nenorāda citādi |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Lokāls MCP serveris pa stdio (eksperimentāls); apstiprina vai uzskaita aģenta partijas ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Uzturētājiem: raksta datus, no kuriem vietne būvē savas pamācību lapas |

**Brokeru saraksts.** Tas ir iebūvēts izpildāmajā failā. Komandām `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` un `serve` secība ir: `--brokers <path>`, tad `options.broker_file`, tad `options.broker_list: verified` (mazāks, no reģistriem iegūts saraksts, `data/brokers-verified.yaml`), tad `~/.delistd/brokers.yaml` (no `update-brokers`), tad iebūvētais pilnais saraksts. `send --list full|verified` vienai palaišanai pārraksta `options.broker_list`. Citas komandas (`audit-brokers`, `guides`, `list-brokers`) vienmēr izmanto pilno sarakstu. `add-broker` un `cleanup-bounces` rediģē `./data/brokers.yaml` pirmkoda izgūtajā kopijā (vai `--brokers` failā); instalēta kopija jūsu pašu ierakstus raksta `~/.delistd/brokers.local.yaml`, apvienojot tos virs jebkura izmantotā saraksta (tas pats id: uzvar jūsu ieraksts), un `update-brokers` to nekad neskar. Instalēta `cleanup-bounces --remove` (un tīmekļa saskarnes Clear) reģistrē tikai atlēkušo adresi failā `~/.delistd/dead-emails.yaml`: katrs brokeris, kura pašreizējais e-pasts ir tajā, tiek ielādēts ar notīrītu e-pastu un datētu piezīmi, bet pārējais ieraksts turpina sekot saraksta atjauninājumiem; ja vēlāks saraksts šim brokerim piešķir jaunu adresi, tiek izmantota jaunā. Vecākas versijas kopēja visu notīrīto ierakstu uz `brokers.local.yaml`; ielādējot sarakstu, šādas neaiztiktas kopijas tiek pārvērstas par `dead-emails.yaml` ierakstiem, un viss, ko esat rediģējis, tiek atstāts neskarts.

**Atlases karodziņi.** `--region` un `--category` var atkārtot vai norādīt ar komatiem komandām `send`, `draft`, `mark-sent`, `list-brokers` un `audit-brokers` (vērtības viena karodziņa ietvaros ir VAI, starp karodziņiem UN); `send` pieņem arī `--broker` un `--exclude`. `--status eligible` (noklusējums) nozīmē, ka nekad nav nosūtīts, neizdevās vai pēdējais veiksmīgais sūtījums bija vismaz pirms 25 dienām.

**Automatizācija.** `auto --once` palaiž vienu ciklu; bez tā `auto` cikliski darbojas ik pēc `--every` (minimums 1 h) priekšplānā un atsakās startēt, kamēr ir instalēts OS uzdevums. `schedule install` raksta launchd aģentu (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, izvade `auto.log` blakus konfigurācijai) vai systemd lietotāja taimeri (`delistd-auto.timer`, izvade žurnālā), kas palaiž `auto --once --config <abs path>` plkst. 00:07, 06:07, 12:07 un 18:07; nokavētie laiki tiek palaisti pēc pamošanās. Tas ir ik pēc 6 stundām, nevis katru dienu, jo `daily_send_limit` ir slīdošs 24 h logs: palaišana tieši pēc 24 h atrastu limitu joprojām izmantotu. Visi režīmi koplieto `auto.lock` konfigurācijas direktorijā, tāpēc cikli nekad nepārklājas, un raksta pēdējo rezultātu failā `auto-state.json` (to rāda `schedule status`).

Tīmekļa saskarnes karte Settings → Automation dara to pašu bez termināļa: instalē vai noņem OS uzdevumu, ieslēdz lietotnes iekšējo plānotāju (`schedule.enabled`: kamēr `serve` ir atvērts, tas ik pēc 6 stundām kā pakārtotu procesu palaiž `auto --once`) vai palaiž ciklu tūlīt. Tā aptver katru profilu. “Send all” atsakās darboties, kamēr cikls tur slēdzeni, un uzdevums, ko apturēja dienas limits un atsāka startējot, izlaiž brokerus, kuriem nosūtīts kopš apturēšanas.

**Tīmekļa saskarnes ekvivalenti.** `export` ir History → Export evidence; `complaint` ir History → Complaint letters (.zip, tie paši valodas noteikumi); `mark-bounced` ir saite “bounced?” blakus statusam Sent lapā Brokers; `update-brokers` ir Settings → Broker List (tas arī pārlādē darbojošā servera sarakstu); `add-broker` ir Brokers → + Add broker. Koplietojamā saraksta uzturēšana (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) un pārlūka automatizācija (`fill`, `confirm`) paliek tikai CLI. Pilns sakarību saraksts: [ui-cli-parity.md](ui-cli-parity.md).

## Konfigurācija {#configuration}

`delistd mcp` koplieto tīmekļa saskarnes konfigurāciju, brokeru sarakstu, profilus un vēsturi; partijas sākas tikai pēc tam, kad tās apstiprināt ([mcp.md](mcp.md)). Tas ir eksperimentāls un ārpus stabilitātes līguma ([stability.md](stability.md)).

Lietotāja konfigurācija tiek glabāta `~/.delistd/config.yaml` (pilnu shēmu skatiet `config.example.yaml`). Galvenās sadaļas:

- `profiles`: viens ieraksts katrai personai: `id` (stabils, glabājas vēsturē, `default` tam, ko izveido `delistd init`) + vārds/adrese/e-pasts + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones`, lai notvertu ierakstus, kas indeksēti pie vecām identitātēm (rediģējami `delistd init` / `delistd profile edit` un tīmekļa profila veidlapā, pa vienam rindā). Katrs ieraksts var iestatīt savu `mail.email`/`mail.inbox`, lai sūtītu/uzraudzītu caur atsevišķu kontu, nevis tālāk norādītajiem koplietojamiem blokiem; skatiet [multi-profile.md](multi-profile.md). `passphrase_protected` (augšējā līmenī) iestata `delistd passphrase set`, un tas atzīmē pasta paroles kā aizsargātas ar paroles frāzi. `country` ir ISO 3166-1 alpha-2 kods (`init` un tīmekļa veidlapa pieņem nosaukumu un saglabā kodu). 1.x konfigurācija (augšējā līmeņa bloks `profile:`, brīvā teksta valsts, `email.provider`) tiek migrēta pirmajā ielādē, un oriģināls tiek saglabāts ar notīrītām parolēm
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS pēc noklusējuma ir ieslēgts: ports 465 = netiešs TLS, jebkurš cits ports = obligāts STARTTLS; `use_tls: false` tiek pieņemts tikai bez lietotājvārda (lokāls releja serveris). Loopback saimniekdatori (Proton Mail Bridge) izlaiž sertifikāta pārbaudi. `provider:` nav obligāts (pieņem tikai `smtp`). Iestatīšanas sagataves atrodas `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic` vai `custom`, lai izmantotu savu `custom_template` tekstu: Go veidne ar iebūvētajiem laukiem, neobligāta pirmā rinda `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (ceļš uz jūsu pašu sarakstu), `regions`, `excluded_brokers`, `excluded_categories` (izlaiž katru brokeri kategorijā, piemēram, `requires-id`), `send_mode` (`manual` = Delistd nekad nesūta; sagatavojiet ar `draft` / `send --manual`, reģistrējiet ar `mark-sent`; bloks `email:` nav vajadzīgs)
- `email.smtp` / `inbox` pieņem arī `auth: oauth2` un `client_id` Outlook.com, ko raksta `delistd oauth login` (atjaunošanas marķieris tiek glabāts šifrēts laukā `password`). Skatiet [outlook.md](outlook.md)
- `inbox`: IMAP iestatījumi (`provider` = sagataves id, kas aizpilda `server`/`port`, vai iestatiet tos tieši; 993 = TLS, citi porti = STARTTLS), priekš `monitor`/`pipeline`/tīmekļa saskarnes iesūtnes skenēšanas. Pēc noklusējuma koplietots visos profilos, kas nenorāda savu `mail.inbox` pārrakstu (skatiet [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` vienā palaišanā skenē katru atšķirīgu iesūtni, tīmekļa saskarnes skenēšana/atkārtota skenēšana tikai aktīvā profila paša iesūtni
- `pipeline`: pārlūka automatizācijas iestatījumi komandai `fill`
- `schedule`: `enabled: true` liek darbojošam `delistd serve` ik pēc 6 stundām palaist automātisku ciklu (lietotnes iekšējā rezerve, kad nav iestatīts OS uzdevums no `schedule install`; tiek ignorēts, kamēr tas ir). To var iestatīt arī tīmekļa saskarnes kartē Settings → Automation
