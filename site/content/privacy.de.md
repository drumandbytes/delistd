---
title: "Datenschutz"
description: "Was diese Website erhebt (cookielose, aggregierte Besuchszahlen), was das Delistd-Tool auf Ihrem Rechner nicht erhebt (nichts über Ihre Nutzung gelangt zu uns) und was die Drumandbytes OÜ speichert, wenn Sie bezahlte Einrichtungshilfe anfragen."
---

Dies ist eine Übersetzung zur Orientierung; maßgeblich ist die englische Fassung.

Unter diesem Namen laufen drei verschiedene Dinge, für die sehr unterschiedliche Antworten gelten: das Tool und diese Website, die so gut wie nichts erheben, und der optionale bezahlte Einrichtungsservice, der einige Ihrer Angaben tatsächlich speichert.

## Das Tool

Delistd läuft auf Ihrem eigenen Rechner. Ihr Profil, die Broker, die Sie
kontaktiert haben, und jede Antwort, die Sie erhalten haben, bleiben in einer
lokalen Datenbank auf diesem Rechner. Löschanfragen gehen direkt von Ihrem
Mail-Konto an den Broker.

An uns wird nichts gesendet. Es gibt kein Konto, keine Synchronisierung, keine
Telemetrie und keinen Server von uns auf dem Weg. Wir könnten Ihnen nicht
sagen, wie viele Menschen Delistd nutzen oder welche Broker sie angeschrieben
haben, weil wir nichts davon je erhalten.

Das folgt aus der Bauweise des Tools, und Sie können es im Quellcode nachprüfen.

### Was Ihren Rechner verlässt

Das sind die einzigen Verbindungen, die Delistd herstellt. Jede ist im Quellcode nachvollziehbar.

| An | Was es erhält | Wann |
| --- | --- | --- |
| Ihr E-Mail-Anbieter | Die Löschanfragen, die Sie senden (SMTP), und ein Login zum Lesen der Antworten (IMAP). Wenn Sie Kopien einschalten (standardmäßig aus), geht jede E-Mail auch an Ihre eigene Adresse | Wenn Sie senden oder nach Antworten suchen |
| Die Datenbroker | Die Anfrage selbst: Ihr Name und die Angaben, die Sie eingegeben haben, per E-Mail aus Ihrem eigenen Postfach. Opt-out-Formulare und Bestätigungslinks öffnen sich auf der eigenen Website des Brokers | Wenn Sie senden, ein Formular ausfüllen oder einen Link bestätigen |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Ein Download der öffentlichen Broker-Liste. Keine Ihrer Angaben; die Anfrage enthält nur `delistd-update-brokers` | Nur wenn Sie `delistd update` ausführen oder in den Einstellungen auf die Schaltfläche klicken. Wenn Sie den Hinweis auf neue Listen einschalten (standardmäßig aus), fragt Delistd zusätzlich einmal am Tag nach. Auch ein mit Delistd verbundener KI-Assistent kann nachfragen. |
| Microsoft | Die Anmeldung, bei Outlook.com-, Hotmail- und Live-Konten | Bei der Anmeldung und wenn das Token erneuert wird |
| Ihr KI-Assistent | Was die Tools zurückgeben, wenn Sie `delistd mcp` ausführen und einen Stapel freigeben | Nur solange `delistd mcp` läuft |

Sonst wird nichts kontaktiert. Delistd prüft nicht auf neue Versionen, lädt keine Schriften oder Skripte von anderen Websites und sendet keine Absturzberichte. Das [Sicherheits- und Datenschutzmodell](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) nennt, wo jeder dieser Punkte im Code durchgesetzt wird.

### Anmeldung bei Outlook.com

