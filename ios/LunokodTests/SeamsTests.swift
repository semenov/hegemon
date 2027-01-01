import XCTest
@testable import Lunokod

/// What only reading the code had made doubtful (hgm-b4g82g).
@MainActor final class SeamsTests: XCTestCase {
    private func sound(_ seconds: Double, loud: Bool) -> Data {
        var d = Data()
        for i in 0..<Int(seconds * 16000) { withUnsafeBytes(of: Int16(loud ? (i % 40 < 20 ? 3000 : -3000) : 5)) { d.append(contentsOf: $0) } }
        return d
    }
    private func parts() -> DictationParts { var p = DictationParts(); p.most = 10 * DictationParts.second; p.slack = 5 * DictationParts.second; return p }

    /// A dictation longer than the computer takes at once: cut in a pause, and nothing of the sound or the text is lost.
    func testLongDictation() throws {
        var p = parts(), all = sound(9, loud: true)
        p.look(all)
        XCTAssertNil(p.cut)
        XCTAssertEqual(p.with("one"), "one")
        all += sound(3, loud: true) + sound(1, loud: false) + sound(1, loud: true)
        let whole = all
        p.look(all)
        let cut = try XCTUnwrap(p.cut)
        XCTAssertEqual(cut % 2, 0)
        XCTAssert((12 * 32000...13 * 32000).contains(cut), "\(cut)")
        p.look(all + sound(20, loud: false))
        XCTAssertEqual(p.cut, cut, "it stays where it is")
        var later = parts()
        later.look(all, handed: 13 * 32000 + 100) // sent already, a little past the pause
        XCTAssertEqual(later.cut, 13 * 32000 + 100)
        p.next("one two", &all)
        XCTAssertEqual(whole.dropFirst(cut), all)
        XCTAssertNil(p.cut)
        XCTAssertEqual(p.with(""), "one two")
        XCTAssertEqual(p.with("three"), "one two three")
        p.look(all)
        XCTAssertNil(p.cut)
    }

    /// Without a pause it's cut all the same, before the computer's own limit.
    func testLongDictationWithoutPause() {
        var p = parts()
        p.look(sound(14.9, loud: true))
        XCTAssertNil(p.cut)
        p.look(sound(16, loud: true))
        XCTAssertEqual(p.cut, 15 * 32000)
        let real = DictationParts()
        XCTAssertLessThan(real.most + real.slack, 60 * 60 * 32000)
    }

    /// Called off on another device, it isn't looked for for ever; one that failed stays on the screen when the computer has forgotten it.
    func testSetupCalledOff() throws {
        func setup(_ state: String) throws -> AgentSetup { try decoded(AgentSetup.self, ["agent": "codex", "kind": "signin", "state": state]) }
        XCTAssert(AgentSetup.calledOff(try setup("open"), nil))
        XCTAssert(AgentSetup.calledOff(try setup("working"), nil))
        XCTAssertFalse(AgentSetup.calledOff(try setup("failed"), nil))
        XCTAssertFalse(AgentSetup.calledOff(nil, nil))
        XCTAssertFalse(AgentSetup.calledOff(try setup("open"), try setup("done")))
    }

    /// A forgotten computer's stores go, also those from before they were noted; another computer's stay.
    func testSiteStores() {
        XCTAssertEqual(SiteData.doomed(["A", "B", "C"], others: ["mac2": ["B"]]), ["A", "C"])
        XCTAssertEqual(SiteData.doomed(["A"], others: [:]), ["A"])
    }
}
