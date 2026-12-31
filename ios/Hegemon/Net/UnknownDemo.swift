import SwiftUI

#if DEBUG
/// -demoUnknown YES: a chat with no computer behind it, with items of kinds there aren't, with and without words, and items with a field missing or
/// wrong, some of them coming while it's open. First what the computer sends is read with a row broken in each place, and compared with what has to
/// be left; "unknown: all as it should be" in the probe log, and on the screen, or what isn't. HegemonUITests/UnknownItems (docs/testing.md); the same
/// without the screen: HegemonTests/ReadingTests.
@MainActor
struct UnknownDemo: View {
    @Environment(AppStore.self) private var store
    @State private var chat: ChatModel?
    @State private var verdict = ""

    static var on: Bool { UserDefaults.standard.bool(forKey: "demoUnknown") }

    var body: some View {
        NavigationStack {
            if let chat { ChatView(chat: chat) } else { Theme.ground }
        }
        .overlay(alignment: .bottom) { Text(verdict).font(.ui(9)).foregroundStyle(Theme.faint).accessibilityIdentifier("unknown.verdict").allowsHitTesting(false) }
        .preferredColorScheme(.dark)
        .task { await show() }
    }

    private static func read<T: Decodable>(_: T.Type, _ v: Any) throws -> T {
        try Coding.decoder.decode(T.self, from: JSONSerialization.data(withJSONObject: v))
    }

    private func show() async {
        guard chat == nil else { return }
        let c = ChatModel(id: "demo", store: store)
        let wrong = Self.wrong(c)
        verdict = "unknown: " + (wrong.isEmpty ? "all as it should be" : "WRONG: " + wrong.joined(separator: "; "))
        Log.probe(verdict)
        chat = c
    }

    /// What isn't read as it should be. The chat is filled with the items.
    static func wrong(_ c: ChatModel) -> [String] {
        var wrong: [String] = []
        func check(_ what: String, _ ok: Bool) { if !ok { wrong.append(what) } }
        do {
            try lists(check)
            try items(c, check)
        } catch { wrong.append("\(error)") }
        return wrong
    }

