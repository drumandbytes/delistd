<!-- description: Konfiguracja krok po kroku dla nowych użytkowników: pobierz Delistd, utwórz hasło aplikacji Gmail, uruchom kreatora konfiguracji i wyślij pierwsze wnioski o usunięcie danych. -->

# Pierwsze kroki, krok po kroku

Ten przewodnik jest przeznaczony dla osób, które nigdy nie korzystały z wiersza poleceń ani z narzędzi hostowanych samodzielnie. Zajmuje około 15 minut. Jeśli utkniesz, przejdź do sekcji [Rozwiązywanie problemów](#rozwiązywanie-problemów).

Delistd działa na Twoim własnym komputerze i nie ma naszego serwera. Oto, dokąd trafiają Twoje dane:

- **Twój dostawca poczty** (Gmail itp.): otrzymuje wiadomości wysyłane przez Delistd i pozwala mu czytać odpowiedzi, z użyciem Twojego hasła aplikacji.
- **Brokerzy danych**: otrzymują Twoje wnioski o usunięcie danych, które zawierają Twoje imię i nazwisko oraz wszelkie wprowadzone dane. Na tym polega sens narzędzia. Formularze rezygnacji i linki potwierdzające otwierają także strony internetowe brokerów.
- **GitHub**: tylko jeśli klikniesz „update broker list” (lub uruchomisz `delistd update-brokers`), a wtedy Delistd pobiera publiczny plik. Żadne Twoje dane nie są wysyłane.
- **Twój agent AI**: tylko jeśli włączysz eksperymentalną [funkcję MCP](mcp.md).

Nic nie trafia do projektu Delistd i nie ma śledzenia ani telemetrii.

## Zanim zaczniesz

Potrzebujesz:

- Komputera z systemem macOS, Windows lub Linux. Delistd nie jest aplikacją mobilną.
- Adresu e-mail, z którego chcesz wysyłać wnioski (działają Gmail, iCloud, Fastmail i inne). Delistd wysyła z niego każdy wniosek, więc odpowiedzi brokerów trafiają do Twojej skrzynki odbiorczej.
- Swojego imienia i nazwiska oraz, jeśli chcesz, aby brokerzy niezawodnie Cię znajdowali, adresu pocztowego.

**Nie** musisz umieć programować.

## Krok 1: Zdecyduj, jak będą wysyłane wiadomości

Delistd może wysyłać wiadomości za Ciebie albo przekazywać Ci je do samodzielnego wysłania. Wybierz teraz jedną opcję, ponieważ od niej zależy, co wpiszesz później.

| | Delistd wysyła je | Wysyłasz je samodzielnie |
|---|---|---|
| Konfiguracja | Jeden dodatkowy krok: utworzenie hasła aplikacji (poniżej) | Nic do skonfigurowania |
| Hasło przekazane Delistd | Hasło aplikacji, nie Twoje prawdziwe | Brak |
| Wysiłek na jednego brokera | Brak, w pełni automatycznie | Otwórz, sprawdź i wyślij każdą wiadomość ręcznie |
| Dobre dla | Większości osób | Osób, które nie chcą dawać żadnemu narzędziu dostępu do poczty |

Jeśli wybierzesz „wysyłam samodzielnie”, przejdź od razu do [Kroku 5](#krok-5-uruchom-kreatora-konfiguracji) i na stronie poczty wybierz opcję **Skip**. Jak to działa, opisano w sekcji [Wysyłanie ręczne](#wysyłanie-ręczne).

## Krok 2: Uzyskaj hasło aplikacji (Gmail)

Wiele osób pyta: „Czy muszę podać swoje hasło do Google?”. Nie. Delistd prosi o **hasło aplikacji**, czyli osobne, 16-znakowe hasło, które Google generuje dla jednej aplikacji. Pozwala ono tylko wysyłać i czytać pocztę, możesz je usunąć w dowolnym momencie, a Twoje prawdziwe hasło do Google pozostaje prywatne.

Delistd nie używa opcji „Zaloguj się przez Google” (OAuth). Google wymaga w tym celu przeglądu aplikacji, którego samodzielnie hostowane narzędzie open source nie jest w stanie rozsądnie przejść. Hasło aplikacji jest obsługiwaną alternatywą.

1. Przejdź na [myaccount.google.com/security](https://myaccount.google.com/security) i zaloguj się.
2. Znajdź **2-Step Verification** (weryfikację dwuetapową). Jeśli widnieje przy niej **Off**, włącz ją i postępuj zgodnie ze wskazówkami (wystarczy numer telefonu lub aplikacja uwierzytelniająca). Bez niej hasła aplikacji nie są dostępne.
3. Otwórz [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Jeśli strona informuje, że ustawienie „isn't available for your account”, zobacz [Rozwiązywanie problemów](#rozwiązywanie-problemów).
4. Wpisz nazwę, na przykład `Delistd`, i kliknij **Create**.
5. Google wyświetla 16-znakowe hasło w żółtym polu, na przykład `abcd efgh ijkl mnop`. Skopiuj je teraz. Google nie pokaże go ponownie. Spacje nie mają znaczenia podczas wklejania hasła do Delistd.

Zostaw to okno otwarte lub wklej hasło gdzieś tymczasowo do Kroku 5.

Używasz innego dostawcy? [Tabela dostawców](email-providers.md) wymienia, czego wymaga każdy z nich (iCloud i Fastmail także używają haseł aplikacji; Proton Mail wymaga aplikacji Bridge).

## Krok 3: Pobierz Delistd

Wybierz wiersz pasujący do Twojego komputera.

**macOS lub Linux z Homebrew** (otwórz aplikację Terminal i wklej te dwa wiersze):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows albo macOS/Linux bez Homebrew:**

1. Otwórz [stronę Releases](https://github.com/drumandbytes/delistd/releases/latest).
2. W sekcji **Assets** pobierz plik dla swojego systemu:
   - Windows: plik kończący się na `_windows_amd64.exe` (na przykład `delistd_<version>_windows_amd64.exe`)
   - Mac z układem Apple (M1 lub nowszy): `_darwin_arm64.tar.gz`
   - Mac z układem Intel: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (lub `_arm64` na ARM)
3. Umieść go w łatwo dostępnym miejscu, na przykład w folderze Pobrane. Na Macu lub w Linuksie kliknij dwukrotnie plik `.tar.gz`, aby go rozpakować.

Nie wiesz, jakiego Maca masz? Menu Apple > **About This Mac**: „Chip: Apple M…” oznacza układ Apple, „Processor: Intel” oznacza Intel.

Windows może przy pierwszym uruchomieniu pokazać niebieski ekran „Windows protected your PC”, ponieważ plik nie jest podpisany cyfrowo. Kliknij **More info**, a potem **Run anyway**. Jeśli na Macu pojawi się komunikat, że aplikacji nie można otworzyć, zobacz [Rozwiązywanie problemów](#rozwiązywanie-problemów).

## Krok 4: Uruchom Delistd

**Windows:** kliknij dwukrotnie pobrany plik `.exe`. Otworzy się czarne okno, a w przeglądarce otworzy się Delistd. Zostaw czarne okno otwarte: jego zamknięcie zatrzymuje Delistd.

**macOS (pobrany plik):** kliknij dwukrotnie rozpakowany plik `delistd`. Otworzy się Terminal, a w przeglądarce otworzy się Delistd. Jeśli macOS odmawia, zobacz [Rozwiązywanie problemów](#rozwiązywanie-problemów).

**macOS lub Linux z Homebrew:** otwórz aplikację **Terminal** (naciśnij Cmd+Spacja, wpisz `Terminal`, naciśnij Enter), wpisz `delistd` i naciśnij Enter.

**Linux (pobrany plik):** otwórz terminal w folderze z plikiem i uruchom `./delistd`.

Jeśli przeglądarka nie otworzy się sama, otwórz **<http://localhost:8080>**. Ten adres działa tylko na Twoim własnym komputerze. Aby użyć innego portu, uruchom zamiast tego `delistd serve -p 3000`.

## Krok 5: Uruchom kreatora konfiguracji

Strona prowadzi Cię przez trzy ekrany.

**1. Welcome.** Kliknij **Get Started**. Jeśli wolisz inny język, wybór w stopce strony przełącza cały interfejs (35 języków, zobacz [languages.md](languages.md)); wybór jest zapamiętywany w przeglądarce.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-pl-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-pl-light.webp" alt="Ekran Your Information" width="420">
</picture>

**2. Your Information.** Wpisz swoje imię i nazwisko, adres e-mail oraz, najlepiej, adres i kraj. Brokerzy dopasowują wnioski do rekordów na podstawie tych danych, więc im są dokładniejsze, tym więcej rekordów zostanie znalezionych. Zostaje to na Twoim komputerze. Pola opcjonalne (telefon, data urodzenia, dawne nazwiska) pomagają, ale nie są wymagane.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-pl-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-pl-light.webp" alt="Ekran Connect Your Email z wybranym Gmailem" width="420">
</picture>

**3. Connect Your Email.**

- **Email provider:** wybierz **Gmail** (lub swojego dostawcę). Ustawienia serwera wypełnią się automatycznie. Zignoruj listę rozwijaną **Server settings**.
- **Email address:** Twój adres Gmail.
- **App password:** wklej 16-znakowy kod z Kroku 2.
- Kliknij **Continue**.

Aby zamiast tego wysyłać ręcznie, kliknij **Skip — I'll send the emails myself** pod przyciskiem Continue i zostaw pola puste.

Następnie Delistd proponuje wysłanie **testowej wiadomości** do Ciebie. Kliknij ją, sprawdź skrzynkę odbiorczą (oraz folder spamu) i kontynuuj. Jeśli test się nie powiedzie, zobacz [Rozwiązywanie problemów](#rozwiązywanie-problemów).

## Krok 6: Wyślij pierwsze wnioski

1. Otwórz **Brokers** w górnym menu.
2. Kliknij **Send to All**. Delistd wysyła do 450 wiadomości dziennie (tuż poniżej limitu Gmaila) i kontynuuje przy następnym uruchomieniu, aż skontaktuje się z każdym brokerem.
3. Zostaw to na kilka dni. **Dashboard** pokazuje, kto odpowiedział i co wymaga Twojej uwagi.

Send to All wysyła e-maile do brokerów, którzy przyjmują wnioski e-mailem (ponad 1000 z 1300+ na liście). Pozostali przyjmują tylko formularz rezygnacji na własnej stronie; strona Brokers oznacza ich i linkuje formularz, a Ty wypełniasz je sam.

Niektórzy brokerzy odpowiadają linkiem do kliknięcia lub formularzem do wypełnienia. Delistd wyświetla je na stronie **Pipeline**, abyś widział, co wymaga Twojej uwagi. [Odpowiedzi brokerów](broker-replies.md) wyjaśniają, co oznacza każdy typ odpowiedzi.

Twój kraj decyduje o liście. Profile z UE, EOG i Wielkiej Brytanii wysyłają list RODO, a w języku brokera, jeśli istnieje tłumaczenie. Brazylia, Meksyk, Argentyna i Republika Południowej Afryki dostają list napisany pod własne prawo, a mieszkańcy Kolorado mogą wybrać list Colorado Privacy Act w **Settings**. Lista jest w [templates.md](templates.md).

Brokerzy z czasem znów umieszczają ludzi na listach, więc powtarzaj to co kilka tygodni. Aby Delistd robił to automatycznie, otwórz **Settings > Automation** i zainstaluj harmonogram.

## Wysyłanie ręczne

Przy wybranej opcji Skip Delistd nigdy niczego nie wysyła. Na stronie **Brokers** każdy broker ma link **Email** pokazujący gotową do wysłania wiadomość z przyciskiem **Open in mail app**. Wyślij ją ze swojej zwykłej aplikacji pocztowej, a następnie naciśnij **Mark sent**, aby Delistd to zapisał. Przy ponad 1300 brokerów jest to wolniejsze, dlatego wiele osób używa tego dla kilku ważnych i zostawia resztę Delistd.

## Rozwiązywanie problemów

**Strona „App passwords” informuje, że jest niedostępna.** Google ukrywa ją, gdy weryfikacja dwuetapowa jest wyłączona, na kontach z Advanced Protection oraz na wielu kontach służbowych lub szkolnych (Google Workspace), na których administrator ją wyłączył. Rozwiązanie: włącz weryfikację dwuetapową, użyj osobistego adresu Gmail albo skorzystaj z opcji Skip i wysyłaj ręcznie.

**Wiadomość testowa kończy się błędem „authentication failed” lub „username and password not accepted”.** Hasło aplikacji zostało wpisane błędnie lub unieważnione. Utwórz nowe w Kroku 2 i wklej je ponownie w **Settings**. Użyj hasła aplikacji, a nie hasła do Google.

**Wysyłanie zatrzymuje się z komunikatem „says the sending limit was reached”.** Twój dostawca poczty tymczasowo Cię ograniczył (dzienny limit lub zbyt wiele prób logowania z rzędu). Ustawienia są w porządku: nie twórz hasła aplikacji od nowa. Limity zwykle zerują się w ciągu 24 godzin, a Delistd wznawia pracę w miejscu zatrzymania przy następnym uruchomieniu. Jeśli to się powtarza, obniż `daily_send_limit` poniżej limitu swojego dostawcy.

**Wiadomość testowa nie przychodzi.** Sprawdź spam. Następnie sprawdź folder **Sent** w Gmailu: jeśli tam jest, wysłanie się udało.

**macOS: „can't be opened because Apple cannot check it for malicious software”.** Plik nie jest podpisany. Albo kliknij go prawym przyciskiem myszy, wybierz **Open**, a potem ponownie **Open**, albo uruchom raz w Terminalu, z folderu zawierającego plik:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` się nie ładuje.** Upewnij się, że czarne okno lub okno Terminala z Kroku 4 jest nadal otwarte. Jeśli inny program używa portu 8080, uruchom `delistd serve -p 3000` i odwiedź `http://localhost:3000`.

**Zamknąłem okno i Delistd przestał działać.** Uruchom go ponownie jak w Kroku 4. Twoje ustawienia i historia są zapisane i wrócą.

**Wolę nie zostawiać otwartego okna.** Użyj **Settings > Automation**, aby komputer uruchamiał Delistd według harmonogramu w tle.

Nadal utknąłeś? [Otwórz zgłoszenie](https://github.com/drumandbytes/delistd/issues/new) i napisz, który krok się nie powiódł i co pokazywał ekran. Nigdy nie wklejaj swojego hasła aplikacji do zgłoszenia.

## Co dalej

- Karta **Accounts** wymienia, gdzie usunąć konto w mediach społecznościowych, sklepach, serwisach randkowych i innych usługach, które nie przyjmują e-maili z prośbą o usunięcie: [account-checklist.md](account-checklist.md)
- [security.md](security.md): gdzie przechowywane są Twoje dane i hasła oraz co Delistd z nimi zrobi, a czego nie zrobi
- [broker-replies.md](broker-replies.md): co zrobić z każdym rodzajem odpowiedzi
- [multi-profile.md](multi-profile.md): wysyłanie także dla partnera lub krewnego
- [commands.md](commands.md): pełna dokumentacja poleceń i ustawień, gdy chcesz mieć większą kontrolę
