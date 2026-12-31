import Foundation

/// The number of an answer that may have arrived although the connection was lost: sent again the same, it goes under the same number, and the
/// computer doesn't take it twice (backend/answer.go). Only until the app is closed; the chat's own messages have the Outbox.
@MainActor enum SameAgain {
    private static var tried: [String: (what: String, id: String)] = [:]

    static func id(_ place: String, _ text: String, _ with: Enclosed = Enclosed()) -> String {
        let what = ([text] + with.images.map(\.id.uuidString) + with.files.map(\.id.uuidString) + with.secrets.map(\.id.uuidString)).joined(separator: "\n")
        if let t = tried[place], t.what == what { return t.id }
        let id = UUID().uuidString
        tried[place] = (what, id)
        return id
    }

    /// It's there: the same words once more are another answer.
    static func arrived(_ place: String) { tried[place] = nil }
}
