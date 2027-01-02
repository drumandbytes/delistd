---
title: "Prywatność"
description: "Co zbiera ta strona (bezcookiesowe, zbiorcze liczniki odwiedzin), czego nie zbiera narzędzie Delistd na komputerze użytkownika (do nas nie dociera nic o korzystaniu z niego) i co przechowuje Drumandbytes OÜ, gdy zamawia się płatną pomoc w konfiguracji."
---

*To tłumaczenie ma charakter pomocniczy; wiążąca jest wersja angielska.*

Pod tą nazwą kryją się trzy różne rzeczy i odpowiedzi dla nich są bardzo różne: narzędzie i ta strona, które nie zbierają prawie nic, oraz opcjonalna płatna usługa konfiguracji, która przechowuje część danych Pana/Pani.

## Narzędzie

Delistd działa na własnym komputerze Pana/Pani. Profil, brokerzy, z którymi się skontaktowano, i każda otrzymana odpowiedź zostają w lokalnej bazie danych na tym komputerze. Wnioski o usunięcie danych trafiają prosto z konta pocztowego Pana/Pani do brokera.

Do nas nie jest wysyłane nic. Nie ma konta, synchronizacji, telemetrii ani naszego serwera na ścieżce. Nie moglibyśmy powiedzieć, ilu ludzi używa Delistd ani do których brokerów pisali, ponieważ nigdy nic z tego nie otrzymujemy.

Wynika to ze sposobu, w jaki zbudowano narzędzie, i można to sprawdzić w kodzie źródłowym.

### Co opuszcza Państwa komputer

To jedyne połączenia, jakie nawiązuje Delistd. Każde z nich jest widoczne w kodzie źródłowym.

| Dokąd | Co otrzymuje | Kiedy |
| --- | --- | --- |
| Państwa dostawca poczty | Wysyłane przez Państwa wnioski o usunięcie (SMTP) oraz logowanie do odczytu odpowiedzi (IMAP). Jeśli włączą Państwo kopie (domyślnie wyłączone), każdy e-mail trafia także na Państwa własny adres | Gdy wysyłają Państwo lub sprawdzają odpowiedzi |
| Brokerzy danych | Sam wniosek: Państwa imię i nazwisko oraz wpisane dane, e-mailem z Państwa własnej skrzynki. Formularze rezygnacji i linki potwierdzające otwierają się na stronie brokera | Gdy wysyłają Państwo, wypełniają formularz lub potwierdzają link |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Pobranie publicznej listy brokerów. Żadnych Państwa danych; żądanie zawiera tylko `delistd-update-brokers` | Tylko gdy uruchamiają Państwo `delistd update` lub naciskają przycisk w Ustawieniach. Po włączeniu powiadomienia o nowych listach (domyślnie wyłączone) Delistd pyta także raz dziennie. Zapytanie może wysłać także asystent AI połączony z Delistd. |
| Microsoft | Logowanie, dla kont Outlook.com, Hotmail i Live | Przy logowaniu i odświeżaniu tokenu |
| Państwa asystent AI | To, co zwracają narzędzia, jeśli uruchamiają Państwo `delistd mcp` i zatwierdzają partię | Tylko gdy działa `delistd mcp` |

Nic poza tym nie jest kontaktowane. Delistd nie sprawdza nowych wersji, nie ładuje czcionek ani skryptów z innych stron i nie wysyła raportów o awariach. [Model bezpieczeństwa i prywatności](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) wskazuje, gdzie w kodzie egzekwowany jest każdy z tych punktów.

### Logowanie do Outlook.com

Microsoft akceptuje wyłącznie OAuth w przypadku kont Outlook.com, Hotmail i Live. Jeśli używa się tego logowania, Delistd zatwierdza się na stronie samego Microsoftu, a komputer komunikuje się bezpośrednio z Microsoftem. Dane logowania (token odświeżania) są przechowywane na komputerze użytkownika, zaszyfrowane jak hasło, i używane wyłącznie do wysyłania wniosków i czytania odpowiedzi. Drumandbytes zarejestrował aplikację „Delistd” w Microsoft, ale nie otrzymuje żadnych tokenów, żadnej poczty ani listy osób, które się zalogowały. Microsoft, jako dostawca konta, przetwarza dane logowania zgodnie z własnymi warunkami prywatności. Na swojej stronie zatwierdzania Microsoft pokazuje aplikację jako pochodzącą od zweryfikowanego wydawcy (Drumandbytes OÜ). Zgodę dla Delistd można w każdej chwili cofnąć w uprawnieniach aplikacji konta Microsoft.

## Ta strona

Strona składa się ze statycznych stron serwowanych przez Cloudflare Pages. Cloudflare znajduje się przed nią i prowadzi dwa rodzaje zbiorczych liczników:

- Odsłony stron (Cloudflare Web Analytics): które strony są odwiedzane, mniej więcej ile razy, i źródła odwiedzin.
- Odesłania: która strona lub który link skierował odwiedziny: nazwa strony odsyłającej (lub krótki znacznik, który dodajemy do własnych linków) i ścieżka strony, bez ciągu zapytania. Przechowywane przez trzy miesiące.

Żaden z nich nie ustawia plików cookie, nie używa identyfikatora międzywitrynowego ani nie zapisuje adresu IP. Nie ma sposobu, byśmy mogli kogokolwiek w nich wyróżnić, i dlatego nie ma banera cookie do przeklikania.

W udostępnianiu tej strony uczestniczy jeden podmiot przetwarzający:

| Kto | Co widzi | Dlaczego |
| --- | --- | --- |
| Cloudflare | Adres IP i nagłówki żądania, jak każdy serwer WWW | Udostępnianie strony, zbiorcze liczniki odwiedzających |

## Płatna konfiguracja i wsparcie

Narzędzie i ta strona nigdy nie widzą danych logowania ani odpowiedzi brokerów. Jeśli poprosi Pan/Pani [Drumandbytes OÜ](/pl/support/) o wycenę lub zapłaci za pomoc w konfiguracji, jest to osobna relacja, a Drumandbytes OÜ (Estonia, dane poniżej) jest administratorem danych, których ona dotyczy.

Co zbieramy: imię i nazwisko oraz adres e-mail, to, co zostanie nam powiedziane o konfiguracji (system operacyjny, kraj, dostawca poczty), wybrany termin oraz dane do rozliczeń na fakturze. Trzeba nam je podać, abyśmy mogli sporządzić wycenę i wykonać pracę.

| Co | Dlaczego | Jak długo |
| --- | --- | --- |
| Imię i nazwisko, adres e-mail i to, co do nas napisano | Aby odpowiedzieć, sporządzić wycenę i wykonać pracę | Dopóki zapytanie lub praca są otwarte; jeśli osoba nie zostanie klientem, wtedy usuwane |
| Korespondencja z klientami | Aby zapewnić wsparcie i rozpatrywać ewentualne roszczenia | Do trzech lat po wykonaniu pracy, potem usuwana |
| Dane do rozliczeń na fakturze | Aby wystawić fakturę i wypełnić nasze obowiązki księgowe | Siedem lat, zgodnie z wymogiem estońskiej ustawy o rachunkowości |

Sesje konfiguracji na żywo nie są nagrywane. Podczas sesji możemy widzieć ekran, na którym może być widoczny profil lub odpowiedzi brokerów, ale niczego z tego nie zachowujemy. Hasło do skrzynki wpisuje się na własnym komputerze; nigdy go nie otrzymujemy, nie zapisujemy ani nie zachowujemy żadnego dostępu do maszyny po sesji.

Kto jeszcze się tym zajmuje: Do obsługi tego korzystamy z kilku dostawców, którzy działają na nasze polecenie:

| Kto | Czym się zajmuje | Dlaczego |
| --- | --- | --- |
| Stripe | Dane płatności i faktura | Przyjmowanie płatności, potwierdzenia i ewentualny podatek |
| Nasz dostawca poczty e-mail | Wiadomości do nas i od nas | Udzielanie odpowiedzi |

Niektórzy z tych dostawców mogą przetwarzać dane poza EOG. Gdy to robią, opierają się na zabezpieczeniach uznawanych przez prawo, takich jak decyzja stwierdzająca odpowiedni stopień ochrony lub standardowe klauzule umowne. Nie sprzedajemy danych ani nie używamy ich do marketingu i nie podejmujemy żadnych zautomatyzowanych decyzji.

[Regulamin płatnej konfiguracji](/support/terms/) obejmuje resztę.

## Podstawa prawna

Zbiorcza analityka bez plików cookie na publicznej stronie: prawnie uzasadniony interes, art. 6 ust. 1 lit. f RODO. Wiedza o tym, mniej więcej ilu ludzi znajduje projekt, jest proporcjonalna i nie pozwala nikogo zidentyfikować.

Płatna konfiguracja i wsparcie: podjęcie działań na żądanie osoby, której dane dotyczą, przed zawarciem umowy oraz jej wykonanie (art. 6 ust. 1 lit. b), a także przechowywanie faktur, ponieważ wymaga tego prawo (art. 6 ust. 1 lit. c).

## Prawa Pana/Pani

Nie przechowujemy żadnych danych osobowych o osobach odwiedzających tę stronę; nic nie jest przechowywane poza zbiorczymi licznikami i tym, co wymienione wyżej podmioty przetwarzające zachowują we własnych logach. Nie ma więc nic, co moglibyśmy wyeksportować lub usunąć.

Jeśli Pan/Pani do nas pisał(a) lub był(a) klientem, może Pan/Pani zapytać, co przechowujemy, zażądać sprostowania lub usunięcia, zażądać ograniczenia sposobu, w jaki z tego korzystamy, otrzymać dane w użytecznym formacie lub sprzeciwić się ich wykorzystywaniu. Usunięcie nie obejmuje faktur, które musimy zachować z mocy prawa. Tam, gdzie opieramy się na zgodzie, można ją w każdej chwili cofnąć. Proszę napisać na <privacy@drumandbytes.com>, a odpowiemy w ciągu miesiąca.

Jeśli korzysta Pan/Pani z narzędzia, dane są na komputerze Pana/Pani, pod Pana/Pani kontrolą. Wystarczy usunąć bazę danych, a znikną.

## Kto odpowiada

Delistd prowadzi Drumandbytes OÜ (kod rejestrowy 17599202), Uus-Sadama tn 21-207, 10120 Tallinn, Estonia. Proszę pisać na <privacy@drumandbytes.com> w każdej sprawie dotyczącej tej strony, w tym w sprawie powyższych praw.

Można też zgłosić wszystko publicznie jako [zgłoszenie na GitHubie](https://github.com/drumandbytes/delistd/issues/new).

Jeśli uważa Pan/Pani, że popełniliśmy tu błąd, może Pan/Pani wnieść skargę do estońskiego organu ochrony danych (Andmekaitse Inspektsioon, <https://www.aki.ee>) lub, jeśli przebywa Pan/Pani gdzie indziej w UE lub EOG, do krajowego organu ochrony danych; zobacz [Organy ochrony prywatności](/pl/authorities/).
