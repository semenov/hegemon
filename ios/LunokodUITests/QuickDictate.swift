import XCTest

/// Dictation begun outside the app (docs/dictation.md, From outside the app). tools/break-connection.sh beside it with tools/stage-chat.py run before
/// and claude-mock.py as `claude` first in PATH; LUNOKOD_SHOTS=<dir>/shots, LUNOKOD_WAV=<16 kHz mono wav, a few seconds>.
final class QuickDictate: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private let app = XCUIApplication()

    private func shot(_ n: String) {
        try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: env["LUNOKOD_SHOTS"]! + "/quick-" + n + ".png"))
    }
    private func ask(_ what: String) {
        let f = env["LUNOKOD_SHOTS"]! + "/ask-" + what
        FileManager.default.createFile(atPath: f, contents: nil)
        for _ in 0..<60 where FileManager.default.fileExists(atPath: f) { usleep(300_000) }
        sleep(2)
    }
    private var row: XCUIElement { app.buttons["share.place.project|showcase"] }
    private var said: XCUIElement { app.descendants(matching: .any)["dictation.text"].firstMatch }

    private func launch(_ more: [String] = []) {
        app.launchArguments = ["-quietPush", "YES", "-directAsked", "YES", "-demoDictateFile", env["LUNOKOD_WAV"]!] + more
        app.launch()
    }

    private func speak() {
        XCTAssertTrue(app.buttons["dictation.discard"].waitForExistence(timeout: 20), app.debugDescription)
        XCTAssertTrue(said.waitForExistence(timeout: 5))
        for _ in 0..<40 where said.label.count < 8 { usleep(250_000) }
        XCTAssertGreaterThan(said.label.count, 7, "nothing heard")
    }

    /// Started by it: the microphone is on at once, the place is tapped meanwhile, Send leads to the chat. Without the computer it's said that it goes later.
    /// Left for another app, the dictation ends and its text stays.
    func testSend() {
        continueAfterFailure = false
        launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"] // the pairing's; under it the app doesn't connect
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        XCTAssertTrue(app.staticTexts["showcase"].firstMatch.waitForExistence(timeout: 30))
        sleep(3)
        launch(["-demoQuick", "YES", "-demoConsent", "YES"])
        speak()
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        row.tap()
        XCTAssertTrue(row.isSelected)
        XCTAssertTrue(app.buttons["dictation.discard"].exists, "choosing the place ended the dictation")
        shot("page")
        app.buttons["composer.send.quick"].tap()
        XCTAssertTrue(app.buttons["consent.agree"].waitForExistence(timeout: 20), "it doesn't ask for consent")
        sleep(1)
        shot("consent")
        app.buttons["consent.agree"].tap()
        // "Sent" is there for less than a second: not waited for.
        XCTAssertTrue(app.textFields["composer.field"].firstMatch.waitForExistence(timeout: 20), "the chat isn't there")
        XCTAssertFalse(app.buttons["quick.cancel"].exists)
        sleep(1)
        shot("chat")

        ask("server-off")
        launch(["-demoQuick", "YES"])
        speak()
        XCTAssertTrue(row.isSelected, "the last place stays chosen")
        XCUIDevice.shared.press(.home)
        sleep(3)
        app.activate()
        let field = app.textFields["composer.field.quick"]
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        XCTAssertGreaterThan((field.value as? String ?? "").count, 7)
        shot("back")
        app.buttons["composer.send.quick"].tap()
        XCTAssertTrue(app.staticTexts["Will be sent later"].waitForExistence(timeout: 20))
        XCTAssertTrue(app.staticTexts["quick.end"].waitForNonExistence(timeout: 10))
        shot("later")
        ask("server-on")
    }

    /// The name under a control isn't a button; the picture over it is.
    private func press(_ e: XCUIElement) {
        let low = e.frame.height < 30
        e.coordinate(withNormalizedOffset: .init(dx: 0.5, dy: 0.5)).withOffset(.init(dx: 0, dy: low ? -40 : 0)).tap()
    }

    /// The control: added to the Control Center from its gallery, and pressed there.
    func testControl() {
        launch()
        sleep(4)
        XCUIDevice.shared.press(.home)
        let b = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        sleep(1)
        b.coordinate(withNormalizedOffset: .init(dx: 0.93, dy: 0.005)).press(forDuration: 0.05, thenDragTo: b.coordinate(withNormalizedOffset: .init(dx: 0.9, dy: 0.6)))
        sleep(2)
        shot("center")
        let mine = b.descendants(matching: .any).matching(NSPredicate(format: "label == 'Dictate' OR label CONTAINS 'Dictate,'")).firstMatch
        if !mine.exists {
            b.coordinate(withNormalizedOffset: .init(dx: 0.5, dy: 0.93)).press(forDuration: 2)
            sleep(1)
            let add = b.buttons.matching(NSPredicate(format: "label CONTAINS[c] 'Add a Control' OR label CONTAINS[c] 'Add Control'")).firstMatch
            XCTAssertTrue(add.waitForExistence(timeout: 5), b.debugDescription)
            add.tap(); sleep(2)
            let search = b.searchFields.firstMatch
            XCTAssertTrue(search.waitForExistence(timeout: 5), b.debugDescription)
            search.tap(); sleep(1)
            if b.buttons["Continue"].exists { b.buttons["Continue"].tap(); sleep(1) } // the keyboard's own hint, the first time
            search.typeText("Lunokod"); sleep(2)
            shot("gallery")
            XCTAssertTrue(mine.waitForExistence(timeout: 5), b.debugDescription)
            press(mine); sleep(2)
            shot("added")
            b.coordinate(withNormalizedOffset: .init(dx: 0.5, dy: 0.95)).tap(); sleep(1)
        }
        shot("control")
        if mine.exists { press(mine) }
        XCTAssertTrue(app.buttons["dictation.discard"].waitForExistence(timeout: 20), b.debugDescription)
        shot("from-control")
    }
}
