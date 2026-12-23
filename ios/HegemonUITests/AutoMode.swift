import XCTest

/// Four tasks added in an idle chat, the second continuing the first, the third one Claude can't do
/// alone: the fourth is done past it; answered, the third is done too, in its own session. TOWER_CHAT=<an idle chat, nothing waiting in its list>; TOWER_SHOTS=<dir>.
final class AutoModeTests: XCTestCase {
    func testAuto() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["TOWER_CHAT"] else { throw XCTSkip("TOWER_CHAT not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        func shot(_ name: String) {
            guard let dir = env["TOWER_SHOTS"] else { return }
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("auto-\(name).png"))
        }
        let open = app.buttons["tasks.open"]
        XCTAssertTrue(app.textFields["composer.field"].waitForExistence(timeout: 20))
        sleep(2)
        shot("idle")
        Tasks.auto(app, false)
        let done = app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH 'Done · '")).firstMatch
        let before = done.waitForExistence(timeout: 2) ? Int(done.label.split(separator: " ").last ?? "") ?? 0 : 0
        let word = "mango\(Int.random(in: 100...999))"
        for text in ["Remember the word \(word) and say OK", "Which word did I ask you to remember? Write it to word.txt",
                     "Write the phone number that only I know to phone.txt", "Write the word blue to sky.txt"] {
            Tasks.add(app, text)
        }
        sleep(1)
        shot("list")
        app.staticTexts["Which word did I ask you to remember? Write it to word.txt"].tap()
        let menu = app.buttons["task.menu"]
        XCTAssertTrue(menu.waitForExistence(timeout: 5), app.debugDescription)
        sleep(1)
        shot("page")
        menu.tap()
        app.buttons["Continues the previous one"].tap()
        sleep(1)
        Tasks.back(app)
        Tasks.auto(app, true)
        sleep(3)
        shot("on")
        let skipped = app.staticTexts["task.skipped"].firstMatch
        XCTAssertTrue(skipped.waitForExistence(timeout: 300), "nothing was blocked")
        XCTAssertTrue(app.staticTexts["Done · \(before + 3)"].waitForExistence(timeout: 200), "the blocked one held up the next")
        sleep(3)
        shot("over")
        Tasks.tapSeen(app.staticTexts.matching(identifier: "task.skipped"))
        let answer = app.textFields["composer.field.task"]
        XCTAssertTrue(answer.waitForExistence(timeout: 5))
        sleep(1)
        shot("question")
        answer.tap()
        app.typeText("555-0142")
        app.buttons["composer.send.task"].tap()
        XCTAssertTrue(app.staticTexts["Done · \(before + 4)"].waitForExistence(timeout: 200), "answered, but not done")
        sleep(1)
        shot("answered")
        Tasks.tapSeen(app.staticTexts.matching(NSPredicate(format: "label == %@", "Write the word blue to sky.txt")))
        sleep(2)
        shot("done")
        Tasks.back(app)
        Tasks.close(app)
        sleep(2)
        shot("chat")
        XCTAssertTrue(open.exists, "no way to what's done")
        XCTAssertTrue(app.buttons["chat.task"].exists, "no cards of what was done")
    }
}
