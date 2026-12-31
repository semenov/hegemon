import XCTest
@testable import Hegemon

/// What's shared from other apps: kept until the computer has it, sent once, by whichever of the two gets to it (docs/share.md).
@MainActor final class ShareTests: XCTestCase {
    private var dir: URL!
    private var queue: ShareQueue!
    private let computer = PretendComputer()

    override func setUp() async throws {
        dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        queue = try XCTUnwrap(ShareQueue(dir))
    }
    override func tearDown() async throws { try? FileManager.default.removeItem(at: dir) }

    private func inbox(_ conn: RelayConnection) -> ShareInbox { ShareInbox(queue, macs: { [computer] in [computer.paired] }, connect: { _ in conn }) }
    private func message(_ place: SharePlace = SharePlace(kind: .project, chat: "a", project: "Garden", title: "Garden"), _ text: String = "Look") -> SharedMessage {
        SharedMessage(computer: computer.id, place: place, text: text)
    }

    /// No computer: it stays. Then it's there: it goes, once, with its pictures, and nothing is left on the disk.
    func testLater() async throws {
        computer.closes = 4404
        let box = inbox(await computer.connection())
        let m = message()
        try queue.add(m, pictures: [(Data("full".utf8), Data("small".utf8))])
        await box.drain()
        XCTAssertEqual(box.messages.map(\.id), [m.id])
        XCTAssertNil(box.messages.first?.error)
        XCTAssertNil(box.messages.first?.until)
        computer.closes = nil
        await box.drain()
        XCTAssertEqual(box.messages, [])
        let sent = computer.requests("POST", "/api/chats/a/messages")
        XCTAssertEqual(sent.count, 1)
        XCTAssertEqual(sent.first?.body["client_id"] as? String, m.id)
        XCTAssertEqual((sent.first?.body["images"] as? [[String: Any]])?.first?["data"] as? String, Data("full".utf8).base64EncodedString())
        XCTAssertEqual(try FileManager.default.contentsOfDirectory(atPath: queue.home.path), [])
    }

    /// The answer is lost: sent again, it's the same message.
    func testLostAnswer() async throws {
        var n = 0
        computer.fate = { _ in n += 1; return n < 3 ? .lost : .answer(200, ["ok": true]) }
        let box = inbox(await computer.connection())
        try queue.add(message())
        await box.drain()
        XCTAssertEqual(box.messages.count, 1)
        await box.drain()
        XCTAssertEqual(box.messages.count, 0)
        XCTAssertEqual(Set(computer.requests("POST", "/api/chats/a/messages").compactMap { $0.body["client_id"] as? String }).count, 1)
    }

    /// A refusal is kept with its words, isn't tried again by itself, and holds up nobody. It can go elsewhere.
    func testRefused() async throws {
        computer.fate = { $0.path == "/api/chats/gone/messages" ? .answer(404, ["error": "No such chat"]) : .answer(200, ["ok": true]) }
        let box = inbox(await computer.connection())
        let m = message(SharePlace(kind: .topic, chat: "gone", title: "Old"))
        try queue.add(m)
        try queue.add(message())
        await box.drain()
        await box.drain()
        XCTAssertEqual(box.messages.map(\.id), [m.id])
        XCTAssertNotNil(box.messages.first?.error)
        XCTAssertEqual(computer.requests("POST", "/api/chats/gone/messages").count, 1)
        box.again(m, to: .newTopic)
        await box.drain()
        XCTAssertEqual(computer.requests("POST", "/api/topics").first?.body["client_id"] as? String, m.id)
        XCTAssertEqual(box.messages, [])
        box.pause()
    }

    /// The project's chat was deleted: the project gets another.
    func testChatGone() async throws {
        computer.fate = { $0.path.hasSuffix("/messages") ? .answer(404, ["error": "No such chat"]) : .answer(200, ["ok": true]) }
        let box = inbox(await computer.connection())
        try queue.add(message())
        await box.drain()
        XCTAssertEqual(computer.requests("POST", "/api/chats").first?.body["project"] as? String, "Garden")
        XCTAssertEqual(box.messages, [])
    }

    /// The extension is sending it: the app keeps off, until it has plainly ended.
    func testNotBoth() async throws {
        let box = inbox(await computer.connection())
        var m = message()
        m.until = .now.addingTimeInterval(60)
        try queue.add(m)
        await box.drain()
        XCTAssertEqual(computer.came.count, 0)
        m.until = .now.addingTimeInterval(-1)
        queue.keep(m)
        await box.drain()
        XCTAssertEqual(box.messages, [])
    }

    /// A computer that was forgotten takes along what was for it.
    func testForgotten() async throws {
        let box = inbox(await computer.connection())
        var m = message()
        m.computer = "another"
        try queue.add(m)
        await box.drain()
        XCTAssertEqual(queue.all(), [])
    }

