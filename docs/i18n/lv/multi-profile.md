<!-- description: Sūtiet un izsekojiet dzēšanas pieprasījumus vairāk nekā vienai personai no vienas Delistd instalācijas, ar pilnībā atsevišķu vēsturi katram profilam. -->

# Vairāki profili

Viena instalācija var sūtīt un izsekot dzēšanas pieprasījumus vairāk nekā vienai identitātei (laulātajam, ģimenes loceklim) no vienas konfigurācijas, brokeru saraksta un iesūtnes, saglabājot katra profila vēsturi, procesa statusu un sūtīšanas uzdevumus atsevišķi. Lielākajai daļai instalāciju vajag tikai profilu, ko izveido `delistd init`; viss turpmāk minētais ir svarīgs, tiklīdz palaižat `delistd profile add`.

Instalācijai ar vienu profilu izmaiņas nav vajadzīgas. `config.Load` pārceļ mantoto augšējā līmeņa bloku `profile:` (pirms 0.11) uz `profiles:` kā `id: default` un saglabā oriģinālu kā `config.yaml.1x.bak`. Vēsturē tabulām `removal_requests`, `broker_responses` un `pending_tasks` pievienota kolonna `profile_id TEXT NOT NULL DEFAULT 'default'`, kas aizpilda visas vecās rindas; to pārbauda `TestMigrationBackfillsExistingRowsToDefaultProfile`.

