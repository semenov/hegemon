import XCTest

/// The speech model on the device: the question, the screen of its loading, leaving it and coming back, the first dictation, another app in
/// the middle of one (docs/dictation.md, On the iPhone). A scratch relay with the model in <data>/models and a server tied to it;
/// TOWER_CHAT, TOWER_WAVS (short.wav ~8 s, long.wav ~16 s), TOWER_SHOTS. `testLoad` in an app that hasn't loaded it.
final class SpeechModel: XCTestCase {
    private let app = XCUIApplication()
    private let env = ProcessInfo.processInfo.environment
    private var mic: XCUIElement { app.buttons["composer.mic"].firstMatch }
    private var field: XCUIElement { app.textFields["composer.field"].firstMatch }
    private var discard: XCUIElement { app.buttons["dictation.discard"] }
    private var value: String { field.value as? String ?? "" }

    private func launch(_ wav: String = "short", load: Bool = true, _ more: [String] = []) {
        continueAfterFailure = true
        app.launchArguments = ["-openChat", env["TOWER_CHAT"] ?? "", "-demoDictateFile", (env["TOWER_WAVS"] ?? "") + "/\(wav).wav", "-composerDrafts", "{}"]
            + (load ? ["-speechLoad", "YES"] : []) + more
        app.launch()
        let ask = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if ask.waitForExistence(timeout: 3) { ask.tap() }
        XCTAssertTrue(field.waitForExistence(timeout: 15))
        sleep(1)
    }

    private func away(_ s: UInt32) {
        XCUIDevice.shared.press(.home)
        sleep(s)
        app.activate()
        sleep(1)
    }

    private func has(_ words: String, _ of: String, file: StaticString = #filePath, line: UInt = #line) {
        print("SPEECH \(of): \(value)")
        XCTAssertTrue(value.lowercased().contains(words), "\(of): \(value)", file: file, line: line)
    }

