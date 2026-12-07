import XCTest

/// Opens the composer's model menu (names and descriptions from the Mac's list), picks Sonnet:
/// the pill says "Sonnet 5.5" at once; then opens "More models". Needs TOWER_CHAT=<id>;
/// TOWER_SHOTS=<dir> saves screenshots there.
final class ModelMenu: XCTestCase {
    func testMenu() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["TOWER_CHAT"] ?? ""]
        app.launch()
        func shot(_ name: String) {
            sleep(1)
            if let dir = env["TOWER_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        sleep(4)
        app.textFields.firstMatch.tap() // the model pill shows in the open composer
        sleep(1)
        let pill = app.buttons.matching(NSPredicate(format: "label MATCHES '(Opus|Sonnet|Haiku|Fable|Default).*'")).firstMatch
        XCTAssertTrue(pill.waitForExistence(timeout: 10))
        pill.tap()
        shot("menu1")
        app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'Sonnet 5.5'")).firstMatch.tap()
        XCTAssertTrue(app.buttons["Sonnet 5.5"].waitForExistence(timeout: 5))
        shot("menu2")
        app.buttons["Sonnet 5.5"].tap()
        app.buttons["More models"].firstMatch.tap()
        shot("menu3")
    }
}
