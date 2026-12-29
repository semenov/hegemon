import XCTest

/// A tap on a task's card opens its page, in every state, from the chat and from the project's list. The app ends by itself where the stack
/// goes too deep for a phone (StackWatch.swift). tools/stage-stack.py; TOWER_STACK=1.
final class TaskStack: XCTestCase {
    private let keys = ["aa11aa", "aa22aa", "aa33aa", "aa44aa", "aa55aa", "bb11bb", "bb22bb", "cc11cc", "cc22cc", "dd11dd", "dd22dd"]

    func testChat() throws { try go(list: false) }
    func testList() throws { try go(list: true) }

    private func go(list: Bool) throws {
        guard ProcessInfo.processInfo.environment["TOWER_STACK"] != nil else { throw XCTSkip("TOWER_STACK not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-quietPush", "YES", "-openChat", "aaaaaaaa-1111-4222-8333-444444444444"]
        app.launch()
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 20))
        sleep(1)
        if list { Tasks.open(app) }
        var left = Set(keys)
        for _ in 0..<14 where !left.isEmpty {
            for key in left.sorted() {
                let cards = app.staticTexts.matching(NSPredicate(format: "identifier == 'task.key' AND label == %@", "hgm-" + key)).allElementsBoundByIndex
                guard let card = cards.first(where: { $0.isHittable && $0.frame.minY > 130 && $0.frame.maxY < app.frame.height - (list ? 45 : 140) }) else { continue }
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
        XCTAssertEqual(left, [], "not found")
    }
}
