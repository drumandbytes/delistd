<!-- description: Mitä Delistdin semanttinen versiointi lupaa pääversion sisällä: asetukset, komentorivi, data ja tiedostomuodot, jotka eivät rikkoudu. -->

# Vakaus ja versiointi

Delistd noudattaa [semanttista versiointia](https://semver.org/). Muutos, joka voisi rikkoa toimivan käyttöönoton, vaatii uuden pääversion; uudet ominaisuudet tulevat pienissä versioissa (minor) ja korjaukset sekä tietovälittäjälistan päivitykset paikkausversioissa (patch).

Tämä sivu määrittelee, mitä "toimivalla käyttöönotolla" tarkoitetaan.

## Vakaa: ei rikkoudu pääversion sisällä

- **`config.yaml`**: jokainen avain skeemassa kohdissa [configuration.md](configuration.md#every-key) ja [commands.md](commands.md#configuration), mukaan lukien `social.*`, `inbox.account_replies` ja `options.no_local_law`. Versiossa 3.0 toimiva asetustiedosto latautuu ja toimii samoin jokaisessa 3.x-versiossa. Uudet avaimet ovat valinnaisia ja käyttäytyvät oletuksena kuten ennen; `inbox.auth_server_id` on yksi tällainen lisäävä avain. Vanhemmat muodot latautuvat yhä ja kirjoitetaan uudelleen nykyiseen muotoon seuraavassa tallennuksessa:
  - 1.x-muodot migroidaan ensimmäisellä latauksella (alkuperäinen säilytetään nimellä `config.yaml.1x.bak`): ennen versiota 0.11 käytetty ylätason `profile:`-lohko muuttuu muotoon `profiles: [{id: default}]`, ja vapaatekstinen `country` muuttuu ISO-koodiksi
  - `email.provider`-kenttää ei enää lueta; se putoaa pois seuraavassa tallennuksessa
  - `smtp.use_tls` voidaan asettaa eksplisiittisesti
  - poistetut avaimet, kuten `pipeline.auto_confirm`, ohitetaan
- **Komentorivin komennot ja liput**, jotka `delistd --help` ja `delistd <command> --help` näyttävät:
  - Nimet, argumentit ja merkitys pysyvät samoina.
  - Poistumiskoodit: 0 tarkoittaa onnistumista ja nollasta poikkeava epäonnistumista. Kaksi lippua käyttää niitä tarkoituksella: `delistd update --check` poistuu koodilla 1, kun päivitys on saatavilla, ja `audit-brokers --fail-on-dead` poistuu nollasta poikkeavalla koodilla, kun välittäjä on kuollut. `fill` ja `confirm` poistuvat nollasta poikkeavalla koodilla, kun ajon jokainen kohde epäonnistui, ja `delistd update` poistuu nollasta poikkeavalla koodilla, kun se hylkää listan, jossa yli 20 % merkinnöistä on vaihtanut sähköpostiosoitteensa, `opt_out_url`-osoitteensa, verkkosivustonsa verkkotunnuksen tai id:nsä (`--force` ottaa sen käyttöön).
  - Käytöstä poistettu lippu toimii edelleen, varoituksella käytöstä poistosta, seuraavaan pääversioon asti. (`monitor --once` poistettiin käytöstä 1.x:ssä ja kokonaan versiossa 2.0; `auto --once` on eri, nykyinen lippu.)
- **`history.db`**: päivitykset migroituvat automaattisesti ensimmäisellä ajolla ilman manuaalista vaihetta. Sarakkeita vain lisätään; `broker_responses.reviewed`, `broker_responses.unverified` ja `removal_requests.minimal` (0 riveillä, jotka ovat ajalta ennen saraketta) ovat tällaisia lisäyksiä. Paluuta vanhempaan versioon päivityksen jälkeen ei tueta.
- **`brokers.yaml`-muoto** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` sekä valinnaiset `countries`, `language` ja `search_url`): `delistd update` millä tahansa 3.x-julkaisulla hakee nykyisen listan haarasta `main`, joten muoto voi vain saada valinnaisia kenttiä. `id` noudattaa muotoa `[A-Za-z0-9][A-Za-z0-9._-]*` (mukana toimitetut ovat pienaakkosin); isoja kirjaimia sisältävän id:n luonnos- ja näyttökuvatiedoston nimi on pienaakkosiksi muutettu id ja lyhyt tiiviste. Omat `options.broker_file` -listasi pysyvät päteviä.
- **`delistd export --format json`** -kenttien nimet: kenttiä voidaan lisätä, mutta ei koskaan nimetä uudelleen tai poistaa. Todisteraporttia käsittelevät työkalut voivat luottaa niihin. Versio 1.3 lisäsi `pipeline_set_by`-kentän sekä `no_data_held`-vastauksen ja pipeline-arvon; jokaisessa pyynnössä on `minimal` (lähetettiinkö kirje asetuksella `minimal_details`; vanhemmilla riveillä false); tietojen käyttäjien tulee ohittaa arvot, joita ne eivät tunne.

## Ei katettu: voi muuttua missä tahansa julkaisussa

- Verkkokäyttöliittymä: sen sivut, reitit, HTMX-päätepisteet ja asettelu. Se on paikallinen käyttöliittymä, ei rajapinta.
- Ihmisluettava komentorivitulostus: taulukot, emojit ja sanamuoto. Käytä `export --format json` kaikkeen koneluettavaan.
- Poistopyyntö- ja valituskirjeiden sekä niiden käännösten sanamuoto sekä verkkokäyttöliittymän käännetty teksti. Sitä parannetaan sitä mukaa, kun välittäjien vastaukset opettavat, mikä toimii.
- `delistd mcp` (MCP-palvelin, sen työkalujen nimet ja argumentit sekä sen `approve`/`pending`-aliskomennot). Se on kokeellinen ja vakaussopimuksen ulkopuolella, kunnes se nostetaan tänne.
- Välittäjälistojen, tiedoston `data/social.yaml` (tilinpoiston tarkistuslista) ja tiedoston `data/authorities.yaml` sisältö sekä käyttöönoton sähköpostipalveluntarjoajien esiasetukset. Esiasetukset vain esitäyttävät kenttiä, joten muuttunut esiasetus ei koskaan muuta tallennettua asetustiedostoa.
- Piilotetut komennot, kuten `guides`, projektin verkkosivuston sivugeneraattori.
- Go-paketit hakemiston `internal/` alla. Delistd on ohjelma, ei kirjasto.

## Poistuu Delistd 4.0:ssa

Nämä toimivat vielä 3.x-versioissa. Delistd tulostaa jokaisesta huomautuksen, ja vain silloin, kun se koskee käyttöönottoanne (Asetukset-sivu näyttää myös ensimmäisen ja kolmannen). Ajan tasalla oleva käyttöönotto ei näe mitään.

- **`global` muiden alueiden rinnalla** kohdassa `options.regions` tai `--region`, esimerkiksi `[eu, global]`. Nykyisin `global` saa luettelon vastaamaan kaikkia tietovälittäjiä. Versiossa 4.0 se ei enää tee niin, joten `[eu, global]` toimii kuten `[eu]`. Pelkkä `[global]` valitsee vain globaalit tietovälittäjät. Poistakaa `global`, jos tarkoititte vain EU:ta; globaalit tietovälittäjät sisältyvät jo mihin tahansa aluevalintaan, ja tyhjä luettelo tarkoittaa edelleen kaikkia.
- **1.x-asetustiedostot ja vanha Eraser-nimi.** Versio 4.0 lopettaa 1.x-tiedoston `config.yaml` muuntamisen (jokainen 3.x-lataus tekee sen jo ja säilyttää tiedoston `config.yaml.1x.bak`), lopettaa vanhalla avaimella `eraser/config-secret/v1` suojatun sähköpostisalasanan lukemisen ja lopettaa Eraser-nimellä asennetun käyttöjärjestelmän ajastuksen tunnistamisen. 3.x-lataus tallentaa tällaisen salasanan itse uudelleen nykyisellä avaimella; jos se ei onnistu (vain luku -tilassa tai tunnuslauseella suojattu asetustiedosto), syöttäkää salasana uudelleen Asetuksissa tai komennolla `delistd init`. Korvatkaa vanha ajastus komennolla `delistd schedule install`.
- **Datakansio `~/.eraser`.** Versio 4.0 etsii vain kansiosta `~/.delistd`. Jos huomautus kertoo tietojenne olevan kansiossa `~/.eraser`, suorittakaa `mv ~/.eraser ~/.delistd`.
- **Komentojen vanhat nimet.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. Vanhat nimet toimivat samoin, kunnes 4.0 poistaa ne; vaihtakaa ne skripteihinne. `audit-brokers` ja `validate-brokers` eivät poistu: niitä ei vain enää näytetä `--help`-tulosteessa.

## Eraser → Delistd -uudelleennimeäminen

Projekti nimettiin uudelleen Eraserista Delistdiksi versiossa 2.3. Jokainen vanha nimi toimi edelleen koko 2.x:n ajan. Versio 3.0 poisti komennon `eraser`, ympäristömuuttujat `ERASER_*` ja image-tagin `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) listaa, mitä muuttaa. Kaksi uudelleenohjausta säilyy: `eraser.drumandbytes.dev` osoitteeseen `delistd.dev` (polku säilyy) ja Homebrew-cask `eraser`, jonka tap nimeää uudelleen muotoon `delistd`.

Vanha Go-moduulipolku `github.com/drumandbytes/eraser/cmd/eraser@latest` ei koskaan toiminut 2.x:lle (Go ohittaa v2+-tagit ilman `/v2`-moduulipäätettä) ja vanhan polun alla se asensi hiljaisesti version v1.8.0. Käytä `@main`, Homebrew'ta, Dockeria tai julkaisulatausta. Go-moduulipoluille ei ole uudelleenohjausta.

Mitkä nimet muuttuivat ja miten olemassa olevat käyttöönotot siirtyvät, on kohdassa [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
