<!-- description: Każde polecenie, flaga i klucz config.yaml w Delistd: wysyłanie wniosków o usunięcie danych, monitorowanie skrzynki odbiorczej i uruchamianie lokalnego interfejsu webowego. -->

# Polecenia i konfiguracja

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Polecenia

Każde polecenie poza `profile`, `add-broker` i `list-brokers` przyjmuje globalną flagę `--profile <id>`; przy jednym profilu można ją pominąć, a gdy profili jest kilka, jest wymagana ([multi-profile.md](multi-profile.md)). Globalne są także `--config <path>` i `--brokers <path>`.

| Polecenie | Co robi |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Interfejs webowy (to, co uruchamia dwukrotne kliknięcie pliku binarnego). `--listen` i `--allowed-hosts` służą do kontenerów i sieci LAN ([docker.md](docker.md)) |
| `init` | Interaktywna konfiguracja |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Wysyła wnioski o usunięcie danych; `--manual` prowadzi przez listę, aby każdy wysłać samodzielnie |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Renderuje wiadomości na standardowe wyjście lub do jednego pliku `.eml` na brokera |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Zapisuje wniosek wysłany ręcznie |
| `monitor [--days 7] [--watch] [--reclassify]` | Skanuje skrzynkę odbiorczą w poszukiwaniu odpowiedzi; `--reclassify` ponownie uruchamia klasyfikator na każdej zapisanej odpowiedzi |
| `status [--limit 50]` / `pipeline` | Historia i statystyki; którzy brokerzy wymagają dalszych działań |
| `confirm` / `fill` | Klika linki potwierdzające z wiadomości brokerów; wypełnia formularze rezygnacji za pomocą przeglądarki. `DELISTD_CHROME_URL=http://host:9222` łączy z istniejącą przeglądarką Chrome ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Raport z dowodami do skargi do organu ochrony danych lub noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Przygotowuje jedną skargę z art. 77 RODO na administratora, który przekroczył termin (lub na wskazanych), w języku organu nadzorczego (24 języki; `--lang en` wymusza angielski). Pliki tekstowe, tryb 0600; tylko organy RODO/UK GDPR |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Lista brokerów, bez tych, którzy obsługują wyłącznie inne kraje niż kraj Twojego profilu |
| `add-broker` | Dodaje własnego brokera |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Koryguje zapis, gdy wiadomość została zwrócona; znajduje i czyści adresy, na które wiadomości wracają |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Sprawdzenie MX i dostępności strony; `--fix` czyści martwe domeny e-mail |
| `validate-brokers [file]` | Kontrola strukturalna (identyfikatory, nazwy, regiony, adresy e-mail, URL-e; niezerowy kod wyjścia przy problemie); bez argumentu sprawdza obie wbudowane listy |
| `update-brokers [--check]` | Pobiera najnowszą listę (warunkowo; zapisuje `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Cykl bez nadzoru: wysyła to, co należy, dla każdego profilu, a potem skanuje skrzynki |
| `schedule install\|remove\|status` | Sprawia, że launchd lub systemd uruchamia `auto --once` co 6 godzin |
| `passphrase set\|clear` | Dodatkowa blokada haseł pocztowych przechowywanych lokalnie ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Nazwane profile |
| `oauth login [--client-id ID] [--email ADDRESS]` | Loguje do Outlook.com kodem urządzenia i zapisuje jako konto wysyłające i skrzynkę odbiorczą ([outlook.md](outlook.md)); wymaga istniejącej konfiguracji. Używa wspólnej aplikacji Microsoft Delistd, chyba że `--client-id`, `client_id` w konfiguracji lub `DELISTD_OAUTH_CLIENT_ID` wskazują inaczej |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Lokalny serwer MCP przez stdio (eksperymentalny); zatwierdza lub wyświetla partie agenta ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Dla maintainera: zapisuje dane, z których strona internetowa buduje strony poradników |

**Lista brokerów.** Jest wbudowana w plik binarny. Dla `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` i `serve` kolejność jest następująca: `--brokers <path>`, potem `options.broker_file`, potem `options.broker_list: verified` (mniejszy rejestr z zweryfikowanych źródeł, `data/brokers-verified.yaml`), potem `~/.delistd/brokers.yaml` (z `update-brokers`), a na końcu wbudowana pełna lista. `send --list full|verified` zastępuje `options.broker_list` na jedno uruchomienie. Inne polecenia (`audit-brokers`, `guides`, `list-brokers`) zawsze używają pełnej listy. `add-broker` i `cleanup-bounces` edytują `./data/brokers.yaml` w kopii źródeł (lub plik z `--brokers`); zainstalowana kopia zapisuje Twoje własne wpisy w `~/.delistd/brokers.local.yaml`, scalane z używaną listą (to samo id: wygrywa Twój wpis) i nigdy nie ruszane przez `update-brokers`. Zainstalowane `cleanup-bounces --remove` (oraz Clear w interfejsie webowym) zapisuje wyłącznie adres, na który wiadomość wróciła, w `~/.delistd/dead-emails.yaml`: każdy broker, którego bieżący e-mail się tam znajduje, ładuje się z wyczyszczonym adresem i datowaną notatką, a reszta wpisu nadal podąża za aktualizacjami listy; jeśli późniejsza lista poda dla tego brokera nowy adres, używany jest nowy. Starsze wersje kopiowały cały wyczyszczony wpis do `brokers.local.yaml`; wczytywanie listy zamienia takie nietknięte kopie we wpisy `dead-emails.yaml` i nie rusza niczego, co edytowałeś.

**Flagi wyboru.** `--region` i `--category` można powtarzać lub podawać po przecinku w `send`, `draft`, `mark-sent`, `list-brokers` i `audit-brokers` (wartości w obrębie jednej flagi łączy OR, a między flagami AND); `send` przyjmuje też `--broker` i `--exclude`. `--status eligible` (domyślnie) oznacza: nigdy nie wysłano, nieudane lub ostatnie udane wysłanie co najmniej 25 dni temu.

**Automatyzacja.** `auto --once` uruchamia jeden cykl; bez tej flagi `auto` działa w pętli co `--every` (minimum 1h) na pierwszym planie i odmawia startu, gdy zainstalowane jest zadanie systemowe. `schedule install` zapisuje agenta launchd (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, wyjście w `auto.log` obok konfiguracji) lub timer użytkownika systemd (`delistd-auto.timer`, wyjście w dzienniku journal), który uruchamia `auto --once --config <abs path>` o 00:07, 06:07, 12:07 i 18:07; pominięte terminy uruchamiają się po wybudzeniu. Dzieje się to co 6 godzin, a nie raz dziennie, ponieważ `daily_send_limit` to kroczące okno 24h: uruchomienie dokładnie 24h później zastałoby limit nadal wykorzystany. Wszystkie tryby współdzielą `auto.lock` w katalogu konfiguracji, więc cykle nigdy się nie nakładają, i zapisują ostatni wynik w `auto-state.json` (pokazywanym przez `schedule status`).

Karta Settings → Automation w interfejsie webowym robi to samo bez terminala: instaluje lub usuwa zadanie systemowe, włącza wbudowany harmonogram (`schedule.enabled`: gdy `serve` jest otwarty, uruchamia `auto --once` jako proces potomny co 6 godzin) albo uruchamia cykl od razu. Obejmuje każdy profil. „Send all” odmawia działania, gdy cykl trzyma blokadę, a zadanie wstrzymane przez dzienny limit i wznowione przy starcie pomija brokerów, do których wysłano od chwili wstrzymania.

**Odpowiedniki w interfejsie webowym.** `export` to History → Export evidence; `complaint` to History → Complaint letters (plik .zip, te same zasady dotyczące języka); `mark-bounced` to link „bounced?” obok statusu Sent na stronie Brokers; `update-brokers` to Settings → Broker List (przeładowuje też listę działającego serwera); `add-broker` to Brokers → + Add broker. Utrzymanie wspólnej listy (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) oraz automatyzacja przeglądarki (`fill`, `confirm`) pozostają wyłącznie w CLI. Pełne odwzorowanie: [ui-cli-parity.md](ui-cli-parity.md).

## Konfiguracja

`delistd mcp` współdzieli konfigurację, listę brokerów, profile i historię z interfejsem webowym; partie ruszają dopiero po Twoim zatwierdzeniu ([mcp.md](mcp.md)). Jest eksperymentalny i nie podlega kontraktowi stabilności ([stability.md](stability.md)).

Konfiguracja użytkownika jest przechowywana w `~/.delistd/config.yaml` (pełny schemat w `config.example.yaml`). Kluczowe sekcje:

- `profiles`: jeden wpis na osobę: `id` (stały, zapisywany w historii, `default` dla profilu tworzonego przez `delistd init`) + imię i nazwisko/adres/e-mail + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` do wychwytywania rekordów zindeksowanych pod starymi tożsamościami (edytowalne w `delistd init` / `delistd profile edit` i w formularzu profilu w interfejsie webowym, po jednym w wierszu). Każdy wpis może ustawić własne `mail.email`/`mail.inbox`, aby wysyłać i monitorować przez dedykowane konto zamiast wspólnych bloków poniżej; zobacz [multi-profile.md](multi-profile.md). `passphrase_protected` (najwyższy poziom) jest ustawiane przez `delistd passphrase set` i oznacza hasła pocztowe jako chronione hasłem. `country` to kod ISO 3166-1 alfa-2 (`init` i formularz webowy przyjmują nazwę i zapisują kod). Konfiguracja 1.x (blok `profile:` na najwyższym poziomie, kraj jako dowolny tekst, `email.provider`) jest migrowana przy pierwszym wczytaniu, a oryginał zapisywany z wyczyszczonymi hasłami
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS jest domyślnie włączony: port 465 = niejawny TLS, każdy inny port = obowiązkowy STARTTLS; `use_tls: false` jest akceptowane tylko bez nazwy użytkownika (lokalny przekaźnik). Hosty pętli zwrotnej (Proton Mail Bridge) pomijają weryfikację certyfikatu. `provider:` jest opcjonalne (akceptowane jest tylko `smtp`). Presety konfiguracji znajdują się w `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, albo `custom`, aby użyć własnego tekstu `custom_template`: szablon Go z wbudowanymi polami, opcjonalnie z pierwszym wierszem `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (ścieżka do własnej listy), `regions`, `excluded_brokers`, `excluded_categories` (pomija każdego brokera z kategorii, np. `requires-id`), `send_mode` (`manual` = Delistd nigdy nie wysyła; renderuj przez `draft` / `send --manual`, zapisuj przez `mark-sent`; blok `email:` nie jest potrzebny)
- `email.smtp` / `inbox` przyjmują także `auth: oauth2` i `client_id` dla Outlook.com, zapisywane przez `delistd oauth login` (token odświeżania jest przechowywany, zaszyfrowany, w `password`). Zobacz [outlook.md](outlook.md)
- `inbox`: ustawienia IMAP (`provider` = identyfikator presetu, który wypełnia `server`/`port`, albo ustaw je bezpośrednio; 993 = TLS, inne porty = STARTTLS), dla `monitor`/`pipeline`/skanowania skrzynki w interfejsie webowym. Domyślnie współdzielone przez każdy profil, który nie ustawia własnego nadpisania `mail.inbox` (zobacz [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` skanuje każdą odrębną skrzynkę w jednym przebiegu, a skanowanie/ponowne skanowanie w interfejsie webowym tylko własną skrzynkę aktywnego profilu
- `pipeline`: ustawienia automatyzacji przeglądarki dla `fill`
- `schedule`: `enabled: true` sprawia, że działający `delistd serve` uruchamia automatyczny cykl co 6 godzin (rozwiązanie awaryjne w aplikacji, gdy zadanie systemowe z `schedule install` nie jest skonfigurowane; ignorowane, gdy jest). Ustawiane także z karty Settings → Automation w interfejsie webowym
