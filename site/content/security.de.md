---
title: "Sicherheits- und Datenschutzmodell"
description: "Was Delistd speichert, was Ihren Rechner verlässt, wie E-Mail-Passwörter geschützt werden und welche Prüfungen für Antworten von Brokern, Links und Listen-Updates gelten."
---

Dies ist eine Übersetzung zur Orientierung; maßgeblich ist die englische Fassung.

Delistd läuft auf Ihrem eigenen Rechner. Diese Seite beschreibt, was es speichert, was es sendet und wie es mit Eingaben umgeht, denen es nicht trauen kann. Die beschriebenen Prüfungen stehen im Code.

## Was Ihren Rechner verlässt

- Die Löschanfragen gehen von Ihrem E-Mail-Konto an die Broker. Antworten liest Delistd mit einem Login auf Ihr eigenes Postfach. Wenn Sie Kopien einschalten (standardmäßig aus), geht jede E-Mail auch an Ihre eigene Adresse.
- Opt-out-Formulare und Bestätigungslinks öffnen sich auf der eigenen Website des Brokers.
- GitHub erhält eine Anfrage nach der öffentlichen Broker-Liste, wenn Sie ein Update anfordern. Ihre Angaben werden dabei nicht übermittelt. Wenn Sie den Hinweis auf neue Listen einschalten (standardmäßig aus), fragt Delistd zusätzlich einmal am Tag nach. Auch ein mit Delistd verbundener KI-Assistent kann nachfragen.
- Outlook.com-Konten melden sich direkt bei Microsoft an.
- Nichts geht an das Delistd-Projekt. Es gibt kein Konto, keine Synchronisierung und keine Telemetrie.

## Was gespeichert wird

Ihr Profil, Ihre Einstellungen und Ihr Verlauf liegen als Dateien unter `~/.delistd`. Die Konfigurationsdatei ist nur für Sie lesbar. E-Mail-Passwörter werden mit einem an Ihren Rechner und Ihr Benutzerkonto gebundenen Schlüssel verschlüsselt, sodass eine kopierte Datei anderswo nicht funktioniert. Sie können eine Passphrase hinzufügen; danach lassen sich die Passwörter ohne sie nicht entschlüsseln, und es gibt keine Wiederherstellung, wenn Sie sie vergessen. Ihre Markierungen in der Checkliste zum Löschen von Konten liegen in der Verlaufsdatenbank und nie in der Konfigurationsdatei.

## Die Weboberfläche

Sie lauscht nur auf localhost und hat keinen Login. Sie weist Anfragen für andere Hostnamen und Anfragen zurück, die von anderen Websites ausgelöst wurden. Wenn Sie sie in einem Container betreiben, veröffentlichen Sie den Port nur auf `127.0.0.1`.

## Antworten sind nicht vertrauenswürdig

- Eine Antwort, die wie „erledigt“ oder „wir haben keine Daten über Sie“ klingt, ändert den Status einer Anfrage nur dann, wenn der empfangende Mailserver den Absender bestätigt hat (ein bestandenes DMARC- oder DKIM-Ergebnis) oder die Antwort Ihre gesendete Nachricht zitiert. Andernfalls wird sie zum Lesen aufbewahrt und zur Prüfung markiert.
- Eine Unzustellbarkeitsmeldung ohne einen solchen Nachweis wird nie verwendet, um die Adresse eines Brokers automatisch zu entfernen.
- Bei mehreren Profilen in einem Postfach wird eine Antwort unter dem Profil abgelegt, dessen Nachricht sie zitiert.
- Bestätigungslinks werden nur geöffnet, wenn sie `https` verwenden, auf die eigene Domain des sendenden Brokers zeigen und bei jeder Weiterleitung dort bleiben. Formulare werden nur auf den eigenen `https`-Seiten des Brokers ausgefüllt.

## Die Broker-Liste

Updates sind signiert. Delistd lehnt Listen ab, die nicht mit seinem Schlüssel signiert sind, und diese Prüfung lässt sich nicht abschalten. Die Liste bestimmt, wohin Ihre Daten gemailt werden. Ein Update wird geprüft, bevor es etwas ersetzt, und Delistd lehnt ein Update ab, bei dem mehr als 20 % der vorhandenen Broker ihre E-Mail-Adresse, ihren Opt-out-Link oder ihre Website geändert haben (oder hinzugefügt oder entfernt wurden), es sei denn, Sie übergeben `--force`. Nach einem Upgrade von Delistd hat die in die neue Version eingebaute Liste Vorrang vor einem älteren Download, bis Sie wieder aktualisieren.

## Sendelimits

Das tägliche Limit (standardmäßig 450) gilt für das gesamte Postfach: Profile, die vom selben Konto aus senden, teilen es sich, ebenso die E-Mails zum Löschen von Konten. Delistd hält nach drei Authentifizierungsfehlern in Folge an.

Alle Einzelheiten stehen in der [Sicherheitsdokumentation](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Um ein Problem zu melden, eröffnen Sie ein [GitHub-Issue](https://github.com/drumandbytes/delistd/issues) oder schreiben Sie an {{< param supportEmail >}}.

## Eine Sicherheitslücke melden

Eröffnen Sie für eine Sicherheitslücke kein öffentliches Issue. Nutzen Sie die [private Meldung von Sicherheitslücken](https://github.com/drumandbytes/delistd/security/advisories/new) auf GitHub oder schreiben Sie an contact@drumandbytes.com. Sie erhalten innerhalb von 5 Werktagen eine Bestätigung und innerhalb von 10 Werktagen eine erste Einschätzung. Behebungen werden in den Release Notes genannt. Die vollständige Richtlinie finden Sie in der [Sicherheitsrichtlinie von Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Geben Sie nie ein Passwort oder Token an.
