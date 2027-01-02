import XCTest
@testable import Lunokod

/// The example without a computer (docs/example.md): the app reads it as it reads a real computer, and nothing of it leaves the app or stays in it.
@MainActor final class ExampleTests: XCTestCase {
    private var conn: RelayConnection!
    private var came: [[String: Any]] = []
    private var listening: Task<Void, Never>?

    override func setUp() async throws {
        ExampleComputer.shared = ExampleComputer()
        conn = RelayConnection(mac: .example) { _ in XCTFail("the example went to the network"); return URLSessionSocket(url: URL(string: "ws://127.0.0.1:1")!) }
        came = []
        let events = conn.events
        listening = Task { for await e in events { if case .push(let d) = e, let o = try? JSONSerialization.jsonObject(with: d) as? [String: Any] { came.append(o) } } }
        try await conn.connectIfNeeded()
    }
    override func tearDown() async throws {
        listening?.cancel()
        ExampleComputer.shared.end()
        Language.shared.pick(.english)
    }

    @discardableResult private func call(_ method: String, _ path: String, _ body: [String: Any]? = nil, status: Int = 200, line: UInt = #line) async throws -> Data {
        let (s, d) = try await conn.request(method, path, body: body.map { try! JSONSerialization.data(withJSONObject: $0) }, timeout: 1)
        XCTAssertEqual(s, status, "\(method) \(path): \(String(decoding: d, as: UTF8.self))", line: line)
        return d
    }
    private func wait(_ what: String, _ seconds: Double = 25, line: UInt = #line, _ yes: () -> Bool) async throws {
        for _ in 0..<Int(seconds * 20) { if yes() { return }; try await Task.sleep(for: .milliseconds(50)) }
        XCTFail("waited for \(what)", line: line)
    }
    private func last<T: Decodable>(_ t: String, _: T.Type, chat: String? = nil) throws -> T {
        let m = try XCTUnwrap(came.last { $0["t"] as? String == t && (chat == nil || $0["chat"] as? String == chat) })
        return try Coding.decoder.decode(T.self, from: JSONSerialization.data(withJSONObject: m))
    }

    /// Rows that can't be read are left out without a word: so each is counted.
    func testAllIsRead() async throws {
        for l in [Tongue.english, .russian] {
            Language.shared.pick(l)
            try await call("POST", "/api/push", ["lang": Language.shared.code])
            came = []
            try await call("SUB", "/chats", ["changes": true])
            try await wait("the list") { came.contains { $0["t"] as? String == "list" } }
            let list = try last("list", ListPush.self)
            XCTAssertEqual(list.chats.rows.count, 4)
            XCTAssertEqual(list.topics?.rows.count, 2)
            XCTAssertEqual(list.tasks?.rows.filter { $0.todo.standing != .done }.count, 5)
            XCTAssertGreaterThan(list.tasks?.rows.filter { $0.todo.standing == .done }.count ?? 0, 0)
            XCTAssertEqual(list.inbox?.open.count, 4)
            XCTAssertEqual(Set(list.inbox?.open.map(\.kind) ?? []), ["question", "ask", "task", "notice"])
            XCTAssertEqual(list.agents?.count, 4)
            XCTAssertEqual(list.forecast?.count, 4)
            XCTAssertEqual(list.schedules?.filter { $0.next != nil && !$0.rule.isEmpty }.count, 2)
            XCTAssertNotNil(list.feed); XCTAssertNotNil(list.settings)
            for id in ExampleComputer.shared.order {
                try await call("SUB", "/chats/\(id)", ["after": 0, "changes": true])
                try await wait(id) { came.contains { $0["t"] as? String == "snap" && $0["chat"] as? String == id } }
                let s = try last("snap", SnapPush.self, chat: id), sent = ExampleComputer.shared.chats[id]!
                XCTAssertEqual(s.items.count, sent.items.count)
                XCTAssertFalse(s.items.contains(where: \.isUnknown), id)
                XCTAssertEqual(s.todos?.rows.count, sent.todos.count); XCTAssertEqual(s.doneTodos?.rows.count, sent.done.count)
                XCTAssertNotNil(s.meta); XCTAssertNotNil(s.state)
                for t in (s.todos?.rows ?? []) + (s.doneTodos?.rows ?? []) {
                    let key = try XCTUnwrap(t.key)
                    XCTAssertNotNil(key.wholeMatch(of: /t-(?=[a-z]*[0-9])[a-z0-9]{6}/), key)
                }
            }
        }
    }

