import XCTest

/// Several tasks that change files at once (backend/copies.go): how many, the project's rules for them, the badges
/// while one merges and the other waits, a task that goes alone. On a server staged as docs/testing.md says (`TwoTasks`).
/// LUNOKOD_SHOTS=<dir>; LUNOKOD_OLD=1 for a server that can't yet: no such things; =2 for one that knows only two.
final class TwoTasks: XCTestCase {
    private let app = XCUIApplication()

    override func setUp() {
        continueAfterFailure = false
        app.launch()
    }

    private func project() {
        // Named by its words: "Not started", «Не начаты».
        let open = app.buttons.matching(NSPredicate(format: "identifier IN {'today.Not started', 'today.Не начаты'}")).firstMatch
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        sleep(1)
        open.tap()
        app.buttons.matching(identifier: "all.project").matching(NSPredicate(format: "label CONTAINS 'lunokod'")).firstMatch.tap()
        XCTAssertTrue(app.switches["tasks.auto"].firstMatch.waitForExistence(timeout: 15))
        sleep(1)
    }

    /// The number and the rules are in a panel, a tap away from the list.
    private func panel() {
        app.buttons["tasks.atonce"].firstMatch.tap()
        XCTAssertTrue(app.descendants(matching: .any)["tasks.atonce.note"].firstMatch.waitForExistence(timeout: 10))
        sleep(1)
    }

    private func close() {
        app.buttons["atonce.close"].firstMatch.tap()
        sleep(1)
    }

    /// The screen under this one has the same words.
    private func tap(_ words: String) {
        app.staticTexts.matching(NSPredicate(format: "label == %@", words)).allElementsBoundByIndex.first { $0.isHittable }?.tap()
    }

    private var number: XCUIElement { app.staticTexts["tasks.atonce.number"].firstMatch }
    private var less: XCUIElement { app.buttons["tasks.atonce.less"].firstMatch }
    private var more: XCUIElement { app.buttons["tasks.atonce.more"].firstMatch }

    private func pick(_ n: Int) {
        for _ in 0..<12 {
            guard let now = Int(number.label), now != n else { break }
            (now < n ? more : less).tap()
        }
        sleep(2)
        XCTAssertEqual(number.label, "\(n)")
    }

    func testTwo() {
        let old = ProcessInfo.processInfo.environment["LUNOKOD_OLD"]
        project()
        if old == "1" {
            Tasks.shot(app, "two-old")
            XCTAssertFalse(app.buttons["tasks.atonce"].exists)
            return
        }
        Tasks.shot(app, "two-project")
        XCTAssertTrue(app.staticTexts["Merging"].exists)
        XCTAssertTrue(app.staticTexts["Waits to merge"].exists)
        panel()
        XCTAssertEqual(number.label, "2")
        XCTAssertEqual(more.isEnabled, old == nil)
        if old == nil {
            XCTAssertTrue(app.descendants(matching: .any)["tasks.rules"].firstMatch.exists)
            Tasks.shot(app, "two-rules")
            pick(3)
            Tasks.shot(app, "two-three")
        }
        close()

        tap("Fix the typo in the README")
        let alone = app.descendants(matching: .any)["task.alone"].firstMatch, reads = app.descendants(matching: .any)["task.readonly"].firstMatch
        XCTAssertTrue(app.buttons["task.menu"].waitForExistence(timeout: 10))
        sleep(1)
        XCTAssertFalse(alone.exists)
        Tasks.option(app, "alone", shot: "two")
        XCTAssertTrue(alone.exists)
        Tasks.shot(app, "two-alone")
        // One that changes no files goes beside the others anyway.
        Tasks.option(app, "readonly")
        XCTAssertTrue(reads.exists)
        XCTAssertFalse(alone.exists)
        Tasks.option(app, "readonly")
        XCTAssertFalse(reads.exists)
        app.navigationBars.buttons.firstMatch.tap()
        sleep(1)

        tap("Merging")
        XCTAssertTrue(app.buttons["task.session"].waitForExistence(timeout: 10))
        sleep(1)
        Tasks.shot(app, "two-merging")
        app.navigationBars.buttons.firstMatch.tap()
        sleep(1)
        panel()
        pick(1)
        Tasks.shot(app, "two-off")
        pick(2)
    }

    private func staged(_ chat: String) {
        let ru = ProcessInfo.processInfo.environment["LUNOKOD_RU"] == "1"
        app.launchArguments = (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []) + ["-openChat", "\(chat)000000-1111-4222-8333-444444444444"]
        app.launch()
        sleep(3)
        Tasks.open(app)
        XCTAssertTrue(app.buttons["tasks.atonce"].firstMatch.waitForExistence(timeout: 15))
        sleep(1)
    }

