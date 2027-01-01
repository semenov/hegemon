import XCTest

/// What a task continues: named on its card and its page, a tap leads there. Wants tools/stage-continues.py and its server;
/// LUNOKOD_CONTINUES=1, LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1 (staged without `en`).
final class Continues: XCTestCase {
    private let app = XCUIApplication()
    private var ru: Bool { ProcessInfo.processInfo.environment["LUNOKOD_RU"] != nil }
    private func tr(_ en: String, _ r: String) -> String { ru ? r : en }
    private func title(_ s: String) -> XCUIElementQuery { app.staticTexts.matching(NSPredicate(format: "label == %@", s)) }
    private var row: XCUIElement { app.descendants(matching: .any).matching(identifier: "task.continues").firstMatch }
    private func shot(_ s: String) { Tasks.shot(app, (ru ? "cont-ru-" : "cont-") + s) }

    private func page(_ s: String) {
        for _ in 0..<5 where !title(s).allElementsBoundByIndex.contains(where: { $0.isHittable && $0.frame.maxY < app.frame.height * 0.88 }) { app.swipeUp(velocity: .slow); sleep(1) }
        Tasks.tapSeen(title(s))
        XCTAssertTrue(app.buttons["task.menu"].waitForExistence(timeout: 5))
        sleep(1)
    }

    func testLook() throws {
        guard ProcessInfo.processInfo.environment["LUNOKOD_CONTINUES"] != nil else { throw XCTSkip("LUNOKOD_CONTINUES not set") }
        continueAfterFailure = false
        app.launchArguments = ["-openChat", "aaaaaaaa-1111-4222-8333-444444444444"] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons.matching(NSPredicate(format: "label IN {'Allow', 'Разрешить'}")).firstMatch
        if allow.waitForExistence(timeout: 2) { allow.tap(); sleep(1); app.terminate(); app.launch() }
        sleep(2)
        Tasks.open(app)
        sleep(1)
        shot("list")
        page(tr("Hints in the search", "Подсказки в поиске"))
        XCTAssertTrue(row.label.contains(tr("A search in the catalogue", "Поиск по каталогу")), row.label)
        shot("open")
        row.tap()
        sleep(2)
        XCTAssertTrue(title(tr("A search in the catalogue", "Поиск по каталогу")).firstMatch.exists)
        XCTAssertFalse(row.exists && row.isHittable, "the one it continues continues nothing")
        shot("tapped")
        app.terminate(); app.launch(); sleep(2)
        Tasks.open(app); sleep(1)
        for (name, en, r, says) in [("blocked", "The watering times", "Расписание полива", tr("What to water", "Чем поливать")),
                                    ("ready", "Larger photos", "Фотографии крупнее", tr("The catalogue of plants", "Каталог растений")),
                                    ("deleted", "Planting times as a table", "Сроки посадки таблицей", tr("deleted", "удалили")),
                                    ("unknown", "Printing the catalogue", "Печать каталога", tr("an earlier task", "более раннюю")),
                                    ("done", "The catalogue in English", "Каталог на английском", tr("The catalogue of plants", "Каталог растений"))] {
            page(tr(en, r))
            XCTAssertTrue(row.label.contains(says), row.label)
            shot(name)
            Tasks.back(app)
            sleep(1)
        }
        shot("list-1")
    }
}
