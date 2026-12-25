import XCTest

/// A picture alone in the composer leaves the microphone where it was, and Send comes in on its left: Send used to take
/// its place, and the picture went without the words meant for it (hgm-s2daud).
/// TEST_RUNNER_TOWER_CHAT=<a chat at rest>, TEST_RUNNER_TOWER_WAVS=<a folder with short.wav and quiet.wav (silence)>, TOWER_SHOTS=<dir>.
/// testSend sends a picture: a scratch server with a `claude` that only sleeps, and it goes last, as the chat is busy after it.
final class PictureThenWords: XCTestCase {
    private let app = XCUIApplication()
    private let env = ProcessInfo.processInfo.environment
    private var suffix = ""
    private var field: XCUIElement { app.textFields["composer.field" + suffix].firstMatch }
    private var mic: XCUIElement { app.buttons["composer.mic" + suffix].firstMatch }
    private var send: XCUIElement { app.buttons["composer.send" + suffix].firstMatch }
    private var discard: XCUIElement { app.buttons["dictation.discard"] }
    private var picture: XCUIElement { app.images["composer.image"].firstMatch }

    /// The app draws two pictures into the box a second after it opens (-demoAttach).
    private func launch(_ wav: String = "short", attach: Bool = true) {
        continueAfterFailure = false
        app.launchArguments = ["-openChat", env["TOWER_CHAT"] ?? "", "-composerDrafts", "{}",
                               "-demoDictateFile", (env["TOWER_WAVS"] ?? "") + "/\(wav).wav"] + (attach ? ["-demoAttach", "YES"] : [])
        app.launch()
        XCTAssertTrue(field.waitForExistence(timeout: 15))
        if attach { XCTAssertTrue(picture.waitForExistence(timeout: 10)) }
        sleep(2)
    }

    private func shot(_ n: String) { Tasks.shot(app, "picture-" + n) }

    private func checkEdge(_ how: String) {
        print("PICTURE \(how): mic \(mic.frame), send \(send.frame)")
        XCTAssertLessThan(send.frame.maxX, mic.frame.minX, "\(how): Send is at the edge")
        XCTAssertTrue(send.isEnabled)
    }

    func testPlace() {
        launch(attach: false)
        let alone = mic.frame
        XCTAssertFalse(send.exists)
        shot("0-empty")
        launch()
        checkEdge("attached")
        XCTAssertEqual(mic.frame.midX, alone.midX, accuracy: 1)
        XCTAssertEqual(mic.frame.midY, alone.midY, accuracy: 1)
        shot("1-attached")
        // With text it's as always, and back.
        field.tap()
        XCTAssertTrue(app.keyboards.firstMatch.waitForExistence(timeout: 5))
        sleep(1)
        shot("2-keyboard")
        field.typeText("Hi")
        sleep(1)
        XCTAssertGreaterThan(send.frame.minX, mic.frame.maxX)
        shot("3-text")
    }

    /// Two quick taps on the microphone: the second one lands on Send, which has come there, and sends nothing.
    func testTwice() {
        launch()
        mic.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5)).doubleTap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
        sleep(4)
        XCTAssertTrue(discard.exists, "the second tap ended the dictation")
        XCTAssertTrue(picture.exists, "the picture went without words")
        shot("4-dictating")
        mic.tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 30))
        sleep(1)
        XCTAssertTrue(picture.exists)
        XCTAssertGreaterThan(send.frame.minX, mic.frame.maxX)
        shot("5-dictated")
    }

    /// Nothing was heard: the mic is still under the finger that stopped it.
    func testQuiet() {
        launch("quiet")
        mic.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
        sleep(3)
        let stop = mic.frame
        mic.tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 30))
        sleep(1)
        shot("6-quiet")
        XCTAssertEqual(mic.frame.midX, stop.midX, accuracy: 2)
        XCTAssertTrue(picture.exists)
    }

    /// The cross: as before the dictation.
    func testCross() {
        launch()
        mic.tap()
        XCTAssertTrue(discard.waitForExistence(timeout: 5))
        sleep(2)
        discard.tap()
        XCTAssertTrue(discard.waitForNonExistence(timeout: 5))
        sleep(1)
        checkEdge("dropped")
    }

    /// The same box in a task's session (it works: the mic was beside Stop and stays there) and on its page.
    func testTask() {
        app.launchArguments = ["-demoAttach", "YES", "-composerDrafts", "{}"]
        app.launch()
        let line = app.buttons["row.task"].firstMatch
        XCTAssertTrue(line.waitForExistence(timeout: 20))
        sleep(1)
        line.tap()
        suffix = ".session"
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        XCTAssertTrue(picture.waitForExistence(timeout: 10))
        sleep(2)
        shot("7-session")
        XCTAssertGreaterThan(send.frame.minX, mic.frame.maxX)
        app.buttons["session.title"].firstMatch.tap()
        suffix = ".task"
        XCTAssertTrue(field.waitForExistence(timeout: 10))
        sleep(3)
        shot("7-task")
        checkEdge("task")
    }

    /// Without words it still goes.
    func testSend() {
        launch()
        send.tap()
        XCTAssertTrue(picture.waitForNonExistence(timeout: 5))
        sleep(2)
        shot("8-sent")
    }
}
