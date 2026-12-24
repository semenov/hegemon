import XCTest

/// The settings: the gear over the list, a choice changed in its menu, a toggle, and both still
/// there when the panel opens again. For a scratch server with the default settings; puts them back.
/// TOWER_SHOTS=<dir> saves screenshots there. TOWER_LOOK=1 only opens it and takes them, TOWER_RU=1 with it in Russian.
final class SettingsScreen: XCTestCase {
    func testSettings() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        let ru = env["TOWER_RU"] != nil
        if ru { app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] }
        app.launch()
        func shot(_ n: String) {
            if let dir = env["TOWER_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("settings-" + n + ".png"))
            }
        }
        let gear = app.buttons["list.settings"]
        XCTAssertTrue(gear.waitForExistence(timeout: 20))
        sleep(4) // the list from the Mac
        gear.tap()
        XCTAssertTrue(app.staticTexts[ru ? "Настройки" : "Settings"].waitForExistence(timeout: 5))
        sleep(1)
        shot("1-top")
        if env["TOWER_LOOK"] != nil {
            app.swipeUp()
            sleep(1)
            shot("2-bottom")
            return
        }
        if let name = env["TOWER_LANGUAGE"] { // only picks the language of answers
            let language = app.buttons["settings.language"]
            language.tap()
            XCTAssertTrue(app.buttons[name].waitForExistence(timeout: 3))
            sleep(1)
            shot("6-languages")
            app.buttons[name].tap()
            sleep(2)
            XCTAssertEqual(language.value as? String, name)
            shot("7-language")
            return
        }
        let task = app.buttons["settings.newTask"], long = app.buttons["settings.longFrom"]
        func pick(_ name: String) {
            task.tap()
            let item = app.buttons[name]
            XCTAssertTrue(item.waitForExistence(timeout: 3))
            if name == "Stay here" { sleep(1); shot("3-menu") }
            item.tap()
            sleep(2)
        }
        XCTAssertEqual(task.value as? String, "Ask me")
        XCTAssertTrue(long.exists)
        pick("Stay here")
        XCTAssertEqual(task.value as? String, "Stay here")
        XCTAssertFalse(long.exists, "how long means nothing then")
        shot("4-stay")
        app.swipeUp()
        sleep(1)
        shot("5-bottom")
        let text = app.switches["settings.pushText"]
        XCTAssertEqual(text.value as? String, "1")
        text.switches.firstMatch.tap()
        sleep(2)
        app.terminate()
        app.launch()
        XCTAssertTrue(gear.waitForExistence(timeout: 20))
        sleep(4)
        gear.tap()
        XCTAssertTrue(task.waitForExistence(timeout: 5))
        XCTAssertEqual(task.value as? String, "Stay here")
        pick("Ask me")
        XCTAssertTrue(long.exists)
        app.swipeUp()
        sleep(1)
        XCTAssertEqual(text.value as? String, "0")
        text.switches.firstMatch.tap()
        sleep(2)
        XCTAssertEqual(text.value as? String, "1")
    }
}