## Konfigurācija

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` ir atrisinātais saraksts (viens tukšs `default` pirms iestatīšanas); `PrimaryProfile()` ir ieraksts `default`, citādi pirmais, un tieši to rediģē `init`.
- `GetProfile(id)` atrisina vienu: tukšs `id` ar vienu profilu ir šis profils, tukšs `id` ar vairākiem ir kļūda ar ID sarakstu (tāpēc `--profile` ir “obligāts, ja nav viennozīmīgs”), un netukšs `id` sakrīt neatkarīgi no reģistra vai dod kļūdu.
- `Validate()` pārbauda katru profilu (unikāli ID neatkarīgi no reģistra, obligāts vārds un e-pasts).

Kods atrodas `internal/config/profiles.go` un `mail.go`.

### Atsevišķi e-pasta konti katram profilam

Pēc noklusējuma katrs profils koplieto augšējā līmeņa blokus `email:` (SMTP) un `inbox:` (IMAP). Profils tā vietā var iestatīt savu bloku `mail:`, lai katras personas pieprasījumi neuzkrātos vienā adresē, kas samazina sūtīšanas limitus uz brokeri un atvieglo atbilžu piesaisti ([#75](https://github.com/drumandbytes/delistd/issues/75)):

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

Abi lauki nav obligāti: profils var sūtīt no sava konta un tomēr koplietot noklusējuma iesūtni vai otrādi. Pakalpojumu sniedzējiem, kas tikai sūta (Amazon SES), norāda tikai `email`, tāpēc to atbildes nonāk koplietotajā iesūtnē.

`EmailForProfile(p)` un `InboxForProfile(p)` atgriež spēkā esošo kontu (pārrakstu, citādi koplietoto bloku); katrs sūtīšanas ceļš iet caur `EmailForProfile`. `ConfiguredInboxes()` uzskaita katru atšķirīgu iespējoto iesūtni visos profilos, atkārtojumus izslēdzot pēc adreses: `delistd monitor` skenē katru (vienlaikus tikai ar `--watch`; katrai iesūtnei ir 5 minūšu skenēšanas taimauts), savukārt tīmekļa saskarnes skenēšana, atkārtota skenēšana un reklasificēšana aptver tikai aktīvā profila iesūtni, tāpēc palaidiet `monitor`, lai aptvertu visas. `delistd profile add|edit` un tīmekļa profila veidlapas (`partials/mail-account.html`, `mailform.go`) iestata pārrakstu ar tām pašām sagatavēm kā iestatīšana.

## Vēstures norobežošana

Gandrīz katra `history.Store` metode pieņem `profileID` un pēc tā filtrē. Viena ir apzināti globāla, `GetAllBrokerResponses`, jo tā darbojas ar vienu koplietoto iesūtni.

**Koplietota iesūtne.** Pastkaste, ko koplieto vairāki profili, satur visu viņu atbildes kopā, tāpēc atbilde tiek piesaistīta profilam, kas patiešām rakstīja šim brokerim, nevis tam, kas ir aktīvs skenēšanu veicošajā sesijā. `Store.ResolveProfileForReply(brokerID, refs)` vispirms meklē `removal_requests` rindu, kuras `Message-ID` atbilde citē (`In-Reply-To`, tad `References`, bez reģistrjutības, leņķiekavas tiek ignorētas). Tikai tad, ja neviena neatbilst, tiek izmantots `ResolveProfileForBroker`, jaunākais pieprasījums šim brokerim visos profilos (tad `default`). `inbox.RecordReply` to izsauc par katru e-pastu, pirms saglabā klasificēto atbildi. Tāpēc divi profili, kas rakstīja vienam brokerim, katrs saņem savu atbildi, kad tā citē viņu ziņojumu.

**Koplietots dienas limits.** Pakalpojuma sniedzēja sūtīšanas limits pieder kontam, tāpēc `options.daily_send_limit` tiek skaitīts uz pastkasti: `Config.MailboxProfileIDs` uzskaita katru profilu, kas sūta caur to pašu SMTP hostu un lietotājvārdu (bez reģistrjutības), un `send` skaita pēdējo 24 stundu sūtījumus no visiem tiem. Profils ar savu `mail.email` kontu skaita tikai sevi. Konta dzēšanas e-pasti tiek ieskaitīti tajā pašā kopsummā. Tāpēc profili, kas koplieto vienu kontu, koplieto vienu limitu, nevis katram savu.

## CLI

Globālais karodziņš `--profile <id>` iet caur `resolveProfile(cfg)` un attiecas uz `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` un `mark-sent`. `profile list|add|edit|remove` pārvalda ierakstus. Atkārtota `init` palaišana esošai konfigurācijai saglabā profilus, kas pievienoti ar `profile add`, un uztur ierakstu `default` sinhronizētu ar laukiem, ko tikko ievadījāt no jauna.

## Tīmekļa saskarne

- Aktīvais profils ir vienkārša sīkdatne `delistd_profile`, nevis `SessionStore`, kas pastāv tikai iestatīšanas vednim. `Server.activeProfile(r)` to validē pret konfigurētajiem profiliem un, ja neder, izmanto pirmo.
- `POST /api/profile` (`handleAPISwitchProfile`) validē `profile_id`, iestata sīkdatni un novirza uz tā paša izcelsmes `redirect` vērtību.
- Katras lapas veidnes dati satur `Profiles`, `ActiveProfile` un `CurrentPath`, lai navigācija varētu attēlot pārslēdzēju (automātiski iesniedzamu `<select>`, kas redzams tikai ar vairāk nekā vienu profilu), neprasot to katram apstrādātājam atsevišķi pieslēgt.
- Sūtīšanas uzdevumi satur `ProfileID`, un `JobManager.GetActive(profileID)` un `CreateIfNoActive(total, profileID)` ir norobežoti pēc profila, tāpēc divi profili var sūtīt vienlaikus bez konflikta “job already active”.

## Datu ceļa pievienošana katram profilam

Jauna `history.Store` metode vai tīmekļa vai CLI ceļš, kas skar lietotājam specifiskus datus, pieņem `profileID` un pēc tā filtrē, tāpat kā esošie. Ja dati nāk no koplietotās iesūtnes, noskaidrojiet īpašnieku ar `ResolveProfileForBroker`, nevis izmantojiet aktīvo profilu.
