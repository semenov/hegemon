import XCTest

/// What a task made outside its project, on its page: what stays with why, what's removed in one line.
/// LUNOKOD_MADE=1 with tools/stage-made.py's server, LUNOKOD_SHOTS=<dir> for the pictures, LUNOKOD_RU=1.
final class MadeLook: XCTestCase {
    func testLook() throws {
        continueAfterFailure = false
        let env = ProcessInfo.processInfo.environment
        try XCTSkipUnless(env["LUNOKOD_MADE"] != nil, "a staged server")
        for (key, left) in [("aa11aa", 3), ("aa22aa", 0)] {
            let app = XCUIApplication()
            app.launchArguments = (env["LUNOKOD_RU"] != nil ? ["-AppleLanguages", "(ru)", "-AppleLocale", "ru_RU"] : []) + ["-demoTask", "a1000000-1111-4222-8333-444444444444/T-" + key]
            app.launch()
            let ask = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Don’t Allow"]
            if ask.waitForExistence(timeout: 3) { ask.tap() }
            XCTAssertTrue(app.descendants(matching: .any)["made.gone"].firstMatch.waitForExistence(timeout: 20))
            sleep(1)
            Tasks.shot(app, "made-" + key + (env["LUNOKOD_RU"] != nil ? "-ru" : ""))
            XCTAssertEqual(app.descendants(matching: .any).matching(identifier: "made.left").count, left)
        }
    }
}
