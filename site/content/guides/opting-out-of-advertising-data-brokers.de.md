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

## Geräte- und Werbe-IDs {#device-ids}

Manche Werbefirmen kennen Ihr Telefon, Ihren Fernseher oder Ihren Browser hauptsächlich anhand einer Kennnummer. Sie geben nicht an, Ihren Namen oder Ihre E-Mail-Adresse zu speichern, deshalb schreibt Delistd ihnen keine E-Mails. Sie müssen vom Gerät selbst aus handeln, und zwar in dieser Reihenfolge.

1. Um Daten löschen zu lassen, öffnen Sie zuerst den Link der Firma unten auf dem betreffenden Gerät oder Browser. Das Formular liest die ID dort aus oder bittet Sie, Ihre Werbe-ID einzugeben.
2. Stoppen Sie danach das weitere Tracking. iPhone: Einstellungen → Datenschutz & Sicherheit → Tracking, „Apps erlauben, Tracking anzufordern“ ausschalten. Android: Einstellungen → Datenschutz → Werbung, Werbe-ID löschen.
3. Schalten Sie bei einem Smart-TV die Werbepersonalisierung und die Erfassung der Sehgewohnheiten aus. Blockieren Sie im Browser Drittanbieter-Cookies und löschen Sie die vorhandenen.

Wenn Sie ID oder Cookies vorher löschen, kann eine Firma die alten Daten womöglich nicht mehr finden. Manche Firmen bieten nur einen Widerspruch an, keine Löschung.

### Firmen

{{< device-id-vendors >}}
