<!-- description: Löschanfragen für mehr als eine Person aus einer einzigen Delistd-Installation senden und verfolgen, mit vollständig getrenntem Verlauf pro Profil. -->

# Mehrere Profile

Eine Installation kann Löschanfragen für mehr als eine Identität (einen Ehepartner, ein Familienmitglied) aus derselben Konfiguration, Broker-Liste und demselben Postfach senden und verfolgen, wobei Verlauf, Pipeline-Status und Sendeaufträge jedes Profils getrennt bleiben. Die meisten Installationen brauchen nur das Profil, das `delistd init` anlegt; alles Folgende ist relevant, sobald Sie `delistd profile add` ausführen.

Eine Installation mit einem einzigen Profil braucht keine Änderungen. `config.Load` verschiebt einen alten `profile:`-Block auf oberster Ebene (vor 0.11) als `id: default` nach `profiles:` und behält das Original als `config.yaml.1x.bak`. Im Verlauf wurde den Tabellen `removal_requests`, `broker_responses` und `pending_tasks` eine Spalte `profile_id TEXT NOT NULL DEFAULT 'default'` hinzugefügt, die jede alte Zeile nachträglich füllt; `TestMigrationBackfillsExistingRowsToDefaultProfile` prüft das.

## Konfiguration

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` ist die aufgelöste Liste (vor der Einrichtung ein leeres `default`); `PrimaryProfile()` ist der Eintrag `default`, sonst der erste, und ist das, was `init` bearbeitet.
- `GetProfile(id)` löst eines auf: Eine leere `id` bei einem einzigen Profil ist dieses Profil, eine leere `id` bei mehreren ist ein Fehler, der die IDs auflistet (deshalb ist `--profile` „bei Mehrdeutigkeit erforderlich“), und eine nicht leere `id` passt ohne Beachtung der Groß- und Kleinschreibung oder führt zu einem Fehler.
- `Validate()` prüft jedes Profil (eindeutige IDs ohne Beachtung der Groß- und Kleinschreibung, Name und E-Mail erforderlich).

Der Code liegt in `internal/config/profiles.go` und `mail.go`.

### E-Mail-Konten pro Profil

Standardmäßig teilt sich jedes Profil die Blöcke `email:` (SMTP) und `inbox:` (IMAP) der obersten Ebene. Ein Profil kann stattdessen einen eigenen `mail:`-Block setzen, damit sich die Anfragen jeder Person nicht auf einer Adresse stauen, was die Sendelimits pro Broker senkt und die Zuordnung der Antworten erleichtert ([#75](https://github.com/drumandbytes/delistd/issues/75)):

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

Beide Felder sind optional: Ein Profil kann vom eigenen Konto senden und trotzdem das Standard-Postfach mitnutzen, oder umgekehrt. Reine Sendeanbieter (Amazon SES) bekommen nur `email`, sodass ihre Antworten auf das gemeinsame Postfach zurückfallen.

`EmailForProfile(p)` und `InboxForProfile(p)` liefern das wirksame Konto (die Überschreibung, sonst den gemeinsamen Block); jeder Sendepfad läuft über `EmailForProfile`. `ConfiguredInboxes()` listet jedes eigenständige aktivierte Postfach über alle Profile hinweg auf, nach Adresse dedupliziert: `delistd monitor` durchsucht jedes (nur unter `--watch` nebenläufig; jedes Postfach ist durch ein Scan-Timeout von 5 Minuten begrenzt), während Scan, Rescan und „Neu klassifizieren“ der Weboberfläche nur das Postfach des aktiven Profils abdecken, führen Sie also `monitor` für alle aus. `delistd profile add|edit` und die Profilformulare der Weboberfläche (`partials/mail-account.html`, `mailform.go`) setzen die Überschreibung mit denselben Voreinstellungen wie die Einrichtung.

## Verlaufstrennung

Fast jede Methode von `history.Store` nimmt eine `profileID` entgegen und filtert danach. Eine ist bewusst global, `GetAllBrokerResponses`, weil sie auf das eine gemeinsame Postfach wirkt.

**Gemeinsames Postfach.** Ein Postfach, das sich mehrere Profile teilen, enthält alle ihre Antworten zusammen, daher wird eine Antwort dem Profil zugeordnet, das diesen Broker tatsächlich angeschrieben hat, und nicht dem Profil, das in der Sitzung mit dem Scan gerade aktiv ist. `Store.ResolveProfileForReply(brokerID, refs)` sucht zuerst die Zeile in `removal_requests`, deren `Message-ID` die Antwort zitiert (`In-Reply-To`, dann `References`, ohne Beachtung der Groß-/Kleinschreibung, spitze Klammern werden ignoriert). Nur wenn keine passt, fällt es auf `ResolveProfileForBroker` zurück, die jüngste Anfrage an diesen Broker über alle Profile hinweg (dann `default`). `inbox.RecordReply` ruft es pro E-Mail auf, bevor die klassifizierte Antwort gespeichert wird. Zwei Profile, die an denselben Broker geschrieben haben, bekommen daher jeweils ihre eigene Antwort, wenn sie ihre Nachricht zitiert.

**Gemeinsames Tageslimit.** Das Sendelimit des Anbieters gehört zum Konto, daher wird `options.daily_send_limit` pro Postfach gezählt: `Config.MailboxProfileIDs` listet jedes Profil auf, das über denselben SMTP-Host und Benutzernamen sendet (ohne Beachtung der Groß-/Kleinschreibung), und `send` zählt die Sendungen der letzten 24 Stunden von allen. Ein Profil mit eigenem `mail.email`-Konto zählt nur sich selbst. E-Mails zur Kontolöschung zählen zur selben Summe. Profile, die ein Konto teilen, teilen sich daher ein Limit und haben nicht je eines.

## CLI

Das globale Flag `--profile <id>` läuft über `resolveProfile(cfg)` und gilt für `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` und `mark-sent`. `profile list|add|edit|remove` verwalten die Einträge. Ein erneutes `init` auf einer bestehenden Konfiguration behält die mit `profile add` hinzugefügten Profile und hält einen `default`-Eintrag synchron mit den Feldern, die Sie gerade neu eingegeben haben.

## Weboberfläche

- Das aktive Profil ist ein einfaches Cookie, `delistd_profile`, nicht der `SessionStore`, der nur für den Einrichtungsassistenten existiert. `Server.activeProfile(r)` validiert es gegen die konfigurierten Profile und fällt auf das erste zurück.
- `POST /api/profile` (`handleAPISwitchProfile`) validiert `profile_id`, setzt das Cookie und leitet auf einen `redirect`-Wert mit derselben Origin weiter.
- Die Template-Daten jeder Seite enthalten `Profiles`, `ActiveProfile` und `CurrentPath`, sodass die Navigation den Umschalter darstellen kann (ein sich automatisch absendendes `<select>`, nur bei mehr als einem Profil sichtbar), ohne dass jeder Handler das verdrahten muss.
- Sendeaufträge tragen `ProfileID`, und `JobManager.GetActive(profileID)` und `CreateIfNoActive(total, profileID)` sind profilbezogen, sodass zwei Profile gleichzeitig senden können, ohne dass es zu einem Konflikt „Auftrag bereits aktiv“ kommt.

## Einen profilbezogenen Datenpfad hinzufügen

Eine neue Methode von `history.Store` oder ein neuer Web- oder CLI-Pfad, der nutzerspezifische Daten berührt, nimmt wie die bestehenden eine `profileID` entgegen und filtert danach. Stammen die Daten aus dem gemeinsamen Postfach, bestimmen Sie den Eigentümer mit `ResolveProfileForBroker`, statt das aktive Profil zu verwenden.
