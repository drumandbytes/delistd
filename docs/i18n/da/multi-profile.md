<!-- description: Send og følg anmodninger om sletning for mere end én person fra én Delistd-installation, med fuldstændig adskilt historik pr. profil. -->

# Flere profiler

Én installation kan sende og følge anmodninger om sletning for mere end én identitet (en ægtefælle, et familiemedlem) fra den samme konfiguration, mæglerliste og indbakke, med hver profils historik, pipeline-status og afsendelsesjob holdt adskilt. De fleste installationer har kun brug for den profil, `delistd init` opretter; alt nedenfor har betydning, når du kører `delistd profile add`.

En installation med én profil kræver ingen ændringer. `config.Load` flytter en ældre `profile:`-blok på øverste niveau (før 0.11) over i `profiles:` som `id: default` og beholder originalen som `config.yaml.1x.bak`. I historikken blev en kolonne `profile_id TEXT NOT NULL DEFAULT 'default'` tilføjet til `removal_requests`, `broker_responses` og `pending_tasks`, som udfylder alle gamle rækker; `TestMigrationBackfillsExistingRowsToDefaultProfile` kontrollerer det.

## Konfiguration

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` er den opløste liste (én tom `default` før opsætning); `PrimaryProfile()` er `default`-posten, ellers den første, og er det, `init` redigerer.
- `GetProfile(id)` opløser én: et tomt `id` med én enkelt profil er den profil, et tomt `id` med flere er en fejl, der lister id'erne (det er derfor, `--profile` er "påkrævet, hvis tvetydigt"), og et ikke-tomt `id` matcher uden forskel på store og små bogstaver eller giver en fejl.
- `Validate()` kontrollerer hver profil (unikke id'er uden forskel på store og små bogstaver, navn og e-mail påkrævet).

Koden findes i `internal/config/profiles.go` og `mail.go`.

### E-mailkonti pr. profil

Som standard deler hver profil de øverste blokke `email:` (SMTP) og `inbox:` (IMAP). En profil kan i stedet sætte sin egen `mail:`-blok, så hver persons anmodninger ikke hober sig op på én adresse, hvilket sænker afsendelsesgrænserne pr. mægler og gør svar lettere at henføre ([#75](https://github.com/drumandbytes/delistd/issues/75)):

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

Begge felter er valgfrie: en profil kan sende fra sin egen konto og stadig dele standardindbakken, eller omvendt. Udbydere, der kun kan sende (Amazon SES), får kun `email`, så deres svar falder tilbage til den fælles indbakke.

`EmailForProfile(p)` og `InboxForProfile(p)` returnerer den gældende konto (tilsidesættelsen, ellers den fælles blok); hver afsendelsesvej går gennem `EmailForProfile`. `ConfiguredInboxes()` lister hver særskilt aktiveret indbakke på tværs af profiler, dubletter fjernet efter adresse: `delistd monitor` scanner hver (samtidigt kun under `--watch`; hver indbakke er begrænset af en scanningstimeout på 5 minutter), mens weblinjefladens scan, rescan og reclassify kun dækker den aktive profils indbakke, så kør `monitor` for dem alle. `delistd profile add|edit` og weblinjefladens profilformularer (`partials/mail-account.html`, `mailform.go`) sætter tilsidesættelsen med de samme forvalg som ved opsætning.

## Afgrænsning af historik

Næsten hver `history.Store`-metode tager et `profileID` og filtrerer efter det. Én er bevidst global, `GetAllBrokerResponses`, fordi den virker på den ene fælles indbakke.

**Delt indbakke.** En postkasse, der deles af flere profiler, bærer alle deres svar sammen, så et svar henføres til den profil, der faktisk sendte e-mail til den mægler, ikke til den profil, der er aktiv i den session, der udfører scanningen. `Store.ResolveProfileForReply(brokerID, refs)` leder først efter den `removal_requests`-række, hvis `Message-ID` svaret citerer (`In-Reply-To`, derefter `References`, uden forskel på store og små bogstaver, vinkelparenteser ignoreres). Kun hvis ingen passer, falder den tilbage på `ResolveProfileForBroker`, den seneste anmodning til den mægler på tværs af alle profiler (derefter `default`). `inbox.RecordReply` kalder den for hver e-mail, før det klassificerede svar gemmes. To profiler, der har skrevet til samme mægler, får derfor hver deres svar, når det citerer deres besked.

**Delt daglig grænse.** Udbyderens sendegrænse hører til kontoen, så `options.daily_send_limit` tælles pr. postkasse: `Config.MailboxProfileIDs` lister hver profil, der sender gennem samme SMTP-vært og brugernavn (uden forskel på store og små bogstaver), og `send` tæller de seneste 24 timers afsendelser fra dem alle. En profil med sin egen `mail.email`-konto tæller kun sig selv. E-mails om kontosletning tæller med i samme total. Profiler, der deler én konto, deler derfor én grænse og ikke hver sin.

## CLI

Det globale flag `--profile <id>` går gennem `resolveProfile(cfg)` og gælder for `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` og `mark-sent`. `profile list|add|edit|remove` administrerer posterne. Hvis du kører `init` igen på en eksisterende konfiguration, beholdes de profiler, der er tilføjet med `profile add`, og en `default`-post holdes synkroniseret med de felter, du lige har indtastet igen.

## Weblinjeflade

- Den aktive profil er en almindelig cookie, `delistd_profile`, ikke `SessionStore`, som kun findes til opsætningsguiden. `Server.activeProfile(r)` validerer den mod de konfigurerede profiler og falder tilbage til den første.
- `POST /api/profile` (`handleAPISwitchProfile`) validerer `profile_id`, sætter cookien og omdirigerer til en `redirect`-værdi med samme oprindelse.
- Hver sides skabelondata bærer `Profiles`, `ActiveProfile` og `CurrentPath`, så navigationen kan vise profilskifteren (en `<select>`, der sender automatisk og kun vises med mere end én profil), uden at hver handler skal koble den på.
- Afsendelsesjob bærer `ProfileID`, og `JobManager.GetActive(profileID)` og `CreateIfNoActive(total, profileID)` er afgrænset til profilen, så to profiler kan sende samtidigt uden en "job already active"-konflikt.

## Tilføj en datavej pr. profil

En ny `history.Store`-metode eller en ny web- eller CLI-vej, der rører brugerspecifikke data, tager et `profileID` og filtrerer efter det, ligesom de eksisterende. Hvis dataene kommer fra den fælles indbakke, så find ejeren med `ResolveProfileForBroker` i stedet for at bruge den aktive profil.
