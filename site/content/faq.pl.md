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

Dane zostają na komputerze użytkownika. Wnioski trafiają z jego poczty do brokerów, i na tym polega sens narzędzia. Nic nie jest wysyłane do projektu Delistd: bez konta, bez synchronizacji, bez telemetrii. Szczegóły znajdują się na [stronie o prywatności](/pl/privacy/).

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

W takim razie proszę użyć opcji „wyślę je sam”. Delistd przygotowuje każdą wiadomość, a wysyła się ją z własnej aplikacji pocztowej, po czym oznacza jako wysłaną. Jest to wolniejsze, dlatego wiele osób część wniosków wysyła ręcznie, a resztę zostawia Delistd.

## Czego się spodziewać

### Czy brokerzy usuną wszystko?

Nie wszyscy i nikt nie może tego obiecać. Jedni działają szybko, inni proszą o formularz lub dokument tożsamości, a jeszcze inni nigdy nie odpowiadają. Delistd zapisuje, co odpowiedział każdy z nich, i wysyła wnioski ponownie według harmonogramu, ponieważ brokerzy znów umieszczają ludzi na swoich listach. Jeśli broker zignoruje termin, raport z eksportu jest dowodem w skardze do organu ochrony danych. Zobacz [gdy broker ignoruje wniosek](/pl/guides/when-a-broker-ignores-you/).

### Jak długo to trwa?

Zgodnie z RODO broker musi odpowiedzieć w ciągu miesiąca, a w złożonych przypadkach termin można przedłużyć. Prawo kalifornijskie przewiduje 45 dni. Odpowiedzi nadchodzą przez kilka tygodni, więc pierwsza wysyłka to początek, a nie koniec.

### Czy Delistd znajduje, gdzie są moje dane?

Nie. Wysyła wnioski do brokerów ze swojej listy. Nie przeszukuje sieci pod kątem danych użytkownika i nie może zweryfikować, czy broker rzeczywiście cokolwiek usunął, a jedynie zapisać, co powiedział.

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

Nie, i to celowo. Hostowana kopia oznaczałaby przechowywanie danych logowania do skrzynki użytkownika i jego danych osobowych. Działanie na własnym komputerze zostawia jedno i drugie przy użytkowniku.

Czegoś brakuje na tej stronie albo chce Pan/Pani napisać kilka słów o tym, jak sprawdził się Delistd? Proszę skorzystać z [formularza opinii na GitHubie](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) lub napisać na [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}), jeśli nie korzysta Pan/Pani z GitHuba. Jeśli Delistd okazał się pomocny, gwiazdka na [GitHubie](https://github.com/drumandbytes/delistd) lub polecenie go dalej pomaga mu dotrzeć do większej liczby osób.
