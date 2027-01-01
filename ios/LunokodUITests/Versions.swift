import XCTest

/// The versions of the app and of the server in the settings, what's said where one of them is old, and a change whose answer is lost on the way.
/// Beside tools/versions.sh <dir> <port> <sim>, with LUNOKOD_SHOTS=<dir>/shots; LUNOKOD_RU=1 in Russian; LUNOKOD_OLD=1 for a server from before
/// API 3 (0.1.0): it's to be updated, and a change isn't sent to it twice.
/// LUNOKOD_LOOK=1 only takes pictures: for a server built with other appRules (backend/versions.go), or a relay with appsOut.
final class Versions: XCTestCase {
    func testVersions() throws {
        let env = ProcessInfo.processInfo.environment
        let dir = URL(fileURLWithPath: try XCTUnwrap(env["LUNOKOD_SHOTS"])), ru = env["LUNOKOD_RU"] != nil, old = env["LUNOKOD_OLD"] != nil
        let app = XCUIApplication()
        if ru { app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] }
        app.launch()
        func shot(_ n: String) {
            sleep(1)
            try? app.screenshot().pngRepresentation.write(to: dir.appendingPathComponent("versions-\(n)\(old ? "-old" : "")\(ru ? "-ru" : "").png"))
        }
        func see(_ e: XCUIElement) { for _ in 0..<8 where !e.isHittable { app.swipeUp(velocity: 600) } }
        let gear = app.buttons["list.settings"]
        XCTAssertTrue(gear.waitForExistence(timeout: 20))
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").alerts.buttons["Allow"] // a new app's question about notifications
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        sleep(6) // the list, and the version
        shot("0-list")
        // One from before what the app is made for: a line over the list, a tap shows how, and the chats are there all the same.
        let line = app.buttons["list.oldComputer"]
        XCTAssertEqual(line.exists, old)
        if old {
            line.tap()
            XCTAssertTrue(app.descendants(matching: .any)["update.computer"].waitForExistence(timeout: 3))
            shot("0-list-how")
            line.tap()
        }
        gear.tap()
        sleep(1)
        shot("1-app")

        if env["LUNOKOD_LOOK"] != nil {
            let devices = app.buttons["settings.devices"]
            see(devices)
            shot("2-computer")
            devices.tap()
            sleep(2)
            shot("3-devices")
            return
        }

        // 0.1.0 has no such setting yet: there's nothing to change there.
        if app.switches["settings.pushDone"].exists {
            // The change is made, its answer is lost, the connection breaks.
            let text = app.switches["settings.pushDone"]
            see(text)
            let was = text.value as? String
            FileManager.default.createFile(atPath: dir.appendingPathComponent("ask-lose").path, contents: nil)
            text.switches.firstMatch.tap()
            sleep(5)
            shot("2-lost")
            let ok = app.alerts.buttons["OK"]
            XCTAssertEqual(ok.exists, old, "an old server isn't asked twice, a new one answers the second time")
            if ok.exists { ok.tap() } else { XCTAssertNotEqual(text.value as? String, was) }
        } else { XCTAssertTrue(old) }

        let forget = app.buttons["settings.forget"]
        see(forget)
        shot("3-computer")
        XCTAssertEqual(app.descendants(matching: .any)["update.computer"].exists, old)
    }
}