Microsoft akzeptiert für Outlook.com-, Hotmail- und Live-Konten nur OAuth. Wenn
Sie diese Anmeldung nutzen, genehmigen Sie Delistd auf der eigenen Seite von
Microsoft, und Ihr Computer spricht direkt mit Microsoft. Die Anmeldung (ein
Refresh-Token) wird auf Ihrem Computer gespeichert, wie ein Passwort
verschlüsselt, und nur zum Senden Ihrer Anfragen und zum Lesen der Antworten
verwendet. Drumandbytes hat die App „Delistd“ bei Microsoft registriert, erhält
aber keine Tokens, keine E-Mails und keine Liste, wer sich angemeldet hat.
Microsoft verarbeitet als Anbieter Ihres Kontos die Anmeldung nach den eigenen
Datenschutzbestimmungen. Microsoft zeigt die App auf seiner Genehmigungsseite als von einem verifizierten Herausgeber an (Drumandbytes OÜ). Sie können
Delistd jederzeit in den App-Berechtigungen Ihres Microsoft-Kontos widerrufen.

## Diese Website

Die Website besteht aus statischen Seiten, die von Cloudflare Pages
ausgeliefert werden. Cloudflare sitzt davor und führt zwei Arten aggregierter
Zählungen:

- Seitenaufrufe (Cloudflare Web Analytics): welche Seiten besucht werden,
  ungefähr wie oft, und Referrer.
- Verweise: welche Website oder welcher Link einen Besuch ausgelöst hat: der
  Name der verweisenden Website (oder ein kurzes Kürzel, das wir an eigene
  Links hängen) und der Seitenpfad, ohne den Query-String. Drei Monate
  gespeichert.

Beide setzen keine Cookies, verwenden keine websiteübergreifende Kennung und
speichern Ihre IP-Adresse nicht. Wir haben keine Möglichkeit, Sie darin
herauszugreifen, und deshalb gibt es auch kein Cookie-Banner, durch das Sie
klicken müssten.

Bei der Auslieferung dieser Seite an Sie ist ein Auftragsverarbeiter beteiligt:

| Wer | Was sie sehen | Warum |
| --- | --- | --- |
| Cloudflare | Ihre IP-Adresse und Anfrage-Header, wie bei jedem Webserver | Auslieferung der Website, aggregierte Besucherzahlen |

## Bezahlte Einrichtung und Support

Das Tool und diese Website sehen nie Ihre Zugangsdaten oder Ihre Broker-Antworten. Wenn Sie bei der [Drumandbytes OÜ](/de/support/) ein Angebot anfragen oder für Einrichtungshilfe zahlen, ist das ein gesondertes Verhältnis, und die Drumandbytes OÜ (Estland, Angaben unten) ist der Verantwortliche für das, was damit verbunden ist.

Was wir von Ihnen erheben: Ihren Namen und Ihre E-Mail-Adresse, was Sie uns zu Ihrer Einrichtung mitteilen (Betriebssystem, Land, Mail-Anbieter), Ihren gewählten Termin und die Rechnungsdaten auf einer Rechnung. Diese Angaben müssen Sie uns machen, damit wir ein Angebot erstellen und die Arbeit ausführen können.

| Was | Warum | Wie lange |
| --- | --- | --- |
| Name, E-Mail-Adresse und was Sie uns geschrieben haben | Um Ihnen zu antworten, ein Angebot zu erstellen und die Arbeit auszuführen | Solange die Anfrage oder die Arbeit offen ist; wenn Sie nicht Kunde werden, anschließend gelöscht |
| Korrespondenz mit Kunden | Um Sie zu unterstützen und mit etwaigen Ansprüchen umzugehen | Bis zu drei Jahre nach der Arbeit, danach gelöscht |
| Rechnungsdaten auf einer Rechnung | Um Sie abzurechnen und unsere buchhalterischen Pflichten zu erfüllen | Sieben Jahre, wie es das estnische Buchführungsgesetz verlangt |

