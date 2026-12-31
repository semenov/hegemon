import XCTest
@testable import Hegemon

/// Nothing goes to an agent before the user has agreed to that (docs/first-launch.md, Consent).
@MainActor final class ConsentTests: XCTestCase {
    private let place = "consent-" + UUID().uuidString
    private func fresh() throws -> Consent { Consent(try XCTUnwrap(UserDefaults(suiteName: place))) }
    override func tearDown() async throws { UserDefaults().removePersistentDomain(forName: place) }

    /// Each agent for itself; kept over a start, known to the other process, and taken back.
    func testEach() throws {
        let app = try fresh(), share = try fresh()
        XCTAssertFalse(app.has("claude"))
        app.give("claude")
        XCTAssertTrue(app.has("claude")); XCTAssertTrue(share.has("claude")); XCTAssertFalse(app.has("codex"))
        share.give("codex")
        XCTAssertTrue(app.has("codex")); XCTAssertTrue(app.has("claude"))
        app.takeBack("claude")
        XCTAssertFalse(share.has("claude")); XCTAssertTrue(try fresh().has("codex"))
    }

    /// From a notification there's no card: words of one's own wait in the box, Allow goes.
    func testNote() async throws {
        let c = PretendComputer(), conn = await c.connection()
        let home = URL.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        defer { try? FileManager.default.removeItem(at: home) }
        var told: [NoteAnswers.Outcome] = []
        let q = NoteAnswers(home: home, macs: { [c.paired] }, connect: { _ in conn }, tell: { told.append($1) }, agreed: { $0 == "codex" })
        func pressed(_ action: String, _ text: String?, _ agent: String) throws -> NoteAnswers.Answer {
            try XCTUnwrap(NoteAnswers.Answer(action: action, text: text, info: ["mac": c.id, "chat": "chat", "to": "q/chat/item", "entry": "q/chat/item", "agent": agent], title: "Shed"))
        }
        await q.take(try pressed("say", "Green", "claude"))
        XCTAssertEqual(c.requests("POST", "/api/inbox/answer").count, 0)
        guard case .refused = told.first else { return XCTFail("\(told)") }
        let box = Composer.draftKey(c.id, "entry:q/chat/item")
        XCTAssertEqual(Drafts.text(box), "Green")
        Drafts.keep("", for: box)
        await q.take(try pressed("allow", nil, "claude"))
        await q.take(try pressed("say", "Red", "codex"))
        XCTAssertEqual(c.requests("POST", "/api/inbox/answer").count, 2)
    }

    /// The chat went over to another agent after the notification came: the computer says so, and the words are in the box.
    func testAnotherByNow() async throws {
        let c = PretendComputer(), conn = await c.connection()
        c.fate = { _ in .answer(409, ["error": "x", "code": "no_consent"]) }
        let home = URL.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        defer { try? FileManager.default.removeItem(at: home) }
        var told: [NoteAnswers.Outcome] = []
        let q = NoteAnswers(home: home, macs: { [c.paired] }, connect: { _ in conn }, tell: { told.append($1) }, agreed: { $0 == "claude" })
        await q.take(try XCTUnwrap(NoteAnswers.Answer(action: "say", text: "Green", info: ["mac": c.id, "chat": "chat", "to": "c/chat", "agent": "claude"], title: "Shed")))
        XCTAssertEqual(c.requests("POST", "/api/inbox/answer").first?.body["agents"] as? [String], ["claude"])
        guard case .refused = told.first else { return XCTFail("\(told)") }
        XCTAssertTrue(q.waiting.isEmpty)
        let box = Composer.draftKey(c.id, "chat")
        XCTAssertEqual(Drafts.text(box), "Green")
        Drafts.keep("", for: box)
    }
}