    /// The list with a row broken in each part, then a change that puts one beside a broken row, mends it, and breaks another.
    private static func lists(_ check: (String, Bool) -> Void) throws {
        func row(_ id: String) -> [String: Any] { ["id": id, "project": id, "title": id, "status": "idle"] }
        func task(_ id: String) -> [String: Any] { ["id": id, "text": "do", "chat": "a", "project": "a"] }
        let bad: [String: Any] = ["id": "b", "title": "b"], badTask: [String: Any] = ["id": "t2", "chat": "a", "project": "a"]
        let l = try Self.read(ListPush.self, [
            "t": "list", "rev": 1, "chats": [row("a"), bad, row("c")], "tasks": [task("t1"), badTask, task("t3")], "topics": [row("x"), 7],
            "agents": [["id": "claude", "state": "ready"], ["id": "codex"]], "limits": "none", "settings": ["model": "haiku"],
            "inbox": ["open": [["id": "q"]], "history": 1], "forecast": [["pool": "claude"]]])
        check("chats", l.chats.rows.map(\.id) == ["a", "c"] && l.chats.all.map(\.id) == ["a", "b", "c"])
        check("tasks", l.tasks?.rows.map(\.id) == ["a/t1", "a/t3"] && l.tasks?.all[1].id == "a/t2")
        check("topics", l.topics?.rows.map(\.id) == ["x"])
        check("agents", l.agents?.map(\.id) == ["claude"])
        check("the rest", l.limits == nil && l.settings?.model == "haiku" && l.inbox?.open.isEmpty == true && l.forecast?.isEmpty == true)
        let ch = try Self.read(ListChange.self, [
            "t": "list+", "from": 1, "rev": 2, "chats": ["set": [["at": 1, "row": row("b")], ["at": 2, "row": ["id": "c"]], ["at": 3, "row": row("d")]], "n": 4],
            "tasks": ["gone": ["a/t2"], "n": 2], "agents": [["id": "codex", "state": "ready"], [:]], "go": NSNull()])
        check("a change of chats", ch.chats?.applied(to: l.chats)?.rows.map(\.id) == ["a", "b", "d"])
        check("a broken task gone", l.tasks.flatMap { ch.tasks?.applied(to: $0) }?.all.map(\.id) == ["a/t1", "a/t3"])
        check("a change of agents", ch.rest.agents?.map(\.id) == ["codex"])
        if case .some(.none) = ch.rest.go {} else { check("go ended", false) }
        check("projects", try Coding.decoder.rows(Project.self, from: Data(#"[{"name":"a"},{"path":1},{"name":"b"}]"#.utf8)).map(\.name) == ["a", "b"])
        do { _ = try Self.read(ListPush.self, ["t": "list"]); check("no list at all", false) } catch {}
    }

    private static func items(_ c: ChatModel, _ check: (String, Bool) -> Void) throws {
        let ts = Coding.iso.string(from: .now)
        func it(_ id: String, _ kind: String, _ more: [String: Any] = [:]) -> [String: Any] { ["id": id, "kind": kind, "ts": ts].merging(more) { $1 } }
        let meta: [String: Any] = ["id": "demo", "project": "demo", "title": "demo", "questions": [["id": "q"]]]
        c.apply(try Self.read(SnapPush.self, ["chat": "demo", "seq": 1, "state": ["status": "idle", "running": true, "background": [["task": 1]]], "meta": meta,
            "todos": [["id": "t1", "text": "do"], ["id": "t2"]],
            "items": [
                it("u1", "user", ["text": "Draw it on a map", "state": "sent"]),
                it("k1", "map", ["place": "Porto"]),                                             // three in a row, with what isn't drawn between: a line
                it("s1", "turn", ["state": "quiet"]), it("h1", "thinking", ["state": "done", "duration_ms": 900]),
                it("k2", "map"), ["kind": "text", "ts": ts],
                it("a1", "text", ["text": "Here is the way from the station to the river.", "state": "done"]),
                it("k3", "poll", ["text": "Which day suits you: **Friday** or Saturday?"]),      // words of its own
                it("e1", "turn", ["duration_ms": 3000]),
                it("u2", "user", ["text": "And the photos?", "state": "sent"]),
                it("n1", "notice", ["text": "Three photos were added to the album.", "pictures": "three"]), // known, with a field of another type
                it("s2", "turn", ["state": "quiet", "duration_ms": "long"]),                     // broken, but there's nothing to say of it
                it("a2", "text", ["text": "They are in the album.", "state": "done"]),
                it("e2", "turn", ["duration_ms": 3000]),
            ]] as [String: Any]))
        check("the chat", c.loaded && c.boxes.count == 14 && c.meta.project == "demo" && c.meta.questions?.isEmpty == true && c.todos.map(\.id) == ["t1"])
        check("the rows", c.visible.map(\.id) == ["u1", "k1", "a1", "k3", "e1", "u2", "n1", "a2", "e2"])
        check("in a row", c.boxes.first { $0.id == "k1" }.map { c.unknownRun($0).count } == 3)
        // While it's open: an event with nothing to go by, one of an unknown op, a broken state, a new kind, and an ordinary answer.
        let evs = try Self.read(EventsPush.self, ["chat": "demo", "events": [
            ["op": 5], ["seq": 2, "op": "wave"], ["seq": 3, "op": "state", "state": ["status": 1]],
            ["seq": 4, "op": "put", "item": it("k4", "map")], ["seq": 5, "op": "put", "item": it("k5", "map")],
            ["seq": 6, "op": "put", "item": it("u3", "user", ["text": "Thanks", "state": "sent"])],
            ["seq": 7, "op": "todos+", "todos_new": ["set": [["at": 1, "row": ["id": "t2", "text": "mended"]]], "n": 2]],
        ]] as [String: Any])
        c.apply(evs.events)
        check("events", c.seq == 7 && c.visible.suffix(3).map(\.id) == ["e2", "k4", "u3"] && c.state.status == "idle" && c.todos.map(\.id) == ["t1", "t2"])
        // All the kinds there are, whole: nothing is said of any.
        let known = try ["user", "text", "thinking", "tool", "ask", "notice", "turn", "compact", "fresh", "task"].map { try Self.read(AnyItem.self, it("x", $0)).item }
        check("known kinds", !known.contains(where: \.isUnknown))
    }
}
#endif
