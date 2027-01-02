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

**Niezweryfikowani nadawcy.** Nagłówek `From` można sfałszować, więc odpowiedzi brzmiącej jak sukces lub „brak danych” ufa się tylko wtedy, gdy serwer odbierający poręczył za nadawcę (`dmarc=pass` albo `dkim=pass` dla domeny nadawcy) albo odpowiedź cytuje `Message-ID` wiadomości, którą Delistd wysłał temu brokerowi. W przeciwnym razie jest wstrzymywana: zapisywana z oznaczeniem „Do przeglądu” i pewnością ograniczoną do 0,5, bez zmiany statusu wniosku; strona Przebieg pokazuje ją do przeczytania. Nagłówkowi `Authentication-Results` ufa się tylko wtedy, gdy jego authserv-id odpowiada domenie hosta skrzynki, znanemu dostawcy albo `inbox.auth_server_id`, a podpis DKIM musi pochodzić z domeny nadawcy (`header.d`; `header.i` tylko pomocniczo; dopasowanie w trybie relaxed). Poczta bez zaufanego nagłówka liczy się jako niezweryfikowana, a nie sfałszowana. „Oznacz jako przejrzane” usuwa oznaczenie, a przy odpowiedzi o powodzeniu lub o braku danych stosuje status; przejrzana odpowiedź nie jest ponownie oznaczana przez ponowne skanowanie ani `monitor --reclassify`. Powiadomienia o zwrocie przechodzą tę samą kontrolę, a zwrot cytujący `Message-ID` wiadomości wysłanej przez Delistd także liczy się jako zweryfikowany; każdy inny zwrot dla prawdziwego adresu brokera jest zgłaszany jako niezweryfikowany i czyszczony tylko przez `bounces clear --include-unverified`. Strona odpowiedzi i `delistd pipeline replies` podają, dlaczego jej nadawca nie został zweryfikowany.

**Samodzielne ustawianie typu odpowiedzi.** Gdy klasyfikator nie potrafi ustalić, co oznacza odpowiedź („We do not hold any personal data about you”, „The data related to the details you provided has been deleted”), należy otworzyć ją z listy „Do przeglądu” i użyć „Proszę ustawić typ samodzielnie” na stronie przeglądu: completed, no data held, form required, confirmation required lub rejected. Typ jest zapisywany z pełną pewnością, oznaczenia znikają, ponowne skanowanie i `delistd monitor --reclassify` zostawiają go bez zmian, a najnowszy wniosek do brokera przechodzi do odpowiedniego etapu, tak jakby odpowiedź od razu została tak sklasyfikowana (odpowiedź starsza niż ostatnia wysyłka nie zmienia etapu). W CLI to samo robią `delistd pipeline replies --needs-review`, które je wymienia, oraz `delistd pipeline review <id> [--type t]`, które rozstrzyga jedną z nich.

