# Installieren und verbinden

Ein Befehl auf dem Computer, ein Code auf dem Telefon. Das dauert ein paar Minuten.

## Einrichten

1. Öffne auf dem Computer ein Terminal und führe diesen Befehl aus. Administratorrechte brauchst du dafür nicht.

   ```sh
   curl -fsSL https://lunokod.semenov.ai/install | sh
   ```

   Am Ende erscheinen ein QR-Code und neun Ziffern.

2. Öffne Lunokod auf dem Telefon, tippe auf **Code scannen** und richte die Kamera auf den Code. Keine Kamera zur Hand? Tippe auf **Ziffern eingeben**.

3. Sieh nach, ob ein Agent da ist. Ist noch keiner bereit, fragt die App: **Welches Abo hast du?** Dann hilft sie dir, einen zu installieren.

![Der erste Bildschirm: Code scannen oder Ziffern eingeben](img/first.webp)

Der Code gilt einmal und zehn Minuten lang. Einen neuen bekommst du mit diesem Befehl auf dem Computer:

```sh
~/.local/bin/hegemon pair
```

> **Warum „hegemon“?** So heißt das Programm auf dem Computer. Die App heißt Lunokod, der Befehl `hegemon`, und beide gehören zusammen.

## Auf dem Mac, direkt aus der App

Mit der Mac-App kannst du dir das Terminal sparen: Klicke auf **Auf diesem Mac installieren**. Die App installiert das Programm und verbindet sich von selbst damit.

Fehlt auf dem Mac git, bietet die App an, es zu installieren. Nimm das Angebot an: Erst mit git können mehrere Aufgaben [nebeneinander laufen](parallel.md), und nur damit lässt sich eine Aufgabe rückgängig machen.

## Einen Agenten anmelden

Agenten arbeiten mit deinem eigenen Account. Deshalb musst du jeden einmal anmelden.

| Agent | Wo du ihn anmeldest |
| --- | --- |
| Codex, OpenCode | Vom Telefon aus oder am Computer |
| Claude Code, Antigravity | Am Computer selbst, in seinem Terminal |

Wenn du einen Agenten schon im Terminal benutzt, ist er bereits angemeldet, und du musst nichts tun.

## Ein weiteres Gerät verbinden

Öffne **Einstellungen**, dann **Geräte**, dann **Gerät hinzufügen**. Dort erscheint ein neuer Code zum Scannen. Jedes verbundene Gerät sieht alle Chats.

Auch einen zweiten Computer fügst du in den Einstellungen hinzu, mit **Computer hinzufügen**. Um zwischen den Computern zu wechseln, tippe auf dem Hauptbildschirm auf den Namen des Computers.

## Den Computer wach halten

Agenten arbeiten nur, solange der Computer an ist. Während Aufgaben laufen, sorgt Lunokod dafür, dass er nicht einschläft. Soll er jederzeit erreichbar sein, schalte in den Einstellungen **Am Netzteil wach bleiben** ein. Ein zugeklappter Laptop schläft trotzdem.

## Aktualisieren und entfernen

Das Programm auf dem Computer aktualisiert sich selbst. Sind in dem Moment Agenten bei der Arbeit, machen sie danach dort weiter, wo sie aufgehört haben.

Zum Entfernen führe `~/.local/bin/hegemon uninstall` aus. Es fragt, ob auch die Chats gelöscht werden sollen. Deine Projekte bleiben, wo sie sind.
