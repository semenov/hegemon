import XCTest

/// The app as somebody with a project or two and one agent has it (tools/person.sh, docs/few-projects.md). `testLook` only looks,
/// `testOne` (case one) goes from the only project to a second one. LUNOKOD_CASE=<the case, names the pictures>, LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1.
final class FewProjects: XCTestCase {
    func testLook() throws {
        let env = ProcessInfo.processInfo.environment
        guard let name = env["LUNOKOD_CASE"] else { throw XCTSkip("LUNOKOD_CASE not set") }
        let ru = env["LUNOKOD_RU"] != nil, pad = UIDevice.current.userInterfaceIdiom == .pad
        if pad { XCUIDevice.shared.orientation = .landscapeLeft }
        let app = XCUIApplication()
        app.launchArguments = ["-startAtList", "YES"] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        func shot(_ n: String) { sleep(1); Tasks.shot(app, name + "-" + n) }
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 2) { allow.tap() }
        XCTAssertTrue(app.buttons["list.agents"].waitForExistence(timeout: 20))
        shot("home")
        app.buttons["list.settings"].tap()
        shot("settings")
        app.swipeUp()
        shot("settings-2")
        app.swipeDown(velocity: .fast); app.swipeDown(velocity: .fast); app.swipeDown(velocity: .fast)
        XCTAssertEqual(app.buttons["row.planning"].exists, !["empty", "fresh", "one"].contains(name.split(separator: "-")[0]))
        XCTAssertEqual(app.buttons["today.all"].exists, !["empty", "fresh"].contains(name.split(separator: "-")[0]))
        if app.buttons["today.all"].exists {
            app.buttons["today.all"].tap()
            shot("tasks")
            if !pad { app.navigationBars.buttons.firstMatch.tap() }
        }
        let row = app.buttons["row.flower-shop"]
        guard row.waitForExistence(timeout: 3) else { return }
        row.tap()
        shot("chat")
        guard app.buttons["chat.title"].exists else { return } // nothing said there yet: a draft
        if !pad {
            app.navigationBars.buttons.firstMatch.tap()
            shot("back")
            row.tap()
        }
        app.buttons["chat.title"].tap() // not the composer's button: it wants the keyboard, which a simulator may keep down
        XCTAssertTrue(app.buttons["session.model"].waitForExistence(timeout: 5))
        app.buttons["session.model"].tap()
        XCTAssertTrue(app.buttons["model.done"].waitForExistence(timeout: 5))
        shot("model")
        app.buttons["model.done"].tap()
    }

    /// Begins in the only project's chat, Back is the list without Planning and search; they come with a second project, and then the
    /// app begins at the list.
    func testOne() throws {
        guard ProcessInfo.processInfo.environment["LUNOKOD_CASE"] == "one" else { throw XCTSkip("LUNOKOD_CASE isn't one") }
        let pad = UIDevice.current.userInterfaceIdiom == .pad
        if pad { XCUIDevice.shared.orientation = .landscapeLeft }
        let app = XCUIApplication(), chat = app.buttons["chat.title"], settings = app.buttons["list.settings"]
        func shot(_ n: String) { sleep(1); Tasks.shot(app, "one-" + n) }
        app.launchArguments = ["-startAtList", "YES"]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 2) { allow.tap() }
        XCTAssertTrue(app.buttons["row.flower-shop"].waitForExistence(timeout: 20))
        sleep(2) // the projects too
        app.terminate()
        app.launchArguments = []
        app.launch()
        XCTAssertTrue(chat.waitForExistence(timeout: 5), "doesn't begin in the chat")
        shot("launch")
        if !pad { app.navigationBars.buttons.firstMatch.tap() }
        XCTAssertTrue(settings.waitForExistence(timeout: 5))
        XCTAssertFalse(app.buttons["row.planning"].exists)
        XCTAssertFalse(app.buttons["list.search"].exists)
        shot("back")
        app.buttons["list.new"].firstMatch.tap()
        let field = app.textFields["composer.field"].exists ? app.textFields["composer.field"] : app.textViews["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 5))
        field.tap()
        field.typeText("A page about bees")
        app.buttons["composer.send"].tap()
        XCTAssertTrue(chat.waitForExistence(timeout: 30))
        if !pad { app.navigationBars.buttons.firstMatch.tap() }
        XCTAssertTrue(app.buttons["row.planning"].waitForExistence(timeout: 10))
        XCTAssertTrue(app.buttons["list.search"].exists)
        shot("second")
        app.terminate()
        app.launch()
        XCTAssertTrue(settings.waitForExistence(timeout: 20))
        sleep(2)
        XCTAssertFalse(chat.exists, "begins in a chat with two projects")
    }
}
