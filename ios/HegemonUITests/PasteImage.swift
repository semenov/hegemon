import XCTest

/// Puts a picture on the clipboard, pastes it into a new sketch's composer from the edit menu
/// and checks it's attached. Needs no server. TOWER_SHOTS=<dir> saves a screenshot there.
final class PasteImage: XCTestCase {
    func testPaste() throws {
        let img = UIGraphicsImageRenderer(size: CGSize(width: 300, height: 200)).image { ctx in
            UIColor.systemTeal.setFill(); ctx.fill(CGRect(x: 0, y: 0, width: 300, height: 200))
            UIColor.systemPink.setFill(); ctx.cgContext.fillEllipse(in: CGRect(x: 100, y: 50, width: 100, height: 100))
        }
        UIPasteboard.general.image = img
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", "draft:*idea"]
        app.launch()
        _ = app.textFields.firstMatch.waitForExistence(timeout: 15)
        let field = app.textFields.firstMatch.exists ? app.textFields.firstMatch : app.textViews.firstMatch
        XCTAssertTrue(field.waitForExistence(timeout: 5), app.debugDescription)
        field.tap()
        sleep(1)
        field.tap() // a second tap on the focused field shows the edit menu
        let paste = app.descendants(matching: .any).matching(NSPredicate(format: "label == 'Paste' AND (elementType == %d OR elementType == %d)", XCUIElement.ElementType.menuItem.rawValue, XCUIElement.ElementType.button.rawValue)).firstMatch
        if !paste.waitForExistence(timeout: 3) {
            field.press(forDuration: 1)
        }
        XCTAssertTrue(paste.waitForExistence(timeout: 5), "no Paste in the menu: \(app.debugDescription)")
        paste.tap()
        XCTAssertTrue(app.images["composer.image"].waitForExistence(timeout: 5), "the picture isn't in the composer")
        if let dir = ProcessInfo.processInfo.environment["TOWER_SHOTS"] {
            try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("paste.png"))
        }
    }

    /// Text still pastes as text.
    func testPasteText() throws {
        UIPasteboard.general.string = "pasted words"
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", "draft:*idea"]
        app.launch()
        _ = app.textFields.firstMatch.waitForExistence(timeout: 15)
        let field = app.textFields.firstMatch.exists ? app.textFields.firstMatch : app.textViews.firstMatch
        field.tap()
        sleep(1)
        field.tap()
        let paste = app.descendants(matching: .any).matching(NSPredicate(format: "label == 'Paste' AND (elementType == %d OR elementType == %d)", XCUIElement.ElementType.menuItem.rawValue, XCUIElement.ElementType.button.rawValue)).firstMatch
        if !paste.waitForExistence(timeout: 3) { field.press(forDuration: 1) }
        XCTAssertTrue(paste.waitForExistence(timeout: 5))
        paste.tap()
        sleep(1)
        XCTAssertEqual(field.value as? String, "pasted words")
        XCTAssertFalse(app.images["composer.image"].exists)
    }
}
