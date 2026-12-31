import XCTest
@testable import Hegemon

/// A chat and the list while the connection breaks and comes back: nothing is lost, nothing is there twice.
@MainActor final class LostTests: XCTestCase {
    private let ts = "2026-03-01T09:40:00Z"
    private func item(_ id: String, _ kind: String, _ text: String, _ state: String = "done") -> [String: Any] { ["id": id, "kind": kind, "text": text, "state": state, "ts": ts] }
    private func put(_ seq: Int, _ it: [String: Any]) -> [String: Any] { ["seq": seq, "op": "put", "item": it] }
    private func snap(_ seq: Int, _ items: [[String: Any]]) -> [String: Any] {
        ["t": "snap", "chat": "a", "seq": seq, "items": items, "state": ["status": "idle", "running": false], "meta": ["id": "a", "project": "Garden", "title": "Garden"]]
    }
    private func texts(_ c: ChatModel) -> [String] { c.boxes.map { $0.item.text ?? "" } }

    private func until(_ what: String, _ seconds: Double = 3, _ line: UInt = #line, _ ok: () -> Bool) async {
        for _ in 0..<Int(seconds * 200) { if ok() { return }; try? await Task.sleep(for: .milliseconds(5)) }
        XCTFail("waited in vain: \(what)", line: line)
    }

    override func setUp() async throws { Outbox.shared.forget(chat: "a") }

    // MARK: A chat by itself

    /// A chat holds it only weakly.
    private let alone = AppStore(mac: nil)
    private func chat() throws -> ChatModel {
        let c = ChatModel(id: "a", store: alone)
        c.apply(try decoded(SnapPush.self, snap(5, [item("u-1", "user", "Hello"), item("t-1", "text", "The", "streaming")])))
        return c
    }
    private func events(_ evs: [[String: Any]]) throws -> [ChatEvent] { try decoded(EventsPush.self, ["chat": "a", "events": evs]).events }

    func testOverlap() throws {
        let c = try chat()
        let grow: [[String: Any]] = [["seq": 6, "op": "append", "id": "t-1", "field": "text", "s": " gate"], put(7, item("u-2", "user", "And?"))]
        c.apply(try events(grow))
        c.apply(try events(grow + [["seq": 8, "op": "append", "id": "t-1", "field": "text", "s": " is dry"]]))
        XCTAssertEqual(texts(c), ["Hello", "The gate is dry", "And?"])
        XCTAssertEqual(c.seq, 8)
        // The chat whole, over what's there; what was on its way before it is passed over.
        c.apply(try decoded(SnapPush.self, snap(9, [item("u-1", "user", "Hello"), item("t-1", "text", "The gate is dry.")])))
        c.apply(try events([["seq": 9, "op": "append", "id": "t-1", "field": "text", "s": "."]]))
        XCTAssertEqual(texts(c), ["Hello", "The gate is dry."])
    }

    /// There's no connection. The chat whole, once it's back, mustn't take away what wasn't sent (till Dec 31 it did, without a word).
    func testNotSentStays() async throws {
        let c = try chat()
        c.send("Paint it", images: [])
        XCTAssertEqual(c.boxes.last?.item.state, "sending")
        await until("it failed") { c.boxes.last?.item.state == "failed" }
        c.apply(try decoded(SnapPush.self, snap(9, [item("u-1", "user", "Hello")])))
        XCTAssertEqual(texts(c), ["Hello", "Paint it"])
        XCTAssertEqual(c.boxes.last?.item.state, "failed")
    }

    /// "Not sent", but it had got there: the computer's word counts, whether it comes alone or with the whole chat.
    func testItGotThere() async throws {
        for whole in [false, true] {
            let c = try chat()
            c.send("Paint it", images: [])
            await until("it failed") { c.boxes.last?.item.state == "failed" }
            let id = "u-" + (try XCTUnwrap(c.boxes.last?.id.dropFirst("local-".count)))
            let it = item(id, "user", "Paint it", "sent")
            if whole { c.apply(try decoded(SnapPush.self, snap(9, [item("u-1", "user", "Hello"), it]))) } else { c.apply(try events([put(6, it)])) }
            XCTAssertEqual(c.boxes.filter { $0.item.text == "Paint it" }.map(\.id), [id], "whole: \(whole)")
        }
    }

