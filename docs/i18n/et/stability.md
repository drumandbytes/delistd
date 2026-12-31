<!-- description: Mida Delistdi semantiline versioonimine lubab: seadistuse, CLI, andmete ja API pind, mis ei lähe põhiversiooni sees katki. -->

# Stabiilsus ja versioonimine

Delistd järgib [semantilist versioonimist](https://semver.org/). Muudatus, mis võib toimiva seadistuse katki teha, vajab uut põhiversiooni; uued funktsioonid tulevad väiksemates versioonides ning parandused ja vahendajate nimekirja uuendused paikade versioonides.

See leht defineerib, mida loetakse "toimivaks seadistuseks".

## Stabiilne: ei lähe põhiversiooni sees katki

- **`config.yaml`**: iga võti skeemis lehtedel [configuration.md](configuration.md#every-key) ja [commands.md](commands.md#seadistus), sealhulgas `social.*`, `inbox.account_replies` ja `options.no_local_law`. Seadistus, mis töötab 4.0-s, laadib ja käitub samamoodi igas 4.x-s. Uued võtmed on valikulised ja vaikimisi vana käitumisega; `inbox.auth_server_id` on üks selline lisanduv võti. Vanemad vormingud laaditakse endiselt ja kirjutatakse järgmisel salvestamisel ümber praegusesse kujusse:
  - `email.provider` ei loeta enam; see langeb järgmisel salvestamisel välja
  - `smtp.use_tls` saab määrata selgesõnaliselt
  - eemaldatud võtmed, nagu `pipeline.auto_confirm`, ignoreeritakse
- **CLI käsud ja lipud**, mida näitavad `delistd --help` ja `delistd <command> --help`:
  - Nimed, argumendid ja tähendus jäävad samaks.
  - Väljumiskoodid: 0 tähendab edu ja nullist erinev tähendab ebaõnnestumist. Kaks lippu kasutavad neid tahtlikult: `delistd update --check` väljub koodiga 1, kui uuendus on saadaval, ja `audit-brokers --fail-on-dead` väljub nullist erineva koodiga, kui vahendaja on surnud. `fill` ja `confirm` väljuvad nullist erineva koodiga, kui kõik käivituse kirjed ebaõnnestusid, ning `delistd update` väljub nullist erineva koodiga, kui see keeldub nimekirjast, milles üle 20 % kirjetest muutis e-posti aadressi, `opt_out_url`-i, veebisaidi domeeni või id-d (`--force` rakendab selle).
  - Pensionile saadetud lipp töötab edasi, deprekeerimishoiatusega, kuni järgmise põhiversioonini. (`monitor --once` saadeti pensionile 1.x-s ja eemaldati 2.0-s; `auto --once` on teine, praegune lipp.)
- **`history.db`**: uuendused migreeruvad esimesel käivitusel automaatselt ilma käsitsi sammuta. Veerge ainult lisatakse; `broker_responses.reviewed`, `broker_responses.unverified` ja `removal_requests.minimal` (0 ridadel, mis pärinevad ajast enne selle olemasolu) on sellised lisandused. Vanemale versioonile tagasipöördumine pärast uuendust ei ole toetatud.
- **`brokers.yaml` formaat** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` ning valikulised `countries`, `language` ja `search_url`): `delistd update` mis tahes 3.x väljalaskel toob praeguse nimekirja harust `main`, seega võib formaat ainult lisada valikulisi välju. `id` vastab mustrile `[A-Za-z0-9][A-Za-z0-9._-]*` (kaasasolevad on väiketähtedega); suurtähti sisaldava id mustandi ja ekraanipildi failinimi on väiketäheline id koos lühikese räsiga. Teie enda `options.broker_file` nimekirjad jäävad kehtima. `delistd update` paigaldab ainult nimekirjade allkirjastatud väljalaskeid; lipuga `--url` võtab see vastu ka Teie valitud allkirjastamata faili `brokers.yaml`.
- **`delistd export --format json`** väljanimed: välju võib lisada, kunagi ei nimetata ümber ega eemaldata. Tööriistad, mis tõenditearuannet töötlevad, võivad neile loota. 1.3 lisas `pipeline_set_by` ning vastuse ja töövoo väärtuse `no_data_held`; iga taotlus kannab välja `minimal` (kas kiri saadeti sättega `minimal_details`; vanematel ridadel false); tarbijad peaksid ignoreerima väärtusi, mida nad ei tunne.
- **`delistd mcp`**: tööriistade nimed, argumendid ja tulemused ning alamkäsud `approve`/`pending`. Lisanduda võib uusi tööriistu, valikulisi argumente ja tulemuse välju.

## Ei kuulu katte alla: võib muutuda igas väljalaskes

- Veebiliides: selle lehed, marsruudid, HTMX lõpp-punktid ja paigutus. See on kohalik liides, mitte API.
- Inimloetav CLI väljund: tabelid, emoji ja sõnastus. Kõige jaoks, mida masin loeb, kasutage `export --format json`.
- Kustutamistaotluse ja kaebuse kirjade ning nende tõlgete sõnastus ning veebiliidese tõlgitud tekst. Seda parandatakse, kui vahendajate vastused õpetavad, mis toimib.
- Vahendajate nimekirjade, faili `data/social.yaml` (konto kustutamise kontrollnimekiri), faili `data/authorities.yaml` ja seadistuses olevate e-posti pakkujate eelseadete sisu. Eelseaded ainult eeltäidavad välju, seega muudetud eelseade ei muuda kunagi salvestatud seadistust.
- Peidetud käsud, nagu `guides`, projekti veebisaidi lehtede generaator.
- Go paketid kataloogi `internal/` all. Delistd on programm, mitte teek.

## Eemaldatud versioonis 4.0

[upgrading-to-4.0.md](upgrading-to-4.0.md) loetleb, mida 4.0 eemaldas ja mida tuleb muuta.

## Ümbernimetamine Eraser → Delistd

Projekt nimetati 2.3-s Eraserist ümber Delistdiks. Iga vana nimi töötas edasi kogu 2.x vältel. 3.0 eemaldas käsu `eraser`, keskkonnamuutujad `ERASER_*` ja pildi sildi `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) loetleb, mida muuta. Alles on kaks ümbersuunamist: `eraser.drumandbytes.dev` aadressile `delistd.dev` (tee säilitatud) ja Homebrew cask `eraser`, mille tap nimetab ümber `delistd`-iks.

Vana Go mooduli tee `github.com/drumandbytes/eraser/cmd/eraser@latest` ei töötanud 2.x puhul kunagi (Go ignoreerib v2+ silte ilma `/v2` mooduli sufiksita) ja vana tee all installis see vaikselt v1.8.0. Kasutage `@main`, Homebrew'd, Dockerit või väljalaske allalaadimist. Go mooduli teede jaoks ümbersuunamist ei ole.

Mis nimed muutusid ja kuidas olemasolevad seadistused üle kanduvad, on lehel [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
