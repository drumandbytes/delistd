---
title: "Fragen und Antworten"
description: "Klare Antworten zu Delistd: was es tut, was es von Ihnen braucht, wohin Ihre Daten gehen, was Sie von Brokern erwarten können und was Sie für eine kostenpflichtige Einrichtungssitzung vorbereiten sollten."
---

## Die Grundlagen

### Was macht Delistd?

Delistd schickt Löschanfragen an die Datenbroker auf seiner Liste, und zwar von Ihrem eigenen E-Mail-Konto aus und passend zu Ihrem Wohnort formuliert (DSGVO Artikel 17 für die EU, das Vereinigte Königreich und den EWR; CCPA für Kalifornien). Es liest die Antworten, sortiert sie und zeigt Ihnen, bei welchen etwas von Ihnen gefragt ist. Außerdem führt es Protokoll darüber, was wann gesendet wurde.

### Ist es wirklich kostenlos?

Ja. Das Tool, die Broker-Liste und die Dokumentation stehen unter der MIT-Lizenz. [Bezahlte Einrichtungshilfe](/de/support/) gibt es für alle, die es lieber nicht allein machen möchten. Im Tool wird für Kundinnen und Kunden nichts zurückgehalten.

### Wohin gehen meine Daten?

Ihre Angaben bleiben auf Ihrem Computer, bis Sie sie an einen Broker senden. Die Anfragen gehen von Ihrem Mail-Konto an die Broker. An das Delistd-Projekt geht nichts: kein Konto, keine Synchronisierung, keine Telemetrie. Die [Datenschutzseite](/de/privacy/) nennt die Einzelheiten.

### Muss ich technisch versiert sein?

Nein. Die [Schritt-für-Schritt-Anleitung](/docs/) richtet sich an Menschen, die noch nie eine Kommandozeile benutzt haben, und dauert etwa 15 Minuten. Wenn Sie lieber jemanden an Ihrer Seite hätten, lesen Sie über die [bezahlte Einrichtung](/de/support/).

## Was es braucht

### Was brauche ich?

Einen Computer mit macOS, Windows oder Linux (es ist keine Smartphone-App), eine E-Mail-Adresse zum Absenden sowie Ihren Namen und idealerweise Ihre Postanschrift, denn Broker ordnen Anfragen damit Datensätzen zu.

### Warum ein App-Passwort und nicht mein normales Passwort?

Ein App-Passwort ist ein eigenes, 16-stelliges Passwort, das Ihr Anbieter für genau eine App erzeugt. Es kann nur E-Mails senden und lesen, und Sie können es jederzeit löschen. Ihr eigentliches Passwort erhält Delistd nie. Gmail, iCloud und Fastmail funktionieren so; Outlook.com, Hotmail und Live nutzen eine Microsoft-Anmeldung; Proton Mail braucht die Bridge-App.

### Soll ich meine Haupt-E-Mail-Adresse verwenden?

Sie können, aber eine eigene Adresse für Löschanfragen hält Antworten und neuen Spam aus Ihrem Haupt-Posteingang fern. Wir empfehlen eine eigene Adresse und legen sie auf Wunsch in einer Einrichtungssitzung gemeinsam mit Ihnen an.

### Ich möchte keinem Tool Zugriff auf meine E-Mails geben.

Dann nutzen Sie die Option „selbst senden“. Delistd bereitet jede E-Mail vor, Sie senden sie aus Ihrer eigenen Mail-App ab und markieren sie anschließend als gesendet. Das ist langsamer, weshalb viele einige Anfragen per Hand senden und den Rest von Delistd übernehmen lassen.

## Was Sie erwarten können

### Löschen die Broker alles?

Nicht alle, und niemand kann das versprechen. Manche handeln schnell, manche verlangen ein Formular oder einen Ausweis, manche antworten nie. Delistd hält fest, was jeder Broker geantwortet hat, und sendet nach einem Zeitplan erneut, denn Broker führen Personen immer wieder neu auf. Ignoriert ein Broker die Frist, ist der Export-Bericht Ihr Beweis für eine Beschwerde bei Ihrer Datenschutzaufsichtsbehörde. Siehe [Wenn ein Broker Sie ignoriert](/de/guides/when-a-broker-ignores-you/).

### Wie lange dauert es?

