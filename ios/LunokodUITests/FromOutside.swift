import XCTest

/// What comes from outside: a link that connects to a computer, and pictures from the internet in an answer (docs/testing.md, "From outside").
/// LUNOKOD_LINK=<a fresh link of the scratch server>, LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1: in Russian.
final class FromOutside: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private var ru: Bool { env["LUNOKOD_RU"] != nil }
    private var app = XCUIApplication()

    private func start(_ more: [String] = []) {
        app.launchArguments = (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []) + more
        app.launch()
    }

    private func shot(_ n: String) {
        guard let dir = env["LUNOKOD_SHOTS"] else { return }
        sleep(1)
        try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("outside-" + n + (ru ? "-ru" : "") + ".png"))
    }

    private func open(_ link: String) { app.open(URL(string: link)!) }
    private var yes: XCUIElement { app.alerts.buttons[ru ? "Подключить" : "Connect"] }
    private var no: XCUIElement { app.alerts.buttons[ru ? "Отмена" : "Cancel"] }

    /// A link with one of its values changed.
    private func with(_ link: String, _ name: String, _ value: String) -> String {
        var c = URLComponents(string: link)!
        c.queryItems = c.queryItems!.map { $0.name == name ? URLQueryItem(name: name, value: value) : $0 }
        return c.string!
    }

    /// The app is connected to the scratch server, on ws://127.0.0.1. Ends with it connected by way of ws://localhost.
    func testLinks() throws {
        let link = try XCTUnwrap(env["LUNOKOD_LINK"])
        let port = URLComponents(string: URLComponents(string: link)!.queryItems!.first { $0.name == "relay" }!.value!)!.port!
        start(["-relay", "ws://127.0.0.1:\(port)"])
        XCTAssertTrue(app.buttons["list.settings"].waitForExistence(timeout: 20))
        sleep(4)
        // Not links at all: another machine without encryption, more than an address, an ID that isn't one.
        for bad in [with(link, "relay", "ws://192.168.1.5:80"), with(link, "relay", "wss://lunokod.semenov.ai/x"), with(link, "relay", "wss://a@evil.example"),
                    with(link, "relay", "https://evil.example"), with(link, "mac", String(repeating: "/", count: 32))] {
            open(bad)
            XCTAssertFalse(yes.waitForExistence(timeout: 2), bad)
        }
        open(with(link, "key", String(repeating: "A", count: 43)))
        XCTAssertTrue(yes.waitForExistence(timeout: 10))
        shot("key")
        no.tap()
        open(with(with(with(link, "relay", "wss://evil.example"), "mac", "0123456789abcdef0123456789abcdef"), "name", "Office"))
        XCTAssertTrue(yes.waitForExistence(timeout: 10))
        shot("server")
        no.tap()
        open(with(link, "relay", "wss://evil.example"))
        XCTAssertTrue(yes.waitForExistence(timeout: 10))
        shot("known-server")
        no.tap()
        open(link) // the same as ever
        XCTAssertTrue(yes.waitForExistence(timeout: 10))
        shot("same")
        no.tap()
        open(with(link, "relay", "ws://localhost:\(port)"))
        XCTAssertTrue(yes.waitForExistence(timeout: 10))
        yes.tap()
        XCTAssertTrue(yes.waitForNonExistence(timeout: 15))
        sleep(4)
        XCTAssertFalse(app.alerts.firstMatch.exists)
        XCTAssertFalse(app.descendants(matching: .any)["offline.note"].firstMatch.exists)
        shot("connected")
    }

    /// The app is new. Through our own server (-relay says which that is) a link connects at once, as the camera on the QR code does; LUNOKOD_ASKS=1: through another it asks first.
    func testFirst() throws {
        let link = try XCTUnwrap(env["LUNOKOD_LINK"])
        let asks = env["LUNOKOD_ASKS"] != nil
        let relay = URLComponents(string: link)!.queryItems!.first { $0.name == "relay" }!.value!
        start(asks ? [] : ["-relay", relay])
        XCTAssertTrue(app.buttons["pair.scan"].waitForExistence(timeout: 20))
        open(link)
        if asks {
            XCTAssertTrue(yes.waitForExistence(timeout: 10))
            shot("first")
            yes.tap()
        }
        let direct = app.buttons["direct.continue"] // the local network, asked about once, before it connects
        if direct.waitForExistence(timeout: 8) { direct.tap() }
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        for _ in 0..<2 where allow.waitForExistence(timeout: 8) { allow.tap() } // that network, notifications
        XCTAssertFalse(app.alerts.firstMatch.exists)
        let done = app.buttons["launch.done"], gear = app.buttons["list.settings"] // with no agent there, and with one
        for _ in 0..<40 where !done.exists && !gear.exists { usleep(500_000) }
        XCTAssertTrue(done.exists || gear.exists)
    }

    /// The chat of tools/stage-web.py, which writes what it was asked for into LUNOKOD_SHOTS/asked.txt.
    func testPictures() throws {
        let dir = try XCTUnwrap(env["LUNOKOD_SHOTS"])
        let asked = { ((try? String(contentsOfFile: dir + "/asked.txt", encoding: .utf8)) ?? "").split(separator: "\n").map(String.init) }
        start(["-openChat", "eeeeeeee-1111-4222-8333-444444444444"])
        let web = app.buttons.matching(identifier: "answer.web")
        XCTAssertTrue(web.firstMatch.waitForExistence(timeout: 20))
        sleep(4)
        XCTAssertEqual(app.buttons.matching(identifier: "answer.picture").count, 1, "the computer's own is there at once")
        XCTAssertEqual(asked(), [], "asked for without a tap")
        XCTAssertEqual(web.count, 5)
        shot("pictures")
        func tap(_ name: String) { app.buttons.matching(NSPredicate(format: "identifier == 'answer.web' AND label CONTAINS %@", name)).firstMatch.tap() }
        for n in ["Endless", "Huge", "Page", "Small"] { tap(n); sleep(n == "Endless" ? 6 : 3) }
        shot("pictures-after")
        XCTAssertEqual(asked(), ["/endless.png", "/huge.png", "/page.png", "/small.png"])
        XCTAssertEqual(app.buttons.matching(identifier: "answer.picture").count, 2)
        XCTAssertEqual(web.count, 1)
    }
}
