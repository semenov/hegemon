import SwiftUI

// The agents on the Mac: the panel over the list with what's used of their limits, and the screen it
// opens, with what's installed, signed in, every limit, and what to do where something is missing (the
// user asked, Dec 24, in place of a bare ring with Claude's 5 hours). Whoever has only one agent, or
// none, sees that and no more: nothing here assumes which ones there are.

/// An agent as the Mac found it (agents.go).
struct AgentInfo: Codable, Equatable, Sendable {
    var id: String
    var state: String // ready | signed_out | no_plan | closed | absent | unknown
    var plan: String?
    var metered: Bool?
    var openrouter: Bool?
}

/// One agent with what's known of it.
struct Agent: Identifiable {
    enum State: Equatable { case ready, signedOut, noPlan, closed, absent, unknown }
    let engine: Engine
    var state: State
    var plan: String?
    /// Paid by use, with a key: no limits.
    var metered = false
    var openRouter = false
    var id: Engine { engine }
}

/// How much of an agent's limits is used, for the panel: a part for each limit of its own (Antigravity's
/// Gemini and Claude). It's the session's, the 5 hours (the user, Dec 24: by the tightest window it was mostly the
/// week, and nobody could tell which). A longer one takes its place, named, when 80% of it is gone, more than of the
/// session's: it would stop the agent unexpectedly; or where the plan has no 5 hours. A model's own week isn't here.
struct AgentGauge: Identifiable {
    struct Part {
        var used: Double?
        /// The 5 hours, which turn yellow halfway, as everywhere; a week doesn't.
        var short = false
        /// Which window it is, "wk", and in full for VoiceOver, when it isn't the session.
        var tag: String?, window: String?, resets: Date?
        var color: Color { let u = used ?? 0; return short || u >= 0.8 ? LimitRing.limitColor(u) : Theme.accent }

        init() {}
        init(_ windows: [CodexLimits.Window], at now: Date) {
            let session = windows.first(where: \.short)
            let long = windows.filter { !$0.short }.compactMap { w in w.current(at: now).map { (w, $0) } }.max { $0.1 < $1.1 }
            let used = session?.current(at: now)
            if let (w, u) = long, session == nil || u >= 0.8 && u > (used ?? 0) {
                self.used = u
                (tag, window, resets) = (w.tag, w.name, w.resetsAt)
            } else {
                self.used = used
                short = true
                resets = used == nil ? nil : session?.resetsAt
            }
        }
    }
    let engine: Engine
    var parts: [Part] = []
    var balance: Balance?
    var metered = false
    var id: Engine { engine }

    var worst: Part? { parts.max { ($0.used ?? -1) < ($1.used ?? -1) } }
    var text: String {
        if let balance { return BalanceCoin.dollars(balance.left) }
        if metered { return "API" }
        return worst?.used.map(ChatView.percent) ?? "—"
    }
    var color: Color {
        if let balance { return balance.runwayColor == Theme.accent ? Theme.text : balance.runwayColor }
        guard let w = worst, w.used != nil else { return Theme.muted }
        return w.color == Theme.accent ? Theme.text : w.color
    }
    /// "used" is said once, by the panel's title; VoiceOver hears each cell alone.
    var spoken: String {
        if balance != nil { return engine.name + ": " + tr("balance ", "баланс ") + text }
        if metered { return engine.name + ": " + tr("paid by use", "оплата по расходу") }
        return engine.name + ": " + (worst?.used == nil ? tr("limits not known yet", "лимиты пока неизвестны") : tr("\(text) used", "занято \(text)") + (worst?.window.map { ", " + $0 } ?? ""))
    }

    @MainActor init(_ a: Agent, _ store: AppStore, at now: Date) {
        engine = a.engine
        switch a.engine {
        case .openCode:
            if let go = store.goLimits { parts = [Part(go.windows, at: now)] }
            else if let b = store.balance { balance = b }
        case _ where a.metered: metered = true
        case .claude:
            let all = store.limits?.unifiedWindows ?? [:]
            parts = [Part([("five_hour", 300), ("seven_day", 7 * 24 * 60)].compactMap { name, minutes in
                all[name].flatMap { w in w.utilization.map { CodexLimits.Window(used: $0, minutes: minutes, resets: w.resetsAt) } }
            }, at: now)]
        case .codex: parts = [Part(store.codexLimits?.windows ?? [], at: now)]
        case .antigravity:
            let l = store.antigravityLimits
            parts = [l?.group("gemini"), l?.group("others")].compactMap { $0 }.map { Part($0.windows, at: now) }
        }
        if parts.isEmpty { parts = [Part()] }
    }
}