Nach der DSGVO muss ein Broker innerhalb eines Monats antworten; in komplexen Fällen kann die Frist verlängert werden. Das kalifornische Gesetz erlaubt 45 Tage. Antworten treffen über Wochen ein, rechnen Sie also damit, erneut zu senden.

### Findet Delistd heraus, wo meine Daten liegen?

Nein. Es sendet Anträge an die Broker seiner Liste, die zu Ihrem Land und Ihren Einstellungen passen. Es durchsucht nicht das Web nach Ihren Angaben und weiß nicht, welche Broker sie speichern. Viele werden daher antworten, dass sie nichts haben, und jeder von ihnen hat dann die Angaben in Ihrem Schreiben gesehen. Vor Ihrem ersten Versand zeigt es, wie viele Unternehmen das sind, und lässt Sie den Kreis einschränken. Ob ein Broker wirklich etwas gelöscht hat, kann es nicht prüfen, nur festhalten, was er geantwortet hat.

## Die Liste und die Schreiben

### Wie viele Broker stehen auf der Liste?

Mehr als 1.300: 1.371 Einträge in Version 3.7. 1.093 haben eine E-Mail-Adresse, an die Delistd sendet. 278 haben keine: 229 davon haben ein Opt-out-Formular, das Sie selbst ausfüllen, und für 49 gibt es derzeit keinen funktionierenden Weg. Rund 260 Einträge führen nur Daten aus einem einzigen Land und werden für Profile aus anderen Ländern übersprungen. Eine kleinere, von Hand geprüfte Liste mit 81 Brokern steht über `send --list verified` zur Verfügung. Das [Broker-Verzeichnis](/de/brokers/) zeigt alle.

### Welches Schreiben wird gesendet?

Das für Ihr Land: das DSGVO-Schreiben für die EU, den EWR und das Vereinigte Königreich, sonst die von Ihnen gewählte Vorlage. Kalifornien und Colorado haben eigene Schreiben (CCPA und Colorado Privacy Act), und jedes der 20 Länder mit einem lokalen Datenschutzgesetz, von Brasilien, Mexiko und Argentinien bis Japan, der Türkei, Saudi-Arabien und Singapur, erhält ein Schreiben nach seinem eigenen Recht. Siehe [Schreiben und Behörden](/templates/).

### Welche Sprachen werden unterstützt?

Die Oberfläche gibt es in 35 Sprachen. DSGVO-Schreiben gehen in der Sprache des Brokers hinaus, sofern es eine Übersetzung gibt (24 Sprachen einschließlich Englisch), und Beschwerdeschreiben werden in 24 Sprachen verfasst. Siehe [Sprachen](/languages/).

### Bei wem beschwere ich mich, wenn ein Broker mich ignoriert?

Bei Ihrer Datenschutzaufsichtsbehörde. Delistd führt weltweit 61 auf, und `delistd export` und `delistd complaint` verwenden die für Ihr Land zuständige. Siehe [Wenn ein Broker Sie ignoriert](/de/guides/when-a-broker-ignores-you/).

### Kann ich einer Antwort trauen, die besagt, dass meine Daten gelöscht wurden?

Nur so weit, wie sich der Absender überprüfen lässt. Eine Antwort, die Erfolg oder „keine Daten gespeichert“ meldet, darf Ihren Status nur dann ändern, wenn der empfangende Mailserver für den Absender gebürgt hat oder die Antwort Ihre Nachricht zitiert. Andernfalls bewahrt Delistd sie auf, markiert sie, damit Sie sie lesen, und lässt den Status unverändert. Delistd kann außerdem nicht bestätigen, dass ein Broker tatsächlich etwas gelöscht hat.

### Gibt es eine Grenze für die Zahl der gesendeten E-Mails?

Ja. Standardmäßig 450 pro gleitende 24 Stunden, gezählt für das gesamte Postfach; zwei Profile, die von einem Konto aus senden, teilen sich das Limit also. Broker, deren Wartezeit noch läuft, werden übersprungen (31 Tage, wenn sie nicht geantwortet haben, 180 Tage, wenn sie die Löschung bestätigt haben oder keine Daten gespeichert haben), und ein erneutes `delistd send` macht dort weiter, wo es aufgehört hat.

### Warum wurde ein Listen-Update abgelehnt?

