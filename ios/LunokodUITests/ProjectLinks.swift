import XCTest

/// Project links (`#project` and exact inline code `` `project` ``) open the project's chat or draft.
/// On a scratch server staged by tools/stage-project-links.py.
/// LUNOKOD_CHAT=<general chat id>; LUNOKOD_SHOTS=<dir>.
final class ProjectLinks: XCTestCase {
    private var app: XCUIApplication!

    override func setUp() { continueAfterFailure = false }

    private static func shown(_ name: String) -> String { name }

    private func projectLink(_ name: String) -> XCUIElement {
        let all = app.links.matching(NSPredicate(format: "label CONTAINS[c] %@", Self.shown(name)))
        _ = all.firstMatch.waitForExistence(timeout: 10)
        // Prefer the topmost hittable match in the visible chat area.
        return all.allElementsBoundByIndex.first { $0.isHittable } ?? all.firstMatch
    }

    private func shot(_ name: String) {
        guard let dir = ProcessInfo.processInfo.environment["LUNOKOD_SHOTS"] else { return }
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
    }

    func testPhone() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 20))
        sleep(3)
        shot("phone-general")

        let labels = app.links.allElementsBoundByIndex.map(\.label)
        print("PROJECT_LINKS", labels)
        XCTAssertTrue(labels.contains { $0.contains(Self.shown("voice-app")) }, "missing voice-app link")
        XCTAssertTrue(labels.contains { $0.contains(Self.shown("text-app")) }, "missing text-app link")
        XCTAssertTrue(labels.contains { $0.contains(Self.shown("shop-api")) }, "missing shop-api link")
        XCTAssertTrue(labels.contains { $0.contains(Self.shown("draft-project")) }, "missing draft-project link")
        XCTAssertFalse(labels.contains { $0.contains(Self.shown("not-a-project")) }, "unknown project was linked")
        XCTAssertFalse(labels.contains { $0.contains("lunokod projects") }, "command was linked")

        // 1. Tap inline-code project link -> opens voice-app
        projectLink("voice-app").tap()
        XCTAssertTrue(app.textViews.matching(NSPredicate(format: "value CONTAINS 'Голосовая диктовка готова'")).firstMatch.waitForExistence(timeout: 10), "voice-app didn't open")
        sleep(1)
        shot("phone-voice")

        // 2. Chain to #shop-api from voice-app
        projectLink("shop-api").tap()
        XCTAssertTrue(app.textViews.matching(NSPredicate(format: "value CONTAINS 'Туннель на сервере'")).firstMatch.waitForExistence(timeout: 10), "shop-api didn't open")
        sleep(1)
        shot("phone-shop-api")

        // 3. Back -> voice-app, Back -> General chat
        app.navigationBars.buttons.element(boundBy: 0).tap()
        XCTAssertTrue(app.textViews.matching(NSPredicate(format: "value CONTAINS 'Голосовая диктовка готова'")).firstMatch.waitForExistence(timeout: 8), "Back didn't return to voice-app")
        app.navigationBars.buttons.element(boundBy: 0).tap()
        XCTAssertTrue(app.textViews.matching(NSPredicate(format: "value CONTAINS 'приложение для диктовки'")).firstMatch.waitForExistence(timeout: 8), "Back didn't return to General chat")

        // 4. Tap project without a chat -> opens DraftChatView
        projectLink("draft-project").tap()
        XCTAssertTrue(app.staticTexts["draft-project"].waitForExistence(timeout: 10), "draft-project didn't open")
        sleep(1)
        shot("phone-draft")
        app.navigationBars.buttons.element(boundBy: 0).tap()
        XCTAssertTrue(app.textViews.matching(NSPredicate(format: "value CONTAINS 'приложение для диктовки'")).firstMatch.waitForExistence(timeout: 8), "Back from draft didn't return to General chat")

        // 5. Open project link from inside a Task page
        projectLink("voice-app").tap()
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 10))
        app.buttons["tasks.open"].tap()
        let taskRow = app.descendants(matching: .any).matching(identifier: "task.row").firstMatch
        XCTAssertTrue(taskRow.waitForExistence(timeout: 8), "no task row")
        taskRow.tap()
        sleep(1)
        projectLink("shop-api").tap()
        XCTAssertTrue(app.textViews.matching(NSPredicate(format: "value CONTAINS 'Туннель на сервере'")).firstMatch.waitForExistence(timeout: 10), "shop-api didn't open from task")
        sleep(1)
        shot("phone-from-task")

        // 6. Long-press context menu
        projectLink("voice-app").press(forDuration: 1.2)
        sleep(1)
        shot("phone-menu")
        XCTAssertTrue(app.buttons["Copy voice-app"].waitForExistence(timeout: 4), "no Copy menu item")
    }

    func testWide() throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        XCUIDevice.shared.orientation = .landscapeLeft
        defer { XCUIDevice.shared.orientation = .portrait }
        app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if allow.waitForExistence(timeout: 3) { allow.tap() }
        XCTAssertTrue(app.buttons["tasks.open"].waitForExistence(timeout: 20))
        sleep(3)
        shot("ipad-general")

        // 1. Tap #voice-app in split-view -> right pane switches to voice-app
        projectLink("voice-app").tap()
        XCTAssertTrue(app.textViews.matching(NSPredicate(format: "value CONTAINS 'Голосовая диктовка готова'")).firstMatch.waitForExistence(timeout: 10), "voice-app didn't open on iPad")
        sleep(1)
        shot("ipad-voice")

        // 2. Open task SidePage and tap #shop-api -> closes SidePage and switches right pane
        app.buttons["tasks.open"].tap()
        let taskRow = app.descendants(matching: .any).matching(identifier: "task.row").firstMatch
        XCTAssertTrue(taskRow.waitForExistence(timeout: 8), "no task row on iPad")
        taskRow.tap()
        sleep(1)
        projectLink("shop-api").tap()
        XCTAssertTrue(app.textViews.matching(NSPredicate(format: "value CONTAINS 'Туннель на сервере'")).firstMatch.waitForExistence(timeout: 10), "shop-api didn't open from SidePage on iPad")
        sleep(1)
        shot("ipad-from-task")
    }
}
