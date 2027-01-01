# Lunokod im Browser

Öffne deine Chats und Aufgaben auf jedem Computer oder Telefon, ohne etwas zu installieren: unter [web.lunokod.app](https://web.lunokod.app).

## Einen Browser verbinden

1. Öffne [web.lunokod.app](https://web.lunokod.app).
2. Führe auf dem Computer, auf dem deine Projekte liegen, im Terminal `~/.local/bin/lunokod pair` aus. Dort gibt es noch kein Lunokod? Dann nimm diesen Befehl: Er [installiert Lunokod](install.md) und zeigt auch gleich die Ziffern.

   ```sh
   curl -fsSL https://lunokod.semenov.ai/install | sh
   ```

3. Gib die neun Ziffern ein, die dort erscheinen. Sie gelten einmal und zehn Minuten lang.

Der Computer muss eingeschaltet sein, genau wie für die App auf dem Telefon.

Safari vergisst eine Seite, die eine Woche lang nicht geöffnet wurde. Füge sie deshalb zuerst zum Home-Bildschirm hinzu (am Mac zum Dock) und verbinde sie dort.

## Ein Projekt anfangen

Schreib, was du bauen, herausfinden oder ausprobieren möchtest. Hast du noch keine Projekte, ist das Feld dafür gleich da, später klickst du auf **Neues Projekt**. Ordner und Namen bekommt das Projekt aus deiner ersten Nachricht.

Kann auf dem Computer noch kein Agent arbeiten, führt dich die Seite zu **Agenten und Nutzung**. Dort stehen die Befehle, um einen zu installieren und anzumelden. Führe sie auf dem Computer aus: Die Seite merkt von selbst, wenn alles bereit ist.

## Was dort geht

Chats, Fragen, Aufgaben, Dateien und was eine Aufgabe daran geändert hat, Anhänge, Nutzung und die wichtigsten Einstellungen. Auf dem Handy sieht die Seite aus wie die App: Wische über eine Zeile der Liste oder halte sie gedrückt, um sie anzuheften oder zu archivieren. Du kannst die Liste und jeden Chat durchsuchen, Text markieren, um darauf zu antworten, eine Antwort in einem eigenen Thema separat besprechen und eine Nachricht zurücknehmen, die noch in der Warteschlange steht. Markiere Zeilen einer Datei oder der Änderungen einer Aufgabe, um etwas dazu zu schreiben. Die Änderungen einer fertigen Aufgabe kannst du auf ihrer Seite rückgängig machen und auch wieder zurückholen. `⌘/` (`Ctrl+/` unter Windows und Linux) zeigt die Tastenkürzel. Tippe auf dem Smartphone auf den Namen eines Chats: Du siehst, wie viel vom Kontext belegt ist, und kannst das Gespräch durchsuchen oder komprimieren. Gib `/` ein, um einen Befehl zu wählen.

Die Liste aller Aufgaben hat eine Suche, eine Taste für eine neue Aufgabe und am Ende den Verlauf des Erledigten mit Statistik. Halte eine Aufgabe gedrückt oder klicke mit der rechten Maustaste darauf, um sie zu starten, abzubrechen oder zu löschen.

Halte ein Projekt gedrückt oder klicke mit der rechten Maustaste darauf, um es umzubenennen, sein Gespräch neu anzufangen oder zu sehen, wo sein Ordner liegt. Dasselbe findest du im Bereich eines Chats, der sich über seinen Namen öffnet. In den Aufgaben eines Projekts änderst du die Reihenfolge, indem du eine noch nicht begonnene am Griff rechts ziehst. Auch Zeitpläne kannst du dort pausieren, ändern, sofort starten und löschen.

## Im Browser diktieren

Klicke auf das Mikrofon am Textfeld. Dein Computer macht aus der Sprache Text: Der Ton geht verschlüsselt dorthin und wird nicht aufbewahrt. Beim ersten Mal fragt die Seite, ob das in Ordnung ist, und der Browser bittet um das Mikrofon.

Safari auf dem iPhone fragt nach zehn Minuten ohne Diktat und nach jedem Laden der Seite erneut nach dem Mikrofon. Damit es sich die Antwort merkt, tippe auf die Taste links neben der Adresse, dann auf „Website-Einstellungen …“, „Mikrofon“, „Erlauben“. Eine Seite auf dem Home-Bildschirm hat diese Einstellung nicht: Dort fragt Safari weiterhin.

Hat der Computer noch kein Sprachmodell, bietet die Seite an, eines dorthin zu laden. Ein anderes wählst du unter **Einstellungen**, **Diktat**. Entfernen lässt sich ein Modell in der App.

Bricht die Verbindung ab, sprich einfach weiter: Die Seite behält den Ton und schickt ihn, sobald der Computer wieder da ist. Ohne Verbindung lässt sich kein Diktat beginnen.

## Mitteilungen im Browser

Öffne in einem Browser am Computer **Einstellungen**, dann **Mitteilungen**, und schalte **In diesem Browser** ein. Der Browser fragt dann, ob er sie anzeigen darf. Du erfährst von Fragen, Antworten und fertigen Aufgaben, solange die Seite offen ist, auch in einem Tab im Hintergrund. Ein Klick führt an die richtige Stelle. Siehst du dir den Chat gerade an, erscheint nichts.

Kommt keine Mitteilung, erlaube sie dem Browser in den Systemeinstellungen des Computers. Browser auf Telefonen haben keine: Nimm dort die App.

Die Zahl im Titel des Tabs sagt, wie vieles auf dich wartet.

## Was nur die App kann

- Chats und Projekte löschen und wieder zurückholen;
- weitere Geräte hinzufügen, umbenennen und entfernen;
- Sprachmodelle vom Computer entfernen;
- Secrets und Dateien, in denen Schlüssel oder Passwörter stehen könnten;
- die E-Mail-Adresse und das Installieren von Agenten;
- ein Problem nur uns melden: Im Browser öffnet sich GitHub, wo es alle sehen.

## Den Browser trennen

Im Browser: **Einstellungen**, dann **Diesen Browser trennen**. Mach das, wenn der Computer nicht dir gehört. Es geht auch in der App: **Einstellungen**, **Geräte**.

Ein Browser, den du 90 Tage lang nicht benutzt hast, wird von selbst getrennt.

## Ist das so sicher wie die App?

Fast. Die Chats sind zwischen dem Browser und deinem Computer verschlüsselt, und unser Relay kann sie nicht lesen. Aber die Seite selbst kommt bei jedem Öffnen von unserem Server. Wer in den Server einbricht und die Seite austauscht, könnte die Chats aller sehen, die sie dann öffnen, und mithören, solange sie offen ist, falls sie ihr das Mikrofon erlaubt haben. Bei den Apps gibt es dieses Risiko nicht. Nimm deshalb für das Wichtigste die App.
