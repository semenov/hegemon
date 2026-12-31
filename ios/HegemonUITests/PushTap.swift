import XCTest

#if !targetEnvironment(macCatalyst) // the phone only: pushes and the home screen

/// Notifications, with pushes sent by the shell (`xcrun simctl push`) when this writes
/// push-<step> into TOWER_SHOTS: (a) the open chat's own push doesn't show, (b) another chat's
/// does, (c) from the home screen, tapping one opens its chat.
final class PushTap: XCTestCase {
    func testPush() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"], let dir = env["TOWER_SHOTS"] else { throw XCTSkip("TOWER_CHAT, TOWER_SHOTS") }
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let allow = springboard.buttons["Allow"]
        if allow.waitForExistence(timeout: 5) { allow.tap() }
        XCTAssertTrue(app.buttons["composer.plus"].waitForExistence(timeout: 15))
        func step(_ name: String) {
            FileManager.default.createFile(atPath: dir + "/push-" + name, contents: nil)
        }
        func shot(_ name: String) {
            try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir + "/" + name + ".png"))
        }
        func banner(_ text: String) -> XCUIElement {
            springboard.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", text)).firstMatch
        }

        step("a")
        XCTAssertFalse(banner("Same chat").waitForExistence(timeout: 6), "the open chat's push showed")
        shot("push-a")

        step("b")
        XCTAssertTrue(banner("Other chat").waitForExistence(timeout: 10), "another chat's push didn't show")
        shot("push-b")
        sleep(6) // the banner goes away

        app.navigationBars.buttons.firstMatch.tap() // back to the list
        sleep(1)
        XCUIDevice.shared.press(.home)
        sleep(2)
        step("c")
        let b = banner("From home")
        XCTAssertTrue(b.waitForExistence(timeout: 10), "no banner on the home screen")
        shot("push-c")
        b.tap()
        XCTAssertTrue(app.wait(for: .runningForeground, timeout: 5))
        XCTAssertTrue(app.buttons["composer.plus"].waitForExistence(timeout: 10), "the chat didn't open")
        sleep(1)
        shot("push-c-opened")
    }

    private static let atlas = "dddddddd-1111-4222-8333-444444444444", garden = "dddddddd-2222-4222-8333-444444444444"
    private static let steno = "dddddddd-3333-4222-8333-444444444444", topic = "01bbbbbb-1111-4222-8333-444444444444"

    /// A tap in the open app leads there whatever is on the screen; `tools/push-tap.sh` beside it sends what this asks for.
    /// TOWER_ONLY=<case,case>: only those.
    func testOver() throws {
        let env = ProcessInfo.processInfo.environment
        guard let dir = env["TOWER_SHOTS"] else { throw XCTSkip("TOWER_SHOTS") }
        continueAfterFailure = true
        let board = XCUIApplication(bundleIdentifier: "com.apple.springboard"), app = XCUIApplication()
        let only = env["TOWER_ONLY"].map { $0.split(separator: ",").map(String.init) }
        var sent = 0, name = ""
        func shot(_ s: String) { try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: "\(dir)/over-\(s).png")) }
        func launch(_ args: [String]) {
            app.launchArguments = args + ["-directAsked", "YES", "-AppleLanguages", "(en)"]
            app.launch()
            let allow = board.buttons["Allow"]
            if sent == 0, allow.waitForExistence(timeout: 4) { allow.tap(); app.launch() }
        }
        /// The banner of a new notification.
        func push(_ about: [String: String]) -> XCUIElement {
            sent += 1
            let title = "Note number \(sent)."
            var d: [String: Any] = about
            d["aps"] = ["alert": ["title": title, "body": "Done"]]
            let f = URL(fileURLWithPath: "\(dir)/push-\(sent).json")
            try? JSONSerialization.data(withJSONObject: d).write(to: f, options: .atomic)
            let b = board.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", title)).firstMatch
            XCTAssertTrue(b.waitForExistence(timeout: 12), "\(name): no banner")
            return b
        }
        func on(_ chat: String) {
            let t = app.buttons["chat.title"].firstMatch
            let there = NSPredicate { _, _ in t.exists && t.label.contains(chat) && t.isHittable && app.buttons["composer.plus"].firstMatch.isHittable }
            let r = XCTWaiter.wait(for: [XCTNSPredicateExpectation(predicate: there, object: nil)], timeout: 8)
            shot(name)
            XCTAssertEqual(r, .completed, "\(name): \(chat) isn't on the screen")
        }
        func page(_ id: String) {
            let p = app.descendants(matching: .any)[id].firstMatch
            let there = p.waitForExistence(timeout: 8)
            sleep(1); shot(name)
            XCTAssertTrue(there && p.isHittable, "\(name): \(id) isn't on the screen")
        }
        func tap(_ id: String) {
            let b = app.descendants(matching: .any)[id].firstMatch
            XCTAssertTrue(b.waitForExistence(timeout: 12), "\(name): no \(id)")
            b.tap(); sleep(1)
        }
        /// A case: `open` puts something on atlas's screen (or the list's).
        func with(_ n: String, list: Bool = false, _ body: () -> Void) {
            if let only, !only.contains(n) { return }
            name = n
            launch(list ? [] : ["-openChat", Self.atlas])
            XCTAssertTrue(app.descendants(matching: .any)[list ? "list.settings" : "composer.plus"].firstMatch.waitForExistence(timeout: 20), n)
            sleep(2)
            body()
        }
        let garden = ["chat": Self.garden], task = ["chat": Self.garden, "task": "T-b3wait"], entry = ["chat": Self.garden, "entry": "q/\(Self.garden)/b2"]

        with("plain") { push(garden).tap(); on("garden"); push(["chat": Self.steno]).tap(); on("steno") }
        with("keyboard") {
            tap("composer.field"); app.typeText("not sent yet")
            let typed = app.descendants(matching: .any)["composer.field"].firstMatch.value as? String // with what an earlier run left
            push(garden).tap(); on("garden")
            push(["chat": Self.atlas]).tap(); on("atlas")
            XCTAssertEqual(app.descendants(matching: .any)["composer.field"].firstMatch.value as? String, typed, "what was typed is gone")
        }
        with("picture") { tap("answer.picture"); push(garden).tap(); on("garden") }
        with("document") { app.links["the notes"].firstMatch.tap(); _ = app.buttons["doc.close"].waitForExistence(timeout: 10); push(garden).tap(); on("garden") }
        with("panel") { tap("chat.title"); push(garden).tap(); on("garden") }
        with("attach") { tap("composer.plus"); push(garden).tap(); on("garden") }
        with("page") {
            push(task).tap(); page("task.menu")
            push(["chat": Self.steno]).tap(); on("steno")
        }
        with("entry") {
            push(entry).tap(); page("entry.page")
            push(garden).tap(); on("garden")
        }
        with("own") { tap("answer.picture"); push(task).tap(); page("task.menu"); push(["chat": Self.atlas]).tap(); on("atlas") }
        with("held") {
            app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", "Show me the map", "Show me the map")).allElementsBoundByIndex.last?.press(forDuration: 1.2); sleep(1); shot("held-before")
            push(garden).tap(); on("garden")
        }
        with("settings", list: true) {
            tap("list.settings"); push(garden).tap(); on("garden")
            app.navigationBars.buttons.firstMatch.tap(); sleep(2); shot("settings-back")
            XCTAssertTrue(app.descendants(matching: .any)["list.settings"].firstMatch.isHittable, "the settings came again")
            tap("list.settings")
            XCTAssertTrue(app.descendants(matching: .any)["settings.agents"].firstMatch.waitForExistence(timeout: 5), "the settings don't open any more")
        }
        with("settingsTask", list: true) { tap("list.settings"); push(task).tap(); page("task.menu") }
        with("again") {
            for _ in 0..<2 {
                push(garden).tap(); on("garden")
                app.navigationBars.buttons.firstMatch.tap(); sleep(1)
            }
        }
        with("taskAgain") {
            for _ in 0..<2 {
                push(task).tap(); page("task.menu")
                app.navigationBars.buttons.firstMatch.tap(); sleep(1)
            }
        }
        with("moving", list: true) { // the list is still going away as the banner is tapped
            app.swipeUp()
            let b = push(garden).coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5))
            app.buttons["row.steno"].firstMatch.tap(); b.tap(); on("garden")
        }
        with("leaving") { // and as the chat is
            let b = push(garden).coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5))
            app.navigationBars.buttons.firstMatch.tap(); b.tap(); on("garden")
        }
        with("closing") { // a panel is
            tap("chat.title")
            let b = push(garden).coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5))
            app.swipeDown(velocity: .fast); b.tap(); on("garden")
        }
        with("topic") { push(["chat": Self.topic]).tap(); on("router") }
        with("startTopic") { app.terminate(); push(["chat": Self.topic]).tap(); on("router") }
        with("start") { app.terminate(); push(garden).tap(); on("garden") }
        with("startTask") { app.terminate(); push(task).tap(); page("task.menu") }
    }

    /// A real one, through a relay with Apple's key, decrypted on the way (docs/testing.md): tools/push-check.sh sends
    /// what this waits for. The app isn't running when they come.
    func testReal() throws {
        let env = ProcessInfo.processInfo.environment
        guard let link = env["TOWER_PAIR_LINK"], let dir = env["TOWER_SHOTS"] else { throw XCTSkip("TOWER_PAIR_LINK, TOWER_SHOTS") }
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        let app = XCUIApplication()
        app.launchArguments = ["-pairLink", link]
        app.launch()
        let allow = springboard.buttons["Allow"]
        if allow.waitForExistence(timeout: 20) { allow.tap() }
        sleep(12) // Apple gives the token, the computer hears of it
        app.terminate()
        for (step, text) in [("real", "Read only here"), ("sealed", "New message"), ("tap", "Tap here")] {
            FileManager.default.createFile(atPath: dir + "/push-" + step, contents: nil)
            let banner = springboard.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", text)).firstMatch
            let came = banner.waitForExistence(timeout: 40)
            sleep(1) // it slides in
            try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir + "/" + step + ".png"))
            XCTAssertTrue(came, "\(step): no banner with \(text)")
            XCTAssertEqual(app.state, .notRunning)
            if step == "tap" { banner.tap(); break }
            sleep(7) // the banner goes away
        }
        XCTAssertTrue(app.staticTexts["The chat of the push"].waitForExistence(timeout: 20) || app.textViews["The chat of the push"].exists, "the chat didn't open")
        try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir + "/tapped.png"))
    }
}
#endif
