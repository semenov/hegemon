import XCTest

/// Sent and the app left at once; sent without a connection, the app closed, begun again: it's there each time, once, and the screen says how it is.
/// `tools/bad-net.sh --screen` runs it with a stand of its own (docs/bad-network.md). BAD_NET: the stand's port. LUNOKOD_SHOTS: a folder for pictures. In Russian.
final class BadNet: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    override func setUp() { continueAfterFailure = false }

    @discardableResult
    private func order(_ what: String) throws -> String {
        let port = try XCTUnwrap(env["BAD_NET"].flatMap(Int.init))
        return try String(contentsOf: XCTUnwrap(URL(string: "http://127.0.0.1:\(port + 9)/" + what)), encoding: .utf8)
    }
    private func heard(_ tag: String, _ seconds: Int) throws -> Int {
        for _ in 0..<seconds * 5 { if try order("heard?text=\(tag)") != "0" { break }; usleep(200_000) }
        sleep(3) // a second one would come by now
        return Int(try order("heard?text=\(tag)")) ?? -1
    }

    @MainActor func testLeft() throws {
        let port = try XCTUnwrap(env["BAD_NET"]), app = XCUIApplication()
        let base = ["-relay", "ws://127.0.0.1:" + port, "-directAsked", "NO", "-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"]
        app.launchArguments = base + ["-pairLink", try order("link")]
        app.launch()
        let gear = app.buttons["list.settings"], later = app.buttons["launch.done"], field = app.descendants(matching: .any)["composer.field"].firstMatch
        for _ in 0..<60 where !gear.exists && !later.exists && !field.exists { usleep(500_000) }
        app.terminate()
        app.launchArguments = base + ["-openChat", "draft:shop"]
        app.launch()
        func send(_ text: String) {
            XCTAssertTrue(field.waitForExistence(timeout: 20))
            field.tap()
            field.typeText(text)
            app.buttons["composer.send"].tap()
        }
        func shot(_ n: String) { if let d = env["LUNOKOD_SHOTS"] { try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: "\(d)/bad-net-\(n).png")) } }
        send("Привет")
        XCTAssertEqual(try heard("Привет".addingPercentEncoding(withAllowedCharacters: .alphanumerics)!, 30), 1)

        // Over a slow way, and Home at once.
        try order("net?way=phone&delay=1500")
        send("S1 leaving")
        XCUIDevice.shared.press(.home)
        XCTAssertEqual(try heard("S1", 25), 1, "left at once")

        // No network: it waits, over a new start too, and goes once there is one.
        app.activate()
        sleep(3)
        try order("net?way=phone&state=refuse")
        send("S2 waiting")
        let waits = app.descendants(matching: .any)["message.waits"].firstMatch
        XCTAssertTrue(waits.waitForExistence(timeout: 30), "it doesn't say that it waits")
        sleep(1)
        shot("waits")
        app.terminate()
        app.launchArguments = base
        app.launch()
        sleep(3)
        XCTAssertEqual(try order("heard?text=S2"), "0")
        try order("net?way=phone")
        let t = Date.now
        XCTAssertEqual(try heard("S2", 20), 1, "after a new start")
        print("S2 there in \(Date.now.timeIntervalSince(t) - 3) s")
    }
}
