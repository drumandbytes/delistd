<!-- description: Konfiguracja krok po kroku dla nowych użytkowników: pobranie Delistd, utworzenie hasła aplikacji Gmail, uruchomienie kreatora konfiguracji i wysłanie pierwszych wniosków o usunięcie danych. -->

# Pierwsze kroki, krok po kroku

Ten przewodnik jest przeznaczony dla osób, które nigdy nie korzystały z wiersza poleceń ani z narzędzi hostowanych samodzielnie. Zajmuje około 15 minut. W razie trudności proszę przejść do sekcji [Rozwiązywanie problemów](#rozwiązywanie-problemów).

Delistd działa na własnym komputerze Pana/Pani i nie ma naszego serwera. Oto, dokąd trafiają dane:

- **Dostawca poczty** (Gmail itp.): otrzymuje wiadomości wysyłane przez Delistd i pozwala mu czytać odpowiedzi, z użyciem hasła aplikacji.
- **Brokerzy danych**: otrzymują wnioski o usunięcie danych, które zawierają imię i nazwisko oraz wszelkie wprowadzone dane. Formularze rezygnacji i linki potwierdzające otwierają także strony internetowe brokerów. Otrzymuje je każdy broker, do którego Państwo piszą, także ci, którzy nic o Państwu nie mają.
- **GitHub**: tylko jeśli zostanie kliknięte „update broker list” (lub uruchomione `delistd update-brokers`), a wtedy Delistd pobiera publiczny plik. Żadne dane użytkownika nie są wysyłane.
- **Agent AI**: tylko jeśli zostanie włączona eksperymentalna [funkcja MCP](mcp.md).

Nic nie trafia do projektu Delistd i nie ma śledzenia ani telemetrii.

## Przed rozpoczęciem

Potrzebne są:

- Komputer z systemem macOS, Windows lub Linux. Delistd nie jest aplikacją mobilną.
- Adres e-mail, z którego mają być wysyłane wnioski (działają Gmail, iCloud, Fastmail i inne). Delistd wysyła z niego każdy wniosek, więc odpowiedzi brokerów trafiają do skrzynki odbiorczej Pana/Pani.
- Imię i nazwisko oraz, jeśli ma to pomóc brokerom w niezawodnym znalezieniu danej osoby, adres pocztowy.

Umiejętność programowania nie jest potrzebna.

## Krok 1: Decyzja, jak będą wysyłane wiadomości

Delistd może wysyłać wiadomości w imieniu użytkownika albo przekazywać mu je do samodzielnego wysłania. Proszę wybrać teraz jedną opcję, ponieważ od niej zależy, co zostanie wpisane później.

| | Delistd wysyła je | Wysyła się je samodzielnie |
|---|---|---|
| Konfiguracja | Jeden dodatkowy krok: utworzenie hasła aplikacji (poniżej) | Nic do skonfigurowania |
| Hasło przekazane Delistd | Hasło aplikacji, nie prawdziwe hasło | Brak |
| Wysiłek na jednego brokera | Żaden przy wysyłce; niektóre odpowiedzi wymagają Państwa działania | Otwarcie, sprawdzenie i wysłanie każdej wiadomości ręcznie |
| Dobre dla | Większości osób | Osób, które nie chcą dawać żadnemu narzędziu dostępu do poczty |

Jeśli wybrana zostanie opcja „wysyłam samodzielnie”, można przejść od razu do [Kroku 5](#krok-5-uruchomienie-kreatora-konfiguracji) i na stronie poczty wybrać opcję **Pomiń**. Jak to działa, opisano w sekcji [Wysyłanie ręczne](#wysyłanie-ręczne).

## Krok 2: Uzyskanie hasła aplikacji (Gmail)

Delistd nie prosi o hasło do Google. Prosi o **hasło aplikacji**, czyli osobne, 16-znakowe hasło, które Google generuje dla jednej aplikacji. Pozwala ono tylko wysyłać i czytać pocztę, można je usunąć w dowolnym momencie, a prawdziwe hasło do Google pozostaje prywatne.

Delistd nie używa opcji „Zaloguj się przez Google” (OAuth). Google wymaga w tym celu przeglądu aplikacji, którego samodzielnie hostowane narzędzie open source nie jest w stanie rozsądnie przejść. Hasło aplikacji jest obsługiwaną alternatywą.

1. Proszę przejść na [myaccount.google.com/security](https://myaccount.google.com/security) i zalogować się.
2. Proszę znaleźć **2-Step Verification** (weryfikację dwuetapową). Jeśli widnieje przy niej **Off**, należy ją włączyć i postępować zgodnie ze wskazówkami (wystarczy numer telefonu lub aplikacja uwierzytelniająca). Bez niej hasła aplikacji nie są dostępne.
3. Proszę otworzyć [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Jeśli strona informuje, że ustawienie „isn't available for your account”, zobacz [Rozwiązywanie problemów](#rozwiązywanie-problemów).
4. Proszę wpisać nazwę, na przykład `Delistd`, i kliknąć **Create**.
5. Google wyświetla 16-znakowe hasło w żółtym polu, na przykład `abcd efgh ijkl mnop`. Proszę skopiować je teraz. Google nie pokaże go ponownie. Spacje nie mają znaczenia podczas wklejania hasła do Delistd.

Proszę zostawić to okno otwarte lub wkleić hasło gdzieś tymczasowo do Kroku 5.

Używa Pan/Pani innego dostawcy? [Tabela dostawców](email-providers.md) wymienia, czego wymaga każdy z nich (iCloud i Fastmail także używają haseł aplikacji; Proton Mail wymaga aplikacji Bridge).

## Krok 3: Pobranie Delistd

Proszę wybrać wiersz pasujący do komputera.

**macOS lub Linux z Homebrew** (należy otworzyć aplikację Terminal i wkleić te dwa wiersze):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows albo macOS/Linux bez Homebrew:**

1. Proszę otworzyć [stronę Releases](https://github.com/drumandbytes/delistd/releases/latest).
2. W sekcji **Assets** proszę pobrać plik dla swojego systemu:
   - Windows: plik kończący się na `_windows_amd64.exe` (na przykład `delistd_<version>_windows_amd64.exe`)
   - Mac z układem Apple (M1 lub nowszy): `_darwin_arm64.tar.gz`
   - Mac z układem Intel: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (lub `_arm64` na ARM)
3. Proszę umieścić go w łatwo dostępnym miejscu, na przykład w folderze Pobrane. Na Macu lub w Linuksie należy kliknąć dwukrotnie plik `.tar.gz`, aby go rozpakować.

Nie wiadomo, jakiego Maca Pan/Pani ma? Menu Apple > **About This Mac**: „Chip: Apple M…” oznacza układ Apple, „Processor: Intel” oznacza Intel.

Windows może przy pierwszym uruchomieniu pokazać niebieski ekran „Windows protected your PC”, ponieważ plik nie jest podpisany cyfrowo. Proszę kliknąć **More info**, a potem **Run anyway**. Jeśli na Macu pojawi się komunikat, że aplikacji nie można otworzyć, zobacz [Rozwiązywanie problemów](#rozwiązywanie-problemów).

## Krok 4: Uruchomienie Delistd

**Windows:** należy kliknąć dwukrotnie pobrany plik `.exe`. Otworzy się czarne okno, a w przeglądarce otworzy się Delistd. Proszę zostawić czarne okno otwarte: jego zamknięcie zatrzymuje Delistd.

**macOS (pobrany plik):** należy kliknąć dwukrotnie rozpakowany plik `delistd`. Otworzy się Terminal, a w przeglądarce otworzy się Delistd. Jeśli macOS odmawia, zobacz [Rozwiązywanie problemów](#rozwiązywanie-problemów).

**macOS lub Linux z Homebrew:** należy otworzyć aplikację **Terminal** (nacisnąć Cmd+Spacja, wpisać `Terminal`, nacisnąć Enter), wpisać `delistd` i nacisnąć Enter.

**Linux (pobrany plik):** należy otworzyć terminal w folderze z plikiem i uruchomić `./delistd`.

Jeśli przeglądarka nie otworzy się sama, proszę otworzyć **<http://localhost:8080>**. Ten adres działa tylko na własnym komputerze. Aby użyć innego portu, należy uruchomić zamiast tego `delistd serve -p 3000`.

## Krok 5: Uruchomienie kreatora konfiguracji

Strona prowadzi przez trzy ekrany.

**1. Witamy.** Proszę kliknąć **Zacznij**. Jeśli ktoś woli inny język, wybór w stopce strony przełącza cały interfejs (35 języków, zobacz [languages.md](languages.md)); wybór jest zapamiętywany w przeglądarce.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-pl-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-pl-light.webp" alt="Ekran „Pana/Pani dane”" width="420">
</picture>

**2. Pana/Pani dane.** Proszę wpisać imię i nazwisko, adres e-mail oraz, najlepiej, adres i kraj. Brokerzy dopasowują wnioski do rekordów na podstawie tych danych, więc im są dokładniejsze, tym więcej rekordów zostanie znalezionych. Dane zostają na komputerze Pana/Pani. Pola opcjonalne (telefon, data urodzenia, dawne nazwiska) pomagają, ale nie są wymagane. Każda firma, do której Państwo piszą, otrzymuje wypełnione pola, więc pola opcjonalne to kwestia wyboru.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-pl-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-pl-light.webp" alt="Ekran „Połączenie poczty” z wybranym Gmailem" width="420">
</picture>

**3. Połączenie poczty.**

- **Dostawca poczty:** należy wybrać **Gmail** (lub innego dostawcę). Ustawienia serwera wypełnią się automatycznie. Listę rozwijaną **Ustawienia serwera** można zignorować.
- **Adres e-mail:** adres Gmail Pana/Pani.
- **Hasło aplikacji:** należy wkleić 16-znakowy kod z Kroku 2.
- Proszę kliknąć **Dalej**.

Aby zamiast tego wysyłać ręcznie, należy kliknąć **Pomiń - wiadomości wyślę samodzielnie** pod przyciskiem **Dalej** i zostawić pola puste.

Następnie Delistd proponuje wysłanie **testowej wiadomości** do użytkownika. Proszę ją kliknąć, sprawdzić skrzynkę odbiorczą (oraz folder spamu) i kontynuować. Jeśli test się nie powiedzie, zobacz [Rozwiązywanie problemów](#rozwiązywanie-problemów).

## Krok 6: Wysłanie pierwszych wniosków

1. Proszę otworzyć **Brokerzy** w górnym menu. Proszę przeczytać **Przed pierwszą wysyłką**: widać tam, ile firm otrzymałoby e-mail i które Państwa dane zawiera każdy list. Delistd nie wie, które z nich przechowują Państwa dane: wiele odpowie, że nic nie ma, a wysłanego e-maila nie da się cofnąć.
2. Proszę wybrać, kto ma otrzymać wnioski, w razie potrzeby zaznaczyć „Wysyłaj tylko dane potrzebne do odnalezienia moich rekordów” i nacisnąć **Zapisz i zezwól na wysyłkę**. Aby najpierw sprawdzić, proszę otworzyć **Zaawansowane filtry wysyłki** i nacisnąć **Podgląd: Wyślij do wszystkich**.
3. Proszę kliknąć **Wyślij do wszystkich**. Najpierw pojawi się prośba o potwierdzenie, ile firm otrzyma teraz e-mail. Delistd wysyła do 450 wiadomości dziennie (tuż poniżej limitu Gmaila) i kontynuuje przy następnym uruchomieniu, aż skontaktuje się z każdym brokerem.
4. Proszę zostawić to na kilka dni. **Pulpit** pokazuje, kto odpowiedział i co wymaga uwagi Pana/Pani.

„Wyślij do wszystkich” wysyła e-maile do brokerów, którzy przyjmują wnioski e-mailem (ponad 1000 z 1400+ na liście). Pozostali przyjmują tylko formularz rezygnacji na własnej stronie; strona Brokerzy oznacza ich i linkuje formularz, a wypełnia się je samodzielnie.

Niektórzy brokerzy odpowiadają linkiem do kliknięcia lub formularzem do wypełnienia. Delistd wyświetla je na stronie **Przebieg**, aby było widać, co wymaga uwagi. [Odpowiedzi brokerów](broker-replies.md) wyjaśniają, co oznacza każdy typ odpowiedzi.

Kraj użytkownika decyduje o tym, które pismo zostanie wysłane. Profile z UE i EOG wysyłają pismo RODO, w języku brokera, jeśli istnieje tłumaczenie. 20 krajów z pismem opartym na prawie lokalnym, od Wielkiej Brytanii, Brazylii i Meksyku po Turcję, Arabię Saudyjską i Singapur, dostaje pismo napisane pod własne prawo (pismo UK GDPR jest po angielsku), a mieszkańcy Kolorado mogą wybrać pismo Colorado Privacy Act w **Ustawieniach**. Wykaz pism jest w [templates.md](templates.md).

Brokerzy z czasem znów umieszczają ludzi na listach, więc warto powtarzać to co kilka tygodni. Aby Delistd robił to automatycznie, należy otworzyć **Ustawienia > Automatyzacja** i zainstalować harmonogram.

## Wysyłanie ręczne

Przy wybranej opcji Pomiń Delistd nigdy niczego nie wysyła. Na stronie **Brokerzy** każdy broker ma link **E-mail** pokazujący gotową do wysłania wiadomość z przyciskiem **Otwórz w aplikacji pocztowej**. Należy wysłać ją ze zwykłej aplikacji pocztowej, a następnie nacisnąć **Oznacz jako wysłane**, aby Delistd to zapisał. Przy ponad 1400 brokerów jest to wolniejsze, dlatego wiele osób używa tego dla kilku ważnych i zostawia resztę Delistd.

## Rozwiązywanie problemów

**Strona „App passwords” informuje, że jest niedostępna.** Google ukrywa ją, gdy weryfikacja dwuetapowa jest wyłączona, na kontach z Advanced Protection oraz na wielu kontach służbowych lub szkolnych (Google Workspace), na których administrator ją wyłączył. Rozwiązanie: włączyć weryfikację dwuetapową, użyć osobistego adresu Gmail albo skorzystać z opcji Pomiń i wysyłać ręcznie.

**Wiadomość testowa kończy się błędem „authentication failed” lub „username and password not accepted”.** Hasło aplikacji zostało wpisane błędnie lub unieważnione. Należy utworzyć nowe w Kroku 2 i wkleić je ponownie w **Ustawieniach**. Należy użyć hasła aplikacji, a nie hasła do Google.

**Wysyłanie zatrzymuje się z komunikatem „says the sending limit was reached”.** Dostawca poczty tymczasowo ograniczył konto (dzienny limit lub zbyt wiele prób logowania z rzędu). Ustawienia są w porządku: nie trzeba tworzyć hasła aplikacji od nowa. Limity zwykle zerują się w ciągu 24 godzin, a Delistd wznawia pracę w miejscu zatrzymania przy następnym uruchomieniu. Jeśli to się powtarza, należy obniżyć `daily_send_limit` poniżej limitu swojego dostawcy.

**Wiadomość testowa nie przychodzi.** Proszę sprawdzić spam. Następnie proszę sprawdzić folder **Wysłane** w Gmailu: jeśli tam jest, wysłanie się udało.

**macOS: „can't be opened because Apple cannot check it for malicious software”.** Plik nie jest podpisany. Można albo kliknąć go prawym przyciskiem myszy, wybrać **Open**, a potem ponownie **Open**, albo uruchomić raz w Terminalu, z folderu zawierającego plik:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` się nie ładuje.** Proszę upewnić się, że czarne okno lub okno Terminala z Kroku 4 jest nadal otwarte. Jeśli inny program używa portu 8080, należy uruchomić `delistd serve -p 3000` i odwiedzić `http://localhost:3000`.

**Zamknąłem okno i Delistd przestał działać.** Należy uruchomić go ponownie jak w Kroku 4. Ustawienia i historia są zapisane i wrócą.

**Wolę nie zostawiać otwartego okna.** Należy użyć **Ustawienia > Automatyzacja**, aby komputer uruchamiał Delistd według harmonogramu w tle.

Nadal nie udaje się przejść dalej? [Proszę otworzyć zgłoszenie](https://github.com/drumandbytes/delistd/issues/new) i napisać, który krok się nie powiódł i co pokazywał ekran. Proszę nigdy nie wklejać hasła aplikacji do zgłoszenia.

## Co dalej

- Karta **Konta** wymienia, gdzie usunąć konto w mediach społecznościowych, sklepach, serwisach randkowych i innych usługach, które nie przyjmują e-maili z prośbą o usunięcie: [account-checklist.md](account-checklist.md)
- [security.md](security.md): gdzie przechowywane są dane i hasła oraz co Delistd z nimi zrobi, a czego nie zrobi
- [broker-replies.md](broker-replies.md): co zrobić z każdym rodzajem odpowiedzi
- [multi-profile.md](multi-profile.md): wysyłanie także dla partnera lub krewnego
- [commands.md](commands.md): pełna dokumentacja poleceń i ustawień, gdy potrzebna jest większa kontrola
