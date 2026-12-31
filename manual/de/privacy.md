# Datenschutz und Sicherheit

Deine Chats, Aufgaben und Dateien bleiben auf deinem Computer und deinen Geräten. Was über unseren Server läuft, ist verschlüsselt, mit [einer Ausnahme](#was-bei-uns-ankommt) in Version 0.1.1.

## Wer was sieht

| | Chats, Aufgaben, Dateien | Was dort zu sehen ist |
| --- | --- | --- |
| Dein Computer und deine Geräte | Ja | Alles, sie gehören dir |
| Unser Relay | Nein, verschlüsselt | Netzwerkadressen, die ID des Computers, wann und wie viel gesendet wurde und was [weiter unten steht](#was-bei-uns-ankommt) |
| Der Anbieter des Agenten | Was du diesem Agenten schreibst und die Dateien, die er liest | Dasselbe, wie wenn du den Agenten im Terminal benutzt |
| Apple | Nein, verschlüsselt | Dass eine Mitteilung gekommen ist |

Zu Hause, im selben Netzwerk, kann die App direkt mit dem Computer sprechen. Dann laufen die Chats gar nicht über unser Relay.

[Im Browser](browser.md#ist-das-so-sicher-wie-die-app) kommt ein Risiko hinzu: Die Seite selbst kommt von unserem Server.

## Was bei uns ankommt

- Nur in Version 0.1.1: der Anfang der ersten Nachricht eines neuen Projekts, bis zu 600 Zeichen. Ein Sprachmodell macht daraus den Namen des Projekts, und wir speichern den Text nicht. Die nächste Version sendet ihn nicht mehr.
- Deine E-Mail-Adresse, wenn du eine angibst. Zusammen mit ihr speichern wir Namen und Art deiner Computer und Geräte und wann jedes hinzugefügt und zuletzt gesehen wurde. In den Einstellungen kannst du das alles löschen.
- Ein Problem, das du meldest. Du siehst den ganzen Bericht Wort für Wort, bevor du ihn sendest. Den können wir lesen.

## Wie Geräte verbunden werden

- Ein Code gilt einmal und zehn Minuten lang. Nach ein paar falschen Versuchen verfällt er.
- Die Schlüssel entstehen auf dem Gerät und auf dem Computer. Bei uns kommen sie nie an.
- Telefon verloren? Öffne auf einem anderen Gerät **Einstellungen**, **Geräte** und entferne es. Es verliert sofort den Zugriff.

Einen Account brauchst du nicht anzulegen. Eine E-Mail-Adresse ist freiwillig.

## Die Anbieter der Agenten

Ein Agent sendet deine Nachrichten und die Dateien, die er liest, an seinen Anbieter, über deinen eigenen Account dort. Vor der ersten Nachricht an jeden Agenten bittet dich die App um deine Zustimmung. **Daten für Agenten** in den Einstellungen zeigt, wozu du Ja gesagt hast.

## Was Agenten auf deinem Computer dürfen

Sie arbeiten in deinem Namen: Was du lesen und ändern kannst, können sie auch. Deshalb:

- Riskante Schritte werden vor der Ausführung [geprüft](agents.md#wer-die-agenten-kontrolliert), und manche kommen zu dir.
- Aufgaben arbeiten [in Kopien](parallel.md#warum-sie-sich-nicht-in-die-quere-kommen), wenn das Projekt mehrere gleichzeitig erlaubt, und was eine Aufgabe gemacht hat, lässt sich rückgängig machen.
- Secrets werden [mit ihrem Namen weitergegeben](attachments-and-secrets.md#einem-agenten-ein-secret-geben), nicht in Chats kopiert.

Keine Prüfung ist perfekt. Sichere, was dir wichtig ist, wie du es ohnehin tun würdest.

Den vollständigen Text findest du in der [Datenschutzerklärung](https://lunokod.semenov.ai/privacy).