    /// Without git in the project's folder there's nothing to choose, and it says why; with git the choice is there at one too.
    func testSerial() {
        for (chat, git) in [("c0", false), ("b0", true)] {
            staged(chat)
            Tasks.shot(app, "serial-list-\(chat)")
            panel()
            XCTAssertEqual(number.exists, git)
            XCTAssertEqual(app.descendants(matching: .any)["tasks.atonce.note"].firstMatch.label.contains("git"), !git)
            Tasks.shot(app, "serial-\(chat)")
        }
    }

    /// Up to as many as the server lets (12): `tools/stage-few.py`, in the project with git.
    func testTwelve() {
        staged("b0")
        panel()
        XCTAssertTrue(number.waitForExistence(timeout: 5))
        pick(12)
        XCTAssertFalse(more.isEnabled)
        Tasks.shot(app, "twelve")
        close()
        XCTAssertTrue(app.buttons["tasks.atonce"].firstMatch.label.contains("12"))
        Tasks.shot(app, "twelve-list")
    }

    private var few: XCUIElement { app.descendants(matching: .any)["tasks.atonce.few"].firstMatch }

    /// Why fewer go than the number says: `tools/stage-few.py`, a chat for each reason. LUNOKOD_RU=1 for Russian.
    func testFew() {
        for (chat, words) in [("a0", "hgm-bb11bb"), ("e0", "hgm-cc22cc"), ("d0", "")] {
            staged(chat)
            if !words.isEmpty {
                XCTAssertTrue(few.waitForExistence(timeout: 5))
                XCTAssertTrue(few.label.replacingOccurrences(of: "\u{2011}", with: "-").contains(words), few.label) // keys are drawn with a hyphen that does not break
            }
            Tasks.shot(app, "few-\(chat)")
        }
    }

    /// The switches behind a task's menu, and what they say on its page. `tools/stage-few.py`, LUNOKOD_RU=1.
    func testOptions() {
        let ru = ProcessInfo.processInfo.environment["LUNOKOD_RU"] == "1"
        staged("d0")
        app.descendants(matching: .any).matching(identifier: "task.row").allElementsBoundByIndex.last { $0.isHittable }?.tap()
        XCTAssertTrue(app.buttons["task.menu"].waitForExistence(timeout: 10))
        sleep(1)
        Tasks.shot(app, "options-page")
        Tasks.option(app, "alone", shot: "options")
        XCTAssertTrue(app.descendants(matching: .any)["task.alone"].firstMatch.waitForExistence(timeout: 5))
        Tasks.shot(app, "options-alone")
        Tasks.option(app, "readonly", shot: "options-2")
        XCTAssertTrue(app.descendants(matching: .any)["task.readonly"].firstMatch.waitForExistence(timeout: 5))
        XCTAssertFalse(app.descendants(matching: .any)["task.alone"].firstMatch.exists)
        Tasks.shot(app, "options-reads")
    }

    /// One began in the project's folder itself, then 2 is set: the next starts at once, and two finished ones say after which
    /// they're merged. `tools/stage-few.py`, LUNOKOD_RU=1.
    func testBeside() {
        staged("f0")
        let badges = app.staticTexts.matching(NSPredicate(format: "identifier == 'task.state' AND label IN {'In progress', 'В работе'}"))
        panel()
        pick(1) // from a run before
        more.tap()
        close()
        let two = expectation(for: NSPredicate { _, _ in badges.count == 2 }, evaluatedWith: nil)
        wait(for: [two], timeout: 15)
        XCTAssertFalse(few.exists)
        Tasks.shot(app, "beside-list")
        app.swipeUp()
        sleep(1)
        Tasks.shot(app, "beside-ready")
        tap("Исправить заметки: чьи были торренты")
        let line = app.descendants(matching: .any)["task.toMerge"].firstMatch
        XCTAssertTrue(line.waitForExistence(timeout: 10))
        sleep(1)
        XCTAssertTrue(line.label.replacingOccurrences(of: "\u{2011}", with: "-").contains("hgm-aa11aa"), line.label)
        Tasks.shot(app, "beside-page")
        app.swipeUp()
        sleep(1)
        Tasks.shot(app, "beside-history")
    }

    func testRussian() {
        app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"]
        app.launch()
        project()
        sleep(2)
        Tasks.shot(app, "two-ru")
        panel()
        Tasks.shot(app, "two-ru-rules")
    }
}
