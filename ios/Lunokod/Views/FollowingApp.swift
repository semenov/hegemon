import SwiftUI

/// A page shown by UIKit isn't told when the app leaves the screen (`scenePhase` stands still there), and a dictation has to end then.
private struct FollowingApp: ViewModifier {
    @State private var phase = ScenePhase.active
    func body(content: Content) -> some View {
        content.environment(\.scenePhase, phase)
            .onReceive(NotificationCenter.default.publisher(for: UIApplication.didEnterBackgroundNotification)) { _ in phase = .background }
            .onReceive(NotificationCenter.default.publisher(for: UIApplication.didBecomeActiveNotification)) { _ in phase = .active }
    }
}

extension View {
    func followingApp() -> some View { modifier(FollowingApp()) }
}
