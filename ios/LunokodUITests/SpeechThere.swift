import XCTest

/// Dictation recognized on the computer (docs/dictation.md, On the computer). Beside it `tools/speech-there.sh <dir> <port> <sim>`; LUNOKOD_CHAT from its
/// output, LUNOKOD_WAVS (short.wav ~8 s, long.wav ~16 s), LUNOKOD_SHOTS=<dir>/shots. The computer begins without a model, and loads it here from its relay.
final class SpeechThere: XCTestCase {
    private let app = XCUIApplication()
    private let env = ProcessInfo.processInfo.environment
    private var mic: XCUIElement { app.buttons["composer.mic"].firstMatch }
    private var field: XCUIElement { app.textFields["composer.field"].firstMatch }
    private var discard: XCUIElement { app.buttons["dictation.discard"] }
    private var value: String { field.value as? String ?? "" }

    private func launch(_ wav: String, _ more: [String] = []) {
        continueAfterFailure = true
        app.launchArguments = ["-openChat", env["LUNOKOD_CHAT"] ?? "", "-demoDictateFile", (env["LUNOKOD_WAVS"] ?? "") + "/\(wav).wav", "-composerDrafts", "{}"] + (more.contains("-speechModel") ? [] : ["-speechModel", "gigaam-v4"]) + more
        app.launch()
        let ask = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if ask.waitForExistence(timeout: 3) { ask.tap() }
        XCTAssertTrue(field.waitForExistence(timeout: 15))
        sleep(2)
    }

    /// The script beside does it, and takes the file away.
    private func ask(_ what: String) {
        let f = (env["LUNOKOD_SHOTS"] ?? "") + "/ask-" + what
        FileManager.default.createFile(atPath: f, contents: nil)
        for _ in 0..<60 where FileManager.default.fileExists(atPath: f) { usleep(250_000) }
    }

