import Foundation

// What the computer sends is read row by row (hgm-de9zhq; docs/protocol-review.md, 9 and 10). One row the app can't read, since a newer server left
// out or changed a field, once stopped the whole list or chat, with nothing on the screen. Now in a list it's left out alone and counted in the log;
// in a chat it becomes an item with `isUnknown`, which has a line of its own (UnknownRow), as one of a kind from after this app has.

/// A row, or why it couldn't be read. Never fails itself, so the others in its list are read on.
private struct Maybe<Row: Decodable>: Decodable {
    let row: Row?
    init(from d: Decoder) {
        do { row = try Row(from: d) } catch { row = nil; Unreadable.note(Row.self, error) }
    }
}

enum Unreadable {
    /// The field and what's wrong with it, never what's in it.
    static func note<T>(_ what: T.Type, _ error: Error) {
        let (path, why): ([CodingKey], String) = switch error {
        case DecodingError.keyNotFound(let k, let c): (c.codingPath + [k], "missing")
        case DecodingError.valueNotFound(_, let c): (c.codingPath, "null")
        case DecodingError.typeMismatch(let t, let c): (c.codingPath, "not \(t)")
        case DecodingError.dataCorrupted(let c): (c.codingPath, "corrupted")
        default: ([], "unreadable")
        }
        // A field's name is ours; a key of a dictionary may be a project's name.
        let clean = path.map { $0.intValue.map(String.init) ?? (Mirror(reflecting: $0).displayStyle == .enum ? $0.stringValue : LogWords.hidden) }
        Log.add("can't read \(ours: "\(what)"): \(ours: clean.joined(separator: ".")) \(ours: why)")
    }

    fileprivate static func left(_ n: Int, of all: Int, _ path: [CodingKey]) {
        if n > 0 { Log.add("\(path.last { $0.intValue == nil }?.stringValue ?? "a list"): left out \(n) of \(all) rows") }
    }
}

/// A list without those of its rows that can't be read.
@propertyWrapper
struct RowByRow<Row: Decodable>: Decodable {
    var wrappedValue: [Row]
    init(wrappedValue: [Row]) { self.wrappedValue = wrappedValue }
    init(from d: Decoder) throws {
        let all = try [Maybe<Row>](from: d)
        wrappedValue = all.compactMap(\.row)
        Unreadable.left(all.count - wrappedValue.count, of: all.count, d.codingPath)
    }
}

/// The same for a list that may be absent.
@propertyWrapper
struct RowByRowIfAny<Row: Decodable>: Decodable {
    var wrappedValue: [Row]?
    init(wrappedValue: [Row]?) { self.wrappedValue = wrappedValue }
    init(from d: Decoder) throws { wrappedValue = try RowByRow<Row>(from: d).wrappedValue }
}

extension RowByRow: Equatable where Row: Equatable {}
extension RowByRow: Sendable where Row: Sendable {}
extension RowByRowIfAny: Equatable where Row: Equatable {}
extension RowByRowIfAny: Sendable where Row: Sendable {}

extension KeyedDecodingContainer {
    /// The compiler's own code for a type with `@RowByRowIfAny` takes this one, or an absent list would be an error.
    func decode<Row>(_: RowByRowIfAny<Row>.Type, forKey k: Key) throws -> RowByRowIfAny<Row> {
        try decodeIfPresent(RowByRowIfAny<Row>.self, forKey: k) ?? RowByRowIfAny(wrappedValue: nil)
    }

    /// A part without which the rest still says something: nil if it can't be read.
    func ifReadable<T: Decodable>(_ k: Key) -> T? {
        do { return try decodeIfPresent(T.self, forKey: k) } catch { Unreadable.note(T.self, error); return nil }
    }

    /// A list, row by row; nil if it isn't there, or isn't a list.
    func rows<Row: Decodable>(_ k: Key) -> [Row]? { (ifReadable(k) as RowByRow<Row>?)?.wrappedValue }
}

extension JSONDecoder {
    func rows<Row: Decodable>(_: Row.Type, from data: Data) throws -> [Row] { try decode(RowByRow<Row>.self, from: data).wrappedValue }
}

/// A list that changes are sent for (`RowsChange`). They count its rows and name places among them, so one that can't be read keeps its place here;
/// without that no change would fit, and the whole list would be asked for at each.
struct SentRows<Row: Decodable & Identifiable & Sendable>: Decodable, Sendable where Row.ID == String {
    struct Sent: Decodable, Sendable {
        let id: String
        let row: Row?
        private enum Keys: String, CodingKey { case id, chat }
        init(from d: Decoder) throws {
            row = Maybe<Row>(from: d).row
            if let row { id = row.id; return }
            let c = try? d.container(keyedBy: Keys.self), own = try? c?.decode(String.self, forKey: .id)
            // As the server tells them apart (`listNow`, backend/changes.go): a task's row by its chat too.
            id = own.map { Row.self == TaskRow.self ? ((try? c?.decode(String.self, forKey: .chat)) ?? "") + "/" + $0 : $0 } ?? UUID().uuidString
        }
    }
    var all: [Sent] = []
    var rows: [Row] { all.compactMap(\.row) }

    init() {}
    init(from d: Decoder) throws {
        all = try [Sent](from: d)
        Unreadable.left(all.count { $0.row == nil }, of: all.count, d.codingPath)
    }
}

extension SentRows.Sent: Equatable where Row: Equatable {}
extension SentRows: Equatable where Row: Equatable {}

// MARK: - A chat's items

extension Item {
    /// Of a kind from after this app, or one it couldn't read: it's said that it isn't supported, with its `text` if there's one.
    /// All the kinds there are stand here (`TestAppKnowsKinds`), also those that at times have nothing to draw: a turn that said nothing
    /// (`state` "quiet"), thinking without words (`ThinkingRow.shows`). A new one comes here with its case in `ItemRow`.
    var isUnknown: Bool {
        switch kind {
        case "user", "text", "thinking", "tool", "ask", "notice", "turn", "compact", "fresh", "task": false
        default: true
        }
    }

    /// An item that couldn't be read whole: what of it can be.
    fileprivate init(unreadable d: Decoder) {
        let c = try? d.container(keyedBy: CodingKeys.self)
        func get<T: Decodable>(_ k: CodingKeys) -> T? { try? c?.decode(T.self, forKey: k) }
        let quiet = get(.kind) == "turn" && get(.state) == "quiet"
        self.init(id: get(.id) ?? Item.noID + UUID().uuidString, kind: quiet ? "turn" : "unreadable", text: get(.text), state: quiet ? "quiet" : nil, ts: get(.ts))
        parent = get(.parent)
    }

    private static let noID = "unreadable-"
    /// The computer knows it by its `id`.
    var hasID: Bool { !id.hasPrefix(Item.noID) }
}

/// An item as it came, whatever came.
struct AnyItem: Decodable {
    let item: Item
    init(from d: Decoder) {
        var it: Item
        do { it = try Item(from: d) } catch { it = Item(unreadable: d); Unreadable.note(Item.self, error) }
        if it.isUnknown, it.ts == .distantPast { it.ts = nil } // no day of its own over it
        item = it
    }
}

/// A chat's items: all of them, those that couldn't be read too.
@propertyWrapper
struct AllItems: Decodable {
    var wrappedValue: [Item]
    init(from d: Decoder) throws { wrappedValue = try [AnyItem](from: d).map(\.item) }
}
