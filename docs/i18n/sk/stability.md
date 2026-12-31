<!-- description: Čo sľubuje sémantické verziovanie Delistd v 1.x: konfigurácia, CLI, dáta a rozhranie API, ktoré sa medzi vedľajšími vydaniami nezmenia. -->

# Stabilita a verziovanie

Delistd sa riadi [sémantickým verziovaním](https://semver.org/). Zmena, ktorá by mohla pokaziť funkčné nastavenie, vyžaduje novú hlavnú verziu; nové funkcie prichádzajú vo vedľajších verziách a opravy a aktualizácie zoznamu sprostredkovateľov v záplatových verziách.

Táto stránka definuje, čo sa považuje za „funkčné nastavenie“.

## Stabilné: nezmení sa v rámci hlavnej verzie

- **`config.yaml`**: každý kľúč v schéme v [configuration.md](configuration.md#every-key) a [commands.md](commands.md#konfigurácia), vrátane `social.*`, `inbox.account_replies` a `options.no_local_law`. Konfigurácia, ktorá funguje na 3.0, sa naďalej načítava a správa rovnako v každej verzii 3.x. Nové kľúče sú voliteľné a predvolene zachovávajú staré správanie; jedným takým pridaným kľúčom je `inbox.auth_server_id`. Staršie formáty sa stále načítajú a pri ďalšom uložení sa prepíšu do aktuálneho tvaru:
  - formáty 1.x sa migrujú pri prvom načítaní (originál sa ponechá ako `config.yaml.1x.bak`): blok `profile:` na najvyššej úrovni spred 0.11 sa stane `profiles: [{id: default}]` a `country` vo forme voľného textu sa zmení na kód ISO
  - `email.provider` sa už nečíta; pri ďalšom uložení zmizne
  - `smtp.use_tls` sa dá nastaviť explicitne
  - odstránené kľúče, napríklad `pipeline.auto_confirm`, sa ignorujú
- **Príkazy a prepínače CLI** zobrazené cez `delistd --help` a `delistd <command> --help`:
  - Názvy, argumenty a význam zostávajú rovnaké.
  - Návratové kódy: 0 znamená úspech a nenulový zlyhanie. Dva prepínače ich využívajú zámerne: `delistd update --check` skončí s 1, keď je dostupná aktualizácia, a `audit-brokers --fail-on-dead` skončí nenulovým kódom, keď je sprostredkovateľ mŕtvy. `fill` a `confirm` skončia s nenulovým kódom, keď zlyhala každá položka behu, a `delistd update` skončí s nenulovým kódom, keď odmietne zoznam, v ktorom viac ako 20 % záznamov zmenilo e-mail, `opt_out_url`, doménu webu alebo id (`--force` ho použije).
  - Vyradený prepínač naďalej funguje, s upozornením na zastaranie, až do ďalšej hlavnej verzie. (`monitor --once` bol vyradený v 1.x a odstránený v 2.0; `auto --once` je iný, aktuálny prepínač.)
- **`history.db`**: aktualizácie sa pri prvom spustení migrujú automaticky bez ručného kroku. Stĺpce sa iba pridávajú; takými prírastkami sú `broker_responses.reviewed`, `broker_responses.unverified` a `removal_requests.minimal` (0 pri riadkoch spred jeho zavedenia). Návrat na staršiu verziu po aktualizácii nie je podporovaný.
- **Formát `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` a voliteľné `countries`, `language` a `search_url`): `delistd update` v ktorejkoľvek verzii 3.x stiahne aktuálny zoznam z `main`, takže formát môže získať len voliteľné polia. Každé `id` zodpovedá vzoru `[A-Za-z0-9][A-Za-z0-9._-]*` (dodávané sú písané malými písmenami); názov súboru konceptu a snímky obrazovky pre id s veľkými písmenami je id malými písmenami plus krátky hash. Vaše vlastné zoznamy `options.broker_file` zostávajú platné.
- **Názvy polí `delistd export --format json`**: polia sa môžu pridávať, nikdy premenovať ani odstraňovať. Nástroje spracúvajúce správu s dôkazmi sa na ne môžu spoľahnúť. Verzia 1.3 pridala `pipeline_set_by` a odpoveď a hodnotu pipeline `no_data_held`; každá žiadosť nesie `minimal` (či bol list odoslaný s `minimal_details`; false pri starších riadkoch); nástroje, ktoré výstup čítajú, by mali ignorovať hodnoty, ktoré nepoznajú.

## Nepokryté: môže sa zmeniť v ktorejkoľvek verzii

- Webové rozhranie: jeho stránky, trasy, koncové body HTMX a rozloženie. Je to lokálne rozhranie, nie API.
- Ľudsky čitateľný výstup CLI: tabuľky, emoji a formulácie. Na čokoľvek strojovo čítané použite `export --format json`.
- Formulácie šablón žiadostí o odstránenie a sťažností, ich preklady a preložený text webového rozhrania. Zlepšujú sa podľa toho, čo nás naučia odpovede sprostredkovateľov.
- `delistd mcp` (server MCP, názvy a argumenty jeho nástrojov a jeho podpríkazy `approve`/`pending`). Je experimentálny a mimo záruky stability, kým sa sem nepovýši.
- Obsah zoznamov sprostredkovateľov, `data/social.yaml` (kontrolný zoznam zmazania účtov), `data/authorities.yaml` a predvolieb poskytovateľov pošty pri nastavení. Predvoľby len predvyplňujú polia, takže zmenená predvoľba nikdy nezmení uloženú konfiguráciu.
- Skryté príkazy, napríklad `guides`, generátor stránok webu projektu.
- Balíky Go v `internal/`. Delistd je program, nie knižnica.

## Čo zaniká v Delistd 4.0

V 3.x to stále funguje. Delistd o každej položke vypíše poznámku, a to iba vtedy, keď sa týka Vášho nastavenia (stránka Nastavenia zobrazuje aj prvú a tretiu). Nastavenie, ktoré je už aktuálne, nevidí nič.

- **`global` popri iných regiónoch** v `options.regions` alebo `--region`, napríklad `[eu, global]`. Dnes `global` spôsobí, že zoznam zodpovedá všetkým sprostredkovateľom. V 4.0 to prestane platiť, takže `[eu, global]` sa bude správať ako `[eu]`. Samotné `[global]` vyberie iba globálnych sprostredkovateľov. Odstráňte `global`, ak ste mali na mysli iba EÚ; globálni sprostredkovatelia sú už zahrnutí pre každú sadu regiónov a prázdny zoznam stále znamená všetkých.
- **Konfiguračné súbory 1.x a starý názov Eraser.** 4.0 prestane konvertovať `config.yaml` z verzie 1.x (každé načítanie v 3.x to už robí a ponechá `config.yaml.1x.bak`), prestane čítať heslo k e-mailu zapečatené starým kľúčom `eraser/config-secret/v1` a prestane rozpoznávať plán operačného systému nainštalovaný pod názvom Eraser. Načítanie v 3.x takéto heslo samo znova uloží pod aktuálnym kľúčom; ak sa to nedá (konfigurácia len na čítanie alebo chránená prístupovou frázou), zadajte heslo znova v Nastaveniach alebo pomocou `delistd init`. Starý plán nahraďte príkazom `delistd schedule install`.
- **Dátový adresár `~/.eraser`.** 4.0 hľadá iba v `~/.delistd`. Ak poznámka hovorí, že Vaše dáta sú v `~/.eraser`, spustite `mv ~/.eraser ~/.delistd`.
- **Staré názvy príkazov.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. Staré názvy robia to isté, kým ich 4.0 neodstráni; zmeňte ich vo svojich skriptoch. `audit-brokers` a `validate-brokers` nezmiznú: iba sa už nezobrazujú v `--help`.

## Premenovanie Eraser → Delistd

Projekt bol v 2.3 premenovaný z Eraser na Delistd. Každý starý názov fungoval počas celej 2.x. Verzia 3.0 odstránila príkaz `eraser`, premenné prostredia `ERASER_*` a značku obrazu `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) uvádza, čo zmeniť. Zostávajú dve presmerovania: `eraser.drumandbytes.dev` na `delistd.dev` (cesta sa zachová) a cask Homebrew `eraser`, ktorý tap premenúva na `delistd`.

Pôvodná cesta modulu Go `github.com/drumandbytes/eraser/cmd/eraser@latest` nikdy nefungovala pre 2.x (Go ignoruje značky v2+ bez prípony modulu `/v2`) a pod starou cestou potichu nainštalovala v1.8.0. Použite `@main`, Homebrew, Docker alebo stiahnutie vydania. Pre cesty modulov Go neexistuje presmerovanie.

Čo sa premenovalo a ako sa existujúce nastavenia prenesú, je v [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
