<!-- description: Kaj Delistdovo semantično različicenje obljublja znotraj glavne različice: konfiguracija, CLI, podatki in izvoz JSON, ki se med manjšimi izdajami ne bodo pokvarili. -->

# Stabilnost in različicenje

Delistd sledi [semantičnemu različicenju](https://semver.org/). Sprememba, ki bi lahko pokvarila delujočo nastavitev, zahteva novo glavno različico; nove funkcije prihajajo v manjših različicah, popravki in posodobitve seznama posrednikov pa v popravkih.

Ta stran opredeljuje, kaj šteje za »delujočo nastavitev«.

## Stabilno: se ne pokvari znotraj glavne različice

- **`config.yaml`**: vsak ključ v shemi v [configuration.md](configuration.md#every-key) in [commands.md](commands.md#konfiguracija), vključno z `social.*`, `inbox.account_replies` in `options.no_local_law`. Konfiguracija, ki deluje na 3.0, se na vsaki 3.x še naprej nalaga in obnaša enako. Novi ključi so neobvezni in privzeto ohranijo staro vedenje; `inbox.auth_server_id` je tak dodan ključ. Starejše oblike se še vedno naložijo in se ob naslednjem shranjevanju prepišejo v trenutno obliko:
  - oblike 1.x se preselijo ob prvem nalaganju (original se ohrani kot `config.yaml.1x.bak`): blok `profile:` na najvišji ravni iz pred 0.11 postane `profiles: [{id: default}]`, `country` v prostem besedilu pa koda ISO
  - `email.provider` se ne bere več; ob naslednjem shranjevanju izgine
  - `smtp.use_tls` je mogoče nastaviti izrecno
  - `options.english_copy` (neobvezen seznam, dodan): če ga ni ali je prazen, ostanejo pisma kot prej, samo v lokalnem besedilu
  - odstranjeni ključi, kot je `pipeline.auto_confirm`, se ignorirajo
- **Ukazi in zastavice CLI**, ki jih prikažeta `delistd --help` in `delistd <command> --help`:
  - Imena, argumenti in pomen ostanejo enaki.
  - Izhodne kode: 0 pomeni uspeh, neničelna neuspeh. Dve zastavici ju uporabljata namenoma: `delistd update --check` konča z 1, ko je na voljo posodobitev, `audit-brokers --fail-on-dead` pa konča z neničelno kodo, ko je posrednik mrtev. `fill` in `confirm` se končata z neničelno kodo, ko je spodletel vsak element zagona, `delistd update` pa se konča z neničelno kodo, ko zavrne seznam, v katerem je več kot 20 % vnosov spremenilo e-poštni naslov, `opt_out_url`, domeno spletnega mesta ali id (`--force` ga uveljavi).
  - Umaknjena zastavica še naprej deluje, z opozorilom o opuščanju, do naslednje glavne različice. (`monitor --once` je bila umaknjena v 1.x in odstranjena v 2.0; `auto --once` je drugačna, trenutna zastavica.)
- **`history.db`**: nadgradnje se ob prvem zagonu preselijo samodejno, brez ročnega koraka. Stolpci se samo dodajajo; `broker_responses.reviewed`, `broker_responses.unverified` in `removal_requests.minimal` (0 za vrstice iz časa pred njim) so taki dodatki. Vrnitev na starejšo različico po nadgradnji ni podprta.
- **Oblika `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` ter neobvezna `countries`, `language` in `search_url`): `delistd update` na kateri koli izdaji 3.x prenese trenutni seznam iz `main`, zato sme oblika pridobiti le neobvezna polja. `id` ustreza vzorcu `[A-Za-z0-9][A-Za-z0-9._-]*` (priloženi so z malimi črkami); ime datoteke osnutka in posnetka zaslona za id z velikimi črkami je id z malimi črkami in kratko zgoščeno vrednostjo. Vaši lastni seznami `options.broker_file` ostanejo veljavni.
- **Imena polj `delistd export --format json`**: polja se lahko dodajo, nikoli preimenujejo ali odstranijo. Orodja, ki obdelujejo poročilo o dokazih, se lahko zanesejo nanje. 1.3 je dodal `pipeline_set_by` ter odgovor in vrednost poteka `no_data_held`; vsaka zahteva nosi `minimal` (ali je bilo pismo poslano z `minimal_details`; false za starejše vrstice); programi, ki izvoz berejo, naj ignorirajo vrednosti, ki jih ne poznajo.

## Ni zajeto: se lahko spremeni v kateri koli izdaji

- Spletni vmesnik: njegove strani, poti, končne točke HTMX in postavitev. Je lokalni vmesnik, ne API.
- Človeku berljiv izpis CLI: tabele, emoji in besedilo. Za vse, kar bere stroj, uporabite `export --format json`.
- Besedilo predlog zahtev za izbris in pritožb, njihovi prevodi in prevedeno besedilo spletnega vmesnika. Izboljšuje se, ko nas odgovori posrednikov naučijo, kaj deluje.
- `delistd mcp` (strežnik MCP, imena njegovih orodij in argumenti ter podukaza `approve`/`pending`). Je eksperimentalen in zunaj pogodbe o stabilnosti, dokler ni povišan sem.
- Vsebina seznamov posrednikov, `data/social.yaml` (kontrolni seznam za izbris računov), `data/authorities.yaml` in prednastavitev ponudnikov pošte v nastavitvi. Prednastavitve samo vnaprej izpolnijo polja, zato spremenjena prednastavitev nikoli ne spremeni shranjene konfiguracije.
- Skriti ukazi, kot je `guides`, generator strani projektne spletne strani.
- Paketi Go pod `internal/`. Delistd je program, ne knjižnica.

## Kaj izgine v Delistd 4.0

V 3.x to še deluje. Delistd za vsako postavko izpiše obvestilo, in to samo, kadar velja za vašo nastavitev (stran Nastavitve prikaže tudi prvo in tretjo). Nastavitev, ki je že posodobljena, ne vidi ničesar.

- **`global` poleg drugih regij** v `options.regions` ali `--region`, na primer `[eu, global]`. Danes `global` povzroči, da seznam ustreza vsem posrednikom. V 4.0 tega ne bo več počel, zato se bo `[eu, global]` obnašal kot `[eu]`. Sam `[global]` bo izbral samo globalne posrednike. Odstranite `global`, če ste mislili samo EU; globalni posredniki so že vključeni za vsak nabor regij, prazen seznam pa še vedno pomeni vse.
- **Konfiguracijske datoteke 1.x in staro ime Eraser.** 4.0 preneha pretvarjati `config.yaml` iz različice 1.x (vsako nalaganje v 3.x to že naredi in ohrani `config.yaml.1x.bak`), preneha brati e-poštno geslo, zapečateno s starim ključem `eraser/config-secret/v1`, in preneha zaznavati razpored operacijskega sistema, nameščen pod imenom Eraser. Nalaganje v 3.x tako geslo samo znova shrani s trenutnim ključem; če tega ne more (konfiguracija samo za branje ali zaščitena z geslom), geslo znova vnesite v Nastavitvah ali z `delistd init`. Star razpored zamenjajte z `delistd schedule install`.
- **Podatkovna mapa `~/.eraser`.** 4.0 išče samo v `~/.delistd`. Če obvestilo pravi, da so vaši podatki v `~/.eraser`, zaženite `mv ~/.eraser ~/.delistd`.
- **Stara imena ukazov.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. Stara imena delujejo enako, dokler jih 4.0 ne odstrani; spremenite jih v svojih skriptih. `audit-brokers` in `validate-brokers` ne izgineta: le v `--help` nista več prikazana.

## Preimenovanje Eraser → Delistd

Projekt je bil v 2.3 preimenovan iz Eraser v Delistd. Vsako staro ime je delovalo skozi 2.x. 3.0 je odstranil ukaz `eraser`, spremenljivke okolja `ERASER_*` in oznako slike `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) navaja, kaj spremeniti. Ostaneta dve preusmeritvi: `eraser.drumandbytes.dev` na `delistd.dev` (pot ohranjena) in cask Homebrew `eraser`, ki ga tap preimenuje v `delistd`.

Staro pot modula Go `github.com/drumandbytes/eraser/cmd/eraser@latest` za 2.x ni nikoli delovala (Go ignorira oznake v2+ brez pripone modula `/v2`) in pod staro potjo je tiho namestila v1.8.0. Uporabite `@main`, Homebrew, Docker ali prenos izdaje. Za poti modulov Go preusmeritve ni.

Kaj je spremenilo imena in kako se obstoječe nastavitve prenesejo, je v [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