    /// Two alike are two.
    func testTwoAlike() throws {
        let c = try chat()
        c.send("Yes", images: []); c.send("Yes", images: [])
        let mine = c.boxes.suffix(2).map { "u-" + $0.id.dropFirst("local-".count) }
        c.apply(try events([put(6, item(mine[0], "user", "Yes", "sent")), put(7, item(mine[1], "user", "Yes", "queued"))]))
        XCTAssertEqual(c.boxes.suffix(2).map(\.id), mine)
        XCTAssertEqual(c.boxes.count, 4)
    }

    // MARK: Over a connection

    private let computer = PretendComputer()
    /// What the computer has of the chat: all its events; and how many it still has at hand.
    private var log: [[String: Any]] = []

    /// Subscriptions as backend/subscribe.go answers them.
    private func store(remembers: Bool = true) async -> AppStore {
        let list: [String: Any] = ["t": "list", "rev": 1, "chats": [["id": "a", "project": "Garden", "title": "Garden", "status": "idle"]], "tasks": [], "topics": []]
        computer.fate = { r in ["/api/projects", "/api/models"].contains(r.path) ? .answer(200, []) : .answer(200, ["ok": true]) }
        computer.after = { [computer, unowned self] r in
            guard r.method == "SUB" else { return }
            if r.path == "/chats" { computer.push(list); return }
            let after = r.body["after"] as? Int ?? 0
            if after > 0, remembers { computer.push(["t": "evs", "chat": "a", "events": log.filter { $0["seq"] as! Int > after }]) }
            else { computer.push(snap(log.last?["seq"] as? Int ?? 1, log.map { $0["item"] as! [String: Any] })) }
        }
        RelayConnection.use(await computer.connection(), for: computer.id)
        return AppStore(mac: computer.paired)
    }

    func testAway() async throws {
        log = [put(1, item("u-1", "user", "Hello")), put(2, item("t-1", "text", "Hi"))]
        let s = await store()
        s.start()
        let c = s.chat("a")
        await until("the chat") { c.boxes.count == 2 && s.connection == .online }
        // It breaks, and two more come meanwhile.
        log += [put(3, item("u-3", "user", "And?")), put(4, item("t-2", "text", "Done"))]
        computer.cut()
        await until("the rest") { c.seq == 4 }
        XCTAssertEqual(texts(c), ["Hello", "Hi", "And?", "Done"])
        XCTAssertEqual(computer.requests("SUB", "/chats/a").last?.body["after"] as? Int, 2)
        XCTAssertEqual(s.chats.map(\.id), ["a"])
        s.pause()
    }

    /// The answer to a message is lost, with a server that remembers its events and one that sends the chat whole.
    func testMessageWhileItBreaks() async throws {
        for remembers in [true, false] {
            log = [put(1, item("u-1", "user", "Hello"))]
            let s = await store(remembers: remembers)
            let answers = computer.fate
            var n = 0
            computer.fate = { [unowned self] r in
                guard r.path == "/api/chats/a/messages" else { return answers(r) }
                n += 1
                let id = "u-" + (r.body["client_id"] as! String)
                if !log.contains(where: { ($0["item"] as! [String: Any])["id"] as! String == id }) { log.append(put(2, item(id, "user", "Paint it", "sent"))) }
                return n == 1 ? .doneAndLost(["ok": true]) : .answer(200, ["ok": true])
            }
            s.start()
            let c = s.chat("a")
            await until("the chat") { c.boxes.count == 1 && s.connection == .online }
            c.send("Paint it", images: [])
            await until("it's there") { c.boxes.last?.item.state == "sent" }
            XCTAssertEqual(texts(c), ["Hello", "Paint it"], "remembers: \(remembers)")
            s.pause()
        }
    }

