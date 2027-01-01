import XCTest

#if !targetEnvironment(macCatalyst) // notifications and the home screen

/// What must not be lost or done twice where two things meet (docs/testing.md): tools/seams.sh beside it, LUNOKOD_SHOTS=<dir>/shots.
final class Seams: XCTestCase {
    private var dir: String { ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] ?? "" }
    private static func id(_ n: Int) -> String { "dddddddd-\(n)\(n)\(n)\(n)-4222-8333-444444444444" }
    private let board = XCUIApplication(bundleIdentifier: "com.apple.springboard"), app = XCUIApplication()
    override func setUpWithError() throws { continueAfterFailure = false; if dir.isEmpty { throw XCTSkip("LUNOKOD_SHOTS") } }

    private func ask(_ what: String, _ data: Data = Data()) throws {
        let f = URL(fileURLWithPath: dir + "/ask-" + what)
        try data.write(to: f, options: .atomic)
        for _ in 0..<100 where FileManager.default.fileExists(atPath: f.path) { usleep(300_000) }
    }
    private func shot(_ n: String) { try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: "\(dir)/\(n).png")) }
    /// How many times the agent was given it.
    private func heard(_ s: String) -> Int { ((try? String(contentsOfFile: dir + "/heard.txt", encoding: .utf8)) ?? "").components(separatedBy: s).count - 1 }
    private func until(_ s: Int, _ what: () -> Bool) -> Bool { for _ in 0..<(s * 2) { if what() { return true }; usleep(500_000) }; return what() }
    private func launch(_ n: Int?, _ more: [String] = []) {
        app.launchArguments = ["-directAsked", "YES", "-AppleLanguages", "(en)"] + (n.map { ["-openChat", Self.id($0)] } ?? []) + more
        app.launch()
        let allow = board.buttons["Allow"]
        if allow.waitForExistence(timeout: 4) { allow.tap() }
    }

    /// Three messages, the server killed while the agent is at the first: the two that waited say so, and sent again each gets to the agent once.
    func testQueue() throws {
        launch(4)
        let field = app.descendants(matching: .any)["composer.field"].firstMatch
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        let all = ["Paint the gate", "Mend the fence", "Water the roses"]
        for m in all { field.tap(); field.typeText(m); app.buttons["composer.send"].tap(); sleep(1) }
        shot("queue-sent")
        try ask("crash")
        let again = app.buttons.matching(identifier: "message.again")
        XCTAssertTrue(until(60) { again.count == 2 }, "\(again.count) say they weren't answered")
        shot("queue-crashed")
        app.terminate(); launch(4)
        XCTAssertTrue(until(20) { again.count == 2 }, "gone after a new start")
        again.element(boundBy: 0).tap()
        XCTAssertTrue(until(20) { again.count == 1 })
        again.element(boundBy: 0).tap()
        XCTAssertTrue(until(60) { all.allSatisfy { heard($0) > 0 } }, "not all of them came: \(all.map(heard))")
        sleep(15)
        shot("queue-after")
        XCTAssertEqual(all.map(heard), [1, 1, 1])
        XCTAssertEqual(again.count, 0)
    }

    private func note(_ n: Int, _ title: String, _ about: [String: Any], press: String) throws {
        var d: [String: Any] = ["title": title]
        d.merge(about) { $1 }
        try ask("note\(n)", JSONSerialization.data(withJSONObject: d))
        let b = board.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", title)).firstMatch
        XCTAssertTrue(b.waitForExistence(timeout: 15), "no banner: \(title)")
        b.press(forDuration: 1.5)
        let button = board.buttons[press]
        XCTAssertTrue(button.waitForExistence(timeout: 8), "no button \(press)")
        shot("note-\(n)")
        button.tap()
    }

    /// The app closed: a permission and a stop that are over by now press nothing, and it's said so; an open question takes its answer once.
    func testNotes() throws {
        launch(3, ["-demoButtons", "Yes, buy and move|No, leave it as it is"])
        XCTAssertTrue(app.descendants(matching: .any)["composer.field"].firstMatch.waitForExistence(timeout: 20))
        sleep(2)
        app.terminate()
        let over = board.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", "the question is over already")).firstMatch
        try note(1, "Old permission", ["chat": Self.id(3), "do": "allow", "to": "a/\(Self.id(3))/c1", "agent": "claude"], press: "Allow")
        XCTAssertTrue(over.waitForExistence(timeout: 30), "it isn't said that it's over")
        shot("note-over"); sleep(7)
        try note(2, "Old stop", ["chat": Self.id(2), "do": "go", "to": "s/\(Self.id(2))/123"], press: "Go on")
        XCTAssertTrue(over.waitForExistence(timeout: 30), "it isn't said that it's over"); sleep(7)
        try note(3, "Open question", ["chat": Self.id(1), "do": "pick", "to": "q/\(Self.id(1))/a2", "agent": "claude", "picks": ["Yes, buy and move", "No, leave it as it is"]], press: "Yes, buy and move")
        XCTAssertTrue(until(40) { heard("Yes, buy and move") > 0 }, "the answer didn't come")
        launch(3)
        XCTAssertTrue(app.descendants(matching: .any)["composer.field"].firstMatch.waitForExistence(timeout: 20)); sleep(3)
        shot("note-held") // the step still asks
    }

    /// A project deleted from its chat's panel, brought back in the settings, and its chat is as it was.
    func testDelete() throws {
        launch(1)
        let title = app.buttons["chat.title"].firstMatch
        XCTAssertTrue(title.waitForExistence(timeout: 20)); sleep(1)
        title.tap()
        let delete = app.buttons["session.delete"]
        XCTAssertTrue(delete.waitForExistence(timeout: 8))
        delete.tap()
        let sure = app.alerts.buttons.matching(NSPredicate(format: "label IN {'Move to Trash', 'Delete'}")).firstMatch
        XCTAssertTrue(sure.waitForExistence(timeout: 30))
        shot("delete-asks")
        sure.tap()
        XCTAssertTrue(title.waitForNonExistence(timeout: 60)); sleep(2)
        shot("delete-done")
        launch(nil)
        let gear = app.buttons["list.settings"], row = app.buttons["settings.deleted"], back = app.buttons["deleted.restore"].firstMatch
        XCTAssertTrue(gear.waitForExistence(timeout: 20))
        gear.tap()
        XCTAssertTrue(row.waitForExistence(timeout: 20))
        for _ in 0..<6 where !row.isHittable { app.swipeUp() }
        row.tap()
        XCTAssertTrue(back.waitForExistence(timeout: 20))
        back.tap()
        XCTAssertTrue(app.staticTexts["Restored"].waitForExistence(timeout: 30))
        shot("delete-restored")
        launch(1)
        let said = app.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", "What about step 13?", "What about step 13?")).firstMatch
        XCTAssertTrue(said.waitForExistence(timeout: 20), "the chat isn't what it was"); sleep(1)
        shot("delete-back")
    }
}
#endif
