---
title: "Pytania i odpowiedzi"
description: "Proste odpowiedzi o Delistd: co robi, czego potrzebuje od użytkownika, dokąd trafiają dane, czego spodziewać się po brokerach i co przygotować na płatną sesję konfiguracji."
---

## Podstawy

### Co robi Delistd?

Wysyła wnioski o usunięcie danych do brokerów z jego listy, z własnego konta e-mail użytkownika, w sformułowaniu dopasowanym do miejsca, w którym mieszka (art. 17 RODO dla UE, Wielkiej Brytanii i EOG; CCPA dla Kalifornii). Odczytuje odpowiedzi, sortuje je i informuje, które wymagają działania ze strony użytkownika. Prowadzi zapis tego, co i kiedy wysłano.

### Czy naprawdę jest bezpłatny?

Tak. Narzędzie, lista brokerów i dokumentacja są objęte licencją MIT. [Płatna pomoc w konfiguracji](/pl/support/) jest dla osób, które wolą nie robić tego samodzielnie, a nic w narzędziu nie jest zarezerwowane dla klientów.

### Dokąd trafiają moje dane?

Dane zostają na komputerze użytkownika, dopóki nie wyśle ich do brokera. Wnioski trafiają z jego poczty do brokerów. Nic nie jest wysyłane do projektu Delistd: bez konta, bez synchronizacji, bez telemetrii. Szczegóły znajdują się na [stronie o prywatności](/pl/privacy/).

### Czy muszę znać się na technice?

Nie. [Przewodnik krok po kroku](/docs/) jest napisany dla osób, które nigdy nie używały wiersza poleceń, i zajmuje około 15 minut. Jeśli ktoś woli, żeby mu towarzyszono, może skorzystać z [płatnej konfiguracji](/pl/support/).

## Czego potrzeba

### Czego potrzebuję?

Komputera z systemem macOS, Windows lub Linux (to nie jest aplikacja mobilna), adresu e-mail, z którego będą wysyłane wnioski, oraz imienia i nazwiska oraz, najlepiej, adresu pocztowego, ponieważ brokerzy dopasowują wnioski do rekordów na ich podstawie.

### Dlaczego hasło aplikacji, a nie moje zwykłe hasło?

Hasło aplikacji to osobne, 16-znakowe hasło, które dostawca poczty tworzy dla jednej aplikacji. Pozwala tylko wysyłać i czytać pocztę, a w każdej chwili można je usunąć. Prawdziwe hasło do poczty nigdy nie jest przekazywane Delistd. Tak działają Gmail, iCloud i Fastmail; Outlook.com, Hotmail i Live używają logowania Microsoft; Proton Mail wymaga aplikacji Bridge.

### Czy powinienem użyć głównego adresu e-mail?

Można, ale osobny adres do wniosków o usunięcie danych trzyma odpowiedzi i ewentualny nowy spam z dala od głównej skrzynki. Zalecamy taki adres i możemy go założyć wspólnie podczas sesji konfiguracji, jeśli Pan/Pani sobie tego życzy.

### Nie chcę dawać żadnemu narzędziu dostępu do mojej poczty.

W takim razie proszę użyć opcji „wysyłam samodzielnie”. Delistd przygotowuje każdą wiadomość, a wysyła się ją z własnej aplikacji pocztowej, po czym oznacza jako wysłaną. Jest to wolniejsze, dlatego wiele osób część wniosków wysyła ręcznie, a resztę zostawia Delistd.

## Czego się spodziewać

### Czy brokerzy usuną wszystko?

Nie wszyscy i nikt nie może tego obiecać. Jedni działają szybko, inni proszą o formularz lub dokument tożsamości, a jeszcze inni nigdy nie odpowiadają. Delistd zapisuje, co odpowiedział każdy z nich, i wysyła wnioski ponownie według harmonogramu, ponieważ brokerzy znów umieszczają ludzi na swoich listach. Jeśli broker zignoruje termin, raport z eksportu jest dowodem w skardze do organu ochrony danych. Zobacz [gdy broker ignoruje wniosek](/pl/guides/when-a-broker-ignores-you/).

### Jak długo to trwa?

