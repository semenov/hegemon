import XCTest

/// Projects around clean repositories (docs/workshop.md, Trying it). TOWER_SHOTS=<dir> saves screenshots there; TOWER_RU=1 in Russian.
final class AroundRepos: XCTestCase {
    private let env = ProcessInfo.processInfo.environment

    private func start(_ more: [String] = []) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchArguments = more + (env["TOWER_RU"] == nil ? [] : ["-AppleLanguages", "(ru)"])
        app.launch()
        return app
    }

    private func shot(_ app: XCUIApplication, _ n: String) {
        guard let dir = env["TOWER_SHOTS"] else { return }
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("around-" + n + ".png"))
    }

    /// New, "Around repositories", an address, Create. TOWER_REPO=<an address the server can clone>.
    func testNew() throws {
        let app = start(["-openChat", "draft:*new"])
        let open = app.buttons["draft.repos"]
        XCTAssertTrue(open.waitForExistence(timeout: 15))
        shot(app, "1-draft")
        open.tap()
        let field = app.descendants(matching: .any)["around.links"].firstMatch
        XCTAssertTrue(field.waitForExistence(timeout: 5))
        XCTAssertFalse(app.buttons["around.go"].isEnabled)
        sleep(1)
        shot(app, "2-sheet")
        field.tap()
        field.typeText(env["TOWER_REPO"] ?? "nonsense")
        sleep(1)
        shot(app, "3-typed")
        app.buttons["around.go"].tap()
        if env["TOWER_REPO"] == nil { // said where one looks
            XCTAssertTrue(app.staticTexts.containing(NSPredicate(format: "label CONTAINS 'nonsense'")).firstMatch.waitForExistence(timeout: 15))
        } else {
            XCTAssertTrue(app.textFields["composer.field"].waitForExistence(timeout: 20))
            sleep(3)
        }
        shot(app, "4-after")
    }

    /// The word in the draft of a project whose repository others work in, what it opens, and putting it away.
    /// TOWER_PROJECT=<such a project, without a chat, its word not put away yet>.
    func testWord() throws {
        guard let project = env["TOWER_PROJECT"] else { throw XCTSkip("TOWER_PROJECT") }
        let app = start(["-openChat", "draft:" + project])
        let how = app.buttons["around.how"]
        XCTAssertTrue(how.waitForExistence(timeout: 15))
        sleep(1)
        shot(app, "5-word")
        how.tap()
        XCTAssertTrue(app.buttons["around.go"].waitForExistence(timeout: 5))
        sleep(1)
        shot(app, "6-how")
        app.swipeUp()
        sleep(1)
        shot(app, "7-how-end")
        app.swipeDown(velocity: .fast)
        app.swipeDown(velocity: .fast)
        let no = app.buttons["around.no"]
        XCTAssertTrue(no.waitForExistence(timeout: 5))
        no.tap()
        XCTAssertTrue(how.waitForNonExistence(timeout: 5))
    }

    /// The repositories in the panel of a chat's project. TOWER_CHAT=<its id>, TOWER_REPONAME=<one of them>.
    func testPanel() throws {
        guard let chat = env["TOWER_CHAT"], let name = env["TOWER_REPONAME"] else { throw XCTSkip("TOWER_CHAT") }
        let app = start(["-openChat", chat])
        let title = app.buttons["chat.title"]
        XCTAssertTrue(title.waitForExistence(timeout: 15))
        title.tap()
        let row = app.buttons["around.repos"]
        XCTAssertTrue(row.waitForExistence(timeout: 10))
        sleep(1)
        shot(app, "8-panel")
        row.tap()
        XCTAssertTrue(app.descendants(matching: .any)["repo." + name].firstMatch.waitForExistence(timeout: 10))
        sleep(1)
        shot(app, "9-repos")
    }
}
