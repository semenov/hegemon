import UIKit

// What the agent does by itself doesn't move the chat you read (hgm-wchedc; the user, Dec 27: "I read the messages, some quiet message comes,
// the chat scrolls and thinking appears... nothing at all should scroll then"). A turn that isn't yours (`ChatState.own`, backend/own_turn.go) changes
// neither the chat's end nor the field; and what does come into the chat while you wait for nothing goes below what's on the screen. That's
// also a task's card, a notice, a background command's line that comes or goes, a question's card.

/// The chat's place is kept: what comes goes under the screen's end. What goes leaves no empty room: at the end the last rows stay over the field. Until it's seen what came of it (`ChatView.settle`).
struct ChatHold: Equatable {
    let n: Int
    /// The last row when it began: rows after it push none out at the top (`ChatView.firstShown`).
    let last: String?
    /// How much was below the screen's end then.
    let below: CGFloat
}

/// Empty room in the column, so that the rows stay where they are; until you send something or open the chat anew. Never under the last row:
/// the column's height was once kept from below too, and when a task's card far above got lower, the chat went up and that much stood empty over the
/// field (hgm-s4m3n2).
struct ChatPad: Equatable {
    /// Over a chat that doesn't fill the screen: it stands at the bottom, and would rise with each new row.
    var lead: CGFloat = 0
}

extension ChatModel {
    /// Something you wait for: an answer under way or on its way, or its last words still coming out.
    var awaited: Bool {
        state.works || justSwitched || boxes.suffix(60).contains { $0.item.kind == "user" && $0.item.from == nil && ["sending", "queued"].contains($0.item.state) }
    }

    /// Before and after a change that came from the computer.
    func holding(_ moves: Bool, _ change: () -> Void) {
        guard task == nil, loaded, moves, place.view > 0, !Away.justBack else { return change() }
        let was = awaited || led && revealing, last = was ? nil : visible.last?.id, asked = openQuestions, words = boxes.last?.id
        change()
        if justSwitched, let b = boxes.last, b.id != words, b.item.kind == "notice" { switchesTold += 1 }
        led = was || awaited || boxes.last.map { $0.id != words && $0.item.kind == "user" && $0.item.from == nil } ?? false
        guard !led else { return }
        // As the chat is laid out now, before the change.
        let gap = max(0, place.view - place.height)
        // One that went by itself stands there with its buttons grey, as high as it was, till the chat is opened anew.
        for q in asked where !(meta.questions ?? []).contains(where: { $0.id == q.id }) { gone[q.id] = q }
        if gap > 0 {
            #if DEBUG
            Log.probe("room: \(Int(pad.lead)) + \(Int(gap)) over the chat; height \(Int(place.height)), view \(Int(place.view))")
            #endif
            pad.lead += gap
        }
        if hold == nil { holds += 1; hold = ChatHold(n: holds, last: last, below: max(0, place.below)) }
    }
}

extension ChatState {
    /// It's at work for you: only then the chat's end and the field say so.
    var works: Bool { busy && own != true }
}

extension ChatEvent {
    /// Whether it can change what's laid out. The tasks too: their cards get lower and higher (`ScrollGeo.grew`).
    @MainActor func moves(_ chat: ChatModel) -> Bool {
        switch op {
        case "put", "append", "del", "todos", "todos+": true
        case "meta": meta?.questions != chat.meta.questions
        case "state": (state?.background ?? []).map(\.id) != (chat.state.background ?? []).map(\.id)
        default: false
        }
    }
}

/// When the app came back after a while away: nobody was reading, and the chat goes to its end as when it's opened.
@MainActor enum Away {
    private static var left: Date?
    private static var back = Date.distantPast
    static func watch() {
        let c = NotificationCenter.default
        c.addObserver(forName: UIApplication.didEnterBackgroundNotification, object: nil, queue: .main) { _ in MainActor.assumeIsolated { left = .now } }
        c.addObserver(forName: UIApplication.willEnterForegroundNotification, object: nil, queue: .main) { _ in
            MainActor.assumeIsolated {
                if let l = left, Date.now.timeIntervalSince(l) > 60 { back = .now }
                left = nil
            }
        }
    }
    static var justBack: Bool { left.map { Date.now.timeIntervalSince($0) > 60 } ?? false || Date.now.timeIntervalSince(back) < 5 }
}