Zgodnie z RODO broker musi odpowiedzieć w ciągu miesiąca, a w złożonych przypadkach termin można przedłużyć. Prawo kalifornijskie przewiduje 45 dni. Odpowiedzi nadchodzą przez kilka tygodni, więc należy się liczyć z ponownym wysyłaniem.

### Czy Delistd znajduje, gdzie są moje dane?

Nie. Wysyła wnioski do brokerów ze swojej listy, którzy pasują do Państwa kraju i ustawień. Nie przeszukuje sieci w poszukiwaniu Państwa danych i nie wie, którzy brokerzy je mają. Wielu odpowie więc, że nic nie ma, a każdy z nich zobaczy dane zawarte w liście. Przed pierwszą wysyłką pokazuje, ile to firm, i pozwala zawęzić wybór. Nie może sprawdzić, czy broker rzeczywiście coś usunął, może jedynie zapisać jego odpowiedź.

## Lista i pisma

### Ilu brokerów jest na liście?

Ponad 1400. Po wybraniu całej listy Delistd wysyła e-maile do ponad 750 z nich i podaje linki do formularzy rezygnacji ponad 200 kolejnych, które wypełnia się samodzielnie. Większość pozostałych dotyczy tylko innych krajów albo zna ludzi wyłącznie po pliku cookie lub identyfikatorze urządzenia, więc wniosek z imieniem i nazwiskiem niczego nie znajdzie. Mniejsza, ręcznie sprawdzona lista ponad 300 brokerów jest dostępna przez `send --list verified`. Wszystkie wpisy pokazuje [katalog brokerów](/pl/brokers/).

### Które pismo jest wysyłane?

Właściwe dla kraju użytkownika: pismo RODO dla UE, EOG i Wielkiej Brytanii, a w pozostałych przypadkach wybrany szablon. Kalifornia i Kolorado mają własne pisma (CCPA i Colorado Privacy Act), a każdy z 20 krajów z własnym prawem o ochronie danych, od Brazylii, Meksyku i Argentyny po Japonię, Turcję, Arabię Saudyjską i Singapur, dostaje pismo oparte na własnym prawie. Zobacz [pisma i organy](/templates/).

### Jakie języki są obsługiwane?

Interfejs jest dostępny w 35 językach. Pisma RODO są wysyłane w języku brokera, jeśli istnieje tłumaczenie (24 języków, w tym angielski), a pisma skargowe są dostępne w 24 językach. Zobacz [języki](/languages/).

### Do kogo wnieść skargę, jeśli broker mnie ignoruje?

Do swojego organu ochrony danych (organu nadzorczego). Delistd ma na liście 61 organów z całego świata, a `delistd export` i `delistd complaint` używają organu właściwego dla kraju użytkownika. Zobacz [gdy broker ignoruje wniosek](/pl/guides/when-a-broker-ignores-you/).

### Czy mogę ufać odpowiedzi, że moje dane zostały usunięte?

Tylko w takim zakresie, w jakim da się sprawdzić nadawcę. Odpowiedź, która informuje o powodzeniu lub o tym, że broker nie przechowuje danych, zmienia status tylko wtedy, gdy odbierający serwer pocztowy poręczył za nadawcę albo odpowiedź cytuje wiadomość użytkownika. W przeciwnym razie Delistd ją zachowuje, oznacza do przeczytania i nie zmienia statusu. Nie może też potwierdzić, że broker rzeczywiście cokolwiek usunął.

### Czy jest limit liczby wysyłanych e-maili?

Tak. Domyślnie 450 w kroczącym oknie 24 godzin, liczone dla całej skrzynki, więc dwa profile wysyłające z jednego konta dzielą ten limit. Brokerzy, dla których nie minął jeszcze czas oczekiwania, są pomijani (31 dni, jeśli nie odpowiedzieli, 180, jeśli potwierdzili usunięcie lub nie przechowują danych), a ponowne uruchomienie `delistd send` kontynuuje od miejsca, w którym wysyłka się zatrzymała.

### Dlaczego aktualizacja listy została odrzucona?

