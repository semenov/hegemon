#if !targetEnvironment(macCatalyst)
import SwiftUI
import UIKit

/// Dictation begun outside the app: the Action button, the Control Center, the lock screen, Siri (docs/dictation.md, From outside the app).
/// The microphone is on as the page opens; where it goes can be changed meanwhile; Send, and it's gone.
@MainActor enum QuickDictation {
    private weak static var page: UIViewController?
    private static var opening = false

    static func show() {
        let store = Computers.shared.current
        guard !opening, page?.viewIfLoaded?.window == nil else { return } // it's there: the page hears of it itself
        guard let mac = store.mac, !FirstLaunch.shared.going, !Microphone.listens else { return }
        opening = true
        Task {
            defer { opening = false }
            // From outside the app is only just coming: no microphone and no graphics chip before that.
            for _ in 0..<100 where UIApplication.shared.applicationState != .active { try? await Task.sleep(for: .milliseconds(50)) }
            guard UIApplication.shared.applicationState == .active else { return }
            hideKeyboard()
            var top = MacFiles.topController()
            if top is UIAlertController, let from = top?.presentingViewController { // it can't hold a page
                await withCheckedContinuation { c in from.dismiss(animated: false) { c.resume() } }
                top = MacFiles.topController()
            }
            guard let top else { return }
            let host = UIHostingController(rootView: QuickDictationPage(mac: mac) { page?.presentingViewController?.dismiss(animated: true) }.followingApp().environment(store))
            host.overrideUserInterfaceStyle = .dark
            host.view.backgroundColor = UIColor(Theme.ground)
            host.modalPresentationStyle = .overFullScreen // as TaskOver: what's below stays
            host.modalPresentationCapturesStatusBarAppearance = true
            page = host
            top.present(host, animated: true)
        }
    }
}

private struct QuickDictationPage: View {
    let mac: PairedMac
    let close: () -> Void
    @Environment(AppStore.self) private var store
    @State private var place: SharePlace?
    @State private var places: [SharePlace] = []
    @State private var state = Stage.writing
    @State private var problem: String?

    private enum Stage: Equatable { case writing, sending, sent, later }
    private static let draft = "quick"
    private var draftKey: String { Composer.draftKey(mac.id, Self.draft) }
    /// Whose agent gets it: the box asks for consent before.
    private var hears: Engine { Engine(by: place?.agent) ?? store.chats.first { $0.id == place?.chat }?.engine ?? store.firstEngine }

    var body: some View {
        VStack(spacing: 0) {
            top
            switch state {
            case .writing, .sending:
                list.disabled(state == .sending).opacity(state == .sending ? 0.5 : 1)
            case .sent: end("checkmark", tr("Sent", "Отправлено"), place?.name)
            case .later: end("clock", tr("Will be sent later", "Отправится позже"), tr("It will go by itself once the computer answers.", "Уйдёт само, когда компьютер ответит."))
            }
        }
        .safeAreaInset(edge: .bottom, spacing: 0) {
            if state == .writing || state == .sending {
                Composer(project: place?.project ?? "", agent: hears, busy: false, onSend: { text, _, _, _ in send(text) }, draftID: Self.draft, attaches: false, voice: DictateAsk.shared.times)
                    .disabled(state == .sending)
            }
        }
        .ignoresSafeArea(.keyboard) // the composer lifts itself
        .background(Theme.ground)
        .tint(Theme.accent)
        .environment(\.locale, Language.shared.locale)
        .preferredColorScheme(.dark)
        .onAppear {
            // What the app last knew: just started, it hasn't asked the computer yet.
            let known = store.listLoaded && store.projectsLoaded ? store.sharePlaces : ShareBook.read()?.computers.first { $0.id == mac.id }?.places ?? []
            let last = LastPlace.of(mac.id, among: known)
            place = last
            places = (last.map { [$0] } ?? []) + known.filter { $0 != last } // the order stays while one reads it
        }
        .onChange(of: store.listLoaded && store.projectsLoaded) { _, now in
            guard now else { return }
            let all = store.sharePlaces, was = Set(places.map(\.id))
            places += all.filter { !was.contains($0.id) }
            if place == nil {
                place = LastPlace.of(mac.id, among: all)
            }
        }
    }

    private var top: some View {
        HStack {
            Button {
                Haptics.tap()
                if state == .writing { Drafts.keep("", for: draftKey) }
                close()
            } label: {
                Text(state == .writing ? tr("Cancel", "Отмена") : tr("Close", "Закрыть")).font(.ui(16)).foregroundStyle(Theme.muted)
                    .frame(minHeight: 44).contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("quick.cancel")
            Spacer()
        }
        .overlay { Text(state == .sent || state == .later ? "" : tr("Where to", "Куда")).font(.ui(17, .semibold)).foregroundStyle(Theme.text) }
        .padding(.horizontal, 16).padding(.top, 6)
    }

    private var list: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: 0) {
                if let problem {
                    Text(problem).font(.ui(14)).foregroundStyle(Theme.red).padding(.vertical, 8).accessibilityIdentifier("quick.problem")
                }
                ForEach(places) { p in
                    PlaceRow(place: p, on: p.id == place?.id) { place = p }
                    Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 34)
                }
            }
            .padding(.horizontal, 16).padding(.bottom, 20)
        }
        .scrollDismissesKeyboard(.interactively)
    }

    private func end(_ icon: String, _ title: String, _ text: String?) -> some View {
        VStack(spacing: 12) {
            Image(systemName: icon).font(.ui(30, .semibold)).foregroundStyle(Theme.accent).frame(height: 40)
            Text(title).font(.ui(20, .semibold)).foregroundStyle(Theme.text).accessibilityIdentifier("quick.end")
            if let text { Text(text).font(.ui(15)).foregroundStyle(Theme.muted).multilineTextAlignment(.center) }
        }
        .padding(.horizontal, 32).frame(maxWidth: .infinity, maxHeight: .infinity).padding(.bottom, 60)
    }

    private func send(_ text: String) {
        guard let place else { // no list yet, and none kept
            Drafts.putBack(text, Enclosed(), in: draftKey)
            problem = tr("There's no list of projects yet. It comes once the computer answers.", "Списка проектов пока нет. Он появится, когда компьютер ответит.")
            return
        }
        Haptics.send()
        problem = nil
        LastPlace.keep(place.id, on: mac.id)
        withAnimation(.snappy) { state = .sending }
        Task {
            switch await ShareInbox.shared.send(SharedMessage(computer: mac.id, place: place, text: text)) {
            case .sent:
                Haptics.done()
                withAnimation(.snappy) { state = .sent }
                if let chat = place.chat, store.mac?.id == Computers.shared.current.mac?.id { Push.shared.opened = chat } // under this page: it's there once the page goes
                try? await Task.sleep(for: .seconds(0.9))
                close()
            case .later:
                withAnimation(.snappy) { state = .later }
                try? await Task.sleep(for: .seconds(2.5))
                close()
            case .refused(let why):
                Drafts.putBack(text, Enclosed(), in: draftKey)
                withAnimation(.snappy) { (state, problem) = (.writing, why) }
            }
        }
    }
}
#endif
