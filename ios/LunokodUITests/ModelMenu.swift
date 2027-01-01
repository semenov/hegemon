import XCTest

/// The panel where a model and its effort are picked (ModelSheet), for the tests that go through it.
enum ModelPanel {
    static func row(_ app: XCUIApplication, _ model: String) -> XCUIElement {
        app.buttons.matching(NSPredicate(format: "identifier == 'model.row' AND label BEGINSWITH %@", model)).firstMatch
    }

    /// With the panel open: the agent's tab, the model, then its button, Done or Switch.
    static func pick(_ app: XCUIApplication, _ agent: String?, _ model: String, effort: String? = nil, close: Bool = true) {
        XCTAssertTrue(app.buttons["model.done"].waitForExistence(timeout: 5), "no panel of models")
        if let agent, app.buttons["model.agent." + agent].exists { app.buttons["model.agent." + agent].tap() }
        let r = row(app, model)
        XCTAssertTrue(r.waitForExistence(timeout: 5), "no \(model) in the panel")
        for _ in 0..<4 where !r.isHittable || r.frame.maxY > app.buttons["model.done"].frame.minY - 20 {
            let from = app.buttons.matching(identifier: "model.row").element(boundBy: 2).coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5))
            from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 0, dy: -150)))
        }
        r.tap()
        if let effort { app.buttons["model.effort." + effort].tap() }
        if close { sleep(1); app.buttons["model.done"].tap() }
    }
}

/// The composer's button says the model and its effort; the panel it opens: the model, the effort, the agents' models, a model
/// without the effort chosen before, and the question before a switch in the same panel. No model is called. LUNOKOD_CHAT=<a Claude
/// chat that isn't at work>, on a scratch server that has asked all four agents; LUNOKOD_SHOTS=<dir>, LUNOKOD_RU=1.
final class ModelMenu: XCTestCase {
    func testPanel() throws {
        let env = ProcessInfo.processInfo.environment, ru = env["LUNOKOD_RU"] != nil, pre = ru ? "ru-" : ""
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", env["LUNOKOD_CHAT"] ?? ""] + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : [])
        app.launch()
        func shot(_ n: String) { sleep(1); Tasks.shot(app, pre + "models-" + n) }
        let pill = app.buttons["composer.model"], field = app.textFields["composer.field"]
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        sleep(3)
        field.tap()
        XCTAssertTrue(pill.waitForExistence(timeout: 10))
        shot("pill")
        pill.tap()
        shot("claude")
        XCTAssertFalse(app.buttons["More models"].exists)
        ModelPanel.pick(app, "Claude", "Sonnet", effort: "high")
        XCTAssertTrue(app.buttons["model.done"].waitForNonExistence(timeout: 5))
        sleep(1)
        XCTAssertTrue(pill.label.hasPrefix("Sonnet") && pill.label.hasSuffix("· High"), pill.label)
        shot("picked")
        // Kept for another model of Claude's, and a swipe down is as good as Done.
        pill.tap()
        ModelPanel.pick(app, nil, "Haiku", close: false)
        XCTAssertTrue(app.buttons["model.effort.high"].isSelected, "the effort is lost with the model")
        app.buttons["model.effort.max"].tap()
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.2)).tap()
        XCTAssertTrue(app.buttons["model.done"].waitForNonExistence(timeout: 5))
        sleep(1)
        XCTAssertTrue(pill.label.hasPrefix("Haiku") && pill.label.hasSuffix("· Max"), pill.label)
        pill.tap()
        for a in ["Codex", "OpenCode", "Antigravity"] {
            app.buttons["model.agent." + a].tap()
            shot(a.lowercased())
        }
        // Each once.
        XCTAssertEqual(app.buttons.matching(NSPredicate(format: "identifier == 'model.row' AND label BEGINSWITH 'Gemini Neon'")).count, 1)
        ModelPanel.pick(app, "Codex", "GPT-6.2 Astra", effort: "ultra", close: false)
        shot("codex-ultra")
        app.buttons["model.done"].tap()
        XCTAssertTrue(app.buttons["switch.go"].waitForExistence(timeout: 5))
        shot("ask")
        app.buttons["switch.cancel"].tap()
        XCTAssertTrue(app.buttons["model.done"].waitForExistence(timeout: 5), "Cancel doesn't lead back")
        shot("back")
        ModelPanel.pick(app, "Antigravity", "Gemini Neon", effort: "low")
        XCTAssertTrue(app.buttons["switch.go"].waitForExistence(timeout: 5))
        shot("ask-google")
        app.buttons["switch.go"].tap()
        XCTAssertTrue(app.buttons["switch.go"].waitForNonExistence(timeout: 5))
        sleep(2)
        XCTAssertEqual(pill.label, "Gemini Neon · Low")
        shot("google")
    }
}
