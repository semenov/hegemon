import CryptoKit
import XCTest
@testable import Hegemon

/// The examples in protocol/, which the server's tests hold too (backend/examples_test.go): what it sends is read here as it means it.
@MainActor final class ProtocolTests: XCTestCase {
    private func example(_ name: String) throws -> [String: Any] {
        let url = try XCTUnwrap(Bundle(for: Self.self).url(forResource: name, withExtension: "json", subdirectory: "protocol"))
        return try XCTUnwrap(JSONSerialization.jsonObject(with: Data(contentsOf: url)) as? [String: Any])
    }
    private func message<T: Decodable>(_ e: [String: Any], as: T.Type = T.self) throws -> T {
        try Coding.decoder.decode(T.self, from: JSONSerialization.data(withJSONObject: try XCTUnwrap(e["message"])))
    }
    private func shows(_ e: [String: Any]) throws -> [String: Any] { try XCTUnwrap(e["shows"] as? [String: Any]) }

    // MARK: Encryption

    private func hex(_ v: Any?) throws -> Data {
        let s = try XCTUnwrap(v as? String)
        return Data(stride(from: 0, to: s.count, by: 2).map { UInt8(s.dropFirst($0).prefix(2), radix: 16)! })
    }
    private func bytes(_ k: SymmetricKey) -> Data { k.withUnsafeBytes { Data($0) } }

    func testHandshakeAndMessages() throws {
        let e = try example("crypto"), h = try XCTUnwrap(e["handshake"] as? [String: Any])
        let device = try Curve25519.KeyAgreement.PrivateKey(rawRepresentation: hex(h["device_private"]))
        let eph = try Curve25519.KeyAgreement.PrivateKey(rawRepresentation: hex(h["device_eph_private"]))
        XCTAssertEqual(device.publicKey.rawRepresentation, try hex(h["device_key"]))
        XCTAssertEqual(eph.publicKey.rawRepresentation, try hex(h["device_eph"]))
        XCTAssertEqual(RelayConnection.proof(try hex(h["pair_secret"]), phoneKey: device.publicKey.rawRepresentation, ephKey: eph.publicKey.rawRepresentation), try hex(h["pair_proof"]))

        let keys = try RelayConnection.keys(phone: device, eph: eph, macKey: hex(h["computer_key"]), macEph: hex(h["computer_eph"]))
        let messages = try XCTUnwrap(e["messages"] as? [[String: Any]])
        XCTAssertEqual(messages.count, 3)
        for m in messages {
            let plain = try hex(m["plain"]), sealed = try hex(m["sealed"]), ours = m["from"] as? String == "device"
            if ours { XCTAssertEqual(try RelayConnection.seal(plain, number: UInt64(try XCTUnwrap(m["number"] as? Int)), key: keys.send), sealed) }
            let opened = try ChaChaPoly.open(ChaChaPoly.SealedBox(combined: sealed), using: ours ? keys.send : keys.receive)
            XCTAssertEqual(opened, plain)
            XCTAssertEqual(String(decoding: try RelayConnection.unpack(opened), as: UTF8.self), m["text"] as? String)
        }
    }

    func testNotification() throws {
        let e = try example("crypto"), h = try XCTUnwrap(e["handshake"] as? [String: Any]), n = try XCTUnwrap(e["notification"] as? [String: Any])
        let device = try Curve25519.KeyAgreement.PrivateKey(rawRepresentation: hex(h["device_private"]))
        let key = try XCTUnwrap(PushBox.key(phone: device, macKey: hex(h["computer_key"])))
        XCTAssertEqual(key, try hex(n["key"]))
        let box = try XCTUnwrap(n["box"] as? String), mac = try XCTUnwrap(n["computer_id"] as? String)
        let note = try XCTUnwrap(PushBox.open(box, mac: mac, key: key))
        XCTAssertEqual([note.title, note.body, note.chat, note.entry], ["Garden", "Готово: сайт открывается", "chat-1", "q-1"])
        XCTAssertNil(PushBox.open(box, mac: String(mac.reversed()), key: key), "another computer's")
    }

    func testDigits() throws {
        let d = try XCTUnwrap(try example("crypto")["digits"] as? [String: Any])
        let code = try XCTUnwrap(PairCode(try XCTUnwrap(d["typed"] as? String)))
        let x = try PairCode.Exchange(code, mac: try XCTUnwrap(d["computer_id"] as? String), own: .init(rawRepresentation: hex(d["device_private"])))
        XCTAssertEqual(x.share, try hex(d["device_share"]))
        let keys = try x.keys(hex(d["computer_share"]))
        XCTAssertEqual(keys.proof, try hex(d["device_proof"]))
        XCTAssertEqual(bytes(keys.box), try hex(d["link_key"]))
    }

    // MARK: A chat

    private func chat() throws -> (ChatModel, [String: Any]) {
        let e = try example("chat"), c = ChatModel(id: "chat-1", store: AppStore(mac: nil))
        c.apply(try message(e, as: SnapPush.self))
        return (c, try shows(e))
    }

