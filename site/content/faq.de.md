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

Ihre Angaben bleiben auf Ihrem Computer. Die Anfragen gehen von Ihrem Mail-Konto an die Broker, und genau das ist der Zweck des Tools. An das Delistd-Projekt geht nichts: kein Konto, keine Synchronisierung, keine Telemetrie. Die [Datenschutzseite](/de/privacy/) nennt die Einzelheiten.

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

Nach der DSGVO muss ein Broker innerhalb eines Monats antworten; in komplexen Fällen kann die Frist verlängert werden. Das kalifornische Gesetz erlaubt 45 Tage. Antworten treffen über Wochen ein, der erste Versand ist also der Anfang, nicht das Ende.

### Findet Delistd heraus, wo meine Daten liegen?

Nein. Es sendet Anfragen an die Broker auf seiner Liste. Es durchsucht das Web nicht nach Ihren Angaben und kann nicht überprüfen, ob ein Broker tatsächlich etwas gelöscht hat, sondern nur festhalten, was er gesagt hat.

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

Nein, und das ist Absicht. Eine gehostete Kopie würde bedeuten, dass wir die Zugangsdaten zu Ihrem Postfach und Ihre persönlichen Angaben verwahren. Wenn Sie es auf Ihrem eigenen Rechner ausführen, bleibt beides bei Ihnen.

Fehlt etwas auf dieser Seite, oder möchten Sie kurz berichten, wie Delistd für Sie funktioniert hat? Nutzen Sie das [Feedback-Formular auf GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) oder schreiben Sie einfach an [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}), wenn Sie GitHub nicht verwenden. Wenn Delistd Ihnen genützt hat, hilft ein Stern auf [GitHub](https://github.com/drumandbytes/delistd) oder eine Weiterempfehlung dabei, dass es mehr Menschen erreicht.
