import XCTest

/// Tasks of two projects of which one has asked the other: the cards and the pages from both ends say who asks whom, and when
/// it's answered. On a server staged by tools/stage-asked.py; LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1.
final class AskedTasksLook: XCTestCase {
    override func setUp() { continueAfterFailure = true }

    func testLook() throws {
        let env = ProcessInfo.processInfo.environment
        guard env["LUNOKOD_SHOTS"] != nil else { throw XCTSkip("LUNOKOD_SHOTS not set") }
        let ru = env["LUNOKOD_RU"] != nil, p = ru ? "asked-ru-" : "asked-"
        func look(_ chat: String, _ name: String, _ pages: [(title: String, words: String)]) {
            let app = XCUIApplication()
            app.launchArguments = ["-openChat", chat] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
            app.launch()
            let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
            if allow.waitForExistence(timeout: 2) { allow.tap(); sleep(1); app.terminate(); app.launch() }
            let open = app.buttons["tasks.open"]
            XCTAssertTrue(open.waitForExistence(timeout: 20))
            open.tap()
            for (i, page) in pages.enumerated() {
                let titles = app.staticTexts.matching(identifier: "task.title").matching(NSPredicate(format: "label == %@", page.title))
                XCTAssertTrue(titles.firstMatch.waitForExistence(timeout: 8), page.title)
                if i == 0 { sleep(1); Tasks.shot(app, p + name + "-list") }
                Tasks.tapSeen(titles)
                XCTAssertTrue(app.descendants(matching: .any)["task.linked"].waitForExistence(timeout: 5), page.title)
                let stands = app.staticTexts["linked.stands"].firstMatch
                XCTAssertTrue(stands.exists && stands.label == page.words, "\(page.title): \(stands.exists ? stands.label : "nothing")")
                sleep(1)
                Tasks.shot(app, p + name + "-\(i)")
                app.coordinate(withNormalizedOffset: .init(dx: 0, dy: 0.5)).press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: .init(dx: 0.9, dy: 0.5)))
                sleep(1)
            }
        }
        look("aaaaaaaa-1111-4222-8333-444444444444", "lunokod", [
            ("Выпустить новую версию", ru ? "Claude отвечает сейчас" : "Claude is answering it now"),
            ("Перенести главную страницу", ru ? "Ответит, как только освободится место" : "Answers as soon as a place is free")])
        look("cccccccc-1111-4222-8333-444444444444", "site", [
            ("Поправить текст об установке", ru ? "Отвечает сейчас" : "Answers now"),
            ("Поменять адрес в меню", ru ? "Ответит, как только там освободится место" : "Answers as soon as a place is free there")])
    }
}
