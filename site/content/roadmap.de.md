---
title: "Roadmap"
description: "Woran Delistd als Nächstes arbeitet, was erwogen wird und was bereits veröffentlicht ist. Themen ohne Termine."
---

Das ist eine Liste von Absichten ohne Termine, und nichts davon ist ein Versprechen. Sie umfasst, was das Projekt in etwa den nächsten zwölf Monaten vorhat und was nicht. Was schon erschienen ist, steht im [Änderungsprotokoll](/changelog/). Ideen und Stimmen sind in den [Discussions](https://github.com/drumandbytes/delistd/discussions) willkommen.

## Als Nächstes: Version 4.0

Ein Hauptrelease, weil beide Punkte unten Teil des [Stabilitätsvertrags](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md) werden.

**Broker-Liste als Daten-Release.** Heute ist die Liste eine YAML-Datei, die vom Hauptzweig geladen wird. Der Plan:

- Die Broker-Liste, die Checkliste zum Löschen von Konten und die Liste der Datenschutzbehörden werden als datierte, versionierte, signierte Releases veröffentlicht. YAML bleibt die Quelle, die Mitwirkende bearbeiten; die CI erzeugt daraus ein kompaktes Paket.
- Aktualisieren heißt dann „das neue Release holen“, mit einem Hinweis, was sich geändert hat, und braucht keine neue App-Version mehr.
- Ein optionaler Hinweis, dass eine neue Liste erschienen ist. Er ist standardmäßig aus und fragt einmal nach. Wer ihn einschaltet, lässt die App höchstens einmal täglich eine kleine Datei abrufen; die [Datenschutzseite](/de/privacy/) wird das sagen. Ohne ihn wird nichts kontaktiert, solange Sie nicht auf die Aktualisieren-Schaltfläche drücken.

**MCP-Server verlässt den experimentellen Status.** `delistd mcp` wird stabil, sobald er durch einen Test festgeschrieben ist und ein Release überstanden hat: ein Oberflächentest und ein Schema-Portabilitätstest legen Toolnamen, Argumente und Schemas fest, und ein CI-Job prüft ihn mit einem zweiten Client. Bis dahin bleibt er außerhalb des Vertrags.

## Nicht geplant

- **Eine gehostete Version.** Es gibt kein Konto, keine Synchronisierung und keine Telemetrie, und das Projekt erhält Ihre Daten nie. Ein Dienst, der Ihre Angaben speichert, würde das brechen, deshalb bleibt Delistd etwas, das Sie selbst betreiben.
- **Alles, was von sich aus beim Projekt anfragt.** Die einzige optionale ausgehende Prüfung auf der Roadmap ist der Hinweis auf die Broker-Liste oben, und er ist standardmäßig aus.

## Wird erwogen

- **Ein Designsystem.** Eine dokumentierte Sammlung von Komponenten und Tokens, eine Styleguide-Seite, die jede Komponente in jedem Zustand zeigt, und eine Barrierefreiheitsprüfung in der CI. Die Oberfläche hat die Bausteine bereits; das würde sie festhalten und einheitlich halten.
- **Oberflächeneinstellungen.** Mehr Auswahl dazu, wie die Oberfläche aussieht und sich verhält. Welche, ist offen; sagen Sie es uns in den Discussions.
- **Mac App Store, iPhone und iPad.** Wird erkundet. Eine Mac-App in der Sandbox um die Weboberfläche könnte Browser-Automatisierung und geplante Läufe einschränken. iPhone und iPad sind schwieriger: iOS lässt eine App nicht so im Hintergrund laufen, wie Delistd Ihr Postfach beobachtet, es wäre also eine andere App und keine Portierung. Vorerst ist das Recherche. Signierte und notarisierte Downloads außerhalb des Stores kommen zuerst; der Store selbst bleibt Recherche.

## Kürzlich veröffentlicht

- Briefe für das Vereinigte Königreich und Hongkong, sodass jedes der 19 Länder mit einem lokalen Datenschutzgesetz einen Brief für sein eigenes Gesetz erhält (3.7).
- Ein Nachfassbrief, wenn ein Broker bis zur Frist nicht geantwortet hat, auch als türkische KVKK-Fassung, und eine Option, nur Name, E-Mail und Land zu senden.
- Antworten von einer anderen Domain oder von einer Subdomain des Brokers werden der richtigen Anfrage zugeordnet. Antworten ohne Zuordnung werden aufgelistet, sodass Sie sie von Hand einem Broker zuordnen können, in der App und über MCP.
- Mehr Broker aus dem Vereinigten Königreich, drei weitere Behörden (Indonesien, Taiwan, Hongkong) und Beschwerdehinweise, etwa zu den türkischen und japanischen Einreichungsregeln, in Ihrer Sprache.
- Eine Layoutprüfung in der CI, die die Website und die App in allen 35 Sprachen lädt und bei abgeschnittenem oder überlaufendem Text fehlschlägt.
- Antworten, die nach einer mobilen Werbe-ID fragen, werden markiert, und Sie können antworten, ohne sie an jemand anderen zu senden (3.5).
- Die Checkliste zum Löschen von Konten, mit einem Link zur Löschseite jedes Dienstes.
- Eine [interaktive Demo](/try/de/) mit erfundenen Daten, in 35 Sprachen.
