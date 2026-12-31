<!-- description: Co slibuje sémantické verzování Delistd: konfigurace, CLI, data a formáty, které se v rámci hlavní verze nerozbijí. -->

# Stabilita a verzování

Delistd se řídí [sémantickým verzováním](https://semver.org/). Změna, která by mohla rozbít funkční nastavení, vyžaduje novou hlavní verzi; nové funkce přicházejí v podverzích (minor) a opravy a aktualizace seznamu zprostředkovatelů v záplatových verzích (patch).

Tato stránka definuje, co se považuje za „funkční nastavení“.

## Stabilní: v rámci hlavní verze se nerozbije

- **`config.yaml`**: každý klíč ve schématu v [configuration.md](configuration.md#every-key) a [commands.md](commands.md#configuration), včetně `social.*`, `inbox.account_replies` a `options.no_local_law`. Konfigurace, která funguje na 4.0, se na každé 4.x dál načítá a chová stejně. Nové klíče jsou volitelné a výchozí je staré chování; jedním takovým doplňkovým klíčem je `inbox.auth_server_id`. Starší formáty se stále načítají a při dalším uložení se přepíšou do současné podoby:
  - `email.provider` se už nečte; při dalším uložení zmizí
  - `smtp.use_tls` lze nastavit explicitně
  - odstraněné klíče jako `pipeline.auto_confirm` se ignorují
- **Příkazy a příznaky CLI** zobrazené `delistd --help` a `delistd <command> --help`:
  - Názvy, argumenty a význam zůstávají stejné.
  - Návratové kódy: 0 znamená úspěch a nenulový selhání. Dva příznaky je používají záměrně: `delistd update --check` skončí s 1, když je k dispozici aktualizace, a `audit-brokers --fail-on-dead` skončí nenulově, když je zprostředkovatel mrtvý. `fill` a `confirm` skončí nenulově, když selhala každá položka běhu, a `delistd update` skončí nenulově, když odmítne seznam, ve kterém více než 20 % záznamů změnilo e-mail, `opt_out_url`, domény webu nebo id (`--force` jej použije).
  - Vyřazený příznak dál funguje, s varováním o zastarání, až do další hlavní verze. (`monitor --once` byl vyřazen v 1.x a odstraněn ve 2.0; `auto --once` je jiný, aktuální příznak.)
- **`history.db`**: aktualizace se při prvním spuštění migrují automaticky bez ručního kroku. Sloupce se pouze přidávají; takovými doplňky jsou `broker_responses.reviewed`, `broker_responses.unverified` a `removal_requests.minimal` (0 u řádků z doby před jeho zavedením). Návrat na starší verzi po aktualizaci není podporován.
- **Formát `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` a volitelná `countries`, `language` a `search_url`): `delistd update` na jakémkoli vydání 3.x stáhne aktuální seznam z `main`, takže formát může získat jen volitelná pole. Hodnota `id` odpovídá `[A-Za-z0-9][A-Za-z0-9._-]*` (dodávané jsou malými písmeny); název souboru konceptu a snímku obrazovky pro id s velkými písmeny je id převedené na malá písmena plus krátký hash. Vaše vlastní seznamy `options.broker_file` zůstávají platné. `delistd update` instaluje pouze podepsaná vydání seznamů; s `--url` přijme i nepodepsaný soubor `brokers.yaml` podle vašeho výběru.
- **Názvy polí `delistd export --format json`**: pole mohou přibývat, nikdy se nepřejmenují ani neodeberou. Nástroje zpracovávající zprávu s důkazy se na ně mohou spolehnout. Verze 1.3 přidala `pipeline_set_by` a odpověď i hodnotu pipeline `no_data_held`; každá žádost nese `minimal` (zda byl dopis odeslán s `minimal_details`; false u starších řádků); nástroje, které data čtou, by měly ignorovat hodnoty, které neznají.
- **`delistd mcp`**: názvy nástrojů, jejich argumenty a výsledky a podpříkazy `approve`/`pending`. Mohou přibýt nové nástroje, volitelné argumenty a pole výsledků.

## Nepokryto: může se změnit v jakémkoli vydání

- Webové rozhraní: jeho stránky, trasy, koncové body HTMX a rozvržení. Je to místní rozhraní, ne API.
- Čitelný výstup CLI: tabulky, emoji a formulace. Pro cokoli strojově čteného použijte `export --format json`.
- Znění šablon žádostí o výmaz a stížností, jejich překladů a přeložený text webového rozhraní. Zlepšuje se, jak nás odpovědi zprostředkovatelů učí, co funguje.
- Obsah seznamů zprostředkovatelů, `data/social.yaml` (kontrolní seznam pro smazání účtů), `data/authorities.yaml` a předvoleb poskytovatelů pošty v nastavení. Předvolby jen předvyplňují pole, takže změněná předvolba nikdy nezmění uloženou konfiguraci.
- Skryté příkazy, například `guides`, generátor stránek webu projektu.
- Balíčky Go pod `internal/`. Delistd je program, ne knihovna.

## Odebráno ve verzi 4.0

[upgrading-to-4.0.md](upgrading-to-4.0.md) uvádí, co verze 4.0 odebrala a co je třeba změnit.

## Přejmenování Eraser → Delistd

Projekt byl ve verzi 2.3 přejmenován z Eraser na Delistd. Všechny staré názvy fungovaly po celou řadu 2.x. Verze 3.0 odstranila příkaz `eraser`, proměnné prostředí `ERASER_*` a značku obrazu `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) uvádí, co změnit. Zůstávají dvě přesměrování: `eraser.drumandbytes.dev` na `delistd.dev` (s ponechanou cestou) a cask Homebrew `eraser`, který tap přejmenovává na `delistd`.

Stará cesta modulu Go `github.com/drumandbytes/eraser/cmd/eraser@latest` pro 2.x nikdy nefungovala (Go ignoruje značky v2+ bez přípony modulu `/v2`) a pod starou cestou tiše instalovala v1.8.0. Použijte `@main`, Homebrew, Docker nebo stažení vydání. Pro cesty modulů Go přesměrování neexistuje.

Co změnilo názvy a jak se stávající nastavení přenášejí, je v [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
