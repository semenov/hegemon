import XCTest

/// An iPhone Duo unfolded and folded in the middle of a chat: the words, the keyboard and an open page stay, and where there's room the list
/// stands beside the chat (docs/duo.md). On tools/sim.sh duo with the server of `tools/stage-wide.sh serve`, tied to it before; LUNOKOD_RELAY, LUNOKOD_CHAT=<id>.
final class Duo: XCTestCase {
    @MainActor func testFold() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"], let hinge = XCUIDevice.shared.hinge else { throw XCTSkip("LUNOKOD_CHAT, on an iPhone Duo") }
        defer { hinge.angle = 0; XCUIDevice.shared.orientation = .portrait }
        hinge.angle = 0
        let app = XCUIApplication()
        app.launchArguments = ["-relay", env["LUNOKOD_RELAY"] ?? "", "-directAsked", "YES", "-openChat", chat]
        app.launch()
        let field = app.textFields["composer.field"], settings = app.buttons["list.settings"]
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        sleep(2)
        field.tap()
        for _ in 0..<5 { // what an earlier run left: on a busy Mac the first ⌘A may come too early
            field.typeKey("a", modifierFlags: .command)
            field.typeKey(.delete, modifierFlags: [])
            sleep(1)
            if (field.value as? String)?.contains("one") != true { break }
        }
        field.typeText("one ")
        XCTAssertFalse(settings.exists && settings.isHittable, "folded, the chat is alone")

        hinge.angle = .pi
        sleep(2)
        app.typeText("two ") // with no tap: the field has kept the focus
        XCTAssertEqual(field.value as? String, "one two ")
        XCTAssertGreaterThan(field.frame.minY, 200, "the box flew to the top")
        XCTAssertTrue(settings.isHittable, "the list is beside the chat")
        XCTAssertGreaterThan(field.frame.minX, settings.frame.maxX)

        hinge.angle = 0
        sleep(2)
        app.typeText("three")
        XCTAssertEqual(field.value as? String, "one two three")

        field.typeKey("a", modifierFlags: .command)
        field.typeKey(.delete, modifierFlags: [])
        hinge.angle = .pi
        sleep(2)
        settings.tap()
        let panel = app.descendants(matching: .any)["sheet.settings"].firstMatch
        let shown = panel.waitForExistence(timeout: 5) ? panel : app.staticTexts.matching(NSPredicate(format: "label IN {'Settings', 'Настройки'}")).firstMatch
        XCTAssertTrue(shown.waitForExistence(timeout: 5))
        hinge.angle = 0
        sleep(2)
        XCTAssertTrue(shown.exists, "the panel went with the fold")
    }
}
