<!-- description: Jeder Delistd-Befehl, jedes Flag und jeder config.yaml-Schlüssel: Löschanfragen senden, den Posteingang überwachen und die lokale Weboberfläche betreiben. -->

# Befehle und Konfiguration

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Befehle

Jeder Befehl außer `profile`, `add-broker` und `list-brokers` akzeptiert ein globales `--profile <id>`; bei einem einzigen Profil lassen Sie es weg, bei mehreren ist es Pflicht ([multi-profile.md](multi-profile.md)). `--config <path>` und `--brokers <path>` sind ebenfalls global.

| Command | What it does |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Die Weboberfläche (das, was ein Doppelklick auf die Binärdatei startet). `--listen` und `--allowed-hosts` sind für Container und lokale Netzwerke gedacht ([docker.md](docker.md)) |
| `init` | Interaktive Einrichtung der Konfiguration |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Löschanfragen senden; `--manual` führt Sie durch die Liste, sodass Sie jede selbst senden |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Die E-Mails erzeugen, auf stdout oder als eine `.eml` pro Broker |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Eine von Hand gesendete Anfrage festhalten |
| `monitor [--days 7] [--watch] [--reclassify]` | Den Posteingang nach Antworten durchsuchen; `--reclassify` lässt den Klassifizierer erneut über jede gespeicherte Antwort laufen |
| `status [--limit 50]` / `pipeline` | Verlauf und Statistik; welche Broker nachverfolgt werden müssen |
| `confirm` / `fill` | Bestätigungslinks aus Broker-E-Mails anklicken; Opt-out-Formulare mit einem Browser ausfüllen. `DELISTD_CHROME_URL=http://host:9222` bindet einen vorhandenen Chrome an ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Beweisbericht für eine Beschwerde bei einer Datenschutzbehörde oder bei noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Pro Verantwortlichem, der seine Frist überschritten hat (oder den genannten), eine Beschwerde nach Art. 77 DSGVO in der Sprache der Behörde entwerfen (24 Sprachen; `--lang en` erzwingt Englisch). Textdateien, Modus 0600; nur Behörden nach DSGVO/UK GDPR |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Die Broker-Liste, ohne Broker, die nur andere Länder als das Ihres Profils bearbeiten |
| `add-broker` | Einen eigenen Broker hinzufügen |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Den Eintrag korrigieren, wenn eine E-Mail unzustellbar war; unzustellbare Adressen finden und entfernen |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Prüfung von MX und Website auf Erreichbarkeit; `--fix` entfernt tote E-Mail-Domains |
| `validate-brokers [file]` | Strukturprüfung (IDs, Namen, Regionen, E-Mails, URLs; Exit-Code ungleich null bei einem Problem); ohne Argument werden beide eingebauten Listen geprüft |
| `update-brokers [--check]` | Die neueste Liste abrufen (bedingt; schreibt `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Unbeaufsichtigter Zyklus: für jedes Profil senden, was fällig ist, dann die Postfächer durchsuchen |
| `schedule install\|remove\|status` | launchd oder systemd alle 6 Stunden `auto --once` ausführen lassen |
| `passphrase set\|clear` | Zusätzliche Sperre für gespeicherte Mail-Passwörter ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Benannte Profile |
| `oauth login [--client-id ID] [--email ADDRESS]` | Mit einem Gerätecode bei Outlook.com anmelden und das Konto als Sende- und Posteingangskonto speichern ([outlook.md](outlook.md)); setzt eine vorhandene Konfiguration voraus. Verwendet die gemeinsame Microsoft-App von Delistd, sofern nicht `--client-id`, ein `client_id` in der Konfiguration oder `DELISTD_OAUTH_CLIENT_ID` etwas anderes vorgibt |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Lokaler MCP-Server über stdio (experimentell); Agenten-Stapel freigeben oder auflisten ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Für Maintainer: die Daten schreiben, aus denen die Website ihre Anleitungsseiten baut |

**Broker-Liste.** Sie ist in die Binärdatei eingebettet. Für `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` und `serve` gilt diese Reihenfolge: `--brokers <path>`, dann `options.broker_file`, dann `options.broker_list: verified` (die kleinere, aus Registern gewonnene Liste, `data/brokers-verified.yaml`), dann `~/.delistd/brokers.yaml` (aus `update-brokers`), dann die eingebettete vollständige Liste. `send --list full|verified` überschreibt `options.broker_list` für einen Lauf. Andere Befehle (`audit-brokers`, `guides`, `list-brokers`) verwenden immer die vollständige Liste. `add-broker` und `cleanup-bounces` bearbeiten `./data/brokers.yaml` in einem Quell-Checkout (oder die `--brokers`-Datei); eine installierte Kopie schreibt Ihre eigenen Einträge nach `~/.delistd/brokers.local.yaml`, die über die jeweils verwendete Liste gelegt werden (gleiche ID: Ihr Eintrag gewinnt) und von `update-brokers` nie angetastet werden. Ein installiertes `cleanup-bounces --remove` (und das Clear der Weboberfläche) hält nur die unzustellbare Adresse in `~/.delistd/dead-emails.yaml` fest: Jeder Broker, dessen aktuelle E-Mail dort steht, wird mit geleerter E-Mail und einem datierten Hinweis geladen, und der Rest des Eintrags folgt weiter den Listen-Updates; gibt eine spätere Liste diesem Broker eine neue Adresse, wird die neue verwendet. Ältere Versionen kopierten den ganzen bereinigten Eintrag nach `brokers.local.yaml`; beim Laden der Liste werden solche unveränderten Kopien in `dead-emails.yaml`-Einträge umgewandelt, und alles, was Sie bearbeitet haben, bleibt unberührt.

**Auswahl-Flags.** `--region` und `--category` können wiederholt werden oder kommagetrennte Werte nehmen, bei `send`, `draft`, `mark-sent`, `list-brokers` und `audit-brokers` (Werte innerhalb eines Flags werden mit ODER, verschiedene Flags mit UND verknüpft); `send` nimmt zusätzlich `--broker` und `--exclude`. `--status eligible` (der Standard) bedeutet: nie gesendet, fehlgeschlagen oder letzter Erfolg mindestens 25 Tage her.

**Automatisierung.** `auto --once` führt einen Zyklus aus; ohne das Flag läuft `auto` im Vordergrund in einer Schleife alle `--every` (mindestens 1h) und weigert sich zu starten, solange der Betriebssystem-Job installiert ist. `schedule install` schreibt einen launchd-Agenten (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, Ausgabe in `auto.log` neben der Konfiguration) oder einen systemd-User-Timer (`delistd-auto.timer`, Ausgabe im Journal), der `auto --once --config <abs path>` um 00:07, 06:07, 12:07 und 18:07 ausführt; verpasste Termine laufen beim Aufwachen. Es ist alle 6 Stunden und nicht täglich, weil `daily_send_limit` ein gleitendes 24-Stunden-Fenster ist: Ein Lauf genau 24 Stunden später würde das Limit noch ausgeschöpft vorfinden. Alle Modi teilen sich `auto.lock` im Konfigurationsverzeichnis, sodass sich Zyklen nie überschneiden, und schreiben das letzte Ergebnis nach `auto-state.json` (angezeigt von `schedule status`).

Die Karte Settings → Automation der Weboberfläche leistet dasselbe ohne Terminal: den Betriebssystem-Job installieren oder entfernen, den In-App-Planer einschalten (`schedule.enabled`: Solange `serve` geöffnet ist, führt er alle 6 Stunden `auto --once` als Kindprozess aus) oder jetzt einen Zyklus ausführen. Sie umfasst jedes Profil. „Send all“ verweigert sich, solange ein Zyklus die Sperre hält, und ein durch das Tageslimit angehaltener und beim Start fortgesetzter Job überspringt Broker, die seit der Pause gesendet wurden.

**Entsprechungen in der Weboberfläche.** `export` ist History → Export evidence; `complaint` ist History → Complaint letters (ein .zip, dieselben Sprachregeln); `mark-bounced` ist der Link „bounced?“ neben einem Sent-Status auf Brokers; `update-brokers` ist Settings → Broker List (es lädt auch die Liste des laufenden Servers neu); `add-broker` ist Brokers → + Add broker. Die Pflege der gemeinsamen Liste (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) und die Browser-Automatisierung (`fill`, `confirm`) bleiben der CLI vorbehalten. Die vollständige Zuordnung: [ui-cli-parity.md](ui-cli-parity.md).

## Konfiguration

`delistd mcp` teilt sich Konfiguration, Broker-Liste, Profile und Verlauf mit der Weboberfläche; Stapel starten erst, nachdem Sie sie freigegeben haben ([mcp.md](mcp.md)). Es ist experimentell und nicht Teil des Stabilitätsversprechens ([stability.md](stability.md)).

Die Benutzerkonfiguration liegt unter `~/.delistd/config.yaml` (das vollständige Schema siehe `config.example.yaml`). Wichtige Abschnitte:

- `profiles`: ein Eintrag pro Person: `id` (stabil, im Verlauf gespeichert, `default` für das von `delistd init` angelegte) + Name/Adresse/E-Mail + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones`, um Datensätze zu erfassen, die unter alten Identitäten geführt werden (bearbeitbar in `delistd init` / `delistd profile edit` und im Webformular des Profils, einer pro Zeile). Jeder Eintrag kann eigene `mail.email`/`mail.inbox` setzen, um über ein dediziertes Konto zu senden/zu überwachen statt über die gemeinsamen Blöcke weiter unten; siehe [multi-profile.md](multi-profile.md). `passphrase_protected` (oberste Ebene) wird von `delistd passphrase set` gesetzt und kennzeichnet Mail-Passwörter als passphrasengeschützt. `country` ist ein ISO-3166-1-Alpha-2-Code (`init` und das Webformular akzeptieren einen Namen und speichern den Code). Eine 1.x-Konfiguration (Block `profile:` auf oberster Ebene, Freitext-Land, `email.provider`) wird beim ersten Laden migriert, und das Original wird mit geleerten Passwörtern gesichert
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS ist standardmäßig an: Port 465 = implizites TLS, jeder andere Port = verpflichtendes STARTTLS; `use_tls: false` wird nur ohne Benutzernamen akzeptiert (ein lokales Relay). Loopback-Hosts (Proton Mail Bridge) überspringen die Zertifikatsprüfung. `provider:` ist optional (nur `smtp` wird akzeptiert). Voreinstellungen für die Einrichtung stehen in `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, oder `custom`, um Ihren eigenen `custom_template`-Text zu verwenden: Go-Template mit den eingebauten Feldern, optional mit erster Zeile `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (Pfad zu Ihrer eigenen Liste), `regions`, `excluded_brokers`, `excluded_categories` (jeden Broker einer Kategorie überspringen, z. B. `requires-id`), `send_mode` (`manual` = Delistd sendet nie; mit `draft` / `send --manual` erzeugen, mit `mark-sent` festhalten; kein `email:`-Block nötig)
- `email.smtp` / `inbox` nehmen für Outlook.com auch `auth: oauth2` und `client_id` entgegen, geschrieben von `delistd oauth login` (das Refresh-Token wird verschlüsselt in `password` aufbewahrt). Siehe [outlook.md](outlook.md)
- `inbox`: IMAP-Einstellungen (`provider` = eine Preset-ID, die `server`/`port` füllt, oder setzen Sie sie direkt; 993 = TLS, andere Ports = STARTTLS), für `monitor`/`pipeline`/den Posteingangs-Scan der Weboberfläche. Standardmäßig gemeinsam für jedes Profil, das keinen eigenen `mail.inbox`-Override setzt (siehe [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` durchsucht in einem Lauf jedes eigenständige Postfach, der Scan/Rescan der Weboberfläche nur das eigene Postfach des aktiven Profils
- `pipeline`: Einstellungen der Browser-Automatisierung für `fill`
- `schedule`: `enabled: true` lässt ein laufendes `delistd serve` alle 6 Stunden einen automatisierten Zyklus ausführen (der In-App-Ersatz, wenn der Betriebssystem-Job aus `schedule install` nicht eingerichtet ist; wird ignoriert, solange er es ist). Auch über die Karte Settings → Automation der Weboberfläche einstellbar
