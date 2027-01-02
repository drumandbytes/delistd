<!-- description: So gehen Sie mit Antworten von Datenbrokern auf Ihre Löschanfragen um: Bestätigungen, Ausweisprüfungen, Ablehnungen und was Delistd automatisch klassifiziert. -->

# Broker-Antworten bearbeiten

Was zu tun ist, wenn ein Datenbroker auf eine Löschanfrage antwortet. Die meisten Antworten erfordern keine
Änderung im Repository; die, die es tun, sind Fakten auf Broker-Ebene, die in `data/brokers.yaml` festgehalten werden.

## Wie Antworten zu Ihnen gelangen

Antworten landen in dem Postfach, von dem aus Sie gesendet haben. `delistd monitor` holt E-Mails von Broker-Domains
per IMAP, klassifiziert jede (`internal/inbox/classify.go`) und schreibt die
Zeilen für Verlauf und Pipeline; `delistd pipeline` zeigt, was noch einen Menschen braucht.
Das Postfach von Hand zu lesen ist dieselbe Aufgabe ohne die Schreibvorgänge in der Datenbank.

Der Status pro Anfrage (gesendet, Eingang bestätigt, bestätigt, überfällig) liegt in Ihrem Postfach und im
SQLite-Verlauf, nicht in diesem Repository. Nur Fakten über den *Broker selbst* gehören in
`data/brokers.yaml`. Siehe [EU-NOTES.md](../EU-NOTES.md), warum es hier keine
Datei mit Prüfstatus gibt.

**Nicht verifizierte Absender.** Der `From`-Header lässt sich fälschen, daher wird eine Antwort, die nach Erfolg oder „Keine Daten gespeichert“ klingt, nur dann als vertrauenswürdig behandelt, wenn der empfangende Server für den Absender gebürgt hat (`dmarc=pass`, oder `dkim=pass` für die Domain des Absenders) oder die Antwort die `Message-ID` einer E-Mail zitiert, die Delistd an diesen Broker gesendet hat. Andernfalls wird sie zurückgehalten: gespeichert mit „Prüfung nötig“ und einer auf 0,5 begrenzten Sicherheit, ohne Änderung am Status der Anfrage; die Seite Pipeline zeigt sie Ihnen zum Lesen an. Dem Header `Authentication-Results` wird nur geglaubt, wenn seine authserv-id zur Domain des Posteingangs-Hosts, zu einem bekannten Anbieter oder zu `inbox.auth_server_id` passt, und DKIM muss von der Domain des Absenders signiert sein (`header.d`; `header.i` nur ersatzweise; „relaxed“ Alignment). E-Mails ohne vertrauenswürdigen Header gelten als nicht verifiziert, nicht als gefälscht. „Als geprüft markieren“ entfernt die Markierung und wendet bei einer Erfolgs- oder Keine-Daten-Antwort den Status an; eine geprüfte Antwort wird durch einen erneuten Scan oder `monitor --reclassify` nicht wieder markiert. Unzustellbarkeitsmeldungen durchlaufen dieselbe Prüfung, und eine Meldung, die eine von Delistd gesendete `Message-ID` zitiert, gilt ebenfalls als verifiziert; jede andere für eine echte Broker-Adresse wird als nicht verifiziert gemeldet und nur mit `bounces clear --include-unverified` entfernt. Die Seite der Antwort und `delistd pipeline replies` nennen den Grund, warum ihr Absender nicht verifiziert wurde.

**Den Typ einer Antwort selbst festlegen.** Wenn der Klassifizierer nicht erkennt, was eine Antwort bedeutet („We do not hold any personal data about you“, „The data related to the details you provided has been deleted“), öffnen Sie sie unter „Prüfung nötig“ und nutzen Sie auf der Prüfseite „Typ selbst festlegen“: abgeschlossen, keine Daten gespeichert, Formular erforderlich, Bestätigung erforderlich oder abgelehnt. Der Typ wird mit voller Sicherheit gespeichert, die Markierungen entfallen, ein erneuter Scan oder `delistd monitor --reclassify` lässt ihn unverändert, und die jüngste Anfrage an den Broker rückt auf die passende Stufe, so als wäre die Antwort bereits so klassifiziert eingetroffen (eine Antwort, die älter ist als der letzte Versand, lässt die Stufe unverändert). Die CLI leistet dasselbe mit `delistd pipeline replies --needs-review` zum Auflisten und `delistd pipeline review <id> [--type t]` zum Erledigen einer Antwort.

