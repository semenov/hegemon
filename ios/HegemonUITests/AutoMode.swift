import XCTest

/// Four tasks added in an idle chat, the second continuing the first, the third one Claude can't do
/// alone: auto mode does the fourth past it; answered, the third is done too, in its own session. TOWER_CHAT=<an idle chat with no tasks>; TOWER_SHOTS=<dir>.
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
        XCTAssertTrue(app.buttons["tasks.new"].waitForExistence(timeout: 20))
        sleep(2)
        shot("idle")
        let word = "mango\(Int.random(in: 100...999))"
        for text in ["Remember the word \(word) and say OK", "Which word did I ask you to remember? Write it to word.txt",
                     "Write the phone number that only I know to phone.txt", "Write the word blue to sky.txt"] {
            Tasks.add(app, text)
        }
        sleep(1)
        shot("list")
        app.staticTexts["Which word did I ask you to remember? Write it to word.txt"].tap()
        let follows = app.switches["task.follows"].firstMatch
        XCTAssertTrue(follows.waitForExistence(timeout: 5), app.debugDescription)
        sleep(1)
        follows.coordinate(withNormalizedOffset: CGVector(dx: 0.92, dy: 0.5)).tap()
        sleep(1)
        shot("menu")
        Tasks.back(app)
        let auto = app.switches["tasks.auto"].firstMatch
        XCTAssertTrue(auto.exists, app.debugDescription)
        // The knob, at the row's right end.
        auto.coordinate(withNormalizedOffset: CGVector(dx: 0.92, dy: 0.5)).tap()
        sleep(4)
        shot("on")
        XCTAssertEqual(auto.value as? String, "1")
        let skipped = app.staticTexts["task.skipped"].firstMatch
        XCTAssertTrue(skipped.waitForExistence(timeout: 300), "nothing was blocked")
        XCTAssertTrue(app.staticTexts["Done · 3"].waitForExistence(timeout: 200), "the blocked one held up the next")
        sleep(3)
        shot("over")
        XCTAssertEqual(auto.value as? String, "0")
        skipped.tap()
        let answer = app.textFields["composer.field.task"]
        XCTAssertTrue(answer.waitForExistence(timeout: 5))
        sleep(1)
        shot("question")
        answer.tap()
        app.typeText("555-0142")
        app.buttons["composer.send.task"].tap()
        XCTAssertTrue(app.staticTexts["Done · 4"].waitForExistence(timeout: 200), "answered, but not done")
        sleep(1)
        shot("answered")
        app.staticTexts["Write the word blue to sky.txt"].firstMatch.tap()
        sleep(2)
        shot("done")
        Tasks.back(app)
        Tasks.close(app)
        sleep(2)
        shot("summary")
        XCTAssertTrue(open.exists, "no way to what's done")
        XCTAssertTrue(app.staticTexts["Back to a task"].exists)
    }
}
