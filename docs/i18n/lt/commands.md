<!-- description: Visos Delistd komandos, vėliavėlės ir config.yaml raktai: pašalinimo prašymų siuntimas, gautųjų stebėjimas ir vietinės žiniatinklio sąsajos paleidimas. -->

# Komandos ir konfigūracija

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Komandos

Kiekviena komanda, išskyrus `profile`, `add-broker` ir `list-brokers`, priima globalią `--profile <id>`; su vienu profiliu jos galima nenurodyti, o kai profilių keli, ji privaloma ([multi-profile.md](multi-profile.md)). `--config <path>` ir `--brokers <path>` taip pat globalios.

| Command | Ką daro |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Žiniatinklio sąsaja (tai, ką paleidžia dukart spustelėtas vykdomasis failas). `--listen` ir `--allowed-hosts` skirtos konteineriams ir vietiniams tinklams ([docker.md](docker.md)) |
| `init` | Interaktyvi konfigūracijos sąranka |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Siųsti pašalinimo prašymus; `--manual` veda per sąrašą, kad kiekvieną išsiųstumėte patys |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Sugeneruoti laiškus į stdout arba po vieną `.eml` kiekvienam brokeriui |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Užfiksuoti rankomis išsiųstą prašymą |
| `monitor [--days 7] [--watch] [--reclassify]` | Peržiūrėti gautuosius dėl atsakymų; `--reclassify` iš naujo paleidžia klasifikatorių per kiekvieną išsaugotą atsakymą |
| `status [--limit 50]` / `pipeline` | Istorija ir statistika; kuriems brokeriams reikia tolesnių veiksmų |
| `confirm` / `fill` | Spustelėti patvirtinimo nuorodas iš brokerių laiškų; užpildyti atsisakymo formas naršykle. `DELISTD_CHROME_URL=http://host:9222` prisijungia prie esamos Chrome ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Įrodymų ataskaita skundui DPA ar noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Parengti po vieną BDAR 77 straipsnio skundą kiekvienam valdytojui, praleidusiam terminą (arba nurodytiems), institucijos kalba (24 kalbos; `--lang en` priverčia anglų kalbą). Tekstiniai failai, režimas 0600; tik BDAR / JK BDAR institucijoms |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Brokerių sąrašas, išskyrus brokerius, kurie tvarko tik kitas šalis nei jūsų profilio |
| `add-broker` | Pridėti savo brokerį |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Pataisyti įrašą, kai laiškas grįžo; surasti ir išvalyti grįžtančius adresus |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | MX ir svetainės veikimo patikra; `--fix` išvalo mirusius el. pašto domenus |
| `validate-brokers [file]` | Struktūrinė patikra (id, pavadinimai, regionai, el. paštai, URL; nenulinis išėjimo kodas esant problemai); be argumento tikrina abu įtaisytuosius sąrašus |
| `update-brokers [--check]` | Gauti naujausią sąrašą (sąlyginai; įrašo `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Automatinis ciklas: išsiųsti tai, ko metas, kiekvienam profiliui, tada peržiūrėti gautuosius |
| `schedule install\|remove\|status` | Paleisti `auto --once` kas 6 valandas per launchd ar systemd |
| `passphrase set\|clear` | Papildoma apsauga išsaugotiems pašto slaptažodžiams ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Pavadinti profiliai |
| `oauth login [--client-id ID] [--email ADDRESS]` | Prisijungti prie Outlook.com su įrenginio kodu ir išsaugoti tai kaip siuntimo ir gautųjų paskyrą ([outlook.md](outlook.md)); reikia esamos konfigūracijos. Naudoja bendrą Delistd Microsoft programą, nebent `--client-id`, konfigūracijos `client_id` ar `DELISTD_OAUTH_CLIENT_ID` nurodo kitaip |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Vietinis MCP serveris per stdio (eksperimentinis); patvirtinti arba išvardyti agento partijas ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Prižiūrėtojams: įrašyti duomenis, iš kurių svetainė kuria savo vadovų puslapius |

**Brokerių sąrašas.** Jis įtaisytas vykdomajame faile. Komandoms `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` ir `serve` tvarka tokia: `--brokers <path>`, tada `options.broker_file`, tada `options.broker_list: verified` (mažesnis, iš registrų gautas sąrašas, `data/brokers-verified.yaml`), tada `~/.delistd/brokers.yaml` (iš `update-brokers`), tada įtaisytasis pilnas sąrašas. `send --list full|verified` vienam paleidimui pakeičia `options.broker_list`. Kitos komandos (`audit-brokers`, `guides`, `list-brokers`) visada naudoja pilną sąrašą. `add-broker` ir `cleanup-bounces` redaguoja `./data/brokers.yaml` šaltinio kopijoje (arba `--brokers` failą); įdiegta kopija jūsų pačių įrašus rašo į `~/.delistd/brokers.local.yaml`, sulieta virš naudojamo sąrašo (tas pats id: laimi jūsų) ir `update-brokers` jo niekada neliečia. Įdiegtas `cleanup-bounces --remove` (ir žiniatinklio sąsajos Clear) užfiksuoja tik grįžusį adresą `~/.delistd/dead-emails.yaml`: bet kuris brokeris, kurio dabartinis el. paštas yra jame, įkeliamas su išvalytu el. paštu ir datuota pastaba, o likusi įrašo dalis toliau seka sąrašo atnaujinimus; jei vėlesnis sąrašas suteikia tam brokeriui naują adresą, naudojamas naujasis. Senesnės versijos kopijuodavo visą išvalytą įrašą į `brokers.local.yaml`; įkeliant sąrašą tokios neliestos kopijos paverčiamos `dead-emails.yaml` įrašais, o viskas, ką redagavote, paliekama ramybėje.

**Pasirinkimo vėliavėlės.** `--region` ir `--category` kartojamos arba priima kablelius komandose `send`, `draft`, `mark-sent`, `list-brokers` ir `audit-brokers` (reikšmės vienoje vėliavėlėje jungiamos per ARBA, tarp vėliavėlių – per IR); `send` taip pat priima `--broker` ir `--exclude`. `--status eligible` (numatytoji) reiškia niekada neišsiųsta, nepavykusi arba paskutinis sėkmingas siuntimas bent prieš 25 dienas.

**Automatizavimas.** `auto --once` vykdo vieną ciklą; be jo `auto` sukasi kas `--every` (mažiausiai 1h) priekiniame plane ir atsisako startuoti, kol įdiegta OS užduotis. `schedule install` įrašo launchd agentą (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, išvestis `auto.log` šalia konfigūracijos) arba systemd naudotojo laikmatį (`delistd-auto.timer`, išvestis žurnale), kuris vykdo `auto --once --config <abs path>` 00:07, 06:07, 12:07 ir 18:07; praleisti laikai vykdomi pažadinus. Tai kas 6 valandas, o ne kasdien, nes `daily_send_limit` yra slenkantis 24 val. langas: paleidimas lygiai po 24 val. rastų riba vis dar išnaudotą. Visi režimai naudoja bendrą `auto.lock` konfigūracijos kataloge, todėl ciklai niekada nesutampa, ir paskutinį rezultatą įrašo į `auto-state.json` (rodo `schedule status`).

Žiniatinklio sąsajos kortelė Settings → Automation daro tą patį be terminalo: įdiegti ar pašalinti OS užduotį, įjungti programos viduje veikiantį planuoklį (`schedule.enabled`: kol `serve` atidarytas, jis kas 6 valandas paleidžia `auto --once` kaip antrinį procesą) arba iškart paleisti ciklą. Ji apima kiekvieną profilį. „Send all“ atsisako veikti, kol ciklas laiko užraktą, o dienos ribos sustabdyta ir paleidžiant atnaujinta užduotis praleidžia brokerius, kuriems išsiųsta nuo sustojimo.

**Žiniatinklio sąsajos atitikmenys.** `export` yra History → Export evidence; `complaint` yra History → Complaint letters (.zip, tos pačios kalbos taisyklės); `mark-bounced` yra nuoroda „bounced?“ šalia statuso Sent puslapyje Brokers; `update-brokers` yra Settings → Broker List (jis taip pat perkrauna veikiančio serverio sąrašą); `add-broker` yra Brokers → + Add broker. Bendro sąrašo priežiūra (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) ir naršyklės automatizavimas (`fill`, `confirm`) lieka tik CLI. Visas atitikmenų žemėlapis: [ui-cli-parity.md](ui-cli-parity.md).

## Konfigūracija

`delistd mcp` naudoja tą pačią žiniatinklio sąsajos konfigūraciją, brokerių sąrašą, profilius ir istoriją; partijos prasideda tik jums jas patvirtinus ([mcp.md](mcp.md)). Jis eksperimentinis ir nepatenka į stabilumo sutartį ([stability.md](stability.md)).

Naudotojo konfigūracija saugoma `~/.delistd/config.yaml` (visą schemą žr. `config.example.yaml`). Pagrindinės skiltys:

- `profiles`: vienas įrašas kiekvienam asmeniui: `id` (stabilus, saugomas istorijoje, `default` tam, kurį sukuria `delistd init`) + vardas/adresas/el. paštas + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones`, skirti pagauti įrašus, indeksuotus pagal senas tapatybes (redaguojama per `delistd init` / `delistd profile edit` ir žiniatinklio profilio formoje, po vieną eilutėje). Kiekvienas įrašas gali nustatyti savo `mail.email`/`mail.inbox`, kad siųstų/stebėtų per atskirą paskyrą vietoj žemiau esančių bendrų blokų; žr. [multi-profile.md](multi-profile.md). `passphrase_protected` (viršutinis lygis) nustato `delistd passphrase set` ir pažymi pašto slaptažodžius kaip apsaugotus slaptafraze. `country` yra ISO 3166-1 alpha-2 kodas (`init` ir žiniatinklio forma priima pavadinimą ir išsaugo kodą). 1.x konfigūracija (viršutinio lygio blokas `profile:`, laisvo teksto šalis, `email.provider`) perkeliama pirmą kartą įkeliant, o originalas išsaugomas su išvalytais slaptažodžiais
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS pagal numatytuosius nustatymus įjungtas: prievadas 465 = netiesioginis TLS, bet kuris kitas prievadas = privalomas STARTTLS; `use_tls: false` priimamas tik be `username` (vietinis perdavimo serveris). Loopback serveriai (Proton Mail Bridge) praleidžia sertifikato tikrinimą. `provider:` neprivalomas (priimamas tik `smtp`). Sąrankos šablonai yra `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, arba `custom`, kad naudotumėte savo `custom_template` tekstą: Go šablonas su įtaisytaisiais laukais, neprivaloma pirmoji eilutė `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (kelias į jūsų pačių sąrašą), `regions`, `excluded_brokers`, `excluded_categories` (praleisti kiekvieną kategorijos brokerį, pvz., `requires-id`), `send_mode` (`manual` = Delistd niekada nesiunčia; generuokite su `draft` / `send --manual`, fiksuokite su `mark-sent`; bloko `email:` nereikia)
- `email.smtp` / `inbox` taip pat priima `auth: oauth2` ir `client_id` Outlook.com, kuriuos įrašo `delistd oauth login` (atnaujinimo prieigos raktas saugomas užšifruotas lauke `password`). Žr. [outlook.md](outlook.md)
- `inbox`: IMAP nustatymai (`provider` = šablono id, kuris užpildo `server`/`port`, arba nustatykite juos tiesiogiai; 993 = TLS, kiti prievadai = STARTTLS), skirti `monitor`/`pipeline`/žiniatinklio sąsajos gautųjų peržiūrai. Pagal numatytuosius nustatymus bendri visiems profiliams, kurie nenustato savo `mail.inbox` pakeitimo (žr. [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` per vieną paleidimą peržiūri kiekvieną skirtingą gautųjų dėžutę, žiniatinklio sąsajos peržiūra/pakartotinė peržiūra – tik aktyvaus profilio savąją
- `pipeline`: naršyklės automatizavimo nustatymai komandai `fill`
- `schedule`: `enabled: true` priverčia veikiantį `delistd serve` kas 6 valandas vykdyti automatinį ciklą (programos viduje veikianti atsarginė priemonė, kai OS užduotis iš `schedule install` nenustatyta; ignoruojama, kol ji nustatyta). Taip pat nustatoma žiniatinklio sąsajos kortelėje Settings → Automation
