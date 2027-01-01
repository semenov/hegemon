import XCTest

/// A finished task's branch sent for review and a remark passed back to it (docs/workshop.md): the server of tools/stage-review.py, once a staging.
/// LUNOKOD_REVIEW=<the chat it printed>, LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1 (staged without `en`).
final class ReviewTask: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private let app = XCUIApplication()

    private func one(_ id: String) -> XCUIElement { app.descendants(matching: .any).matching(identifier: id).firstMatch }
    private func shot(_ n: String) {
        guard let dir = env["LUNOKOD_SHOTS"] else { return }
        sleep(1)
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("review-" + n + ".png"))
    }

    func testReview() throws {
        continueAfterFailure = false
        guard let chat = env["LUNOKOD_REVIEW"] else { throw XCTSkip("LUNOKOD_REVIEW") }
        app.launchArguments = ["-demoTask", chat + "/T-hgm-send22"] + (env["LUNOKOD_RU"] != nil ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let ask = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons.matching(NSPredicate(format: "label BEGINSWITH 'Don' OR label BEGINSWITH 'Не разр' OR label BEGINSWITH 'Запр'")).firstMatch
        if ask.waitForExistence(timeout: 3) { ask.tap() }
        XCTAssertTrue(one("review.button").waitForExistence(timeout: 25))
        shot("1-page")
        one("review.button").tap()
        XCTAssertTrue(one("review.go").waitForExistence(timeout: 20))
        XCTAssertTrue(one("review.words").exists)
        shot("2-panel")
        one("review.go").tap()
        XCTAssertTrue(one("review.link.backend").waitForExistence(timeout: 30))
        shot("3-sent")
        one("review.button").tap()
        XCTAssertTrue(one("review.pass").waitForExistence(timeout: 20))
        shot("4-remarks")
        one("review.pass").tap()
        XCTAssertTrue(one("review.pass").waitForNonExistence(timeout: 20))
        shot("5-passed")
    }
}
