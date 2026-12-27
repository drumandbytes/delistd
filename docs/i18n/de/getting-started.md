<!-- description: Schritt-für-Schritt-Einrichtung für Einsteiger: Delistd herunterladen, ein Gmail-App-Passwort erstellen, den Einrichtungsassistenten ausführen und die ersten Löschanfragen senden. -->

# Erste Schritte, Schritt für Schritt

Diese Anleitung richtet sich an Menschen, die noch nie eine Kommandozeile oder ein selbst gehostetes Tool benutzt haben. Sie dauert etwa 15 Minuten. Wenn Sie nicht weiterkommen, springen Sie zur [Fehlerbehebung](#fehlerbehebung).

Delistd läuft auf Ihrem eigenen Computer und hat keinen Server von uns. Wohin Ihre Daten gehen:

- **Ihr E-Mail-Anbieter** (Gmail usw.): erhält die E-Mails, die Delistd sendet, und lässt es Antworten lesen, mithilfe Ihres App-Passworts.
- **Die Datenbroker**: erhalten Ihre Löschanfragen, die Ihren Namen und alle von Ihnen eingegebenen Angaben enthalten. Opt-out-Formulare und Bestätigungslinks öffnen ebenfalls Websites der Broker. Jeder angeschriebene Broker erhält sie, auch wenn sich herausstellt, dass er nichts über Sie speichert.
- **GitHub**: nur, wenn Sie auf „Broker-Liste aktualisieren“ klicken (oder `delistd update-brokers` ausführen), und dann lädt Delistd eine öffentliche Datei herunter. Ihre Angaben werden dabei nicht gesendet.
- **Ihr KI-Agent**: nur, wenn Sie die experimentelle [MCP-Funktion](mcp.md) einschalten.

An das Delistd-Projekt geht nichts, und es gibt kein Tracking und keine Telemetrie.

## Bevor Sie beginnen

Sie brauchen:

- Einen Computer mit macOS, Windows oder Linux. Delistd ist keine Smartphone-App.
- Eine E-Mail-Adresse, von der aus Sie gern senden (Gmail, iCloud, Fastmail und andere funktionieren). Delistd sendet jede Löschanfrage von dort, sodass die Antworten der Broker in Ihrem Posteingang landen.
- Ihren Namen und, wenn Broker Sie zuverlässig finden sollen, Ihre Postanschrift.

Sie müssen **nicht** programmieren können.

## Schritt 1: Festlegen, wie E-Mails gesendet werden

Delistd kann die E-Mails für Sie senden oder sie Ihnen zum eigenen Senden übergeben. Entscheiden Sie sich jetzt, denn davon hängt ab, was Sie später eingeben.

| | Delistd sendet sie | Sie senden sie selbst |
|---|---|---|
| Einrichtung | Ein zusätzlicher Schritt: ein App-Passwort erstellen (unten) | Nichts einzurichten |
| An Delistd übergebenes Passwort | Ein App-Passwort, nicht Ihr echtes | Keines |
| Aufwand pro Broker | Keiner für den Versand; manche Antworten erfordern Ihr Handeln | Jede E-Mail von Hand öffnen, prüfen und senden |
| Geeignet für | Die meisten Menschen | Menschen, die keinem Tool E-Mail-Zugriff geben wollen |

Wenn Sie „selbst senden“ wählen, springen Sie weiter zu [Schritt 5](#schritt-5-einrichtungsassistent-starten) und wählen auf der E-Mail-Seite die Option **Überspringen**. Wie das funktioniert, steht unter [Manuell senden](#manuell-senden).

## Schritt 2: Ein App-Passwort besorgen (Gmail)

Delistd fragt nicht nach Ihrem Google-Passwort. Es verlangt ein **App-Passwort**, ein eigenes, 16-stelliges Passwort, das Google für genau eine App erzeugt. Es kann nur E-Mails senden und lesen, Sie können es jederzeit löschen, und Ihr echtes Google-Passwort bleibt privat.

Delistd nutzt nicht „Mit Google anmelden“ (OAuth). Google verlangt dafür eine App-Prüfung, die ein selbst gehostetes Open-Source-Tool realistischerweise nicht bestehen kann. Ein App-Passwort ist die unterstützte Alternative.

1. Gehen Sie zu [myaccount.google.com/security](https://myaccount.google.com/security) und melden Sie sich an.
2. Suchen Sie **2-Step Verification** (Bestätigung in zwei Schritten). Steht dort **Off**, schalten Sie sie ein und folgen Sie den Anweisungen (eine Telefonnummer oder eine Authenticator-App genügt). Ohne sie sind App-Passwörter nicht verfügbar.
3. Öffnen Sie [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Wenn die Seite meldet, die Einstellung sei „für Ihr Konto nicht verfügbar“, lesen Sie die [Fehlerbehebung](#fehlerbehebung).
4. Geben Sie einen Namen wie `Delistd` ein und klicken Sie auf **Create**.
5. Google zeigt in einem gelben Kasten ein 16-stelliges Passwort an, etwa `abcd efgh ijkl mnop`. Kopieren Sie es jetzt. Google zeigt es nicht noch einmal an. Leerzeichen spielen beim Einfügen in Delistd keine Rolle.

Lassen Sie dieses Fenster offen oder fügen Sie das Passwort vorübergehend irgendwo ein, bis Schritt 5.

Nutzen Sie einen anderen Anbieter? Die [Anbietertabelle](email-providers.md) listet auf, was jeder braucht (iCloud und Fastmail verwenden ebenfalls App-Passwörter; Proton Mail braucht seine Bridge-App).

## Schritt 3: Delistd herunterladen

Wählen Sie die Zeile, die zu Ihrem Computer passt.

**macOS oder Linux mit Homebrew** (öffnen Sie die Terminal-App und fügen Sie diese zwei Zeilen ein):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows oder macOS/Linux ohne Homebrew:**

1. Öffnen Sie die [Releases-Seite](https://github.com/drumandbytes/delistd/releases/latest).
2. Laden Sie unter **Assets** die Datei für Ihr System herunter:
   - Windows: die Datei, die auf `_windows_amd64.exe` endet (zum Beispiel `delistd_<version>_windows_amd64.exe`)
   - Mac mit Apple-Chip (M1 oder neuer): `_darwin_arm64.tar.gz`
   - Mac mit Intel-Chip: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (oder `_arm64` bei ARM)
3. Legen Sie sie an einem leicht auffindbaren Ort ab, etwa im Ordner Downloads. Auf einem Mac oder unter Linux entpacken Sie die `.tar.gz` per Doppelklick.

Sie wissen nicht, welchen Mac Sie haben? Apple-Menü > **Über diesen Mac**: „Chip: Apple M…“ bedeutet Apple-Chip, „Prozessor: Intel“ bedeutet Intel.

Windows zeigt beim ersten Mal womöglich einen blauen Bildschirm „Der Computer wurde durch Windows geschützt“, weil die Datei nicht code-signiert ist. Klicken Sie auf **Weitere Informationen** und dann auf **Trotzdem ausführen**. Wenn auf einem Mac gemeldet wird, die App könne nicht geöffnet werden, lesen Sie die [Fehlerbehebung](#fehlerbehebung).

## Schritt 4: Delistd starten

**Windows:** Doppelklicken Sie die heruntergeladene `.exe`. Ein schwarzes Fenster öffnet sich, und Ihr Browser öffnet Delistd. Lassen Sie das schwarze Fenster offen: Wenn Sie es schließen, stoppt Delistd.

**macOS (heruntergeladene Datei):** Doppelklicken Sie die entpackte Datei `delistd`. Terminal öffnet sich, und Ihr Browser öffnet Delistd. Verweigert macOS das, lesen Sie die [Fehlerbehebung](#fehlerbehebung).

**macOS oder Linux mit Homebrew:** Öffnen Sie die App **Terminal** (Cmd+Leertaste drücken, `Terminal` eingeben, Eingabetaste drücken), geben Sie `delistd` ein und drücken Sie die Eingabetaste.

**Linux (heruntergeladene Datei):** Öffnen Sie ein Terminal in dem Ordner mit der Datei und führen Sie `./delistd` aus.

Öffnet sich Ihr Browser nicht von selbst, öffnen Sie **<http://localhost:8080>**. Diese Adresse funktioniert nur auf Ihrem eigenen Computer. Für einen anderen Port führen Sie stattdessen `delistd serve -p 3000` aus.

## Schritt 5: Einrichtungsassistent starten

Die Seite führt Sie durch drei Bildschirme.

**1. Willkommen.** Klicken Sie auf **Loslegen**. Wenn Sie lieber eine andere Sprache nutzen, schaltet die Auswahl im Seitenfuß die ganze Oberfläche um (35 Sprachen, siehe [languages.md](languages.md)); die Wahl wird in Ihrem Browser gespeichert.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-de-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-de-light.webp" alt="Bildschirm „Ihre Angaben“" width="420">
</picture>

**2. Ihre Angaben.** Geben Sie Ihren Namen, Ihre E-Mail-Adresse und idealerweise Ihre Anschrift und Ihr Land ein. Broker ordnen Anfragen damit Datensätzen zu; je genauer die Angaben, desto mehr Datensätze werden gefunden. Das bleibt auf Ihrem Computer. Optionale Felder (Telefon, Geburtsdatum, frühere Namen) helfen, sind aber nicht erforderlich. Jedes angeschriebene Unternehmen erhält die Felder, die Sie ausfüllen; die optionalen sind also eine Abwägung.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-de-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-de-light.webp" alt="Bildschirm „E-Mail verbinden“ mit ausgewähltem Gmail" width="420">
</picture>

**3. E-Mail verbinden.**

- **E-Mail-Anbieter:** Wählen Sie **Gmail** (oder Ihren Anbieter). Die Servereinstellungen werden automatisch ausgefüllt. Ignorieren Sie das Aufklappmenü **Servereinstellungen**.
- **E-Mail-Adresse:** Ihre Gmail-Adresse.
- **App-Passwort:** Fügen Sie den 16-stelligen Code aus Schritt 2 ein.
- Klicken Sie auf **Weiter**.

Um stattdessen von Hand zu senden, klicken Sie unter der Schaltfläche „Weiter“ auf **Überspringen – ich sende die E-Mails selbst** und lassen die Felder leer.

Delistd bietet Ihnen dann an, eine **Test-E-Mail** an Sie selbst zu senden. Klicken Sie darauf, prüfen Sie Ihren Posteingang (und den Spam-Ordner) und fahren Sie fort. Schlägt der Test fehl, lesen Sie die [Fehlerbehebung](#fehlerbehebung).

## Schritt 6: Die ersten Anfragen senden

1. Öffnen Sie **Broker** im oberen Menü. Lesen Sie **Vor Ihrem ersten Versand**: Dort sehen Sie, wie viele Unternehmen eine E-Mail bekämen und welche Ihrer Angaben jedes Schreiben enthält. Delistd weiß nicht, welche davon Daten über Sie speichern: Viele werden antworten, dass sie nichts haben, und eine gesendete E-Mail lässt sich nicht zurückholen.
2. Wählen Sie, wer Ihre Anträge erhalten soll, setzen Sie bei Bedarf den Haken bei „Nur die zum Auffinden meiner Datensätze nötigen Angaben senden“ und klicken Sie auf **Speichern und Versand erlauben**. Um vorher zu prüfen, öffnen Sie **Erweiterte Versandfilter** und klicken Sie auf **Vorschau: An alle senden**.
3. Klicken Sie auf **An alle senden**. Sie bestätigen zuerst, wie viele Unternehmen jetzt eine E-Mail erhalten. Delistd sendet bis zu 450 E-Mails pro Tag (knapp unter dem Limit von Gmail) und macht beim nächsten Lauf weiter, bis jeder Broker kontaktiert wurde.
4. Lassen Sie es einige Tage in Ruhe. Die **Übersicht** zeigt, wer geantwortet hat und was Sie erledigen müssen.

„An alle senden“ sendet E-Mails an die Broker, die Anfragen per E-Mail annehmen (über 1.000 der 1.400+ in der Liste). Die übrigen nehmen nur ein Opt-out-Formular auf ihrer eigenen Website an; die Seite Broker markiert sie und verlinkt das Formular, und Sie füllen sie selbst aus.

Manche Broker antworten mit einem Link zum Anklicken oder einem Formular zum Ausfüllen. Delistd listet diese auf der Seite **Pipeline** auf, sodass Sie sehen, wo etwas von Ihnen verlangt wird. [Broker-Antworten](broker-replies.md) erklärt, was jede Antwortart bedeutet.

Ihr Land bestimmt das Schreiben. Profile aus der EU und dem EWR senden das DSGVO-Schreiben, und wo eine Übersetzung existiert, in der Sprache des Brokers. Die 20 Länder mit einem Schreiben nach lokalem Recht, vom Vereinigten Königreich, Brasilien und Mexiko bis zur Türkei, Saudi-Arabien und Singapur, erhalten ein Schreiben nach ihrem eigenen Recht (das UK-GDPR-Schreiben ist auf Englisch), und Einwohner von Colorado können unter **Einstellungen** das Schreiben nach dem Colorado Privacy Act wählen. [templates.md](templates.md) hat die Liste.

Broker führen Personen mit der Zeit erneut auf, wiederholen Sie den Versand also alle paar Wochen. Damit Delistd das automatisch erledigt, öffnen Sie **Einstellungen → Automatisierung** und installieren den Zeitplan.

## Manuell senden

Wenn die Option „Überspringen“ gewählt ist, sendet Delistd nie etwas. Auf der Seite **Broker** hat jeder Broker einen Link **E-Mail**, der die versandfertige Nachricht mit einer Schaltfläche **Im Mailprogramm öffnen** zeigt. Senden Sie sie aus Ihrer gewohnten Mail-App und klicken Sie dann auf **Als gesendet markieren**, damit Delistd sie nachverfolgt. Bei mehr als 1.400 Brokern ist das langsamer, weshalb viele es für eine Handvoll wichtiger Broker nutzen und den Rest von Delistd senden lassen.

## Fehlerbehebung

**Die Seite „App passwords“ meldet, dass sie nicht verfügbar ist.** Google blendet sie aus, wenn die Bestätigung in zwei Schritten ausgeschaltet ist, bei Konten mit erweitertem Schutz und bei vielen Arbeits- oder Schulkonten (Google Workspace), bei denen der Administrator sie abgeschaltet hat. Lösung: Schalten Sie die Bestätigung in zwei Schritten ein, nutzen Sie eine private Gmail-Adresse oder wählen Sie die Option „Überspringen“ und senden Sie von Hand.

**Die Test-E-Mail schlägt mit „authentication failed“ oder „username and password not accepted“ fehl.** Das App-Passwort wurde falsch eingegeben oder widerrufen. Erstellen Sie in Schritt 2 ein neues und fügen Sie es unter **Einstellungen** erneut ein. Verwenden Sie das App-Passwort, nicht Ihr Google-Passwort.

**Das Senden bricht mit „says the sending limit was reached“ ab.** Ihr E-Mail-Anbieter hat Sie vorerst gedrosselt (ein Tageslimit oder zu viele Anmeldeversuche hintereinander). Die Einstellungen sind in Ordnung: Erstellen Sie das App-Passwort nicht neu. Solche Begrenzungen werden meist innerhalb von 24 Stunden zurückgesetzt, und Delistd macht beim nächsten Lauf dort weiter, wo es aufgehört hat. Tritt es immer wieder auf, senken Sie `daily_send_limit` unter die Grenze Ihres Anbieters.

**Die Test-E-Mail kommt nie an.** Prüfen Sie den Spam-Ordner. Prüfen Sie dann den Ordner **Gesendet** Ihres Gmail-Kontos: Ist sie dort, hat das Senden funktioniert.

**macOS: „kann nicht geöffnet werden, da Apple nicht prüfen kann, ob die App Schadsoftware enthält“.** Die Datei ist nicht signiert. Klicken Sie sie entweder mit der rechten Maustaste an, wählen Sie **Öffnen** und dann noch einmal **Öffnen**, oder führen Sie dies einmal im Terminal aus dem Ordner aus, der die Datei enthält:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` lädt nicht.** Stellen Sie sicher, dass das schwarze Fenster oder das Terminal-Fenster aus Schritt 4 noch offen ist. Belegt ein anderes Programm den Port 8080, führen Sie `delistd serve -p 3000` aus und rufen Sie `http://localhost:3000` auf.

**Ich habe das Fenster geschlossen, und Delistd wurde gestoppt.** Starten Sie es erneut wie in Schritt 4. Ihre Einstellungen und Ihr Verlauf sind gespeichert und kommen zurück.

**Ich möchte kein Fenster offen lassen.** Nutzen Sie **Einstellungen → Automatisierung**, damit Ihr Computer Delistd nach Zeitplan im Hintergrund ausführt.

Immer noch festgefahren? [Eröffnen Sie ein Issue](https://github.com/drumandbytes/delistd/issues/new) und nennen Sie, welcher Schritt fehlgeschlagen ist und was der Bildschirm zeigte. Fügen Sie Ihr App-Passwort niemals in ein Issue ein.

## Wie es weitergeht

- Der Tab **Konten** listet auf, wo Sie Ihr Konto bei sozialen Medien, Shops, Dating-Diensten und anderen Anbietern löschen, die keine Löschanfragen per E-Mail annehmen: [account-checklist.md](account-checklist.md)
- [security.md](security.md): wo Ihre Daten und Passwörter gespeichert werden und was Delistd damit tut und nicht tut
- [broker-replies.md](broker-replies.md): was Sie mit jeder Art von Antwort tun
- [multi-profile.md](multi-profile.md): auch für einen Partner oder Verwandten senden
- [commands.md](commands.md): die vollständige Befehls- und Einstellungsreferenz, wenn Sie mehr Kontrolle wünschen
