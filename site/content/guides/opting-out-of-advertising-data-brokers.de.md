---
title: "Opt-out bei Werbe-Datenbrokern"
description: "Die lange Reihe von Adtech- und Data-Append-Brokern, die Ihre Geräte-IDs und Kontaktdaten kaufen und verkaufen, und warum eine gut formulierte E-Mail die meisten von ihnen abdeckt."
---

Die meisten Unternehmen im [Broker-Verzeichnis](/de/brokers/) sind keine
Personensuchseiten, sondern **Werbe- und Data-Append-Broker**: Sie kaufen
Marketingprofile (Interessen, Kaufabsicht, ungefährer Standort,
Haushaltsmerkmale), reichern sie an und verkaufen sie an Werbetreibende und
andere Datenunternehmen weiter.

Eine schicke „Entfernen“-Seite haben sie selten. Aber es gelten dieselben
Gesetze, und dieselbe E-Mail funktioniert bei fast allen.

## Das Vorgehen

Senden Sie jedem eine DSGVO-Löschanfrage (EU/EWR) oder eine
CCPA-Löschanfrage (Kalifornien). Delistd erledigt das gesammelt: Das ist der
Zweck von `delistd send`, oder Sie senden sie von Hand mit `delistd draft` /
`delistd send --manual`.

Wenn Delistd für einen Broker keine funktionierende E-Mail-Adresse hinterlegt
hat, suchen Sie auf der Website des Unternehmens nach einer Datenschutzseite
oder einer Seite zu „Ihren Datenschutzoptionen“; Adtech-Firmen, die unter
US-Bundesstaatsgesetze fallen, haben zunehmend eine.

## Was Sie erwarten können

- Viele antworten gar nicht, sind aber trotzdem zum Handeln verpflichtet.
- Manche sagen, sie „erkennen“ Sie nicht, weil sie mit Cookies oder
  Geräte-IDs arbeiten und nicht mit Ihrem Namen. Wenn Sie keine ihrer
  Tracking-Kennungen tragen (z. B. weil Sie Drittanbieter-Cookies blockieren),
  ist unter Ihrem Namen möglicherweise tatsächlich nichts gespeichert, aber
  die Anfrage zwingt sie trotzdem zur Prüfung.
- Einige verlangen die Nutzung eines bestimmten Formulars. Folgen Sie dem.

## Geräte- und Werbe-IDs

Bei Brokern mit dem Etikett **device-id-only** hilft keine E-Mail, sondern das
Zurücksetzen der Werbe-ID auf Ihrem Smartphone (iOS: Einstellungen →
Datenschutz & Sicherheit → Tracking / Apple-Werbung; Android: Einstellungen →
Datenschutz → Werbung) und das Abschalten personalisierter Werbung. Die
Details stehen auf diesen Seiten.
