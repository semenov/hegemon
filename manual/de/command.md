# Der Befehl lunokod

In der App kannst du alles erledigen. Diese Befehle sind für das Terminal des Computers, wenn es dort schneller geht, und für deine Skripte.

Meldet dein Terminal „command not found“, schreib `~/.local/bin/lunokod` statt `lunokod`.

Was ein Befehl tut, siehst du vorab mit `--help`: `lunokod backup --help` erklärt ihn nur und ändert nichts.

## Geräte

| Befehl | Was er macht |
| --- | --- |
| `lunokod pair` | Zeigt einen Code, um ein Gerät zu verbinden |
| `lunokod devices` | Listet die verbundenen Geräte auf |
| `lunokod devices revoke <name>` | Trennt eines davon |
| `lunokod login`, `lunokod logout` | Meldet diesen Computer mit einer E-Mail-Adresse an oder wieder ab |

## Projekte

| Befehl | Was er macht |
| --- | --- |
| `lunokod projects` | Listet sie auf |
| `lunokod add` | Macht den aktuellen Ordner zu einem Projekt, egal wo er liegt |

## Das Programm selbst

| Befehl | Was er macht |
| --- | --- |
| `lunokod status` | Sagt, ob es läuft und was es gerade tut |
| `lunokod restart` | Startet es neu. Unterbrochene Arbeit geht von selbst weiter |
| `lunokod update` | Installiert sofort eine neuere Version |
| `lunokod log` | Sagt, wo das Protokoll liegt |
| `lunokod backup` | Die täglichen Sicherungen von Chats und Aufgaben: jetzt eine anlegen oder etwas daraus zurückholen |
| `lunokod uninstall` | Entfernt das Programm. Deine Projekte bleiben |

## Aus deinen Skripten

Ein Skript kann dem Chat eines Projekts melden, dass etwas passiert ist, oder ihm eine Aufgabe geben:

```sh
echo "Die nächtliche Sicherung ist fehlgeschlagen" | lunokod send shop --from "Sicherung"
```

`shop` ist das Projekt, und `--from` ist der Name, den du im Chat siehst. Mit `--task "Sicherung reparieren"` wird aus dem Text eine Aufgabe. Alles Weitere zeigt `lunokod send --help`.

> **Auch Agenten benutzen ihn.** Sie rufen `lunokod` für Aufgaben, Secrets und Websites auf. So arbeiten sie mit der App zusammen, du selbst brauchst diese Befehle nicht.
