import XCTest

/// Settings › Deleted chats: the first one is restored, and is on the list again. A scratch server where the project
/// LUNOKOD_PROJECT was deleted last; LUNOKOD_SHOTS=<dir> keeps a picture; LUNOKOD_RUSSIAN=1 only looks, in Russian.
final class DeletedChats: XCTestCase {
    @MainActor func testRestore() throws {
        let env = ProcessInfo.processInfo.environment
        guard let project = env["LUNOKOD_PROJECT"] else { throw XCTSkip("LUNOKOD_PROJECT") }
        let app = XCUIApplication()
        let russian = env["LUNOKOD_RUSSIAN"] != nil
        if russian { app.launchArguments += ["-AppleLanguages", "(ru)"] }
        app.launch()
        let gear = app.buttons["list.settings"], row = app.buttons["settings.deleted"]
        XCTAssertTrue(gear.waitForExistence(timeout: 30))
        gear.tap()
        XCTAssertTrue(row.waitForExistence(timeout: 20))
        for _ in 0..<6 where !row.isHittable { app.swipeUp() }
        shot(env, "settings")
        row.tap()
        let restore = app.buttons["deleted.restore"].firstMatch
        XCTAssertTrue(restore.waitForExistence(timeout: 20))
        Thread.sleep(forTimeInterval: 1)
        shot(env, "deleted")
        if russian { return }
        let left = app.buttons.matching(identifier: "deleted.restore").count
        restore.tap()
        XCTAssertTrue(app.staticTexts["Restored"].waitForExistence(timeout: 20))
        XCTAssertEqual(app.buttons.matching(identifier: "deleted.restore").count, left - 1)
        shot(env, "restored")
        app.terminate()
        app.launch()
        XCTAssertTrue(gear.waitForExistence(timeout: 30))
        let back = app.buttons["row." + project].firstMatch
        for _ in 0..<6 where !back.waitForExistence(timeout: 3) { app.swipeUp() } // the list makes only the rows near the screen
        XCTAssertTrue(back.exists)
        shot(env, "list")
    }

    @MainActor private func shot(_ env: [String: String], _ name: String) {
        guard let dir = env["LUNOKOD_SHOTS"] else { return }
        try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir + "/\(name).png"))
    }
}
