---
title: "Plan rozwoju"
description: "Nad czym Delistd pracuje dalej, co jest rozważane i co już wydano. Tematy bez dat."
---

To lista zamiarów bez dat i nic w niej nie jest obietnicą. Obejmuje to, co projekt zamierza robić, a czego nie, mniej więcej w ciągu następnego roku. To, co już wydano, jest w [dzienniku zmian](/changelog/). Pomysły i głosy są mile widziane w [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Następne: wersja 4.0

Wydanie główne, bo oba punkty poniżej staną się częścią [kontraktu stabilności](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**Lista brokerów jako wydanie danych.** Dziś lista to plik YAML pobierany z głównej gałęzi. Plan:

- Lista brokerów, lista kontrolna usuwania kont i lista organów ochrony danych będą publikowane jako datowane, wersjonowane, podpisane wydania. YAML pozostaje źródłem, które edytują współtwórcy; CI buduje z niego zwarty pakiet.
- Aktualizacja oznacza „pobierz nowe wydanie” z notatką o zmianach i nie wymaga już nowej wersji aplikacji.
- Opcjonalne powiadomienie, że jest nowa lista. Domyślnie wyłączone, pyta raz. Włączenie oznacza, że aplikacja pobiera jeden mały plik najwyżej raz dziennie, a [strona prywatności](/pl/privacy/) to opisze. Bez niego nic nie jest kontaktowane, dopóki nie zostanie kliknięty przycisk aktualizacji.

**Serwer MCP przestaje być eksperymentalny.** `delistd mcp` stanie się stabilny, gdy nazwy narzędzi i argumenty przetrwają kilka wydań minor bez zmian. Do tego czasu pozostaje poza kontraktem.

## Nie planujemy

- **Wersja hostowana.** Nie ma konta, synchronizacji ani telemetrii, a projekt nigdy nie otrzymuje żadnych danych. Usługa, która przechowywałaby dane użytkowników, by to złamała, więc Delistd pozostaje czymś, co uruchamia się samodzielnie.
- **Wszystko, co samo łączy się z projektem.** Jedyne opcjonalne sprawdzenie wychodzące w planie rozwoju to powyższe powiadomienie o liście brokerów, a jest ono domyślnie wyłączone.

## Rozważane

- **System projektowy.** Udokumentowany zestaw komponentów i tokenów, strona przewodnika stylu pokazująca każdy w każdym stanie oraz kontrola dostępności w CI. Interfejs ma już te elementy; to by je spisało i utrzymało spójne.
- **Preferencje interfejsu.** Więcej wyborów dotyczących wyglądu i zachowania interfejsu. Jakich, to otwarte; prosimy o opinie w Discussions.
- **Mac App Store, iPhone i iPad.** W trakcie badania. Aplikacja na Maca w piaskownicy wokół interfejsu webowego może ograniczać automatyzację przeglądarki i zaplanowane uruchomienia. iPhone i iPad są trudniejsze: iOS nie pozwala aplikacji działać w tle tak, jak Delistd pilnuje skrzynki, więc byłaby to inna aplikacja, a nie port. Na razie to badania.

## Niedawno wydane

- Odpowiedzi proszące o mobilny identyfikator reklamowy są oznaczane, a odpowiedzieć można bez wysyłania go komukolwiek innemu (3.5).
- Lista kontrolna usuwania kont z linkiem do strony usuwania każdej usługi.
- [Interaktywne demo](/try/pl/) z fikcyjnymi danymi, w 35 językach.
