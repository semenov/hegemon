import Observation
import SwiftUI

/// The way from an app with no computer to the first chat: the server, then an agent if none is ready there. Nothing else is asked; the
/// voice input and the email are in the settings (the user, Dec 25: docs/first-launch.md). Outside the views, since the screens are made anew once a computer is tied.
@MainActor @Observable
final class FirstLaunch {
    static let shared = FirstLaunch()
    /// What a person runs on the computer with the agents.
    static var command: String {
        #if DEBUG
        if let s = UserDefaults.standard.string(forKey: "installShown") { return s } // the film's (docs/film.md)
        #endif
        return "curl -fsSL https://hegemon.semenov.ai/install | sh"
    }

    enum Page { case choose, other, here, agents }
    var page = Page.choose
    /// Stays on the screen though there's a computer: there's something left to do.
    var going = false

    /// A computer was tied by a code: which agents it has.
    func tied() { page = .agents; going = true }
    func end() { withAnimation(.snappy) { going = false }; page = .choose }

    #if targetEnvironment(macCatalyst)
    private(set) var step = "" // InstallHere's, or "link"
    private(set) var failed: InstallHere.Failed?
    private(set) var noGit = false
    func gitCame() { noGit = false }
    @ObservationIgnored private var working = false

    /// From the settings: the server goes onto this Mac too, beside the computers there are.
    func addHere() { page = .choose; going = true }

    /// Installs the server on this Mac, ties the app to it, then goes on to the agents.
    func installHere() {
        guard !working else { return }
        working = true
        failed = nil
        step = "download"
        page = .here
        Task {
            defer { working = false }
            do {
                let d = try await InstallHere.run { s in Task { @MainActor in if self.working, self.step != "link" { self.step = s } } }
                noGit = d.notes?.contains { $0.code == "git" } == true
                step = "link"
                try await tie()
                withAnimation(.snappy) { page = .agents }
            } catch {
                failed = error as? InstallHere.Failed ?? .init(code: "other", detail: error.localizedDescription)
            }
        }
    }

    private func tie() async throws {
        for _ in 0..<10 {
            if let l = await ThisMac.link() {
                going = true // before there's a computer, or its list would show for a moment
                ThisMac.forgotten = false
                return try await Computers.shared.current.pair(l)
            }
            try? await Task.sleep(for: .seconds(1))
        }
        throw InstallHere.Failed(code: "start", detail: "no answer on the local socket")
    }
    #endif
}
