# Installieren und verbinden

Ein Befehl auf dem Computer, ein Code auf dem Telefon. Das dauert ein paar Minuten.

## Einrichten

1. Öffne auf dem Computer ein Terminal und führe diesen Befehl aus. Administratorrechte brauchst du dafür nicht.

   ```sh
   curl -fsSL https://lunokod.semenov.ai/install | sh
   ```

   Am Ende erscheinen ein QR-Code und neun Ziffern.

   macOS meldet vielleicht, dass ein Programm jetzt im Hintergrund laufen darf. Das ist Lunokod: Es muss laufen, damit dein Telefon es erreicht.

2. Öffne Lunokod auf dem Telefon, tippe auf **Code scannen** und richte die Kamera auf den Code. Keine Kamera zur Hand? Tippe auf **Ziffern eingeben**. Gar keine App? [Nimm einen Browser](browser.md): Dort gelten dieselben Ziffern.

3. Sieh nach, ob ein Agent da ist. Ist noch keiner bereit, fragt die App: **Welches Abo hast du?** Dann hilft sie dir, einen zu installieren.

![Der erste Bildschirm: Code scannen oder Ziffern eingeben](img/first.webp)

Der Code gilt einmal und zehn Minuten lang. Einen neuen bekommst du mit diesem Befehl auf dem Computer:

```sh
~/.local/bin/lunokod pair
```

> **Vor Januar 2027 installiert?** Dann heißt der Befehl `hegemon`, bis Lunokod sich selbst aktualisiert hat. Danach funktionieren beide Namen.

## Wenn auf dem Mac git fehlt

Die Installation sagt es dir, und macOS zeigt ein eigenes Fenster, das die Entwicklerwerkzeuge anbietet: git gehört dazu. Klicke dort auf **Installieren** und gib ihm ein paar Minuten, bevor du dein erstes Projekt beginnst. Kein Fenster zu sehen? Führe `xcode-select --install` aus. Erst mit git können mehrere Aufgaben [nebeneinander laufen](parallel.md), und nur damit lässt sich eine Aufgabe rückgängig machen.

## Auf dem Mac, direkt aus der App

Mit der Mac-App kannst du dir das Terminal sparen: Klicke auf **Auf diesem Mac installieren**. Die App installiert das Programm und verbindet sich von selbst damit.

Fehlt auf dem Mac git, bietet die App an, es zu installieren. Nimm das Angebot an.

## Einen Agenten anmelden

Agenten arbeiten mit deinem eigenen Account. Deshalb musst du jeden einmal anmelden.

| Agent | Wo du ihn anmeldest |
| --- | --- |
| Codex, OpenCode | Vom Telefon aus oder am Computer |
| Claude Code, Antigravity | Am Computer selbst: in seinem Terminal oder in der Mac-App |

Für Claude Code heißt der Befehl `~/.local/bin/claude auth login`. Die App auf dem Telefon zeigt ihn auch an und merkt von selbst, wenn du angemeldet bist.

Wenn du einen Agenten schon im Terminal benutzt, ist er bereits angemeldet, und du musst nichts tun.

## Ein weiteres Gerät verbinden

Öffne **Einstellungen**, dann **Geräte**, dann **Gerät hinzufügen**. Dort erscheint ein neuer Code zum Scannen. Jedes verbundene Gerät sieht alle Chats.

Auch einen zweiten Computer fügst du in den Einstellungen hinzu, mit **Computer hinzufügen**. Um zwischen den Computern zu wechseln, tippe auf dem Hauptbildschirm auf den Namen des Computers.

## Den Computer wach halten

Agenten arbeiten nur, solange der Computer an ist. Während Aufgaben laufen, sorgt Lunokod dafür, dass er nicht einschläft. Soll er jederzeit erreichbar sein, schalte in den Einstellungen **Am Netzteil wach bleiben** ein. Ein zugeklappter Laptop schläft trotzdem.

## Aktualisieren und entfernen

Das Programm auf dem Computer aktualisiert sich selbst. Sind in dem Moment Agenten bei der Arbeit, machen sie danach dort weiter, wo sie aufgehört haben.

Zum Entfernen führe `~/.local/bin/lunokod uninstall` aus. Es fragt, ob auch die Chats gelöscht werden sollen. Deine Projekte bleiben, wo sie sind.