extension Agent {
    /// Why nothing can be started on it; nil when something can, or it hasn't said.
    var missing: String? {
        switch state {
        case .ready, .unknown, .absent: nil
        case .signedOut: tr("sign in needed", "нужен вход")
        case .noPlan: tr("no subscription", "нет подписки")
        case .closed: tr("closed", "доступ закрыт")
        }
    }
}

extension AppStore {
    /// All four, in one order. A server from before it told of them, and one that hasn't asked yet: those whose limits
    /// are known are there.
    var agentList: [Agent] {
        Engine.allCases.map { e in
            let id = e == .openCode ? "opencode" : e.name.lowercased()
            let known: Bool = switch e {
            case .claude: limits != nil
            case .codex: codexLimits != nil
            case .openCode: goLimits != nil || balance != nil
            case .antigravity: antigravityLimits != nil
            }
            guard let i = agents?.first(where: { $0.id == id }), i.state != "unknown" else {
                return Agent(engine: e, state: known ? .ready : .unknown, openRouter: balance != nil)
            }
            let state: Agent.State = switch i.state {
            case "ready": .ready
            case "signed_out": .signedOut
            case "no_plan": .noPlan
            case "closed": .closed
            case "absent": .absent
            default: .unknown
            }
            return Agent(engine: e, state: state, plan: i.plan, metered: i.metered == true, openRouter: i.openrouter == true)
        }
    }

    /// Whether there's anything to show: an agent, or the certainty that there's none.
    var agentsKnown: Bool {
        let all = agentList
        return listLoaded && (all.contains { $0.state == .ready } || !all.contains { $0.state == .unknown })
    }

    /// "Claude, Codex", or how many when they don't fit in a line.
    var agentsWord: String {
        let ready = agentList.filter { $0.state == .ready }.map(\.engine.name)
        return ready.isEmpty ? tr("None connected", "Не подключены") : ready.count < 3 ? ready.joined(separator: ", ") : tr("\(ready.count) connected", "Подключено: \(ready.count)")
    }
}

// MARK: The panel over the list

/// Rings over the tasks' card, without a background (the user picked it, Dec 24, from four drafts: as a card under
/// Today it looked the same as Today). Their title is in the row with the Mac's name.
struct AgentsPanel: View {
    @Environment(AppStore.self) private var store
    let open: () -> Void
    private let k = ChatRow.k

