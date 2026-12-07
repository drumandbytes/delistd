<!-- description: Kõik Delistdi käsud, lipud ja config.yaml võtmed: kustutamistaotluste saatmine, sisendkausta jälgimine ja kohaliku veebiliidese käitamine. -->

# Käsud ja seadistus

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Käsud

Iga käsk peale `profile`, `add-broker` ja `list-brokers` aktsepteerib globaalset `--profile <id>`; ühe profiili korral jätke see ära, mitme profiili korral on see kohustuslik ([multi-profile.md](multi-profile.md)). Globaalsed on ka `--config <path>` ja `--brokers <path>`.

| Command | What it does |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Veebiliides (seda käivitab binaarfaili topeltklõps). `--listen` ja `--allowed-hosts` on mõeldud konteineritele ja kohtvõrkudele ([docker.md](docker.md)) |
| `init` | Interaktiivne seadistuse loomine |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Saadab kustutamistaotlused; `--manual` käib nimekirja läbi, et saadaksite iga ise |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Koostab e-kirjad, standardväljundisse või üks `.eml` vahendaja kohta |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Salvestab käsitsi saadetud taotluse |
| `monitor [--days 7] [--watch] [--reclassify]` | Skaneerib sisendkausta vastuste leidmiseks; `--reclassify` käivitab klassifitseerija uuesti üle kõigi salvestatud vastuste |
| `status [--limit 50]` / `pipeline` | Ajalugu ja statistika; millised vahendajad vajavad järelkontakti |
| `confirm` / `fill` | Klõpsab vahendajate e-kirjades olevaid kinnituslinke; täidab brauseriga loobumisvorme. `DELISTD_CHROME_URL=http://host:9222` ühendub olemasoleva Chrome'iga ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Tõenditearuanne andmekaitseasutusele või noyb-i kaebuseks |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Koostab ühe GDPR-i artikli 77 kaebuse iga tähtajast möödunud vastutava töötleja kohta (või nimetatute kohta), asutuse keeles (24 keelt; `--lang en` sunnib inglise keelt). Tekstifailid, õigused 0600; ainult GDPR-i/Ühendkuningriigi GDPR-i asutused |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Vahendajate nimekiri, millest on välja jäetud vahendajad, kes tegelevad ainult teiste riikidega kui teie profiil |
| `add-broker` | Lisab oma vahendaja |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Parandab kirje, kui e-kiri põrkas tagasi; leiab ja tühjendab tagasipõrganud aadressid |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | MX-i ja veebisaidi elusoleku kontroll; `--fix` tühjendab surnud e-posti domeenid |
| `validate-brokers [file]` | Struktuurikontroll (id-d, nimed, piirkonnad, e-posti aadressid, URL-id; probleemi korral nullist erinev väljumiskood); ilma argumendita kontrollib mõlemat sisseehitatud nimekirja |
| `update-brokers [--check]` | Toob uusima nimekirja (tingimuslikult; kirjutab `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Järelevalveta tsükkel: saadab kõigi profiilide jaoks selle, mis on ootel, seejärel skaneerib sisendkaustad |
| `schedule install\|remove\|status` | Paneb launchd või systemd käivitama `auto --once` iga 6 tunni järel |
| `passphrase set\|clear` | Lisavärav salvestatud e-posti paroolidele ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Nimelised profiilid |
| `oauth login [--client-id ID] [--email ADDRESS]` | Logib Outlook.com-i sisse seadmekoodiga ja salvestab selle saatmise ja sisendkausta kontoks ([outlook.md](outlook.md)); vajab olemasolevat seadistust. Kasutab Delistdi jagatud Microsofti rakendust, kui `--client-id`, config `client_id` või `DELISTD_OAUTH_CLIENT_ID` ei ütle teisiti |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Kohalik MCP server üle stdio (eksperimentaalne); kinnitab või loetleb agendi partiisid ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Haldajale: kirjutab andmed, millest veebisait oma juhendilehed ehitab |

**Vahendajate nimekiri.** See on binaarfaili sisse põimitud. Käskude `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` ja `serve` puhul on järjekord: `--brokers <path>`, seejärel `options.broker_file`, seejärel `options.broker_list: verified` (väiksem registritest pärit nimekiri, `data/brokers-verified.yaml`), seejärel `~/.delistd/brokers.yaml` (käsust `update-brokers`), seejärel põimitud täisnimekiri. `send --list full|verified` tühistab `options.broker_list` ühe käivituse jaoks. Muud käsud (`audit-brokers`, `guides`, `list-brokers`) kasutavad alati täisnimekirja. `add-broker` ja `cleanup-bounces` muudavad lähtekoodi checkoutis faili `./data/brokers.yaml` (või faili `--brokers`); installitud koopia kirjutab teie enda kirjed faili `~/.delistd/brokers.local.yaml`, mis liidetakse kasutusel oleva nimekirja peale (sama id: teie oma võidab) ja mida `update-brokers` kunagi ei puuduta. Installitud `cleanup-bounces --remove` (ja veebiliidese Clear) salvestab ainult tagasipõrganud aadressi faili `~/.delistd/dead-emails.yaml`: iga vahendaja, kelle praegune e-post on selles, laaditakse tühjendatud e-posti ja kuupäevastatud märkusega ning ülejäänud kirje jätkab nimekirja uuendustega kaasas käimist; kui hilisem nimekiri annab sellele vahendajale uue aadressi, kasutatakse uut. Vanemad versioonid kopeerisid kogu tühjendatud kirje faili `brokers.local.yaml`; nimekirja laadimine muudab sellised puutumata koopiad `dead-emails.yaml` kirjeteks ja jätab kõik, mida te muutsite, rahule.

**Valikulipud.** `--region` ja `--category` korduvad või võtavad komadega loendi käskudel `send`, `draft`, `mark-sent`, `list-brokers` ja `audit-brokers` (väärtused on lipu sees OR, lippude vahel AND); `send` võtab ka `--broker` ja `--exclude`. `--status eligible` (vaikeväärtus) tähendab: pole kunagi saadetud, ebaõnnestus või viimane edukas saatmine oli vähemalt 25 päeva tagasi.

**Automatiseerimine.** `auto --once` käivitab ühe tsükli; ilma selleta kordab `auto` esiplaanil iga `--every` järel (miinimum 1h) ja keeldub käivitumast, kuni OS-i töö on installitud. `schedule install` kirjutab launchd agendi (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, väljund `auto.log` seadistuse kõrval) või systemd kasutajataimeri (`delistd-auto.timer`, väljund päevikus), mis käivitab `auto --once --config <abs path>` kell 00:07, 06:07, 12:07 ja 18:07; vahele jäänud ajad käivituvad ärkamisel. See on iga 6 tunni järel, mitte päevas, sest `daily_send_limit` on veerev 24 tunni aken: täpselt 24 tundi hiljem käivitus leiaks piiri ikka veel ära kasutatuna. Kõik režiimid jagavad seadistuskataloogis faili `auto.lock`, nii et tsüklid ei kattu, ja kirjutavad viimase tulemuse faili `auto-state.json` (seda näitab `schedule status`).

Veebiliidese kaart Settings → Automation teeb sama ilma terminalita: installige või eemaldage OS-i töö, lülitage sisse rakendusesisene ajastaja (`schedule.enabled`: kuni `serve` on avatud, käivitab see iga 6 tunni järel lapsprotsessina `auto --once`) või käivitage tsükkel kohe. See katab kõik profiilid. "Send all" keeldub, kui tsükkel hoiab lukku, ja päevapiiri tõttu peatatud ning käivitumisel jätkatud töö jätab vahele vahendajad, kellele on pärast peatumist saadetud.

**Veebiliidese vasted.** `export` on History → Export evidence; `complaint` on History → Complaint letters (.zip, samad keelereeglid); `mark-bounced` on lingi "bounced?" Brokers lehel Sent staatuse kõrval; `update-brokers` on Settings → Broker List (see laadib uuesti ka töötava serveri nimekirja); `add-broker` on Brokers → + Add broker. Jagatud nimekirja hooldus (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) ja brauseri automatiseerimine (`fill`, `confirm`) jäävad ainult käsurea omaks. Täielik vastavus: [ui-cli-parity.md](ui-cli-parity.md).

## Seadistus

`delistd mcp` jagab veebiliidese seadistust, vahendajate nimekirja, profiile ja ajalugu; partiid algavad alles pärast teie kinnitust ([mcp.md](mcp.md)). See on eksperimentaalne ja jääb stabiilsuslepingust välja ([stability.md](stability.md)).

Kasutaja seadistus on salvestatud faili `~/.delistd/config.yaml` (täieliku skeemi vaadake failist `config.example.yaml`). Peamised jaotised:

- `profiles`: üks kirje inimese kohta: `id` (püsiv, salvestatud ajaloos, `default` selle jaoks, mille `delistd init` loob) + nimi/aadress/e-post + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` vanade identiteetide all indekseeritud kirjete leidmiseks (muudetavad käskudes `delistd init` / `delistd profile edit` ja veebi profiilivormis, üks rea kohta). Iga kirje võib määrata oma `mail.email`/`mail.inbox`, et saata/jälgida pühendatud konto kaudu allolevate jagatud plokkide asemel; vaadake [multi-profile.md](multi-profile.md). `passphrase_protected` (ülemisel tasemel) määratakse käsuga `delistd passphrase set` ja märgib e-posti paroolid salafraasiga kaitstuks. `country` on ISO 3166-1 alpha-2 kood (`init` ja veebivorm võtavad vastu nime ja salvestavad koodi). 1.x seadistus (ülemise taseme `profile:` plokk, vabatekstiline riik, `email.provider`) migreeritakse esimesel laadimisel ja originaal salvestatakse tühjendatud paroolidega
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS on vaikimisi sees: port 465 = kaudne TLS, mis tahes muu port = kohustuslik STARTTLS; `use_tls: false` aktsepteeritakse ainult ilma kasutajanimeta (kohalik relee). Loopback-hostid (Proton Mail Bridge) jätavad sertifikaadi kontrolli vahele. `provider:` on valikuline (aktsepteeritakse ainult `smtp`). Seadistuse eelseaded asuvad failis `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic` või `custom`, et kasutada oma `custom_template` teksti: Go mall sisseehitatud väljadega, valikuline esimene rida `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (tee teie enda nimekirjani), `regions`, `excluded_brokers`, `excluded_categories` (jäta vahele iga vahendaja kategoorias, nt `requires-id`), `send_mode` (`manual` = Delistd ei saada kunagi; koostage käsuga `draft` / `send --manual`, salvestage käsuga `mark-sent`; `email:` plokki ei ole vaja)
- `email.smtp` / `inbox` võtavad Outlook.com-i jaoks ka `auth: oauth2` ja `client_id`, mille kirjutab `delistd oauth login` (värskendustoken hoitakse krüpteeritult väljal `password`). Vaadake [outlook.md](outlook.md)
- `inbox`: IMAP-i sätted (`provider` = eelseade id, mis täidab `server`/`port`, või määrake need otse; 993 = TLS, muud pordid = STARTTLS), käskude `monitor`/`pipeline` ja veebiliidese sisendkausta skaneerimise jaoks. Vaikimisi jagatud kõigi profiilide vahel, millel ei ole oma `mail.inbox` tühistust (vaadake [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` skaneerib ühe käivitusega iga erineva sisendkausta, veebiliidese skaneerimine/uuesti skaneerimine ainult aktiivse profiili enda oma
- `pipeline`: brauseri automatiseerimise sätted käsule `fill`
- `schedule`: `enabled: true` paneb töötava `delistd serve` käivitama automaatse tsükli iga 6 tunni järel (rakendusesisene varuvariant, kui käsuga `schedule install` loodud OS-i tööd pole seadistatud; ignoreeritakse, kui see on). Seatav ka veebiliidese kaardilt Settings → Automation
