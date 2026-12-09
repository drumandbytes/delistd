<!-- description: Jak postępować z odpowiedziami brokerów danych na wnioski o usunięcie danych: potwierdzenia, weryfikacja tożsamości, odmowy i co Delistd klasyfikuje automatycznie. -->

# Obsługa odpowiedzi brokerów

Co robić, gdy broker danych odpowie na wniosek o usunięcie danych. Większość odpowiedzi
nie wymaga zmian w repozytorium; te, które wymagają, to fakty dotyczące samego brokera,
zapisywane w `data/brokers.yaml`.

## Jak odpowiedzi docierają do użytkownika

Odpowiedzi trafiają do skrzynki, z której wysyłano wnioski. `delistd monitor` pobiera
przez IMAP pocztę z domen brokerów, klasyfikuje każdą wiadomość (`internal/inbox/classify.go`)
i zapisuje wiersze historii i pipeline; `delistd pipeline` pokazuje, co nadal wymaga człowieka.
Ręczne czytanie skrzynki to ta sama praca bez zapisów do bazy danych.

Status poszczególnych wniosków (wysłany, potwierdzony odbiór, potwierdzony, po terminie) żyje w skrzynce i w
historii SQLite; nie w tym repozytorium. Do `data/brokers.yaml` trafiają tylko fakty o *samym brokerze*.
Zobacz [EU-NOTES.md](../EU-NOTES.md), dlaczego nie ma tu pliku ze statusem
przeglądu.

**Niezweryfikowani nadawcy.** Nagłówek `From` można sfałszować, więc odpowiedzi brzmiącej jak sukces lub „brak danych” ufa się tylko wtedy, gdy serwer odbierający poręczył za nadawcę (`dmarc=pass` albo `dkim=pass` dla domeny nadawcy) albo odpowiedź cytuje `Message-ID` wiadomości, którą Delistd wysłał temu brokerowi. W przeciwnym razie jest zapisywana, oznaczana jako „needs review” z pewnością ograniczoną do 0,5 i nie przesuwa etapu procesu; strona Pipeline pokazuje ją do przeczytania. Poczta bez nagłówka `Authentication-Results` liczy się jako niezweryfikowana, a nie sfałszowana. Powiadomienia o odrzuceniu przechodzą tę samą kontrolę: powiadomienie dla prawdziwego adresu brokera bez pozytywnego wyniku DMARC lub DKIM jest zgłaszane jako niezweryfikowane i nigdy nie jest czyszczone automatycznie.

**Który profil dostaje odpowiedź.** Gdy kilka profili współdzieli skrzynkę, odpowiedź trafia do profilu, którego wiadomość miała cytowany `Message-ID` (`In-Reply-To` lub `References`). Odpowiedź, która niczego nie cytuje, trafia do profilu, który jako ostatni pisał do tego brokera.

**Limity połączeń.** `monitor` daje każdej skrzynce 30 sekund na połączenie, 60 sekund na każde polecenie IMAP i łącznie 5 minut, więc zawieszony serwer nie może zablokować skanowania.

Gdy odpowiedź zostanie obsłużona, należy ją przenieść ze skrzynki odbiorczej (Kosz jest w porządku: to
odwracalne i nic tutaj nie opróżnia kosza).

## Odpowiedź → działanie

Klasyfikacje odpowiadają `ResponseType` w `internal/inbox/response.go`.

