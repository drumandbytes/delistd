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

**Nicht verifizierte Absender.** Der `From`-Header lässt sich fälschen, daher wird eine Antwort, die nach Erfolg oder „keine Daten gespeichert“ klingt, nur dann als vertrauenswürdig behandelt, wenn der empfangende Server für den Absender gebürgt hat (`dmarc=pass`, oder `dkim=pass` für die Domain des Absenders) oder die Antwort die `Message-ID` einer E-Mail zitiert, die Delistd an diesen Broker gesendet hat. Andernfalls wird sie gespeichert, als „needs review“ markiert, ihre Sicherheit auf 0,5 begrenzt, und sie bringt die Pipeline-Stufe nicht voran; die Seite Pipeline zeigt sie zum Lesen an. E-Mails ohne `Authentication-Results`-Header gelten als nicht verifiziert, nicht als gefälscht. Unzustellbarkeitsmeldungen werden gleich geprüft: Eine für eine echte Broker-Adresse ohne bestandenes DMARC- oder DKIM-Ergebnis wird als nicht verifiziert gemeldet und nie automatisch entfernt.

**Welches Profil eine Antwort bekommt.** Teilen sich mehrere Profile ein Postfach, wird eine Antwort unter dem Profil abgelegt, dessen E-Mail die zitierte `Message-ID` trug (`In-Reply-To` oder `References`). Eine Antwort, die keine zitiert, geht an das Profil, das diesem Broker zuletzt geschrieben hat.

**Verbindungslimits.** `monitor` gibt jedem Postfach 30 Sekunden zum Verbinden, 60 Sekunden pro IMAP-Befehl und insgesamt 5 Minuten, damit ein hängender Server einen Scan nicht blockieren kann.

Sobald Sie eine Antwort bearbeitet haben, verschieben Sie sie aus dem Posteingang (der Papierkorb genügt: Das ist
umkehrbar, und nichts hier leert den Papierkorb).

## Antwort → Aktion

Die Klassifizierungen entsprechen `ResponseType` in `internal/inbox/response.go`.

| Reply says | Type | Action |
|---|---|---|
| Löschung erfolgt / gesperrt / „wir halten keine Daten von Ihnen mehr“ | `success` | keine: die E-Mail archivieren |
| „Kein Datensatz / keine Übereinstimmung für Sie“ von einem echten Broker | `no_data_held` (No data held) | keine: Es bleibt ein echter Broker, ein späterer erneuter Abruf kann Sie wieder aufführen |
| „Wir sind kein Datenbroker“ / „nur B2B, nicht im Geltungsbereich“ | `rejected` | den Eintrag aus `data/brokers.yaml` entfernen, dann die Mindestanzahl prüfen (unten) |
| „Wir bearbeiten das nicht per E-Mail – nutzen Sie unser Webformular / Portal“ | `form_required` | `email: ""` setzen, `opt_out_url` auf das genannte Formular setzen/aktualisieren, eine datierte `notes:`-Zeile hinzufügen |
| „Wir halten nur Daten für Land X; senden Sie uns keine Anfragen aus anderen Ländern mehr“ | - | `countries: [XX]` (ISO-Code) setzen und eine datierte `notes:`-Zeile hinzufügen; den Eintrag stattdessen entfernen, wenn sie um Entfernung bitten |
| Handelt nicht ohne ein amtliches Ausweisdokument | - | `category: requires-id` setzen, eine datierte `notes:`-Zeile hinzufügen (Nutzer schließen diese Kategorie gesammelt aus) |
| Bestätigungs- / Identitätslink zum Anklicken | `confirmation_required` | anklicken (oder `delistd confirm` ausführen): keine Datenänderung. `confirm` öffnet nur `https`-Links auf der eigenen Domain des Brokers |
| Unzustellbar / tote Adresse | `bounced` | `delistd mark-bounced <id>`, oder `email: ""` + datierte Notiz von Hand setzen. Löschen Sie nie einen echten Broker wegen einer Unzustellbarkeit: `MarkEmailUnreachable` in `internal/broker/broker.go` gibt es, damit der Eintrag für eine spätere funktionierende Adresse erhalten bleibt |
| Lehnt sich auf eine echte gesetzliche Ausnahme (FCRA / GLBA / DPPA) ab, echte Sackgasse | `rejected` | `email: ""` setzen, eine datierte `notes:`-Zeile mit der Rechtsgrundlage hinzufügen; die Zeile behalten (siehe den Eintrag `goodhire`) |

Eine `no_data_held`-Antwort erfordert keine Aktion, aber prüfen Sie sie zuerst: Die Anfrage wechselt nur dann zu „No data held“, wenn die Antwort sicher ist (mindestens 0,7) und nicht zur Prüfung markiert wurde. Betreffzeilen wie „not found“ oder „no record“ zählen für sich genommen nicht als Ablehnung; der Text entscheidet. Nutzen Sie die Aktion Reclassify (`monitor --reclassify`) bei einer älteren Antwort, die noch als `rejected` angezeigt wird und sich wie „kein Datensatz“ liest. Bedingte Antworten und Aufforderungen zur Identitätsprüfung müssen weiterhin geprüft werden.

Das Neuklassifizieren arbeitet mit dem gespeicherten Text, ohne E-Mails abzurufen. Es schließt die aktuelle Anfrage und überholte offene Aufgaben nur ab, wenn die jüngste Antwort sicher ist, und behält neuere Anfragen und Aufgaben, erledigte oder übersprungene Arbeit, manuellen Pipeline-Fortschritt, die Originalnachrichten und die Aufgabennotizen.

„Den Eintrag entfernen“ oder „die E-Mail leeren“ ist eine Ermessensfrage: Löschen Sie, wenn das
Unternehmen tatsächlich kein Broker ist und es nichts gibt, worauf man zurückkommen müsste; leeren + eine
Notiz, wenn es ein Broker ist, den Sie nur nicht per E-Mail erreichen, oder eine Sackgasse, die man sich merken sollte.

## `data/brokers.yaml` bearbeiten

- **Datierte Notizen**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Hängen Sie an eine bestehende Notiz an, statt ihren Verlauf zu ersetzen.
- **Commits**: soweit praktikabel die Änderung eines Eintrags pro Commit, mit Scope `fix(brokers):` oder `chore(brokers):`. Conventional Commits; release-please liest sie.
- **Generierte Dateien**: `site/data/brokers.json` und `site/data/guides.json` werden von `delistd guides` erzeugt und per Git ignoriert; Hugo baut die Anleitungsseiten daraus (`site/content/brokers/_content.gotmpl`). Erzeugen Sie sie bei einer Datenänderung nicht neu.
- **Mindestanzahl**: Führen Sie nach jedem Hinzufügen/Entfernen `grep -c '^    - id:' data/brokers.yaml` aus. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, die Website und die Einrichtungsseite der Weboberfläche behaupten alle „1,300+“: Halten Sie die tatsächliche Anzahl bei mindestens 1.300 oder korrigieren Sie sie alle ([auditing.md](auditing.md#the-public-count-claim)). Auch die CI von `internal/broker` schlägt unterhalb von `MinSaneBrokerCount` (200) fehl.
