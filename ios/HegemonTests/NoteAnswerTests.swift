import CryptoKit
import XCTest
@testable import Hegemon

/// Answers from a notification (docs/lock-screen.md): none is lost, none is taken twice.
@MainActor final class NoteAnswerTests: XCTestCase {
    private var home = URL.temporaryDirectory
    private var told: [NoteAnswers.Outcome] = []

    override func setUp() async throws { home = .temporaryDirectory.appendingPathComponent(UUID().uuidString); told = [] }
    override func tearDown() async throws { try? FileManager.default.removeItem(at: home) }

    private func queue(_ c: PretendComputer, _ conn: RelayConnection) -> NoteAnswers {
        NoteAnswers(home: home, macs: { [c.paired] }, connect: { _ in conn }, tell: { [weak self] in self?.told.append($1) })
    }
    private func pressed(_ c: PretendComputer, _ action: String, _ text: String? = nil, to: String = "q/chat/item") throws -> NoteAnswers.Answer {
        try XCTUnwrap(NoteAnswers.Answer(action: action, text: text, info: ["mac": c.id, "chat": "chat", "to": to, "entry": to, "picks": ["Blue", "Red"]], title: "Shed"))
    }
    private var files: Int { (try? FileManager.default.contentsOfDirectory(atPath: home.path).count) ?? 0 }

    func testButtons() throws {
        let c = PretendComputer()
        var a = try pressed(c, "pick.1")
        XCTAssertEqual([a.pick.map(String.init), a.text, a.words], ["1", "Red", "Red"])
        a = try pressed(c, "say", "  Green \n")
        XCTAssertEqual(a.text, "Green"); XCTAssertNil(a.pick); XCTAssertNil(a.allow)
        XCTAssertEqual(try pressed(c, "allow").allow, true)
        XCTAssertEqual(try pressed(c, "deny").allow, false)
        for (action, text) in [("pick.2", nil), ("pick.x", nil), ("say", "  "), ("com.apple.UNNotificationDismissActionIdentifier", nil)] as [(String, String?)] {
            XCTAssertNil(NoteAnswers.Answer(action: action, text: text, info: ["mac": c.id, "to": "q", "picks": ["Blue", "Red"]], title: ""), action)
        }
        XCTAssertNil(NoteAnswers.Answer(action: "allow", text: nil, info: ["mac": c.id], title: "")) // a notification from before
    }

    /// It's done, and the answer is lost on the way: it goes again as the same one.
    func testOnce() async throws {
        let c = PretendComputer(), conn = await c.connection()
        var first = true
        c.fate = { _ in defer { first = false }; return first ? .doneAndLost(["ok": true]) : .answer(200, ["ok": true]) }
        let q = queue(c, conn)
        await q.take(try pressed(c, "pick.0"))
        let came = c.requests("POST", "/api/inbox/answer")
        XCTAssertEqual(Set(came.compactMap { $0.body["client_id"] as? String }).count, 1)
        XCTAssertEqual(came.first?.body["to"] as? String, "q/chat/item")
        XCTAssertEqual(told, [.taken]); XCTAssertTrue(q.waiting.isEmpty); XCTAssertEqual(files, 0)
    }

    /// No connection: it's said once, stays on the disk through a new start, and goes then under the same ID.
    func testLater() async throws {
        let c = PretendComputer(), conn = await c.connection()
        c.closes = 4404
        var q = queue(c, conn)
        await q.take(try pressed(c, "say", "Green"))
        await q.drain()
        XCTAssertEqual(told, [.later]); XCTAssertEqual(files, 1)
        let id = q.waiting[0].id
        c.closes = nil
        q = queue(c, conn)
        await q.drain()
        await q.drain()
        XCTAssertEqual(c.requests("POST", "/api/inbox/answer").map { $0.body["client_id"] as? String }, [id])
        XCTAssertEqual(told, [.later, .taken]); XCTAssertEqual(files, 0)
    }

    func testOverAndRefused() async throws {
        let c = PretendComputer(), conn = await c.connection()
        c.fate = { r in .answer(r.body["pick"] != nil ? 409 : 404, r.body["pick"] != nil ? ["error": "x", "code": "over"] : ["error": "No such chat", "code": "not_found"]) }
        let q = queue(c, conn)
        await q.take(try pressed(c, "pick.0"))
        await q.take(try pressed(c, "say", "Green"))
        XCTAssertEqual(told.first, .over)
        guard case .refused = told.last else { return XCTFail("\(told)") }
        XCTAssertEqual(files, 0)
    }

    /// The last answer to a question counts, wherever it was given.
    func testLastCounts() async throws {
        let c = PretendComputer(), conn = await c.connection()
        c.closes = 4404
        let q = queue(c, conn)
        await q.take(try pressed(c, "pick.0"))
        await q.take(try pressed(c, "pick.1"))
        XCTAssertEqual(q.waiting.map(\.words), ["Red"]); XCTAssertEqual(files, 1)
        q.drop(entry: "q/chat/item")
        XCTAssertEqual(files, 0)
    }

    func testGlance() throws {
        let key = Data(repeating: 7, count: 32)
        let said = #"{"at":1800000000,"since":1799999000,"working":2,"talking":0,"waiting":1,"tasks":[{"chat":"c","task":"t","project":"shop","title":"Забор","step":"Крашу"}],"asks":[{"entry":"q/c/1","chat":"c","project":"shop","text":"Да?"}]}"#
        let g = try JSONDecoder().decode(Glance.self, from: Data(said.utf8))
        let box = try XCTUnwrap(PushBox.seal(g, mac: "m", key: key))
        XCTAssertEqual(PushBox.open(box, mac: "m", key: key, as: Glance.self), g)
        XCTAssertNil(PushBox.open(box, mac: "other", key: key, as: Glance.self))
        var later = g; later.at += 60
        XCTAssertTrue(later.says(g)); later.waiting = 0; XCTAssertFalse(later.says(g))
        let l = OpenLink(mac: "m", chat: "c", entry: "q/c/1&=?")
        XCTAssertEqual(OpenLink(l.url), l)
        XCTAssertNil(OpenLink(URL(string: "hegemon://pair?x=1")!))
        XCTAssertNil(PairLink(l.url.absoluteString))
    }
}
