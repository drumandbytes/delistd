<!-- description: Co obiecuje wersjonowanie semantyczne Delistd: konfiguracja, CLI, dane i formaty, które nie zmienią się w sposób łamiący zgodność w ramach jednej wersji major. -->

# Stabilność i wersjonowanie

Delistd stosuje [wersjonowanie semantyczne](https://semver.org/). Zmiana, która mogłaby zepsuć działającą konfigurację, wymaga nowej wersji major; nowe funkcje trafiają do wersji minor, a poprawki i aktualizacje listy brokerów do wersji patch.

Ta strona definiuje, co oznacza „działająca konfiguracja”.

## Stabilne: nie zmieni się w ramach wersji major

- **`config.yaml`**: każdy klucz ze schematu w [configuration.md](configuration.md#every-key) oraz [commands.md](commands.md#configuration), w tym `social.*`, `inbox.account_replies` i `options.no_local_law`. Konfiguracja, która działa w 3.0, nadal się wczytuje i zachowuje tak samo w każdej wersji 3.x. Nowe klucze są opcjonalne i domyślnie zachowują dawne działanie; jednym z takich dodanych kluczy jest `inbox.auth_server_id`. Starsze formaty nadal się wczytują i są przepisywane w bieżącym kształcie przy następnym zapisie:
  - formaty 1.x są migrowane przy pierwszym wczytaniu (oryginał jest zachowywany jako `config.yaml.1x.bak`): blok `profile:` z najwyższego poziomu sprzed 0.11 staje się `profiles: [{id: default}]`, a dowolny tekst w `country` staje się kodem ISO
  - `email.provider` nie jest już odczytywane; znika przy następnym zapisie
  - `smtp.use_tls` można ustawić jawnie
  - usunięte klucze, takie jak `pipeline.auto_confirm`, są ignorowane
- **Polecenia i flagi CLI** pokazywane przez `delistd --help` i `delistd <command> --help`:
  - Nazwy, argumenty i znaczenie pozostają takie same.
  - Kody wyjścia: 0 oznacza sukces, a niezerowy oznacza niepowodzenie. Dwie flagi używają ich celowo: `delistd update --check` kończy z kodem 1, gdy dostępna jest aktualizacja, a `audit-brokers --fail-on-dead` kończy z kodem niezerowym, gdy broker jest martwy. `fill` i `confirm` kończą z kodem niezerowym, gdy nie powiódł się żaden element przebiegu, a `delistd update` kończy z kodem niezerowym, gdy odrzuca listę, w której ponad 20% wpisów zmieniło adres e-mail, `opt_out_url`, domeny stron lub id (`--force` ją stosuje).
  - Wycofana flaga nadal działa, z ostrzeżeniem o wycofaniu, do następnej wersji major. (`monitor --once` wycofano w 1.x i usunięto w 2.0; `auto --once` to inna, aktualna flaga.)
- **`history.db`**: aktualizacje migrują automatycznie przy pierwszym uruchomieniu bez ręcznego kroku. Kolumny są wyłącznie dodawane; takimi dodatkami są `broker_responses.reviewed`, `broker_responses.unverified` i `removal_requests.minimal` (0 dla wierszy sprzed jej wprowadzenia). Powrót do starszej wersji po aktualizacji nie jest obsługiwany.
- **Format `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` oraz opcjonalne `countries`, `language` i `search_url`): `delistd update` w dowolnym wydaniu 3.x pobiera bieżącą listę z `main`, więc format może jedynie zyskiwać opcjonalne pola. `id` pasuje do `[A-Za-z0-9][A-Za-z0-9._-]*` (identyfikatory dostarczane z programem są pisane małymi literami); nazwa pliku wersji roboczej i zrzutu ekranu dla id z wielkimi literami to id zapisane małymi literami z dodanym krótkim skrótem (hash). Własne listy `options.broker_file` pozostają ważne.
- **Nazwy pól w `delistd export --format json`**: pola można dodawać, ale nigdy zmieniać ich nazw ani usuwać. Narzędzia przetwarzające raport z dowodami mogą na nich polegać. W 1.3 dodano `pipeline_set_by` oraz odpowiedź i wartość pipeline `no_data_held`; każdy wniosek ma pole `minimal` (czy pismo wysłano z `minimal_details`; false dla starszych wierszy); konsumenci powinni ignorować wartości, których nie znają.

## Nieobjęte: może się zmienić w dowolnym wydaniu

- Interfejs webowy: jego strony, trasy, endpointy HTMX i układ. To interfejs lokalny, a nie API.
- Czytelne dla człowieka wyjście CLI: tabele, emoji i sformułowania. Do wszystkiego, co czytają maszyny, należy używać `export --format json`.
- Sformułowania pism z wnioskiem o usunięcie danych i pism skargowych oraz ich tłumaczenia, a także przetłumaczone teksty interfejsu webowego. Są ulepszane, w miarę jak odpowiedzi brokerów uczą nas, co działa.
- `delistd mcp` (serwer MCP, nazwy jego narzędzi i argumenty oraz podpolecenia `approve`/`pending`). Jest eksperymentalny i poza kontraktem stabilności, dopóki nie zostanie tu uwzględniony.
- Zawartość list brokerów, `data/social.yaml` (lista kontrolna usuwania kont), `data/authorities.yaml` i presetów dostawców poczty w konfiguracji. Presety jedynie wstępnie wypełniają pola, więc zmieniony preset nigdy nie zmienia zapisanej konfiguracji.
- Ukryte polecenia, takie jak `guides`, generator stron witryny projektu.
- Pakiety Go w `internal/`. Delistd jest programem, a nie biblioteką.

## Zniknie w Delistd 4.0

Te elementy nadal działają w 3.x. Delistd wypisuje uwagę o każdym z nich, i to tylko wtedy, gdy dotyczy Państwa konfiguracji (strona Ustawienia pokazuje także pierwszy i trzeci). Konfiguracja, która jest już aktualna, nie zobaczy niczego.

- **`global` obok innych regionów** w `options.regions` lub `--region`, na przykład `[eu, global]`. Obecnie `global` sprawia, że lista pasuje do każdego brokera. W 4.0 przestaje to robić, więc `[eu, global]` zachowuje się jak `[eu]`. Samo `[global]` wybiera tylko brokerów globalnych. Usuńcie Państwo `global`, jeśli chodziło tylko o UE; brokerzy globalni są już uwzględnieni przy każdym zestawie regionów, a pusta lista nadal oznacza wszystkich.
- **Pliki konfiguracji 1.x i dawna nazwa Eraser.** 4.0 przestaje konwertować `config.yaml` w formacie 1.x (każde wczytanie w 3.x już to robi i zachowuje `config.yaml.1x.bak`), przestaje odczytywać hasło poczty zapieczętowane starym kluczem `eraser/config-secret/v1` i przestaje wykrywać harmonogram systemu zainstalowany pod nazwą Eraser. Wczytanie w 3.x samo zapisuje takie hasło ponownie pod bieżącym kluczem; jeśli się nie da (konfiguracja tylko do odczytu lub chroniona frazą hasła), wpiszcie Państwo hasło ponownie w Ustawieniach lub przez `delistd init`. Stary harmonogram zastąpcie poleceniem `delistd schedule install`.
- **Katalog danych `~/.eraser`.** 4.0 szuka tylko w `~/.delistd`. Jeśli uwaga mówi, że Państwa dane są w `~/.eraser`, uruchomcie Państwo `mv ~/.eraser ~/.delistd`.
- **Stare nazwy poleceń.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. Stare nazwy działają tak samo, dopóki 4.0 ich nie usunie; proszę zmienić je w swoich skryptach. `audit-brokers` i `validate-brokers` nie znikają: po prostu nie są już pokazywane w `--help`.

## Zmiana nazwy Eraser → Delistd

Projekt zmienił nazwę z Eraser na Delistd w 2.3. Wszystkie stare nazwy działały przez całe 2.x. W 3.0 usunięto polecenie `eraser`, zmienne środowiskowe `ERASER_*` oraz tag obrazu `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) wymienia, co zmienić. Pozostają dwa przekierowania: `eraser.drumandbytes.dev` do `delistd.dev` (ze ścieżką zachowaną) oraz cask Homebrew `eraser`, który tap przemianowuje na `delistd`.

Dawna ścieżka modułu Go `github.com/drumandbytes/eraser/cmd/eraser@latest` nigdy nie działała dla 2.x (Go ignoruje tagi v2+ bez sufiksu modułu `/v2`), a pod starą ścieżką po cichu instalowała v1.8.0. Należy użyć `@main`, Homebrew, Dockera lub pobrania wydania. Dla ścieżek modułów Go nie ma przekierowania.

Jakie nazwy się zmieniły i jak istniejące konfiguracje je przenoszą, opisano w [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
