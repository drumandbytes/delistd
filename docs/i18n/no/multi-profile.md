<!-- description: Send og følg opp forespørsler om sletting for mer enn én person fra én enkelt Delistd-installasjon, med fullstendig atskilt historikk for hver profil. -->

# Flere profiler

Én installasjon kan sende og følge opp forespørsler om sletting for mer enn én identitet (en ektefelle, et familiemedlem) fra samme konfigurasjon, meglerliste og innboks, med atskilt historikk, pipeline-status og sendejobber for hver profil. De fleste installasjoner trenger bare profilen `delistd init` oppretter; alt nedenfor får betydning når du kjører `delistd profile add`.

En installasjon med én profil trenger ingen endringer. `config.Load` flytter en eldre `profile:`-blokk på toppnivå (før 0.11) inn i `profiles:` som `id: default` og beholder originalen som `config.yaml.1x.bak`. I historikken ble kolonnen `profile_id TEXT NOT NULL DEFAULT 'default'` lagt til i `removal_requests`, `broker_responses` og `pending_tasks`, som fyller ut alle gamle rader; `TestMigrationBackfillsExistingRowsToDefaultProfile` kontrollerer det.

## Konfigurasjon

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` er den løste listen (én tom `default` før oppsett); `PrimaryProfile()` er `default`-oppføringen, ellers den første, og er den `init` redigerer.
- `GetProfile(id)` løser opp én: en tom `id` med én enkelt profil er den profilen, en tom `id` med flere er en feil som lister ID-ene (derfor er `--profile` «påkrevd hvis det er tvetydig»), og en `id` som ikke er tom matcher uten hensyn til store og små bokstaver, ellers gir den feil.
- `Validate()` kontrollerer hver profil (unike ID-er uten hensyn til store og små bokstaver, påkrevd navn og e-post).

Koden ligger i `internal/config/profiles.go` og `mail.go`.

### E-postkontoer per profil

Som standard deler alle profiler blokkene `email:` (SMTP) og `inbox:` (IMAP) på toppnivå. En profil kan i stedet sette sin egen `mail:`-blokk, slik at hver persons forespørsler ikke hoper seg opp på én adresse, noe som senker grensene for sending per megler og gjør det lettere å tilskrive svar ([#75](https://github.com/drumandbytes/delistd/issues/75)):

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

Begge feltene er valgfrie: en profil kan sende fra sin egen konto og likevel dele standardinnboksen, eller omvendt. Leverandører som bare kan sende (Amazon SES) får bare `email`, slik at svarene deres går til den delte innboksen.

`EmailForProfile(p)` og `InboxForProfile(p)` returnerer den gjeldende kontoen (overstyringen, ellers den delte blokken); alle sendeveier går gjennom `EmailForProfile`. `ConfiguredInboxes()` lister hver enkelt aktivert innboks på tvers av profiler, dedupliserte etter adresse: `delistd monitor` skanner hver av dem (samtidig bare med `--watch`; hver innboks begrenses av en skanntidsgrense på 5 minutter), mens nettgrensesnittets skanning, ny skanning og ny klassifisering bare dekker innboksen til den aktive profilen, så kjør `monitor` for å få med alle. `delistd profile add|edit` og profilskjemaene i nettgrensesnittet (`partials/mail-account.html`, `mailform.go`) setter overstyringen med de samme forhåndsinnstillingene som oppsettet.

## Avgrensing av historikk

Nesten hver `history.Store`-metode tar en `profileID` og filtrerer etter den. Én er bevisst global, `GetAllBrokerResponses`, fordi den virker på den ene delte innboksen.

**Delt innboks.** En e-postkonto som deles av flere profiler samler alle svarene deres, så et svar tilskrives profilen som faktisk sendte e-post til den megleren, ikke den profilen som er aktiv i økten som gjør skanningen. `Store.ResolveProfileForReply(brokerID, refs)` ser først etter `removal_requests`-raden hvis `Message-ID` svaret siterer (`In-Reply-To`, deretter `References`, uavhengig av store og små bokstaver, vinkelparenteser ignoreres). Bare når ingen treffer, faller den tilbake på `ResolveProfileForBroker`, den nyeste forespørselen til den megleren på tvers av alle profiler (deretter `default`). `inbox.RecordReply` kaller den for hver e-post før det klassifiserte svaret lagres. To profiler som skrev til samme megler, får derfor hver sitt svar når det siterer meldingen deres.

**Delt daglig grense.** Leverandørens sendegrense tilhører kontoen, så `options.daily_send_limit` telles per e-postkonto: `Config.MailboxProfileIDs` lister hver profil som sender gjennom samme SMTP-vert og brukernavn (uavhengig av store og små bokstaver), og `send` teller de siste 24 timenes sendinger fra dem alle. En profil med egen `mail.email`-konto teller bare seg selv. E-poster om sletting av konto teller med i samme sum. Profiler som deler én konto, deler derfor én grense, ikke én hver.

## CLI

Det globale flagget `--profile <id>` går gjennom `resolveProfile(cfg)` og gjelder for `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` og `mark-sent`. `profile list|add|edit|remove` styrer oppføringene. Å kjøre `init` på nytt på en eksisterende konfigurasjon beholder profilene som er lagt til med `profile add`, og holder en `default`-oppføring i takt med feltene du nettopp skrev inn på nytt.

## Nettgrensesnitt

- Den aktive profilen er en vanlig informasjonskapsel, `delistd_profile`, ikke `SessionStore`, som bare finnes for oppsettsveiviseren. `Server.activeProfile(r)` validerer den mot de konfigurerte profilene og faller tilbake til den første.
- `POST /api/profile` (`handleAPISwitchProfile`) validerer `profile_id`, setter informasjonskapselen og omdirigerer til en `redirect`-verdi med samme opprinnelse.
- Malens data for hver side inneholder `Profiles`, `ActiveProfile` og `CurrentPath`, slik at navigasjonen kan vise profilvelgeren (en `<select>` som sendes automatisk, vist bare med mer enn én profil) uten at hver handler må koble den inn.
- Sendejobber har `ProfileID`, og `JobManager.GetActive(profileID)` og `CreateIfNoActive(total, profileID)` er avgrenset til profilen, slik at to profiler kan sende samtidig uten en «job already active»-konflikt.

## Legge til en datasti per profil

En ny `history.Store`-metode eller web- eller CLI-sti som berører brukerspesifikke data tar en `profileID` og filtrerer etter den, slik de eksisterende gjør. Hvis dataene kommer fra den delte innboksen, finn eieren med `ResolveProfileForBroker` i stedet for å bruke den aktive profilen.