    var body: some View {
        TimelineView(.everyMinute) { t in
            let all = store.agentList
            let gauges = all.filter { $0.state == .ready }.map { AgentGauge($0, store, at: t.date) }
            Button(action: open) {
                Group {
                    if gauges.isEmpty { invitation(all) }
                    else if gauges.count < 3 { wide(gauges) }
                    else { rings(gauges) }
                }
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityElement(children: .ignore)
            .accessibilityLabel((gauges.isEmpty ? tr("Agents. None connected", "Агенты. Не подключены") : tr("Limits. ", "Лимиты. ") + gauges.map(\.spoken).joined(separator: ", ")))
            .accessibilityAddTraits(.isButton)
            .accessibilityIdentifier("list.agents")
        }
    }

    /// A ring for each, over the tasks' numbers.
    private func rings(_ gs: [AgentGauge]) -> some View {
        HStack(alignment: .top, spacing: 0) {
            ForEach(gs) { g in
                VStack(spacing: 4) {
                    AgentRing(gauge: g, size: 42 * k)
                    HStack(spacing: 3) {
                        Text(g.engine.name).font(.ui(12.5 * k)).foregroundStyle(Theme.muted).lineLimit(1).minimumScaleFactor(0.75)
                        if let tag = g.worst?.tag {
                            Text(tag).font(.ui(11 * k, .medium)).foregroundStyle(g.color == Theme.text ? Theme.muted : g.color).lineLimit(1).fixedSize()
                        }
                    }
                }
                .frame(maxWidth: .infinity)
            }
        }
    }

    /// One or two: there's room beside the ring to say when it's back.
    private func wide(_ gs: [AgentGauge]) -> some View {
        HStack(spacing: 12) {
            ForEach(gs) { g in
                HStack(spacing: 11) {
                    AgentRing(gauge: g, size: 42 * k)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(g.engine.name).font(.ui(15 * k, .medium)).foregroundStyle(Theme.text)
                        if let w = words(g) { Text(w).font(.ui(12.5 * k)).foregroundStyle(Theme.muted) }
                    }
                    .lineLimit(1).minimumScaleFactor(0.75)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
            }
        }
        .padding(.leading, 4)
    }

    private func words(_ g: AgentGauge) -> String? {
        if g.balance != nil { return tr("balance", "баланс") }
        if g.metered { return tr("paid by use", "по расходу") }
        guard let w = g.worst, w.used != nil else { return tr("not known yet", "пока неизвестно") }
        guard let name = w.window else { return w.resets.map { tr("resets at ", "обновится в ") + TimeStamp.clock($0) } }
        return name + (w.resets.map { tr(", till ", ", до ") + Language.shared.dates("dMMM").string(from: $0) } ?? "")
    }

    private func invitation(_ all: [Agent]) -> some View {
        let out = all.filter { $0.state != .absent && $0.state != .unknown }.map(\.engine.program)
        return HStack(spacing: 12) {
            VStack(alignment: .leading, spacing: 3) {
                Text(tr("Connect an agent", "Подключите агента")).font(.ui(15.5 * k, .semibold)).foregroundStyle(Theme.text)
                Text(out.isEmpty ? trc("Claude Code, Codex, OpenCode or Antigravity: it does the work on your Mac.", "Claude Code, Codex, OpenCode или Antigravity: он и работает на вашем Маке.")
                     : trc("On your Mac, but can't work yet: ", "Есть на Маке, но пока не работает: ") + out.joined(separator: ", "))
                    .font(.ui(13 * k)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                    .multilineTextAlignment(.leading)
            }
            Spacer(minLength: 4)
            Image(systemName: "chevron.right").font(.ui(13, .semibold)).foregroundStyle(Theme.accent)
        }
        .padding(.horizontal, 4).padding(.bottom, 2)
    }
}

/// How much of an agent's session is used, as a ring with the percent in it; where two limits are counted apart
/// (Antigravity's Gemini and Claude), two, one in the other, and the larger number.
struct AgentRing: View {
    let gauge: AgentGauge
    let size: CGFloat

    var body: some View {
        let line = size * 0.085, two = gauge.parts.count > 1
        ZStack {
            if gauge.balance != nil || gauge.metered {
                Circle().inset(by: line / 2).stroke(gauge.balance?.runwayColor ?? Theme.muted.opacity(0.5), lineWidth: line * 0.6)
            } else {
                ForEach(Array(gauge.parts.enumerated()), id: \.offset) { i, p in
                    let inset = line / 2 + CGFloat(i) * (line + 1.2)
                    Circle().inset(by: inset).stroke(Theme.text.opacity(0.13), lineWidth: line)
                    Circle().inset(by: inset).trim(from: 0, to: min(1, max(p.used ?? 0, 0.02)))
                        .stroke(p.color, style: StrokeStyle(lineWidth: line, lineCap: .round)).rotationEffect(.degrees(-90))
                        .opacity((p.used ?? 0) > 0 ? 1 : 0)
                }
            }
            Text(inside).font(.ui(size * (two ? 0.25 : 0.29), .semibold).monospacedDigit()).foregroundStyle(gauge.color)
                .contentTransition(.numericText()).lineLimit(1).minimumScaleFactor(0.6)
                .padding(.horizontal, line * (two ? 2 : 1) + 1)
        }
        .frame(width: size, height: size)
        .animation(.smooth(duration: 0.5), value: gauge.parts.map(\.used))
    }

    private var inside: String {
        if let b = gauge.balance { return "$\(Int(b.left))" }
        if gauge.metered { return "API" }
        return gauge.worst?.used.map { "\(Int(($0 * 100).rounded()))" } ?? "—"
    }
}

// MARK: The screen

struct AgentsSheet: View {
    var body: some View {
        ScrollView {
            AgentsList(inPanel: true)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 22)
                .padding(.top, 28)
                .padding(.bottom, 24)
        }
        .scrollBounceBehavior(.basedOnSize)
        .panelLook()
    }
}

/// What's there and what to do where something is missing; asked again whenever the app comes back to the front.
struct AgentsList: View {
    var inPanel = false
    @Environment(AppStore.self) private var store
    @Environment(\.scenePhase) private var phase
    @State private var asking = false
    @State private var usage = false
    /// Here and not on its card: that one moves to the others' once it's installed, and would take the sheet away.
    @State private var connecting: Engine?