**Erinnerungsschreiben.** Ist `options.followup` eingeschaltet, erhält ein Broker, von dem nach Ablauf der Frist überhaupt keine Antwort vorliegt, beim nächsten Versand ein Erinnerungsschreiben (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`); es erscheint im Verlauf und im Nachweisbericht unter diesem Vorlagennamen. Jede Antwort, auch eine Unzustellbarkeitsmeldung oder eine nicht klassifizierte, macht den nächsten Versand wieder zu einer gewöhnlichen Anfrage; klassifizieren Sie Antworten daher vor dem nächsten Zyklus. Ein Broker, der auch nach dem Erinnerungsschreiben schweigt, wird bis `resend_after_days` nicht erneut angeschrieben; entwerfen Sie stattdessen mit `delistd complaint` eine Beschwerde.

**Minimale Schreiben.** Ist `options.minimal_details` eingeschaltet, enthalten die Schreiben nur Name, E-Mail-Adresse und Land; rechnen Sie also mit mehr Antworten der Art „wir brauchen weitere Angaben, um Sie zu finden“. Beantworten Sie diese von Hand mit den zusätzlichen Angaben, um die der Broker bittet; das ist der beabsichtigte Kompromiss und kein Fehler des Brokers.

**Antworten von einer anderen Domain.** Eine Antwort wird einem Broker zuerst über die Domain ihres Absenders zugeordnet, dann über eine Subdomain davon (`mg.mailer.intelius.com` für `intelius.com`). Die nächstgelegene indizierte übergeordnete Domain gewinnt, und gemeinsam genutzte Plattformen wie `hubspot.com` besitzen keine Subdomains.

Eine Datenschutzplattform oder ein Helpdesk (OneTrust, Zendesk, Jira), die von ihrer eigenen Domain aus antworten, werden über die `Message-ID` zugeordnet, die sie in `In-Reply-To` oder `References` zitieren: Der Broker ist derjenige, dessen Anfrage diese ID trug. Über die zitierte ID wurde die Antwort lediglich gefunden; ein Erfolg oder „Keine Daten gespeichert“ von einem solchen Absender braucht daher weiterhin ein bestandenes `dmarc`- oder `dkim`-Ergebnis, sonst wird die Antwort zur Prüfung zurückgehalten.

Passt nichts davon, listet `delistd monitor --unmatched` neuere E-Mails auf, die wie eine Antwort aussehen (die Domain einer Datenschutzplattform oder ein Betreff mit Datenschutzbezug), und `delistd monitor --attach <message-id> --broker <id>` legt eine davon unter dem von Ihnen genannten Broker ab. Sie haben sie gelesen, daher gilt sie als verbürgt, und ihre eigene `Message-ID` wird aufbewahrt, damit die nächste Antwort der Plattform in diesem Thread von selbst zugeordnet wird. Gespeichert wird nichts, bevor Sie zuordnen.

Weiterhin nicht zugeordnet werden: eine Antwort von einer anderen Domain, die nichts von uns zitiert (viele Ticketsysteme senden ihre erste Eingangsbestätigung als neuen Thread), und eine Antwort auf eine Anfrage ohne gespeicherte `Message-ID`, etwa eine von Hand als gesendet markierte.

**Welches Profil eine Antwort bekommt.** Teilen sich mehrere Profile ein Postfach, wird eine Antwort unter dem Profil abgelegt, dessen E-Mail die zitierte `Message-ID` trug (`In-Reply-To` oder `References`). Eine Antwort, die keine zitiert, geht an das Profil, das diesem Broker zuletzt geschrieben hat.

**Verbindungslimits.** `monitor` gibt jedem Postfach 30 Sekunden zum Verbinden, 60 Sekunden pro IMAP-Befehl und insgesamt 5 Minuten, damit ein hängender Server einen Scan nicht blockieren kann.

Sobald Sie eine Antwort bearbeitet haben, verschieben Sie sie aus dem Posteingang (der Papierkorb genügt: Das ist
umkehrbar, und nichts hier leert den Papierkorb).

## Antwort → Aktion

Die Klassifizierungen entsprechen `ResponseType` in `internal/inbox/response.go`.

| Antwort besagt | Typ | Aktion |
|---|---|---|
| Löschung erfolgt / gesperrt / „wir halten keine Daten von Ihnen mehr“ | `success` | keine: die E-Mail archivieren |
| „Kein Datensatz / keine Übereinstimmung für Sie“ von einem echten Broker | `no_data_held` (Keine Daten gespeichert) | keine: Es bleibt ein echter Broker, ein späterer erneuter Abruf kann Sie wieder aufführen |
| „Wir sind kein Datenbroker“ / „nur B2B, nicht im Geltungsbereich“ | `rejected` | die Datenschutzerklärung prüfen. Wenn das Unternehmen außer den eigenen Kunden keine Personendaten hat: den Eintrag aus `data/brokers.yaml` entfernen, dann die Mindestanzahl prüfen (unten). Wenn es Personen nur in ihrer beruflichen Funktion speichert: `b2b: true` setzen und eine datierte Notiz ergänzen. Wenn ein B2B-Unternehmen von der Liste genommen werden will: entfernen und in [broker-leads.md](broker-leads.md#removed-at-the-companys-request) festhalten |
| „Wir bearbeiten das nicht per E-Mail – nutzen Sie unser Webformular / Portal“ | `form_required` | `email: ""` setzen, `opt_out_url` auf das genannte Formular setzen/aktualisieren, eine datierte `notes:`-Zeile hinzufügen |
| „Wir halten nur Daten für Land X; senden Sie uns keine Anfragen aus anderen Ländern mehr“ | - | `countries: [XX]` (ISO-Code) setzen und eine datierte `notes:`-Zeile hinzufügen; den Eintrag stattdessen entfernen, wenn sie um Entfernung bitten |
| Handelt nicht ohne ein amtliches Ausweisdokument | - | zuerst mit `delistd pipeline refuse-id <id> --send` ablehnen (Anträge nach DSGVO und UK GDPR). Wenn das Unternehmen darauf besteht: `category: requires-id` setzen, eine datierte `notes:`-Zeile hinzufügen (Nutzer schließen diese Kategorie gesammelt aus) |
| Bestätigungs- / Identitätslink zum Anklicken | `confirmation_required` | anklicken (oder `delistd confirm` ausführen): keine Datenänderung. `confirm` öffnet nur `https`-Links auf der eigenen Domain des Brokers |
| „Wir speichern nur mobile Werbe-IDs; senden Sie Ihre MAID / IDFA / AAID“ | beliebig (eine Markierung, kein Typ) | Markiert mit „Fragt nach einer Werbe-ID“. Antworten Sie mit `delistd pipeline reply-adid <id> [--label phone] --send` oder über das Feld „Mit Werbe-ID antworten“ auf der Prüfseite. Die ID stammt aus `advertising_ids` des Profils und geht einmal an die eigene Adresse des Brokers. Tragen Sie sie nie in eine Anfragevorlage oder in `notes:` ein. Früher gespeicherte Antworten erhalten die Markierung nach `delistd monitor --reclassify` |
| Unzustellbar / tote Adresse | `bounced` | `delistd bounces mark <id>`, oder `email: ""` + datierte Notiz von Hand setzen. Löschen Sie nie einen echten Broker wegen einer Unzustellbarkeit: `MarkEmailUnreachable` in `internal/broker/broker.go` gibt es, damit der Eintrag für eine spätere funktionierende Adresse erhalten bleibt |
| Lehnt unter Berufung auf eine echte gesetzliche Ausnahme (FCRA / GLBA / DPPA) ab, echte Sackgasse | `rejected` | `email: ""` setzen, eine datierte `notes:`-Zeile mit der Rechtsgrundlage hinzufügen; die Zeile behalten (siehe den Eintrag `goodhire`) |

Eine `no_data_held`-Antwort erfordert keine Aktion, aber prüfen Sie sie zuerst: Die Anfrage wechselt nur dann zu „Keine Daten gespeichert“, wenn die Antwort sicher ist (mindestens 0,7) und nicht zur Prüfung markiert wurde. Betreffzeilen wie „not found“ oder „no record“ zählen für sich genommen nicht als Ablehnung; der Text entscheidet. Nutzen Sie die Aktion „Neu klassifizieren“ (`monitor --reclassify`) bei einer älteren Antwort, die noch als `rejected` angezeigt wird und sich wie „kein Datensatz“ liest. Bedingte Antworten und Aufforderungen zur Identitätsprüfung müssen weiterhin geprüft werden.

Das Neuklassifizieren arbeitet mit dem gespeicherten Text, ohne E-Mails abzurufen. Es schließt die aktuelle Anfrage und überholte offene Aufgaben nur ab, wenn die jüngste Antwort sicher ist, und behält neuere Anfragen und Aufgaben, erledigte oder übersprungene Arbeit, manuellen Pipeline-Fortschritt, die Originalnachrichten und die Aufgabennotizen.

„Den Eintrag entfernen“ oder „die E-Mail leeren“ ist eine Ermessensfrage: Löschen Sie, wenn das
Unternehmen tatsächlich kein Broker ist und es nichts gibt, worauf man zurückkommen müsste; leeren + eine
Notiz, wenn es ein Broker ist, den Sie nur nicht per E-Mail erreichen, oder eine Sackgasse, die man sich merken sollte.

## `data/brokers.yaml` bearbeiten

- **Datierte Notizen**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Hängen Sie an eine bestehende Notiz an, statt ihren Verlauf zu ersetzen.
- **Commits**: soweit praktikabel die Änderung eines Eintrags pro Commit, mit Scope `fix(brokers):` oder `chore(brokers):`. Conventional Commits; release-please liest sie.
- **Generierte Dateien**: `site/data/brokers.json` und `site/data/guides.json` werden von `delistd guides` erzeugt und per Git ignoriert; Hugo baut die Anleitungsseiten daraus (`site/content/brokers/_content.gotmpl`). Erzeugen Sie sie bei einer Datenänderung nicht neu.
- **Mindestanzahl**: Führen Sie nach jedem Hinzufügen/Entfernen `grep -c '^    - id:' data/brokers.yaml` aus. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, die Website und die Einrichtungsseite der Weboberfläche behaupten alle „1,400+“: Halten Sie die tatsächliche Anzahl bei mindestens 1.400 oder korrigieren Sie sie alle ([auditing.md](auditing.md#the-public-count-claim)). Auch die CI von `internal/broker` schlägt unterhalb von `MinSaneBrokerCount` (200) fehl.