**Pisma ponaglające.** Przy włączonym `options.followup` broker, od którego po terminie nie przyszła żadna odpowiedź, dostaje przy następnej wysyłce pismo ponaglające (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`); w historii i w raporcie dowodowym widnieje ono pod nazwą tego szablonu. Każda odpowiedź, także zwrot lub odpowiedź niesklasyfikowana, sprawia, że następna wysyłka jest znów zwykłym wnioskiem, dlatego odpowiedzi należy sklasyfikować przed następnym cyklem. Broker, który milczy także po ponagleniu, nie jest pytany ponownie przed upływem `resend_after_days`; zamiast tego należy przygotować skargę za pomocą `delistd complaint`.

**Pisma minimalne.** Przy włączonym `options.minimal_details` pisma zawierają tylko imię i nazwisko, e-mail i kraj, więc należy spodziewać się większej liczby odpowiedzi w rodzaju „potrzebujemy więcej informacji, aby Państwa odnaleźć”. Na takie odpowiedzi odpowiada się ręcznie, podając dodatkowe dane, o które prosi broker; to zamierzony kompromis, a nie wina brokera.

**Odpowiedzi z innej domeny.** Odpowiedź jest dopasowywana do brokera najpierw według domeny nadawcy, a potem według jej subdomeny (`mg.mailer.intelius.com` dla `intelius.com`). Wygrywa najbliższa zindeksowana domena nadrzędna, a wspólne platformy, takie jak `hubspot.com`, nie obejmują żadnych subdomen.

Platforma do obsługi prywatności lub helpdesk (OneTrust, Zendesk, Jira) odpowiadające z własnej domeny są dopasowywane przez `Message-ID` cytowany w `In-Reply-To` lub `References`: brokerem jest ten, którego wniosek miał ten identyfikator. Cytowany identyfikator służy tylko do znalezienia odpowiedzi, więc sukces lub „brak danych” od takiego nadawcy nadal wymaga pozytywnego wyniku `dmarc` lub `dkim`; w przeciwnym razie odpowiedź jest wstrzymywana do przeglądu.

Gdy nic z tego nie pasuje, `delistd monitor --unmatched` wymienia ostatnie wiadomości, które wyglądają na odpowiedź (domena platformy do obsługi prywatności lub temat związany z prywatnością), a `delistd monitor --attach <message-id> --broker <id>` przypisuje jedną z nich do wskazanego brokera. Użytkownik ją przeczytał, więc liczy się jako poręczona, a jej własny `Message-ID` jest zachowywany, aby następna odpowiedź platformy w tym wątku dopasowała się sama. Nic nie jest zapisywane, dopóki wiadomość nie zostanie przypisana.

Nadal niedopasowane pozostają: odpowiedź z innej domeny, która nie cytuje żadnej naszej wiadomości (wiele systemów zgłoszeń wysyła pierwsze potwierdzenie jako nowy wątek), oraz odpowiedź na wniosek bez zapisanego `Message-ID`, na przykład oznaczony jako wysłany ręcznie.

**Który profil dostaje odpowiedź.** Gdy kilka profili współdzieli skrzynkę, odpowiedź trafia do profilu, którego wiadomość miała cytowany `Message-ID` (`In-Reply-To` lub `References`). Odpowiedź, która niczego nie cytuje, trafia do profilu, który jako ostatni pisał do tego brokera.

**Limity połączeń.** `monitor` daje każdej skrzynce 30 sekund na połączenie, 60 sekund na każde polecenie IMAP i łącznie 5 minut, więc zawieszony serwer nie może zablokować skanowania.

Gdy odpowiedź zostanie obsłużona, należy ją przenieść ze skrzynki odbiorczej (Kosz jest w porządku: to
odwracalne i nic tutaj nie opróżnia kosza).

## Odpowiedź → działanie

Klasyfikacje odpowiadają `ResponseType` w `internal/inbox/response.go`.

| Odpowiedź mówi | Typ | Działanie |
|---|---|---|
| Usunięcie wykonane / zablokowane / „nie przechowujemy już Państwa danych” | `success` | brak: zarchiwizować wiadomość |
| „Brak rekordu / brak dopasowania do Państwa” od prawdziwego brokera | `no_data_held` (Brak przechowywanych danych) | brak: nadal jest prawdziwym brokerem, przyszłe ponowne zeskanowanie może znów wpisać daną osobę |
| „Nie jesteśmy brokerem danych” / „tylko B2B, poza zakresem” | `rejected` | sprawdzić politykę prywatności firmy. Jeśli nie ma danych osób innych niż jej klienci: usunąć wpis z `data/brokers.yaml`, a potem sprawdzić dolny próg liczby (poniżej). Jeśli ma osoby tylko w ich roli zawodowej: ustawić `b2b: true` i dodać notatkę z datą. Jeśli firma B2B prosi o usunięcie z listy: usunąć ją i odnotować w [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| „Nie przetwarzamy tego e-mailem - proszę użyć naszego formularza / portalu” | `form_required` | ustawić `email: ""`, ustawić/odświeżyć `opt_out_url` na wskazany formularz, dodać datowaną linię `notes:` |
| „Przechowujemy dane tylko dla kraju X; prosimy nie wysyłać nam wniosków z innych miejsc” | - | ustawić `countries: [XX]` (kod ISO) i dodać datowaną linię `notes:`; zamiast tego usunąć wpis, jeśli proszą o usunięcie |
| Nie podejmie działań bez dokumentu tożsamości wydanego przez państwo | - | najpierw odmówić za pomocą `delistd pipeline refuse-id <id> --send` (żądania na podstawie RODO i UK GDPR). Jeśli broker nalega: ustawić `category: requires-id`, dodać datowaną linię `notes:` (użytkownicy wykluczają tę kategorię zbiorczo) |
| Link potwierdzający / tożsamości do kliknięcia | `confirmation_required` | kliknąć go (lub uruchomić `delistd confirm`): bez zmian w danych. `confirm` otwiera tylko linki `https` w domenie samego brokera |
| „Mamy wyłącznie mobilne identyfikatory reklamowe; proszę przesłać MAID / IDFA / AAID” | dowolny (oznaczenie, nie typ) | Oznaczane jako „Prosi o identyfikator reklamowy”. Odpowiada się przez `delistd pipeline reply-adid <id> [--label phone] --send` albo w polu „Odpowiedz identyfikatorem reklamowym” na stronie przeglądu. Identyfikator pochodzi z `advertising_ids` profilu i trafia raz, na własny adres brokera. Nigdy nie należy umieszczać go w szablonie wniosku ani w `notes:`. Odpowiedzi zapisane wcześniej dostają to oznaczenie po `delistd monitor --reclassify` |
| Zwrot / martwy adres | `bounced` | `delistd bounces mark <id>` albo ręcznie ustawić `email: ""` + datowana notatka. Nigdy nie usuwać prawdziwego brokera z powodu zwrotu: `MarkEmailUnreachable` w `internal/broker/broker.go` istnieje po to, aby rekord przetrwał do czasu późniejszego działającego adresu |
| Odmawia na podstawie realnego wyłączenia ustawowego (FCRA / GLBA / DPPA), prawdziwa ślepa uliczka | `rejected` | ustawić `email: ""`, dodać datowaną linię `notes:` z powołaniem się na podstawę; zachować wiersz (zobacz wpis `goodhire`) |

Odpowiedź `no_data_held` nie wymaga działania, ale najpierw należy ją sprawdzić: wniosek przechodzi do „Brak przechowywanych danych” tylko wtedy, gdy odpowiedź jest pewna (co najmniej 0,7) i nie została oznaczona do przeglądu. Tematy wiadomości takie jak „not found” lub „no record” same w sobie nie liczą się jako odrzucenia; decyduje treść. Dla starszej odpowiedzi, która nadal pokazuje `rejected`, a czyta się ją jako brak rekordu, należy użyć akcji reklasyfikacji (`monitor --reclassify`). Odpowiedzi warunkowe i prośby o weryfikację tożsamości nadal wymagają przeglądu.

Reklasyfikacja działa na zapisanym tekście, bez pobierania poczty. Rozwiązuje bieżący wniosek i zastąpione oczekujące zadania tylko wtedy, gdy najnowsza odpowiedź jest pewna, a zachowuje nowsze wnioski i zadania, ukończone lub pominięte prace, ręczny postęp w pipeline, oryginalne wiadomości i notatki do zadań.

„Usuń wpis” a „wyczyść e-mail” to kwestia oceny: usuwa się, gdy
firma naprawdę nie jest brokerem i nie ma do czego wracać; czyści się + dodaje
notatkę, gdy to broker, do którego po prostu nie da się dotrzeć e-mailem, lub ślepa uliczka warta
zapamiętania.

## Edycja `data/brokers.yaml`

- **Datowane notatki**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Należy dopisywać do istniejącej notatki zamiast zastępować jej historię.
- **Commity**: tam, gdzie to praktyczne, zmiana jednego wpisu na commit, z zakresem `fix(brokers):` lub `chore(brokers):`. Conventional Commits; release-please je odczytuje.
- **Pliki generowane**: `site/data/brokers.json` i `site/data/guides.json` są tworzone przez `delistd guides` i ignorowane przez git; Hugo buduje z nich strony poradników (`site/content/brokers/_content.gotmpl`). Nie należy generować ich ponownie przy edycji danych.
- **Dolny próg liczby**: po każdym dodaniu/usunięciu należy uruchomić `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, strona internetowa i strona konfiguracji w interfejsie webowym podają „1,400+”: należy utrzymywać rzeczywistą liczbę na poziomie co najmniej 1400 albo poprawić je wszystkie ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI także kończy się błędem poniżej `MinSaneBrokerCount` (200).
