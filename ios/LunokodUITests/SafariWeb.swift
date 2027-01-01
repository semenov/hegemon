import XCTest

/// The page for other devices in Safari itself (docs/web-app.md, From other devices), run by tools/safari-web.sh: tied by the digits, loaded anew,
/// Safari closed and opened again, taken off. LUNOKOD_PAGE=<its address>, LUNOKOD_SHOTS=<dir>; the digits are in <dir>/code.txt.
final class SafariWeb: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private let s = XCUIApplication(bundleIdentifier: "com.apple.mobilesafari")

    private func shot(_ n: String) {
        try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: env["LUNOKOD_SHOTS"]! + "/safari-" + n + ".png"))
    }
    private func open(_ hash: String = "") { s.open(URL(string: env["LUNOKOD_PAGE"]! + hash)!); sleep(3) }
    private func there(_ e: XCUIElement, _ n: String, _ time: TimeInterval = 30) {
        let ok = e.waitForExistence(timeout: time)
        shot(n)
        XCTAssertTrue(ok, n + "\n" + s.debugDescription)
    }
    private var connected: XCUIElement { s.webViews.staticTexts["Connected"].firstMatch }
    private var digits: XCUIElement { s.webViews.textFields.firstMatch }

    func testKept() throws {
        continueAfterFailure = false
        s.launch()
        open()
        there(digits, "1-begin")
        digits.tap()
        digits.typeText(try String(contentsOfFile: env["LUNOKOD_SHOTS"]! + "/code.txt", encoding: .utf8).trimmingCharacters(in: .whitespacesAndNewlines))
        s.webViews.buttons["Connect"].firstMatch.tap()
        XCTAssertTrue(digits.waitForNonExistence(timeout: 30), s.debugDescription)
        open("#/computer")
        there(connected, "2-tied")
        // A page begun anew has only what's stored
        s.terminate(); s.launch()
        open("?anew#/computer")
        there(connected, "3-anew")
        s.webViews.buttons["Disconnect this browser"].firstMatch.tap()
        let sure = s.webViews.buttons["Disconnect"].firstMatch
        there(sure, "4-sure", 10)
        sure.tap()
        there(digits, "5-off")
        s.terminate(); s.launch()
        open("?gone")
        there(digits, "6-gone")
    }
}
