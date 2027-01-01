import XCTest

/// Numbers of tasks that exist are violet in the composer's field, a mistyped one isn't, and the text stays as typed.
/// On a server staged by stage-tasks.py and stage-task-links.py. LUNOKOD_CHAT=<lunokod's chat there>; LUNOKOD_SHOTS=<dir>.
final class FieldKeys: XCTestCase {
    private let app = XCUIApplication()
    private var field: XCUIElement { app.textFields["composer.field"].firstMatch }
    private var value: String { field.value as? String ?? "" }

    private func launch(_ draft: String = "", _ more: [String] = []) throws {
        guard let chat = ProcessInfo.processInfo.environment["LUNOKOD_CHAT"] else { throw XCTSkip("LUNOKOD_CHAT not set") }
        continueAfterFailure = true
        app.launchArguments = ["-openChat", chat, "-composerDrafts", draft.isEmpty ? "{}" : "{\"\(chat)\" = \"\(draft)\";}"] + more
        app.launch()
        XCTAssertTrue(field.waitForExistence(timeout: 20))
        sleep(3)
    }

    /// Whether there's violet in the field, by the pixels of a part of it (0...1 across).
    private func violet(_ name: String, _ part: ClosedRange<CGFloat> = 0...1) -> Bool {
        Tasks.shot(app, "field-" + name)
        let img = field.screenshot().image.cgImage!
        let w = img.width, h = img.height
        var px = [UInt8](repeating: 0, count: w * h * 4)
        let ctx = CGContext(data: &px, width: w, height: h, bitsPerComponent: 8, bytesPerRow: w * 4,
                            space: CGColorSpace(name: CGColorSpace.sRGB)!, bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)!
        ctx.draw(img, in: CGRect(x: 0, y: 0, width: w, height: h))
        var n = 0
        for y in 0..<h { for x in Int(CGFloat(w) * part.lowerBound)..<Int(CGFloat(w) * part.upperBound) {
            let i = (y * w + x) * 4
            if abs(Int(px[i]) - 0x9D) < 24, abs(Int(px[i + 1]) - 0x8C) < 24, px[i + 2] > 225 { n += 1 }
        } }
        print("VIOLET", name, n, value)
        return n > 60
    }

    func testTyped() throws {
        try launch()
        field.tap()
        sleep(1)
        field.typeText("See hgm-uuzmj")
        XCTAssertFalse(violet("part"))
        field.typeText("6")
        sleep(1)
        XCTAssertTrue(violet("typed"))
        field.typeText(" and more after it")
        XCTAssertTrue(violet("after"))
        XCTAssertFalse(violet("after-right", 0.5...1), "what's typed after is violet too")
        field.typeText(" on a second line, then hgm-oldabc, long done")
        sleep(3) // the Mac is asked
        XCTAssertTrue(violet("two"))
        XCTAssertEqual(value, "See hgm-uuzmj6 and more after it on a second line, then hgm-oldabc, long done")
    }

    func testMistyped() throws {
        try launch()
        field.tap()
        sleep(1)
        field.typeText("See hgm-zzzzzz here")
        sleep(3)
        XCTAssertFalse(violet("none"))
    }

    /// One the app has to ask the Mac about, with nothing typed after it.
    func testAsked() throws {
        try launch()
        field.tap()
        sleep(1)
        field.typeText("hgm-oldabc")
        sleep(3)
        XCTAssertTrue(violet("asked"))
    }

    /// One letter of it gone, the color goes; put back, it's back.
    func testChanged() throws {
        try launch()
        field.tap()
        sleep(1)
        field.typeText("hgm-uuzmj6")
        sleep(1)
        XCTAssertTrue(violet("whole"))
        field.typeText(XCUIKeyboardKey.delete.rawValue)
        XCTAssertFalse(violet("cut"))
        field.typeText("6")
        XCTAssertTrue(violet("again"))
        field.typeText("7")
        XCTAssertFalse(violet("longer"))
    }

