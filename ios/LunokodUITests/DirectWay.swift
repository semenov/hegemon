import XCTest

/// Tied and working in one network without the relay, then out of the house and back in the middle of an answer. Beside it runs
/// tools/two-ways.sh <dir> <port>; LUNOKOD_RELAY=ws://127.0.0.1:<port>, LUNOKOD_LINK=<dir>/link.txt, LUNOKOD_SHOTS=<dir>/shots; LUNOKOD_RU=1: in Russian. The app newly installed.
final class DirectWay: XCTestCase {
    private let env = ProcessInfo.processInfo.environment

    private func shot(_ n: String) {
        guard let dir = env["LUNOKOD_SHOTS"] else { return }
        try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: "\(dir)/direct-\(n).png"))
    }

    private func ask(_ what: String) throws {
        let f = try XCTUnwrap(env["LUNOKOD_SHOTS"]) + "/ask-" + what
        FileManager.default.createFile(atPath: f, contents: nil)
        for _ in 0..<50 where FileManager.default.fileExists(atPath: f) { usleep(100_000) }
    }

    private func way(_ app: XCUIApplication) -> String {
        app.buttons["list.settings"].tap()
        let row = app.descendants(matching: .any)["settings.way"].firstMatch
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        for _ in 0..<5 where !row.isHittable { app.swipeUp() }
        sleep(1)
        return row.label
    }

    @MainActor func testWays() throws {
        let link = try String(contentsOfFile: XCTUnwrap(env["LUNOKOD_LINK"]), encoding: .utf8).trimmingCharacters(in: .whitespacesAndNewlines)
        let ru = env["LUNOKOD_RU"] != nil
        let app = XCUIApplication()
        app.launchArguments = ["-relay", try XCTUnwrap(env["LUNOKOD_RELAY"]), "-demoPaste", link] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        XCTAssertTrue(app.buttons["pair.go"].waitForExistence(timeout: 20))
        app.buttons["pair.go"].tap()
        let go = app.buttons["direct.continue"]
        XCTAssertTrue(go.waitForExistence(timeout: 5), "first why")
        sleep(1)
        shot("why")
        go.tap()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 8) { allow.tap() }
        let gear = app.buttons["list.settings"], later = app.buttons["launch.done"]
        for _ in 0..<40 where !gear.exists && !later.exists { usleep(500_000) }
        if later.exists { later.tap() }
        XCTAssertTrue(gear.waitForExistence(timeout: 10), "no relay is needed")
        sleep(2)
        shot("list")
        XCTAssertTrue(way(app).contains(ru ? "Напрямую" : "Directly"))
        shot("settings")

        // An answer of half a minute; meanwhile out of the house, a message from there, and home again.
        try ask("relay-on")
        app.terminate()
        app.launchArguments = Array(app.launchArguments.prefix(2)) + ["-openChat", "draft:shop"] + app.launchArguments.dropFirst(4)
        app.launch()
        let field = app.textFields["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 15))
        sleep(3)
        field.tap()
        field.typeText("first")
        app.buttons["composer.send"].tap()
        sleep(6)
        try ask("away")
        sleep(1)
        field.tap()
        field.typeText("second")
        app.buttons["composer.send"].tap()
        sleep(10)
        shot("away")
        try ask("home")
        sleep(90) // in the same network it's tried once a minute, looked at every 15 s; "going over to the direct way" in probe.log
        shot("home")
    }
}
