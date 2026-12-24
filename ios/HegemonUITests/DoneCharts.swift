import XCTest

/// The chart of finished tasks: its today is the main screen's Done; other bars, weeks and months.
/// Needs a scratch server with finished tasks (tools/stage-days.py after stage-tasks.py). TOWER_SHOTS=<dir>;
/// TOWER_RU=1: in Russian. testOlder: a server from before the chart.
final class DoneCharts: XCTestCase {
    func testChart() throws {
        let ru = ProcessInfo.processInfo.environment["TOWER_RU"] != nil, tag = ru ? "ru-" : ""
        let app = XCUIApplication()
        if ru { app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] }
        app.launch()
        let done = app.buttons[ru ? "today.Готово" : "today.Done"]
        XCTAssertTrue(done.waitForExistence(timeout: 20), "no Today")
        sleep(2)
        let n = try XCTUnwrap(done.label.split(separator: " ").last.map(String.init))
        done.tap()
        let link = app.buttons["all.chart"]
        XCTAssertTrue(link.waitForExistence(timeout: 5), "no way to the chart")
        XCTAssertTrue(app.buttons["all.chartIcon"].exists)
        sleep(1)
        Tasks.shot(app, tag + "chart-link")
        link.tap()
        let count = app.staticTexts["done.count"], period = app.staticTexts["done.period"]
        XCTAssertTrue(count.waitForExistence(timeout: 10), "no chart")
        sleep(1)
        Tasks.shot(app, tag + "chart-days")
        XCTAssertEqual(count.label, n)
        XCTAssertTrue(period.label.hasPrefix(ru ? "Сегодня" : "Today"), period.label)
        let bars = app.buttons.matching(identifier: "done.bar")
        // By its name: only the bars near the screen exist, and their number changes.
        let before = try XCTUnwrap(bars.allElementsBoundByIndex.first { $0.label.hasPrefix(ru ? "Вчера" : "Yesterday") })
        let words = before.label
        before.tap()
        sleep(1)
        XCTAssertTrue(period.label.hasPrefix(ru ? "Вчера" : "Yesterday"), period.label)
        XCTAssertTrue(words.hasSuffix(": " + count.label))
        Tasks.shot(app, tag + "chart-yesterday")
        // Slid back in time; the picked one stays picked.
        let from = period.coordinate(withNormalizedOffset: CGVector(dx: 0, dy: 0)).withOffset(CGVector(dx: 40, dy: 200))
        from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 260, dy: 0)))
        sleep(1)
        Tasks.shot(app, tag + "chart-slid")
        for s in ["weeks", "months"] {
            app.buttons["done.scale." + s].tap()
            sleep(1)
            Tasks.shot(app, tag + "chart-" + s)
            XCTAssertTrue(period.label.hasPrefix(ru ? "Эт" : "This"), period.label)
        }
        app.navigationBars[ru ? "Сделанные задачи" : "Done tasks"].buttons.firstMatch.tap() // the iPad's list has a bar too
        XCTAssertTrue(link.waitForExistence(timeout: 5), "not back on the tasks")
    }

    func testOlder() throws {
        guard ProcessInfo.processInfo.environment["TOWER_OLD"] != nil else { throw XCTSkip("TOWER_OLD not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"]
        app.launch()
        let done = app.buttons["today.Готово"]
        XCTAssertTrue(done.waitForExistence(timeout: 20), "no Today")
        done.tap()
        app.buttons["all.chart"].tap()
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH 'График появится'")).firstMatch.waitForExistence(timeout: 10))
        sleep(1)
        Tasks.shot(app, "chart-older")
    }
}
