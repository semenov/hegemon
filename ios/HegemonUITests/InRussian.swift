import XCTest

/// The interface in Russian (Language.swift). testLook… go over the screens with screenshots:
/// TOWER_SHOTS=<dir>, for a scratch server with tools/stage-tasks.py and tools/stage-chat.py. testSwitch picks the language in the settings, live, and puts it back.
final class InRussian: XCTestCase {
    private func shot(_ app: XCUIApplication, _ n: String) {
        usleep(900_000)
        if let dir = ProcessInfo.processInfo.environment["TOWER_SHOTS"] {
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("ru-" + n + ".png"))
        }
    }

    private func russian(_ args: [String] = []) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchArguments = args + ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"]
        app.launch()
        return app
    }

    func testSwitch() throws {
        let app = XCUIApplication()
        // Not the scheme's -AppleLanguages: an argument wins over the app's own setting.
        app.launchArguments = []
        app.launch()
        let gear = app.buttons["list.settings"]
        XCTAssertTrue(gear.waitForExistence(timeout: 20))
        sleep(3)
        gear.tap()
        let language = app.buttons["settings.appLanguage"]
        XCTAssertTrue(app.staticTexts["Settings"].waitForExistence(timeout: 5))
        XCTAssertTrue(language.exists)
        shot(app, "switch-1")
        language.tap()
        shot(app, "switch-2-menu")
        app.buttons["Русский"].tap()
        XCTAssertTrue(app.staticTexts["Настройки"].waitForExistence(timeout: 3))
        XCTAssertEqual(language.value as? String, "Русский")
        XCTAssertFalse(app.staticTexts["Settings"].exists)
        shot(app, "switch-3")
        language.tap()
        app.buttons["Как в системе"].tap()
        sleep(1)
        shot(app, "switch-4-system")
    }

    private func look(_ args: [String] = []) throws -> XCUIApplication {
        guard ProcessInfo.processInfo.environment["TOWER_SHOTS"] != nil else { throw XCTSkip("TOWER_SHOTS not set") }
        let app = russian(args)
        sleep(4)
        return app
    }

    func testLookList() throws {
        let app = try look()
        shot(app, "list")
        let limits = app.buttons["list.limits"]
        if limits.exists {
            limits.tap(); shot(app, "limits")
            app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.2)).tap(); sleep(1)
        }
        app.buttons["list.settings"].tap(); shot(app, "settings-1")
        app.swipeUp(); shot(app, "settings-2")
        app.swipeUp(); shot(app, "settings-3")
    }

    func testLookChat() throws {
        let app = try look(["-openChat", "cccccccc-1111-4222-8333-444444444444"])
        shot(app, "chat-1")
        for i in 2...4 { app.swipeDown(); shot(app, "chat-\(i)") }
        app.buttons["chat.title"].tap(); shot(app, "session")
    }

    func testLookTasks() throws {
        for (name, chat) in [("tasks", "aaaaaaaa-1111-4222-8333-444444444444"), ("needs", "bbbbbbbb-1111-4222-8333-444444444444")] {
            let app = try look(["-openChat", chat])
            shot(app, name + "-1")
            app.buttons["tasks.open"].tap(); shot(app, name + "-list")
            app.descendants(matching: .any).matching(identifier: "task.row").element(boundBy: 0).tap(); shot(app, name + "-page")
            app.swipeUp(); shot(app, name + "-page-2")
            app.buttons["task.menu"].tap(); shot(app, name + "-page-menu")
        }
    }

    func testLookDrafts() throws {
        for (name, draft) in [("draft", "draft:showcase2"), ("sketch", "draft:*idea"), ("planning", "draft:*planning")] {
            shot(try look(["-openChat", draft]), name)
        }
    }
}
