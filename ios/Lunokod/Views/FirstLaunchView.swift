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
                #if targetEnvironment(macCatalyst)
                if noGit { GitCard() }
                #endif
                // By what one pays for, not by the agents' names (the user, Dec 25). A server from before can't set them up: only how.
                if !ready { if store.setsUpAgents { PickSubscription(chosen: $connecting) } else { AgentsList(connecting: $connecting) } }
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
/// No git on this Mac: Apple's own window installs it, the card goes by itself once it's there.
private struct GitCard: View {
    @State private var asked = false

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text(tr("This Mac has no git, and the agents keep their work in it: without it a project's tasks can't go side by side. It comes with Apple's free developer tools.",
                    "На этом Маке нет git, а агенты хранят в нём работу: без него задачи проекта не смогут идти одновременно. Он входит в бесплатные инструменты Apple."))
                .font(.ui(15)).foregroundStyle(Theme.text)
            if asked {
                Text(tr("Go on in the macOS window. It takes some minutes; begin the first project after that, one begun without git stays without it.",
                        "Продолжите в окне macOS. Это займёт несколько минут. Первый проект лучше начать после: начатый без git так без него и останется."))
                    .font(.ui(14)).foregroundStyle(Theme.muted)
            } else {
                Button {
                    asked = true
                    Task.detached {
                        _ = RunHere.run(["/usr/bin/xcode-select", "--install"]) { _ in }
                        try? await Task.sleep(for: .seconds(1))
                        // It begins behind our window, where nobody sees it.
                        _ = RunHere.run(["/usr/bin/open", "/System/Library/CoreServices/Install Command Line Developer Tools.app"]) { _ in }
                    }
                } label: {
                    Text(tr("Install git", "Установить git")).frame(maxWidth: .infinity)
                }
                .buttonStyle(QuietButton(ground: Theme.accent.opacity(0.14), ink: Theme.accent))
                .accessibilityIdentifier("launch.git")
            }
        }
        .fixedSize(horizontal: false, vertical: true)
        .padding(16).frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.surface, in: .rect(cornerRadius: 18, style: .continuous))
        .task {
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(3))
                if await Task.detached(operation: { RunHere.run(["/usr/bin/xcode-select", "-p"]) { _ in }.code == 0 }).value {
                    withAnimation(.snappy) { FirstLaunch.shared.gitCame() }
                    return
                }
            }
        }
    }
}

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
        Text(store.mac == nil ? "Lunokod" : tr("Agents on this Mac", "Агенты на этом Маке"))
            .font(.ui(34, .bold)).foregroundStyle(Theme.text).multilineTextAlignment(.center)
        Text(found != nil ? tr("Lunokod works on this Mac already. All that's left is to connect.", "Lunokod на этом Маке уже работает. Осталось подключиться.")
             : tr("You say what to do, and agents such as Claude or Codex do it on this Mac. For that the app installs a small program, 8 MB, which works in the background. Keep the Mac on and awake. The projects are in the folder ~/Dev.",
                  "Вы говорите, что сделать, а агенты, например Claude или Codex, делают это на этом Маке. Для этого приложение поставит небольшую программу, 8 МБ, она работает в фоне. Мак должен быть включён и не спать. Проекты лежат в папке ~/Dev."))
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
        [(["download"], tr("Downloading Lunokod, 8 MB", "Скачиваю Lunokod, 8 МБ")),
         (["check"], tr("Checking the file", "Проверяю файл")),
         (["place", "service"], tr("Setting it to work in the background", "Настраиваю работу в фоне")),
         (["running"], tr("Starting", "Запускаю")),
         (["link"], tr("Connecting", "Подключаюсь"))]
    }

    var body: some View {
        let now = steps.firstIndex { $0.ids.contains(flow.step) } ?? 0
        LaunchPage(width: 520) {
            Beacon(mode: flow.failed == nil ? .working : .idle, size: 16)
            Text(tr("Installing Lunokod on this Mac", "Ставлю Lunokod на этот Мак")).font(.ui(28, .bold)).foregroundStyle(Theme.text)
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
#endif
