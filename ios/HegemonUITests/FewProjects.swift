import XCTest

/// The app as somebody with a project or two and one agent has it (tools/person.sh, docs/testing.md): only looks.
/// TOWER_CASE=<the case, names the pictures>, TOWER_SHOTS=<dir>, TOWER_RU=1.
final class FewProjects: XCTestCase {
    func testLook() throws {
        let env = ProcessInfo.processInfo.environment
        guard let name = env["TOWER_CASE"] else { throw XCTSkip("TOWER_CASE not set") }
        let ru = env["TOWER_RU"] != nil, pad = UIDevice.current.userInterfaceIdiom == .pad
        if pad { XCUIDevice.shared.orientation = .landscapeLeft }
        let app = XCUIApplication()
        app.launchArguments = ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []
        app.launch()
        func shot(_ n: String) { sleep(1); Tasks.shot(app, name + "-" + n) }
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 2) { allow.tap() }
        XCTAssertTrue(app.buttons["row.planning"].waitForExistence(timeout: 20))
        shot("home")
        app.buttons["list.settings"].tap()
        shot("settings")
        app.swipeUp()
        shot("settings-2")
        app.swipeDown(velocity: .fast); app.swipeDown(velocity: .fast); app.swipeDown(velocity: .fast)
        app.buttons["today.all"].tap()
        shot("tasks")
        if !pad { app.navigationBars.buttons.firstMatch.tap() }
        let row = app.buttons["row.flower-shop"]
        guard row.waitForExistence(timeout: 3) else { return }
        row.tap()
        shot("chat")
        app.buttons["chat.title"].tap() // not the composer's button: it wants the keyboard, which a simulator may keep down
        XCTAssertTrue(app.buttons["session.model"].waitForExistence(timeout: 5))
        app.buttons["session.model"].tap()
        XCTAssertTrue(app.buttons["model.done"].waitForExistence(timeout: 5))
        shot("model")
        app.buttons["model.done"].tap()
    }
}