    func testLoad() {
        launch()
        Tasks.shot(app, "speech-1-mic")
        mic.tap()
        let yes = app.alerts.buttons["Download"], no = app.alerts.buttons["No"]
        XCTAssertTrue(yes.waitForExistence(timeout: 5))
        Tasks.shot(app, "speech-2-question")
        no.tap()
        sleep(1)
        XCTAssertFalse(discard.exists, "it dictates after No")
        mic.tap()
        XCTAssertTrue(yes.waitForExistence(timeout: 5), "not asked again")
        yes.tap()
        let title = app.staticTexts["speech.title"], close = app.buttons["speech.close"], speak = app.buttons["speech.speak"]
        XCTAssertTrue(title.waitForExistence(timeout: 5))
        sleep(4)
        Tasks.shot(app, "speech-3-loading")
        close.tap()
        XCTAssertTrue(title.waitForNonExistence(timeout: 5))
        sleep(1)
        Tasks.shot(app, "speech-4-behind")
        mic.tap()
        XCTAssertTrue(title.waitForExistence(timeout: 5), "the screen doesn't come back")
        away(5)
        Tasks.shot(app, "speech-5-back")
        // The app ended in the middle: the next launch goes on.
        if env["TOWER_KILL"] != nil {
            app.terminate()
            launch()
            mic.tap()
            XCTAssertTrue(title.waitForExistence(timeout: 5), "the loading isn't gone on with")
            Tasks.shot(app, "speech-6-after-kill")
        }
        XCTAssertTrue(speak.waitForExistence(timeout: 90))
        sleep(1)
        Tasks.shot(app, "speech-7-ready")
        speak.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 8), "the dictation doesn't begin")
        sleep(10)
        Tasks.shot(app, "speech-8-dictating")
        mic.tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 20))
        sleep(1)
        has("список задач", "the first one")
        Tasks.shot(app, "speech-9-done")
    }

    /// Loaded before: a new launch, no question, and the whole text; then to another app in the middle of a dictation and back.
    func testAway() {
        let load = env["TOWER_LOADED"] != nil
        launch("long", load: load)
        mic.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5), "it asks again")
        sleep(6)
        away(4)
        XCTAssertTrue(discard.waitForNonExistence(timeout: 20))
        sleep(1)
        has("проверяю диктовку", "gone after 6 s")
        has("завтра утром", "gone after 6 s")
        Tasks.shot(app, "speech-away")
        // And the next one works.
        mic.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
        sleep(18)
        mic.tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 20))
        sleep(1)
        has("про отчёт", "after coming back")
    }

    /// Nothing is put right after the model: raw.wav with "Клод", "виспер", "гитхаб" in it, TOWER_RAW what its engine writes for it on the processor, which the simulator uses
    /// (docs/dictation.md). Shown so while speaking, and put into the field so.
    func testRaw() {
        launch("raw", load: false)
        mic.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
        sleep(12)
        let shown = app.descendants(matching: .any)["dictation.text"].firstMatch.label
        Tasks.shot(app, "speech-raw")
        mic.tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 20))
        sleep(1)
        Tasks.shot(app, "speech-raw-field")
        XCTAssertEqual(value, env["TOWER_RAW"])
        XCTAssertTrue(!shown.isEmpty && value.hasPrefix(shown), "while speaking: \(shown)")
    }

    /// Gone to another app while the graphics chip is at a step: all of it is heard again on the processor.
    func testAwayInStep() {
        launch("long", load: false, ["-speechSlow", "YES"])
        mic.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
        sleep(6)
        away(5)
        XCTAssertTrue(discard.waitForNonExistence(timeout: 20))
        sleep(1)
        has("проверяю диктовку", "gone in a step")
        has("завтра утром", "gone in a step")
    }

    /// The model fails once: nobody notices. Twice: it's said, and all of it can be heard again.
    func testFails() {
        launch("short", load: false, ["-speechFails", "1"])
        mic.tap()
        sleep(10)
        mic.tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 20))
        sleep(1)
        has("проверяю диктовку", "failed once"); has("список задач", "failed once")
        app.terminate()
        launch("short", load: false, ["-speechFails", "2"])
        mic.tap()
        let again = app.alerts.buttons["Try again"]
        XCTAssertTrue(again.waitForExistence(timeout: 15))
        Tasks.shot(app, "speech-stuck")
        again.tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 20))
        sleep(1)
        has("проверяю", "failed twice")
    }

    /// The network goes in the middle of the loading (the script beside it takes it away): TOWER_BREAK is a file the test makes when it may.
    func testBreak() {
        launch()
        mic.tap()
        XCTAssertTrue(app.alerts.buttons["Download"].waitForExistence(timeout: 5))
        app.alerts.buttons["Download"].tap()
        sleep(6)
        FileManager.default.createFile(atPath: env["TOWER_BREAK"] ?? "", contents: nil)
        sleep(14)
        Tasks.shot(app, "speech-broken")
        XCTAssertTrue(app.buttons["speech.speak"].waitForExistence(timeout: 100))
    }

    /// The texts in Russian, and the settings: the model removed there, and the microphone asks again.
    func testLook() {
        app.launchArguments = ["-speechLoad", "YES", "-AppleLanguages", "(ru)", "-demoSettings", "YES"]
        app.launch()
        sleep(4)
        Tasks.shot(app, "speech-ru-settings")
        let row = app.buttons["settings.speech"].firstMatch
        if row.waitForExistence(timeout: 5) {
            row.tap(); sleep(1); Tasks.shot(app, "speech-ru-remove")
            app.buttons.matching(NSPredicate(format: "label == %@", "Удалить")).allElementsBoundByIndex.last?.tap(); sleep(2)
            Tasks.shot(app, "speech-ru-removed")
        }
        app.terminate()
        launch("short", load: true, ["-AppleLanguages", "(ru)"])
        mic.tap(); sleep(1); Tasks.shot(app, "speech-ru-question")
        app.alerts.buttons["Скачать"].tap(); sleep(6); Tasks.shot(app, "speech-ru-loading")
        app.buttons["speech.stop"].tap(); sleep(1)
        XCTAssertTrue(mic.exists)
        Tasks.shot(app, "speech-ru-stopped")
    }
}
