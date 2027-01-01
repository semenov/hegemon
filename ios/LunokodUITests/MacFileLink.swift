import XCTest

/// Shows a tool result's picture, then taps the first link to a file on the Mac in the last
/// answer and waits for Quick Look (or Lunokod's Markdown view, for .md). LUNOKOD_SHOTS=<dir> saves screenshots there.
final class MacFileLink: XCTestCase {
    func testOpen() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        func shot(_ name: String) {
            if let dir = env["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        if let all = env["LUNOKOD_LINKS"] {
            for words in all.split(separator: "|").map(String.init) {
                let l = app.links[words].firstMatch
                XCTAssertTrue(l.waitForExistence(timeout: 20), app.debugDescription)
                sleep(1)
                l.tap()
                let close = Self.close(app)
                XCTAssertTrue(close.waitForExistence(timeout: 30), words)
                sleep(2)
                shot("link-" + words)
                close.tap()
                sleep(1)
            }
            return
        }
        let link = env["LUNOKOD_LINK"].map { app.links[$0].firstMatch } ?? app.links.firstMatch // LUNOKOD_LINK: by its words
        XCTAssertTrue(link.waitForExistence(timeout: 20), app.debugDescription)
        sleep(3)
        shot("link0")
        let pic = app.buttons["tool.picture"].firstMatch
        if pic.exists {
            pic.tap()
            sleep(2)
            shot("link1-picture")
            app.buttons["viewer.close"].tap()
            sleep(1)
        }
        link.tap()
        sleep(1)
        shot("link2-getting")
        // Quick Look has a navigation bar; a text opens in a view of our own.
        let opened = NSPredicate { _, _ in app.navigationBars.count > 0 || app.buttons["doc.close"].exists }
        wait(for: [XCTNSPredicateExpectation(predicate: opened, object: nil)], timeout: 30)
        sleep(2)
        shot("link3-preview")
    }

    /// A link in a project's own document, on its page: LUNOKOD_FILES=<project>, LUNOKOD_DOC=<path>, LUNOKOD_LINK=<its words>. A big file isn't asked about
    /// (XCTest reads all of it, for minutes): it stands for ten seconds, take the picture from outside, `simctl io <sim> screenshot`.
    func testInside() throws {
        let env = ProcessInfo.processInfo.environment
        guard let project = env["LUNOKOD_FILES"], let doc = env["LUNOKOD_DOC"], let words = env["LUNOKOD_LINK"] else { throw XCTSkip("LUNOKOD_FILES, LUNOKOD_DOC, LUNOKOD_LINK not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-demoFiles", project, "-demoOpenFile", doc]
        app.launch()
        let link = app.links[words].firstMatch
        XCTAssertTrue(link.waitForExistence(timeout: 20), app.debugDescription)
        link.tap()
        sleep(10)
    }

    /// Of a text's page, or of Quick Look.
    private static func close(_ app: XCUIApplication) -> XCUIElement {
        app.buttons.matching(NSPredicate(format: "identifier IN %@", ["doc.close", "QLOverlayDoneButtonAccessibilityIdentifier"])).firstMatch
    }

    /// The same from a task's page, its report or question. LUNOKOD_CHAT=<its project's chat>, or LUNOKOD_HISTORY=1: by way of
    /// the history; LUNOKOD_TASK=<its title>, LUNOKOD_LINKS="<a link's words>|...".
    func testTask() throws {
        let env = ProcessInfo.processInfo.environment
        guard let title = env["LUNOKOD_TASK"], let links = env["LUNOKOD_LINKS"] else { throw XCTSkip("LUNOKOD_TASK, LUNOKOD_LINKS not set") }
        let app = XCUIApplication()
        let row = app.staticTexts.matching(NSPredicate(format: "label == %@", title))
        let name = "file-" + (env["LUNOKOD_NAME"] ?? "task")
        if let chat = env["LUNOKOD_CHAT"] {
            app.launchArguments = ["-openChat", chat]
            app.launch()
            Tasks.open(app)
            XCTAssertTrue(row.firstMatch.waitForExistence(timeout: 10), app.debugDescription)
            sleep(1)
            Tasks.tapSeen(row)
        } else {
            app.launch()
            let done = app.buttons["today.Done"]
            XCTAssertTrue(done.waitForExistence(timeout: 20), app.debugDescription)
            sleep(2)
            done.tap()
            let query = app.textFields["history.query"]
            XCTAssertTrue(query.waitForExistence(timeout: 10))
            query.tap()
            query.typeText(title)
            let card = app.buttons.matching(identifier: "history.task").firstMatch
            sleep(2)
            XCTAssertTrue(card.waitForExistence(timeout: 10), app.debugDescription)
            card.tap()
        }
        for words in links.split(separator: "|").map(String.init) {
            let link = app.links.matching(NSPredicate(format: "label == %@", words))
            XCTAssertTrue(link.firstMatch.waitForExistence(timeout: 10), app.debugDescription)
            sleep(2)
            Tasks.shot(app, name + "-page")
            Tasks.tapSeen(link) // the chat under the page may have the same one
            let close = Self.close(app)
            let opened = close.waitForExistence(timeout: 30)
            sleep(2)
            Tasks.shot(app, name + "-" + words)
            XCTAssertTrue(opened, app.debugDescription)
            close.tap()
            sleep(1)
        }
    }
}
