import XCTest

/// Without speech recognition on the computer there's no microphone, and it comes once there is (hgm-h4yjjq). The scratch server
/// runs with a HOME of its own that has ~/.local/bin/steno, and no steno.key: TOWER_KEY is where the test puts it (beside the
/// config), TOWER_CHAT a chat to open, TOWER_SHOTS a folder for pictures. The simulator is tied already.
final class NoDictation: XCTestCase {
    func testMicrophone() throws {
        let env = ProcessInfo.processInfo.environment
        guard let key = env["TOWER_KEY"], let chat = env["TOWER_CHAT"] else { throw XCTSkip("needs TOWER_KEY and TOWER_CHAT") }
        try? FileManager.default.removeItem(atPath: key)
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat, "-AppleLanguages", "(ru)"]
        app.launch()
        let ask = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if ask.waitForExistence(timeout: 4) { ask.tap() }
        func shot(_ n: String) {
            guard let d = env["TOWER_SHOTS"] else { return }
            try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: d + "/\(n).png"))
        }
        let mic = app.buttons["composer.mic"], send = app.buttons["composer.send"], field = app.descendants(matching: .any)["composer.field"].firstMatch
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        XCTAssertTrue(mic.waitForNonExistence(timeout: 10))
        shot("mic-none")
        field.tap()
        XCTAssertTrue(send.waitForExistence(timeout: 5))
        field.typeText("Hello")
        sleep(1)
        XCTAssertFalse(mic.exists)
        shot("mic-none-typing")

        // The next launch knows it before the computer says so; then a key comes, and the launch after that has the microphone.
        app.terminate(); app.launch()
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        XCTAssertFalse(mic.exists)
        FileManager.default.createFile(atPath: key, contents: Data("k".utf8))
        app.terminate(); app.launch()
        XCTAssertTrue(mic.waitForExistence(timeout: 10))
        sleep(1)
        shot("mic-there")
    }
}
