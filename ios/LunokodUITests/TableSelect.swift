import XCTest

/// Selects text in tables (`-demoTables YES`): a long press in a cell of a table that fits and in
/// a card of a wide one selects a word, Select All the cell; a tap on `code` copies it.
/// What was copied is for the shell to check, `xcrun simctl pbpaste <sim>` while it runs (each
/// stays 2 s): reading it here, iOS asks to allow the paste and the test hangs. LUNOKOD_SHOTS=<dir>.
final class TableSelect: XCTestCase {
    func testSelect() throws {
        let app = XCUIApplication()
        app.launchArguments = ["-demoTables", "YES"]
        app.launch()
        func shot(_ n: String) {
            if let dir = ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("table-" + n + ".png"))
            }
        }
        func item(_ label: String) -> XCUIElement {
            app.descendants(matching: .any).matching(NSPredicate(format: "label == %@ AND (elementType == %d OR elementType == %d)", label, XCUIElement.ElementType.menuItem.rawValue, XCUIElement.ElementType.button.rawValue)).firstMatch
        }
        func cell(_ text: String, last: Bool = false) -> XCUIElement {
            let q = app.textViews.matching(NSPredicate(format: "value == %@", text))
            return last ? q.element(boundBy: q.count - 1) : q.firstMatch
        }
        let long = "right away if the server reports a newer serial"
        XCTAssertTrue(cell(long).waitForExistence(timeout: 10), app.debugDescription)
        shot("0")
        for (n, text, last) in [("fit", long, false), ("card", "serving, behind a CDN", false)] {
            let c = cell(text, last: last)
            for _ in 0..<5 where !c.isHittable { app.swipeUp(velocity: .slow) }
            c.coordinate(withNormalizedOffset: CGVector(dx: 0.1, dy: 0.2)).press(forDuration: 1)
            XCTAssertTrue(item("Copy").waitForExistence(timeout: 3), "no selection in the \(n) table")
            shot(n + "-word")
            if item("Select All").exists { item("Select All").tap() }
            XCTAssertTrue(item("Copy").waitForExistence(timeout: 3))
            shot(n + "-all")
            item("Copy").tap()
            sleep(2) // for the shell to see it
        }
        let code = cell("k1, k2", last: true)
        code.coordinate(withNormalizedOffset: CGVector(dx: 0, dy: 0.5)).withOffset(CGVector(dx: 8, dy: 0)).tap()
        usleep(300_000)
        shot("code")
        sleep(2)
    }
}