    /// Taken back while it's queued: into the box with its secret, though the first answer is lost; and one that has been read stays.
    func testTakeBack() async throws {
        log = [put(1, item("u-1", "user", "Hello", "sent"))]
        let s = await store()
        let answers = computer.fate
        var asked = 0, sent = 1
        computer.fate = { [unowned self] r in
            if r.path == "/api/chats/a/messages" {
                sent += 1
                var it = item("u-" + (r.body["client_id"] as! String), "user", r.body["text"] as! String, "queued")
                it["takeable"] = true
                if let v = r.body["secrets"] as? [String], !v.isEmpty { it["secrets"] = ["s-1"] }
                log.append(put(sent, it))
                computer.push(["t": "evs", "chat": "a", "events": [log.last!]])
                return .answer(200, ["ok": true])
            }
            guard r.path == "/api/chats/a/takeback" else { return answers(r) }
            asked += 1
            return asked == 1 ? .doneAndLost(["ok": true]) : .answer(409, ["error": "It has been read", "code": "already_read"])
        }
        s.start()
        let c = s.chat("a"), box = Composer.draftKey(computer.paired.id, "a")
        _ = Drafts.take(box)
        await until("the chat") { c.boxes.count == 1 && s.connection == .online }
        c.send("Paint it", images: [], secrets: [SecretAttachment(value: "green")])
        await until("queued") { c.boxes.last?.item.state == "queued" }
        XCTAssertTrue(c.canTakeBack(try XCTUnwrap(c.boxes.last?.item)))
        Drafts.keep("And", for: box)
        c.takeBack(c.boxes.last!.item)
        await until("it's back") { c.taking.isEmpty }
        XCTAssertEqual(c.boxes.last?.item.text, "Hello")
        let back = Drafts.take(box)
        XCTAssertEqual(back.text, "Paint it\n\nAnd")
        XCTAssertEqual(back.enclosed.secrets.map(\.value), ["green"])

        c.send("Quickly", images: [])
        await until("queued") { c.boxes.last?.item.text == "Quickly" && c.boxes.last?.item.state == "queued" }
        let it = try XCTUnwrap(c.boxes.last?.item)
        c.takeBack(it)
        await until("refused") { c.taking.isEmpty }
        XCTAssertNotNil(c.notTaken[it.id])
        XCTAssertEqual(c.boxes.last?.id, it.id)
        XCTAssertNil(Drafts.text(box))
        s.pause()
    }