    private func kind(_ it: Item) -> String {
        guard it.kind == "user" else { return it.kind }
        return it.isNews ? "news" : it.isNudge ? "nudge" : it.asksChat ? "question" : it.isLetter ? "letter" : "user"
    }

    func testChat() throws {
        let (c, shows) = try chat()
        let rows = try XCTUnwrap(shows["rows"] as? [[String: String]])
        XCTAssertEqual(c.visible.map { [$0.id, kind($0.item)] }, rows.map { [$0["id"]!, $0["as"]!] })
        XCTAssertEqual(c.boxes.filter(\.item.isUnknown).map(\.id), ["z-1"])

        let cards = try XCTUnwrap(shows["cards"] as? [String: [String]])
        XCTAssertEqual(Dictionary(uniqueKeysWithValues: c.exchanges.map { ($0.question.id, $0.inside.map(\.id)) } + c.newsTurns.map { ($0.news.id, $0.inside.map(\.id)) }), cards)
        XCTAssertEqual(c.exchanges.map(\.state), [.answered])

        let asks = try XCTUnwrap(shows["asks"] as? [String: [String: Any]])
        XCTAssertEqual(Set(c.boxes.filter { $0.item.replies != nil }.map(\.id)), Set(asks.keys))
        for (id, ask) in asks {
            let end = try XCTUnwrap(Closing(try XCTUnwrap(c.boxes.first { $0.id == id }), streaming: false))
            XCTAssertEqual(end.rest, ask["rest"] as? String)
            XCTAssertEqual(end.question, ask["question"] as? String)
            XCTAssertEqual(end.replies, ask["replies"] as? [String])
        }

        let tasks = try XCTUnwrap(shows["tasks"] as? [String: [String: String]]), all = c.todos + c.doneTodos
        XCTAssertEqual(all.count, tasks.count)
        for t in all {
            XCTAssertEqual(t.standing.rawValue, tasks[t.id]?["stage"], t.id)
            XCTAssertEqual(t.doer.tag, tasks[t.id]?["engine"], t.id)
            XCTAssertEqual(t.question, tasks[t.id]?["question"], t.id)
        }
        XCTAssertEqual(c.meta.engine, .claude)
        XCTAssertTrue(c.state.busy)
    }

    func testEvents() throws {
        let (c, _) = try chat(), e = try example("events"), shows = try shows(e)
        c.apply(try message(e, as: EventsPush.self).events)
        XCTAssertEqual(c.seq, shows["last_seq"] as? Int)
        func item(_ id: String) -> Item? { c.boxes.first { $0.id == id }?.item }
        for (id, state) in try XCTUnwrap(shows["changed"] as? [String: String]) { XCTAssertEqual(item(id)?.state, state) }
        for (id, text) in try XCTUnwrap(shows["texts"] as? [String: String]) { XCTAssertEqual(item(id)?.text, text) }
        for id in try XCTUnwrap(shows["gone"] as? [String]) { XCTAssertNil(item(id)) }
        XCTAssertEqual(c.todos.filter { $0.go == true }.map(\.id), shows["go"] as? [String])
        XCTAssertEqual(c.state.status, shows["status"] as? String)
        XCTAssertEqual(c.meta.title, shows["title"] as? String)
    }

    // MARK: The list

    func testList() throws {
        let e = try example("list"), first = try shows(e), l = try message(e, as: ListPush.self)
        XCTAssertEqual(l.chats.rows.map(\.id), first["chats"] as? [String])
        XCTAssertEqual(l.tasks?.rows.map(\.todo.id), first["tasks"] as? [String])
        XCTAssertEqual(l.inbox?.open.map(\.id), first["inbox"] as? [String])
        XCTAssertEqual(l.chats.rows.last?.engine, .codex)

        let next = try example("list_change"), then = try shows(next), ch = try message(next, as: ListChange.self)
        XCTAssertEqual(ch.from, l.rev)
        XCTAssertEqual(ch.chats?.applied(to: l.chats)?.rows.map(\.id), then["chats"] as? [String])
        XCTAssertEqual(ch.tasks?.applied(to: try XCTUnwrap(l.tasks))?.rows.map(\.todo.id), then["tasks"] as? [String])
        XCTAssertEqual(ch.rest.olderTopics, then["older_topics"] as? Int)
        XCTAssertNil(ch.rest.inbox)
    }

    // MARK: Answers

    func testAnswers() throws {
        let all = try XCTUnwrap(try example("answers")["messages"] as? [[String: Any]])
        let info = try Coding.decoder.decode(ServerInfo.self, from: JSONSerialization.data(withJSONObject: try XCTUnwrap(all[0]["body"])))
        XCTAssertTrue(info.can("worked_out"))
        XCTAssertFalse(info.can("sing"))
        XCTAssertEqual(all[1]["status"] as? Int, 404)
        XCTAssertNotNil((all[1]["body"] as? [String: Any])?["error"] as? String)
    }
}
