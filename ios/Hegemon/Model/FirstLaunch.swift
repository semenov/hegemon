import Observation
import SwiftUI

/// The way from an app with no computer to the first chat (hgm-h4yjjq; the user picked the first of tools/first-launch-drafts): where the
/// agents work, the server there, its email, the agents. Outside the views, since the screens are made anew once a computer is tied.
@MainActor @Observable
final class FirstLaunch {
    static let shared = FirstLaunch()
    /// What a person runs on the computer with the agents.
    static let command = "curl -fsSL https://hegemon.semenov.ai/install | sh"

    enum Page { case choose, other, here, email, agents, folders }
    var page = Page.choose
    /// Stays on the screen though there's a computer: there's something left to do.
    var going = false

    /// A computer was tied by a code: which agents it has.
    func tied() { page = .agents; going = true }
    func end() { withAnimation(.snappy) { going = false }; page = .choose; offer = [] }

    /// Folders the agents on this computer worked in, to be made projects (docs/places.md). Empty: the step isn't shown.
    private(set) var offer: [Place] = []

    /// Asked while the agents are on the screen. Not of a computer with chats: that's a second device of somebody who has settled in.
    func look(_ store: AppStore) async {
        while !Task.isCancelled {
            do {
                let found = try await store.places()
                if store.listLoaded { offer = store.chats.isEmpty ? found : []; return }
            } catch AppStore.StoreError.oldComputer { return } catch {}
            try? await Task.sleep(for: .seconds(1))
        }
    }

    func afterAgents() { if offer.isEmpty { end() } else { withAnimation(.snappy) { page = .folders } } }

    #if targetEnvironment(macCatalyst)
    var voice = false          // the box is ticked
    private(set) var step = "" // InstallHere's, or "link"
    private(set) var failed: InstallHere.Failed?
    private(set) var noGit = false
    @ObservationIgnored private var working = false

    /// From the settings: the server goes onto this Mac too, beside the computers there are.
    func addHere() { page = .choose; voice = false; going = true }

    /// Installs the server on this Mac, ties the app to it, then goes on to the email.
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
                if voice { VoiceHere.shared.install() }
                withAnimation(.snappy) { page = d.signedIn == true ? .agents : .email }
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
