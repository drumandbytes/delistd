<!-- description: Wysyłanie i śledzenie wniosków o usunięcie danych dla więcej niż jednej osoby z jednej instalacji Delistd, z całkowicie oddzielną historią każdego profilu. -->

# Wiele profili

Jedna instalacja może wysyłać i śledzić wnioski o usunięcie danych dla więcej niż jednej tożsamości (małżonka, członka rodziny) z tej samej konfiguracji, listy brokerów i skrzynki odbiorczej, przy czym historia, status pipeline i zadania wysyłania każdego profilu są oddzielne. Większość instalacji potrzebuje tylko profilu tworzonego przez `delistd init`; wszystko poniżej ma znaczenie dopiero wtedy, gdy zostanie uruchomione `delistd profile add`.

Instalacja z jednym profilem nie wymaga żadnych zmian. `config.Load` przenosi dawny blok `profile:` z najwyższego poziomu (sprzed 0.11) do `profiles:` jako `id: default` i zachowuje oryginał jako `config.yaml.1x.bak`. W historii do `removal_requests`, `broker_responses` i `pending_tasks` dodano kolumnę `profile_id TEXT NOT NULL DEFAULT 'default'`, która uzupełnia każdy stary wiersz; sprawdza to `TestMigrationBackfillsExistingRowsToDefaultProfile`.

## Konfiguracja

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` to rozwiązana lista (jeden pusty `default` przed konfiguracją); `PrimaryProfile()` to wpis `default`, a w jego braku pierwszy, i to jego edytuje `init`.
- `GetProfile(id)` rozwiązuje jeden profil: pusty `id` przy jednym profilu oznacza ten profil, pusty `id` przy kilku jest błędem z listą identyfikatorów (dlatego `--profile` jest „wymagane, gdy niejednoznaczne”), a niepusty `id` dopasowuje się bez względu na wielkość liter lub kończy błędem.
- `Validate()` sprawdza każdy profil (unikalne identyfikatory bez względu na wielkość liter, wymagane imię i nazwisko oraz e-mail).

Kod znajduje się w `internal/config/profiles.go` i `mail.go`.

### Osobne konta e-mail dla profili

Domyślnie każdy profil współdzieli bloki `email:` (SMTP) i `inbox:` (IMAP) z najwyższego poziomu. Profil może zamiast tego ustawić własny blok `mail:`, dzięki czemu wnioski każdej osoby nie piętrzą się na jednym adresie, co obniża limity wysyłki na brokera i ułatwia przypisywanie odpowiedzi ([#75](https://github.com/drumandbytes/delistd/issues/75)):

```yaml
profiles:
  - id: spouse
    first_name: ...
    mail:
      email:               # replaces the shared email: block for this profile's sends
        from: spouse@example.org
        smtp: { host: smtp.fastmail.com, port: 465, username: spouse@example.org, password: app-password }
      inbox:               # replaces the shared inbox: block for this profile's replies
        enabled: true
        provider: fastmail # a preset id fills server and port, or set them directly
        email: spouse@example.org
        password: app-password
