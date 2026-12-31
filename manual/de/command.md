# Der Befehl hegemon

In der App kannst du alles erledigen. Diese Befehle sind für das Terminal des Computers, wenn es dort schneller geht, und für deine Skripte.

Meldet dein Terminal „command not found“, schreib `~/.local/bin/hegemon` statt `hegemon`.

Was ein Befehl tut, siehst du vorab mit `--help`: `hegemon backup --help` erklärt ihn nur und ändert nichts.

## Geräte

| Befehl | Was er macht |
| --- | --- |
| `hegemon pair` | Zeigt einen Code, um ein Gerät zu verbinden |
| `hegemon devices` | Listet die verbundenen Geräte auf |
| `hegemon devices revoke <name>` | Trennt eines davon |
| `hegemon login`, `hegemon logout` | Meldet diesen Computer mit einer E-Mail-Adresse an oder wieder ab |

## Projekte

| Befehl | Was er macht |
| --- | --- |
| `hegemon projects` | Listet sie auf |
| `hegemon add` | Macht den aktuellen Ordner zu einem Projekt, egal wo er liegt |

## Das Programm selbst

| Befehl | Was er macht |
| --- | --- |
| `hegemon status` | Sagt, ob es läuft und was es gerade tut |
| `hegemon restart` | Startet es neu. Unterbrochene Arbeit geht von selbst weiter |
| `hegemon update` | Installiert sofort eine neuere Version |
| `hegemon log` | Sagt, wo das Protokoll liegt |
| `hegemon backup` | Die täglichen Sicherungen von Chats und Aufgaben: jetzt eine anlegen oder etwas daraus zurückholen |
| `hegemon uninstall` | Entfernt das Programm. Deine Projekte bleiben |

## Aus deinen Skripten

Ein Skript kann dem Chat eines Projekts melden, dass etwas passiert ist, oder ihm eine Aufgabe geben:

```sh
echo "Die nächtliche Sicherung ist fehlgeschlagen" | hegemon send shop --from "Sicherung"
```

`shop` ist das Projekt, und `--from` ist der Name, den du im Chat siehst. Mit `--task "Sicherung reparieren"` wird aus dem Text eine Aufgabe. Alles Weitere zeigt `hegemon send --help`.

> **Auch Agenten benutzen ihn.** Sie rufen `hegemon` für Aufgaben, Secrets und Websites auf. So arbeiten sie mit der App zusammen, du selbst brauchst diese Befehle nicht.
