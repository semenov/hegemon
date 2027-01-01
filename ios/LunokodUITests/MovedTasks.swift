import XCTest

/// What the manager has moved says so in the list and in the task's history, till the user drags it themselves (backend/order.go).
/// `python3 tools/stage-order.py $S`, the server restarted after it for each run; `LUNOKOD_MOVED=1`, `LUNOKOD_SHOTS`.
final class MovedTasks: XCTestCase {
    @MainActor
    func testMoved() throws {
        continueAfterFailure = false
        guard ProcessInfo.processInfo.environment["LUNOKOD_MOVED"] != nil else { throw XCTSkip("LUNOKOD_MOVED not set") }
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", "aaaaaaaa-1111-4222-8333-444444444444", "-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"]
        app.launch()
        Tasks.open(app)
        func shot(_ name: String) {
            guard let dir = env["LUNOKOD_SHOTS"] else { return }
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: "\(dir)/\(name).png"))
        }
        let moved = app.descendants(matching: .any).matching(identifier: "task.moved")
        XCTAssert(moved.firstMatch.waitForExistence(timeout: 15))
        XCTAssertEqual(moved.count, 3)
        sleep(1)
        shot("list")

        app.staticTexts["Корзина теряет товары"].firstMatch.tap()
        XCTAssert(app.descendants(matching: .any)["task.steps"].waitForExistence(timeout: 10))
        sleep(1)
        shot("page")
        Tasks.back(app)
        XCTAssert(moved.firstMatch.waitForExistence(timeout: 10))
        sleep(1)

        // Dragged down by the user, it's theirs.
        let fix = app.staticTexts["Корзина теряет товары"].firstMatch, below = app.staticTexts["Каталог растений по сезонам"].firstMatch
        fix.press(forDuration: 0.8, thenDragTo: below, withVelocity: 300, thenHoldForDuration: 0.6)
        let two = expectation(for: NSPredicate { _, _ in moved.count == 2 }, evaluatedWith: nil)
        wait(for: [two], timeout: 10)
        sleep(1)
        shot("dragged")
        XCTAssertGreaterThan(fix.frame.minY, app.staticTexts["Оплата картой"].firstMatch.frame.minY)
    }
}