Aktualizacja listy brokerów, w której ponad 20% wpisów zmieniło adres e-mail, link rezygnacji lub stronę internetową albo zostało dodanych lub usuniętych, jest odrzucana, ponieważ lista decyduje, dokąd wysyłane są dane osobowe użytkownika. Jeśli taka zmiana jest spodziewana (duża, uzasadniona aktualizacja też się liczy), należy uruchomić `delistd update --force`; przycisk w interfejsie webowym nigdy nie wymusza aktualizacji.

## Konta usuwane samodzielnie

### Czy Delistd usuwa moje konto na Facebooku, Amazonie lub Spotify?

Nie. Te usługi nie przyjmują e-maili z wnioskiem o usunięcie. [Lista kontrolna kont](/accounts/) obejmuje 1589 usług wraz ze stroną, na której usuwa się konto lub wnosi o usunięcie danych, z podziałem na kategorie i kraje. Każdy link otwiera się samodzielnie.

### Czy może napisać do usługi w moim imieniu?

W przypadku dziesięciu usług, których własna strona każe wysłać wniosek e-mailem, tak, ale tylko po włączeniu tej opcji (Ustawienia, Lista kont), tylko dla kont oznaczonych jako własne i dopiero po przeczytaniu i wysłaniu wersji roboczej przez użytkownika. Adres jest ustalony na podstawie listy kontrolnej, usługa dostaje najwyżej jeden e-mail na 25 dni, a automatyzacja nigdy ich nie wysyła. Odpowiedzi są dopasowywane do konta i tam wyświetlane.

### Co dzieje się z tymi odpowiedziami w mojej skrzynce?

Do wyboru: przeniesienie do folderu Delistd (domyślnie), oznaczenie jako przeczytane, dodanie etykiety w Gmailu z pozostawieniem w skrzynce odbiorczej albo pozostawienie bez zmian.

## Bezpieczeństwo

### Czy interfejs webowy można bezpiecznie zostawić uruchomiony?

Nasłuchuje tylko na localhost i nie ma logowania, więc należy to tak zostawić. Hasła do poczty są szyfrowane kluczem powiązanym z komputerem i można je dodatkowo zablokować frazą dostępu. [Strona o bezpieczeństwie](/pl/security/) wyjaśnia, co jest przechowywane i co robi każda kontrola.

## Płatne sesje konfiguracji

### Co muszę przygotować na sesję?

- Komputer, na którym można instalować oprogramowanie (macOS, Linux lub Windows).
- Konto e-mail, które ma być przeznaczone na wnioski o usunięcie danych, albo założymy je razem.
- Telefon, jeśli dostawca poczty wysyła kod przy logowaniu.
- Imię i nazwisko oraz adres pocztowy, którego mają używać brokerzy.

Dokument tożsamości ani wiedza techniczna nie są potrzebne.

### Co Państwo widzą i co zachowują?

Podczas sesji możemy widzieć ekran Pana/Pani. Nic nie jest nagrywane. Hasło do skrzynki wpisuje się samodzielnie na własnym komputerze, my nigdy go nie otrzymujemy i po sesji nie zachowujemy żadnego dostępu.

### Jak zarezerwować termin, zapłacić i zmienić rezerwację?

Otrzymuje Pan/Pani wycenę z ostateczną ceną, następnie ustalamy termin e-mailem, a płaci się kartą. Terminy są proponowane z co najmniej 24-godzinnym wyprzedzeniem. Wcześniejsze wyłącznie za porozumieniem, za dodatkowe 10 €. Sesję można przenieść bezpłatnie, powiadamiając nas z 24-godzinnym wyprzedzeniem. Pełne brzmienie znajduje się w [regulaminie](/support/terms/).

### Czy Państwo oferują wersję hostowaną?

Nie. Hostowana kopia oznaczałaby przechowywanie danych logowania do skrzynki i danych osobowych użytkownika, dlatego Delistd działa na własnym komputerze użytkownika.

Czegoś brakuje na tej stronie albo chce Pan/Pani napisać kilka słów o tym, jak sprawdził się Delistd? Proszę skorzystać z [formularza opinii na GitHubie](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) lub napisać na [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}), jeśli nie korzysta Pan/Pani z GitHuba.
