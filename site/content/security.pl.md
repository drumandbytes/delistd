---
title: "Model bezpieczeństwa i prywatności"
description: "Co Delistd przechowuje, co opuszcza Państwa komputer, jak chronione są hasła do poczty oraz jakie kontrole stosuje się do odpowiedzi brokerów, linków i aktualizacji listy."
---

*To tłumaczenie ma charakter pomocniczy; wiążąca jest wersja angielska.*

Delistd działa na Państwa własnym komputerze. Ta strona opisuje, co przechowuje, co wysyła i jak traktuje dane wejściowe, którym nie może ufać. Opisane kontrole znajdują się w kodzie.

## Co opuszcza Państwa komputer

- Wnioski o usunięcie danych trafiają z Państwa konta pocztowego do brokerów. Delistd odczytuje odpowiedzi, logując się do Państwa własnej skrzynki. Jeśli włączą Państwo kopie (domyślnie wyłączone), każdy e-mail trafia także na Państwa własny adres.
- Formularze rezygnacji i linki potwierdzające otwierają się na stronie samego brokera.
- GitHub otrzymuje żądanie publicznej listy brokerów, gdy zażądają Państwo aktualizacji. Żadne Państwa dane nie są wysyłane. Po włączeniu powiadomienia o nowych listach (domyślnie wyłączone) Delistd pyta także raz dziennie. Zapytanie może wysłać także asystent AI połączony z Delistd.
- Konta Outlook.com logują się bezpośrednio w Microsoft.
- Nic nie trafia do projektu Delistd. Nie ma konta, synchronizacji ani telemetrii.

## Co jest przechowywane

Państwa profil, ustawienia i historia to pliki w `~/.delistd`. Plik konfiguracji jest czytelny tylko dla Państwa. Hasła do poczty są szyfrowane kluczem powiązanym z Państwa komputerem i użytkownikiem, więc skopiowany plik nie działa gdzie indziej. Mogą Państwo dodać frazę dostępu; wtedy haseł nie da się odszyfrować bez niej, a jeśli ją Państwo zapomną, odzyskanie nie jest możliwe. Państwa oznaczenia na liście kontrolnej usuwania kont są zapisywane w bazie historii, nigdy w pliku konfiguracji.

## Interfejs webowy

Nasłuchuje tylko na localhost i nie ma logowania. Odrzuca żądania skierowane do innych nazw hostów oraz żądania zainicjowane przez inne strony. Jeśli uruchamiają go Państwo w kontenerze, proszę opublikować port wyłącznie na `127.0.0.1`.

## Odpowiedzi nie są zaufane

- Odpowiedź brzmiąca jak „załatwione” lub „nie mamy o Państwu danych” zmienia status wniosku tylko wtedy, gdy odbierający serwer pocztowy poręczył za nadawcę (pozytywny wynik DMARC lub DKIM) albo odpowiedź cytuje wysłaną przez Państwa wiadomość. W przeciwnym razie jest zachowywana do przeczytania i oznaczana do przeglądu.
- Powiadomienie o niedoręczeniu bez takiego dowodu nigdy nie służy do automatycznego usunięcia adresu brokera.
- Przy kilku profilach w jednej skrzynce odpowiedź trafia do profilu, którego wiadomość cytuje.
- Linki potwierdzające są otwierane tylko wtedy, gdy używają `https`, wskazują domenę wysyłającego brokera i przy każdym przekierowaniu na niej pozostają. Formularze są wypełniane tylko na stronach `https` samego brokera.

## Lista brokerów

Aktualizacje są podpisane. Delistd odrzuca listy, które nie są podpisane jego kluczem, a tej kontroli nie można wyłączyć. Lista decyduje, dokąd wysyłane są Państwa dane. Aktualizacja jest sprawdzana, zanim cokolwiek zastąpi, a Delistd odrzuca aktualizację, w której ponad 20% istniejących brokerów zmieniło adres e-mail, link rezygnacji lub stronę (albo zostało dodanych lub usuniętych), chyba że podadzą Państwo `--force`. Po uaktualnieniu Delistd lista wbudowana w nową wersję ma pierwszeństwo przed starszym pobraniem, dopóki nie zaktualizują Państwo ponownie.

## Limity wysyłki

Dzienny limit (domyślnie 450) liczy się dla całej skrzynki: dzielą go profile wysyłające z tego samego konta, podobnie jak e-maile o usunięciu kont. Delistd zatrzymuje się po trzech kolejnych niepowodzeniach uwierzytelnienia.

Wszystkie szczegóły znajdują się w [dokumentacji bezpieczeństwa](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Aby zgłosić problem, proszę otworzyć [zgłoszenie na GitHubie](https://github.com/drumandbytes/delistd/issues) lub napisać na {{< param supportEmail >}}.

## Zgłaszanie podatności

Proszę nie otwierać publicznego zgłoszenia w sprawie podatności bezpieczeństwa. Proszę skorzystać z [prywatnego zgłaszania podatności](https://github.com/drumandbytes/delistd/security/advisories/new) na GitHubie lub napisać na contact@drumandbytes.com. Potwierdzenie otrzymają Państwo w ciągu 5 dni roboczych, a wstępną ocenę w ciągu 10. Poprawki są wymieniane w informacjach o wydaniu. Pełne zasady znajdą Państwo w [polityce bezpieczeństwa Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Proszę nigdy nie dołączać hasła ani tokenu.
