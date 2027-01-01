import XCTest
@testable import Lunokod

/// What an older or a newer computer sends, and what's broken.
@MainActor final class ReadingTests: XCTestCase {
    /// Rows broken in every place, unknown kinds and events: what's checked stands with the screen that shows it.
    func testBroken() { XCTAssertEqual(UnknownDemo.wrong(ChatModel(id: "demo", store: AppStore(mac: nil))), []) }

    /// Everything from a later version has fields more, at every level: they change nothing.
    func testNewer() throws {
        func more(_ v: Any) -> Any {
            if let o = v as? [String: Any] { return o.mapValues(more).merging(["from_the_future": ["x": [1, NSNull()]] as [String: Any]]) { a, _ in a } }
            return (v as? [Any])?.map(more) ?? v
        }
        func chat(_ change: (Any) -> Any) throws -> ChatModel {
            let c = ChatModel(id: "chat-1", store: AppStore(mac: nil))
            // What an agent gave a tool is anybody's: that stays as it is.
            func apart(_ m: [String: Any]) -> [String: Any] {
                var m = change(m) as! [String: Any]
                m["items"] = (m["items"] as? [[String: Any]])?.map { var i = $0; i["input"] = nil; return i }
                return m
            }
            c.apply(try decoded(SnapPush.self, apart(try Examples.message("chat"))))
            c.apply(try decoded(EventsPush.self, change(try Examples.message("events"))).events)
            return c
        }
        let now = try chat { $0 }, later = try chat(more)
        XCTAssertGreaterThan(now.boxes.count, 20)
        XCTAssertEqual(later.boxes.filter { $0.id != "a-2" }.map(\.item), now.boxes.filter { $0.id != "a-2" }.map(\.item)) // a-2 comes with its input
        XCTAssertEqual(later.todos, now.todos)
        XCTAssertEqual(later.doneTodos, now.doneTodos)
        XCTAssertEqual(later.meta, now.meta)
        XCTAssertEqual(later.state, now.state)
        let list = try Examples.message("list"), a = try decoded(ListPush.self, list), b = try decoded(ListPush.self, more(list))
        XCTAssertEqual(a.chats, b.chats)
        XCTAssertEqual(a.tasks, b.tasks)
    }

    /// Any single field of a chat or a list gone or of another type: the rest is still there.
    func testAnyFieldBroken() throws {
        for name in ["chat", "list"] {
            let whole = try Examples.message(name), rows = name == "chat" ? "items" : "chats"
            let all = try XCTUnwrap(whole[rows] as? [[String: Any]])
            var tried = 0
            for (i, row) in all.enumerated() {
                for field in row.keys {
                    for wrong in [nil, NSNull(), ["odd": 1], "odd", 7] as [Any?] {
                        var bad = row, m = whole // beside a good one
                        bad[field] = wrong
                        m[rows] = [bad, all[0]]
                        let left: Int
                        if name == "chat" { left = try decoded(SnapPush.self, m).items.count } else { left = try decoded(ListPush.self, m).chats.all.count }
                        XCTAssertEqual(left, 2, "\(name) \(i) \(field)")
                        tried += 1
                    }
                }
            }
            XCTAssertGreaterThan(tried, 50)
        }
    }

    func testNoMessageAtAll() {
        for s in ["", "{", "[]", "null", #"{"t":"snap"}"#, #"{"chat":"a","seq":1,"items":{}}"#, "\u{0}\u{1}"] {
            XCTAssertNil(try? Coding.decoder.decode(SnapPush.self, from: Data(s.utf8)), s)
            XCTAssertNil(try? Coding.decoder.decode(ListPush.self, from: Data(s.utf8)), s)
        }
    }

    /// What a server can, by name, or for one that names nothing by its number.
    func testServers() throws {
        let old = try decoded(ServerInfo.self, ["api": 9]), oldest = try decoded(ServerInfo.self, [:]), new = try decoded(ServerInfo.self, ["api": 40, "can": ["undo", "fly"], "app_api": 9])
        XCTAssertTrue(old.can("topics") && !old.can("repos") && !old.can("worked_out"))
        XCTAssertTrue(oldest.old && !oldest.can("repeat"))
        XCTAssertTrue(new.can("undo") && !new.can("sites") && new.wantsNewerApp)
        XCTAssertTrue(AppVersion.later("0.10.0", than: "0.9.1"))
        XCTAssertFalse(AppVersion.later("0.9.1", than: "0.9.1"))
    }

    func testDates() throws {
        func date(_ s: String) throws -> Date { try decoded([Date].self, [s])[0] }
        XCTAssertEqual(try date("2026-03-01T09:40:00Z"), try date("2026-03-01T10:40:00.000+01:00"))
        XCTAssertEqual(try date("yesterday"), .distantPast)
    }

    func testLinks() throws {
        let key = String(repeating: "A", count: 43), mac = String(repeating: "0a", count: 16)
        let q = "relay=wss%3A%2F%2Flunokod.semenov.ai&mac=\(mac)&key=\(key)&secret=c2VjcmV0&name=Work+bench"
        let l = try XCTUnwrap(PairLink("lunokod://pair?" + q))
        XCTAssertEqual([l.macID, l.name, l.relay], [mac, "Work bench", "wss://lunokod.semenov.ai"])
        XCTAssertEqual(l.secret, Data("secret".utf8))
        XCTAssertEqual(PairLink("https://lunokod.semenov.ai/pair#" + q), l)
        XCTAssertEqual(PairLink("https://hegemon.semenov.ai/pair#" + q.replacingOccurrences(of: "lunokod", with: "hegemon")), l) // the address before
        XCTAssertEqual(PairLink("hegemon://pair?" + q), l) // a server from before the new name
        for bad in ["", "lunokod://chat?" + q, "lunokod://pair?" + q.replacingOccurrences(of: "wss", with: "ws"), "lunokod://pair?" + q.replacingOccurrences(of: mac, with: "0a"),
                    "lunokod://pair?" + q.replacingOccurrences(of: key, with: "AAAA"), "lunokod://pair?" + q.replacingOccurrences(of: "c2VjcmV0", with: "")] {
            XCTAssertNil(PairLink(bad), bad)
        }
    }
}
