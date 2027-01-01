import Foundation

/// The number of an answer that may have arrived although the connection was lost, or the app closed on the way: sent again the same, it goes under
/// the same number, and the computer doesn't take it twice (backend/answer.go). Kept with the drafts'; the chat's own messages have the Outbox.
@MainActor enum SameAgain {
    static func id(_ place: String, _ text: String, _ with: Enclosed = Enclosed()) -> String { Drafts.clientID(text, with, for: "again|" + place) }

    /// It's there: the same words once more are another answer.
    static func arrived(_ place: String) { Drafts.made("again|" + place) }
}
