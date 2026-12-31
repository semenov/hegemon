import XCTest
@testable import Hegemon

/// When this device is said not to manage speech recognition (hgm-fn6j99).
final class SpeechFitTests: XCTestCase {
    private let place = "speech-fit-tests"
    private var d: UserDefaults { UserDefaults(suiteName: place)! }
    override func setUp() { d.removePersistentDomain(forName: place) }
    override func tearDown() { d.removePersistentDomain(forName: place) }
    /// As after a start of the app.
    private func fit() -> SpeechFit { var f = SpeechFit(d, version: "v"); _ = f.started(); return f }
    /// A dictation in which the app ends, and the start after it.
    private func cut(left: Int, warned: Bool = false) -> SpeechFit {
        let f = fit()
        f.trying(true)
        f.pressed(left: left, warned: warned)
        return fit()
    }

    /// Installs, crashes, the user's own hand: with memory enough it's never the memory.
    func testEndedFromOutside() {
        for _ in 0..<5 { XCTAssertNil(cut(left: 3064).trouble) }
    }

    func testWeakPhone() {
        XCTAssertNil(cut(left: 90).trouble, "once may be another app's doing")
        XCTAssertEqual(cut(left: 1200, warned: true).trouble, .memory)
        XCTAssertEqual(fit().trouble, .memory, "kept")
        var f = fit()
        f.look(left: 2000, here: true)
        XCTAssertEqual(f.trouble, .memory, "two ends weigh more than a look")
        f.finished(35)
        XCTAssertNil(f.trouble)
        XCTAssertNil(fit().trouble)
        XCTAssertNil(cut(left: 90).trouble, "counted anew")
    }

    func testWarningAndGoneOn() {
        for _ in 0..<5 {
            var f = fit()
            f.trying(true); f.pressed(left: 2000, warned: true)
            f.finished(35); f.trying(false)
            XCTAssertNil(fit().trouble)
        }
        fit().pressed(left: 90, warned: true) // no dictation
        XCTAssertNil(cut(left: 3000).trouble)
        XCTAssertNil(cut(left: 3000).trouble)
    }

    func testLook() {
        var f = fit()
        f.look(left: 200, here: true)
        XCTAssertNil(f.trouble, "it may be the model that takes it")
        f.look(left: 200, here: false)
        XCTAssertEqual(f.trouble, .memory)
        f = fit()
        f.look(left: 900, here: false)
        XCTAssertNil(f.trouble)
    }

    func testSlow() {
        var f = fit()
        f.finished(500)
        XCTAssertEqual(f.trouble, .slow)
        f.look(left: 3000, here: true)
        XCTAssertEqual(fit().trouble, .slow)
        f.finished(35)
        XCTAssertNil(fit().trouble)
    }

    /// What the app before had written down on the user's phone.
    func testOldVerdictGoes() {
        d.set("memory", forKey: "speechTrouble.v"); d.set(2, forKey: "speechStrain"); d.set(true, forKey: "speechTrying")
        XCTAssertNil(fit().trouble)
        XCTAssertNil(fit().trouble)
        d.set("slow", forKey: "speechTrouble.v"); d.set(1, forKey: "speechStrain")
        XCTAssertEqual(fit().trouble, .slow)
    }
}
