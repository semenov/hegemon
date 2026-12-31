# Projekte

Ein Projekt ist ein Ordner auf deinem Computer mit einem eigenen Chat. Der Hauptbildschirm zeigt alle Projekte und was in jedem gerade passiert.

![Der Hauptbildschirm: Limits, Aufgaben und Projekte](img/home.webp)

## Wo Projekte liegen

Alles im Ordner `~/Dev` auf deinem Computer ist ein Projekt. Leg einen Ordner hinein, und er ist in der App. Fang in der App ein Projekt an, und sein Ordner entsteht dort, mit fertig eingerichtetem git.

Der Ordner liegt woanders und soll dort bleiben? Führe darin auf dem Computer diesen Befehl aus:

```sh
~/.local/bin/hegemon add
```

## Dich in der Liste zurechtfinden

- Oben stehen Projekte, die du in den letzten zwei Wochen benutzt hast. Der Rest ist unter **Weitere Projekte**.
- Wische ein Projekt nach rechts und tippe auf **Anheften**: Dann bleibt es oben.
- Wische es nach links für **Archivieren** oder **Mehr**: umbenennen, Dateien ansehen, löschen.
- **Suchen** findet ein Projekt nach Name, Beschreibung oder letzter Nachricht. Um einen ganzen Chat zu durchsuchen, wähle **Suchen** im Menü dieses Chats.

Hast du nur ein Projekt, öffnet sich die App gleich in seinem Chat. Zur Liste kommst du mit einem Schritt zurück.

## Archivieren oder löschen

| | Der Chat | Der Ordner auf dem Computer |
| --- | --- | --- |
| **Archivieren** | Verschwindet aus der Liste, zurück kommt er mit **Aus dem Archiv holen** | Bleibt |
| **Löschen** | Landet in den Einstellungen unter **Gelöschte Chats** | Landet im Papierkorb |

Ein Ordner, den du mit `hegemon add` verbunden hast, wird nie weggeworfen: Das Projekt verschwindet aus der App, der Ordner bleibt, wo er war.