    private func dictate(_ s: UInt32) {
        mic.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5), "it doesn't dictate")
        sleep(s)
    }

    private func done(_ wait: TimeInterval = 20, _ words: String...) {
        XCTAssertTrue(discard.waitForNonExistence(timeout: wait), "no end")
        sleep(1)
        print("THERE: \(value)")
        for w in words { XCTAssertTrue(value.lowercased().contains(w), "no \(w): \(value)") }
    }

    /// A phone that doesn't have the model: the question, the computer chosen, its model loaded, the first dictation, the settings.
    func test1Choose() {
        launch("short", ["-speechLoad", "YES"])
        mic.tap()
        let there = app.alerts.buttons["On the computer"]
        XCTAssertTrue(there.waitForExistence(timeout: 5))
        Tasks.shot(app, "there-1-question")
        there.tap()
        let yes = app.alerts.buttons["Download"]
        XCTAssertTrue(yes.waitForExistence(timeout: 8))
        sleep(1)
        Tasks.shot(app, "there-2-computer")
        yes.tap()
        sleep(1)
        Tasks.shot(app, "there-3-loading")
        let speak = app.buttons["speech.speak"]
        XCTAssertTrue(speak.waitForExistence(timeout: 60))
        Tasks.shot(app, "there-4-ready")
        speak.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 8))
        sleep(7)
        Tasks.shot(app, "there-5-dictating")
        sleep(3)
        mic.tap()
        done(20, "проверяю диктовку", "список задач")
        Tasks.shot(app, "there-6-done")
    }

    /// The computer goes away in the middle and comes back, started anew: nothing is lost. Then it goes for good, and the words are kept to be asked again.
    func test2Lost() {
        launch("long", ["-speechLoad", "YES"])
        dictate(5)
        ask("down")
        sleep(4)
        Tasks.shot(app, "there-7-lost")
        ask("up")
        sleep(12)
        mic.tap()
        done(40, "проверяю диктовку", "завтра утром", "про отчёт")
        app.terminate()
        launch("short", ["-speechLoad", "YES"])
        dictate(9)
        ask("down")
        mic.tap()
        let again = app.alerts.buttons["Try again"]
        XCTAssertTrue(again.waitForExistence(timeout: 60))
        Tasks.shot(app, "there-8-stuck")
        ask("up")
        sleep(8)
        again.tap()
        done(40, "проверяю диктовку", "список задач")
    }

    /// Longer than the computer takes: it goes in parts (docs/dictation.md), here of 6 s, and nothing is lost or said twice where they meet.
    func test7Parts() {
        launch("long", ["-speechLoad", "YES", "-speechPlace", "computer", "-demoPart", "6"])
        dictate(20)
        Tasks.shot(app, "there-12-parts")
        mic.tap()
        done(40, "проверяю диктовку", "список задач", "завтра утром", "про отчёт")
        for w in ["проверяю", "список", "завтра", "отчёт"] { XCTAssertEqual(value.lowercased().components(separatedBy: w).count, 2, "\(w): \(value)") }
    }

    /// The same with the model on this device too (the simulator has the Mac's): it goes on here by itself.
    func test3Here() {
        launch("short")
        dictate(4)
        ask("down")
        sleep(6)
        mic.tap()
        done(60, "проверяю диктовку", "список задач")
        ask("up")
    }

    /// A slow phone: found out by the first dictation, offered at the next. LUNOKOD_NEW: the app newly tied, with no choice made.
    func test4Slow() {
        launch("short", ["-speechStep", "600", "-speechPlace", "none"])
        dictate(9)
        mic.tap()
        done(40, "проверяю диктовку")
        app.terminate()
        launch("short", ["-speechPlace", "none", "-AppleLanguages", "(ru)"])
        mic.tap()
        XCTAssertTrue(app.alerts.buttons["На компьютере"].waitForExistence(timeout: 5))
        Tasks.shot(app, "there-9-slow-ru")
        app.alerts.buttons["Отмена"].tap()
        app.terminate()
        app.launchArguments = ["-demoSettings", "YES", "-demoPanel", "speech", "-AppleLanguages", "(ru)", "-speechPlace", "computer", "-speechModel", "gigaam-v4"]
        app.launch()
        sleep(5)
        app.buttons["speech.place"].firstMatch.tap()
        sleep(1)
        Tasks.shot(app, "there-10-settings-ru")
    }

    /// The list of models: one of the computer's is chosen and downloaded there, told the languages, and dictated to. Then a phone in German, which is
    /// offered it by itself; and one in Japanese, the other.
    func test6Models() {
        continueAfterFailure = true
        app.launchArguments = ["-demoSettings", "YES", "-demoPanel", "speech", "-AppleLanguages", "(ru)"]
        app.launch()
        let springboard = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"]
        if springboard.waitForExistence(timeout: 4) { springboard.tap() }
        let multi = app.buttons["speech.model.gigaam-multilingual-v2"]
        XCTAssertTrue(multi.waitForExistence(timeout: 10))
        sleep(1)
        Tasks.shot(app, "models-1-list-ru")
        multi.tap()
        let yes = app.alerts.buttons["Скачать"]
        XCTAssertTrue(yes.waitForExistence(timeout: 5))
        Tasks.shot(app, "models-2-question-ru")
        yes.tap()
        sleep(1)
        Tasks.shot(app, "models-3-loading-ru")
        XCTAssertTrue(app.buttons["speech.remove.gigaam-multilingual-v2"].waitForExistence(timeout: 60))
        app.buttons["speech.language"].tap()
        sleep(1)
        Tasks.shot(app, "models-4-languages-ru")
        for l in ["Русский", "Английский"] { app.buttons[l].firstMatch.tap(); usleep(400_000) }
        app.coordinate(withNormalizedOffset: .init(dx: 0.5, dy: 0.08)).tap()
        sleep(1)
        Tasks.shot(app, "models-5-chosen-ru")
        app.terminate()
        launch("short", ["-speechModel", "gigaam-multilingual-v2"])
        dictate(9)
        mic.tap()
        done(40, "диктовку", "список задач")
        app.terminate()
        for (l, name) in [("de", "GigaAM Multilingual v2"), ("ja", "Nemotron 3.5")] {
            app.launchArguments = ["-openChat", env["LUNOKOD_CHAT"] ?? "", "-composerDrafts", "{}", "-speechLoad", "YES", "-speechSpoken", l, "-speechPlace", "none", "-speechModel", "none"]
            app.launch()
            XCTAssertTrue(field.waitForExistence(timeout: 15))
            sleep(2)
            mic.tap()
            XCTAssertTrue(app.alerts.staticTexts.containing(NSPredicate(format: "label CONTAINS %@", name)).firstMatch.waitForExistence(timeout: 8), "\(l): not offered")
            Tasks.shot(app, "models-6-suited-" + l)
            app.alerts.buttons["No"].tap()
            app.terminate()
        }
    }

    /// Too little memory, seen before the download. By itself on an app newly installed: what test4Slow found out would stand instead.
    func test5Memory() {
        launch("short", ["-speechLoad", "YES", "-speechMemory", "200", "-speechPlace", "none"])
        mic.tap()
        XCTAssertTrue(app.alerts.staticTexts["Recognize speech on the computer?"].waitForExistence(timeout: 5))
        XCTAssertTrue(app.alerts.staticTexts.containing(NSPredicate(format: "label CONTAINS 'too little memory'")).firstMatch.exists, "another reason")
        Tasks.shot(app, "there-11-memory")
    }
}
