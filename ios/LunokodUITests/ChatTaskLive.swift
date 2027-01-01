import XCTest

/// A task's card that comes into the open chat, changes as the task goes, and opens its page by a tap all along
/// (hgm-r9ggb5: it stayed switched off, dim and deaf to taps). Wants tools/stage-talk.py with `card` and its server; LUNOKOD_CARD=1, LUNOKOD_SHOTS=<dir>.
final class ChatTaskLive: XCTestCase {
    private let app = XCUIApplication()

    override func setUpWithError() throws {
        continueAfterFailure = true
        guard ProcessInfo.processInfo.environment["LUNOKOD_CARD"] != nil else { throw XCTSkip("LUNOKOD_CARD not set") }
        app.launchArguments = ["-openChat", "eeeeeeee-1111-4222-8333-444444444444"]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 4) { allow.tap() }
    }

    private var card: XCUIElement {
        let q = app.buttons.matching(identifier: "chat.task")
        return q.element(boundBy: max(0, q.count - 1))
    }

    private func opens(_ when: String) {
        Tasks.shot(app, "live-" + when)
        XCTAssertTrue(card.isEnabled, "the card is off: " + when)
        card.tap()
        let menu = app.buttons["task.menu"]
        XCTAssertTrue(menu.waitForExistence(timeout: 4), "a tap didn't open it: " + when)
        if menu.exists { sleep(1); Tasks.shot(app, "live-page-" + when); Tasks.back(app); sleep(1) }
    }

    func testCard() {
        let field = app.descendants(matching: .any).matching(identifier: "composer.field").firstMatch
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        sleep(2)
        XCTAssertTrue(card.waitForExistence(timeout: 15), "the chat did not come")
        opens("long-done")
        XCTAssertFalse(app.staticTexts["task.missing"].exists)
        let before = app.buttons.matching(identifier: "chat.task").count
        field.tap()
        field.typeText("Look at it")
        app.buttons["composer.send"].tap()
        let end = Date().addingTimeInterval(20)
        while app.buttons.matching(identifier: "chat.task").count == before, Date() < end { usleep(200_000) }
        XCTAssertGreaterThan(app.buttons.matching(identifier: "chat.task").count, before, "no card")
        Tasks.shot(app, "live-came")
        sleep(3)
        opens("new")
        // The step above it opened.
        let step = app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", "Run a step of the stand-in")).allElementsBoundByIndex.last
        if let step, step.isHittable { step.tap(); sleep(1) }
        opens("step-open")
        XCUIDevice.shared.press(.home)
        sleep(12) // a step comes meanwhile
        app.activate()
        sleep(3)
        for i in 1...5 { opens("back-\(i)") }
    }
}
