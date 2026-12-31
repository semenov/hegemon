# Mehrere Aufgaben gleichzeitig

Normalerweise erledigt ein Projekt eine Aufgabe nach der anderen. Erlaubst du mehrere, arbeitet jede in einer Kopie des Projekts, und sie stören sich nicht gegenseitig.

## Einschalten

Öffne die Aufgaben des Projekts, tippe auf **Gleichzeitig** und wähle eine Zahl, höchstens 12. Oder sag es im Chat: „Mach drei Aufgaben gleichzeitig.“

Zwei oder drei sind ein guter Anfang. Mehr Aufgaben verbrauchen deine [Limits](limits.md) schneller und verlangen dem Computer mehr ab: Builds brauchen Arbeitsspeicher.

## Warum sie sich nicht in die Quere kommen

![Drei Aufgaben arbeiten in Kopien und werden nacheinander gemergt](img/copies.svg)

1. Jede Aufgabe, die Dateien ändert, bekommt eine eigene Kopie des Projekts und einen eigenen Git-Branch.
2. Dort arbeitet und committet sie. Dein Ordner bleibt unberührt.
3. Ist sie fertig, holt sie sich, was andere in der Zwischenzeit gemacht haben, und prüft sich noch einmal.
4. Dann wird ihre Arbeit in deinen Hauptbranch gemergt, immer eine Aufgabe nach der anderen. Bei denen, die noch anstehen, steht {violet|Wartet aufs Mergen}.

Hast du im Projektordner selbst etwas geändert und noch nicht committet, bleibt es dir erhalten. Aufgaben überschreiben es nicht.

> **Dafür braucht es git.** Der Projektordner selbst muss ein Git-Repository sein. Bei neuen Projekten aus Lunokod ist er das. Ohne git laufen die Aufgaben nacheinander, direkt im Ordner.

## Zwei Sonderfälle

- **Ändert keine Dateien**: Die Aufgabe sieht sich nur etwas an. Solche Aufgaben warten nicht auf die anderen.
- **Läuft allein**: Die Aufgabe käme allen in die Quere, etwa wenn vieles umbenannt wird. Sie startet, wenn die anderen fertig sind, und solange sie läuft, warten alle, die Dateien ändern.

Der Agent legt das selbst fest. Ändern kannst du es auf der Seite der Aufgabe unter **Ausführung**.

## Regeln für alle Aufgaben

Gibt es etwas, das immer nur eine Aufgabe benutzen darf, oder eine Prüfung, die jedes Mal laufen muss? Sag es im Projektchat. Er pflegt die **Projektregeln für Aufgaben**, und jede Aufgabe bekommt sie mit.
