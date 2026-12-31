# Wenn etwas nicht klappt

Hinter den meisten Problemen steckt eine dieser Ursachen. Sieh zuerst hier nach.

## Keine Verbindung zum Computer

Die App sagt es über der Projektliste und unter dem Namen des Chats. Sind die Aufgaben noch nicht geladen, steht es auch dort. Sie versucht es von selbst weiter. Wenn es dabei bleibt:

1. Ist er eingeschaltet und wach? Ein zugeklappter Laptop schläft.
2. Hat er Internet? Öffne darauf irgendeine Website.
3. Läuft das Programm? Auf dem Computer:

   ```sh
   ~/.local/bin/hegemon status
   ```

   Wenn nicht, startet `~/.local/bin/hegemon restart` es.

Nachrichten, die du in der Zwischenzeit schreibst, gehen nicht verloren: Sie werden gesendet, sobald die Verbindung wieder da ist.

## Der Code funktioniert nicht

Er gilt zehn Minuten lang und für ein Gerät. Einen neuen bekommst du mit `~/.local/bin/hegemon pair`.

## „command not found“

Dein Terminal sucht nicht in `~/.local/bin`. Schreib den ganzen Pfad, `~/.local/bin/hegemon`, wie auf diesen Seiten.

## Der Agent ist nicht bereit

Öffne **Agenten und Nutzung**. Dort steht, was fehlt: Der Agent ist nicht installiert, nicht angemeldet oder sein Abo ist abgelaufen. Tippe nach dem Anmelden auf **Noch einmal prüfen**.

## Aufgaben starten nicht

Öffne die Aufgaben des Projekts und lies die Zeile unter **Autostart**. Dort steht der Grund:

- Er ist aus: Schalte ihn ein.
- [Ein Limit](limits.md#wenn-das-limit-fast-aufgebraucht-ist) ist aufgebraucht: Nach dem Reset geht es weiter.
- Zwei Aufgaben sind hintereinander gescheitert: Sieh sie dir an und schalte ihn dann wieder ein.
- Eine andere Aufgabe [läuft gerade allein](parallel.md#zwei-sonderfälle).

## Mehrere Aufgaben gleichzeitig werden nicht angeboten

Der Projektordner selbst muss ein Git-Repository sein. Bitte den Projektchat, git einzurichten.

## Der Mac fragt nach dem Zugriff auf einen Ordner

macOS schützt Schreibtisch, Dokumente, Downloads und einige andere Ordner. Braucht ein Agent dort etwas, erscheint eine Frage auf dem Bildschirm des Computers selbst, und die Arbeit wartet, bis jemand sie beantwortet. Bei Projekten in `~/Dev` passiert das nicht.

## Etwas von diesen Seiten fehlt bei dir

Vielleicht ist die App oder das Programm auf dem Computer älter als diese Doku. Aktualisiere die App und führe auf dem Computer `~/.local/bin/hegemon update` aus.

## Schreib uns

**Problem melden** in den Einstellungen schickt uns deinen Text zusammen mit einem technischen Protokoll. Darin stehen keine Namen, keine Pfade und nichts, was du geschrieben hast, und du siehst alles, bevor es rausgeht.
