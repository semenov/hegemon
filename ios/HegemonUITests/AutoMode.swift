import XCTest

/// Three tasks added in an idle chat, the second continuing the first, the third one Claude
/// can't do alone; auto mode does two and skips one. TOWER_CHAT=<an idle chat with no tasks>; TOWER_SHOTS=<dir>.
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
        let field = app.textFields.firstMatch, new = app.buttons["tasks.new"], open = app.buttons["tasks.open"]
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        sleep(2)
        let word = "mango\(Int.random(in: 100...999))"
        for (i, text) in ["Remember the word \(word) and say OK", "Which word did I ask you to remember? Write it to word.txt",
                          "Write the phone number I will tell you tomorrow to phone.txt"].enumerated() {
            XCTAssertTrue(new.waitForExistence(timeout: 5), "no + Task in an idle chat")
            if i == 0 { shot("idle") }
            new.tap()
            sleep(1)
            XCTAssertTrue(new.isSelected)
            field.tap()
            app.typeText(text)
            if i == 1 { shot("typing") }
            app.buttons["composer.send"].tap()
            XCTAssertTrue(app.buttons["Tasks · \(i + 1)"].waitForExistence(timeout: 10))
        }
        sleep(2)
        shot("tab")
        open.tap()
        XCTAssertTrue(app.buttons["task.start"].firstMatch.waitForExistence(timeout: 5))
        sleep(1)
        app.staticTexts["Which word did I ask you to remember? Write it to word.txt"].tap()
        let follows = app.switches["task.follows"].firstMatch
        XCTAssertTrue(follows.waitForExistence(timeout: 5), app.debugDescription)
        sleep(1)
        follows.coordinate(withNormalizedOffset: CGVector(dx: 0.92, dy: 0.5)).tap()
        sleep(1)
        shot("menu")
        app.swipeDown(velocity: .fast)
        sleep(2)
        shot("list")
        let auto = app.switches["tasks.auto"].firstMatch
        XCTAssertTrue(auto.exists, app.debugDescription)
        // The knob, at the row's right end.
        auto.coordinate(withNormalizedOffset: CGVector(dx: 0.92, dy: 0.5)).tap()
        sleep(4)
        shot("on")
        XCTAssertEqual(auto.value as? String, "1")
        let skipped = app.staticTexts["task.skipped"].firstMatch
        XCTAssertTrue(skipped.waitForExistence(timeout: 300), "nothing was skipped")
        sleep(3)
        shot("over")
        XCTAssertEqual(app.buttons.matching(identifier: "task.start").count, 1)
        XCTAssertEqual(auto.value as? String, "0")
        app.swipeDown(velocity: .fast)
        sleep(2)
        shot("summary")
    }
}