    /// Not sent, and the chat left: it's there in the next one and after a new start, and goes under the same ID, once, to the chat's end.
    func testNotSentIsKept() async throws {
        log = [put(1, item("u-1", "user", "Hello"))]
        let s = await store()
        let answers = computer.fate
        var refuses = true, ids: [String] = []
        computer.fate = { [unowned self] r in
            guard r.path == "/api/chats/a/messages" else { return answers(r) }
            ids.append(r.body["client_id"] as! String)
            if refuses { return .answer(500, ["error": "couldn't reach Claude"]) }
            XCTAssertEqual((r.body["images"] as? [Any])?.count, 1)
            let it = put(9, item("u-" + ids.last!, "user", "Paint it", "queued"))
            log.append(it)
            computer.push(["t": "evs", "chat": "a", "events": [it]])
            return .answer(200, ["ok": true])
        }
        s.start()
        var c: ChatModel? = s.chat("a")
        await until("the chat") { c?.boxes.count == 1 && s.connection == .online }
        let picture = UIGraphicsImageRenderer(size: CGSize(width: 20, height: 20)).image { $0.fill(CGRect(x: 0, y: 0, width: 20, height: 20)) }
        c?.send("Paint it", images: [try XCTUnwrap(Attachment(image: picture))])
        s.close("a") // Back, while it's on its way
        c = nil
        await until("it failed") { Outbox.shared.failed(in: "a") }
        Outbox.shared.readAgain()
        let d = s.chat("a")
        XCTAssertEqual(texts(d), ["Paint it"]) // before the computer says anything
        await until("the chat again") { d.boxes.count == 2 }
        let mine = try XCTUnwrap(d.boxes.last?.item)
        XCTAssertEqual(mine.state, "failed")
        XCTAssertEqual(mine.images?.count, 1)
        d.apply(try decoded(EventsPush.self, ["chat": "a", "events": [put(8, item("t-8", "text", "Meanwhile"))]]).events)
        refuses = false
        d.sendAgain(mine)
        await until("it's there") { d.boxes.last?.item.state == "queued" }
        XCTAssertEqual(texts(d), ["Hello", "Meanwhile", "Paint it"])
        XCTAssertEqual(Set(ids).count, 1)
        XCTAssertEqual(ids.count, 2)
        XCTAssertTrue(Outbox.shared.of("a", on: computer.id).isEmpty)
        Outbox.shared.readAgain()
        XCTAssertTrue(Outbox.shared.of("a", on: computer.id).isEmpty)
        s.pause()
    }

    /// No connection: the messages wait and say so, and go by themselves once it's back, each once and in their order; also after a new start.
    func testTheyGoByThemselves() async throws {
        for anew in [false, true] {
            log = [put(1, item("u-1", "user", "Hello"))]
            let s = await store()
            let answers = computer.fate
            var came: [String] = [], n = 1
            computer.fate = { [unowned self] r in
                guard r.path == "/api/chats/a/messages" else { return answers(r) }
                came.append(r.body["text"] as! String)
                n += 1
                log.append(put(n, item("u-" + (r.body["client_id"] as! String), "user", came.last!, "sent")))
                computer.push(["t": "evs", "chat": "a", "events": [log.last!]])
                return .answer(200, ["ok": true])
            }
            s.start()
            let c = s.chat("a")
            await until("the chat") { c.boxes.count == 1 && s.connection == .online }
            computer.closes = 4404
            computer.cut()
            c.send("One", images: [])
            await until("it waits") { c.boxes.last.map { c.waits($0.item) } == true && Outbox.shared.messages.last?.waits == true }
            c.send("Two", images: [])
            XCTAssertEqual(c.boxes.suffix(2).map(\.item.state), ["sending", "sending"])
            XCTAssertFalse(Outbox.shared.failed(in: "a"))
            if anew { Outbox.shared.readAgain(); XCTAssertEqual(Outbox.shared.messages.map(\.waits), [true, true]) }
            computer.closes = nil
            await until("both are there", 8) { came.count == 2 && Outbox.shared.messages.isEmpty }
            XCTAssertEqual(came, ["One", "Two"], "anew: \(anew)")
            await until("in the chat") { self.texts(c) == ["Hello", "One", "Two"] && c.boxes.allSatisfy { $0.item.state != "sending" } }
            s.pause()
        }
    }

    /// Hours later the words may be out of date: then it's for the user to say.
    func testOldOnesDoNotGo() async throws {
        log = [put(1, item("u-1", "user", "Hello"))]
        let s = await store()
        s.start()
        let c = s.chat("a")
        await until("the chat") { c.boxes.count == 1 && s.connection == .online }
        var m = Outbox.Message(id: "old", computer: computer.id, chat: "a", text: "Long ago")
        m.at = .now - Outbox.fresh - 1
        m.waits = true
        Outbox.shared.put(m)
        c.showUnsent()
        Outbox.shared.goOn(by: s)
        await until("not sent") { c.boxes.last?.item.state == "failed" }
        XCTAssertTrue(computer.requests("POST", "/api/chats/a/messages").isEmpty)
        s.pause()
    }

