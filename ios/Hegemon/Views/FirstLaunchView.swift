import SwiftUI

/// The first launch (Model/FirstLaunch.swift). On the Mac it begins with where the agents work; the iPhone and the iPad can't run
/// them, so there it's at once how to connect a computer. Then an agent, if none is ready there.
struct FirstLaunchView: View {
    @Environment(AppStore.self) private var store
    var link: PairLink?
    @State private var flow = FirstLaunch.shared

    var body: some View {
        Group {
            switch flow.page {
            case .agents: AgentsPage()
            #if targetEnvironment(macCatalyst)
            case .choose:
                if link != nil { PairView(link: link) } else { ChoosePage() }
            case .here: HerePage()
            case .other: PairView(link: link, back: { withAnimation(.snappy) { flow.page = .choose } })
            #else
            default: PairView(link: link)
            #endif
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Theme.ground)
    }
}

/// A page's column, in the middle while there's room.
struct LaunchPage<Content: View>: View {
    var width: CGFloat = 560
    @ViewBuilder var content: Content

    var body: some View {
        GeometryReader { g in
            ScrollView {
                VStack(alignment: .leading, spacing: 22) { content }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(24).padding(.vertical, 24)
                    .readable(width)
                    .frame(minHeight: g.size.height)
            }
            .scrollBounceBehavior(.basedOnSize)
            .scrollDismissesKeyboard(.interactively)
            .mask { Rectangle().ignoresSafeArea(edges: .bottom) } // not under the clock
        }
        .background(Theme.ground)
    }
}

struct LaunchBack: View {
    let action: () -> Void
    var body: some View {
        Button(action: action) {
            HStack(spacing: 6) { Image(systemName: "chevron.left"); Text(tr("Back", "Назад")) }
                .font(.ui(15, .medium)).foregroundStyle(Theme.muted)
                .frame(minHeight: 36).contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("launch.back")
    }
}

/// The computer is tied: is there an agent to work? If so the app begins at once, and this is seen only for a moment. If not, one is set up
/// here, and the app begins by itself after that.
private struct AgentsPage: View {
    @Environment(AppStore.self) private var store
    @State private var connecting: Engine?
    @State private var looked = false

    private var noGit: Bool {
        #if targetEnvironment(macCatalyst)
        FirstLaunch.shared.noGit
        #else
        false
        #endif
    }
    private var begins: Bool { store.anyAgentReady && !noGit && connecting == nil }

    var body: some View {
        let ready = store.anyAgentReady
        LaunchPage(width: 620) {
            if !looked && !ready || begins {
                VStack(spacing: 18) {
                    Beacon(mode: .working, size: 16)
                    Text(tr("Looking what agents are there", "Смотрю, какие там есть агенты")).font(.ui(17)).foregroundStyle(Theme.muted)
                }
                .frame(maxWidth: .infinity)
            } else {
                if noGit {
                    Text(LocalizedStringKey(tr("There's no git on this Mac, and the agents work with it. To install it run `xcode-select --install` in Terminal.",
                                               "На этом Маке нет git, а агенты работают с ним. Чтобы его поставить, выполните в Терминале `xcode-select --install`.")))
                        .font(.ui(15)).foregroundStyle(Theme.text).fixedSize(horizontal: false, vertical: true)
                        .padding(16).frame(maxWidth: .infinity, alignment: .leading)
                        .background(Theme.surface, in: .rect(cornerRadius: 18, style: .continuous))
                }
                // By what one pays for, not by the agents' names (the user, Dec 25). A server from before can't set them up: only how.
                if !ready { if store.setsUpAgents { PickSubscription(chosen: $connecting) } else { AgentsList() } }
                Group {
                    if ready { done(tr("Start", "Начать")).buttonStyle(AmberButton()) } else { done(tr("Later", "Позже")).buttonStyle(QuietButton()) }
                }
                .accessibilityIdentifier("launch.done")
            }
        }
        .task {
            for _ in 0..<40 where !store.agentsKnown { try? await Task.sleep(for: .seconds(0.25)) } // the list says it; what it doesn't know, the page asks
            withAnimation(.snappy) { looked = true }
        }
        .onChange(of: begins, initial: true) { if begins { FirstLaunch.shared.end() } }
        .connects($connecting, store)
    }

    private func done(_ s: String) -> some View {
        Button { Haptics.tap(); FirstLaunch.shared.end() } label: { Text(s).frame(maxWidth: .infinity) }
    }
}

#if targetEnvironment(macCatalyst)
/// One button puts the server on this Mac; under it, a way to another computer. Nothing is started before the press. A server that's here already ties the app by itself.
private struct ChoosePage: View {
    @Environment(AppStore.self) private var store
    @State private var flow = FirstLaunch.shared
    @State private var asked = false // the local socket, once
    @State private var found: PairLink?

