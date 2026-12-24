import XCTest

/// After Stop the composer stays open, as high as its text, with or without the keyboard, until the message is sent
/// or the text is gone. TEST_RUNNER_TOWER_CHAT=<hegemon's chat of stage-tasks.py>, with hgm-uuzmj6 running
/// (docs/testing.md); TEST_RUNNER_TOWER_WAVS=<a folder with short.wav, long.wav (~15 s) and huge.wav (~25 s, past
/// ten lines), 16 kHz mono, 44-byte headers>. Nothing is sent, but by testSend. TOWER_SHOTS=<dir>.
final class DictationStop: XCTestCase {
    private let app = XCUIApplication()
    private let env = ProcessInfo.processInfo.environment
    private var suffix = ""
    private var field: XCUIElement { app.textFields["composer.field" + suffix].firstMatch }
    private var mic: XCUIElement { app.buttons["composer.mic" + suffix].firstMatch }
    private var send: XCUIElement { app.buttons["composer.send" + suffix].firstMatch }
    private var discard: XCUIElement { app.buttons["dictation.discard"] }
    private var keyboard: XCUIElement { app.keyboards.firstMatch }
    private var value: String {
        let v = field.value as? String ?? ""
        // An empty field's value is its placeholder.
        return ["Message ", "Queue ", "Tell ", "Write in ", "Something to ", "Your answer"].contains { v.hasPrefix($0) } ? "" : v
    }

    private func launch(_ wav: String, chat: Bool = true) {
        continueAfterFailure = true
        app.launchArguments = ["-demoDictateFile", (env["TOWER_WAVS"] ?? "") + "/\(wav).wav", "-composerDrafts", "{}"] // no text left from before
        if chat { app.launchArguments += ["-openChat", env["TOWER_CHAT"] ?? ""] }
        app.launch()
        if chat {
            XCTAssertTrue(field.waitForExistence(timeout: 15))
            sleep(2)
        }
    }

    /// The text goes, and the keyboard.
    private func empty() {
        field.coordinate(withNormalizedOffset: CGVector(dx: 0.97, dy: 0.95)).tap() // the cursor at the end
        XCTAssertTrue(keyboard.waitForExistence(timeout: 5))
        sleep(1)
        field.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: value.count))
        XCTAssertEqual(value, "", "not emptied")
        closeKeyboard()
    }

    private func closeKeyboard() {
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.8, dy: 0.18))
            .press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.8, dy: 0.4)))
        XCTAssertTrue(keyboard.waitForNonExistence(timeout: 5))
        sleep(1)
    }

    private func dictate(_ seconds: UInt32) {
        mic.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
        sleep(seconds)
        mic.tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 30))
        sleep(1)
    }

    /// The box is open: the buttons in a row under the text, which has the lines it needs.
    private func open(_ name: String, lines: ClosedRange<Int>, keyboard up: Bool) {
        Tasks.shot(app, "stop-" + name)
        let line: CGFloat = 23 // Exo 2 at 17 * 1.12
        let f = field.frame, m = mic.frame
        print("STOP \(name): field \(f), mic \(m), \(value.count) letters: \(value)")
        XCTAssertGreaterThanOrEqual(m.minY, f.maxY - 1, "\(name): the buttons are beside the text")
        let least = f.width > 500 ? min(lines.lowerBound, 2) : lines.lowerBound // the iPad's lines are longer
        XCTAssertGreaterThanOrEqual(f.height, CGFloat(least) * line - 4, "\(name): too low")
        XCTAssertLessThanOrEqual(f.height, CGFloat(lines.upperBound) * line + 24, "\(name): too high")
        XCTAssertEqual(keyboard.exists, up, "\(name): the keyboard")
    }

    private func closed(_ name: String) {
        Tasks.shot(app, "stop-" + name)
        XCTAssertLessThan(mic.frame.minY, field.frame.maxY, "\(name): still open")
    }

    func testShort() {
        launch("short")
        closed("rest")
        dictate(5)
        open("short", lines: 1...2, keyboard: false)
        empty()
        closed("emptied")
    }

    func testLong() {
        launch("long")
        dictate(17)
        open("long", lines: 7...10, keyboard: false)
        // A tap to correct something, and the keyboard put away: still all of it.
        field.tap()
        XCTAssertTrue(keyboard.waitForExistence(timeout: 5))
        sleep(1)
        open("long-tapped", lines: 7...10, keyboard: true)
        closeKeyboard()
        open("long-untapped", lines: 7...10, keyboard: false)
    }

    func testHuge() {
        launch("huge")
        dictate(27)
        open("huge", lines: 10...10, keyboard: false)
    }

    func testKeyboard() {
        launch("long")
        field.tap()
        XCTAssertTrue(keyboard.waitForExistence(timeout: 5))
        sleep(1)
        dictate(17)
        open("keyboard", lines: 7...10, keyboard: true)
        closeKeyboard()
        open("keyboard-closed", lines: 7...10, keyboard: false)
    }

    /// Added to what's typed, the keyboard put away before.
    func testAdded() {
        launch("short")
        field.tap()
        XCTAssertTrue(keyboard.waitForExistence(timeout: 5))
        field.typeText("Typed before the microphone, long enough for a line and then a second one, and some more of it for the third line here.")
        closeKeyboard()
        dictate(5)
        open("added", lines: 4...6, keyboard: false)
        XCTAssertTrue(value.hasPrefix("Typed before"))
        // The cross leaves the text and the box as they were.
        mic.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
        sleep(2)
        discard.tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 5))
        sleep(1)
        open("added-dropped", lines: 4...6, keyboard: false)
    }

    /// Stop, then Send: the box closes and the keyboard stays away.
    func testSend() {
        launch("short")
        dictate(5)
        open("before-send", lines: 1...2, keyboard: false)
        send.tap()
        sleep(2)
        XCTAssertEqual(value, "")
        XCTAssertFalse(keyboard.exists)
        closed("sent")
    }

    /// The same box in a task's session and on its page.
    func testTask() {
        launch("long", chat: false)
        let line = app.buttons["row.task"].firstMatch
        XCTAssertTrue(line.waitForExistence(timeout: 20))
        sleep(1)
        line.tap()
        for (s, name) in [(".session", "session"), (".task", "page")] {
            suffix = s
            if s == ".task" { app.buttons["session.title"].firstMatch.tap() }
            XCTAssertTrue(field.waitForExistence(timeout: 10))
            sleep(2)
            dictate(17)
            open(name, lines: 7...10, keyboard: false)
        }
    }
}
