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

    func glance(_ s: ContentState) -> Glance? {
        PushKeys.get(mac).flatMap { PushBox.open(s.box, mac: mac, key: $0, as: Glance.self) }
    }
}
#endif