    var body: some View {
        let all = store.agentList
        let here = all.filter { $0.state != .absent }, absent = all.filter { $0.state == .absent }
        VStack(alignment: .leading, spacing: 14) {
            HStack(spacing: 10) {
                Text(tr("Agents", "Агенты")).font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                Spacer()
                if asking {
                    ProgressView().controlSize(.small).tint(Theme.muted)
                } else {
                    Button { Haptics.tap(); ask() } label: {
                        Text(tr("Check again", "Проверить снова")).font(.ui(14, .medium)).foregroundStyle(Theme.accent)
                            .frame(minHeight: 32).contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("agents.check")
                }
            }
            .padding(.trailing, inPanel && ProcessInfo.processInfo.isMacCatalystApp ? 40 : 0) // the cross
            Text(here.isEmpty ? trc("They do the work on your Mac. One is enough to begin.", "Они работают на вашем Маке. Для начала хватит одного.")
                 : tr("They do the work on \(store.mac?.name ?? "your Mac").", "Они работают на \(store.mac?.name ?? "вашем Маке")."))
                .font(.ui(14)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                .padding(.bottom, 4)
            if inPanel && (store.server?.api ?? 0) >= 14 {
                Button { usage = true } label: {
                    HStack {
                        Image(systemName: "chart.bar.fill")
                        Text(tr("Token usage", "Расход токенов"))
                        Spacer()
                        Image(systemName: "chevron.right")
                    }.font(.ui(15, .medium)).foregroundStyle(Theme.accent)
                        .padding(14).background(Theme.raised, in: RoundedRectangle(cornerRadius: 14))
                }.buttonStyle(.plain)
            }
            ForEach(here) { AgentCard(agent: $0) { connecting = $0 } }
            if !absent.isEmpty {
                if !here.isEmpty {
                    Text(tr("Can be added", "Можно добавить")).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted)
                        .padding(.leading, 16).padding(.top, 8)
                }
                ForEach(absent) { AgentCard(agent: $0) { connecting = $0 } }
            }
        }
        .onChange(of: phase, initial: true) { if phase == .active { ask() } }
        .panel(isPresented: $usage) {
            VStack(spacing: 12) {
                Text(tr("Token usage", "Расход токенов")).font(.ui(18, .semibold)).foregroundStyle(Theme.text).padding(.top, 22)
                UsageView()
            }.background(Theme.ground).panelLook().environment(store)
        }
        .connects($connecting, store)
    }

    private func ask() {
        guard !asking else { return }
        asking = true
        Task {
            await store.refreshAgents()
            asking = false
        }
    }
}

private struct AgentCard: View {
    @Environment(AppStore.self) private var store
    let agent: Agent
    let connect: (Engine) -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            HStack(alignment: .firstTextBaseline, spacing: 8) {
                Text(agent.engine.program).font(.ui(17, .semibold)).foregroundStyle(Theme.text)
                if agent.state == .ready, let p = agent.plan, !p.isEmpty {
                    Text(p.prefix(1).uppercased() + p.dropFirst()).font(.ui(14)).foregroundStyle(Theme.muted)
                }
                Spacer(minLength: 8)
                Text(word.0).font(.ui(13.5, .medium)).foregroundStyle(word.1)
            }
            switch agent.state {
            case .ready: limits
            case .signedOut where store.setsUpAgents: go(tr("Sign in", "Войти"))
            case .signedOut:
                step(linux ? tr("Sign in: run this in a terminal on the computer.", "Войдите: выполните это в терминале на компьютере.")
                     : tr("Sign in: run this in Terminal on the Mac.", "Войдите: выполните это в Терминале на Маке."), agent.engine.signInCommand)
                if linux { note(signInHow) }
                if agent.engine == .openCode { key }
            case .noPlan where store.setsUpAgents: go(tr("What to do", "Что сделать"))
            case .noPlan:
                note(tr("Signed in, but without the OpenCode Go subscription, which Hegemon works through.", "Вход есть, но нет подписки OpenCode Go, через которую работает Hegemon."))
                key
            case .closed:
                note(tr("Google has closed Antigravity to this account. Its words are in the chat where it happened.", "Google закрыл этому аккаунту доступ к Antigravity. Его слова есть в том чате, где это случилось."))
            case .absent where store.setsUpAgents:
                note(about)
                if agent.engine == .antigravity { note(Engine.googleKeeps) }
                go(tr("Install", "Установить"))
            case .absent:
                note(about)
                step(linux ? tr("Install: run this in a terminal on the computer.", "Установите: выполните это в терминале на компьютере.")
                     : tr("Install: run this in Terminal on the Mac.", "Установите: выполните это в Терминале на Маке."), agent.engine.install.0)
                Link(destination: agent.engine.install.1) {
                    Text(tr("How to install", "Как установить")).font(.ui(14, .medium)).foregroundStyle(Theme.link)
                }
                if agent.engine == .antigravity { note(Engine.googleKeeps) }
            case .unknown:
                if store.agents == nil && store.listLoaded {
                    UpdateComputerNote(why: tr("The Hegemon there is from before this check.", "Hegemon там ещё без этой проверки."))
                } else {
                    note(tr("It hasn't answered yet.", "Пока не ответил."))
                }
            }
        }
        .padding(16)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("agent." + agent.engine.name)
    }