    /// More lines than the field shows: the number on the last, then scrolled up to the one on the first.
    func testLong() throws {
        try launch("hgm-uuzmj6 first" + (1...14).map { "\\nline \($0)" }.joined() + "\\nlast hgm-uuzmj6")
        field.tap()
        sleep(1)
        field.swipeUp()
        sleep(1)
        XCTAssertTrue(violet("long-end"))
        field.swipeDown()
        sleep(1)
        XCTAssertTrue(violet("long-start"))
    }

    /// Autocorrection goes on around a number and leaves it alone.
    func testCorrected() throws {
        try launch()
        field.tap()
        sleep(1)
        field.typeText("hgm-uuzmj6 and ")
        let kb = app.keyboards.firstMatch
        for _ in 0..<3 where !kb.keys["b"].exists && !kb.keys["B"].exists { app.buttons["Next keyboard"].tap(); sleep(1) } // the last one used may be Russian
        // On the keyboard's own keys: what's typed by typeText isn't corrected.
        for c in "becuase" {
            let low = kb.keys[String(c)] // capital until the first one is tapped
            (low.exists ? low : kb.keys[String(c).uppercased()]).tap()
        }
        kb.keys["space"].tap()
        sleep(1)
        XCTAssertTrue(violet("corrected"))
        XCTAssertEqual(value.trimmingCharacters(in: .whitespaces).lowercased(), "hgm-uuzmj6 and because")
    }

    func testDraft() throws {
        try launch("hgm-uuzmj6: from before, and hgm-zzzzzz")
        XCTAssertTrue(violet("draft"))
        XCTAssertFalse(violet("draft-right", 0.7...1))
        field.tap()
        sleep(1)
        XCTAssertTrue(violet("draft-open"))
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.8, dy: 0.18))
            .press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.8, dy: 0.4)))
        sleep(2)
        XCTAssertTrue(violet("draft-closed"))
    }

    /// Pasted, selected, copied and undone. The clipboard's text is this test's.
    func testPaste() throws {
        UIPasteboard.general.string = "Pasted hgm-uuzmj6 whole"
        try launch()
        func menu(_ name: String) -> XCUIElement { app.menuItems[name].firstMatch }
        field.tap()
        sleep(1)
        field.tap()
        XCTAssertTrue(menu("Paste").waitForExistence(timeout: 4))
        menu("Paste").tap()
        sleep(1)
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow Paste"]
        if allow.waitForExistence(timeout: 2) { allow.tap() }
        sleep(1)
        XCTAssertEqual(value, "Pasted hgm-uuzmj6 whole")
        XCTAssertTrue(violet("pasted"))
        field.tap()
        if !menu("Select All").waitForExistence(timeout: 2) { field.tap() }
        menu("Select All").tap()
        sleep(1)
        Tasks.shot(app, "field-selected")
        menu("Cut").tap()
        sleep(1)
        XCTAssertNotEqual(value, "Pasted hgm-uuzmj6 whole")
        field.typeKey("z", modifierFlags: .command)
        sleep(1)
        XCTAssertEqual(value, "Pasted hgm-uuzmj6 whole", "not undone")
        XCTAssertTrue(violet("undone"))
    }

    /// Dictated after a number: it's violet while the words are heard and after Stop. LUNOKOD_WAVS as for DictationStop.
    func testDictated() throws {
        guard let wavs = ProcessInfo.processInfo.environment["LUNOKOD_WAVS"] else { throw XCTSkip("LUNOKOD_WAVS not set") }
        try launch("hgm-uuzmj6: ", ["-demoDictateFile", wavs + "/short.wav"])
        let mic = app.buttons["composer.mic"], discard = app.buttons["dictation.discard"]
        mic.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
        sleep(4)
        Tasks.shot(app, "field-dictating")
        mic.tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 30))
        sleep(1)
        XCTAssertTrue(violet("dictated"))
        XCTAssertGreaterThan(value.count, 14)
    }
}
