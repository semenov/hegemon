import XCTest

/// Long-presses inline code and a code block in an answer (`-demoTables YES -demoSelect YES`)
/// and screenshots what gets selected; taps a path in inline code, which copies all of it. LUNOKOD_SHOTS=<dir> saves them there.
final class CodeSelect: XCTestCase {
    func testSelect() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments = ["-demoTables", "YES", "-demoSelect", "YES"]
        app.launch()
        sleep(2)
        func shot(_ name: String) {
            if let dir = env["LUNOKOD_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        let views = app.textViews.allElementsBoundByIndex
        print("textViews:", views.map { "\($0.frame) \($0.value as? String ?? "")".prefix(80) })
        shot("0")
        // inline code: `lunokod install` near the start of the first line
        let prose = app.textViews.element(boundBy: 0)
        prose.coordinate(withNormalizedOffset: CGVector(dx: 0.35, dy: 0.15)).press(forDuration: 1.0)
        sleep(1); shot("1-inline")
        app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.95)).tap()
        sleep(1)
        // a tap on a path in inline code copies all of it
        prose.coordinate(withNormalizedOffset: CGVector(dx: 0.3, dy: 0.5)).tap()
        usleep(300_000); shot("1b-tap")
        sleep(2)
        // the code block: a word of its first line
        let code = app.textViews.matching(NSPredicate(format: "value BEGINSWITH %@", "cd backend")).firstMatch
        code.coordinate(withNormalizedOffset: CGVector(dx: 0.2, dy: 0.25)).press(forDuration: 1.0)
        sleep(1); shot("2-code")
        // drag across both lines
        code.coordinate(withNormalizedOffset: CGVector(dx: 0.05, dy: 0.25))
            .press(forDuration: 1.0, thenDragTo: code.coordinate(withNormalizedOffset: CGVector(dx: 0.9, dy: 0.8)))
        sleep(1); shot("3-code-drag")
    }
}
