<!-- description: Kaikki Delistdin komennot, liput ja config.yaml-avaimet: poistopyyntöjen lähettäminen, postilaatikon seuranta ja paikallisen verkkokäyttöliittymän ajaminen. -->

# Komennot ja asetukset

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Komennot

Jokainen komento paitsi `profile`, `add-broker` ja `list-brokers` hyväksyy globaalin `--profile <id>` -lipun; jätä se pois, kun profiileja on yksi, ja se on pakollinen, kun niitä on useita ([multi-profile.md](multi-profile.md)). Myös `--config <path>` ja `--brokers <path>` ovat globaaleja.

| Komento | Mitä se tekee |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Verkkokäyttöliittymä (sen suorittaa binäärin kaksoisnapsautus). `--listen` ja `--allowed-hosts` on tarkoitettu konteille ja lähiverkoille ([docker.md](docker.md)) |
| `init` | Interaktiivinen asetusten määritys |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Lähettää poistopyynnöt; `--manual` käy listan läpi, jotta lähetät jokaisen itse |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Muodostaa sähköpostit vakiotulosteeseen tai yhtenä `.eml`-tiedostona välittäjää kohti |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Kirjaa käsin lähetetyn pyynnön |
| `monitor [--days 7] [--watch] [--reclassify]` | Skannaa postilaatikon vastausten varalta; `--reclassify` ajaa luokittelijan uudelleen kaikille tallennetuille vastauksille |
| `status [--limit 50]` / `pipeline` | Historia ja tilastot; mitkä välittäjät vaativat jatkotoimia |
| `confirm` / `fill` | Napsauttaa välittäjien sähköposteissa olevia vahvistuslinkkejä; täyttää opt-out-lomakkeet selaimella. `DELISTD_CHROME_URL=http://host:9222` liittyy olemassa olevaan Chromeen ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Todisteraportti tietosuojaviranomaiselle tai noyb:lle tehtävää valitusta varten |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Laatii yhden GDPR:n 77 artiklan mukaisen valituksen jokaisesta määräajan ylittäneestä rekisterinpitäjästä (tai nimetyistä) viranomaisen kielellä (24 kieltä; `--lang en` pakottaa englannin). Tekstitiedostoja, tila 0600; vain GDPR:n/UK GDPR:n viranomaiset |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Välittäjälista, josta on jätetty pois välittäjät, jotka käsittelevät vain muita maita kuin profiilisi maata |
| `add-broker` | Lisää oma välittäjä |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Korjaa kirjanpito, kun sähköposti palautui; etsii ja tyhjentää palautuvat osoitteet |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | MX- ja verkkosivuston toimivuustarkistus; `--fix` tyhjentää kuolleet sähköpostidomainit |
| `validate-brokers [file]` | Rakennetarkistus (id:t, nimet, alueet, sähköpostit, URL:t; nollasta poikkeava poistumiskoodi ongelmasta); ilman argumenttia tarkistaa molemmat sisäänrakennetut listat |
| `update-brokers [--check]` | Hakee uusimman listan (ehdollinen; kirjoittaa tiedoston `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Valvomaton kierros: lähettää kaiken erääntyvän jokaiselle profiilille ja skannaa sitten postilaatikot |
| `schedule install\|remove\|status` | Antaa launchd:n tai systemd:n ajaa `auto --once` kuuden tunnin välein |
| `passphrase set\|clear` | Lisäportti tallennetuille sähköpostisalasanoille ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Nimetyt profiilit |
| `oauth login [--client-id ID] [--email ADDRESS]` | Kirjautuu Outlook.comiin laitekoodilla ja tallentaa sen lähetys- ja postilaatikkotiliksi ([outlook.md](outlook.md)); vaatii olemassa olevan config-tiedoston. Käyttää Delistdin yhteistä Microsoft-sovellusta, ellei `--client-id`, config-tiedoston `client_id` tai `DELISTD_OAUTH_CLIENT_ID` muuta määrää |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Paikallinen MCP-palvelin stdio:n yli (kokeellinen); hyväksyy tai listaa agentin erät ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Ylläpitäjälle: kirjoittaa datan, josta verkkosivusto rakentaa opassivunsa |

**Välittäjälista.** Se on upotettu binääriin. Komennoille `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` ja `serve` järjestys on: `--brokers <path>`, sitten `options.broker_file`, sitten `options.broker_list: verified` (pienempi rekistereistä koottu lista, `data/brokers-verified.yaml`), sitten `~/.delistd/brokers.yaml` (komennosta `update-brokers`), sitten upotettu täysi lista. `send --list full|verified` ohittaa `options.broker_list` -asetuksen yhdeksi ajokerraksi. Muut komennot (`audit-brokers`, `guides`, `list-brokers`) käyttävät aina täyttä listaa. `add-broker` ja `cleanup-bounces` muokkaavat tiedostoa `./data/brokers.yaml` lähdekoodin tarkistuskopiossa (tai `--brokers`-tiedostoa); asennettu kopio kirjoittaa omat merkintäsi tiedostoon `~/.delistd/brokers.local.yaml`, joka yhdistetään käytössä olevan listan päälle (sama id: sinun voittaa) eikä `update-brokers` koske siihen koskaan. Asennettu `cleanup-bounces --remove` (ja verkkokäyttöliittymän Clear) kirjaa vain palautuneen osoitteen tiedostoon `~/.delistd/dead-emails.yaml`: jokainen välittäjä, jonka nykyinen sähköposti on siinä, latautuu tyhjennetyllä sähköpostilla ja päivätyllä huomautuksella, ja muu merkintä seuraa listapäivityksiä edelleen; jos myöhempi lista antaa välittäjälle uuden osoitteen, käytetään uutta. Vanhemmat versiot kopioivat koko tyhjennetyn merkinnän tiedostoon `brokers.local.yaml`; listan lataus muuttaa tällaiset koskemattomat kopiot `dead-emails.yaml`-merkinnöiksi ja jättää kaiken muokkaamasi rauhaan.

**Valintaliput.** `--region` ja `--category` toistuvat tai ottavat pilkkuerotetut arvot komennoilla `send`, `draft`, `mark-sent`, `list-brokers` ja `audit-brokers` (arvot TAI-yhdistetään lipun sisällä, JA-yhdistetään lippujen kesken); `send` ottaa myös `--broker` ja `--exclude`. `--status eligible` (oletus) tarkoittaa: ei koskaan lähetetty, epäonnistunut tai viimeisin onnistuminen vähintään 25 päivää sitten.

**Automaatio.** `auto --once` ajaa yhden kierroksen; ilman sitä `auto` toistuu etualalla `--every`-välein (vähintään 1h) ja kieltäytyy käynnistymästä, kun käyttöjärjestelmän työ on asennettu. `schedule install` kirjoittaa launchd-agentin (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, tuloste tiedostoon `auto.log` asetustiedoston viereen) tai systemd-käyttäjäajastimen (`delistd-auto.timer`, tuloste lokiin journal), joka ajaa `auto --once --config <abs path>` kello 00:07, 06:07, 12:07 ja 18:07; väliin jääneet ajot suoritetaan herätessä. Se on kuuden tunnin välein, ei päivittäin, koska `daily_send_limit` on liukuva 24 tunnin ikkuna: tasan 24 tuntia myöhemmin tehtävä ajo löytäisi rajan yhä täynnä. Kaikki tilat jakavat tiedoston `auto.lock` asetuskansiossa, joten kierrokset eivät koskaan mene päällekkäin, ja kirjoittavat viimeisen tuloksen tiedostoon `auto-state.json` (näkyy komennolla `schedule status`).

Verkkokäyttöliittymän Settings → Automation -kortti tekee saman ilman päätettä: asenna tai poista käyttöjärjestelmän työ, ota käyttöön sovelluksen sisäinen ajastin (`schedule.enabled`: kun `serve` on auki, se ajaa `auto --once` lapsiprosessina kuuden tunnin välein) tai aja kierros heti. Se kattaa jokaisen profiilin. "Send all" kieltäytyy, kun kierros pitää lukkoa, ja päivärajan pysäyttämä ja käynnistyksessä jatkettu työ ohittaa välittäjät, joille on lähetetty sen pysähtymisen jälkeen.

**Verkkokäyttöliittymän vastineet.** `export` on History → Export evidence; `complaint` on History → Complaint letters (.zip, samat kielisäännöt); `mark-bounced` on Brokers-sivun Sent-tilan vieressä oleva "bounced?"-linkki; `update-brokers` on Settings → Broker List (se lataa myös käynnissä olevan palvelimen listan uudelleen); `add-broker` on Brokers → + Add broker. Jaetun listan ylläpito (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) ja selainautomaatio (`fill`, `confirm`) pysyvät vain komentorivillä. Täydellinen vastaavuus: [ui-cli-parity.md](ui-cli-parity.md).

## Asetukset

`delistd mcp` jakaa verkkokäyttöliittymän asetukset, välittäjälistan, profiilit ja historian; erät alkavat vasta, kun hyväksyt ne ([mcp.md](mcp.md)). Se on kokeellinen ja vakaussopimuksen ulkopuolella ([stability.md](stability.md)).

Käyttäjän asetukset tallennetaan tiedostoon `~/.delistd/config.yaml` (koko skeema tiedostossa `config.example.yaml`). Keskeiset osiot:

- `profiles`: yksi merkintä henkilöä kohti: `id` (vakaa, tallennetaan historiaan, `default` sille, jonka `delistd init` luo) + nimi/osoite/sähköposti + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` vanhoilla henkilöllisyyksillä indeksoitujen tietueiden löytämiseksi (muokattavissa komennoilla `delistd init` / `delistd profile edit` ja verkon profiililomakkeella, yksi per rivi). Jokainen merkintä voi asettaa oman `mail.email`/`mail.inbox` -asetuksensa lähettämään/seuraamaan erillisen tilin kautta alla olevien yhteisten lohkojen sijaan; katso [multi-profile.md](multi-profile.md). `passphrase_protected` (ylätaso) asetetaan komennolla `delistd passphrase set`, ja se merkitsee sähköpostisalasanat salalauseella suojatuiksi. `country` on ISO 3166-1 alpha-2 -koodi (`init` ja verkkolomake hyväksyvät nimen ja tallentavat koodin). 1.x-asetustiedosto (ylätason `profile:`-lohko, vapaatekstinen maa, `email.provider`) migroidaan ensimmäisellä latauksella, ja alkuperäinen tallennetaan salasanat tyhjennettyinä
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS on oletuksena päällä: portti 465 = implisiittinen TLS, mikä tahansa muu portti = pakollinen STARTTLS; `use_tls: false` hyväksytään vain ilman käyttäjänimeä (paikallinen välityspalvelin). Loopback-isännät (Proton Mail Bridge) ohittavat varmenteen tarkistuksen. `provider:` on valinnainen (vain `smtp` hyväksytään). Asennuksen esiasetukset ovat tiedostossa `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic` tai `custom` oman `custom_template`-tekstisi käyttämiseksi: Go-pohja sisäänrakennetuilla kentillä, valinnainen ensimmäinen rivi `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (polku omaan listaasi), `regions`, `excluded_brokers`, `excluded_categories` (ohittaa jokaisen kategorian välittäjän, esim. `requires-id`), `send_mode` (`manual` = Delistd ei koskaan lähetä; muodosta komennoilla `draft` / `send --manual`, kirjaa komennolla `mark-sent`; `email:`-lohkoa ei tarvita)
- `email.smtp` / `inbox` ottavat Outlook.comille myös `auth: oauth2` ja `client_id`, jotka kirjoittaa `delistd oauth login` (päivitystunnus säilytetään salattuna kentässä `password`). Katso [outlook.md](outlook.md)
- `inbox`: IMAP-asetukset (`provider` = esiasetuksen id, joka täyttää `server`/`port`, tai aseta ne suoraan; 993 = TLS, muut portit = STARTTLS), komennoille `monitor`/`pipeline`/verkkokäyttöliittymän postilaatikkoskannaukselle. Jaettu oletuksena jokaisen profiilin kesken, joka ei aseta omaa `mail.inbox`-ohitusta (katso [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` skannaa jokaisen erillisen postilaatikon yhdellä ajolla, verkkokäyttöliittymän skannaus/uudelleenskannaus vain aktiivisen profiilin omaa
- `pipeline`: selainautomaation asetukset komennolle `fill`
- `schedule`: `enabled: true` saa käynnissä olevan `delistd serve` -prosessin ajamaan automaattisen kierroksen kuuden tunnin välein (sovelluksen sisäinen varavaihtoehto, kun komennon `schedule install` käyttöjärjestelmätyötä ei ole asennettu; ohitetaan, kun se on). Asetettavissa myös verkkokäyttöliittymän Settings → Automation -kortista
