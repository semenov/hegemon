import XCTest

/// Task keys in text open the task, and Back leads to where the tap was. On a server staged by
/// tools/stage-task-links.py. LUNOKOD_CHAT=<lunokod's chat there>; LUNOKOD_SHOTS=<dir>.
final class TaskLinks: XCTestCase {
    private var app: XCUIApplication!

    override func setUp() { continueAfterFailure = false }

    /// The title; of an unknown one the key, with the hyphen a line can't end at.
    private static func shown(_ key: String) -> String {
        ["hgm-r4wq8n": "Напоминания на часах", "hgm-oldabc": "The oldest task", "hgm-m2xf7c": "Своё хранилище", "hgm-uuzmj6": "Сообщать Claude"][key]
            ?? key.replacingOccurrences(of: "-", with: "\u{2011}")
    }

    /// The lowest on the screen: one higher up may be under the header.
    private func link(_ key: String) -> XCUIElement {
        let all = app.links.matching(NSPredicate(format: "label CONTAINS[c] %@", Self.shown(key)))
        _ = all.firstMatch.waitForExistence(timeout: 8)
        return all.allElementsBoundByIndex.max { $0.frame.minY < $1.frame.minY } ?? all.firstMatch
    }

    /// Where its words are: a title on two lines begins anywhere in the first, and has the beginning of the second.
    private func on(_ l: XCUIElement) -> XCUICoordinate {
        let f = l.frame
        return l.coordinate(withNormalizedOffset: .zero).withOffset(f.height > 34 ? CGVector(dx: 14, dy: f.height - 10) : CGVector(dx: f.width / 2, dy: f.height / 2))
    }