Live-Einrichtungssitzungen werden nicht aufgezeichnet. Während einer Sitzung können wir Ihren Bildschirm sehen, auf dem Ihr Profil oder Broker-Antworten zu sehen sein können, aber wir behalten nichts davon. Das Postfachpasswort geben Sie auf Ihrem eigenen Computer ein; wir erhalten es nie, schreiben es nicht auf und behalten danach keinerlei Zugriff auf Ihren Rechner.

Wer sonst damit umgeht: Wir setzen dafür einige Dienstleister ein, die nach unseren Weisungen handeln:

| Wer | Was sie verarbeiten | Warum |
| --- | --- | --- |
| Stripe | Ihre Zahlungsdaten und die Rechnung | Zahlungsabwicklung, Belege und gegebenenfalls Steuern |
| Unser E-Mail-Anbieter | Ihre Nachrichten an uns und von uns | Um Ihnen zu antworten |

Einige dieser Dienstleister verarbeiten Daten möglicherweise außerhalb des EWR. Wo sie das tun, stützen sie sich auf gesetzlich anerkannte Garantien, etwa einen Angemessenheitsbeschluss oder Standardvertragsklauseln. Wir verkaufen Ihre Angaben nicht und verwenden sie nicht für Marketing, und wir treffen keine automatisierten Entscheidungen über Sie.

Alles Weitere regeln die [Bedingungen für die bezahlte Einrichtung](/support/terms/).

## Rechtsgrundlage

Aggregierte, cookielose Analyse auf einer öffentlichen Website: berechtigtes
Interesse, Artikel 6 Absatz 1 Buchstabe f DSGVO. Ungefähr zu wissen, wie viele
Menschen das Projekt finden, ist verhältnismäßig, und es kann niemanden
identifizieren.

Bezahlte Einrichtung und Support: Maßnahmen auf Ihre Anfrage vor einem Vertrag
und dessen Erfüllung (Artikel 6 Absatz 1 Buchstabe b) sowie das Aufbewahren von
Rechnungen, weil das Gesetz es verlangt (Artikel 6 Absatz 1 Buchstabe c).

## Ihre Rechte

Von dieser Website halten wir keine personenbezogenen Daten über Sie; über die
aggregierten Zählungen und das, was die oben genannten Auftragsverarbeiter in
ihren eigenen Logs behalten, hinaus wird nichts gespeichert. Es gibt also
nichts von Ihnen, das wir exportieren oder löschen könnten.

Wenn Sie uns geschrieben haben oder Kunde waren, können Sie von uns erfahren,
was wir gespeichert haben, es berichtigen oder löschen lassen, die Einschränkung
der Nutzung verlangen, es in einem gängigen Format erhalten oder der Nutzung
widersprechen. Die Löschung erstreckt sich nicht auf Rechnungen, die wir von
Gesetzes wegen aufbewahren müssen. Wo wir uns auf Ihre Einwilligung stützen,
können Sie sie jederzeit widerrufen. Schreiben Sie an
<privacy@drumandbytes.com>, wir antworten innerhalb eines Monats.

Wenn Sie das Tool nutzen, liegen die Daten auf Ihrem Computer, unter Ihrer
Kontrolle. Löschen Sie die Datenbank, und sie sind weg.

## Wer verantwortlich ist

Delistd wird von der Drumandbytes OÜ (Registrierungscode 17599202), Uus-Sadama
tn 21-207, 10120 Tallinn, Estland, betrieben. Schreiben Sie zu allem auf dieser
Seite, einschließlich der oben genannten Rechte, an <privacy@drumandbytes.com>.

Sie können auch alles öffentlich als
[GitHub-Issue](https://github.com/drumandbytes/delistd/issues/new) vorbringen.

Wenn Sie meinen, dass wir etwas falsch machen, können Sie sich bei der
estnischen Datenschutzaufsicht (Andmekaitse Inspektsioon, <https://www.aki.ee>)
beschweren oder, wenn Sie anderswo in der EU oder im EWR sind, bei Ihrer
nationalen Datenschutzbehörde; siehe [Aufsichtsbehörden](/de/authorities/).
