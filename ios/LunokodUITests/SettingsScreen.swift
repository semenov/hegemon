import XCTest

/// The settings: the gear over the list, all that's there, the one about notifications switched and still so when the app opens again.
/// For a scratch server with the default settings; puts it back.
/// LUNOKOD_SHOTS=<dir> saves screenshots there. LUNOKOD_LOOK=1 only opens it and takes them, LUNOKOD_RU=1 with it in Russian.
final class SettingsScreen: XCTestCase {
    func testSettings() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        let ru = env["LUNOKOD_RU"] != nil
        app.launchArguments = ["-startAtList", "YES"] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        func shot(_ n: String) {
            if let dir = env["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("settings-" + n + (ru ? "-ru" : "") + ".png"))
            }
        }
        let gear = app.buttons["list.settings"], done = app.switches["settings.pushDone"]
        func open() {
            XCTAssertTrue(gear.waitForExistence(timeout: 20))
            sleep(4) // the list from the Mac
            gear.tap()
            XCTAssertTrue(app.staticTexts[ru ? "Настройки" : "Settings"].waitForExistence(timeout: 5))
            sleep(1)
        }
        open()
        shot("1-top")
        app.swipeUp()
        sleep(1)
        shot("2-bottom")
        app.swipeDown()
        if env["LUNOKOD_LOOK"] != nil { return }
        XCTAssertTrue(app.buttons["settings.model"].exists)
        XCTAssertEqual(app.switches.matching(NSPredicate(format: "identifier BEGINSWITH 'settings.'")).count, 2, "one way of working: docs/settings.md, Settings")
        let awake = app.switches["settings.stayAwake"] // a Mac's server only
        XCTAssertEqual(awake.value as? String, "0")
        app.swipeUp()
        sleep(1)
        awake.switches.firstMatch.tap()
        sleep(2)
        XCTAssertEqual(awake.value as? String, "1")
        shot("3-awake")
        awake.switches.firstMatch.tap()
        sleep(2)
        XCTAssertEqual(awake.value as? String, "0")
        app.swipeDown()
        sleep(1)
        XCTAssertEqual(done.value as? String, "1")
        done.switches.firstMatch.tap()
        sleep(2)
        app.terminate()
        app.launch()
        open()
        XCTAssertEqual(done.value as? String, "0")
        done.switches.firstMatch.tap()
        sleep(2)
        XCTAssertEqual(done.value as? String, "1")
    }
}
