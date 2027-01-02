<!-- description: Mitä Delistdin semanttinen versiointi lupaa pääversion sisällä: asetukset, komentorivi, data ja tiedostomuodot, jotka eivät rikkoudu. -->

# Vakaus ja versiointi

Delistd noudattaa [semanttista versiointia](https://semver.org/). Muutos, joka voisi rikkoa toimivan käyttöönoton, vaatii uuden pääversion; uudet ominaisuudet tulevat pienissä versioissa (minor) ja korjaukset sekä tietovälittäjälistan päivitykset paikkausversioissa (patch).

Tämä sivu määrittelee, mitä "toimivalla käyttöönotolla" tarkoitetaan.

## Vakaa: ei rikkoudu pääversion sisällä

- **`config.yaml`**: jokainen avain skeemassa kohdissa [configuration.md](configuration.md#every-key) ja [commands.md](commands.md#configuration), mukaan lukien `social.*`, `inbox.account_replies` ja `options.no_local_law`. Versiossa 4.0 toimiva asetustiedosto latautuu ja toimii samoin jokaisessa 4.x-versiossa. Uudet avaimet ovat valinnaisia ja käyttäytyvät oletuksena kuten ennen; `inbox.auth_server_id` on yksi tällainen lisäävä avain. Vanhemmat muodot latautuvat yhä ja kirjoitetaan uudelleen nykyiseen muotoon seuraavassa tallennuksessa:
  - `email.provider`-kenttää ei enää lueta; se putoaa pois seuraavassa tallennuksessa
  - `smtp.use_tls` voidaan asettaa eksplisiittisesti
  - poistetut avaimet, kuten `pipeline.auto_confirm`, ohitetaan
- **Komentorivin komennot ja liput**, jotka `delistd --help` ja `delistd <command> --help` näyttävät:
  - Nimet, argumentit ja merkitys pysyvät samoina.
  - Poistumiskoodit: 0 tarkoittaa onnistumista ja nollasta poikkeava epäonnistumista. Kaksi lippua käyttää niitä tarkoituksella: `delistd update --check` poistuu koodilla 1, kun päivitys on saatavilla, ja `audit-brokers --fail-on-dead` poistuu nollasta poikkeavalla koodilla, kun välittäjä on kuollut. `fill` ja `confirm` poistuvat nollasta poikkeavalla koodilla, kun ajon jokainen kohde epäonnistui, ja `delistd update` poistuu nollasta poikkeavalla koodilla, kun se hylkää listan, jossa yli 20 % merkinnöistä on vaihtanut sähköpostiosoitteensa, `opt_out_url`-osoitteensa, verkkosivustonsa verkkotunnuksen tai id:nsä (`--force` ottaa sen käyttöön).
  - Käytöstä poistettu lippu toimii edelleen, varoituksella käytöstä poistosta, seuraavaan pääversioon asti. (`monitor --once` poistettiin käytöstä 1.x:ssä ja kokonaan versiossa 2.0; `auto --once` on eri, nykyinen lippu.)
- **`history.db`**: päivitykset migroituvat automaattisesti ensimmäisellä ajolla ilman manuaalista vaihetta. Sarakkeita vain lisätään; `broker_responses.reviewed`, `broker_responses.unverified` ja `removal_requests.minimal` (0 riveillä, jotka ovat ajalta ennen saraketta) ovat tällaisia lisäyksiä. Paluuta vanhempaan versioon päivityksen jälkeen ei tueta.
- **`brokers.yaml`-muoto** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` sekä valinnaiset `countries`, `language` ja `search_url`): `delistd update` millä tahansa 3.x-julkaisulla hakee nykyisen listan haarasta `main`, joten muoto voi vain saada valinnaisia kenttiä. `id` noudattaa muotoa `[A-Za-z0-9][A-Za-z0-9._-]*` (mukana toimitetut ovat pienaakkosin); isoja kirjaimia sisältävän id:n luonnos- ja näyttökuvatiedoston nimi on pienaakkosiksi muutettu id ja lyhyt tiiviste. Omat `options.broker_file` -listanne pysyvät päteviä. `delistd update` asentaa vain luetteloiden allekirjoitettuja julkaisuja; valitsimella `--url` se hyväksyy myös valitsemanne allekirjoittamattoman `brokers.yaml`-tiedoston.
- **`delistd export --format json`** -kenttien nimet: kenttiä voidaan lisätä, mutta ei koskaan nimetä uudelleen tai poistaa. Todisteraporttia käsittelevät työkalut voivat luottaa niihin. Versio 1.3 lisäsi `pipeline_set_by`-kentän sekä `no_data_held`-vastauksen ja pipeline-arvon; jokaisessa pyynnössä on `minimal` (lähetettiinkö kirje asetuksella `minimal_details`; vanhemmilla riveillä false); tietojen käyttäjien tulee ohittaa arvot, joita ne eivät tunne.
- **`delistd mcp`**: työkalujen nimet, argumentit ja tulokset sekä `approve`/`pending`-aliskomennot. Uusia työkaluja, valinnaisia argumentteja ja tuloskenttiä voidaan lisätä.

## Ei katettu: voi muuttua missä tahansa julkaisussa

- Verkkokäyttöliittymä: sen sivut, reitit, HTMX-päätepisteet ja asettelu. Se on paikallinen käyttöliittymä, ei rajapinta.
- Ihmisluettava komentorivitulostus: taulukot, emojit ja sanamuoto. Käyttäkää `export --format json` kaikkeen koneluettavaan.
- Poistopyyntö- ja valituskirjeiden sekä niiden käännösten sanamuoto sekä verkkokäyttöliittymän käännetty teksti. Sitä parannetaan sitä mukaa, kun välittäjien vastaukset opettavat, mikä toimii.
- Välittäjälistojen, tiedoston `data/social.yaml` (tilinpoiston tarkistuslista) ja tiedoston `data/authorities.yaml` sisältö sekä käyttöönoton sähköpostipalveluntarjoajien esiasetukset. Esiasetukset vain esitäyttävät kenttiä, joten muuttunut esiasetus ei koskaan muuta tallennettua asetustiedostoa.
- Piilotetut komennot, kuten `guides`, projektin verkkosivuston sivugeneraattori.
- Go-paketit hakemiston `internal/` alla. Delistd on ohjelma, ei kirjasto.

## Poistettu versiossa 4.0

[upgrading-to-4.0.md](upgrading-to-4.0.md) kertoo, mitä 4.0 poisti ja mitä on muutettava.

## Eraser → Delistd -uudelleennimeäminen

Projekti nimettiin uudelleen Eraserista Delistdiksi versiossa 2.3. Jokainen vanha nimi toimi edelleen koko 2.x:n ajan. Versio 3.0 poisti komennon `eraser`, ympäristömuuttujat `ERASER_*` ja image-tagin `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) listaa, mitä muuttaa. Kaksi uudelleenohjausta säilyy: `eraser.drumandbytes.dev` osoitteeseen `delistd.dev` (polku säilyy) ja Homebrew-cask `eraser`, jonka tap nimeää uudelleen muotoon `delistd`.

Vanha Go-moduulipolku `github.com/drumandbytes/eraser/cmd/eraser@latest` ei koskaan toiminut 2.x:lle (Go ohittaa v2+-tagit ilman `/v2`-moduulipäätettä) ja vanhan polun alla se asensi hiljaisesti version v1.8.0. Käyttäkää `@main`, Homebrew'ta, Dockeria tai julkaisulatausta. Go-moduulipoluille ei ole uudelleenohjausta.

Mitkä nimet muuttuivat ja miten olemassa olevat käyttöönotot siirtyvät, on kohdassa [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