    var body: some View {
        GeometryReader { g in
            ScrollView {
                VStack(spacing: 16) {
                    if asked { choice } else { ProgressView().tint(Theme.accent) }
                }
                .frame(maxWidth: 460)
                .padding(36)
                .frame(maxWidth: .infinity, minHeight: g.size.height)
            }
            .scrollBounceBehavior(.basedOnSize)
        }
        .task {
            #if DEBUG
            // -demoLaunch here|other: the button pressed (clicks can't be made on the Mac, docs/mac-ipad.md)
            if let p = UserDefaults.standard.string(forKey: "demoLaunch"), store.mac == nil {
                asked = true
                try? await Task.sleep(for: .seconds(5))
                if p == "other" { flow.page = .other } else { flow.installHere() }
                return
            }
            #endif
            // Until there's one: it may be installed from a terminal while the app is open.
            while !Task.isCancelled {
                if let l = await ThisMac.link() {
                    found = l
                    if store.mac == nil, !ThisMac.forgotten, (try? await store.pair(l)) != nil { return }
                }
                asked = true
                try? await Task.sleep(for: .seconds(4))
            }
        }
    }

    @ViewBuilder private var choice: some View {
        Beacon(mode: .unread, size: 16)
        Text(store.mac == nil ? "Hegemon" : tr("Agents on this Mac", "Агенты на этом Маке"))
            .font(.ui(34, .bold)).foregroundStyle(Theme.text).multilineTextAlignment(.center)
        Text(found != nil ? tr("The server is on this Mac already. It's enough to connect to it.", "Сервер на этом Маке уже есть. Осталось к нему подключиться.")
             : tr("You say what to do, and agents do it on this Mac. For that the app installs a server, 5 MB, which works in the background. The projects are in the folder ~/Dev.",
                  "Вы говорите, что сделать, а агенты делают это на этом Маке. Для этого приложение поставит сервер, 5 МБ, он работает в фоне. Проекты лежат в папке ~/Dev."))
            .font(.ui(16.5)).foregroundStyle(Theme.muted).lineSpacing(3).multilineTextAlignment(.center)
            .fixedSize(horizontal: false, vertical: true)
        Button {
            if let l = found { connect(l) } else { withAnimation(.snappy) { flow.installHere() } }
        } label: {
            Text(found != nil ? tr("Connect", "Подключиться") : tr("Install on this Mac", "Установить на этот Мак")).frame(maxWidth: .infinity)
        }
        .buttonStyle(AmberButton())
        .padding(.top, 14)
        .accessibilityIdentifier("launch.here")
        if store.mac == nil {
            quiet(tr("The agents are on another computer", "Агенты на другом компьютере")) { flow.page = .other }
                .accessibilityIdentifier("launch.other")
        } else {
            quiet(tr("Cancel", "Отмена")) { flow.end() }
        }
    }

    private func quiet(_ s: String, _ act: @escaping () -> Void) -> some View {
        Button { withAnimation(.snappy, act) } label: { Text(s).font(.ui(15.5, .medium)).foregroundStyle(Theme.muted).padding(8).contentShape(Rectangle()) }
            .buttonStyle(.plain)
    }

    private func connect(_ l: PairLink) { Task { ThisMac.forgotten = false; try? await Computers.shared.current.pair(l); flow.end() } }
}

/// The installation as it goes.
private struct HerePage: View {
    @State private var flow = FirstLaunch.shared

    private var steps: [(ids: [String], name: String)] {
        [(["download"], tr("Downloading the server, 5 MB", "Скачиваю сервер, 5 МБ")),
         (["check"], tr("Checking the file", "Проверяю файл")),
         (["place", "service"], tr("Setting it to work in the background", "Настраиваю работу в фоне")),
         (["running"], tr("Starting", "Запускаю")),
         (["link"], tr("Connecting", "Подключаюсь"))]
    }

