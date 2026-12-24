import XCTest

/// Two tasks that change files at once (backend/copies.go): the project's switch, the badges while one merges
/// and the other waits, a task that goes alone. On a server staged as docs/testing.md says (Two at once).
/// TOWER_SHOTS=<dir>; TOWER_OLD=1 for a server that can't yet: no such switches.
final class TwoTasks: XCTestCase {
    private let app = XCUIApplication()

    override func setUp() {
        continueAfterFailure = false
        app.launch()
    }

    private func project() {
        let open = app.buttons["today.Open"].firstMatch
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        sleep(1)
        open.tap()
        app.buttons.matching(identifier: "all.project").matching(NSPredicate(format: "label CONTAINS 'hegemon'")).firstMatch.tap()
        XCTAssertTrue(app.switches["tasks.auto"].firstMatch.waitForExistence(timeout: 15))
        sleep(1)
    }

    private func flip(_ sw: XCUIElement, to value: String) {
        sw.coordinate(withNormalizedOffset: CGVector(dx: 0.92, dy: 0.5)).tap()
        sleep(2)
        XCTAssertEqual(sw.value as? String, value)
    }

    /// The screen under this one has the same words.
    private func tap(_ words: String) {
        app.staticTexts.matching(NSPredicate(format: "label == %@", words)).allElementsBoundByIndex.first { $0.isHittable }?.tap()
    }

    func testTwo() {
        project()
        let two = app.switches["tasks.two"].firstMatch
        if ProcessInfo.processInfo.environment["TOWER_OLD"] == "1" {
            Tasks.shot(app, "two-old")
            XCTAssertFalse(two.exists)
            return
        }
        XCTAssertEqual(two.value as? String, "1")
        Tasks.shot(app, "two-project")
        XCTAssertTrue(app.staticTexts["Merging"].exists)
        XCTAssertTrue(app.staticTexts["Waits to merge"].exists)

        tap("Fix the typo in the README")
        let alone = app.switches["task.alone"].firstMatch
        XCTAssertTrue(alone.waitForExistence(timeout: 10))
        sleep(1)
        XCTAssertEqual(alone.value as? String, "0")
        flip(alone, to: "1")
        Tasks.shot(app, "two-alone")
        // One that changes no files goes beside the others anyway.
        flip(app.switches["task.readonly"].firstMatch, to: "1")
        XCTAssertFalse(alone.exists)
        flip(app.switches["task.readonly"].firstMatch, to: "0")
        app.navigationBars.buttons.firstMatch.tap()
        sleep(1)

        tap("Merging")
        XCTAssertTrue(app.buttons["task.session"].waitForExistence(timeout: 10))
        sleep(1)
        Tasks.shot(app, "two-merging")
        app.navigationBars.buttons.firstMatch.tap()
        sleep(1)
        flip(two, to: "0")
        Tasks.shot(app, "two-off")
        flip(two, to: "1")
    }
}
