import XCTest

/// Connecting a device and the computer's email, against a scratch relay and server (docs/testing.md, "Connecting").
/// LUNOKOD_RELAY=ws://127.0.0.1:<port>, LUNOKOD_SHOTS=<dir>; LUNOKOD_RU=1: in Russian.
/// The app has to be new there (`simctl uninstall`) for testDigits and testFirst.
final class Connecting: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private var ru: Bool { env["LUNOKOD_RU"] != nil }

    private func start(_ more: [String] = []) -> XCUIApplication {
        let app = XCUIApplication()
        app.launchArguments = (env["LUNOKOD_RELAY"].map { ["-relay", $0] } ?? []) + (ru ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []) + more
        app.launch()
        return app
    }

    private func shot(_ app: XCUIApplication, _ n: String) {
        guard let dir = env["LUNOKOD_SHOTS"] else { return }
        sleep(1)
        try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent("connect-" + n + (ru ? "-ru" : "") + ".png"))
    }

    private func allow() { // notifications, at the first connection; the local network
        let b = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"].firstMatch
        if b.waitForExistence(timeout: 6) { b.tap() }
    }

    /// The first screen, as it is.
    func testFirst() {
        let app = start()
        XCTAssertTrue(app.buttons["pair.scan"].waitForExistence(timeout: 15))
        shot(app, "first")
        XCTAssertTrue(app.digitsField().waitForExistence(timeout: 5))
        shot(app, "first-digits")
    }

    /// The camera's screen (the simulator has no camera: black): the cross leads back to the page, its button to the digits with the keyboard.
    func testCamera() {
        let app = start()
        let scan = app.buttons["pair.scan"], close = app.buttons["scan.close"]
        XCTAssertTrue(scan.waitForExistence(timeout: 15))
        scan.tap()
        allow()
        XCTAssertTrue(close.waitForExistence(timeout: 10))
        sleep(1)
        shot(app, "camera")
        close.tap()
        XCTAssertTrue(close.waitForNonExistence(timeout: 5))
        XCTAssertFalse(app.textFields["pair.digits"].exists)
        scan.tap()
        XCTAssertTrue(app.buttons["scan.byHand"].waitForExistence(timeout: 10))
        app.buttons["scan.byHand"].tap()
        XCTAssertTrue(app.textFields["pair.digits"].waitForExistence(timeout: 10))
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 10))
        app.typeText("481")
        XCTAssertEqual((app.textFields["pair.digits"].value as? String)?.filter { $0 != " " }, "481")
        shot(app, "camera-digits")
    }

    /// LUNOKOD_DIGITS: a wrong code first, then the right one.
    func testDigits() throws {
        let digits = try XCTUnwrap(env["LUNOKOD_DIGITS"])
        let app = start()
        let field = app.digitsField()
        XCTAssertTrue(field.waitForExistence(timeout: 15))
        field.tap()
        let wrong = String(digits.dropLast()) + (digits.last == "0" ? "1" : "0")
        field.typeText(wrong)
        XCTAssertEqual((field.value as? String)?.filter { $0 != " " }, wrong)
        shot(app, "typed")
        app.buttons["pair.go"].tap()
        XCTAssertTrue(app.staticTexts["pair.error"].waitForExistence(timeout: 15))
        shot(app, "wrong")
        field.coordinate(withNormalizedOffset: CGVector(dx: 0.95, dy: 0.5)).tap() // the end of what's typed
        sleep(1) // the keyboard is on its way: a key typed meanwhile is lost
        let key = app.keys["Delete"]
        if key.exists, key.isHittable { key.tap() } else { field.typeText(XCUIKeyboardKey.delete.rawValue) }
        XCTAssertEqual((field.value as? String)?.filter { $0 != " " }, String(digits.dropLast()))
        field.typeText(String(digits.last!))
        sleep(1)
        XCTAssertEqual((field.value as? String)?.filter { $0 != " " }, digits)
        app.buttons["pair.go"].tap()
        allow()
        // An agent is ready there: the app begins by itself. None (the virtual Mac's): it's put off.
        let done = app.buttons["launch.done"], gear = app.buttons["list.settings"]
        let direct = app.buttons["direct.continue"] // the local network, asked about once: another computer than this device
        for _ in 0..<40 where !done.exists && !gear.exists {
            if direct.exists {
                shot(app, "directly")
                direct.tap()
                allow()
            }
            usleep(500_000)
        }
        if done.exists {
            shot(app, "agents")
            for _ in 0..<8 where !done.isHittable { app.swipeUp() }
            done.tap()
        }
        XCTAssertTrue(app.buttons["list.settings"].waitForExistence(timeout: 20))
        shot(app, "in")
        app.terminate()
        app.launch()
        XCTAssertTrue(app.buttons["list.settings"].waitForExistence(timeout: 20), "only once")
        XCTAssertFalse(done.exists)
    }

    private func settings(_ app: XCUIApplication) {
        let gear = app.buttons["list.settings"]
        XCTAssertTrue(gear.waitForExistence(timeout: 20))
        sleep(3)
        gear.tap()
        let row = app.buttons["settings.devices"]
        XCTAssertTrue(row.waitForExistence(timeout: 5))
        for _ in 0..<5 where !row.isHittable { app.swipeUp() }
        sleep(1)
    }

    /// The list, a code for another device (written to LUNOKOD_SHOTS/digits.txt), which the shell uses when LUNOKOD_OTHER=1; a rename and a removal.
    func testDevices() throws {
        let app = start()
        settings(app)
        shot(app, "settings")
        app.buttons["settings.devices"].tap()
        let add = app.buttons["devices.add"]
        XCTAssertTrue(add.waitForExistence(timeout: 10))
        shot(app, "devices")
        add.tap()
        let digits = app.staticTexts["devices.digits"]
        XCTAssertTrue(digits.waitForExistence(timeout: 10))
        shot(app, "add")
        guard env["LUNOKOD_OTHER"] != nil, let dir = env["LUNOKOD_SHOTS"] else { return }
        try digits.label.write(toFile: dir + "/digits.txt", atomically: true, encoding: .utf8)
        XCTAssertTrue(app.descendants(matching: .any)["devices.added"].waitForExistence(timeout: 60))
        shot(app, "added")
        app.buttons["Done"].tap()
        let more = app.buttons["devices.more.e2e test phone"]
        XCTAssertTrue(more.waitForExistence(timeout: 10))
        shot(app, "two")
        more.tap()
        app.buttons["Rename"].tap()
        let name = app.alerts.textFields.firstMatch
        XCTAssertTrue(name.waitForExistence(timeout: 5))
        name.typeText(" two")
        app.alerts.buttons["Save"].tap()
        let renamed = app.buttons["devices.more.e2e test phone two"]
        XCTAssertTrue(renamed.waitForExistence(timeout: 10))
        renamed.tap()
        app.buttons["Remove"].tap()
        sleep(1)
        shot(app, "remove")
        app.alerts.buttons["Remove"].tap()
        XCTAssertTrue(renamed.waitForNonExistence(timeout: 10))
    }

    /// The email: the shell opens the letter's link when LUNOKOD_SHOTS/check.txt appears.
    func testEmail() throws {
        let app = start()
        settings(app)
        app.buttons["settings.account"].tap()
        let field = app.textFields["account.mail"]
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        shot(app, "email")
        field.tap()
        field.typeText("vera@example.com")
        app.buttons["account.send"].tap()
        let check = app.staticTexts["account.check"]
        XCTAssertTrue(check.waitForExistence(timeout: 20))
        shot(app, "waiting")
        guard let dir = env["LUNOKOD_SHOTS"] else { return }
        try check.label.write(toFile: dir + "/check.txt", atomically: true, encoding: .utf8)
        XCTAssertTrue(app.staticTexts["account.now"].waitForExistence(timeout: 60))
        shot(app, "signed-in")
        app.buttons["account.erase"].tap()
        let yes = app.alerts.buttons[ru ? "Удалить" : "Delete"]
        XCTAssertTrue(yes.waitForExistence(timeout: 10))
        shot(app, "erase")
        yes.tap()
        XCTAssertTrue(app.staticTexts["account.erased"].waitForExistence(timeout: 10))
        shot(app, "erased")
    }

    // MARK: Why there's no connection

    /// Asks `tools/break-connection.sh` for something and waits until it's done.
    private func ask(_ what: String) throws {
        let dir = try XCTUnwrap(env["LUNOKOD_SHOTS"])
        let file = dir + "/ask-" + what
        try "".write(toFile: file, atomically: true, encoding: .utf8)
        for _ in 0..<60 where FileManager.default.fileExists(atPath: file) { usleep(500_000) }
        XCTAssertFalse(FileManager.default.fileExists(atPath: file), "nobody did " + what)
    }

    /// Everything that may be wrong, over a list that was connected; then a removed device connected again.
    func testWhy() throws {
        let app = start()
        allow()
        let note = app.descendants(matching: .any)["offline.note"].firstMatch
        let gear = app.buttons["list.settings"]
        XCTAssertTrue(gear.waitForExistence(timeout: 20))
        sleep(8) // the first run of the app in the simulator is slow
        XCTAssertFalse(note.exists)

        try ask("blink") // the server started anew at once
        for _ in 0..<20 { XCTAssertFalse(note.exists); usleep(500_000) }
        shot(app, "why-blink")

        try ask("server-off")
        sleep(2)
        XCTAssertFalse(note.exists)
        shot(app, "why-first")
        XCTAssertTrue(note.waitForExistence(timeout: 20))
        shot(app, "why-computer")
        for _ in 0..<20 { XCTAssertTrue(note.exists); usleep(500_000) } // steady while it tries
        gear.tap()
        for _ in 0..<4 { app.swipeUp() }
        shot(app, "why-settings")
        try ask("server-on")
        XCTAssertTrue(note.waitForNonExistence(timeout: 25))

        try ask("link-bad") // over the open settings
        open(app)
        let connect = app.alerts.buttons[ru ? "Подключить" : "Connect"]
        XCTAssertTrue(connect.waitForExistence(timeout: 10))
        shot(app, "why-link")
        connect.tap()
        XCTAssertTrue(app.alerts.staticTexts[ru ? "Не удалось подключиться" : "Couldn't connect"].waitForExistence(timeout: 25))
        shot(app, "why-link-error")
        app.alerts.buttons["OK"].tap()
        app.terminate()
        app.launch()
        XCTAssertTrue(gear.waitForExistence(timeout: 20))
        sleep(4)

        try ask("relay-off")
        XCTAssertTrue(note.waitForExistence(timeout: 30))
        shot(app, "why-relay")
        try ask("relay-on")
        XCTAssertTrue(note.waitForNonExistence(timeout: 40))

        try removed(app)
    }

    /// Only the end of `testWhy`.
    func testRemoved() throws {
        let app = start()
        allow()
        XCTAssertTrue(app.buttons["list.settings"].waitForExistence(timeout: 20))
        sleep(4)
        try removed(app)
    }

    private func removed(_ app: XCUIApplication) throws {
        let dir = try XCTUnwrap(env["LUNOKOD_SHOTS"])
        try ask("revoke")
        let again = app.buttons["offline.again"].firstMatch
        XCTAssertTrue(again.waitForExistence(timeout: 20))
        shot(app, "why-removed")
        app.buttons["list.settings"].tap()
        for _ in 0..<4 { app.swipeUp() }
        shot(app, "why-removed-settings")
        let inSettings = app.buttons.matching(identifier: "offline.again").allElementsBoundByIndex.last { $0.isHittable }
        try XCTUnwrap(inSettings).tap()
        let field = app.digitsField()
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        shot(app, "why-again")
        try ask("code")
        field.tap()
        field.typeText(try String(contentsOfFile: dir + "/code.txt", encoding: .utf8).filter(\.isNumber))
        shot(app, "why-again-typed")
        app.buttons["pair.go"].tap()
        direct(app, instead: field)
        XCTAssertTrue(field.waitForNonExistence(timeout: 25))
        XCTAssertTrue(again.waitForNonExistence(timeout: 25))
        shot(app, "why-back")
    }

    /// The page about working directly at home comes after the code, once in an app's life: Continue, and iOS asks about the local network.
    private func direct(_ app: XCUIApplication, instead field: XCUIElement) {
        let go = app.buttons["direct.continue"]
        for _ in 0..<50 where !go.exists && field.exists { usleep(500_000) }
        guard go.exists else { return }
        sleep(1)
        shot(app, "why-direct")
        go.tap()
        allow()
    }

    /// iOS asks whether to open a link that came from outside.
    private func open(_ app: XCUIApplication) {
        let b = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Open"]
        if b.waitForExistence(timeout: 4) { b.tap() }
    }
}

/// The digits' field: on the iPhone and the iPad behind a button.
extension XCUIApplication {
    func digitsField() -> XCUIElement {
        let by = buttons["pair.byHand"], field = textFields["pair.digits"]
        if by.waitForExistence(timeout: 15) { by.tap() }
        return field
    }
}
