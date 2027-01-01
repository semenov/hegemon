import XCTest

#if !targetEnvironment(macCatalyst) // the phone only: pushes and the home screen

/// Notifications, with pushes sent by the shell (`xcrun simctl push`) when this writes
/// push-<step> into LUNOKOD_SHOTS: (a) the open chat's own push doesn't show, (b) another chat's
/// does, (c) from the home screen, tapping one opens its chat.
final class PushTap: XCTestCase {
    func testPush() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"], let dir = env["LUNOKOD_SHOTS"] else { throw XCTSkip("LUNOKOD_CHAT, LUNOKOD_SHOTS") }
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
    /// LUNOKOD_ONLY=<case,case>: only those.
    func testOver() throws {
        let env = ProcessInfo.processInfo.environment
        guard let dir = env["LUNOKOD_SHOTS"] else { throw XCTSkip("LUNOKOD_SHOTS") }
        continueAfterFailure = true
        let board = XCUIApplication(bundleIdentifier: "com.apple.springboard"), app = XCUIApplication()
        let only = env["LUNOKOD_ONLY"].map { $0.split(separator: ",").map(String.init) }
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
        // A screen is just coming or going as the banner is tapped: a test's own taps wait until all is still, so the app does it (-demoMidway).
        for way in ["open", "leave"] {
            for ms in [30, 150, 350] where only?.contains("midway") != false {
                name = "midway-\(way)-\(ms)"
                launch(["-demoMidway", "\(Self.steno),\(Self.garden),\(ms),\(way)"])
                sleep(way == "open" ? 4 : 6)
                on("garden")
            }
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
        guard let link = env["LUNOKOD_PAIR_LINK"], let dir = env["LUNOKOD_SHOTS"] else { throw XCTSkip("LUNOKOD_PAIR_LINK, LUNOKOD_SHOTS") }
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

    /// Opens a notification on the lock screen, where a long press does nothing here: to the left, then "View". False: no such button.
    private func look(_ note: XCUIElement, _ springboard: XCUIApplication, _ button: String) -> Bool {
        let f = note.frame, c = springboard.coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: f.midX, dy: f.midY))
        c.press(forDuration: 0.1, thenDragTo: c.withOffset(CGVector(dx: -120, dy: 0)))
        let view = springboard.buttons["View"].firstMatch
        guard view.waitForExistence(timeout: 3) else { return false }
        view.tap()
        return springboard.buttons[button].firstMatch.waitForExistence(timeout: 5)
    }

    /// Answers from notifications, the app closed, and the work on the lock screen: `tools/push-check.sh <key> <team> answer`.
    func testAnswer() throws {
        let env = ProcessInfo.processInfo.environment
        guard let link = env["LUNOKOD_PAIR_LINK"], let dir = env["LUNOKOD_SHOTS"] else { throw XCTSkip("LUNOKOD_PAIR_LINK, LUNOKOD_SHOTS") }
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        let app = XCUIApplication()
        func step(_ name: String) { FileManager.default.createFile(atPath: dir + "/push-" + name, contents: nil) }
        func shot(_ name: String) { try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir + "/" + name + ".png")) }
        func got(_ what: String, within s: Int) -> String? {
            for _ in 0..<s {
                if let t = try? String(contentsOfFile: dir + "/got-" + what, encoding: .utf8) { return t.trimmingCharacters(in: .whitespacesAndNewlines) }
                sleep(1)
            }
            return nil
        }
        func note(_ text: String) -> XCUIElement { springboard.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", text)).firstMatch }
        func lock() { XCUIDevice.shared.perform(NSSelectorFromString("pressLockButton")) }

        app.launchArguments = ["-pairLink", link]
        app.launch()
        let allow = springboard.buttons["Allow"]
        if allow.waitForExistence(timeout: 20) { allow.tap() }
        sleep(12) // Apple gives the tokens, the computer hears of them
        step("work")
        sleep(12)
        XCUIDevice.shared.press(.home)
        sleep(3)
        shot("island")
        app.terminate()

        step("ask1")
        let first = note("Which color for the roof")
        XCTAssertTrue(first.waitForExistence(timeout: 40), "no notification of the question")
        first.press(forDuration: 1.5)
        let blue = springboard.buttons["Blue"]
        XCTAssertTrue(blue.waitForExistence(timeout: 8), "no buttons")
        shot("buttons")
        blue.tap()
        XCTAssertEqual(got("Blue", within: 120), "1", "the answer didn't come, or came twice")
        XCTAssertNotEqual(app.state, .runningForeground)
        sleep(4) // it looks after the lock screen too
        app.terminate()

        lock()
        sleep(2)
        step("ask2")
        let second = note("Which color for the door")
        XCTAssertTrue(second.waitForExistence(timeout: 40), "no notification on the lock screen")
        sleep(1)
        shot("locked")
        XCTAssertFalse(note("Which color for the roof").exists, "what's answered still stands on the lock screen")
        step("off")
        sleep(4)
        let white = springboard.buttons["White"]
        for n in 0..<6 where !white.exists { // a screen gone dark takes no touches: the button lights it, or puts it out if it wasn't
            if n > 0 { lock(); sleep(1) }
            _ = look(second, springboard, "White")
        }
        shot("locked-buttons")
        XCTAssertTrue(white.exists, "no buttons on the lock screen")
        white.tap()
        let waits = springboard.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR label CONTAINS %@", "Not sent yet", "Ещё не отправлено")).firstMatch // the simulator may be in Russian
        XCTAssertTrue(waits.waitForExistence(timeout: 60), "it isn't said that the answer waits")
        shot("waits")
        step("on")
        XCTAssertEqual(got("White", within: 240), "1", "the answer didn't go by itself, or went twice")
        sleep(5)
        shot("after")
    }

    /// The widget put on the home screen, for a look at it: after testAnswer, which leaves the app something to show.
    func testWidget() throws {
        guard let dir = ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] else { throw XCTSkip("LUNOKOD_SHOTS") }
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        func shot(_ name: String) { try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir + "/" + name + ".png")) }
        XCUIApplication().launch() // unlocks the phone
        sleep(2)
        XCUIDevice.shared.press(.home)
        sleep(2)
        springboard.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.62)).press(forDuration: 2.5)
        let edit = springboard.buttons["Edit"]
        XCTAssertTrue(edit.waitForExistence(timeout: 8))
        edit.tap()
        let add = springboard.buttons["Add Widget"]
        XCTAssertTrue(add.waitForExistence(timeout: 5))
        add.tap()
        let search = springboard.searchFields.firstMatch
        XCTAssertTrue(search.waitForExistence(timeout: 10))
        search.tap()
        search.typeText("Lunokod")
        sleep(3)
        shot("widget-search")
        springboard.descendants(matching: .any).matching(NSPredicate(format: "label == 'Lunokod' AND elementType IN {9, 75, 48}")).allElementsBoundByIndex.last?.tap()
        sleep(3)
        shot("widget-small")
        springboard.swipeLeft()
        sleep(2)
        shot("widget-medium")
        springboard.buttons.matching(NSPredicate(format: "label CONTAINS 'Add Widget'")).firstMatch.tap()
        sleep(3)
        XCUIDevice.shared.press(.home)
        sleep(3)
        shot("widget-home")
    }
}
#endif
