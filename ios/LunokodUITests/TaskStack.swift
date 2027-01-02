import XCTest

/// A tap on a task's card opens its page, in every state, from the chat and from the project's list. The app ends by itself where the stack
/// goes too deep for a phone (StackWatch.swift). tools/stage-stack.py; LUNOKOD_STACK=1.
final class TaskStack: XCTestCase {
    /// A card has no number on it, only the title: as `tools/stage-stack.py` writes them.
    private static let titles = [
        "aa11aa": "Идёт сейчас, от другой задачи",
        "aa22aa": "Не начата, от другой задачи",
        "aa33aa": "Не начата, от чата проекта",
        "aa44aa": "Не начата, от человека",
        "aa55aa": "Не начата, начнёт человек",
        "bb11bb": "Задан вопрос",
        "bb22bb": "Не получилось",
        "cc11cc": "Готова, с коммитом",
        "cc22cc": "Отменена",
        "dd11dd": "Ждёт другой проект",
        "dd22dd": "Поставлена из другого проекта",
    ]
    private let keys = ["aa11aa", "aa22aa", "aa33aa", "aa44aa", "aa55aa", "bb11bb", "bb22bb", "cc11cc", "cc22cc", "dd11dd", "dd22dd"]

    func testChat() throws { try go(list: false) }
    func testList() throws { try go(list: true) }

    /// The large screens that no launch argument opens: each in a new launch, its peak in the probe log ("stack: ...") after the time printed here.
    func testScreens() throws {
        guard ProcessInfo.processInfo.environment["LUNOKOD_STACK"] != nil else { throw XCTSkip("LUNOKOD_STACK not set") }
        let chat = "aaaaaaaa-1111-4222-8333-444444444444"
        let inChat = ["-openChat", chat], onTask = ["-demoTask", chat + "/T-bb11bb"]
        for (name, args, taps) in [("inbox", [], ["list.inbox"]), ("a question", [], ["home.entry"]), ("all tasks", [], ["today.all"]), ("feed", [], ["today.feed"]), ("new", [], ["list.new"]),
                                   ("limits", inChat, ["chat.menu"]), ("the chat's panel", inChat, ["chat.title"]), ("models", inChat, ["composer.model"]),
                                   ("a task's chat", onTask, ["task.session"]), ("its page over it", onTask, ["task.session", "session.title"])] as [(String, [String], [String])] {
            let app = XCUIApplication()
            app.launchArguments = ["-quietPush", "YES"] + args
            app.launch()
            print("SCREEN \(name) \(Date().formatted(.iso8601.time(includingFractionalSeconds: false)))")
            for id in taps {
                let b = app.descendants(matching: .any).matching(identifier: id).firstMatch
                guard b.waitForExistence(timeout: 12) else { XCTFail("\(name): no \(id)"); break }
                usleep(500_000)
                b.tap()
                sleep(2)
            }
            XCTAssertEqual(app.state, .runningForeground, name)
        }
    }

    private func go(list: Bool) throws {
        guard ProcessInfo.processInfo.environment["LUNOKOD_STACK"] != nil else { throw XCTSkip("LUNOKOD_STACK not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-quietPush", "YES", "-openChat", "aaaaaaaa-1111-4222-8333-444444444444"]
        app.launch()
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 20))
        sleep(1)
        if list { Tasks.open(app) }
        var left = Set(keys)
        for _ in 0..<14 where !left.isEmpty {
            for key in left.sorted() {
                let cards = app.staticTexts.matching(NSPredicate(format: "label == %@", Self.titles[key] ?? key)).allElementsBoundByIndex
                guard let card = cards.first(where: { $0.isHittable && $0.frame.minY > 130 && $0.frame.maxY < app.frame.height - (list ? 15 : 140) }) else { continue }
                card.tap()
                XCTAssertTrue(app.buttons["task.menu"].firstMatch.waitForExistence(timeout: 5), "didn't open: " + key)
                usleep(700_000) // the stack is looked at twice a second
                XCTAssertEqual(app.state, .runningForeground, key)
                left.remove(key)
                app.navigationBars.buttons.firstMatch.tap()
                XCTAssertTrue(app.buttons["task.menu"].firstMatch.waitForNonExistence(timeout: 5))
            }
            if list { app.swipeUp(velocity: .slow) } else { app.swipeDown(velocity: .slow) }
        }
        if !left.isEmpty { Tasks.shot(app, "stack-end") }
        XCTAssertEqual(left, [], "not found")
    }
}
