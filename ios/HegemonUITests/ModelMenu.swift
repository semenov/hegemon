import XCTest

/// Opens the composer's model menu (names and descriptions from the Mac's list), picks Sonnet:
/// the pill has its name at once, whatever the version; there is no "More models". Needs TOWER_CHAT=<id>;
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
        app.textFields["composer.field"].tap() // the model pill shows in the open composer
        sleep(1)
        let pill = app.buttons.matching(NSPredicate(format: "label MATCHES '(Opus|Sonnet|Haiku|Fable|Default).*'")).firstMatch
        XCTAssertTrue(pill.waitForExistence(timeout: 10))
        pill.tap()
        shot("menu1")
        let item = app.buttons.matching(NSPredicate(format: "label MATCHES 'Sonnet [0-9.]+'")).firstMatch // the open menu comes before the pill
        XCTAssertTrue(item.waitForExistence(timeout: 5), "no Sonnet in the menu")
        let name = item.label
        item.tap()
        XCTAssertTrue(app.buttons["Default"].waitForNonExistence(timeout: 5), "the menu stayed open") // so what's left is the pill
        XCTAssertTrue(app.buttons[name].waitForExistence(timeout: 5), "the pill doesn't say \(name)")
        shot("menu2")
        app.buttons[name].tap()
        XCTAssertTrue(app.buttons["Default"].waitForExistence(timeout: 5), "the menu didn't open again")
        XCTAssertFalse(app.buttons["More models"].exists)
    }
}
