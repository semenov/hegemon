import SwiftUI

/// The first launch (Model/FirstLaunch.swift). On the Mac it begins with where the agents work; the iPhone and the iPad can't run
/// them, so there it's at once how to connect a computer. Then what agents that one has.
struct FirstLaunchView: View {
    @Environment(AppStore.self) private var store
    var link: PairLink?
    @State private var flow = FirstLaunch.shared

    var body: some View {
        Group {
            switch flow.page {
            case .agents: AgentsPage()
            case .folders: FoldersPage()
            #if targetEnvironment(macCatalyst)
            case .choose:
                if link != nil { PairView(link: link) } else { ChoosePage() }
            case .here: HerePage()
            case .email: EmailPage()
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

/// Goes on: bright once the page's own thing is done, quiet while it only puts it off.
private struct NextButton: ButtonStyle {
    let loud: Bool
    func makeBody(configuration: Configuration) -> some View {
        if loud { AmberButton().makeBody(configuration: configuration) } else { QuietButton().makeBody(configuration: configuration) }
    }
}

/// The agents on the computer just tied, with what to do where one is missing.
private struct AgentsPage: View {
    @Environment(AppStore.self) private var store

    @State private var connecting: Engine?

    var body: some View {
        let ready = store.anyAgentReady
        LaunchPage(width: 620) {
            #if targetEnvironment(macCatalyst)
            if FirstLaunch.shared.noGit {
                Text(LocalizedStringKey(tr("There's no git on this Mac, and the agents work with it. To install it run `xcode-select --install` in Terminal.",
                                           "На этом Маке нет git, а агенты работают с ним. Чтобы его поставить, выполните в Терминале `xcode-select --install`.")))
                    .font(.ui(15)).foregroundStyle(Theme.text).fixedSize(horizontal: false, vertical: true)
                    .padding(16).frame(maxWidth: .infinity, alignment: .leading)
                    .background(Theme.surface, in: .rect(cornerRadius: 18, style: .continuous))
            }
            #endif
            // Nothing works yet: by what one pays for, not by the agents' names (the user, Dec 25).
            if store.setsUpAgents && !ready { PickSubscription(chosen: $connecting) } else { AgentsList() }
            #if targetEnvironment(macCatalyst)
            VoiceProgress()
            #endif
            Button { Haptics.tap(); FirstLaunch.shared.afterAgents() } label: {
                Text(ready ? FirstLaunch.shared.offer.isEmpty ? tr("Done", "Готово") : tr("Next", "Дальше") : tr("Later", "Позже")).frame(maxWidth: .infinity)
            }
            .buttonStyle(NextButton(loud: ready))
            .accessibilityIdentifier("launch.done")
        }
        .task { await FirstLaunch.shared.look(store) }
        .connects($connecting, store)
    }
}

#if targetEnvironment(macCatalyst)
/// Two cards: this Mac, or another computer. Nothing is started before the choice. A server that's here already ties the app by itself.
private struct ChoosePage: View {
    @Environment(AppStore.self) private var store
    @State private var flow = FirstLaunch.shared
    @State private var asked = false // the local socket, once
    @State private var found: PairLink?

    var body: some View {
        GeometryReader { g in
            ScrollView {
                VStack(spacing: 34) {
                    if asked { choice(wide: g.size.width > 880) } else { ProgressView().tint(Theme.accent) }
                }
                .frame(maxWidth: 1060)
                .padding(36)
                .frame(maxWidth: .infinity, minHeight: g.size.height)
            }
            .scrollBounceBehavior(.basedOnSize)
        }
        .task {
            #if DEBUG
            // -demoLaunch here|voice|other: the button pressed (clicks can't be made on the Mac, docs/mac-ipad.md)
            if let p = UserDefaults.standard.string(forKey: "demoLaunch"), store.mac == nil {
                asked = true
                flow.voice = p == "voice"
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

    @ViewBuilder private func choice(wide: Bool) -> some View {
        VStack(spacing: 12) {
            Beacon(mode: .unread, size: 16)
            Text(store.mac == nil ? tr("Where will the agents work?", "Где будут работать агенты?") : tr("Agents on this Mac", "Агенты на этом Маке"))
                .font(.ui(34, .bold)).foregroundStyle(Theme.text).multilineTextAlignment(.center)
            Text(tr("You can change it later in the settings.", "Это можно поменять потом в настройках."))
                .font(.ui(16.5)).foregroundStyle(Theme.muted)
        }
        let row = wide ? AnyLayout(HStackLayout(alignment: .top, spacing: 22)) : AnyLayout(VStackLayout(spacing: 22))
        row {
            here
            if store.mac == nil { other }
        }
        .fixedSize(horizontal: false, vertical: true)
        .frame(maxWidth: store.mac == nil ? nil : 520)
        if store.mac != nil {
            Button { flow.end() } label: { Text(tr("Cancel", "Отмена")).font(.ui(15.5, .medium)).foregroundStyle(Theme.muted).padding(8) }
                .buttonStyle(.plain)
        }
    }

    private var here: some View {
        card("laptopcomputer", tr("On this Mac", "На этом Маке"),
             found != nil ? tr("The server is here already. It's enough to connect to it.", "Сервер здесь уже есть. Осталось к нему подключиться.")
             : tr("The easiest. The app installs a server, 5 MB, and it works in the background. The agents see the projects on this Mac.",
                  "Проще всего. Приложение само поставит сервер, 5 МБ, и он будет работать в фоне. Агенты увидят проекты на этом Маке.")) {
            if found == nil {
                Rectangle().fill(Theme.line).frame(height: 1)
                VoiceBox(on: $flow.voice)
            }
            Spacer(minLength: 0)
            Button {
                if let l = found { connect(l) } else { withAnimation(.snappy) { flow.installHere() } }
            } label: {
                Text(found != nil ? tr("Connect", "Подключиться") : tr("Install", "Установить")).frame(maxWidth: .infinity)
            }
            .buttonStyle(AmberButton())
            .accessibilityIdentifier("launch.here")
        }
    }

    private var other: some View {
        card("server.rack", tr("On another computer or a server", "На другом компьютере или сервере"),
             tr("Nothing starts on this Mac: the app is only a screen. Another Mac or Linux will do.",
                "На этом Маке ничего не запустится: приложение будет только экраном. Подойдёт другой Мак или Linux.")) {
            Spacer(minLength: 0)
            Button { withAnimation(.snappy) { flow.page = .other } } label: {
                Text(tr("Show how to connect", "Показать, как подключить")).frame(maxWidth: .infinity)
            }
            .buttonStyle(QuietButton())
            .accessibilityIdentifier("launch.other")
        }
    }

    private func connect(_ l: PairLink) { Task { ThisMac.forgotten = false; try? await Computers.shared.current.pair(l); flow.end() } }

    private func card(_ icon: String, _ title: String, _ text: String, @ViewBuilder _ rest: () -> some View) -> some View {
        VStack(alignment: .leading, spacing: 18) {
            Image(systemName: icon).font(.ui(27)).foregroundStyle(Theme.violet).frame(height: 40)
            Text(title).font(.ui(21, .semibold)).foregroundStyle(Theme.text)
            Text(text).font(.ui(15.5)).foregroundStyle(Theme.muted).lineSpacing(3)
            rest()
        }
        .fixedSize(horizontal: false, vertical: false)
        .padding(26)
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        .background(Theme.surface, in: .rect(cornerRadius: 24, style: .continuous))
    }
}

/// The voice input's box, off at first, with what it takes.
private struct VoiceBox: View {
    @Binding var on: Bool

    var body: some View {
        let cannot = VoiceHere.cannot
        Button { on.toggle() } label: {
            HStack(alignment: .top, spacing: 12) {
                RoundedRectangle(cornerRadius: 6, style: .continuous)
                    .fill(on ? Theme.accent : .clear)
                    .overlay { RoundedRectangle(cornerRadius: 6, style: .continuous).strokeBorder(on ? .clear : Theme.muted, lineWidth: 1.5) }
                    .overlay { if on { Image(systemName: "checkmark").font(.ui(12, .bold)).foregroundStyle(Theme.ground) } }
                    .frame(width: 22, height: 22).padding(.top, 1)
                VStack(alignment: .leading, spacing: 4) {
                    Text(tr("Voice input", "Голосовой ввод")).font(.ui(16, .semibold)).foregroundStyle(Theme.text)
                    Text(cannot ?? VoiceHere.takes).font(.ui(14)).foregroundStyle(Theme.muted).lineSpacing(2)
                }
                .multilineTextAlignment(.leading)
                .fixedSize(horizontal: false, vertical: true)
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .disabled(cannot != nil).opacity(cannot == nil ? 1 : 0.6)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("launch.voice")
    }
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
            } else if flow.voice {
                Text(tr("Voice input comes after that, in the background.", "Голосовой ввод поставлю после этого, в фоне.")).font(.ui(14.5)).foregroundStyle(Theme.muted)
            }
        }
    }
}

private struct EmailPage: View {
    @State private var signedIn = false

    var body: some View {
        LaunchPage(width: 520) {
            Beacon(mode: .unread, size: 16)
            Text(tr("The computer's email", "Почта компьютера")).font(.ui(28, .bold)).foregroundStyle(Theme.text)
            AccountForm(first: true) { signedIn = $0 }
            Button { withAnimation(.snappy) { FirstLaunch.shared.page = .agents } } label: {
                Text(signedIn ? tr("Next", "Дальше") : tr("Later", "Позже")).frame(maxWidth: .infinity)
            }
            .buttonStyle(NextButton(loud: signedIn))
            .accessibilityIdentifier("launch.next")
            VoiceProgress()
        }
    }
}

/// How the voice input is getting on, while there's something to say about it.
struct VoiceProgress: View {
    @State private var voice = VoiceHere.shared

    var body: some View {
        switch voice.state {
        case .installing, .failed:
            VoiceRow().background(Theme.surface, in: .rect(cornerRadius: 18, style: .continuous))
        default: EmptyView()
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

/// This Mac in the settings, whichever computer is on the screen: the server here and the voice input, to install or to remove.
struct ThisMacRows: View {
    let close: () -> Void
    @State private var here: InstallHere.Here?
    @State private var confirm = false
    @State private var removing = false
    @State private var failed: InstallHere.Failed?

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(alignment: .firstTextBaseline, spacing: 12) {
                Text(tr("Hegemon's server", "Сервер Hegemon")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                Spacer(minLength: 8)
                if removing || here == nil { ProgressView().controlSize(.small).tint(Theme.muted) }
                else if here == InstallHere.Here.none {
                    Button { close(); FirstLaunch.shared.addHere() } label: { Text(tr("Install", "Установить")).font(.ui(14.5, .medium)).foregroundStyle(Theme.accent) }
                        .buttonStyle(.plain)
                } else if case .released = here {
                    Button { confirm = true } label: { Text(tr("Remove", "Убрать")).font(.ui(14.5, .medium)).foregroundStyle(Theme.red) }.buttonStyle(.plain)
                }
            }
            Text(note).font(.ui(13)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
            if let failed {
                Text(failed.text).font(.ui(13)).foregroundStyle(Theme.red)
                Text(failed.detail).font(.code(12)).foregroundStyle(Theme.faint).lineLimit(5).textSelection(.enabled)
            }
        }
        .padding(.horizontal, 16).padding(.vertical, 12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .task { here = await InstallHere.here() }
        .confirmationDialog(tr("Remove the server from this Mac?", "Убрать сервер с этого Мака?"), isPresented: $confirm, titleVisibility: .visible) {
            Button(tr("Remove", "Убрать"), role: .destructive, action: remove)
        } message: {
            Text(tr("The agents here stop, and this Mac disconnects from all your devices. The projects and the chats stay on the disk: install it again and they're back. Voice input is removed too.",
                    "Агенты здесь остановятся, и этот Мак отключится от всех ваших устройств. Проекты и чаты останутся на диске: поставите снова, и они вернутся. Голосовой ввод тоже уберётся."))
        }
        if let here, here != InstallHere.Here.none {
            Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 16)
            VoiceRow()
        }
    }

    private var note: String {
        switch here {
        case nil: " "
        case InstallHere.Here.none?: tr("Not here: the agents work on another computer.", "Здесь его нет: агенты работают на другом компьютере.")
        case .built?: tr("Built from the sources, so it's updated and removed by hand.", "Собран из исходников, поэтому обновляется и убирается вручную.")
        case .released(let v)?: tr("Version \(v), works in the background. It updates by itself.", "Версия \(v), работает в фоне. Обновляется сам.")
        }
    }

    private func remove() {
        removing = true
        failed = nil
        Task {
            defer { removing = false }
            VoiceHere.shared.stop()
            await VoiceHere.shared.look()
            await VoiceHere.shared.remove()
            do {
                try await InstallHere.remove()
                here = InstallHere.Here.none
                guard let id = ThisMac.id else { return }
                close()
                try? await Task.sleep(for: .seconds(0.45)) // the panel goes first, as with Forget
                Computers.shared.forget(id)
            } catch { failed = error as? InstallHere.Failed ?? .init(code: "remove", detail: error.localizedDescription) }
        }
    }
}
#endif
