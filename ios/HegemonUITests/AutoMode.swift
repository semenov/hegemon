import XCTest

/// Three tasks added from the chat's panel, the second continuing the first, the third one Claude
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
            if !new.exists {
                app.buttons["chat.title"].firstMatch.tap()
                let row = app.buttons["session.task"]
                XCTAssertTrue(row.waitForExistence(timeout: 5), app.debugDescription)
                sleep(1)
                if i == 0 { shot("panel") }
                row.tap()
                XCTAssertTrue(new.waitForExistence(timeout: 5), "no tab")
                sleep(1)
            } else { new.tap() }
            XCTAssertTrue(new.isSelected)
            field.tap()
            app.typeText(text)
            app.buttons["composer.send"].tap()
            XCTAssertTrue(app.buttons["Tasks · \(i + 1)"].waitForExistence(timeout: 10))
        }
        open.tap()
        XCTAssertTrue(app.buttons["task.start"].firstMatch.waitForExistence(timeout: 5))
        sleep(1)
        app.buttons.matching(identifier: "task.more").element(boundBy: 1).tap()
        sleep(1)
        shot("menu")
        app.buttons["Continues the previous one"].firstMatch.tap()
        sleep(1)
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
