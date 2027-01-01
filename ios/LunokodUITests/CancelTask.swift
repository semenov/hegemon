import XCTest

/// Cancelling a task and taking it up again: from its page, from the list by a swipe, and how a cancelled one looks everywhere.
/// Wants only tools/stage-cancel.py and its server; LUNOKOD_CANCEL=1, LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1 (staged without `en`).
/// testCancel once a staging.
final class CancelTask: XCTestCase {
    private let app = XCUIApplication()
    private var ru: Bool { ProcessInfo.processInfo.environment["LUNOKOD_RU"] != nil }
    private var p: String { ru ? "cancel-ru-" : "cancel-" }

    override func setUpWithError() throws {
        continueAfterFailure = false
        guard ProcessInfo.processInfo.environment["LUNOKOD_CANCEL"] != nil else { throw XCTSkip("LUNOKOD_CANCEL not set") }
    }

    private func launch(_ args: [String]) {
        app.launchArguments = args + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons.matching(NSPredicate(format: "label IN {'Allow', 'Разрешить'}")).firstMatch
        if allow.waitForExistence(timeout: 2) { allow.tap(); sleep(1); app.terminate(); app.launch() }
    }

    private func tr(_ en: String, _ r: String) -> String { ru ? r : en }
    private func one(_ id: String) -> XCUIElement { app.descendants(matching: .any).matching(identifier: id).firstMatch }
    private func title(_ s: String) -> XCUIElementQuery { app.staticTexts.matching(NSPredicate(format: "label == %@", s)) }

    private func seek(_ q: XCUIElementQuery) {
        for _ in 0..<6 where !q.allElementsBoundByIndex.contains(where: { $0.isHittable && $0.frame.maxY < app.frame.height * 0.88 }) { app.swipeUp(velocity: .slow); sleep(1) }
    }

    private func page(_ s: String) {
        seek(title(s))
        Tasks.tapSeen(title(s))
        XCTAssertTrue(app.buttons["task.menu"].waitForExistence(timeout: 5))
        sleep(1)
    }

    private func place() -> String { app.staticTexts["task.place"].firstMatch.label }
    private func shot(_ s: String) { Tasks.shot(app, p + s) }

    func testLook() {
        launch(["-openChat", "aaaaaaaa-1111-4222-8333-444444444444"])
        sleep(2)
        shot("chat")
        Tasks.open(app)
        sleep(2)
        shot("list")
        app.swipeUp(velocity: .slow); sleep(1)
        shot("list-1")
        page(tr("Card payments in the cart", "Оплата картой в корзине"))
        XCTAssertEqual(place(), tr("Cancelled", "Отменена"))
        XCTAssertTrue(one("cancel.reason").exists && one("cancel.who").exists && app.buttons["task.restore"].isHittable)
        XCTAssertFalse(app.textFields["composer.field.task"].exists, "there's a box to write to it")
        shot("page")
        app.swipeUp(velocity: .slow); sleep(1)
        shot("page-1")
        Tasks.back(app)
        page(tr("New photos on the front page", "Новые фотографии на главной"))
        XCTAssertTrue(one("cancel.left").exists)
        shot("folder")
        Tasks.back(app)
        app.swipeDown(velocity: .slow); sleep(1)
        page(tr("Refunds to the card", "Возврат оплаты с карты"))
        XCTAssertTrue(one("task.lost").exists)
        shot("lost")

        launch([])
        sleep(3)
        shot("main")
        if one("today.all").exists { one("today.all").tap(); sleep(2) }
        shot("all")
        app.swipeUp(velocity: .slow); app.swipeUp(velocity: .slow); sleep(1)
        shot("all-1")
        seek(app.buttons.matching(identifier: "all.history"))
        app.buttons["all.history"].firstMatch.tap(); sleep(3)
        shot("history")
        app.terminate()
        launch([])
        XCTAssertTrue(one("today.feed").waitForExistence(timeout: 20))
        one("today.feed").tap(); sleep(3)
        XCTAssertTrue(one("feed.cancelled").exists)
        shot("feed")
    }

    func testCancel() {
        launch(["-openChat", "aaaaaaaa-1111-4222-8333-444444444444"])
        sleep(2)
        Tasks.open(app)
        sleep(2)
        // One being done, from its page, with a reason.
        page(tr("The plants by season", "Каталог растений по сезонам"))
        shot("running")
        app.buttons["task.menu"].tap(); sleep(1)
        shot("menu")
        app.buttons[tr("Cancel the task", "Отменить задачу")].firstMatch.tap()
        let alert = app.alerts.firstMatch
        XCTAssertTrue(alert.waitForExistence(timeout: 5))
        alert.textFields.firstMatch.tap()
        alert.textFields.firstMatch.typeText(tr("Winter is closed", "Зимой закрыты"))
        sleep(1)
        shot("asks")
        alert.buttons[tr("Cancel the task", "Отменить задачу")].tap()
        XCTAssertTrue(app.buttons["task.restore"].waitForExistence(timeout: 10))
        sleep(1)
        XCTAssertEqual(one("cancel.reason").label, tr("Winter is closed", "Зимой закрыты"))
        shot("cancelled")
        app.buttons["task.restore"].tap()
        XCTAssertTrue(app.buttons["task.restore"].waitForNonExistence(timeout: 10))
        sleep(2)
        shot("restored")
        Tasks.back(app)
        // One that waits, by a swipe, with no reason; what continues it stays, and says so.
        let row = title(tr("A search in the catalogue", "Поиск по каталогу"))
        seek(row)
        row.firstMatch.swipeLeft(); sleep(1)
        shot("swipe")
        app.buttons[tr("Cancel", "Отменить")].firstMatch.tap()
        XCTAssertTrue(alert.waitForExistence(timeout: 5))
        alert.buttons[tr("Keep it", "Не отменять")].tap()
        sleep(1)
        row.firstMatch.swipeLeft(); sleep(1)
        app.buttons[tr("Cancel", "Отменить")].firstMatch.tap()
        alert.buttons[tr("Cancel the task", "Отменить задачу")].tap()
        sleep(2)
        shot("after")
        page(tr("Hints in the search", "Подсказки в поиске"))
        XCTAssertTrue(one("task.lost").waitForExistence(timeout: 5))
        Tasks.back(app)
        // Back by a swipe.
        seek(row)
        row.firstMatch.swipeRight(); sleep(1)
        shot("swipe-back")
        app.buttons[tr("Return to work", "Вернуть")].firstMatch.tap()
        sleep(2)
        shot("back")
        page(tr("Hints in the search", "Подсказки в поиске"))
        XCTAssertFalse(one("task.lost").exists)
        Tasks.back(app)
        // One that waits for the user: the question is there again.
        for _ in 0..<3 { app.swipeDown(velocity: .fast) }
        sleep(1)
        if !app.buttons["tasks.close"].exists { Tasks.open(app); sleep(1) }
        page(tr("Water the garden without us", "Поливать сад без нас"))
        app.buttons["task.menu"].tap(); sleep(1)
        app.buttons[tr("Cancel the task", "Отменить задачу")].firstMatch.tap()
        alert.buttons[tr("Cancel the task", "Отменить задачу")].tap()
        XCTAssertTrue(app.buttons["task.restore"].waitForExistence(timeout: 10))
        app.buttons["task.restore"].tap()
        XCTAssertTrue(app.buttons["reply." + tr("The neighbour", "Сосед")].waitForExistence(timeout: 10), "the question is gone")
        sleep(1)
        shot("question")
    }
}
