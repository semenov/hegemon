import XCTest

/// Several tasks that change files at once (backend/copies.go): how many, the project's rules for them, the badges
/// while one merges and the other waits, a task that goes alone. On a server staged as docs/testing.md says (`TwoTasks`).
/// TOWER_SHOTS=<dir>; TOWER_OLD=1 for a server that can't yet: no such things; =2 for one that knows only two.
final class TwoTasks: XCTestCase {
    private let app = XCUIApplication()

    override func setUp() {
        continueAfterFailure = false
        app.launch()
    }

    private func project() {
        // Named by its words: "Open", «Открыты».
        let open = app.buttons.matching(NSPredicate(format: "identifier IN {'today.Open', 'today.Открыты'}")).firstMatch
        XCTAssertTrue(open.waitForExistence(timeout: 20))
        sleep(1)
        open.tap()
        app.buttons.matching(identifier: "all.project").matching(NSPredicate(format: "label CONTAINS 'hegemon'")).firstMatch.tap()
        XCTAssertTrue(app.switches["tasks.auto"].firstMatch.waitForExistence(timeout: 15))
        sleep(1)
    }

    private func flip(_ sw: XCUIElement, to value: String) {
        sw.coordinate(withNormalizedOffset: CGVector(dx: 0.92, dy: 0.5)).tap()
        sleep(2)
        XCTAssertEqual(sw.value as? String, value)
    }

    /// The screen under this one has the same words.
    private func tap(_ words: String) {
        app.staticTexts.matching(NSPredicate(format: "label == %@", words)).allElementsBoundByIndex.first { $0.isHittable }?.tap()
    }

    private func number(_ n: Int) -> XCUIElement { app.buttons["tasks.atonce.\(n)"].firstMatch }

    private func pick(_ n: Int) {
        number(n).tap()
        sleep(2)
        XCTAssertTrue(number(n).isSelected)
    }

    func testTwo() {
        let old = ProcessInfo.processInfo.environment["TOWER_OLD"]
        project()
        if old == "1" {
            Tasks.shot(app, "two-old")
            XCTAssertFalse(number(1).exists)
            return
        }
        XCTAssertTrue(number(2).isSelected)
        Tasks.shot(app, "two-project")
        XCTAssertTrue(app.staticTexts["Merging"].exists)
        XCTAssertTrue(app.staticTexts["Waits to merge"].exists)
        XCTAssertEqual(number(3).exists, old == nil)

        if old == nil {
            app.buttons["tasks.rules"].firstMatch.tap()
            XCTAssertTrue(app.buttons["rules.close"].waitForExistence(timeout: 5))
            sleep(1)
            Tasks.shot(app, "two-rules")
            app.buttons["rules.close"].tap()
            sleep(1)
            pick(3)
            Tasks.shot(app, "two-three")
        }

        tap("Fix the typo in the README")
        let alone = app.switches["task.alone"].firstMatch
        XCTAssertTrue(alone.waitForExistence(timeout: 10))
        sleep(1)
        XCTAssertEqual(alone.value as? String, "0")
        flip(alone, to: "1")
        Tasks.shot(app, "two-alone")
        // One that changes no files goes beside the others anyway.
        flip(app.switches["task.readonly"].firstMatch, to: "1")
        XCTAssertFalse(alone.exists)
        flip(app.switches["task.readonly"].firstMatch, to: "0")
        app.navigationBars.buttons.firstMatch.tap()
        sleep(1)

        tap("Merging")
        XCTAssertTrue(app.buttons["task.session"].waitForExistence(timeout: 10))
        sleep(1)
        Tasks.shot(app, "two-merging")
        app.navigationBars.buttons.firstMatch.tap()
        sleep(1)
        pick(1)
        Tasks.shot(app, "two-off")
        pick(2)
    }

    /// Another project, without git: only one at a time, and it says why.
    func testCant() {
        app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU", "-openChat", "bbbbbbbb-1111-4222-8333-444444444444"]
        app.launch()
        sleep(4)
        Tasks.open(app)
        XCTAssertTrue(number(1).waitForExistence(timeout: 15))
        sleep(3)
        Tasks.shot(app, "two-cant")
        XCTAssertFalse(number(2).isEnabled)
        XCTAssertTrue(app.staticTexts["tasks.atonce.note"].label.contains("git"))
    }

    private func staged(_ chat: String) {
        let ru = ProcessInfo.processInfo.environment["TOWER_RU"] == "1"
        app.launchArguments = (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []) + ["-openChat", "\(chat)000000-1111-4222-8333-444444444444"]
        app.launch()
        sleep(3)
        Tasks.open(app)
        XCTAssertTrue(number(1).waitForExistence(timeout: 15))
        sleep(1)
    }

    private var few: XCUIElement { app.descendants(matching: .any)["tasks.atonce.few"].firstMatch }

    /// Why fewer go than the number says: `tools/stage-few.py`, a chat for each reason. TOWER_RU=1 for Russian.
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

    /// One began in the project's folder itself, then 2 is set: the next starts at once, and two finished ones say after which
    /// they're merged. `tools/stage-few.py`, TOWER_RU=1.
    func testBeside() {
        staged("f0")
        let badges = app.staticTexts.matching(NSPredicate(format: "identifier == 'task.state' AND label IN {'In progress', 'В работе'}"))
        if !number(1).isSelected { pick(1) } // from a run before
        number(2).tap()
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
        app.buttons["tasks.rules"].firstMatch.tap()
        sleep(2)
        Tasks.shot(app, "two-ru-rules")
    }
}
