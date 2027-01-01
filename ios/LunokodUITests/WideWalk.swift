import XCTest

/// All the main screens of the iPad one after another, for a look at them (docs/mac-ipad.md, Looking through all the screens): nothing is judged but that each opens.
/// Run by tools/stage-wide.sh walk <dir> <way>, on the server of its `serve`. It takes the pictures too (XCUITest's own of landscape are
/// cut): the test asks for one by a file, <shots>/<name>.want.
final class WideWalk: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private let app = XCUIApplication()
    private var way: String { env["LUNOKOD_WALK"] ?? "landscape" }
    private var lang: String { env["LUNOKOD_LANG"] ?? "ru" }
    private var missing: [String] = []
    private var n = 0

    private func shot(_ name: String) {
        sleep(1)
        n += 1
        let file = env["LUNOKOD_SHOTS"]! + "/" + way + (lang == "ru" ? "" : "-" + lang) + String(format: "-%02d-", n) + name + ".want"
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
        app.launchArguments = ["-relay", env["LUNOKOD_RELAY"] ?? "", "-directAsked", "YES", "-AppleLanguages", "(\(lang))", "-AppleLocale", lang] + more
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
        let back = app.navigationBars.buttons.matching(identifier: "BackButton").allElementsBoundByIndex.last { $0.isHittable }
        if let back { back.tap() } else { app.windows.firstMatch.coordinate(withNormalizedOffset: .init(dx: 0.5, dy: 0.06)).tap() }
        sleep(1)
    }

    override func setUpWithError() throws {
        try XCTSkipIf(env["LUNOKOD_WALK"] == nil, "run by tools/stage-wide.sh")
        XCUIDevice.shared.orientation = way == "portrait" ? .portrait : .landscapeLeft
    }
    override func tearDown() {
        if env["LUNOKOD_WALK"] != nil { print("walk: missing \(missing)") }
        XCUIDevice.shared.orientation = .portrait
    }

    func testPair() throws {
        guard let link = env["LUNOKOD_LINK"] else { throw XCTSkip("LUNOKOD_LINK") }
        launch(["-pairLink", link])
        XCTAssertTrue(one("list.settings").waitForExistence(timeout: 40))
        sleep(6) // tied to another server before: it goes over to this one
    }

    func testList() {
        launch(["-startAtList", "YES"])
        sleep(5); shot("home")
        if tap("list.settings") { shot("settings"); app.swipeUp(); shot("settings-end"); close() }
        if tap("list.agents") || tap("home.entry", 1) { sleep(2); shot("usage"); app.swipeUp(); shot("usage-below")
            app.swipeDown(); if tap("agent.Claude") { shot("usage-agent"); close() }; close() }
        if tap("list.inbox") { sleep(1); shot("inbox")
            if tap("inbox.row") { shot("entry"); app.swipeUp(); shot("entry-end"); close() }; close() }
        if tap("today.all") || tap("today.Done", 1) { sleep(1); shot("all-tasks"); close() }
        if tap("today.feed", 2) { shot("feed"); close() }
    }

    func testFind() {
        launch(["-startAtList", "YES"])
        if tap("list.new", 20) { shot("new"); close() }
        if tap("list.search", 2) { sleep(1); app.typeText("сад"); sleep(1); shot("search") }
    }

    func testChat() {
        let booster = "ffffffff-4444-4222-8333-444444444444"
        chat(booster, ["-tasksColumnAway", "NO"]); shot("chat")
        if !one("tasks.column").exists, tap("tasks.open") { shot("tasks") }
        if tap("task.row") { shot("task"); app.swipeUp(); shot("task-below"); if tap("task.menu") { shot("task-menu"); app.windows.firstMatch.coordinate(withNormalizedOffset: .init(dx: 0.5, dy: 0.7)).tap(); sleep(1) }; close() }
        if one("tasks.close").exists { close() }
        if tap("chat.menu") { shot("limits"); close() }
        if tap("chat.title") { shot("session"); close() }
        if tap("composer.model") { shot("model"); close() }
        if tap("composer.plus") { sleep(1); shot("attach"); close() }
        if tap("files.open", 2) { sleep(1); shot("files"); close() }
    }

    func testChats() {
        chat("dddddddd-1111-4222-8333-444444444444"); shot("chat-question")
        chat("dddddddd-4444-4222-8333-444444444444"); shot("chat-notice")
        chat("eeeeeeee-2222-4222-8333-444444444444"); shot("general")
        for n in [5, 7] { chat("dddddddd-\(n)\(n)\(n)\(n)-4222-8333-444444444444"); shot("chat-pictures")
            if n == 5, tap("question.picture") { sleep(1); shot("picture"); tap("viewer.close") } }
    }

    func testSend() {
        // Written, sent and answered (the stand-in for Claude), then a dictation out of a file.
        chat("dddddddd-2222-4222-8333-444444444444"); shot("chat-short")
        if tap("composer.field") {
            sleep(1); app.typeText("Первая строка сообщения, довольно длинная, чтобы она перешла на вторую и показала, как растёт поле под текстом, пока его пишут.")
            shot("typing")
            tap("composer.send"); sleep(1); shot("sent"); sleep(7); shot("answered")
        }
        if let wav = env["LUNOKOD_WAV"] {
            chat("dddddddd-2222-4222-8333-444444444444", ["-demoDictateFile", wav])
            if tap("composer.mic") { sleep(6); shot("dictating"); tap("composer.mic"); sleep(5); shot("dictated") }
        }
    }

    /// Files, changes, links to a file's line, search in a chat, a project's site: the server of `serve <dir> more`.
    func testLinks() {
        chat("aaaaaaa8-1111-4222-8333-444444444444"); shot("links")
        for (i, words) in ["строка в большом файле", "несколько строк", "заметки", "их строка"].enumerated() {
            let l = app.links[words].firstMatch
            guard l.waitForExistence(timeout: 5) else { missing.append(words); continue }
            l.tap()
            // A big text isn't asked about: XCTest reads all of it.
            sleep(5); shot("line\(i)")
            if way == "portrait" || way == "landscape" { app.windows.firstMatch.coordinate(withNormalizedOffset: .init(dx: 0.5, dy: 0.01)).tap() } else { app.swipeDown() }
            sleep(1)
            if one("doc.close").exists { one("doc.close").tap(); sleep(1) }
        }
    }

    func testChanges() {
        launch(["-openChat", "aaaaaaa7-1111-4222-8333-444444444444", "-demoTask", "aaaaaaa7-1111-4222-8333-444444444444/T-hgm-chng22"])
        if tap("task.changes", 20) { sleep(2); shot("changes")
            if tap("file:Sources/Garden/Garden.swift") { sleep(3); shot("change") } }
        launch(["-demoFiles", "lunokod"]); sleep(4); shot("tree")
        if tap("file:README.md", 10) { sleep(3); shot("file") }
    }

    func testPlace() {
        chat("cccccccc-5555-4222-8333-444444444444")
        if tap("chat.title"), tap("session.search") { sleep(1); app.typeText("бирюзовый"); sleep(3); shot("found")
            if tap("chatsearch.found") { sleep(3); shot("place") } }
    }

    func testSites() {
        chat("aaaaaaa9-1111-4222-8333-444444444444"); shot("sites")
        for words in ["магазин", "страница"] {
            let l = app.links[words].firstMatch
            guard l.waitForExistence(timeout: 5) else { missing.append(words); continue }
            l.tap(); sleep(8); shot("site-" + (words == "магазин" ? "vite" : "page")); tap("site.close"); sleep(1)
        }
    }
}
