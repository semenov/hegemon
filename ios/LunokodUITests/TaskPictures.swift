import XCTest

/// Pictures in a task's question, text and report, from the list; each opens full screen. LUNOKOD_CHAT=<its project's chat>,
/// LUNOKOD_TASKS="<title>=<how many pictures>|...", LUNOKOD_LINK=<a linked .md's words, on the pages that have it>; LUNOKOD_SHOTS=<dir>.
final class TaskPictures: XCTestCase {
    func testPages() throws {
        continueAfterFailure = false
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"], let tasks = env["LUNOKOD_TASKS"] else { throw XCTSkip("LUNOKOD_CHAT, LUNOKOD_TASKS not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        Tasks.open(app)
        for (n, t) in tasks.split(separator: "|").enumerated() {
            let p = t.split(separator: "="), title = String(p[0]), count = Int(p[1])!
            let row = app.staticTexts.matching(NSPredicate(format: "label == %@", title))
            sleep(2)
            for _ in 0..<8 where !row.allElementsBoundByIndex.contains(where: \.isHittable) { app.swipeUp(velocity: .slow); sleep(1) }
            Tasks.tapSeen(row)
            let pics = app.buttons.matching(identifier: "answer.picture")
            XCTAssertTrue(pics.firstMatch.waitForExistence(timeout: 20), "no picture in \(title)")
            sleep(2)
            Tasks.shot(app, "pictures\(n)")
            XCTAssertEqual(pics.count, count, title)
            for i in 0..<count {
                let pic = pics.element(boundBy: i)
                for _ in 0..<8 where !pic.isHittable { app.swipeUp(velocity: .slow); sleep(1) }
                pic.tap()
                XCTAssertTrue(app.buttons["viewer.close"].waitForExistence(timeout: 5), "picture \(i) of \(title) didn't open")
                sleep(1)
                Tasks.shot(app, "pictures\(n)-full\(i)")
                app.buttons["viewer.close"].tap()
                XCTAssertTrue(app.buttons["viewer.close"].waitForNonExistence(timeout: 5))
            }
            Tasks.shot(app, "pictures\(n)-end")
            if let words = env["LUNOKOD_LINK"] {
                let link = app.links.matching(NSPredicate(format: "label == %@", words))
                if link.firstMatch.exists {
                    for _ in 0..<5 where !link.allElementsBoundByIndex.contains(where: \.isHittable) { app.swipeUp(velocity: .slow); sleep(1) }
                    Tasks.tapSeen(link)
                    XCTAssertTrue(app.buttons["doc.close"].waitForExistence(timeout: 30), "the link didn't open")
                    app.buttons["doc.close"].tap()
                    sleep(1)
                }
            }
            Tasks.back(app)
        }
    }

    /// The task's text at the start of its session. LUNOKOD_TASK=<the title of one being done, a picture in its text>.
    func testSession() throws {
        continueAfterFailure = false
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"], let title = env["LUNOKOD_TASK"] else { throw XCTSkip("LUNOKOD_CHAT, LUNOKOD_TASK not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        Tasks.open(app)
        let row = app.staticTexts.matching(NSPredicate(format: "label == %@", title))
        XCTAssertTrue(row.firstMatch.waitForExistence(timeout: 10), "no task \(title)")
        sleep(1)
        Tasks.tapSeen(row)
        XCTAssertTrue(app.buttons["task.session"].firstMatch.waitForExistence(timeout: 5))
        app.buttons["task.session"].firstMatch.tap()
        sleep(4)
        Tasks.shot(app, "pictures-session")
        for _ in 0..<3 where !app.buttons.matching(identifier: "answer.picture").allElementsBoundByIndex.contains(where: \.isHittable) { app.swipeDown(); sleep(1) }
        Tasks.tapSeen(app.buttons.matching(identifier: "answer.picture"))
        XCTAssertTrue(app.buttons["viewer.close"].waitForExistence(timeout: 5), "it didn't open")
        sleep(1)
        Tasks.shot(app, "pictures-session-full")
    }
}