    var body: some View {
        let now = steps.firstIndex { $0.ids.contains(flow.step) } ?? 0
        LaunchPage(width: 520) {
            Beacon(mode: flow.failed == nil ? .working : .idle, size: 16)
            Text(tr("Installing Hegemon on this Mac", "Ставлю Hegemon на этот Мак")).font(.ui(28, .bold)).foregroundStyle(Theme.text)
            VStack(alignment: .leading, spacing: 14) {
                ForEach(Array(steps.enumerated()), id: \.offset) { i, s in
                    HStack(spacing: 12) {
                        Group {
                            if i < now { Image(systemName: "checkmark").font(.ui(13, .bold)).foregroundStyle(Theme.accent) }
                            else if i == now, flow.failed != nil { Image(systemName: "xmark").font(.ui(13, .bold)).foregroundStyle(Theme.red) }
                            else if i == now { ProgressView().controlSize(.small).tint(Theme.accent) }
                            else { Circle().fill(Theme.faint).frame(width: 6, height: 6) }
                        }
                        .frame(width: 22)
                        Text(s.name).font(.ui(16.5, i == now ? .semibold : .regular)).foregroundStyle(i == now ? Theme.text : i < now ? Theme.muted : Theme.faint)
                    }
                    .frame(minHeight: 24)
                }
            }
            if let f = flow.failed {
                VStack(alignment: .leading, spacing: 8) {
                    Text(f.text).font(.ui(16, .medium)).foregroundStyle(Theme.text)
                    if !f.detail.isEmpty { Text(f.detail).font(.code(12.5)).foregroundStyle(Theme.muted).textSelection(.enabled).lineLimit(8) }
                }
                .fixedSize(horizontal: false, vertical: true)
                .padding(16).frame(maxWidth: .infinity, alignment: .leading)
                .background(Theme.surface, in: .rect(cornerRadius: 18, style: .continuous))
                HStack(spacing: 12) {
                    Button { withAnimation(.snappy) { flow.page = .choose } } label: { Text(tr("Back", "Назад")).frame(maxWidth: .infinity) }.buttonStyle(QuietButton())
                    Button { flow.installHere() } label: { Text(tr("Try again", "Попробовать снова")).frame(maxWidth: .infinity) }.buttonStyle(AmberButton())
                }
            }
        }
    }
}

/// The voice input on this Mac: what's with it and the button for that.
struct VoiceRow: View {
    @State private var voice = VoiceHere.shared
    @State private var confirm = false

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(alignment: .firstTextBaseline, spacing: 12) {
                Text(tr("Voice input", "Голосовой ввод")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                Spacer(minLength: 8)
                action
            }
            if case .installing(_, let done, let total) = voice.state, total > 0 {
                GeometryReader { g in
                    Capsule().fill(Theme.line).overlay(alignment: .leading) {
                        Capsule().fill(Theme.accent).frame(width: g.size.width * min(1, CGFloat(done) / CGFloat(total)))
                    }
                }
                .frame(height: 4)
            }
            Text(note).font(.ui(13)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
            if case .failed(_, let detail) = voice.state, !detail.isEmpty {
                Text(detail).font(.code(12)).foregroundStyle(Theme.faint).lineLimit(5).textSelection(.enabled)
            }
        }
        .padding(.horizontal, 16).padding(.vertical, 12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .task { await voice.look() }
        .confirmationDialog(tr("Remove voice input?", "Убрать голосовой ввод?"), isPresented: $confirm, titleVisibility: .visible) {
            Button(tr("Remove", "Убрать"), role: .destructive) { Task { await voice.remove() } }
        } message: {
            Text(voice.state == .ready(shared: true) ? tr("Other apps on this Mac use the recognition too: it stays for them.", "Распознаванием пользуются и другие приложения на этом Маке: для них оно останется.")
                 : tr("The recognition is deleted from this Mac, 1.2 GB. The microphone goes from the app.", "Распознавание удалится с этого Мака, 1,2 ГБ. Микрофон из приложения пропадёт."))
        }
    }

    @ViewBuilder private var action: some View {
        switch voice.state {
        case .absent where VoiceHere.cannot == nil: button(tr("Install", "Установить"), Theme.accent) { voice.install() }
        case .failed: button(tr("Try again", "Ещё раз"), Theme.accent) { voice.install() }
        case .installing: button(tr("Stop", "Остановить"), Theme.muted) { voice.stop() }
        case .ready: button(tr("Remove", "Убрать"), Theme.red) { confirm = true }
        case .own: Text(tr("Installed", "Установлен")).font(.ui(14)).foregroundStyle(Theme.muted)
        case .unknown, .removing: ProgressView().controlSize(.small).tint(Theme.muted)
        case .absent: EmptyView()
        }
    }

    private func button(_ s: String, _ c: Color, _ act: @escaping () -> Void) -> some View {
        Button(action: act) { Text(s).font(.ui(14.5, .medium)).foregroundStyle(c).contentShape(Rectangle()) }.buttonStyle(.plain)
    }

    private var note: String {
        func mb(_ n: Int64) -> String { "\(n / 1_000_000)" }
        switch voice.state {
        case .absent, .unknown: return VoiceHere.cannot ?? VoiceHere.takes
        case .own: return tr("Set up apart from the app, so it's removed apart too.", "Поставлен отдельно от приложения, поэтому и убирается отдельно.")
        case .ready: return tr("The microphone is in the message box.", "Микрофон есть в поле сообщения.")
        case .removing: return tr("Removing…", "Убираю…")
        case .failed(let why, _): return why
        case .installing(let step, let done, let total):
            switch step {
            case "download": return total > 0 ? tr("Downloading, \(mb(done)) of \(mb(total)) MB", "Скачиваю, \(mb(done)) из \(mb(total)) МБ") : tr("Downloading", "Скачиваю")
            case "unpack": return tr("Unpacking", "Распаковываю")
            case "try": return tr("Trying it out", "Проверяю, как работает")
            case "service": return tr("Starting", "Запускаю")
            default: return tr("Preparing", "Готовлю")
            }
        }
    }
}
#endif
