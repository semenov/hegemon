# Was jeder Status bedeutet

An der Farbe einer Karte siehst du, ob du etwas tun musst. Das ist nur bei Pink der Fall.

![Die Status einer Aufgabe und wie sie ineinander übergehen](img/states.svg)

| Status | Was er bedeutet | Was du tust |
| --- | --- | --- |
| {pink|Braucht dich} | Der Agent hat eine Frage, oder die Arbeit ist gescheitert | Antworte oder tippe auf **Weiter** |
| {mint|In Arbeit} | Ein Agent arbeitet gerade daran | Nichts |
| {violet|Wartet} | Sie ist angefangen und wartet auf etwas | Nichts, es geht von selbst weiter |
| {blue|Nicht begonnen} | Sie steht in der Warteschlange | Nichts, oder starte sie selbst |
| {mint|Fertig} | Erledigt, mit Bericht | Lies ihn, wann du möchtest |

## {pink|Braucht dich}

Meistens geht es um eine Frage oder eine Erlaubnis. Auf der Seite steht, was passiert ist, was gebraucht wird und wofür sich der Agent entscheiden würde. Oft reicht ein Tipp: mehr dazu unter [Eingang](inbox.md).

Manchmal hat es nicht geklappt. Dann steht auf der Seite **Was schiefging**, und der Knopf **Weiter** setzt die Arbeit an derselben Stelle fort. Bei kurzen Störungen, etwa einer unterbrochenen Verbindung, läuft erst von selbst ein neuer Versuch, bevor du davon erfährst.

## {mint|In Arbeit}

Daneben kann noch etwas stehen:

- **Pausiert bis** und eine Uhrzeit: Das [Limit](limits.md#wenn-das-limit-fast-aufgebraucht-ist) des Agenten ist fast aufgebraucht. Nach dem Reset geht die Aufgabe von selbst weiter. Du hast es eilig? **Jetzt weitermachen**.
- **Geht später weiter**: Das Limit ist ganz aufgebraucht. Nach dem Reset geht die Aufgabe von selbst weiter.
- Eine Zeile mit dem aktuellen Schritt, damit du siehst, dass sich etwas tut.

## {violet|Wartet}

Die Aufgabe hat begonnen und geht ohne dich weiter. Auf der Karte steht, worauf sie wartet:

| Auf der Karte | Warum |
| --- | --- |
| **Langer Prozess läuft** | Ein Build, ein Testlauf oder eine Messung läuft für sich weiter |
| **Wartet aufs Mergen** | Die Arbeit ist fertig, gerade bringt eine andere Aufgabe ihre Änderungen ein |
| **Wartet auf andere** | Sie hat eine andere Aufgabe oder ein anderes Projekt um etwas gebeten |
| **Wartet auf Platz auf dem Computer** | Arbeitsspeicher oder Festplatte sind knapp, sie startet, sobald genug frei ist |
| **Gestoppt** | Du hast sie angehalten oder der Projektchat, sie kann weitergehen |

## {blue|Nicht begonnen}

Sie steht in der Warteschlange. Der graue Text neben dem Status sagt, worauf sie wartet: bis sie an der Reihe ist, auf eine Aufgabe, an die sie anknüpft, oder darauf, dass du auf **Starten** tippst. Mehr dazu unter [Die Warteschlange](queue.md).

## {mint|Fertig} und abgebrochen

Eine fertige Aufgabe bleibt für immer im **Verlauf**. Eine abgebrochene auch, und mit **Wieder in Arbeit geben** kommt sie zurück in die Warteschlange.
