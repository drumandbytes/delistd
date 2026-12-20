<!-- description: Skicka och spåra raderingsbegäranden för fler än en person från en enda Delistd-installation, med helt separat historik per profil. -->

# Flera profiler

En installation kan skicka och spåra raderingsbegäranden för mer än en identitet (en make eller maka, en familjemedlem) från samma konfiguration, datamäklarlista och inkorg, där varje profils historik, pipeline-status och utskicksjobb hålls åtskilda. De flesta installationer behöver bara den profil som `delistd init` skapar; allt nedan spelar roll först när du kör `delistd profile add`.

En installation med en enda profil behöver inga ändringar. `config.Load` flyttar ett äldre `profile:`-block på högsta nivån (före 0.11) till `profiles:` som `id: default` och behåller originalet som `config.yaml.1x.bak`. I historiken lades kolumnen `profile_id TEXT NOT NULL DEFAULT 'default'` till i `removal_requests`, `broker_responses` och `pending_tasks`, vilket fyller i alla gamla rader; `TestMigrationBackfillsExistingRowsToDefaultProfile` kontrollerar det.

## Konfiguration

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` är den lösta listan (en tom `default` före installationen); `PrimaryProfile()` är posten `default`, annars den första, och är den som `init` redigerar.
- `GetProfile(id)` löser en: ett tomt `id` med en enda profil är den profilen, ett tomt `id` med flera är ett fel som listar id:na (det är därför `--profile` är "krävs om det är tvetydigt"), och ett icke-tomt `id` matchar utan hänsyn till skiftläge eller ger fel.
- `Validate()` kontrollerar varje profil (unika id utan hänsyn till skiftläge, namn och e-post krävs).

Koden finns i `internal/config/profiles.go` och `mail.go`.

### E-postkonton per profil

Som standard delar varje profil blocken `email:` (SMTP) och `inbox:` (IMAP) på högsta nivån. En profil kan i stället ange ett eget `mail:`-block, så att varje persons begäranden inte hopar sig på en enda adress, vilket sänker gränserna per mäklare och gör svar lättare att tillskriva ([#75](https://github.com/drumandbytes/delistd/issues/75)):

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

Vartdera fältet är valfritt: en profil kan skicka från sitt eget konto och ändå dela standardinkorgen, eller tvärtom. Leverantörer som bara skickar (Amazon SES) får bara `email`, så deras svar faller tillbaka på den delade inkorgen.

`EmailForProfile(p)` och `InboxForProfile(p)` returnerar det gällande kontot (åsidosättningen, annars det delade blocket); varje utskicksväg går via `EmailForProfile`. `ConfiguredInboxes()` listar varje distinkt aktiverad inkorg över profilerna, avduplicerad på adress: `delistd monitor` skannar var och en (samtidigt bara under `--watch`; varje inkorg begränsas av en tidsgräns på 5 minuter för skanningen), medan webbgränssnittets skanning, omskanning och omklassificering bara omfattar den aktiva profilens inkorg, så kör `monitor` för alla. `delistd profile add|edit` och webbens profilformulär (`partials/mail-account.html`, `mailform.go`) anger åsidosättningen med samma förval som installationen.

## Historikavgränsning

Nästan varje `history.Store`-metod tar ett `profileID` och filtrerar på det. En är medvetet global, `GetAllBrokerResponses`, eftersom den verkar på den enda delade inkorgen.

**Delad inkorg.** En brevlåda som delas av flera profiler bär alla deras svar tillsammans, så ett svar tillskrivs den profil som faktiskt mejlade den mäklaren, inte den profil som är aktiv i sessionen som gör skanningen. `Store.ResolveProfileForReply(brokerID, refs)` letar först efter den `removal_requests`-rad vars `Message-ID` svaret citerar (`In-Reply-To`, sedan `References`, skiftlägesokänsligt, vinkelparenteser ignoreras). Bara när ingen matchar faller den tillbaka på `ResolveProfileForBroker`, den senaste begäran till den mäklaren över alla profiler (sedan `default`). `inbox.RecordReply` anropar den per mejl innan det klassificerade svaret lagras. Två profiler som skrivit till samma mäklare får därför var sitt svar när det citerar deras meddelande.

**Delad dagsgräns.** Leverantörens utskicksgräns tillhör kontot, så `options.daily_send_limit` räknas per brevlåda: `Config.MailboxProfileIDs` listar varje profil som skickar via samma SMTP-värd och användarnamn (skiftlägesokänsligt), och `send` räknar de senaste 24 timmarnas utskick från alla dessa. En profil med eget `mail.email`-konto räknar bara sig själv. Mejl om kontoradering räknas in i samma summa. Profiler som delar ett konto delar därför en gräns, inte en var.

## CLI

Den globala flaggan `--profile <id>` går via `resolveProfile(cfg)` och gäller för `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` och `mark-sent`. `profile list|add|edit|remove` hanterar posterna. Att köra `init` igen på en befintlig konfiguration behåller de profiler som lagts till med `profile add`, och håller en `default`-post synkad med de fält du nyss angav på nytt.

## Webbgränssnitt

- Den aktiva profilen är en vanlig cookie, `delistd_profile`, inte `SessionStore`, som bara finns för installationsguiden. `Server.activeProfile(r)` validerar den mot de konfigurerade profilerna och faller tillbaka på den första.
- `POST /api/profile` (`handleAPISwitchProfile`) validerar `profile_id`, sätter cookien och omdirigerar till ett `redirect`-värde med samma ursprung.
- Varje sidas mallar bär `Profiles`, `ActiveProfile` och `CurrentPath`, så att navigeringen kan rendera profilväxlaren (en `<select>` som skickas automatiskt, visas bara med mer än en profil) utan att varje hanterare behöver koppla in den.
- Utskicksjobb bär `ProfileID`, och `JobManager.GetActive(profileID)` och `CreateIfNoActive(total, profileID)` är profilavgränsade, så två profiler kan skicka samtidigt utan en "job already active"-krock.

## Lägga till en dataväg per profil

En ny `history.Store`-metod eller webb- eller CLI-väg som rör användarspecifika data tar ett `profileID` och filtrerar på det, som de befintliga. Kommer uppgifterna från den delade inkorgen, lös ägaren med `ResolveProfileForBroker` i stället för att använda den aktiva profilen.
