import XCTest

/// Lunokod in "Share" of Safari and Photos (docs/share.md). tools/break-connection.sh beside it, with claude-mock.py as `claude` first in PATH;
/// LUNOKOD_SHOTS=<dir>/shots, LUNOKOD_PAGE=<a page to share>, for the picture one in the simulator's Photos.
final class ShareSheet: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private let app = XCUIApplication()

    private func ask(_ what: String) {
        let f = env["LUNOKOD_SHOTS"]! + "/ask-" + what
        FileManager.default.createFile(atPath: f, contents: nil)
        for _ in 0..<60 where FileManager.default.fileExists(atPath: f) { usleep(300_000) }
        sleep(3)
    }
    private func shot(_ n: String) {
        try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: env["LUNOKOD_SHOTS"]! + "/share-" + n + ".png"))
    }

    private func learn() {
        app.launchArguments = ["-quietPush", "YES", "-directAsked", "YES"]
        app.launch()
        XCTAssertTrue(app.staticTexts["showcase"].firstMatch.waitForExistence(timeout: 30))
        sleep(3)
        XCUIDevice.shared.press(.home)
        sleep(2)
    }

    private func pick(_ from: XCUIApplication) {
        let h = from.descendants(matching: .any).matching(NSPredicate(format: "label == 'Lunokod'")).firstMatch
        XCTAssertTrue(h.waitForExistence(timeout: 20), from.debugDescription)
        h.tap()
        XCTAssertTrue(from.textFields["share.words"].waitForExistence(timeout: 20) || from.textViews["share.words"].exists, from.debugDescription)
    }

    private func safari() -> XCUIApplication {
        let s = XCUIApplication(bundleIdentifier: "com.apple.mobilesafari")
        s.launch()
        s.open(URL(string: env["LUNOKOD_PAGE"]!)!)
        sleep(4)
        if !s.buttons["ShareButton"].exists {
            let more = s.buttons["MoreMenuButton"].firstMatch
            if more.waitForExistence(timeout: 5) { more.tap() }
        }
        let share = s.buttons.matching(NSPredicate(format: "identifier == 'ShareButton' OR label BEGINSWITH 'Share'")).firstMatch
        XCTAssertTrue(share.waitForExistence(timeout: 10), s.debugDescription)
        share.tap()
        pick(s)
        return s
    }

    private func words(_ a: XCUIApplication) -> XCUIElement { a.textFields["share.words"].exists ? a.textFields["share.words"] : a.textViews["share.words"] }

    /// A link with a word to it, at once; then another without the computer, which goes by itself once that's back.
    func testLink() {
        learn()
        var s = safari()
        words(s).tap(); words(s).typeText("What is this page")
        shot("page")
        s.buttons["share.place.project|showcase"].tap()
        s.buttons["share.send"].tap()
        XCTAssertTrue(s.buttons["share.cancel"].waitForNonExistence(timeout: 30), s.debugDescription) // "Sent" is there for less than a second
        sleep(3)
        ask("server-off")
        s = safari()
        words(s).tap(); words(s).typeText("Later please")
        XCTAssertTrue(s.buttons["share.place.project|showcase"].isSelected, "the last one stays chosen")
        s.buttons["share.send"].tap()
        XCTAssertTrue(s.staticTexts["Will be sent later"].waitForExistence(timeout: 90), s.debugDescription)
        sleep(1)
        shot("later")
        sleep(5)
        app.launch()
        let waits = app.descendants(matching: .any)["list.shared"].firstMatch
        XCTAssertTrue(waits.waitForExistence(timeout: 20))
        shot("waiting")
        ask("server-on")
        XCTAssertTrue(waits.waitForNonExistence(timeout: 60))
        app.staticTexts["showcase"].firstMatch.tap()
        for w in ["What is this page", "Later please"] {
            XCTAssertTrue(app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", w, w)).firstMatch.waitForExistence(timeout: 20), w)
        }
        shot("chat")
    }

    /// A picture, to a new topic.
    func testPicture() {
        learn()
        let p = XCUIApplication(bundleIdentifier: "com.apple.mobileslideshow")
        p.launch()
        for b in ["Continue", "Not Now"] { let x = p.buttons[b].firstMatch; if x.waitForExistence(timeout: 4) { x.tap() } }
        let im = p.images.matching(NSPredicate(format: "label CONTAINS 'Photo' OR label CONTAINS 'Screenshot' OR label CONTAINS 'Image'")).allElementsBoundByIndex.last
        XCTAssertNotNil(im, p.debugDescription)
        im?.tap()
        let share = p.buttons["Share"].firstMatch
        XCTAssertTrue(share.waitForExistence(timeout: 10), p.debugDescription)
        share.tap()
        pick(p)
        XCTAssertTrue(p.descendants(matching: .any)["share.picture"].firstMatch.waitForExistence(timeout: 20))
        shot("picture")
        p.buttons["share.place.newTopic|"].tap()
        p.buttons["share.send"].tap()
        XCTAssertTrue(p.buttons["share.cancel"].waitForNonExistence(timeout: 30), p.debugDescription)
    }
}