Ein Update der Broker-Liste, bei dem mehr als 20 % der Einträge ihre E-Mail-Adresse, ihren Opt-out-Link oder ihre Website geändert haben oder hinzugefügt oder entfernt wurden, wird abgelehnt, weil die Liste bestimmt, wohin Ihre personenbezogenen Daten gemailt werden. Wenn Sie das erwarten (auch ein großes legitimes Update zählt dazu), führen Sie `delistd update-brokers --force` aus; die Schaltfläche in der Weboberfläche erzwingt nie.

## Konten, die Sie selbst löschen

### Löscht Delistd mein Facebook-, Amazon- oder Spotify-Konto?

Nein. Diese Dienste nehmen keine Löschanfragen per E-Mail an. Die [Konten-Checkliste](/accounts/) führt 1.589 Dienste mit der Seite auf, auf der Sie das Konto löschen oder die Löschung Ihrer Daten verlangen, nach Kategorie und Land. Sie öffnen jeden Link selbst.

### Kann es für mich eine E-Mail an einen Dienst senden?

Bei zehn Diensten, deren eigene Seite dazu auffordert, den Antrag per E-Mail zu stellen: ja, aber nur, wenn Sie es einschalten (Einstellungen, Konten-Checkliste), nur für Konten, die Sie als Ihre markiert haben, und erst, nachdem Sie den Entwurf gelesen und abgesendet haben. Die Adresse stammt fest aus der Checkliste, ein Dienst erhält höchstens eine E-Mail in 25 Tagen, und die Automatisierung sendet diese E-Mails nie. Antworten werden dem Konto zugeordnet und dort angezeigt.

### Was passiert mit diesen Antworten in meinem Posteingang?

Sie entscheiden: in den Ordner Delistd verschieben (die Voreinstellung), als gelesen markieren, in Gmail mit einem Label versehen und im Posteingang belassen oder gar nicht anfassen.

## Sicherheit

### Kann ich die Weboberfläche gefahrlos laufen lassen?

Sie lauscht nur auf localhost und hat keine Anmeldung, belassen Sie es also dabei. E-Mail-Passwörter werden mit einem an Ihren Rechner gebundenen Schlüssel verschlüsselt und können zusätzlich mit einer Passphrase gesperrt werden. Die [Sicherheitsseite](/de/security/) erklärt, was gespeichert wird und was jede Prüfung bewirkt.

## Bezahlte Einrichtungssitzungen

### Was muss ich für eine Sitzung bereithalten?

- Einen Computer, auf dem Sie Software installieren können (macOS, Linux oder Windows).
- Ein E-Mail-Konto, das Sie gern für Löschanfragen reservieren, oder wir legen gemeinsam eines an.
- Ihr Smartphone, falls Ihr E-Mail-Anbieter bei der Anmeldung einen Code sendet.
- Ihren Namen und die Postanschrift, die Broker verwenden sollen.

Einen Ausweis oder technische Kenntnisse brauchen Sie nicht.

### Was sehen und behalten Sie?

Während der Sitzung können wir Ihren Bildschirm sehen. Es wird nichts aufgezeichnet. Das Passwort Ihres Postfachs geben Sie selbst auf Ihrem eigenen Rechner ein, wir erhalten es nie und behalten danach keinerlei Zugriff.

### Wie buche und bezahle ich, und wie ändere ich eine Buchung?

Sie erhalten ein Angebot mit dem Endpreis, dann vereinbaren wir per E-Mail einen Termin, und Sie zahlen per Karte. Termine werden mindestens 24 Stunden im Voraus angeboten. Alles Kurzfristigere gibt es nur nach Absprache, gegen 10 € Aufpreis. Eine Sitzung können Sie bei 24 Stunden Vorlauf kostenlos verschieben. Den vollständigen Wortlaut finden Sie in den [Bedingungen](/support/terms/).

### Bieten Sie eine gehostete Version an?

Nein. Eine gehostete Kopie würde bedeuten, dass wir die Zugangsdaten zu Ihrem Postfach und Ihre persönlichen Angaben verwahren, deshalb läuft Delistd auf Ihrem eigenen Rechner.

Fehlt etwas auf dieser Seite, oder möchten Sie kurz berichten, wie Delistd für Sie funktioniert hat? Nutzen Sie das [Feedback-Formular auf GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) oder schreiben Sie einfach an [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}), wenn Sie GitHub nicht verwenden.