```

Każde z pól jest opcjonalne: profil może wysyłać z własnego konta i nadal współdzielić domyślną skrzynkę odbiorczą albo odwrotnie. Dostawcy tylko do wysyłania (Amazon SES) dostają wyłącznie `email`, więc ich odpowiedzi wracają do wspólnej skrzynki.

`EmailForProfile(p)` i `InboxForProfile(p)` zwracają obowiązujące konto (nadpisanie, a w jego braku wspólny blok); każda ścieżka wysyłania przechodzi przez `EmailForProfile`. `ConfiguredInboxes()` wymienia każdą odrębną włączoną skrzynkę ze wszystkich profili, z deduplikacją według adresu: `delistd monitor` skanuje każdą (współbieżnie tylko przy `--watch`; każda skrzynka jest ograniczona 5-minutowym limitem czasu skanowania), natomiast skanowanie, ponowne skanowanie i reklasyfikacja w interfejsie webowym obejmują wyłącznie skrzynkę aktywnego profilu, więc aby objąć wszystkie, należy uruchomić `monitor`. `delistd profile add|edit` oraz formularze profilu w interfejsie webowym (`partials/mail-account.html`, `mailform.go`) ustawiają nadpisanie z tymi samymi presetami co podczas konfiguracji.

## Zakres historii

Niemal każda metoda `history.Store` przyjmuje `profileID` i filtruje według niego. Jedna jest celowo globalna, `GetAllBrokerResponses`, ponieważ działa na jednej wspólnej skrzynce odbiorczej.

**Wspólna skrzynka.** Skrzynka współdzielona przez kilka profili zawiera wszystkie ich odpowiedzi razem, więc odpowiedź jest przypisywana profilowi, który faktycznie wysłał wiadomość do tego brokera, a nie profilowi aktywnemu w sesji wykonującej skanowanie. `Store.ResolveProfileForReply(brokerID, refs)` najpierw szuka wiersza `removal_requests`, którego `Message-ID` cytuje odpowiedź (`In-Reply-To`, potem `References`, bez rozróżniania wielkości liter, nawiasy ostre ignorowane). Dopiero gdy żaden nie pasuje, wraca do `ResolveProfileForBroker`, czyli najnowszego wniosku do tego brokera we wszystkich profilach (potem `default`). `inbox.RecordReply` wywołuje to dla każdej wiadomości przed zapisaniem sklasyfikowanej odpowiedzi. Dwa profile, które pisały do tego samego brokera, dostają więc każdy własną odpowiedź, gdy cytuje ona ich wiadomość.

**Wspólny dzienny limit.** Limit wysyłania dostawcy należy do konta, więc `options.daily_send_limit` jest liczony na skrzynkę: `Config.MailboxProfileIDs` wymienia każdy profil wysyłający przez ten sam host SMTP i nazwę użytkownika (bez rozróżniania wielkości liter), a `send` liczy wysyłki z ostatnich 24 godzin ze wszystkich z nich. Profil z własnym kontem `mail.email` liczy tylko siebie. E-maile usuwające konto wliczają się do tej samej sumy. Profile dzielące jedno konto dzielą więc jeden limit, a nie po jednym.

## CLI

Globalna flaga `--profile <id>` przechodzi przez `resolveProfile(cfg)` i dotyczy `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` i `mark-sent`. `profile list|add|edit|remove` zarządzają wpisami. Ponowne uruchomienie `init` na istniejącej konfiguracji zachowuje profile dodane przez `profile add` i utrzymuje wpis `default` w zgodzie z polami, które właśnie wpisano ponownie.

## Interfejs webowy

- Aktywny profil to zwykłe ciasteczko `delistd_profile`, a nie `SessionStore`, który istnieje tylko dla kreatora konfiguracji. `Server.activeProfile(r)` waliduje je względem skonfigurowanych profili i w razie potrzeby wraca do pierwszego.
- `POST /api/profile` (`handleAPISwitchProfile`) waliduje `profile_id`, ustawia ciasteczko i przekierowuje do wartości `redirect` z tego samego źródła.
- Dane szablonu każdej strony zawierają `Profiles`, `ActiveProfile` i `CurrentPath`, więc nawigacja może wyświetlić przełącznik (automatycznie wysyłany `<select>`, widoczny tylko przy więcej niż jednym profilu) bez konieczności podłączania go w każdym handlerze.
- Zadania wysyłania niosą `ProfileID`, a `JobManager.GetActive(profileID)` i `CreateIfNoActive(total, profileID)` są ograniczone do profilu, więc dwa profile mogą wysyłać jednocześnie bez konfliktu „job already active”.

## Dodawanie ścieżki danych dla profilu

Nowa metoda `history.Store` albo ścieżka webowa lub CLI, która dotyka danych specyficznych dla użytkownika, przyjmuje `profileID` i filtruje według niego, tak jak istniejące. Jeśli dane pochodzą ze wspólnej skrzynki odbiorczej, należy ustalić właściciela za pomocą `ResolveProfileForBroker`, zamiast używać aktywnego profilu.
