---
title: "Wenn ein Broker Sie ignoriert"
description: "Wenn ein Datenbroker Ihre Anfrage ignoriert: Fristen, welche Belege Sie aufbewahren sollten und wie Sie sich bei einer Aufsichtsbehörde beschweren, samt Ausblick auf das Verfahren."
---

Die meisten Broker kommen der Anfrage nach, sobald sie eingeht: Die Anfrage selbst und die Haftung, die sie auslöst, erledigen die Arbeit. Manche tun es nicht, und dies ist der Eskalationsweg.

## 1. Die Frist kennen

- DSGVO (EU/EWR): ein Monat ab dem Tag, an dem der Verantwortliche die Anfrage
  erhalten hat. Um bis zu zwei weitere Monate verlängerbar, aber nur, wenn er
  Ihnen das innerhalb des ersten Monats mit Begründung mitgeteilt hat.
- UK GDPR: dasselbe, ein Monat, um zwei verlängerbar.
- CCPA (Kalifornien): 45 Tage, einmal auf insgesamt 90 verlängerbar, wenn
  darüber informiert wird.
- Andere US-Bundesstaatsgesetze: in der Regel 45 Tage (teils 30), oft mit einer
  Verlängerung.

Ein automatisches „Wir haben Ihre E-Mail erhalten“ ist keine Antwort. Die Frist
ist versäumt, wenn der Zeitraum ohne inhaltliche Antwort, ohne
Löschbestätigung und ohne begründete Ablehnung verstreicht.

## 2. Belege aufbewahren

Führen Sie `delistd export` aus. Es erzeugt pro Broker ein einzelnes Dokument:
was wann gesendet wurde, eine Kopie der Anfrage, jede Antwort mit Datum, die
aktuelle Pipeline-Stufe und eine ausdrückliche Liste der Verantwortlichen, die
**die Frist überschritten haben, ohne inhaltlich zu antworten**. Die Frist läuft ab dem ersten Versand an jeden Broker nach dessen letzter inhaltlicher Antwort (ein späterer automatischer erneuter Versand setzt sie nicht zurück). `--format html`
lässt sich sauber als PDF drucken, um es einer Beschwerde beizufügen.

Eine Beschwerde ist stärker, wenn Sie Folgendes belegen können:

- die ursprüngliche Anfrage (Datum, Empfänger, vollständiger Text);
- den Nachweis der Zustellung (keine Unzustellbarkeitsmeldung oder eine Antwort,
  die sie zitiert);
- jede Eingangsbestätigung oder Teilantwort, jeweils mit Datum;
- das Datum, an dem die Frist verstrichen ist;
- bei einer Ablehnung: die angegebene Begründung, damit Sie darlegen können,
  warum sie nicht trägt.

`delistd export` stellt all das zusammen, außer dem rohen Zustellbeleg Ihres
Mail-Anbieters; bewahren Sie auch diesen auf.

## 3. Die richtige Aufsichtsbehörde wählen

Nach Artikel 77 DSGVO können Sie bei der Datenschutzbehörde des EU/EWR-Landes
Beschwerde einlegen, in dem Sie leben, in dem Sie arbeiten oder in dem der
Verstoß stattfand, nach Ihrer Wahl. Die [Seite der Aufsichtsbehörden](/de/authorities/)
listet alle auf; `delistd export` nennt zudem die für Ihr Land zuständige.

- Grenzüberschreitend tätige Broker: Sie wenden sich weiterhin an Ihre *örtliche*
  Behörde. Bei einem Unternehmen, das in mehreren EU-Ländern tätig ist,
  stimmt sich diese Behörde im Rahmen des One-Stop-Shop-Mechanismus mit der
  „federführenden“ Behörde des Brokers ab; Sie müssen nicht herausfinden, welche
  das ist, oder im Ausland Beschwerde einlegen.
- Deutschland: Bei einer Beschwerde gegen ein privates Unternehmen wenden Sie
  sich an die Aufsichtsbehörde Ihres eigenen Bundeslandes, nicht an die
  Bundesbeauftragte (BfDI). Die BfDI-Website verlinkt die Liste der 16
  Landesbehörden.
- UK: Beschweren Sie sich bei der ICO unter
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Die Beschwerde einreichen

Jede Behörde nimmt Beschwerden kostenlos entgegen, die meisten über ein
Online-Formular. Geben Sie an:

- Ihre Identifikations- und Kontaktdaten;
- den Namen und (falls bekannt) die Anschrift des Brokers;
- was Sie wann verlangt haben und dass Sie sich auf Artikel 17 gestützt haben;
- was er getan oder nicht getan hat, jeweils mit Datum;
- das PDF von `delistd export` und Ihre Mail-Unterlagen als Anhang;
- was Sie wollen: eine Anordnung, Ihre Daten zu löschen und dies zu bestätigen.

Sie brauchen keinen Anwalt, und Sie müssen keinen konkreten Schaden erlitten
haben.

## 5. Was Sie erwarten können

- Die Behörde muss Sie innerhalb von drei Monaten über den Stand informieren,
  und Sie können einen gerichtlichen Rechtsbehelf gegen sie einlegen
  (Artikel 78), wenn sie sich nicht mit der Beschwerde befasst oder den Fall
  ohne guten Grund abweist.
- Die Ergebnisse reichen von einem Schreiben an den Broker (oft schon
  ausreichend) über eine verbindliche Löschanordnung bis zu einer Geldbuße.
- Die meisten Behörden sind langsam; Verfahren können ein bis mehrere Jahre
  dauern. Aber eine offene Beschwerde setzt das Unternehmen schon für sich
  unter Druck, und viele Broker erledigen die einzelne Anfrage, sobald die
  Behörde Kontakt aufnimmt.

## 6. Schadensersatz

Artikel 82 DSGVO gibt einen Anspruch auf Schadensersatz für materielle *oder*
immaterielle Schäden (einschließlich seelischer Belastung), die durch einen
Verstoß entstanden sind. Ansprüche werden vor den ordentlichen Zivilgerichten
Ihres Landes geltend gemacht, oft in einem vereinfachten Verfahren für geringe
Streitwerte. Die zugesprochenen Beträge für einen einzelnen ignorierten
Löschantrag sind bescheiden, aber die Möglichkeit besteht.

## 7. noyb und kollektive Wege

[noyb.eu](https://noyb.eu) veröffentlicht gebrauchsfertige Beschwerdevorlagen
und übernimmt gelegentlich strategische Fälle direkt. Manche Länder erlauben
auch Verbraucher- oder Datenschutzorganisationen, im Namen betroffener
Personen Beschwerde einzureichen und deren Rechte wahrzunehmen (Artikel 80).

## 8. Vereinigte Staaten

- Kalifornien: Melden Sie ein nicht reagierendes Unternehmen der California
  Privacy Protection Agency (CPPA) oder dem Attorney General des Bundesstaates.
- Andere Bundesstaaten: Beschwerden gehen an das Büro des Attorney General des
  Bundesstaates; ein privates Klagerecht wegen unterlassener Löschung gibt es
  in der Regel nicht.
- Kalifornischer DELETE Act: Einwohner können über die DROP-Plattform des
  Bundesstaates einen einzigen Löschantrag an alle registrierten Datenbroker
  senden ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Broker müssen
  Anfragen seit dem 1. August 2026 bearbeiten und haben nach dem Abgleich 90
  Tage Zeit zur Löschung. Nutzen Sie das zuerst und gehen Sie dann einzelnen
  Brokern nach, die Sie ignorieren.

---

*Nichts davon ist Rechtsberatung. Sie sind für das verantwortlich, was Sie einer
Behörde übermitteln.*