    /// What the system hands over, as the extension takes it apart.
    func testGiven() async throws {
        func given(_ ps: [NSItemProvider], _ caption: String? = nil) async -> Given {
            let i = NSExtensionItem(), g = Given()
            i.attachments = ps
            i.attributedContentText = caption.map { NSAttributedString(string: $0) }
            await g.load([i])
            return g
        }
        func file(_ name: String, _ d: Data) throws -> NSItemProvider {
            let u = dir.appendingPathComponent(name)
            try d.write(to: u)
            return try XCTUnwrap(NSItemProvider(contentsOf: u))
        }
        let png = UIGraphicsImageRenderer(size: CGSize(width: 40, height: 20)).pngData { $0.fill(CGRect(x: 0, y: 0, width: 40, height: 20)) }
        var g = await given([NSItemProvider(object: URL(string: "https://example.com/a")! as NSURL)], "A page")
        XCTAssertEqual(g.text, "A page\nhttps://example.com/a")
        g = await given([NSItemProvider(object: "Some words" as NSString)], "Some words")
        XCTAssertEqual(g.text, "Some words")
        XCTAssertTrue(g.files.isEmpty)
        g = await given([try file("list.pdf", Data("%PDF-1.4".utf8)), try file("table.csv", Data("a,b".utf8)), try file("notes.txt", Data("Water".utf8)), try file("pack.zip", Data("PK".utf8))])
        XCTAssertEqual(g.files.map(\.ref), [FileRef(name: "list.pdf", size: 8), FileRef(name: "table.csv", size: 3), FileRef(name: "notes.txt", size: 5), FileRef(name: "pack.zip", size: 2)], "text: \(g.text)")
        XCTAssertEqual(try g.files.map { try Data(contentsOf: $0.url).count }, [8, 3, 5, 2])
        g.clean()
        g = await given(try (0..<5).map { try file("\($0).png", png) })
        XCTAssertEqual(g.pictures.count, 4)
        XCTAssertEqual(g.files.map(\.ref.name), ["4.png"])
        XCTAssertEqual(UIImage(data: g.pictures[0].data)?.size, CGSize(width: 80, height: 40)) // drawn at twice the size
        g.clean()
        g = await given([NSItemProvider(object: String(repeating: "word ", count: 5000) as NSString)])
        XCTAssertEqual(g.files.count, 1)
        XCTAssertEqual(g.text, "")
        g.clean()
    }

    func testText() {
        XCTAssertEqual(ShareText.message("Why?", "A page\nhttps://example.com/a"), "Why?\n\nA page\nhttps://example.com/a")
        XCTAssertEqual(ShareText.message("", "A\nB"), "A\nB")
        XCTAssertEqual(ShareText.message(" What's this? ", "https://example.com/a"), "What's this?\n\nhttps://example.com/a")
        XCTAssertEqual(ShareText.message("Fix it", "One\n\nTwo"), "Fix it\n\n> One\n>\n> Two")
        XCTAssertEqual(ShareText.join(caption: "A page", texts: ["A page"], links: ["https://example.com/", "https://example.com/"]), "A page\nhttps://example.com/")
        XCTAssertEqual(ShareText.join(caption: "See https://example.com/", texts: [], links: ["https://example.com/"]), "See https://example.com/")
    }

    /// Dictated from outside the app: gone, waiting by itself, or given back with the reason.
    func testLeftBehind() async throws {
        let box = inbox(await computer.connection())
        var end = await box.send(message())
        XCTAssertEqual(end, .sent)
        XCTAssertEqual(computer.requests("POST", "/api/chats/a/messages").count, 1)
        computer.fate = { _ in .answer(409, ["error": "No"]) }
        end = await box.send(message())
        guard case .refused = end else { return XCTFail("\(end)") }
        XCTAssertEqual(box.messages, [], "it's in the page's box again, not in both")
        computer.fate = { _ in .lost }
        end = await box.send(message(), patience: 0.3)
        XCTAssertEqual(end, .later)
        XCTAssertEqual(box.messages.count, 1)
        box.pause()
    }

    func testLastPlace() {
        let a = SharePlace(kind: .project, chat: "a", project: "Garden"), b = SharePlace(kind: .project, project: "Shop"), t = SharePlace(kind: .topic, chat: "t")
        let all = [SharePlace.newTopic, t, a, b]
        XCTAssertEqual(LastPlace.pick("t", among: all), t)
        XCTAssertEqual(LastPlace.pick(b.id, among: all), b)
        XCTAssertEqual(LastPlace.pick("gone", among: all), a, "a project rather than a new topic")
        XCTAssertEqual(LastPlace.pick(nil, among: [.newTopic]), .newTopic)
        XCTAssertNil(LastPlace.pick(nil, among: []))
    }
}
