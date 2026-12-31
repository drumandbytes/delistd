<!-- description: Was die semantische Versionierung von Delistd verspricht: Konfiguration, CLI, Daten und Formate, die innerhalb einer Major-Version nicht brechen. -->

# Stabilität und Versionierung

Delistd folgt der [semantischen Versionierung](https://semver.org/). Eine Änderung, die ein funktionierendes Setup brechen könnte, erfordert eine neue Major-Version; neue Funktionen kommen in Minor-Versionen, Korrekturen und Aktualisierungen der Broker-Liste in Patch-Versionen.

Diese Seite definiert, was als „funktionierendes Setup“ gilt.

## Stabil: bricht innerhalb einer Major-Version nicht

- **`config.yaml`**: jeder Schlüssel im Schema in [configuration.md](configuration.md#every-key) und [commands.md](commands.md#konfiguration), einschließlich `social.*`, `inbox.account_replies` und `options.no_local_law`. Eine Konfiguration, die mit 4.0 funktioniert, wird in jeder 4.x weiter geladen und verhält sich gleich. Neue Schlüssel sind optional und haben als Standard das alte Verhalten; `inbox.auth_server_id` ist ein solcher additiver Schlüssel. Ältere Formate werden weiterhin geladen und beim nächsten Speichern in der aktuellen Form neu geschrieben:
  - `email.provider` wird nicht mehr gelesen; es fällt beim nächsten Speichern weg
  - `smtp.use_tls` kann ausdrücklich gesetzt werden
  - entfernte Schlüssel wie `pipeline.auto_confirm` werden ignoriert
- **CLI-Befehle und Flags**, die `delistd --help` und `delistd <command> --help` anzeigen:
  - Namen, Argumente und Bedeutung bleiben gleich.
  - Exit-Codes: 0 bedeutet Erfolg und ungleich null Misserfolg. Zwei Flags nutzen sie gezielt: `delistd update --check` beendet sich mit 1, wenn eine Aktualisierung verfügbar ist, und `audit-brokers --fail-on-dead` beendet sich mit einem Wert ungleich null, wenn ein Broker tot ist. `fill` und `confirm` beenden sich mit einem Wert ungleich null, wenn jeder Eintrag eines Laufs fehlgeschlagen ist, und `delistd update` beendet sich mit einem Wert ungleich null, wenn es eine Liste verweigert, in der mehr als 20 % der Einträge ihre E-Mail-Adresse, ihre `opt_out_url`, ihre Website-Domains oder ihre ID geändert haben (`--force` übernimmt sie).
  - Ein ausgemustertes Flag funktioniert bis zur nächsten Major-Version weiter, mit einer Veraltungswarnung. (`monitor --once` wurde in 1.x ausgemustert und in 2.0 entfernt; `auto --once` ist ein anderes, aktuelles Flag.)
- **`history.db`**: Upgrades migrieren beim ersten Start automatisch, ohne manuellen Schritt. Spalten werden nur hinzugefügt; `broker_responses.reviewed`, `broker_responses.unverified` und `removal_requests.minimal` (0 für Zeilen aus der Zeit davor) sind solche Ergänzungen. Ein Downgrade auf eine ältere Version nach einem Upgrade wird nicht unterstützt.
- **Format von `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` und die optionalen `countries`, `language` und `search_url`): `delistd update` holt in jedem 3.x-Release die aktuelle Liste von `main`, das Format darf also nur optionale Felder hinzugewinnen. Eine `id` entspricht `[A-Za-z0-9][A-Za-z0-9._-]*` (die mitgelieferten sind kleingeschrieben); der Dateiname von Entwurf und Screenshot für eine ID mit Großbuchstaben ist die kleingeschriebene ID plus ein kurzer Hash. Ihre eigenen Listen in `options.broker_file` bleiben gültig. `delistd update` installiert nur signierte Releases der Listen; mit `--url` akzeptiert es auch eine unsignierte `brokers.yaml` Ihrer Wahl.
- **Feldnamen von `delistd export --format json`**: Felder dürfen hinzukommen, aber nie umbenannt oder entfernt werden. Werkzeuge, die den Nachweisbericht verarbeiten, können sich darauf verlassen. 1.3 fügte `pipeline_set_by` sowie die Antwort und den Pipeline-Wert `no_data_held` hinzu; jede Anfrage trägt `minimal` (ob das Schreiben mit `minimal_details` gesendet wurde; false für ältere Zeilen); Konsumenten sollten Werte ignorieren, die sie nicht kennen.
- **`delistd mcp`**: die Namen, Argumente und Ergebnisse der Tools sowie die Unterbefehle `approve`/`pending`. Neue Tools, optionale Argumente und Ergebnisfelder können hinzukommen.

## Nicht abgedeckt: kann sich in jedem Release ändern

- Die Weboberfläche: ihre Seiten, Routen, HTMX-Endpunkte und ihr Layout. Sie ist eine lokale Oberfläche, keine API.
- Menschenlesbare CLI-Ausgabe: Tabellen, Emoji und Formulierungen. Nutzen Sie `export --format json` für alles, was maschinell gelesen wird.
- Der Wortlaut der Vorlagen für Löschanfragen und Beschwerdeschreiben samt ihrer Übersetzungen sowie der übersetzte Text der Weboberfläche. Er wird verbessert, wenn uns Broker-Antworten zeigen, was funktioniert.
- Der Inhalt der Broker-Listen, von `data/social.yaml` (die Checkliste zur Kontolöschung), von `data/authorities.yaml` und der Mail-Anbieter-Voreinstellungen in der Einrichtung. Voreinstellungen füllen nur Felder vor, eine geänderte Voreinstellung verändert also nie eine gespeicherte Konfiguration.
- Versteckte Befehle, etwa `guides`, der Seitengenerator der Projektwebsite.
- Go-Pakete unter `internal/`. Delistd ist ein Programm, keine Bibliothek.

## In 4.0 entfernt

[upgrading-to-4.0.md](upgrading-to-4.0.md) listet auf, was 4.0 entfernt hat und was Sie ändern müssen.

## Die Umbenennung von Eraser zu Delistd

Das Projekt wurde in 2.3 von Eraser in Delistd umbenannt. Jeder alte Name funktionierte durch 2.x weiter. 3.0 entfernte den Befehl `eraser`, die Umgebungsvariablen `ERASER_*` und das Image-Tag `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) listet auf, was zu ändern ist. Zwei Weiterleitungen bleiben bestehen: `eraser.drumandbytes.dev` auf `delistd.dev` (Pfad bleibt erhalten) und der Homebrew-Cask `eraser`, den der Tap in `delistd` umbenennt.

Der alte Go-Modulpfad `github.com/drumandbytes/eraser/cmd/eraser@latest` hat für 2.x nie funktioniert (Go ignoriert v2+-Tags ohne Modulsuffix `/v2`) und installierte unter dem alten Pfad stillschweigend v1.8.0. Nutzen Sie `@main`, Homebrew, Docker oder einen Release-Download. Für Go-Modulpfade gibt es keine Weiterleitung.

Was sich im Namen geändert hat und wie bestehende Setups übernommen werden, steht in [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
