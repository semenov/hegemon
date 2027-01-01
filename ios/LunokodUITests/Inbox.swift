import XCTest

/// Questions from all the projects in one place, each with its comments (docs/inbox.md). On a server staged by tools/stage-inbox.py $S ru, newly for each run
/// of testComment, testAllow, testTask and testFeed: they change it. LUNOKOD_SHOTS=<dir>.
final class Inbox: XCTestCase {
    private var app: XCUIApplication!
    override func setUp() { continueAfterFailure = false }

    private func one(_ id: String) -> XCUIElement { app.descendants(matching: .any).matching(identifier: id).firstMatch }
    private func said(_ words: String) -> XCUIElement { app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", words, words)).firstMatch }
    private func shot(_ s: String) { Tasks.shot(app, "inbox-" + s) }
    private func open(chat n: Int? = nil) throws {
        guard ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] != nil else { throw XCTSkip("LUNOKOD_SHOTS not set") }
        app = XCUIApplication()
        app.launchArguments = (n.map { ["-openChat", "dddddddd-\($0)\($0)\($0)\($0)-4222-8333-444444444444"] } ?? []) + ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 2) { allow.tap(); sleep(1); app.terminate(); app.launch() }
    }
    private func write(_ s: String) {
        let f = app.descendants(matching: .any).matching(NSPredicate(format: "identifier IN {'composer.field.entry', 'composer.field.task'}")).firstMatch
        XCTAssertTrue(f.waitForExistence(timeout: 5))
        f.tap()
        f.typeText(s)
        app.buttons.matching(NSPredicate(format: "identifier BEGINSWITH 'composer.send.'")).firstMatch.tap()
    }

    /// Every screen once, nothing changed but the notice, which is read.
    func testLook() throws {
        try open()
        XCTAssertTrue(app.buttons["home.inbox"].waitForExistence(timeout: 20))
        sleep(2); shot("1-home")
        app.buttons["list.inbox"].tap()
        XCTAssertTrue(app.buttons["inbox.past"].waitForExistence(timeout: 10))
        sleep(1); shot("2-list")
        app.buttons.matching(identifier: "inbox.row").matching(NSPredicate(format: "label CONTAINS 'atlas-maps'")).firstMatch.tap()
        XCTAssertTrue(one("entry.happened").waitForExistence(timeout: 10))
        sleep(1); shot("3-question")
        XCTAssertTrue(app.buttons["reply.Да, купи и перенеси"].exists)
        app.swipeUp(); sleep(1); shot("4-question-end")
        app.buttons["entry.toChat"].tap()
        XCTAssertTrue(one("question.card").waitForExistence(timeout: 10), "the chat isn't at the question")
        sleep(1); shot("5-in-chat")
        XCTAssertTrue(one("question.card").isHittable, "the question isn't on the screen")
        XCTAssertTrue(app.buttons["questions.open"].exists)
        app.buttons["question.discuss"].tap()
        XCTAssertTrue(one("entry.page").waitForExistence(timeout: 10))
        app.buttons["task.back"].tap()
        XCTAssertTrue(app.buttons["questions.open"].waitForExistence(timeout: 5))
    }

    /// A sign-in that ends soon: `$S/state/agents.json` with claude's `signin_ends` in five days, the server with LUNOKOD_AGENTS=staged. From a phone it's the command.
    func testSignIn() throws {
        try open()
        XCTAssertTrue(app.buttons["list.inbox"].waitForExistence(timeout: 20))
        app.buttons["list.inbox"].tap()
        let row = app.buttons.matching(identifier: "inbox.row").matching(NSPredicate(format: "label CONTAINS 'Вход в Claude'")).firstMatch
        XCTAssertTrue(row.waitForExistence(timeout: 10))
        row.tap()
        XCTAssertTrue(app.buttons["entry.signin"].waitForExistence(timeout: 10))
        sleep(1); shot("signin-1")
        app.buttons["entry.signin"].tap()
        XCTAssertTrue(said("claude auth login").waitForExistence(timeout: 10))
        sleep(4); shot("signin-2")
        XCTAssertFalse(app.buttons["connect.done"].exists, "it takes the old sign-in for the new one")
    }

    /// Asked under a question, the agent answers, and the question stays; words that decide close it.
    func testComment() throws {
        try open()
        XCTAssertTrue(app.buttons["list.inbox"].waitForExistence(timeout: 20))
        app.buttons["list.inbox"].tap()
        let row = app.buttons.matching(identifier: "inbox.row").matching(NSPredicate(format: "label CONTAINS 'atlas-maps'")).firstMatch
        XCTAssertTrue(row.waitForExistence(timeout: 10))
        row.tap()
        XCTAssertTrue(one("entry.happened").waitForExistence(timeout: 10))
        write("А сколько потом стоит продление?")
        XCTAssertTrue(one("comments.answering").waitForExistence(timeout: 6))
        shot("6-asked")
        XCTAssertTrue(one("comment.say.chat").waitForExistence(timeout: 25), "no answer under the question")
        sleep(1); shot("7-answered")
        XCTAssertTrue(app.buttons["reply.Да, купи и перенеси"].exists, "asking back has closed it")
        write("Хорошо, да, купи")
        XCTAssertTrue(one("entry.ended").waitForExistence(timeout: 25), "it isn't closed")
        sleep(1); shot("8-decided")
    }

    /// Answered from the inbox, a question and a task's: each lies under Closed as answered, with the words. A row that only moved there stood as it was, still asking (hgm-j3byf6).
    func testClosed() throws {
        try open()
        XCTAssertTrue(app.buttons["list.inbox"].waitForExistence(timeout: 20))
        app.buttons["list.inbox"].tap()
        XCTAssertTrue(app.buttons["inbox.past"].waitForExistence(timeout: 10))
        for (n, (place, reply)) in [("atlas-maps", "Да, купи и перенеси"), ("шланг", "Капельный шланг за 80 евро"), ("помидоры", "Да, у южной стены")].enumerated() {
            let row = app.buttons.matching(identifier: "inbox.row").matching(NSPredicate(format: "label CONTAINS %@", place)).firstMatch
            XCTAssertTrue(row.waitForExistence(timeout: 10))
            row.tap()
            let b = app.buttons["reply." + reply]
            XCTAssertTrue(b.waitForExistence(timeout: 10))
            for _ in 0..<8 where !b.isHittable || b.frame.maxY > app.frame.height * 0.75 { app.swipeUp(velocity: .slow); sleep(1) } // clear of the field
            b.tap()
            sleep(2)
            if app.buttons["task.back"].exists { app.buttons["task.back"].tap() }
            let past = app.buttons.matching(identifier: "inbox.past").matching(NSPredicate(format: "label CONTAINS %@ AND label CONTAINS %@", place, "Вы: " + reply)).firstMatch
            let there = past.waitForExistence(timeout: 8)
            sleep(1); shot("closed-\(n + 1)")
            XCTAssertTrue(there, "\(place) isn't shown as answered")
        }
    }

    /// Pictures of a question (stage-inbox.py $S ru pictures): each at its answer, looked at large and chosen there; one long sheet; three with long names.
    func testPictures() throws {
        try open()
        XCTAssertTrue(app.buttons["list.inbox"].waitForExistence(timeout: 20))
        app.buttons["list.inbox"].tap()
        func row(_ s: String) -> XCUIElement { app.buttons.matching(identifier: "inbox.row").matching(NSPredicate(format: "label CONTAINS %@", s)).firstMatch }
        XCTAssertTrue(row("Compass").waitForExistence(timeout: 10))
        sleep(3); shot("pictures-1-list")
        for (n, name) in ["Ferry", "Loom", "Compass"].enumerated() {
            for _ in 0..<5 where !row(name).isHittable { app.swipeUp(velocity: .slow); sleep(1) }
            row(name).tap()
            let p = one("question.picture")
            XCTAssertTrue(p.waitForExistence(timeout: 10), "\(name) has no picture")
            sleep(3); shot("pictures-\(n + 2)-\(name)")
            if name == "Loom" { app.swipeUp(); sleep(1); shot("pictures-\(n + 2)-\(name)-end"); app.swipeDown(); sleep(1) }
            p.tap(); sleep(2); shot("pictures-\(n + 2)-\(name)-large")
            if name == "Ferry" {
                app.windows.firstMatch.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.3)).doubleTap()
                sleep(2); shot("pictures-\(n + 2)-\(name)-zoomed")
            }
            if name != "Compass" {
                app.terminate(); app.launch()
                XCTAssertTrue(app.buttons["list.inbox"].waitForExistence(timeout: 20))
                app.buttons["list.inbox"].tap(); sleep(2)
            }
        }
        app.swipeLeft(); sleep(1); shot("pictures-5-next")
        XCTAssertTrue(one("viewer.reply").exists)
        one("viewer.reply").tap()
        sleep(3); shot("pictures-6-chosen")
        XCTAssertTrue(app.buttons.matching(identifier: "inbox.past").matching(NSPredicate(format: "label CONTAINS 'Вы: Стрелка'")).firstMatch.waitForExistence(timeout: 10) || said("Вы: Стрелка").exists)
    }

    /// The same in the chat's feed.
    func testPicturesInChat() throws {
        for n in [5, 6] {
            try open(chat: n)
            XCTAssertTrue(one("question.card").waitForExistence(timeout: 20))
            sleep(3); shot("pictures-chat-\(n)")
        }
    }

    /// A request that holds: Allow from the inbox, and it's gone everywhere.
    func testAllow() throws {
        try open(chat: 3)
        XCTAssertTrue(app.buttons["questions.open"].waitForExistence(timeout: 20))
        sleep(1); shot("9-ask-chat")
        app.buttons["questions.open"].tap()
        XCTAssertTrue(app.buttons["entry.allow"].waitForExistence(timeout: 10), "the only one opens at once")
        sleep(1); shot("10-ask")
        app.buttons["entry.allow"].tap()
        XCTAssertTrue(app.buttons["questions.open"].waitForNonExistence(timeout: 10))
        sleep(2); shot("11-allowed")
    }

    /// A task's: the page with one feed of comments.
    func testTask() throws {
        try open(chat: 2)
        XCTAssertTrue(app.buttons["questions.open"].waitForExistence(timeout: 20))
        sleep(1); shot("12-chat")
        app.buttons["questions.open"].tap()
        let row = app.buttons.matching(identifier: "inbox.row").matching(NSPredicate(format: "label CONTAINS 'шланг'")).firstMatch
        if row.waitForExistence(timeout: 5) { // else testFeed has answered the other, and it's open at once
            sleep(1); shot("13-of-project")
            row.tap()
        }
        XCTAssertTrue(one("task.words").waitForExistence(timeout: 10))
        sleep(1); shot("14-task")
        app.swipeUp(); sleep(1); shot("15-task")
        app.swipeUp(); sleep(1); shot("16-task")
        XCTAssertTrue(one("comment.say.chat").exists, "what the chat has passed on isn't there")
        XCTAssertTrue(one("comment.edit.chat").exists)
        write("А зимой его убирать?")
        sleep(8); shot("17-task-talk")
        XCTAssertTrue(said("После первого года").waitForExistence(timeout: 15), "no answer under the task")
        app.swipeDown(); app.swipeDown(); app.swipeDown()
        XCTAssertTrue(app.buttons["reply.Капельный шланг за 80 евро"].exists)
    }

    /// The card in the feed: a tap answers, it becomes plain text.
    func testFeed() throws {
        try open(chat: 2)
        let reply = app.buttons["reply.Да, у южной стены"]
        XCTAssertTrue(reply.waitForExistence(timeout: 20))
        sleep(1)
        reply.tap()
        XCTAssertTrue(reply.waitForNonExistence(timeout: 5))
        XCTAssertTrue(said("так и сделаю").waitForExistence(timeout: 20))
        sleep(1); shot("18-feed-answered")
        try open(chat: 4)
        XCTAssertTrue(one("notice.important").waitForExistence(timeout: 20))
        sleep(1); shot("19-important")
        one("notice.important").tap()
        XCTAssertTrue(one("entry.then").waitForExistence(timeout: 10))
        sleep(1); shot("20-notice")
    }

    /// A notification's tap opens that very question, wherever the app is. When <shots>/push-entry comes, the shell sends it:
    /// xcrun simctl push <sim> app.lunokod with "chat", "entry" and an alert that says "Имя для сайта".
    func testPush() throws {
        try open(chat: 2)
        XCTAssertTrue(app.buttons["questions.open"].waitForExistence(timeout: 20))
        XCUIDevice.shared.press(.home)
        sleep(1)
        let dir = ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"]!
        FileManager.default.createFile(atPath: dir + "/push-entry", contents: nil)
        let banner = XCUIApplication(bundleIdentifier: "com.apple.springboard").descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS 'Имя для сайта'")).firstMatch
        XCTAssertTrue(banner.waitForExistence(timeout: 20))
        banner.tap()
        XCTAssertTrue(one("entry.happened").waitForExistence(timeout: 20), "the question isn't open")
        XCTAssertTrue(app.buttons["reply.Да, купи и перенеси"].exists)
        sleep(1); shot("21-from-push")
    }
}