    /// A secret isn't written: after a new start the message goes back into the box, with what there is of it.
    func testSecretIsNotWritten() async throws {
        let c = try chat()
        c.send("The key", images: [], files: [FileAttachment(name: "a.txt", data: Data("plan".utf8))], secrets: [SecretAttachment(value: "hunter2-hunter2")])
        await until("it failed") { c.boxes.last?.item.state == "failed" }
        try? await Task.sleep(for: .milliseconds(200)) // the file is written beside
        let home = URL.applicationSupportDirectory.appendingPathComponent("ai.semenov.hegemon/outbox")
        let files = FileManager.default.enumerator(at: home, includingPropertiesForKeys: nil)?.compactMap { try? Data(contentsOf: $0 as! URL) } ?? []
        XCTAssertGreaterThan(files.count, 1)
        XCTAssertFalse(files.contains { $0.range(of: Data("hunter2".utf8)) != nil })
        Outbox.shared.readAgain()
        c.apply(try decoded(SnapPush.self, snap(9, [])))
        let it = try XCTUnwrap(c.boxes.last?.item), m = try XCTUnwrap(c.unsent(it))
        XCTAssertTrue(m.lostSecrets && !m.lostFiles)
        c.sendAgain(it) // not without it
        XCTAssertEqual(c.boxes.last?.item.state, "failed")
        c.unsentToBox(it)
        let box = Drafts.take(Composer.draftKey(nil, "a"))
        XCTAssertEqual(box.text, "The key")
        XCTAssertEqual(box.enclosed.files.map(\.data), [Data("plan".utf8)])
        XCTAssertTrue(c.boxes.isEmpty)
    }

    /// The first message of a project: back in the box, and under the same ID while it's the same.
    func testDraftComesBack() async {
        let box = "m|new:garden", with = Enclosed(files: [FileAttachment(name: "a.txt", data: Data())])
        _ = Drafts.take(box)
        let id = Drafts.clientID("Plant", with, for: box)
        let e = await Drafts.send("Plant", with, from: box) { "no connection" }
        XCTAssertEqual(e, "no connection")
        XCTAssertEqual(Drafts.text(box), "Plant")
        XCTAssertEqual(Drafts.enclosed(box).files, with.files)
        XCTAssertEqual(Drafts.clientID("Plant", Drafts.enclosed(box), for: box), id)
        XCTAssertNotEqual(Drafts.clientID("Plant trees", with, for: box), id)
        let last = Drafts.clientID("Plant", with, for: box)
        _ = Drafts.take(box)
        _ = await Drafts.send("Plant", with, from: box) { nil }
        XCTAssertNil(Drafts.text(box))
        XCTAssertNotEqual(Drafts.clientID("Plant", with, for: box), last)
    }

    /// The app was closed on the way: what was attached is gone, the words are in their box. Sent once more they're that same message, for a day.
    func testSentAgainAfterClosing() {
        let box = "m|new:shed", with = Enclosed(files: [FileAttachment(name: "a.txt", data: Data("a".utf8))])
        let id = Drafts.clientID("Plant", with, for: box), said = SameAgain.id("q", "Yes")
        Drafts.startAnew()
        XCTAssertEqual(Drafts.clientID("Plant", Enclosed(), for: box), id)
        XCTAssertEqual(Drafts.clientID("Plant", Enclosed(), for: box), id) // and once more
        XCTAssertEqual(SameAgain.id("q", "Yes"), said)
        Drafts.startAnew()
        let anew = Enclosed(files: [FileAttachment(name: "a.txt", data: Data("a".utf8))])
        XCTAssertNotEqual(Drafts.clientID("Plant", anew, for: box), id) // attached anew: it may be another
        Drafts.startAnew()
        XCTAssertNotEqual(Drafts.clientID("Plant trees", Enclosed(), for: box), id)
        for b in [box, "again|q"] { Drafts.made(b) }
    }

