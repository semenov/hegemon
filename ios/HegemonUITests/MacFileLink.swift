import XCTest

/// Shows a tool result's picture, then taps the first link to a file on the Mac in the last
/// answer and waits for Quick Look (or Tower's Markdown view, for .md). TOWER_SHOTS=<dir> saves screenshots there.
final class MacFileLink: XCTestCase {
    func testOpen() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        func shot(_ name: String) {
            if let dir = env["TOWER_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        let link = env["TOWER_LINK"].map { app.links[$0].firstMatch } ?? app.links.firstMatch // TOWER_LINK: by its words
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
        // Quick Look has a navigation bar; a Markdown file opens in Tower's own view.
        let opened = NSPredicate { _, _ in app.navigationBars.count > 0 || app.buttons["doc.close"].exists }
        wait(for: [XCTNSPredicateExpectation(predicate: opened, object: nil)], timeout: 30)
        sleep(2)
        shot("link3-preview")
    }

    /// The same from a task's page, its report or question. TOWER_CHAT=<its project's chat>, or TOWER_HISTORY=1: by way of
    /// the history; TOWER_TASK=<its title>, TOWER_LINKS="<a link's words>|...": those ending in .md open in Tower's view.
    func testTask() throws {
        let env = ProcessInfo.processInfo.environment
        guard let title = env["TOWER_TASK"], let links = env["TOWER_LINKS"] else { throw XCTSkip("TOWER_TASK, TOWER_LINKS not set") }
        let app = XCUIApplication()
        let row = app.staticTexts.matching(NSPredicate(format: "label == %@", title))
        let name = "file-" + (env["TOWER_NAME"] ?? "task")
        if let chat = env["TOWER_CHAT"] {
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
            let icon = app.buttons["all.historyIcon"]
            XCTAssertTrue(icon.waitForExistence(timeout: 5))
            icon.tap()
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
            let link = app.links.matching(NSPredicate(format: "label == %@", words)), md = words.hasSuffix(".md")
            XCTAssertTrue(link.firstMatch.waitForExistence(timeout: 10), app.debugDescription)
            sleep(2)
            Tasks.shot(app, name + "-page")
            Tasks.tapSeen(link) // the chat under the page may have the same one
            let close = md ? app.buttons["doc.close"] : app.buttons["QLOverlayDoneButtonAccessibilityIdentifier"]
            let opened = close.waitForExistence(timeout: 30)
            sleep(2)
            Tasks.shot(app, name + "-" + words)
            XCTAssertTrue(opened, app.debugDescription)
            close.tap()
            sleep(1)
        }
    }
}
