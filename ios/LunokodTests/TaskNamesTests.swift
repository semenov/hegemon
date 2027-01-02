import XCTest
@testable import Lunokod

/// A task's title in place of its number (hgm-nxkxb5), and the number again in what's copied.
final class TaskNamesTests: XCTestCase {
    override func setUp() { TaskNames.shared.update(["t-k7f3xq": "Dark icon", "hgm-abcdef": "The old one"]) }
    override func tearDown() { TaskNames.shared.update([:]) }

    func testBothKinds() {
        XCTAssertEqual(TaskKey.keys(in: "T-k7f3xq, hgm-abcdef (hgm-k7f3xq)"), ["t-k7f3xq", "hgm-abcdef", "hgm-k7f3xq"])
        XCTAssertEqual(TaskKey.keys(in: "t-shirts, t-mobile, a/t-k7f3xq, x-t-k7f3xq, t-k7f3xq9, t-k7f3x, sch-k7f3xq, w-k7f3xq"), [])
    }

    func testShownAndCopied() {
        let s = NSMutableAttributedString(string: "After t-k7f3xq and hgm-abcdef goes hgm-zzzzzz.")
        TaskKey.link(s, size: 17)
        XCTAssertEqual(s.string, "After \u{25C6}\u{2060}Dark icon and \u{25C6}\u{2060}The old one goes \u{25C6}hgm\u{2011}zzzzzz.")
        XCTAssertEqual(Clipboard.clean(s).string, "After t-k7f3xq and hgm-abcdef goes hgm-zzzzzz.")
        var keys: [String] = []
        s.enumerateAttribute(.link, in: NSRange(location: 0, length: s.length)) { v, _, _ in if let u = v as? URL, let k = TaskKey.of(u), keys.last != k { keys.append(k) } }
        XCTAssertEqual(keys, ["t-k7f3xq", "hgm-abcdef", "hgm-zzzzzz"])
    }

    func testInPlainText() {
        XCTAssertEqual(TaskKey.named(in: "Merged after HGM-abcdef."), "Merged after \u{25C6} The old one.")
        XCTAssertEqual(TaskNames.short("a \n b"), "a b")
        XCTAssertEqual(TaskNames.short(String(repeating: "я", count: 200)).count, 80)
        XCTAssertEqual(AloudText.clean("Готова t-k7f3xq"), "Готова Dark icon")
    }
}
