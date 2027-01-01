# Lunokod: Datenschutzerklärung

*Stand: 1. Januar 2027. So schreibst du uns: „Problem melden“ in der App oder, für alle sichtbar, [auf GitHub](https://github.com/semenov/lunokod/issues).*

Lunokod ist eine App für iPhone, iPad,<!--android Android,android--> Mac und Linux, die mit Coding-Agenten wie Claude Code oder Codex spricht, die **auf deinem eigenen Computer** laufen. Kurz gesagt:

- Deine Chats, Aufgaben und Dateien bleiben auf deinem Computer und deinen Geräten. Wir können sie nicht lesen.
- Zwischen deinen Geräten und deinem Computer werden sie Ende-zu-Ende-verschlüsselt übertragen, direkt oder über unseren Server.
- Was du einem Agenten schreibst, geht von deinem Computer an das Unternehmen, das diesen Agenten herstellt, unter deinem Konto dort.
- Es gibt keine Werbung, keine Analysedienste und kein Tracking, und wir verkaufen nichts über dich.

## Was auf deinen Geräten liegt

- Die Schlüssel, die dieses Gerät mit deinem Computer verbinden, im Schlüsselbund des Systems; auf dem Mac und unter Linux in Dateien, die nur dein Benutzer lesen kann.<!--android Unter Android sind sie mit einem Schlüssel verschlüsselt, den das System aufbewahrt.android-->
- Nachrichten und Antworten aus Mitteilungen, die noch nicht gesendet sind, darunter was du aus anderen Apps mit Lunokod geteilt hast, was du getippt und nicht gesendet hast, und kleine Merkzeichen, etwa welche Ordner aufgeklappt sind. Damit das Teilen funktioniert, auch die Namen deiner Computer, Projekte und Themen. Die Chats selbst werden von deinem Computer geladen.
- Wenn du das Diktat nutzt, das Sprachmodell (etwa 480 MB oder weniger, einmalig von unserem Server geladen).

Wenn du die App löschst, wird all das gelöscht, außer den Schlüsseln, die iOS im Schlüsselbund behalten kann. Um sie unbrauchbar zu machen, entferne zuerst das Gerät: Einstellungen, „Diesen Mac entfernen“, oder auf einem anderen Gerät Einstellungen, „Geräte“.

## Was auf deinem Computer liegt

Das Programm von Lunokod dort bewahrt die Chats, die Aufgaben, die von dir angehängten Dateien, die Secrets, die du ihm gegeben hast, und die Liste der verbundenen Geräte auf. All das liegt in den eigenen Ordnern deines Benutzers. Entfernt wird es mit `~/.local/bin/lunokod uninstall`; dabei wirst du gefragt, was mit den Chats geschehen soll.

## Was unser Server sieht

Unser Server (das Relay, lunokod.semenov.ai) verbindet deine Geräte mit deinem Computer, wenn sie nicht im selben Netzwerk sind, und leitet Mitteilungen weiter. Er hat keine Schlüssel zu dem, was über ihn läuft. Er sieht aber, weil es nicht anders geht:

- die **Netzwerkadressen (IP-Adressen)** deines Computers und deiner Geräte;
- die **ID** des Computers, eine zufällig aussehende Zahl, die aus seinem Schlüssel gebildet wird, und die öffentlichen Schlüssel der Geräte, die sich mit ihm verbinden;
- **wann** sie sich verbinden und **wie viel** übertragen wird.

Davon:

- **Nur im Arbeitsspeicher**: Netzwerkadressen und Kennzeichen der Geräteschlüssel, um Missbrauch abzuwehren. Sie werden innerhalb von etwa zwei Tagen, nachdem der Computer zuletzt verbunden war, vergessen und bei jedem Neustart des Servers. Adressen werden weder ins Protokoll noch auf die Festplatte geschrieben.
- **Im Protokoll des Servers**: die ersten acht Zeichen der ID des Computers, wann er sich verbunden und getrennt hat, Zeit und Größe der weitergeleiteten Dateien, Mitteilungen und Problemberichte, und dass eine Anmeldung angefordert wurde. Keine Adressen, E-Mail-Adressen, Namen oder Inhalte. Das Protokoll hat eine feste Größe (30 MB), und die ältesten Zeilen werden überschrieben.
- **Dateien**, die du anhängst oder öffnest, liegen verschlüsselt auf dem Server, mit einem Schlüssel, den der Server nicht hat, bis sie abgeholt werden, höchstens eine Stunde.

Im selben Netzwerk können deine Geräte direkt mit dem Computer sprechen, und dann berühren die Chats unseren Server überhaupt nicht.

## Im Browser

Lunokod läuft auch im Browser auf jedem Gerät, unter [web.lunokod.app](https://web.lunokod.app). Der Browser wird mit deinem Computer verbunden wie jedes andere Gerät: Die Chats laufen verschlüsselt über unseren Server, wir können sie nicht lesen. Der Browser speichert seinen Schlüssel so, dass die Seite ihn nicht herausgeben kann, außerdem Getipptes, das noch nicht gesendet ist, und kleine Merkposten wie die Sprache. Safari kann einen Schlüssel so nicht speichern, deshalb liegt er dort verschlüsselt, und wer die Seite austauscht, könnte den Schlüssel selbst mitnehmen. „Diesen Browser trennen“ löscht den Schlüssel.

**Die Seite selbst kommt von unserem Server**, jedes Mal, wenn du sie öffnest. Wer in den Server eindringen und die Seite austauschen könnte, sähe die Chats aller, die sie dann öffnen, und könnte in ihrem Namen an Agenten schreiben. Haben sie ihr das Mikrofon erlaubt, könnte er auch mithören, solange sie offen ist. Bei den Apps gibt es dieses Risiko nicht.

## Deine E-Mail-Adresse, wenn du sie angibst

Eine E-Mail-Adresse ist freiwillig, alles funktioniert auch ohne. Wenn du eine eingibst (Einstellungen, „E-Mail“, oder `~/.local/bin/lunokod login`), speichert unser Server: die E-Mail-Adresse, die Namen und Arten deiner Computer und ihrer Geräte („Annas iPhone“, iPhone) und wann jedes hinzugefügt und zuletzt gesehen wurde. Sie dient dazu, deine Computer anzumelden, und zu nichts anderem: keine Newsletter.

„Abmelden“ nimmt diesen Computer und seine Geräte aus diesem Eintrag; die E-Mail-Adresse wird zusammen mit ihrem letzten Computer gelöscht. „E-Mail vom Server löschen“, an derselben Stelle, löscht den ganzen Eintrag auf einmal: die E-Mail-Adresse, alle ihre Computer und deren Geräte. Du kannst uns auch schreiben, dann löschen wir ihn.

## Wenn du ein Problem meldest

„Problem melden“ sendet uns, was du geschrieben hast, deine E-Mail-Adresse, falls du eine für die Antwort angegeben hast, die Versionen, die Art des Geräts und die technischen Protokolle der App und des Programms auf deinem Computer, bereinigt um Namen und Inhalte. All das wird dir Wort für Wort gezeigt, bevor du es sendest. Ohne deinen Tipp wird nichts gesendet. Anders als deine Chats kann unser Server das lesen: Er bewahrt es auf, bis die Mail damit an uns gegangen ist, höchstens einen Monat. Die Mail behalten wir so lange, wie wir sie brauchen, um das Problem zu finden und zu beheben.

## Backups

**Backups** des Servers werden jede Nacht erstellt, verschlüsselt, und bis zu sechs Monate aufbewahrt. Was du gelöscht hast, und Dateien, die in diesem Moment gerade unterwegs waren (weiterhin mit deinem Schlüssel verschlüsselt), verschwinden daraus, wenn die Backups ablaufen.

## Wer sonst etwas bekommt

- **Die Unternehmen hinter den Agenten.** Deine Nachrichten, Anhänge und die Projektdateien, die ein Agent liest, sendet der Agent auf deinem Computer an seinen Hersteller oder an den Dienst, dessen Modell du gewählt hast: Anthropic (Claude), OpenAI (Codex), Google (Antigravity), OpenCode und den Anbieter des Modells. Wenn Claude vorhanden ist, bekommt es auch die Readme und die Dateiliste deiner Projekte, um ihre Kurzbeschreibungen zu schreiben. Das geschieht unter deinem eigenen Konto und nach den Nutzungsbedingungen und Datenschutzerklärungen dieser Unternehmen. Wir stehen nicht zwischen dir und ihnen. Vor der ersten Nachricht an jeden Agenten sagt die App, wer die Daten bekommt, und bittet um deine Einwilligung. Widerrufen kannst du sie in den Einstellungen unter „Daten für Agenten“. Für Kleinigkeiten (einen riskanten Schritt prüfen, einen Chat benennen) fragt Lunokod vielleicht auch einen anderen Agenten, bei dem du auf dem Computer angemeldet bist: Er bekommt nur, was dafür nötig ist.
- **Apple**, um Mitteilungen zuzustellen: die Adresse des Geräts für Mitteilungen und einen Text, der mit einem Schlüssel verschlüsselt ist, den nur dein Gerät und dein Computer haben. Apple sieht, dass es eine neue Nachricht gibt, nicht, was darin steht. Die laufende Arbeit auf dem Sperrbildschirm und im Widget geht denselben Weg: Apple und unser Server sehen, dass an etwas gearbeitet wird und wann, nicht woran.
- **Google**, um Mitteilungen an ein Telefon mit Android zuzustellen, sobald du sie dort erlaubt hast: dasselbe, die Adresse der App für Mitteilungen und den verschlüsselten Text. Google sieht, dass es eine neue Nachricht gibt und wann, nicht, was darin steht. Google Analytics haben wir weggelassen.
- **Resend** (resend.com), das unsere Mails verschickt: deine E-Mail-Adresse und die Anmeldemail mit dem Namen deines Computers und einem Link, der 15 Minuten gilt; und die Probleme, die du meldest, auf dem Weg zu uns.
- **GitHub**, wo unsere Programme liegen: Das Programm auf deinem Computer sucht dort alle paar Stunden nach einer neuen Version, und die Apps für<!--android Android,android--> Mac und Linux werden von dort geladen. GitHub sieht die Netzwerkadresse, wie bei jedem Download.
- **GitHub oder andere Websites**, sonst nur wenn du einen Link öffnest oder tippst, um ein Bild anzuzeigen, das dort liegt: Diese Website sieht deine Adresse, wie in einem Browser.

## Wofür die App um Erlaubnis bittet

- **Mikrofon**: zum Diktieren. Sprache wird auf dem Gerät selbst in Text umgewandelt, oder auf deinem eigenen Computer, wenn du das in den Einstellungen wählst, und immer, wenn du im Browser diktierst; dann geht sie verschlüsselt dorthin. Aufnahmen werden nirgends aufbewahrt und kommen nie zu uns. Antworten werden von den Stimmen des Systems vorgelesen, auf dem Gerät.
- **Kamera**: um den Verbindungscode zu scannen und Bilder aufzunehmen, die du anhängst. **Fotos**: um Bilder anzuhängen und zu sichern.
- **Lokales Netzwerk**: um deinen Computer direkt zu erreichen.
- **Mitteilungen**: um dir zu sagen, dass ein Agent fertig ist oder auf dich wartet.
<!--android- **Apps installieren** (Android): um diese Version durch eine neue zu ersetzen, da sie nicht aus einem Store kommt.android-->

Alles davon kannst du ablehnen, der Rest funktioniert weiter.

## Das Beispiel

„Beispiel ohne Computer ansehen“ auf dem ersten Bildschirm zeigt erfundene Projekte. Es läuft innerhalb der App: Was du dort tippst, wird an niemanden gesendet und verschwindet, wenn du es schließt.

## Deine Rechte

Du kannst fragen, was wir über dich gespeichert haben, es berichtigen oder löschen lassen oder der Verwendung widersprechen; das Recht deines Landes gibt dir vielleicht noch mehr, einschließlich einer Beschwerde bei deiner Datenschutzaufsichtsbehörde. Ohne E-Mail-Adresse können wir nicht erkennen, welcher Computer deiner ist, nenne uns also seine ID. Wir bewahren Daten nur für das auf, was hier beschrieben ist: um den Dienst zu erbringen, um den du gebeten hast, und um ihn vor Missbrauch zu schützen.

Lunokod ist nicht für Kinder unter 13 Jahren gedacht, und wir speichern nicht wissentlich ihre Daten.

Wenn sich diese Erklärung ändert, erscheint der neue Text hier mit seinem Datum, und wichtige Änderungen werden in der App mitgeteilt.
