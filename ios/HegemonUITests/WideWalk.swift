import XCTest

/// All the main screens of the iPad one after another, for a look at them (docs/mac-ipad.md, Looking through all the screens): nothing is judged but that each opens.
/// Run by tools/stage-wide.sh walk <dir> <way>, on the server of its `serve`. It takes the pictures too (XCUITest's own of landscape are
/// cut): the test asks for one by a file, <shots>/<name>.want.
final class WideWalk: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private let app = XCUIApplication()
    private var way: String { env["TOWER_WALK"] ?? "landscape" }
    private var missing: [String] = []
    private var n = 0

    private func shot(_ name: String) {
        sleep(1)
        n += 1
        let file = env["TOWER_SHOTS"]! + "/" + way + String(format: "-%02d-", n) + name + ".want"
        FileManager.default.createFile(atPath: file, contents: nil)
        for _ in 0..<40 where FileManager.default.fileExists(atPath: file) { usleep(250_000) }
    }
    private func one(_ id: String) -> XCUIElement { app.descendants(matching: .any).matching(identifier: id).firstMatch }
    @discardableResult private func tap(_ id: String, _ wait: TimeInterval = 6) -> Bool {
        let e = one(id)
        guard e.waitForExistence(timeout: wait), e.isHittable else { missing.append(id); print("walk: no \(id)"); return false }
        e.tap()
        return true
    }
    private func launch(_ more: [String]) {
        app.terminate()
        app.launchArguments = ["-relay", env["TOWER_RELAY"] ?? "", "-directAsked", "YES", "-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] + more
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons.matching(NSPredicate(format: "label IN {'Allow', 'Разрешить'}")).firstMatch
        if allow.waitForExistence(timeout: 2) { allow.tap() }
        size()
    }
    /// The window of its own made narrower by its corner (iPadOS 26).
    private func size() {
        let want: CGFloat = way == "half" ? 700 : way == "slim" ? 400 : 0
        let w = app.windows.firstMatch
        guard want > 0, w.waitForExistence(timeout: 10), abs(w.frame.width - want) > 40 else { return }
        let at = w.coordinate(withNormalizedOffset: .init(dx: 1, dy: 1)).withOffset(.init(dx: -6, dy: -6))
        at.press(forDuration: 0.3, thenDragTo: at.withOffset(.init(dx: want - w.frame.width, dy: 0)), withVelocity: .slow, thenHoldForDuration: 0.3)
        sleep(2)
        print("walk: window \(w.frame)")
    }
    private func chat(_ id: String, _ more: [String] = []) {
        launch(["-openChat", id] + more)
        if !one("composer.field").waitForExistence(timeout: 20) { missing.append("composer in " + id) }
        sleep(2)
    }
    private func close() {
        for id in ["sheet.close", "task.back", "tasks.close"] where one(id).exists && one(id).isHittable { one(id).tap(); sleep(1); return }
        app.windows.firstMatch.coordinate(withNormalizedOffset: .init(dx: 0.5, dy: 0.06)).tap()
        sleep(1)
    }

    func testWalk() throws {
        try XCTSkipIf(env["TOWER_WALK"] == nil, "run by tools/stage-wide.sh")
        XCUIDevice.shared.orientation = way == "portrait" ? .portrait : .landscapeLeft
        defer { XCUIDevice.shared.orientation = .portrait }
        if let link = env["TOWER_LINK"] { launch(["-pairLink", link]); sleep(12); shot("paired") }
        launch(["-startAtList", "YES"])
        sleep(5); shot("home")
        if tap("list.settings") { shot("settings"); app.swipeUp(); shot("settings-end"); close() }
        if tap("list.agents") || tap("home.entry", 1) { sleep(2); shot("usage"); app.swipeUp(); shot("usage-below")
            app.swipeDown(); if tap("agent.Claude") { shot("usage-agent"); close() }; close() }
        if tap("list.inbox") { sleep(1); shot("inbox")
            if tap("inbox.row") { shot("entry"); app.swipeUp(); shot("entry-end"); close() }; close() }
        if tap("today.all") || tap("today.Done", 1) { sleep(1); shot("all-tasks"); close() }
        if tap("today.feed", 2) { shot("feed"); close() }
        if tap("list.new") { shot("new"); close() }
        if tap("list.search", 2) { sleep(1); app.typeText("сад"); sleep(1); shot("search") }

        let booster = "ffffffff-4444-4222-8333-444444444444"
        chat(booster, ["-tasksColumnAway", "NO"]); shot("chat")
        if !one("tasks.column").exists, tap("tasks.open") { shot("tasks") }
        if tap("task.row") { shot("task"); app.swipeUp(); shot("task-below"); if tap("task.menu") { shot("task-menu"); app.windows.firstMatch.coordinate(withNormalizedOffset: .init(dx: 0.5, dy: 0.9)).tap(); sleep(1) }; close() }
        if one("tasks.close").exists { close() }
        if tap("chat.menu") { shot("limits"); close() }
        if tap("chat.title") { shot("session"); close() }
        if tap("composer.model") { shot("model"); close() }
        if tap("composer.plus") { sleep(1); shot("attach"); close() }
        if tap("files.open", 2) { sleep(1); shot("files"); close() }

        chat("dddddddd-1111-4222-8333-444444444444"); shot("chat-question")
        chat("dddddddd-4444-4222-8333-444444444444"); shot("chat-notice")
        chat("eeeeeeee-2222-4222-8333-444444444444"); shot("general")
        // Written, sent and answered (the stand-in for Claude), then a dictation out of a file.
        chat("dddddddd-2222-4222-8333-444444444444"); shot("chat-short")
        if tap("composer.field") {
            sleep(1); app.typeText("Первая строка сообщения, довольно длинная, чтобы она перешла на вторую и показала, как растёт поле под текстом, пока его пишут.")
            shot("typing")
            tap("composer.send"); sleep(1); shot("sent"); sleep(7); shot("answered")
        }
        if let wav = env["TOWER_WAV"] {
            chat("dddddddd-2222-4222-8333-444444444444", ["-demoDictateFile", wav])
            if tap("composer.mic") { sleep(6); shot("dictating"); tap("composer.mic"); sleep(5); shot("dictated") }
        }
        print("walk: missing \(missing)")
    }
}
