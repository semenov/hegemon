#if !targetEnvironment(macCatalyst)
import ActivityKit
import Foundation

/// How the work goes, on the lock screen and in the Dynamic Island. Apple gets a box, not the content: the widget opens it as it draws.
/// The name and the fields are the relay's too (relay/live.go).
struct WorkAttributes: ActivityAttributes {
    struct ContentState: Codable, Hashable {
        var box: String
    }
    var mac: String

    /// Or why it can't be read: that's shown on the card, and written where only a Mac with a cable can look (docs/lock-screen.md).
    func glance(_ s: ContentState) -> Result<Glance, Unopened.Why> {
        let r = PushBox.tried(s.box, mac: mac, as: Glance.self)
        if case .failure(let e) = r { Unopened.note("the lock screen", e.text, in: FileManager.default.temporaryDirectory) }
        return r
    }
}
#endif
