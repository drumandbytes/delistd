<!-- description: Vsak ukaz, zastavica in ključ config.yaml v Delistdu: pošiljanje zahtev za izbris, spremljanje poštnega predala in zagon lokalnega spletnega vmesnika. -->

# Ukazi in konfiguracija

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Ukazi

Vsak ukaz razen `profile`, `add-broker` in `list-brokers` sprejme globalno zastavico `--profile <id>`; pri enem profilu jo izpustite, ko je profilov več, pa je obvezna ([multi-profile.md](multi-profile.md)). Globalni sta tudi `--config <path>` in `--brokers <path>`.

| Ukaz | Kaj počne |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Spletni vmesnik (kar zažene dvoklik na binarno datoteko). `--listen` in `--allowed-hosts` sta za vsebnike in lokalna omrežja ([docker.md](docker.md)) |
| `init` | Interaktivna nastavitev konfiguracije |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Pošlje zahteve za izbris; `--manual` vodi skozi seznam, tako da vsako pošljete sami |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Izriše e-pošto na stdout ali eno datoteko `.eml` na posrednika |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Zabeleži ročno poslano zahtevo |
| `monitor [--days 7] [--watch] [--reclassify]` | Pregleda predal za odgovore; `--reclassify` znova požene klasifikator nad vsakim shranjenim odgovorom |
| `status [--limit 50]` / `pipeline` | Zgodovina in statistika; kateri posredniki potrebujejo nadaljnje ukrepanje |
| `confirm` / `fill` | Klikne potrditvene povezave iz e-pošte posrednikov; izpolni obrazce za odjavo z brskalnikom. `DELISTD_CHROME_URL=http://host:9222` se poveže z obstoječim Chromom ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Poročilo o dokazih za pritožbo pri organu za varstvo podatkov ali noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Pripravi po eno pritožbo po 77. členu GDPR za vsakega upravljavca, ki je zamudil rok (ali za navedene), v jeziku organa (24 jezikov; `--lang en` vsili angleščino). Besedilne datoteke, način 0600; samo organi po GDPR/UK GDPR |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Seznam posrednikov, brez tistih, ki obravnavajo le druge države kot vaš profil |
| `add-broker` | Doda vašega posrednika |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Popravi zapis, ko se je e-pošta vrnila; poišče in počisti naslove, ki so se vrnili |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Preverjanje delovanja MX in spletne strani; `--fix` počisti mrtve e-poštne domene |
| `validate-brokers [file]` | Strukturno preverjanje (id-ji, imena, regije, e-poštni naslovi, URL-ji; neničelna izhodna koda ob težavi); brez argumenta preveri oba vgrajena seznama |
| `update-brokers [--check]` | Prenese najnovejši seznam (pogojno; zapiše `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Cikel brez nadzora: pošlje, kar je na vrsti, za vsak profil, nato pregleda predale |
| `schedule install\|remove\|status` | Poskrbi, da launchd ali systemd na vsakih 6 ur zažene `auto --once` |
| `passphrase set\|clear` | Dodatna ključavnica za shranjena poštna gesla ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Poimenovani profili |
| `oauth login [--client-id ID] [--email ADDRESS]` | Prijava v Outlook.com s kodo naprave in shranitev kot račun za pošiljanje in predal ([outlook.md](outlook.md)); zahteva obstoječo konfiguracijo. Uporablja Delistdovo skupno Microsoftovo aplikacijo, razen če `--client-id`, `client_id` v konfiguraciji ali `DELISTD_OAUTH_CLIENT_ID` določa drugače |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Lokalni strežnik MCP prek stdio (eksperimentalno); odobri ali prikaže skupine agenta ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Vzdrževalec: zapiše podatke, iz katerih spletna stran gradi strani z vodniki |

**Seznam posrednikov.** Vgrajen je v binarno datoteko. Za `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` in `serve` je vrstni red: `--brokers <path>`, nato `options.broker_file`, nato `options.broker_list: verified` (manjši seznam iz registrov, `data/brokers-verified.yaml`), nato `~/.delistd/brokers.yaml` (iz `update-brokers`), nato vgrajeni polni seznam. `send --list full|verified` preglasi `options.broker_list` za en zagon. Drugi ukazi (`audit-brokers`, `guides`, `list-brokers`) vedno uporabljajo polni seznam. `add-broker` in `cleanup-bounces` urejata `./data/brokers.yaml` v izvorni kopiji (ali datoteko `--brokers`); nameščena kopija zapiše vaše vnose v `~/.delistd/brokers.local.yaml`, združene čez seznam, ki je v uporabi (isti id: vaš zmaga), in jih `update-brokers` nikoli ne spremeni. Nameščen `cleanup-bounces --remove` (in Clear v spletnem vmesniku) zabeleži le naslov, ki se je vrnil, v `~/.delistd/dead-emails.yaml`: vsak posrednik, katerega trenutna e-pošta je na njem, se naloži s počiščeno e-pošto in datirano opombo, ostalo v vnosu pa še naprej sledi posodobitvam seznama; če poznejši seznam posredniku da nov naslov, se uporabi novi. Starejše različice so kopirale celoten počiščen vnos v `brokers.local.yaml`; nalaganje seznama takšne nedotaknjene kopije pretvori v vnose `dead-emails.yaml`, vse, kar ste uredili, pa pusti pri miru.

**Zastavice za izbiro.** `--region` in `--category` se ponavljata ali sprejmeta vejice pri `send`, `draft`, `mark-sent`, `list-brokers` in `audit-brokers` (vrednosti znotraj zastavice so ALI, med zastavicami IN); `send` sprejme tudi `--broker` in `--exclude`. `--status eligible` (privzeto) pomeni nikoli poslano, spodletelo ali zadnji uspeh vsaj 25 dni nazaj.

**Avtomatizacija.** `auto --once` požene en cikel; brez tega `auto` v ospredju teče v zanki vsakih `--every` (najmanj 1 h) in noče začeti, medtem ko je nameščeno delo operacijskega sistema. `schedule install` zapiše agenta launchd (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, izpis v `auto.log` ob konfiguraciji) ali uporabniški časovnik systemd (`delistd-auto.timer`, izpis v dnevniku), ki ob 00:07, 06:07, 12:07 in 18:07 zažene `auto --once --config <abs path>`; zamujeni termini stečejo ob prebuditvi. Je na vsakih 6 ur in ne dnevno, ker je `daily_send_limit` drseče 24-urno okno: zagon natanko 24 ur pozneje bi omejitev še našel porabljeno. Vsi načini si delijo `auto.lock` v mapi s konfiguracijo, tako da se cikli nikoli ne prekrivajo, in zadnji rezultat zapišejo v `auto-state.json` (prikaže ga `schedule status`).

Kartica Settings → Automation v spletnem vmesniku naredi isto brez terminala: namesti ali odstrani delo operacijskega sistema, vklopi urnik v aplikaciji (`schedule.enabled`: dokler je `serve` odprt, na vsakih 6 ur kot podproces požene `auto --once`) ali takoj požene cikel. Zajema vse profile. »Send all« zavrne, medtem ko cikel drži ključavnico, delo, ki ga je zaustavila dnevna omejitev in se nadaljuje ob zagonu, pa preskoči posrednike, poslane po zaustavitvi.

**Ustreznice v spletnem vmesniku.** `export` je History → Export evidence; `complaint` je History → Complaint letters (.zip, ista jezikovna pravila); `mark-bounced` je povezava »bounced?« ob statusu Sent na strani Brokers; `update-brokers` je Settings → Broker List (znova naloži tudi seznam v zagnanem strežniku); `add-broker` je Brokers → + Add broker. Vzdrževanje skupnega seznama (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) in avtomatizacija brskalnika (`fill`, `confirm`) ostajata samo v CLI. Celotna preslikava: [ui-cli-parity.md](ui-cli-parity.md).

## Konfiguracija

`delistd mcp` si deli konfiguracijo, seznam posrednikov, profile in zgodovino s spletnim vmesnikom; skupine se začnejo šele po vaši odobritvi ([mcp.md](mcp.md)). Je eksperimentalen in zunaj pogodbe o stabilnosti ([stability.md](stability.md)).

Uporabniška konfiguracija je shranjena v `~/.delistd/config.yaml` (celotno shemo glejte v `config.example.yaml`). Ključni razdelki:

- `profiles`: en vnos na osebo: `id` (stalen, shranjen v zgodovini, `default` za tistega, ki ga ustvari `delistd init`) + ime/naslov/e-pošta + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` za ujetje zapisov, indeksiranih pod starimi identitetami (urejljivo v `delistd init` / `delistd profile edit` in na spletnem obrazcu profila, eno na vrstico). Vsak vnos lahko nastavi lasten `mail.email`/`mail.inbox`, da pošilja/spremlja prek namenskega računa namesto skupnih blokov spodaj; glejte [multi-profile.md](multi-profile.md). `passphrase_protected` (najvišja raven) nastavi `delistd passphrase set` in označi poštna gesla kot zaščitena z geslom. `country` je koda ISO 3166-1 alpha-2 (`init` in spletni obrazec sprejmeta ime in shranita kodo). Konfiguracija 1.x (blok `profile:` na najvišji ravni, država v prostem besedilu, `email.provider`) se ob prvem nalaganju preseli, original pa se shrani s počiščenimi gesli
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS je privzeto vklopljen: vrata 465 = implicitni TLS, katera koli druga vrata = obvezni STARTTLS; `use_tls: false` se sprejme samo brez uporabniškega imena (lokalni posredniški strežnik). Gostitelji loopback (Proton Mail Bridge) preskočijo preverjanje certifikata. `provider:` je neobvezen (sprejet je samo `smtp`). Prednastavitve so v `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic` ali `custom`, da uporabite lastno besedilo `custom_template`: predloga Go z vgrajenimi polji, neobvezna prva vrstica `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (pot do vašega seznama), `regions`, `excluded_brokers`, `excluded_categories` (preskoči vse posrednike v kategoriji, npr. `requires-id`), `send_mode` (`manual` = Delistd nikoli ne pošilja; izriše z `draft` / `send --manual`, zabeleži z `mark-sent`; blok `email:` ni potreben)
- `email.smtp` / `inbox` sprejmeta tudi `auth: oauth2` in `client_id` za Outlook.com, ki ju zapiše `delistd oauth login` (osveževalni žeton je shranjen, šifriran, v `password`). Glejte [outlook.md](outlook.md)
- `inbox`: nastavitve IMAP (`provider` = id prednastavitve, ki izpolni `server`/`port`, ali jih nastavite neposredno; 993 = TLS, druga vrata = STARTTLS), za `monitor`/`pipeline`/pregled predala v spletnem vmesniku. Privzeto skupen vsem profilom, ki ne nastavijo lastne preglasitve `mail.inbox` (glejte [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` v enem zagonu pregleda vsak ločen predal, pregled/ponovni pregled v spletnem vmesniku samo predal aktivnega profila
- `pipeline`: nastavitve avtomatizacije brskalnika za `fill`
- `schedule`: `enabled: true` poskrbi, da zagnan `delistd serve` na vsakih 6 ur požene samodejni cikel (rezerva v aplikaciji, kadar delo OS iz `schedule install` ni nastavljeno; ignorirano, ko je). Nastavi se tudi na kartici Settings → Automation v spletnem vmesniku
