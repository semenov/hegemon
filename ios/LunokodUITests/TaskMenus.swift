import XCTest

/// Every task's ••• menu fits the screen: each item is in it whole, in one line, nothing to scroll to (docs/task-screens.md, The page's menu).
/// `tools/stage-menus.py`, on a small iPhone too; LUNOKOD_MENUS=1, LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1.
final class TaskMenus: XCTestCase {
    func testLook() throws {
        let env = ProcessInfo.processInfo.environment
        guard env["LUNOKOD_MENUS"] != nil else { throw XCTSkip("LUNOKOD_MENUS not set") }
        let ru = env["LUNOKOD_RU"] == "1", app = XCUIApplication()
        app.launchArguments = (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []) + ["-openChat", "aaaaaaaa-1111-4222-8333-444444444444"]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons.matching(NSPredicate(format: "label IN {'Allow', 'Разрешить'}")).firstMatch
        if allow.waitForExistence(timeout: 2) { allow.tap() }
        sleep(2)
        let last = ru ? ["Удалить", "Отменить задачу"] : ["Delete", "Cancel the task"]
        for (state, title) in [("new", "Подсказки в поиске"), ("running", "Поиск по каталогу"), ("asks", "Напоминания на часах"), ("done", "Своё хранилище для задач")] {
            Tasks.open(app)
            sleep(1)
            let row = app.staticTexts.matching(NSPredicate(format: "label == %@", title))
            for _ in 0..<6 where !row.allElementsBoundByIndex.contains(where: { $0.isHittable && $0.frame.maxY < app.frame.height * 0.9 }) { app.swipeUp(velocity: .slow); sleep(1) }
            Tasks.tapSeen(row)
            let menu = app.buttons["task.menu"].firstMatch
            XCTAssertTrue(menu.waitForExistence(timeout: 5), state)
            sleep(1)
            menu.tap()
            sleep(1)
            Tasks.shot(app, "menu-" + state)
            let ends = app.buttons.matching(NSPredicate(format: "label IN %@", last)).allElementsBoundByIndex
            XCTAssertFalse(ends.isEmpty, "the end isn't in the menu: " + state)
            for b in ends { XCTAssertTrue(b.isHittable && b.frame.maxY < app.frame.height - 20, "\(state): \(b.label) \(b.frame)") }
            for b in app.collectionViews.buttons.allElementsBoundByIndex where b.frame.width > 150 && b.frame.minX > app.frame.width * 0.2 {
                XCTAssertLessThan(b.frame.height, 56, "two lines in \(state): \(b.label)")
            }
            app.coordinate(withNormalizedOffset: CGVector(dx: 0.05, dy: 0.93)).tap()
            sleep(1)
            if state == "new" {
                for name in ["follows", "alone", "readonly"] { Tasks.option(app, name, shot: "ways-" + name) }
                Tasks.option(app, "readonly")
                XCTAssertFalse(app.descendants(matching: .any)["task.readonly"].firstMatch.exists)
            }
            app.navigationBars.buttons.firstMatch.tap()
            sleep(1)
            for _ in 0..<2 { app.swipeDown(velocity: .fast) }
        }
    }
}
