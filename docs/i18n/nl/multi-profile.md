<!-- description: Verwijderverzoeken voor meer dan één persoon versturen en bijhouden vanuit één Delistd-installatie, met volledig gescheiden geschiedenis per profiel. -->

# Meerdere profielen

Eén installatie kan verwijderverzoeken versturen en bijhouden voor meer dan één identiteit (een partner, een familielid) vanuit dezelfde configuratie, brokerlijst en inbox, waarbij de geschiedenis, pipelinestatus en verzendtaken van elk profiel gescheiden blijven. De meeste installaties hebben genoeg aan het profiel dat `delistd init` aanmaakt; alles hieronder doet ertoe zodra u `delistd profile add` uitvoert.

Een installatie met één profiel hoeft niets te wijzigen. `config.Load` verplaatst een verouderd `profile:`-blok op het bovenste niveau (van vóór 0.11) naar `profiles:` als `id: default` en bewaart het origineel als `config.yaml.1x.bak`. In de geschiedenis is aan `removal_requests`, `broker_responses` en `pending_tasks` een kolom `profile_id TEXT NOT NULL DEFAULT 'default'` toegevoegd, die elke oude rij aanvult; `TestMigrationBackfillsExistingRowsToDefaultProfile` controleert dat.

## Configuratie

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` is de omgezette lijst (één leeg `default` vóór de installatie); `PrimaryProfile()` is de vermelding `default`, anders de eerste, en is wat `init` bewerkt.
- `GetProfile(id)` zet er één om: een lege `id` met één profiel is dat profiel, een lege `id` met meerdere is een fout met een lijst van de id's (daarom is `--profile` "verplicht bij dubbelzinnigheid"), en een niet-lege `id` komt hoofdletterongevoelig overeen of geeft een fout.
- `Validate()` controleert elk profiel (unieke, hoofdletterongevoelige id's, verplichte naam en e-mailadres).

De code staat in `internal/config/profiles.go` en `mail.go`.

### E-mailaccounts per profiel

Standaard delen alle profielen de `email:`- (SMTP) en `inbox:`-blokken (IMAP) op het bovenste niveau. Een profiel kan in plaats daarvan een eigen `mail:`-blok instellen, zodat de verzoeken van elke persoon niet op één adres terechtkomen, wat de verzendlimieten per broker verlaagt en reacties makkelijker toewijsbaar maakt ([#75](https://github.com/drumandbytes/delistd/issues/75)):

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

Elk van beide velden is optioneel: een profiel kan vanaf een eigen account versturen en toch de standaardinbox delen, of omgekeerd. Providers die alleen verzenden (Amazon SES) krijgen alleen `email`, dus hun reacties vallen terug op de gedeelde inbox.

`EmailForProfile(p)` en `InboxForProfile(p)` geven het effectieve account terug (de override, anders het gedeelde blok); elk verzendpad loopt via `EmailForProfile`. `ConfiguredInboxes()` somt elke afzonderlijke ingeschakelde inbox van alle profielen op, ontdubbeld op adres: `delistd monitor` doorzoekt elke (alleen gelijktijdig onder `--watch`; elke inbox wordt begrensd door een scantime-out van 5 minuten), terwijl de scan, herscan en herclassificatie van de webinterface alleen de inbox van het actieve profiel dekken, dus voer `monitor` uit voor alle. `delistd profile add|edit` en de profielformulieren van de webinterface (`partials/mail-account.html`, `mailform.go`) stellen de override in met dezelfde presets als de installatie.

## Geschiedenis per profiel

Bijna elke `history.Store`-methode neemt een `profileID` en filtert daarop. Eén is bewust globaal, `GetAllBrokerResponses`, omdat die op de ene gedeelde inbox werkt.

**Gedeelde inbox.** Een mailbox die door meerdere profielen wordt gedeeld, bevat al hun reacties samen, dus een reactie wordt toegewezen aan het profiel dat die broker daadwerkelijk heeft gemaild, niet aan het profiel dat actief is in de sessie die de scan doet. `Store.ResolveProfileForReply(brokerID, refs)` zoekt eerst de `removal_requests`-rij waarvan de `Message-ID` door de reactie wordt geciteerd (`In-Reply-To`, daarna `References`, hoofdletterongevoelig, punthaken genegeerd). Alleen als er geen overeenkomt, valt het terug op `ResolveProfileForBroker`, het meest recente verzoek aan die broker over alle profielen heen (daarna `default`). `inbox.RecordReply` roept dit per e-mail aan voordat de geclassificeerde reactie wordt opgeslagen. Twee profielen die dezelfde broker hebben gemaild, krijgen dus elk hun eigen reactie als die hun bericht citeert.

**Gedeelde dagelijkse limiet.** De verzendlimiet van de provider hoort bij het account, dus `options.daily_send_limit` wordt per mailbox geteld: `Config.MailboxProfileIDs` somt elk profiel op dat via dezelfde SMTP-host en gebruikersnaam verstuurt (hoofdletterongevoelig), en `send` telt de verzendingen van de afgelopen 24 uur van al die profielen. Een profiel met een eigen `mail.email`-account telt alleen zichzelf. E-mails voor accountverwijdering tellen mee in hetzelfde totaal. Profielen die één account delen, delen dus één limiet, niet elk een eigen.

## CLI

De globale vlag `--profile <id>` loopt via `resolveProfile(cfg)` en geldt voor `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` en `mark-sent`. `profile list|add|edit|remove` beheren de vermeldingen. Opnieuw uitvoeren van `init` op een bestaande configuratie behoudt de profielen die met `profile add` zijn toegevoegd, en houdt een vermelding `default` gelijk met de velden die u net opnieuw hebt ingevoerd.

## Webinterface

- Het actieve profiel is een gewone cookie, `delistd_profile`, niet de `SessionStore`, die alleen bestaat voor de installatiewizard. `Server.activeProfile(r)` valideert hem tegen de geconfigureerde profielen en valt terug op het eerste.
- `POST /api/profile` (`handleAPISwitchProfile`) valideert `profile_id`, zet de cookie en stuurt door naar een `redirect`-waarde met dezelfde oorsprong.
- De sjabloongegevens van elke pagina bevatten `Profiles`, `ActiveProfile` en `CurrentPath`, zodat de navigatie de profielwisselaar kan tonen (een automatisch verzendende `<select>`, alleen getoond bij meer dan één profiel) zonder dat elke handler dat zelf hoeft te regelen.
- Verzendtaken dragen een `ProfileID`, en `JobManager.GetActive(profileID)` en `CreateIfNoActive(total, profileID)` zijn per profiel afgebakend, zodat twee profielen tegelijk kunnen versturen zonder botsing van "taak al actief".

## Een gegevenspad per profiel toevoegen

Een nieuwe `history.Store`-methode of web- of CLI-pad dat gebruikersspecifieke gegevens raakt, neemt een `profileID` en filtert daarop, net als de bestaande. Komen de gegevens uit de gedeelde inbox, bepaal dan de eigenaar met `ResolveProfileForBroker` in plaats van het actieve profiel te gebruiken.