    func testAnswersAreRead() async throws {
        let c = "/api/chats/example-bakery"
        func read<T: Decodable>(_: T.Type, _ path: String, line: UInt = #line) async throws -> T { try Coding.decoder.decode(T.self, from: try await call("GET", path, line: line)) }
        let a1 = try await call("GET", "/api/projects"); XCTAssertEqual(try Coding.decoder.rows(Project.self, from: a1).count, 3)
        let a2 = try await call("GET", "/api/models"); XCTAssertEqual(try Coding.decoder.rows(ModelInfo.self, from: a2).count, 4)
        let a3 = try await read(ServerInfo.self, "/api/version"); XCTAssertNotNil(a3.can)
        let a4 = try await read(DeviceList.self, "/api/devices"); XCTAssertEqual(a4.devices.count, 1)
        let done = try await read(DoneList.Page.self, "/api/tasks/history?open=1&q=a")
        XCTAssertGreaterThan(done.tasks.count, 5)
        let a5 = try await read(TaskDays.self, "/api/tasks/days?tz=UTC"); XCTAssertGreaterThan(a5.days.count, 5)
        let a6 = try await read(TaskStats.self, "/api/tasks/stats?days=0"); XCTAssertGreaterThan(a6.done, 10)
        for by in ["project", "task", "model", "pool", "purpose", "chat"] { let a7 = try await read(UsageReport.self, "/api/tasks/usage?by=\(by)&days=7"); XCTAssertFalse(a7.rows.isEmpty, by) }
        let a8 = try await read(FeedList.Page.self, "/api/tasks/feed"); XCTAssertGreaterThan(a8.rows.count, 10)
        struct Changes: Decodable { let parts: [TouchedPart] }
        let a9 = try await read(Changes.self, c + "/taskchanges?todo=t-form"); XCTAssertEqual(a9.parts.first?.files.count, 2)
        let a10 = try await read(FileChange.self, c + "/taskfile?todo=t-form&path=src/order.js"); XCTAssertEqual(a10.text, ExampleData.orderDiff)
        let a11 = try await read(FilePart.self, "/api/projects/bakery/file?path=src/order.js"); XCTAssertEqual(a11.marks?.count, 1)
        let a12 = try await read(FilePart.self, "/api/projects/bakery/file?path=.env"); XCTAssertEqual(a12.kind, "secret")
        let a13 = try await read(FilePart.self, "/api/projects/bakery/file?path=design/order-form.png"); XCTAssertNotNil(a13.data)
        let a14 = try await read(UndoView.self, c + "/undo?todo=t-form"); XCTAssertEqual(a14.files, 2)
        let a15 = try await read(AppStore.EntryWhole.self, "/api/inbox/entry?id=h-4"); XCTAssertEqual(a15.item?.kind, "ask")
        _ = try await read(FolderInfo.self, c + "/folder")
        for path in ["/api/site?chat=x&port=1", "/api/speech", "/api/hearing"] { try await call("GET", path, status: 409) } // said so, not broken
    }

    /// The numbers of the diffs hold: the lines counted are the lines there.
    func testDiffs() {
        for f in ExampleComputer.shared.changes.values.joined() {
            let lines = (f["text"] as! String).split(separator: "\n")
            XCTAssertEqual(lines.filter { $0.hasPrefix("+") }.count, f["add"] as? Int, f["path"] as! String)
            XCTAssertEqual(lines.filter { $0.hasPrefix("-") }.count, f["del"] as? Int, f["path"] as! String)
        }
    }

    func testMessageBecomesTask() async throws {
        let e = ExampleComputer.shared, id = "example-bakery"
        try await call("POST", "/api/chats/\(id)/messages", ["text": "Paint it green", "client_id": "one"])
        XCTAssertEqual(e.chats[id]?.items.last?["id"] as? String, "u-one")
        try await wait("its report") { e.chats[id]!.done.contains { $0["title"] as? String == "Paint it green" } }
        let said = e.chats[id]!.items.compactMap { $0["text"] as? String }.joined()
        XCTAssertTrue(said.contains("no agent has read your message"))
    }

    func testAnswers() async throws {
        let e = ExampleComputer.shared
        try await call("POST", "/api/chats/example-bakery/messages", ["text": "Yes, tonight", "client_id": "two", "answers": "b-15"])
        try await call("POST", "/api/chats/example-trail/answer", ["request_id": "h-4", "allow": true])
        try await call("POST", "/api/chats/example-bakery/answertodo", ["id": "t-letter", "text": "Saturday", "client_id": "three"])
        try await call("POST", "/api/inbox/read", ["id": "n-1"])
        XCTAssertTrue(e.inbox().isEmpty)
        try await wait("the end") { e.find("t-letter")?.todo["stage"] as? String == "done" && e.chats["example-trail"]!.state["status"] as? String == "idle" }
        XCTAssertTrue(e.chats["example-trail"]!.items.contains { ($0["result"] as? String)?.contains("main -> main") == true })
    }

    /// Not among the computers, and nothing of it left on the device.
    func testNothingStays() async throws {
        let d = UserDefaults.standard, all = Macs.all
        d.set(["example|a": "typed", "other|a": "mine"], forKey: "composerDrafts")
        d.set(true, forKey: "hasTopics.example"); d.set(["src"], forKey: "files.open.example.bakery"); d.set(1, forKey: "feedSeen.other")
        Example.clean()
        XCTAssertEqual(d.dictionary(forKey: "composerDrafts") as? [String: String], ["other|a": "mine"])
        XCTAssertNil(d.object(forKey: "hasTopics.example")); XCTAssertNil(d.object(forKey: "files.open.example.bakery")); XCTAssertNotNil(d.object(forKey: "feedSeen.other"))
        for k in ["composerDrafts", "feedSeen.other"] { d.removeObject(forKey: k) }
        let c = Computers.shared
        guard c.all.isEmpty else { return }
        c.showExample()
        XCTAssertTrue(c.current.isExample); XCTAssertEqual(Macs.all, all); XCTAssertNil(Macs.current)
        c.leaveExample()
        XCTAssertNil(c.current.mac)
    }
}