    /// The computer does the rest (AgentSetup.swift).
    private func go(_ s: String) -> some View {
        Button { Haptics.tap(); connect(agent.engine) } label: { Text(s).frame(maxWidth: .infinity) }
            .buttonStyle(QuietButton(ground: Theme.accent.opacity(0.14), ink: Theme.accent))
            .accessibilityIdentifier("agent.go." + agent.engine.name)
    }

    private var word: (String, Color) {
        switch agent.state {
        case .ready: (tr("Connected", "Подключён"), Theme.accent)
        case .signedOut: (tr("Sign in needed", "Нужен вход"), Theme.attention)
        case .noPlan: (tr("No subscription", "Нет подписки"), Theme.attention)
        case .closed: (tr("Closed", "Доступ закрыт"), Theme.red)
        case .absent: (tr("Not installed", "Не установлен"), Theme.muted)
        case .unknown: (tr("Not known", "Неизвестно"), Theme.muted)
        }
    }

    @ViewBuilder private var limits: some View {
        switch agent.engine {
        case .claude where !agent.metered: LimitMeters(limits: store.limits)
        case .codex where !agent.metered: CodexMeters(limits: store.codexLimits)
        case .openCode:
            if store.goLimits != nil { CodexMeters(limits: store.goLimits, who: CodexMeters.go) }
            if agent.openRouter || store.goLimits == nil { balance }
        case .antigravity:
            let g = store.antigravityLimits?.group("gemini"), others = store.antigravityLimits?.group("others")
            if let others {
                group("Gemini"); CodexMeters(limits: g, who: "Antigravity")
                group("Claude"); CodexMeters(limits: others, who: "Antigravity")
            } else {
                CodexMeters(limits: g, who: "Antigravity")
            }
        default: note(tr("Works with an API key and is paid by use: there are no limits to show.", "Работает по ключу API с оплатой по расходу: лимитов нет."))
        }
    }

