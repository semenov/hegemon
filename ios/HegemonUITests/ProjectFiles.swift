import XCTest

/// A project's files (docs/files.md, Trying it): the server of tools/stage-files.py. TOWER_CHAT=<the chat of "hegemon">, TOWER_SHOTS=<dir>, TOWER_RU=1.
final class ProjectFiles: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private var app: XCUIApplication!

    private func start(_ chat: String) {
        app = XCUIApplication()
        app.launchArguments = ["-openChat", chat] + (env["TOWER_RU"] == nil ? [] : ["-AppleLanguages", "(ru)"])
        app.launch()
        let ask = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons.matching(NSPredicate(format: "label BEGINSWITH 'Don'")).firstMatch
        if ask.waitForExistence(timeout: 3) { ask.tap() }
    }

    private func shot(_ n: String) {
        guard let dir = env["TOWER_SHOTS"] else { return }
        sleep(1)
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("files-" + n + ".png"))
    }

    private func row(_ path: String) -> XCUIElement { app.buttons["file:" + path] }

    private func tap(_ path: String, file: StaticString = #filePath, line: UInt = #line) {
        let r = row(path)
        for _ in 0..<14 {
            if r.waitForExistence(timeout: 3), r.isHittable { break }
            app.swipeUp(velocity: .slow)
        }
        XCTAssertTrue(r.isHittable, path, file: file, line: line)
        r.tap()
    }

    /// "backend", left open by testChanges: 200 rows.
    private func fold() {
        let inside = app.buttons.matching(NSPredicate(format: "identifier BEGINSWITH 'file:backend/'")).firstMatch
        if inside.waitForExistence(timeout: 4) { row("backend").tap(); sleep(1) }
    }

    private func back() { app.navigationBars.buttons.element(boundBy: 0).tap(); sleep(1) }

    /// The tree: opened, remembered; what git says; a file of each kind.
    func testTree() throws {
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT") }
        start(chat)
        let open = app.buttons["files.open"]
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        shot("0-chat")
        open.tap()
        XCTAssertTrue(row("backend").waitForExistence(timeout: 15))
        XCTAssertTrue(app.buttons["files.changes"].waitForExistence(timeout: 10))
        XCTAssertFalse(row(".git").exists)
        fold()
        shot("1-top")
        tap("samples")
        XCTAssertTrue(row("samples/big.go").waitForExistence(timeout: 10))
        shot("2-open")
        for (n, f) in ["page.html", "run.sh", "conf.toml", "deploy.yaml", "model.py", "lib.rs", "view.tsx", "query.sql", "data.bin", "big.go"].enumerated() {
            tap("samples/" + f)
            XCTAssertTrue(app.descendants(matching: .any)[f == "data.bin" ? "file.look" : "file.text"].firstMatch.waitForExistence(timeout: 15), f)
            shot("3\(n)-" + f)
            back()
        }
        app.terminate()
        start(chat)
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        open.tap()
        tap("samples") // it was open: closes
        XCTAssertTrue(row("samples/big.go").waitForNonExistence(timeout: 5))
    }

    /// A long file, and one that changes while it's read. TOWER_PROJECT=<the folder of "hegemon">. The app's probe.log has how fast it goes.
    func testBig() throws {
        guard let chat = env["TOWER_CHAT"], let project = env["TOWER_PROJECT"] else { throw XCTSkip("TOWER_PROJECT") }
        start(chat)
        app.buttons["files.open"].tap()
        XCTAssertTrue(row("samples").waitForExistence(timeout: 15))
        if !row("samples/big.go").waitForExistence(timeout: 3) { tap("samples") }
        tap("samples/big.go")
        XCTAssertTrue(app.textViews["file.text"].waitForExistence(timeout: 15))
        for _ in 0..<2 { app.swipeUp(velocity: .fast) }
        shot("j-before")
        let big = URL(fileURLWithPath: project + "/samples/big.go")
        let was = try String(contentsOf: big, encoding: .utf8)
        defer { try? was.write(to: big, atomically: true, encoding: .utf8) }
        try ("// one\n// two\n// three\n" + was).write(to: big, atomically: true, encoding: .utf8)
        XCTAssertTrue(app.descendants(matching: .any)["file.updated"].firstMatch.waitForExistence(timeout: 10))
        shot("k-after")
        back()
        tap("samples/min.js")
        XCTAssertTrue(app.textViews["file.text"].waitForExistence(timeout: 20))
        app.swipeUp(velocity: .fast)
        shot("l-one-line")
    }

    func testChanges() throws {
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT") }
        start(chat)
        app.buttons["files.open"].tap()
        let changes = app.buttons["files.changes"]
        XCTAssertTrue(changes.waitForExistence(timeout: 20))
        changes.tap()
        XCTAssertTrue(row("backend/moved.go").waitForExistence(timeout: 5))
        shot("4-changes")
        tap("backend/moved.go")
        XCTAssertTrue(app.textViews["file.text"].waitForExistence(timeout: 10))
        shot("5-deleted")
        back()
        tap("backend/feed.go")
        XCTAssertTrue(app.textViews["file.text"].waitForExistence(timeout: 10))
        app.swipeUp()
        shot("6-marks")
        back()
        back()
        tap("backend")
        shot("7-backend")
    }

    /// Keys only when asked for, a search, Markdown both ways, a picture.
    func testOthers() throws {
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT") }
        start(chat)
        app.buttons["files.open"].tap()
        fold()
        tap(".env")
        let show = app.buttons["file.unlock"]
        XCTAssertTrue(show.waitForExistence(timeout: 10))
        XCTAssertFalse(app.textViews["file.text"].exists)
        shot("8-keys")
        show.tap()
        XCTAssertTrue(app.textViews["file.text"].waitForExistence(timeout: 10))
        back()
        let field = app.textFields["files.query"]
        field.tap()
        field.typeText("projects list")
        XCTAssertTrue(row("docs/projects-list.md").waitForExistence(timeout: 10))
        shot("9-search")
        tap("docs/projects-list.md")
        XCTAssertTrue(app.scrollViews["file.document"].waitForExistence(timeout: 15))
        app.swipeUp(velocity: .fast)
        shot("a-document")
        app.buttons["file.source"].tap()
        XCTAssertTrue(app.textViews["file.text"].waitForExistence(timeout: 15))
        shot("b-source")
        app.buttons["file.menu"].tap()
        shot("c-menu")
        app.buttons.matching(NSPredicate(format: "label IN {'Share', 'Поделиться'}")).firstMatch.tap()
        sleep(2)
        shot("d-share")
    }

    /// TOWER_CHAT=<the chat of "around">, or "plain" with TOWER_PLAIN=1.
    func testAround() throws {
        guard let chat = env["TOWER_AROUND"], let plain = env["TOWER_PLAIN"] else { throw XCTSkip("TOWER_AROUND") }
        start(chat)
        app.buttons["files.open"].tap()
        tap("repos")
        tap("repos/site")
        XCTAssertTrue(row("repos/site/new.css").waitForExistence(timeout: 10))
        shot("e-around")
        app.buttons["files.changes"].tap()
        shot("f-around-changes")
        app.terminate()
        start(plain)
        app.buttons["files.open"].tap()
        XCTAssertTrue(row("readme.txt").waitForExistence(timeout: 15))
        XCTAssertFalse(app.buttons["files.changes"].exists)
        shot("g-plain")
    }
}
