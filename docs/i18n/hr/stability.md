<!-- description: Što Delistdovo semantičko verzioniranje obećava unutar jedne glavne verzije: konfiguracija, CLI, history.db, brokers.yaml i izvoz u JSON-u neće se slomiti. -->

# Stabilnost i verzioniranje

Delistd slijedi [semantičko verzioniranje](https://semver.org/). Promjena koja bi mogla slomiti postojeće postavljanje traži novu glavnu verziju; nove značajke dolaze u manjim verzijama, a ispravci i ažuriranja popisa posrednika u zakrpnim verzijama.

Ova stranica definira što se smatra "postojećim postavljanjem".

## Stabilno: neće se slomiti unutar glavne verzije

- **`config.yaml`**: svaki ključ u shemi u [configuration.md](configuration.md#every-key) i [commands.md](commands.md#konfiguracija), uključujući `social.*`, `inbox.account_replies` i `options.no_local_law`. Konfiguracija koja radi na 3.0 nastavlja se učitavati i ponašati jednako na svakoj 3.x. Novi ključevi su neobavezni i zadano zadržavaju staro ponašanje; `inbox.auth_server_id` jedan je takav dodani ključ. Stariji formati i dalje se učitavaju i prepisuju u trenutačni oblik pri sljedećem spremanju:
  - formati 1.x migriraju se pri prvom učitavanju (original se čuva kao `config.yaml.1x.bak`): vrhnji blok `profile:` iz razdoblja prije 0.11 postaje `profiles: [{id: default}]`, a `country` u slobodnom tekstu postaje ISO kôd
  - `email.provider` se više ne čita; ispada pri sljedećem spremanju
  - `smtp.use_tls` može se postaviti izričito
  - `options.english_copy` (neobavezan popis, dodan naknadno): ako ga nema ili je prazan, pisma ostaju kao prije, samo na lokalnom jeziku
  - uklonjeni ključevi poput `pipeline.auto_confirm` se zanemaruju
- **CLI naredbe i zastavice** koje prikazuju `delistd --help` i `delistd <command> --help`:
  - Nazivi, argumenti i značenje ostaju isti.
  - Izlazni kodovi: 0 znači uspjeh, a vrijednost različita od nule neuspjeh. Dvije zastavice koriste ih namjerno: `delistd update --check` izlazi s 1 kad je dostupno ažuriranje, a `audit-brokers --fail-on-dead` izlazi s vrijednošću različitom od nule kad je posrednik mrtav. `fill` i `confirm` izlaze s vrijednošću različitom od nule kad je svaka stavka u pokretanju propala, a `delistd update` izlazi s vrijednošću različitom od nule kad odbije popis u kojem je više od 20 % unosa promijenilo e-adresu, `opt_out_url`, domene web-stranice ili id (`--force` ga primjenjuje).
  - Povučena zastavica nastavlja raditi, uz upozorenje o zastarjelosti, do sljedeće glavne verzije. (`monitor --once` povučena je u 1.x i uklonjena u 2.0; `auto --once` je druga, trenutačna zastavica.)
- **`history.db`**: nadogradnje se migriraju automatski pri prvom pokretanju bez ručnog koraka. Stupci se samo dodaju; `broker_responses.reviewed`, `broker_responses.unverified` i `removal_requests.minimal` (0 za retke nastale prije nego što je stupac postojao) takvi su dodaci. Vraćanje na stariju verziju nakon nadogradnje nije podržano.
- **Format `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` te neobavezni `countries`, `language` i `search_url`): `delistd update` na bilo kojem izdanju 3.x dohvaća trenutačni popis iz `main`, pa format smije dobiti samo neobavezna polja. `id` odgovara izrazu `[A-Za-z0-9][A-Za-z0-9._-]*` (isporučeni su napisani malim slovima); naziv datoteke nacrta i snimke zaslona za id s velikim slovima jest id malim slovima uz kratki hash. Vaši vlastiti popisi `options.broker_file` ostaju valjani.
- **Nazivi polja `delistd export --format json`**: polja se mogu dodavati, nikad preimenovati ni uklanjati. Alati koji obrađuju izvješće s dokazima mogu se osloniti na njih. Verzija 1.3 dodala je `pipeline_set_by` te odgovor i vrijednost postupka `no_data_held`; svaki zahtjev nosi `minimal` (je li pismo poslano uz `minimal_details`; false za starije retke); potrošači bi trebali zanemariti vrijednosti koje ne poznaju.

## Nije obuhvaćeno: može se promijeniti u bilo kojem izdanju

- Web-sučelje: njegove stranice, rute, HTMX krajnje točke i izgled. To je lokalno sučelje, a ne API.
- CLI izlaz čitljiv ljudima: tablice, emoji i formulacije. Za sve što čita stroj upotrijebite `export --format json`.
- Formulacije pisama zahtjeva za uklanjanje i pritužbi te njihovih prijevoda, kao i prevedeni tekst web-sučelja. Poboljšavaju se kako nas odgovori posrednika uče što djeluje.
- `delistd mcp` (MCP poslužitelj, nazivi i argumenti njegovih alata te podnaredbe `approve`/`pending`). Eksperimentalan je i izvan ugovora o stabilnosti dok se ovdje ne promakne.
- Sadržaj popisa posrednika, datoteke `data/social.yaml` (kontrolni popis za brisanje računa), datoteke `data/authorities.yaml` i unaprijed zadanih postavki pružatelja e-pošte pri postavljanju. Unaprijed zadane postavke samo predpopunjavaju polja, pa promijenjena postavka nikad ne mijenja spremljenu konfiguraciju.
- Skrivene naredbe, poput `guides`, generatora stranica projektne web-stranice.
- Go paketi pod `internal/`. Delistd je program, a ne biblioteka.

## Uklanja se u Delistdu 4.0

Ovo i dalje radi u 3.x. Delistd ispisuje napomenu o svakoj stavci, i to samo kada se odnosi na vaše postavljanje (stranica Postavke prikazuje i prvu i treću). Postavljanje koje je već ažurno ne vidi ništa.

- **`global` uz druge regije** u `options.regions` ili `--region`, na primjer `[eu, global]`. Danas `global` čini da popis obuhvaća sve posrednike. U 4.0 to više ne čini, pa se `[eu, global]` ponaša kao `[eu]`. Sam `[global]` odabire samo globalne posrednike. Uklonite `global` ako ste mislili samo na EU; globalni posrednici već su uključeni za bilo koji skup regija, a prazan popis i dalje znači sve.
- **Konfiguracijske datoteke 1.x i stari naziv Eraser.** 4.0 prestaje pretvarati `config.yaml` iz 1.x (svako učitavanje u 3.x to već radi i čuva `config.yaml.1x.bak`), prestaje čitati lozinku e-pošte zapečaćenu starim ključem `eraser/config-secret/v1` i prestaje prepoznavati raspored operacijskog sustava instaliran pod nazivom Eraser. Učitavanje u 3.x samo ponovno sprema takvu lozinku pod trenutačnim ključem; ako to ne uspije (konfiguracija samo za čitanje ili zaštićena zaporkom), ponovno unesite lozinku u Postavkama ili naredbom `delistd init`. Stari raspored zamijenite naredbom `delistd schedule install`.
- **Direktorij podataka `~/.eraser`.** 4.0 traži samo u `~/.delistd`. Ako napomena kaže da su vaši podaci u `~/.eraser`, pokrenite `mv ~/.eraser ~/.delistd`.
- **Stari nazivi naredbi.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. Stari nazivi rade isto dok ih 4.0 ne ukloni; promijenite ih u svojim skriptama. `audit-brokers` i `validate-brokers` ne nestaju: samo se više ne prikazuju u `--help`.

## Preimenovanje Eraser → Delistd

Projekt je preimenovan iz Eraser u Delistd u verziji 2.3. Svako staro ime nastavilo je raditi kroz 2.x. Verzija 3.0 uklonila je naredbu `eraser`, varijable okoline `ERASER_*` i oznaku slike `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) navodi što treba promijeniti. Ostala su dva preusmjeravanja: `eraser.drumandbytes.dev` na `delistd.dev` (putanja se čuva) i Homebrew cask `eraser`, koji tap preimenuje u `delistd`.

Stara putanja Go modula `github.com/drumandbytes/eraser/cmd/eraser@latest` nikad nije radila za 2.x (Go zanemaruje oznake v2+ bez sufiksa modula `/v2`) i pod starom je putanjom tiho instalirala v1.8.0. Upotrijebite `@main`, Homebrew, Docker ili preuzimanje izdanja. Za putanje Go modula nema preusmjeravanja.

Što je promijenilo nazive i kako se postojeća postavljanja prenose opisano je u [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
