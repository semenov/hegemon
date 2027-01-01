import XCTest

/// The server killed while the agent is at the first of three messages (hgm-yug38a, docs/restart.md): the first says that its answer broke off, with "Go on", the
/// others that they weren't answered; nothing goes on by itself. Beside tools/crash-cut.sh: LUNOKOD_SHOTS=<dir>/shots, LUNOKOD_RU=1.
final class CrashCut: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    override func setUp() { continueAfterFailure = false }

    private func until(_ seconds: Double, _ is: () -> Bool) -> Bool {
        let end = Date.now + seconds
        while Date.now < end { if `is`() { return true }; usleep(300_000) }
        return `is`()
    }

    func testGoesOn() throws {
        let app = XCUIApplication()
        app.launchArguments = ["-directAsked", "YES", "-openChat", "cccccccc-1111-4222-8333-444444444444"] + (env["LUNOKOD_RU"] != nil ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        let field = app.descendants(matching: .any)["composer.field"].firstMatch
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        for m in ["Paint the gate", "Mend the fence", "Water the roses"] { field.tap(); field.typeText(m); app.buttons["composer.send"].tap(); sleep(1) }
        sleep(2)
        let go = app.buttons["turn.goOn"], again = app.buttons.matching(identifier: "message.again")
        XCTAssertFalse(go.exists)
        let f = URL(fileURLWithPath: try XCTUnwrap(env["LUNOKOD_SHOTS"])).appendingPathComponent("ask-crash")
        try Data().write(to: f)
        XCTAssertTrue(until(60) { go.exists }, "it isn't said that the answer broke off")
        XCTAssertEqual(again.count, 2)
        sleep(1)
        Tasks.shot(app, "crash-cut")
        sleep(4)
        XCTAssertTrue(go.exists, "it went on by itself")
        go.tap()
        XCTAssertTrue(until(15) { !go.exists }, "the button stays")
        sleep(3)
        Tasks.shot(app, "crash-goes-on")
        XCTAssertEqual(again.count, 2)
    }
}
