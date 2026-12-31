<!-- description: Ko Delistd semantiskā versiju numerācija sola 1.x: konfigurācijas, CLI, datu un API virsma, kas nesabojāsies starp mazajām izlaidēm. -->

# Stabilitāte un versiju numerācija

Delistd ievēro [semantisko versiju numerāciju](https://semver.org/). Izmaiņai, kas varētu sabojāt strādājošu iestatījumu, vajadzīga jauna galvenā versija; jaunas funkcijas nāk mazajās versijās, bet labojumi un brokeru saraksta atjauninājumi ielāpu versijās.

Šī lapa definē, kas skaitās “strādājošs iestatījums”.

## Stabils: nesabojāsies galvenās versijas ietvaros

- **`config.yaml`**: katra atslēga shēmā [configuration.md](configuration.md#every-key) un [commands.md](commands.md#configuration), tostarp `social.*`, `inbox.account_replies` un `options.no_local_law`. Konfigurācija, kas darbojas 4.0, turpina ielādēties un darboties tāpat katrā 4.x. Jaunas atslēgas ir neobligātas un pēc noklusējuma uzvedas kā iepriekš; viena šāda papildinoša atslēga ir `inbox.auth_server_id`. Vecāki formāti joprojām ielādējas un nākamajā saglabāšanā tiek pārrakstīti pašreizējā formā:
  - `email.provider` vairs netiek lasīts; tas izkrīt nākamajā saglabāšanā
  - `smtp.use_tls` var iestatīt tieši
  - `options.english_copy` (neobligāts saraksts, papildinošs): ja tā nav vai tas ir tukšs, vēstules paliek kā iepriekš, tikai vietējā valodā
  - noņemtās atslēgas, piemēram, `pipeline.auto_confirm`, tiek ignorētas
- **CLI komandas un karodziņi**, ko rāda `delistd --help` un `delistd <command> --help`:
  - Nosaukumi, argumenti un nozīme paliek nemainīgi.
  - Izejas kodi: 0 nozīmē sekmes, nenulles nozīmē kļūmi. Divi karodziņi tos izmanto apzināti: `delistd update --check` beidzas ar 1, kad pieejams atjauninājums, un `audit-brokers --fail-on-dead` beidzas ar nenulles kodu, kad brokeris nedarbojas. `fill` un `confirm` beidzas ar nenulles kodu, kad neizdevās katrs palaišanas elements, un `delistd update` beidzas ar nenulles kodu, kad noraida sarakstu, kurā vairāk nekā 20 % ierakstu mainījuši e-pasta adresi, `opt_out_url`, vietnes domēnu vai id (`--force` to piemēro).
  - Atcelts karodziņš turpina darboties, ar brīdinājumu par novecošanu, līdz nākamajai galvenajai versijai. (`monitor --once` tika atcelts 1.x un noņemts 2.0; `auto --once` ir cits, pašreizējs karodziņš.)
- **`history.db`**: jauninājumi migrē automātiski pirmajā palaišanā bez manuāla soļa. Kolonnas tiek tikai pievienotas; šādi papildinājumi ir `broker_responses.reviewed`, `broker_responses.unverified` un `removal_requests.minimal` (0 rindām, kas radušās pirms tās). Atgriešanās pie vecākas versijas pēc jauninājuma netiek atbalstīta.
- **`brokers.yaml` formāts** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` un neobligātie `countries`, `language` un `search_url`): `delistd update` jebkurā 3.x izlaidē ielādē pašreizējo sarakstu no `main`, tāpēc formāts var iegūt tikai neobligātus laukus. Katrs `id` atbilst `[A-Za-z0-9][A-Za-z0-9._-]*` (piegādātie ir ar mazajiem burtiem); melnraksta un ekrānuzņēmuma faila nosaukums tādam id, kurā ir lielie burti, ir id mazajiem burtiem plus īss jaucējkods. Jūsu pašu `options.broker_file` saraksti paliek derīgi. `delistd update` instalē tikai parakstītus sarakstu izdevumus; ar `--url` tas pieņem arī Jūsu izvēlētu neparakstītu `brokers.yaml`.
- **`delistd export --format json`** lauku nosaukumi: laukus var pievienot, nekad pārdēvēt vai noņemt. Rīki, kas apstrādā pierādījumu pārskatu, var uz tiem paļauties. 1.3 pievienoja `pipeline_set_by` un atbildi un procesa vērtību `no_data_held`; katram pieprasījumam ir lauks `minimal` (vai vēstule nosūtīta ar `minimal_details`; vecākām rindām false); patērētājiem jāignorē vērtības, kuras tie nezina.
- **`delistd mcp`**: rīku nosaukumi, argumenti un rezultāti un apakškomandas `approve`/`pending`. Var tikt pievienoti jauni rīki, neobligāti argumenti un rezultātu lauki.

## Nav aptverts: var mainīties jebkurā izlaidē

- Tīmekļa saskarne: tās lapas, maršruti, HTMX galapunkti un izkārtojums. Tā ir lokāla saskarne, nevis API.
- Cilvēkam lasāma CLI izvade: tabulas, emocijzīmes un formulējumi. Visam, ko lasa mašīna, izmantojiet `export --format json`.
- Dzēšanas pieprasījumu un sūdzību vēstuļu formulējumi un to tulkojumi, kā arī tīmekļa saskarnes tulkotie teksti. Tie tiek uzlaboti, kad brokeru atbildes iemāca, kas darbojas.
- Brokeru sarakstu, `data/social.yaml` (kontu dzēšanas kontrolsaraksts), `data/authorities.yaml` un pasta pakalpojumu sniedzēju sagatavju saturs iestatīšanā. Sagataves tikai iepriekš aizpilda laukus, tāpēc mainīta sagatave nekad nemaina saglabātu konfigurāciju.
- Slēptās komandas, piemēram, `guides`, projekta vietnes lapu ģenerators.
- Go pakotnes zem `internal/`. Delistd ir programma, nevis bibliotēka.

## Noņemts versijā 4.0

[upgrading-to-4.0.md](upgrading-to-4.0.md) uzskaita, ko 4.0 noņēma un kas jāmaina.

## Pārdēvēšana no Eraser uz Delistd

Projekts tika pārdēvēts no Eraser uz Delistd versijā 2.3. Visi vecie nosaukumi turpināja darboties visā 2.x. 3.0 noņēma komandu `eraser`, vides mainīgos `ERASER_*` un `ghcr.io/drumandbytes/eraser` attēla birku; [upgrading-to-3.0.md](upgrading-to-3.0.md) uzskaita, ko mainīt. Palikuši divi novirzījumi: `eraser.drumandbytes.dev` uz `delistd.dev` (ceļš saglabāts) un Homebrew cask `eraser`, ko tap pārdēvē par `delistd`.

Vecais Go moduļa ceļš `github.com/drumandbytes/eraser/cmd/eraser@latest` 2.x versijām nekad nedarbojās (Go ignorē v2+ birkas bez `/v2` moduļa sufiksa), un zem vecā ceļa tas klusi instalēja v1.8.0. Izmantojiet `@main`, Homebrew, Docker vai izlaides lejupielādi. Go moduļu ceļiem novirzīšanas nav.

Kas mainīja nosaukumus un kā esošie iestatījumi pāriet, ir aprakstīts [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