    func testHugeNumber() { XCTAssertNotNil(JSONValue.number(1e300).string); XCTAssertEqual(JSONValue.number(12).string, "12") }

    /// What was subscribed to over the last connection, in order.
    private func lastSubscribed() -> [String] { computer.came.filter { $0.method == "SUB" && $0.on == computer.sockets.count }.map(\.path) }

    /// It breaks once more between the list and the chat, or right after the last of them: all of it is on the connection that stays.
    func testBreaksWhileSubscribing() async throws {
        for answered in [false, true] {
            log = [put(1, item("u-1", "user", "Hello"))]
            let s = await store()
            s.start()
            let c = s.chat("a")
            await until("the chat") { c.boxes.count == 1 && s.connection == .online }
            let answers = computer.fate, says = computer.after
            var breaks = 1
            computer.fate = { r in
                guard !answered, r.path == "/chats/a", breaks > 0 else { return answers(r) }
                breaks -= 1
                return .lost
            }
            computer.after = { [computer] r in
                says(r)
                guard answered, r.path == "/chats/a", breaks > 0 else { return }
                breaks -= 1
                computer.cut()
            }
            let before = computer.sockets.count
            computer.cut()
            await until("a third connection") { self.computer.sockets.count == before + 2 && self.lastSubscribed().count >= 2 && s.connection == .online }
            XCTAssertEqual(lastSubscribed(), ["/chats", "/chats/a"], "answered: \(answered)")
            // The list lives.
            computer.push(["t": "list", "rev": 9, "chats": [["id": "b", "project": "Pond", "title": "Pond", "status": "idle"]], "tasks": [], "topics": []])
            await until("the new list") { s.chats.map(\.id) == ["b"] }
            s.pause()
        }
    }

    /// A chat that's gone doesn't keep the list from coming.
    func testChatThatIsGone() async throws {
        let s = await store()
        let answers = computer.fate
        computer.fate = { r in r.path == "/chats/a" ? .answer(404, ["error": "no such chat"]) : answers(r) }
        computer.after = { [computer] r in
            if r.path == "/chats" { computer.push(["t": "list", "rev": 1, "chats": [], "tasks": [], "topics": []]) }
        }
        let c = s.chat("a")
        s.start()
        await until("the list") { s.listLoaded && s.connection == .online }
        XCTAssertEqual(lastSubscribed(), ["/chats", "/chats/a"])
        XCTAssertTrue(c.boxes.isEmpty)
        s.pause()
    }

    /// The chat asked for anew when the connection breaks: it comes with the rest, whole.
    func testAskedWhileItBreaks() async throws {
        log = [put(1, item("u-1", "user", "Hello"))]
        let s = await store()
        s.start()
        let c = s.chat("a")
        await until("the chat") { c.boxes.count == 1 && s.connection == .online }
        let answers = computer.fate
        var n = 0
        computer.fate = { r in
            guard r.path == "/chats/a" else { return answers(r) }
            n += 1
            return n == 1 ? .lost : answers(r)
        }
        s.askWhole("a")
        await until("it's asked again") { n == 2 && s.connection == .online }
        XCTAssertEqual(lastSubscribed(), ["/chats", "/chats/a"])
        XCTAssertEqual(computer.requests("SUB", "/chats/a").last?.body["after"] as? Int, 0)
        s.pause()
    }

    /// A change of the list that isn't to the one here: all of it is asked for, and shown.
    func testListThatDoesNotFit() async throws {
        let s = await store()
        s.start()
        await until("the list") { s.listLoaded && s.connection == .online }
        let asked = computer.requests("SUB", "/chats").count
        computer.push(["t": "list+", "from": 7, "rev": 8, "chats": ["gone": ["a"], "n": 0]])
        await until("it's asked for again") { self.computer.requests("SUB", "/chats").count == asked + 1 }
        XCTAssertEqual(s.chats.map(\.id), ["a"])
        s.pause()
    }
}
