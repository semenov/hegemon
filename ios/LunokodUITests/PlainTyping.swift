import XCTest

/// "--" and quotes tapped on the keyboard stay as typed in the composer. Needs no server.
final class PlainTyping: XCTestCase {
    func testTyped() throws {
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", "draft:*new", "-composerDrafts", "{}"]
        app.launch()
        let field = app.textFields["composer.field"].firstMatch
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        field.tap()
        let kb = app.keyboards.firstMatch
        // On the keyboard's own keys: what's typed by typeText isn't replaced. "1" shows which half of the keyboard is up.
        XCTAssertTrue(kb.waitForExistence(timeout: 5))
        if !kb.keys["1"].exists { (kb.keys["numbers"].exists ? kb.keys["numbers"] : kb.keys["more"]).firstMatch.tap() }
        for k in ["1", "-", "-", "2", "\"", "3", "\""] { kb.keys[k].firstMatch.tap() }
        sleep(1)
        XCTAssertEqual(field.value as? String, "1--2\"3\"")
    }
}
