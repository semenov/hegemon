import XCTest

/// What a task changed (docs/files.md): the server of tools/stage-changes.py. LUNOKOD_CHANGES=<the chat it printed>, LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1.
final class TaskChangesLook: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private var app: XCUIApplication!

    private func open(_ key: String) throws {
        guard let chat = env["LUNOKOD_CHANGES"] else { throw XCTSkip("LUNOKOD_CHANGES") }
        app = XCUIApplication()
        app.launchArguments = ["-demoTask", chat + "/T-" + key] + (env["LUNOKOD_RU"] == nil ? [] : ["-AppleLanguages", "(ru)"])
        app.launch()
        let ask = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons.matching(NSPredicate(format: "label BEGINSWITH 'Don'")).firstMatch
        if ask.waitForExistence(timeout: 3) { ask.tap() }
        XCTAssertTrue(app.staticTexts["task.place"].waitForExistence(timeout: 25))
    }

    private func shot(_ n: String) {
        guard let dir = env["LUNOKOD_SHOTS"] else { return }
        sleep(1)
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("changes-" + n + ".png"))
    }

    private var text: XCUIElement { app.textViews["file.text"] }
    private func back() { app.navigationBars.buttons.element(boundBy: 0).tap(); sleep(1) }
    private func list() {
        let row = app.buttons["task.changes"]
        XCTAssertTrue(row.waitForExistence(timeout: 10))
        row.tap()
    }
    private func tap(_ path: String) {
        let r = app.buttons["file:" + path]
        for _ in 0..<8 where !(r.waitForExistence(timeout: 3) && r.isHittable) { app.swipeUp(velocity: .slow) }
        r.tap()
    }

    /// Every kind of file, from one to the next.
    func testKinds() throws {
        try open("hgm-chng22")
        sleep(2)
        shot("0-page")
        list()
        XCTAssertTrue(app.buttons["file:Sources/Garden/Garden.swift"].waitForExistence(timeout: 10))
        XCTAssertFalse(app.buttons["file:Sources/Garden/Theirs.swift"].exists)
        shot("1-list")
        tap("Sources/Garden/Garden.swift")
        XCTAssertTrue(text.waitForExistence(timeout: 10))
        let s = text.value as? String ?? ""
        XCTAssertTrue(s.contains("wateredFor") && s.contains("the last step") && !s.contains("the other task was here"), s)
        shot("2-swift")
        app.swipeUp()
        shot("3-swift-end")
        let next = app.buttons["change.next"], before = app.buttons["change.previous"]
        for i in 0..<2 { next.tap(); XCTAssertTrue(text.waitForExistence(timeout: 10)); shot("4\(i)-next") }
        while before.isEnabled { before.tap(); usleep(400_000) }
        XCTAssertTrue(app.buttons["change.unlock"].waitForExistence(timeout: 10))
        XCTAssertFalse(text.exists)
        shot("5-keys")
        app.buttons["change.unlock"].tap()
        XCTAssertTrue(text.waitForExistence(timeout: 10))
        shot("6-keys-shown")
        back()
        tap("art/icon.png")
        sleep(3)
        shot("7-picture")
        back()
        tap("art/data.bin")
        shot("8-binary")
        back()
        tap("tools/run.sh")
        shot("9-runs")
    }

    /// 6000 lines and minified code, scrolled. How fast: the app's probe.log; its "hang" lines here are XCTest reading all of the text between the swipes.
    func testBig() throws {
        try open("hgm-chng33")
        list()
        tap("made/big.go")
        XCTAssertTrue(text.waitForExistence(timeout: 20))
        shot("a-big")
        for _ in 0..<4 { app.swipeUp(velocity: .fast) }
        shot("b-big-down")
        app.buttons["change.next"].tap()
        XCTAssertTrue(text.waitForExistence(timeout: 20))
        app.swipeUp(velocity: .fast)
        shot("c-one-line")
        app.buttons["change.next"].tap()
        XCTAssertTrue(text.waitForExistence(timeout: 20))
        for _ in 0..<4 { app.swipeUp(velocity: .fast) }
        shot("d-new-down")
    }

    /// On a branch in repos/; nothing where there's nothing in git.
    func testBranch() throws {
        try open("hgm-chng44")
        list()
        XCTAssertTrue(app.buttons["file:index.html"].waitForExistence(timeout: 10))
        shot("e-branch")
        tap("index.html")
        XCTAssertTrue(text.waitForExistence(timeout: 10))
        shot("f-branch-file")
        for key in ["hgm-chng55", "hgm-chng66"] {
            app.terminate()
            try open(key)
            sleep(4)
            XCTAssertFalse(app.buttons["task.changes"].exists)
            shot("g-" + key)
        }
    }
}
