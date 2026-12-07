<!-- description: Allar Delistd-skipanir, fánar og config.yaml-lyklar: að senda eyðingarbeiðnir, fylgjast með pósthólfinu og keyra staðbundna vefviðmótið. -->

# Skipanir og stillingar

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Skipanir

Allar skipanir nema `profile`, `add-broker` og `list-brokers` taka við altæku `--profile <id>`; slepptu því með einu sniði, og það er skylda þegar sniðin eru fleiri ([multi-profile.md](multi-profile.md)). `--config <path>` og `--brokers <path>` eru einnig altæk.

| Skipun | Hvað hún gerir |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Vefviðmótið (það sem tvísmellur á keyrsluskrána ræsir). `--listen` og `--allowed-hosts` eru fyrir gáma og staðarnet ([docker.md](docker.md)) |
| `init` | Gagnvirk uppsetning á stillingum |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Senda eyðingarbeiðnir; `--manual` leiðir þig í gegnum listann svo þú sendir hverja sjálf(ur) |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Búa til tölvupóstana, á stdout eða eina `.eml`-skrá á hvern gagnamiðlara |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Skrá beiðni sem send var í höndunum |
| `monitor [--days 7] [--watch] [--reclassify]` | Skanna pósthólfið eftir svörum; `--reclassify` keyrir flokkarann aftur yfir öll vistuð svör |
| `status [--limit 50]` / `pipeline` | Ferill og tölfræði; hvaða gagnamiðlarar þarfnast eftirfylgni |
| `confirm` / `fill` | Smella á staðfestingartengla úr tölvupóstum gagnamiðlara; fylla út afþökkunareyðublöð með vafra. `DELISTD_CHROME_URL=http://host:9222` tengist við Chrome sem er þegar í gangi ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Sönnunarskýrsla fyrir kvörtun til persónuverndarstofnunar (DPA) eða noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Útbúa eina kvörtun samkvæmt 77. gr. GDPR á hvern ábyrgðaraðila sem er kominn fram yfir frest (eða þá sem eru nefndir), á tungumáli stofnunarinnar (24 tungumál; `--lang en` þvingar fram ensku). Textaskrár, ham 0600; aðeins stofnanir samkvæmt GDPR/UK GDPR |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Listinn yfir gagnamiðlara, að frátöldum þeim sem sinna aðeins öðrum löndum en landi sniðsins þíns |
| `add-broker` | Bæta við þínum eigin gagnamiðlara |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Leiðrétta skrána þegar tölvupóstur skilaði sér ekki; finna og hreinsa netföng sem skiluðu sér ekki |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Athugun á MX og því hvort vefur er virkur; `--fix` hreinsar dauð póstlén |
| `validate-brokers [file]` | Uppbyggingarathugun (auðkenni, nöfn, svæði, netföng, slóðir; skilar ekki núlli við vandamál); án færibreytu athugar hún báða innbyggðu listana |
| `update-brokers [--check]` | Sækja nýjasta listann (skilyrt; skrifar `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Lota án eftirlits: senda það sem á að senda fyrir öll snið, síðan skanna pósthólf |
| `schedule install\|remove\|status` | Láta launchd eða systemd keyra `auto --once` á 6 klukkustunda fresti |
| `passphrase set\|clear` | Aukalás á vistuð póstlykilorð ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Nefnd snið |
| `oauth login [--client-id ID] [--email ADDRESS]` | Skrá sig inn á Outlook.com með tækjakóða og vista það sem sendi- og pósthólfsreikning ([outlook.md](outlook.md)); krefst stillinga sem þegar eru til. Notar sameiginlegt Microsoft-forrit Delistd nema `--client-id`, `client_id` í stillingum eða `DELISTD_OAUTH_CLIENT_ID` segi annað |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Staðbundinn MCP-þjónn yfir stdio (tilraunastig); samþykkja eða telja upp lotur fulltrúa ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Fyrir umsjónarmann: skrifa gögnin sem vefurinn byggir leiðbeiningasíður sínar úr |

**Listi yfir gagnamiðlara.** Hann er innbyggður í keyrsluskrána. Fyrir `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` og `serve` er röðin: `--brokers <path>`, síðan `options.broker_file`, síðan `options.broker_list: verified` (minni listinn sem er sóttur úr opinberum skrám, `data/brokers-verified.yaml`), síðan `~/.delistd/brokers.yaml` (frá `update-brokers`), og loks innbyggði heili listinn. `send --list full|verified` yfirskrifar `options.broker_list` í eina keyrslu. Aðrar skipanir (`audit-brokers`, `guides`, `list-brokers`) nota alltaf heila listann. `add-broker` og `cleanup-bounces` breyta `./data/brokers.yaml` í frumkóðaúttekt (eða `--brokers`-skránni); uppsett eintak skrifar þínar eigin færslur í `~/.delistd/brokers.local.yaml`, sem er sameinuð yfir þann lista sem er í notkun (sama auðkenni: þín færsla gildir) og `update-brokers` snertir aldrei. Uppsett `cleanup-bounces --remove` (og Clear í vefviðmótinu) skráir aðeins netfangið sem skilaði sér ekki, í `~/.delistd/dead-emails.yaml`: sérhver gagnamiðlari sem núverandi netfang er á þeim lista hleðst með netfangið hreinsað og dagsetta athugasemd, og restin af færslunni heldur áfram að fylgja uppfærslum listans; ef síðari listi gefur gagnamiðlaranum nýtt netfang er nýja netfangið notað. Eldri útgáfur afrituðu alla hreinsuðu færsluna í `brokers.local.yaml`; þegar listinn er hlaðinn breytast slík óbreytt afrit í færslur í `dead-emails.yaml` og allt sem þú breyttir er látið í friði.

**Valfánar.** `--region` og `--category` má endurtaka eða skilja að með kommum í `send`, `draft`, `mark-sent`, `list-brokers` og `audit-brokers` (gildi innan eins fána eru tengd með EÐA, milli fána með OG); `send` tekur einnig `--broker` og `--exclude`. `--status eligible` (sjálfgefið) þýðir aldrei sent, mistókst, eða síðasta vel heppnaða sending er minnst 25 daga gömul.

**Sjálfvirkni.** `auto --once` keyrir eina lotu; án þess lykkjast `auto` á `--every` fresti (lágmark 1h) í forgrunni og neitar að ræsast meðan stýrikerfisverkið er uppsett. `schedule install` skrifar launchd-fulltrúa (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, úttak í `auto.log` við hlið stillingaskrárinnar) eða systemd-notandatímastilli (`delistd-auto.timer`, úttak í journal) sem keyrir `auto --once --config <abs path>` klukkan 00:07, 06:07, 12:07 og 18:07; tímar sem gleymdust keyra þegar tölvan vaknar. Það er á 6 klukkustunda fresti, ekki daglega, því `daily_send_limit` er rúllandi 24 klukkustunda gluggi: keyrsla nákvæmlega 24 klukkustundum síðar myndi finna þakið enn fullnýtt. Allar stillingar deila `auto.lock` í stillingamöppunni, svo lotur skarast aldrei, og skrifa síðustu niðurstöðu í `auto-state.json` (sýnt af `schedule status`).

Spjaldið Settings → Automation í vefviðmótinu gerir það sama án skeljar: setja upp eða fjarlægja stýrikerfisverkið, kveikja á tímasetningu innan forritsins (`schedule.enabled`: meðan `serve` er opið keyrir það `auto --once` sem undirferli á 6 klukkustunda fresti), eða keyra lotu núna. Það nær yfir öll snið. „Send all“ neitar meðan lota heldur læsingunni, og verk sem dagþakið stöðvaði og var haldið áfram við ræsingu sleppir gagnamiðlurum sem var sent til eftir að það stöðvaðist.

**Samsvörun í vefviðmóti.** `export` er History → Export evidence; `complaint` er History → Complaint letters (.zip-skrá, sömu tungumálareglur); `mark-bounced` er tengillinn „bounced?“ við hlið Sent-stöðu á Brokers; `update-brokers` er Settings → Broker List (það endurhleður einnig lista þjónsins sem er í gangi); `add-broker` er Brokers → + Add broker. Viðhald sameiginlega listans (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) og vafrasjálfvirkni (`fill`, `confirm`) er áfram eingöngu í skipanalínu. Full samsvörun: [ui-cli-parity.md](ui-cli-parity.md).

## Stillingar

`delistd mcp` deilir stillingum vefviðmótsins, lista yfir gagnamiðlara, sniðum og ferli; lotur hefjast aðeins eftir að þú samþykkir þær ([mcp.md](mcp.md)). Það er á tilraunastigi og utan stöðugleikasamningsins ([stability.md](stability.md)).

Stillingar notanda eru geymdar í `~/.delistd/config.yaml` (sjá `config.example.yaml` fyrir fullt skema). Helstu hlutar:

- `profiles`: ein færsla á einstakling: `id` (stöðugt, vistað í ferlinum, `default` fyrir það sem `delistd init` býr til) + nafn/heimilisfang/netfang + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` til að finna færslur sem eru skráðar undir gömlum auðkennum (hægt að breyta í `delistd init` / `delistd profile edit` og í sniðeyðublaði vefsins, eitt á línu). Hver færsla getur sett eigin `mail.email`/`mail.inbox` til að senda/fylgjast með í gegnum sérstakan reikning í stað sameiginlegu blokkanna hér að neðan; sjá [multi-profile.md](multi-profile.md). `passphrase_protected` (efsta stig) er stillt af `delistd passphrase set` og merkir póstlykilorð sem varin með lykilsetningu. `country` er ISO 3166-1 alpha-2 kóði (`init` og vefeyðublaðið taka við nafni og vista kóðann). 1.x-stillingar (`profile:`-blokk á efsta stigi, frjáls texti fyrir land, `email.provider`) eru fluttar við fyrstu hleðslu og upprunalega skráin vistuð með lykilorð auð
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS er sjálfgefið á: gátt 465 = óbeint TLS, hver önnur gátt = skylt STARTTLS; `use_tls: false` er aðeins samþykkt án notandanafns (staðbundin miðlun). Loopback-hýsingar (Proton Mail Bridge) sleppa sannprófun vottorðs. `provider:` er valfrjálst (aðeins `smtp` er samþykkt). Uppsetningarforstillingar eru í `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, eða `custom` til að nota þinn eigin `custom_template`-texta: Go-sniðmát með innbyggðu reitunum, valfrjáls fyrsta lína `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (slóð að þínum eigin lista), `regions`, `excluded_brokers`, `excluded_categories` (sleppa öllum gagnamiðlurum í flokki, t.d. `requires-id`), `send_mode` (`manual` = Delistd sendir aldrei; búðu til með `draft` / `send --manual`, skráðu með `mark-sent`; engin `email:`-blokk nauðsynleg)
- `email.smtp` / `inbox` taka einnig `auth: oauth2` og `client_id` fyrir Outlook.com, skrifað af `delistd oauth login` (endurnýjunarteikninu er haldið, dulkóðuðu, í `password`). Sjá [outlook.md](outlook.md)
- `inbox`: IMAP-stillingar (`provider` = forstillingarauðkenni sem fyllir út `server`/`port`, eða stilltu þær beint; 993 = TLS, aðrar gáttir = STARTTLS), fyrir `monitor`/`pipeline`/pósthólfsskönnun vefviðmótsins. Sjálfgefið sameiginlegt öllum sniðum sem setja ekki eigin `mail.inbox`-yfirskrift (sjá [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` skannar hvert aðgreint pósthólf í einni keyrslu, en skönnun/endurskönnun vefviðmótsins aðeins pósthólf virka sniðsins
- `pipeline`: stillingar vafrasjálfvirkni fyrir `fill`
- `schedule`: `enabled: true` lætur `delistd serve` sem er í gangi keyra sjálfvirka lotu á 6 klukkustunda fresti (varaleið innan forritsins þegar stýrikerfisverkið frá `schedule install` er ekki uppsett; er hunsað meðan það er uppsett). Má einnig stilla á spjaldinu Settings → Automation í vefviðmótinu