| Odpowiedź mówi | Typ | Działanie |
|---|---|---|
| Usunięcie wykonane / zablokowane / „nie przechowujemy już Państwa danych” | `success` | brak: zarchiwizować wiadomość |
| „Brak rekordu / brak dopasowania do Państwa” od prawdziwego brokera | `no_data_held` (No data held) | brak: nadal jest prawdziwym brokerem, przyszłe ponowne zeskanowanie może znów wpisać daną osobę |
| „Nie jesteśmy brokerem danych” / „tylko B2B, poza zakresem” | `rejected` | usunąć wpis z `data/brokers.yaml`, a potem sprawdzić dolny próg liczby (poniżej) |
| „Nie przetwarzamy tego e-mailem - proszę użyć naszego formularza / portalu” | `form_required` | ustawić `email: ""`, ustawić/odświeżyć `opt_out_url` na wskazany formularz, dodać datowaną linię `notes:` |
| „Przechowujemy dane tylko dla kraju X; prosimy nie wysyłać nam wniosków z innych miejsc” | - | ustawić `countries: [XX]` (kod ISO) i dodać datowaną linię `notes:`; zamiast tego usunąć wpis, jeśli proszą o usunięcie |
| Nie podejmie działań bez dokumentu tożsamości wydanego przez państwo | - | ustawić `category: requires-id`, dodać datowaną linię `notes:` (użytkownicy wykluczają tę kategorię zbiorczo) |
| Link potwierdzający / tożsamości do kliknięcia | `confirmation_required` | kliknąć go (lub uruchomić `delistd confirm`): bez zmian w danych. `confirm` otwiera tylko linki `https` w domenie samego brokera |
| Zwrot / martwy adres | `bounced` | `delistd mark-bounced <id>` albo ręcznie ustawić `email: ""` + datowana notatka. Nigdy nie usuwać prawdziwego brokera z powodu zwrotu: `MarkEmailUnreachable` w `internal/broker/broker.go` istnieje po to, aby rekord przetrwał do czasu późniejszego działającego adresu |
| Odmawia na podstawie realnego wyłączenia ustawowego (FCRA / GLBA / DPPA), prawdziwa ślepa uliczka | `rejected` | ustawić `email: ""`, dodać datowaną linię `notes:` z powołaniem się na podstawę; zachować wiersz (zobacz wpis `goodhire`) |

Odpowiedź `no_data_held` nie wymaga działania, ale najpierw należy ją sprawdzić: wniosek przechodzi do „No data held” tylko wtedy, gdy odpowiedź jest pewna (co najmniej 0,7) i nie została oznaczona do przeglądu. Tematy wiadomości takie jak „not found” lub „no record” same w sobie nie liczą się jako odrzucenia; decyduje treść. Dla starszej odpowiedzi, która nadal pokazuje `rejected`, a czyta się ją jako brak rekordu, należy użyć akcji reklasyfikacji (`monitor --reclassify`). Odpowiedzi warunkowe i prośby o weryfikację tożsamości nadal wymagają przeglądu.

Reklasyfikacja działa na zapisanym tekście, bez pobierania poczty. Rozwiązuje bieżący wniosek i zastąpione oczekujące zadania tylko wtedy, gdy najnowsza odpowiedź jest pewna, a zachowuje nowsze wnioski i zadania, ukończone lub pominięte prace, ręczny postęp w pipeline, oryginalne wiadomości i notatki do zadań.

„Usuń wpis” a „wyczyść e-mail” to kwestia oceny: usuwa się, gdy
firma naprawdę nie jest brokerem i nie ma do czego wracać; czyści się + dodaje
notatkę, gdy to broker, do którego po prostu nie da się dotrzeć e-mailem, lub ślepa uliczka warta
zapamiętania.

## Edycja `data/brokers.yaml`

- **Datowane notatki**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Należy dopisywać do istniejącej notatki zamiast zastępować jej historię.
- **Commity**: tam, gdzie to praktyczne, zmiana jednego wpisu na commit, z zakresem `fix(brokers):` lub `chore(brokers):`. Conventional Commits; release-please je odczytuje.
- **Pliki generowane**: `site/data/brokers.json` i `site/data/guides.json` są tworzone przez `delistd guides` i ignorowane przez git; Hugo buduje z nich strony poradników (`site/content/brokers/_content.gotmpl`). Nie należy generować ich ponownie przy edycji danych.
- **Dolny próg liczby**: po każdym dodaniu/usunięciu należy uruchomić `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md` i `EU-NOTES.md` twierdzą „1,300+”: należy utrzymywać rzeczywistą liczbę na poziomie co najmniej 1300 albo poprawić te dokumenty. `internal/broker` CI także kończy się błędem poniżej `MinSaneBrokerCount` (200).