    private var balance: some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack(alignment: .firstTextBaseline) {
                Text(tr("OpenRouter balance", "Баланс OpenRouter")).font(.ui(15, .medium)).foregroundStyle(Theme.text)
                Spacer()
                Text(store.balance.map { BalanceCoin.dollars($0.left) } ?? "—").font(.ui(14).monospacedDigit()).foregroundStyle(Theme.muted)
            }
            if let b = store.balance {
                Text(b.runwayDays == nil ? tr("Nothing spent lately", "Трат в последнее время нет") : tr("Lasts \(b.runwayText) at this week's pace", "Хватит при темпе этой недели: \(b.runwayText)"))
                    .font(.ui(12.5)).foregroundStyle(b.runwayColor == Theme.accent ? Theme.faint : b.runwayColor)
            }
        }
        .accessibilityElement(children: .combine)
    }

    private func group(_ s: String) -> some View {
        Text(s).font(.ui(13.5, .semibold)).foregroundStyle(Theme.muted)
    }

    private func note(_ s: String) -> some View {
        Text(s).font(.ui(14)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
    }

    private var key: some View {
        note(Engine.openRouterKey)
    }

    private func step(_ s: String, _ command: String) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            note(s)
            CommandBox(command: command)
        }
    }

    private var linux: Bool { Computer.shared.linux }

    /// Without a browser there (docs/linux.md, "Signing the agents in").
    private var signInHow: String {
        switch agent.engine {
        case .claude: tr("The command shows a link: open it on any device, sign in, and paste the code from the page back into the terminal.", "Команда покажет ссылку: откройте её на любом устройстве, войдите и вставьте код со страницы обратно в терминал.")
        case .codex: tr("The command shows a link and a code: open the link on any device and type the code there. Sign-in by a code may first have to be allowed in ChatGPT's security settings.", "Команда покажет ссылку и код: откройте ссылку на любом устройстве и введите там код. Сначала вход по коду, возможно, придётся разрешить в настройках безопасности ChatGPT.")
        case .openCode: tr("For the Go subscription pick OpenCode account: it shows a link, open it on any device and sign in.", "Для подписки Go выберите OpenCode account: команда покажет ссылку, откройте её на любом устройстве и войдите.")
        case .antigravity: tr("The command shows a link: open it on any device, sign in with Google, and paste the code from the page back into the terminal.", "Команда покажет ссылку: откройте её на любом устройстве, войдите в Google и вставьте код со страницы обратно в терминал.")
        }
    }

    private var about: String {
        switch agent.engine {
        case .claude: tr("Anthropic's agent, on a Claude subscription.", "Агент Anthropic, по подписке Claude.")
        case .codex: tr("OpenAI's agent, on a ChatGPT plan.", "Агент OpenAI, по тарифу ChatGPT.")
        case .openCode: tr("An open agent with many models, on the OpenCode Go subscription or an OpenRouter balance.", "Открытый агент со многими моделями, по подписке OpenCode Go или с баланса OpenRouter.")
        case .antigravity: tr("Google's agent, with a Google account.", "Агент Google, с аккаунтом Google.")
        }
    }
}

extension Engine {
    @MainActor var signInCommand: String {
        switch self {
        case .claude: "claude auth login"
        case .codex: Computer.shared.linux ? "codex login --device-auth" : "codex login"
        case .openCode: Computer.shared.linux ? "opencode auth login opencode" : "opencode auth login"
        case .antigravity: Computer.shared.linux ? "agy login --no-browser" : "agy"
        }
    }

    /// From their own pages, Dec 24.
    var install: (String, URL) {
        switch self {
        case .claude: ("curl -fsSL https://claude.ai/install.sh | bash", URL(string: "https://code.claude.com/docs/en/setup")!)
        case .codex: ("curl -fsSL https://chatgpt.com/codex/install.sh | sh", URL(string: "https://learn.chatgpt.com/docs/codex/cli")!)
        case .openCode: ("curl -fsSL https://opencode.ai/v2/install | bash", URL(string: "https://opencode.ai/docs/")!)
        case .antigravity: ("curl -fsSL https://antigravity.google/cli/install.sh | bash", URL(string: "https://antigravity.google/download")!)
        }
    }

    static var openRouterKey: String {
        trc("Without the subscription it works from an OpenRouter balance: put its key into the file .openrouter_token in your home folder on the Mac.",
            "Без подписки он работает с баланса OpenRouter: положите его ключ в файл .openrouter_token в домашней папке на Маке.")
    }
}
