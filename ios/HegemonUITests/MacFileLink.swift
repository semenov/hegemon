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
}
