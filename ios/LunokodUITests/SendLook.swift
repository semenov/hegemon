import XCTest

/// What programs sent (lunokod send): the message in the chat, the task's card and its history. On a server staged by
/// tools/stage-send.py; LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1.
final class SendLook: XCTestCase {
    override func setUp() { continueAfterFailure = false }

    func testLook() throws {
        let env = ProcessInfo.processInfo.environment
        guard env["LUNOKOD_SHOTS"] != nil else { throw XCTSkip("LUNOKOD_SHOTS not set") }
        let ru = env["LUNOKOD_RU"] != nil, p = ru ? "send-ru-" : "send-"
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", "dddddddd-1111-4222-8333-444444444444"] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        // A new simulator doesn't connect until this is answered.
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap(); sleep(1); app.terminate(); app.launch() }
        let from = app.descendants(matching: .any)["message.from"].firstMatch
        XCTAssertTrue(from.waitForExistence(timeout: 20))
        XCTAssertEqual(from.label, ru ? "Сообщение от «Ночной бэкап»" : "Message from Ночной бэкап")
        sleep(2)
        Tasks.shot(app, p + "chat")
        app.buttons["tasks.open"].tap()
        let titles = app.staticTexts.matching(identifier: "task.title")
        XCTAssertTrue(titles.firstMatch.waitForExistence(timeout: 5))
        sleep(1)
        Tasks.shot(app, p + "list")
        Tasks.tapSeen(titles)
        let words = app.staticTexts[ru ? "Прислала программа «Ночной бэкап»" : "Sent by the program “Ночной бэкап”"]
        for _ in 0..<4 where !words.exists { app.swipeUp(); sleep(1) }
        XCTAssertTrue(words.exists, "its history doesn't say who sent it")
        Tasks.shot(app, p + "page")
    }
}