    /// Opens a key's task, checks it's that one with these words on the page.
    private func open(_ l: XCUIElement, _ key: String, _ words: String, depth: Int = 1) {
        XCTAssertTrue(l.waitForExistence(timeout: 8), "no link \(key)")
        on(l).tap()
        let shown = app.buttons.matching(NSPredicate(format: "identifier == 'task.key' AND label == %@", key)).firstMatch
        XCTAssertTrue(shown.waitForExistence(timeout: 8), "\(key) didn't open")
        XCTAssertTrue(app.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", words)).firstMatch.waitForExistence(timeout: 5), "not its page")
        sleep(1)
        Tasks.shot(app, "link-\(key)-\(depth)")
    }

    private func back() {
        let b = app.buttons.matching(identifier: "task.back")
        b.element(boundBy: b.count - 1).tap()
        sleep(1)
    }

    func testLinks() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        app = XCUIApplication()
        app.launchArguments = ["-quietPush", "YES", "-openChat", chat]
        app.launch()
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 20))
        sleep(3)
        Tasks.shot(app, "links")
        print("LINKS", app.links.allElementsBoundByIndex.map(\.label))
        open(link("hgm-r4wq8n"), "hgm-r4wq8n", "Напоминания на часах")
        back()
        XCTAssertTrue(app.buttons["tasks.open"].isHittable, "not in the chat")
        // One the app doesn't have; from its page on to others, and back step by step.
        open(link("hgm-oldabc"), "hgm-oldabc", "The oldest task")
        let onPage = app.links.matching(NSPredicate(format: "label CONTAINS %@", Self.shown("hgm-m2xf7c")))
        open(onPage.allElementsBoundByIndex.last { $0.isHittable } ?? onPage.firstMatch, "hgm-m2xf7c", "Своё хранилище", depth: 2)
        back()
        XCTAssertTrue(app.staticTexts["The oldest task"].firstMatch.isHittable, "not back on the page")
        back()
        XCTAssertTrue(app.buttons["tasks.open"].isHittable, "not in the chat")
        // None: said so, and still in the chat.
        link("hgm-zzzzzz").tap()
        XCTAssertTrue(app.alerts.firstMatch.waitForExistence(timeout: 8), "nothing said")
        sleep(1)
        Tasks.shot(app, "link-none")
        app.alerts.buttons["OK"].tap()
        sleep(1)
        // The user's own message.
        open(link("hgm-uuzmj6"), "hgm-uuzmj6", "Сообщать Claude")
        back()
        // Held: a menu with Copy.
        on(link("hgm-r4wq8n")).press(forDuration: 1.2)
        sleep(1)
        Tasks.shot(app, "link-menu")
        XCTAssertTrue(app.buttons["Copy hgm-r4wq8n"].waitForExistence(timeout: 3), "no menu")
    }

    /// No key is split between two lines (of an unknown task, a title goes on in the next one): rows of growing length, in an answer, a table, a message and a task's text.
    func testWhole() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        app = XCUIApplication()
        app.launchArguments = ["-quietPush", "YES", "-openChat", chat]
        app.launch()
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 20))
        sleep(2)
        func whole(_ least: Int) {
            let keys = app.links.matching(NSPredicate(format: "label CONTAINS[c] %@", Self.shown("hgm-"))).allElementsBoundByIndex.map { ($0.label, $0.frame) }
            print("KEYS", keys.map { "\($0.0) \(Int($0.1.width))x\(Int($0.1.height))" })
            XCTAssertGreaterThanOrEqual(keys.count, least)
            for (l, f) in keys { XCTAssertLessThan(f.height, 38, "\(l) is on two lines") }
        }
        whole(25)
        app.swipeDown(velocity: .slow)
        sleep(1)
        Tasks.shot(app, "whole-message")
        app.swipeDown()
        sleep(1)
        Tasks.shot(app, "whole-answer")
        app.buttons["tasks.open"].tap()
        let row = app.descendants(matching: .any).matching(identifier: "task.row").element(boundBy: 2)
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        sleep(1)
        row.tap()
        XCTAssertTrue(app.descendants(matching: .any)["task.text"].waitForExistence(timeout: 5))
        sleep(1)
        Tasks.shot(app, "whole-text")
    }

    /// What's copied has the number, also where only a part of the title was selected: pasted into the message's field.
    func testCopy() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        app = XCUIApplication()
        app.launchArguments = ["-quietPush", "YES", "-openChat", chat]
        app.launch()
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 20))
        sleep(2)
        let start = app.textViews.matching(NSPredicate(format: "value BEGINSWITH 'What about'")).firstMatch.coordinate(withNormalizedOffset: .zero)
        start.withOffset(CGVector(dx: 70, dy: 12)).press(forDuration: 1.2)
        sleep(1)
        start.withOffset(CGVector(dx: 101, dy: 24)).press(forDuration: 0.3, thenDragTo: start.withOffset(CGVector(dx: 290, dy: 14)), withVelocity: .slow, thenHoldForDuration: 0.3)
        sleep(1)
        app.menuItems["Copy"].firstMatch.tap()
        sleep(1)
        let field = app.descendants(matching: .any)["composer.field"].firstMatch
        field.tap()
        sleep(1)
        field.press(forDuration: 1.2)
        XCTAssertTrue(app.menuItems["Paste"].firstMatch.waitForExistence(timeout: 4), "no Paste")
        app.menuItems["Paste"].firstMatch.tap()
        sleep(1)
        let got = field.value as? String ?? ""
        field.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: got.count)) // no draft left
        XCTAssertEqual(got.trimmingCharacters(in: .whitespaces), "about hgm-uuzmj6")
    }

    /// The selection holding a key goes to Share clean: LUNOKOD_CHAT as above; `simctl pbpaste` then has what Share's Copy gave.
    func testShare() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        app = XCUIApplication()
        app.launchArguments = ["-quietPush", "YES", "-openChat", chat]
        app.launch()
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 20))
        sleep(2)
        let mine = app.textViews.matching(NSPredicate(format: "value BEGINSWITH 'What about'")).firstMatch
        let start = mine.coordinate(withNormalizedOffset: .zero)
        start.withOffset(CGVector(dx: 70, dy: 12)).press(forDuration: 1.2)
        sleep(1)
        // The end handle, just after "about", to the end of the line.
        start.withOffset(CGVector(dx: 101, dy: 24)).press(forDuration: 0.3, thenDragTo: start.withOffset(CGVector(dx: 290, dy: 14)), withVelocity: .slow, thenHoldForDuration: 0.3)
        sleep(1)
        Tasks.shot(app, "share-selected")
        let share = app.descendants(matching: .any).matching(NSPredicate(format: "label BEGINSWITH 'Share'")).firstMatch
        for _ in 0..<3 where !share.exists { app.descendants(matching: .any).matching(NSPredicate(format: "label IN {'Forward', 'Show more items', 'Next Page'}")).firstMatch.tap(); sleep(1) }
        share.tap()
        sleep(3)
        Tasks.shot(app, "share")
        app.descendants(matching: .any).matching(NSPredicate(format: "label == 'Copy'")).firstMatch.tap()
        sleep(1)
    }

    /// The keys look the same everywhere: screenshots of the list, all tasks, a project's, a page and the chat;
    /// and the user's message with one copies clean (`simctl pbpaste`).
    func testLook() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        app = XCUIApplication()
        app.launchArguments = ["-quietPush", "YES"]
        app.launch()
        let count = app.buttons["today.Not started"]
        XCTAssertTrue(count.waitForExistence(timeout: 20))
        sleep(2)
        Tasks.shot(app, "key-chats")
        count.tap()
        sleep(2)
        Tasks.shot(app, "key-all")
        app.terminate()
        app.launchArguments = ["-quietPush", "YES", "-openChat", chat]
        app.launch()
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 20))
        sleep(2)
        let mine = app.textViews.matching(NSPredicate(format: "value BEGINSWITH 'What about'")).firstMatch
        XCTAssertTrue(mine.waitForExistence(timeout: 5), "no message")
        mine.coordinate(withNormalizedOffset: CGVector(dx: 0.1, dy: 0.2)).press(forDuration: 1.2)
        func item(_ name: String) -> XCUIElement { app.menuItems[name].firstMatch }
        if item("Select All").waitForExistence(timeout: 3) { item("Select All").tap() }
        XCTAssertTrue(item("Copy").waitForExistence(timeout: 4))
        Tasks.shot(app, "key-copy")
        item("Copy").tap()
        app.buttons["tasks.open"].tap()
        XCTAssertTrue(app.descendants(matching: .any).matching(identifier: "task.row").firstMatch.waitForExistence(timeout: 5))
        sleep(1)
        app.swipeUp()
        sleep(1)
        Tasks.shot(app, "key-list")
    }

    /// SwiftUI's own texts: the user's message, the history, a new task's text, where a tap beside the key
    /// opens nothing. And a command with a key in it is copied whole, as before.
    func testPlainTexts() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        app = XCUIApplication()
        app.launchArguments = ["-quietPush", "YES", "-openChat", chat]
        app.launch()
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 20))
        sleep(2)
        // The command is two lines above; `simctl pbpaste` then has it.
        let site = app.links["the site"].firstMatch.frame
        app.coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: 260, dy: site.midY - 61)).tap()
        Tasks.shot(app, "link-command")
        XCTAssertFalse(app.buttons["task.back"].waitForExistence(timeout: 1), "the command opened a task")
        let mine = app.links.matching(NSPredicate(format: "label CONTAINS %@", Self.shown("hgm-uuzmj6"))).allElementsBoundByIndex.filter { $0.frame.minY > 115 }.min { $0.frame.minY < $1.frame.minY }!
        open(mine, "hgm-uuzmj6", "Сообщать Claude", depth: 3)
        back()
        open(link("hgm-oldabc"), "hgm-oldabc", "The oldest task")
        let history = app.links.matching(NSPredicate(format: "label CONTAINS %@", Self.shown("hgm-r4wq8n"))).allElementsBoundByIndex.max { $0.frame.minY < $1.frame.minY }!
        open(history, "hgm-r4wq8n", "Напоминания на часах", depth: 2)
        back(); back()
        app.buttons["tasks.open"].tap()
        let row = app.descendants(matching: .any).matching(identifier: "task.row").element(boundBy: 2)
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        sleep(1)
        row.tap()
        let text = app.descendants(matching: .any)["task.text"]
        XCTAssertTrue(text.waitForExistence(timeout: 5))
        sleep(1)
        let start = text.coordinate(withNormalizedOffset: .zero)
        start.withOffset(CGVector(dx: 40, dy: 11)).tap()
        XCTAssertTrue(app.buttons["task.back"].waitForExistence(timeout: 5), "the key in a new task's text didn't open")
        sleep(1)
        Tasks.shot(app, "link-from-text")
        back()
        start.withOffset(CGVector(dx: 300, dy: 11)).tap()
        XCTAssertFalse(app.buttons["task.back"].waitForExistence(timeout: 2), "a tap beside the key opened a task")
    }
}
