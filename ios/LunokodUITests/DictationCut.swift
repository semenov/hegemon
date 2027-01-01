import XCTest

/// The microphone taken away in the middle of a dictation (docs/dictation.md, Cut off): a file instead of the microphone, and the system's
/// notices sent by the app itself. TEST_RUNNER_LUNOKOD_CHAT, LUNOKOD_WAVS (long.wav, ~16 s), LUNOKOD_SHOTS.
final class DictationCut: XCTestCase {
    private let app = XCUIApplication()
    private let env = ProcessInfo.processInfo.environment
    private var mic: XCUIElement { app.buttons["composer.mic"].firstMatch }
    private var field: XCUIElement { app.textFields["composer.field"].firstMatch }
    private var discard: XCUIElement { app.buttons["dictation.discard"] }
    private var cut: XCUIElement { app.descendants(matching: .any).matching(NSPredicate(format: "label == 'Not recording'")).firstMatch }

    private func dictate(_ more: [String]) {
        app.launchArguments = ["-openChat", env["LUNOKOD_CHAT"] ?? "", "-demoDictateFile", (env["LUNOKOD_WAVS"] ?? "") + "/long.wav", "-composerDrafts", "{}"] + more
        app.launch()
        XCTAssertTrue(field.waitForExistence(timeout: 15))
        sleep(1)
        mic.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
    }

    func testGoesOn() {
        dictate(["-demoDictateCut", "5", "-demoDictateBack", "3"])
        XCTAssertTrue(cut.waitForExistence(timeout: 8), "nothing says that it doesn't record")
        Tasks.shot(app, "cut-1")
        let before = app.descendants(matching: .any)["dictation.text"].firstMatch.label
        XCTAssertTrue(cut.waitForNonExistence(timeout: 8), "it doesn't go on")
        sleep(8)
        Tasks.shot(app, "cut-2")
        mic.tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 30))
        let all = field.value as? String ?? ""
        print("CUT: \(before) | \(all)")
        XCTAssertGreaterThan(before.count, 10)
        XCTAssertGreaterThan(all.count, before.count + 20, "what was said after isn't there")
    }

    /// The call lasts too long: two minutes, then the text is in the field and the reason is said.
    func testGivesUp() {
        dictate(["-demoDictateCut", "5"])
        XCTAssertTrue(cut.waitForExistence(timeout: 8))
        let alert = app.alerts["Dictation"]
        XCTAssertTrue(alert.waitForExistence(timeout: 130), "it waits forever")
        Tasks.shot(app, "cut-3")
        alert.buttons.firstMatch.tap()
        XCTAssertGreaterThan((field.value as? String ?? "").count, 10, "what was said is lost")
    }
}
