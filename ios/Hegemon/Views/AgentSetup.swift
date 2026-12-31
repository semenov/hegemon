import SwiftUI
import UniformTypeIdentifiers

// Installing an agent on the computer and signing in to it from here, without a terminal (docs/agent-setup.md; the user picked the
// looks, Dec 25: tools/agent-setup-drafts). The computer does it (backend/agent_setup.go); here are the steps, the link and the code.

/// What goes on there with one agent.
struct AgentSetup: Decodable, Equatable {
    var agent: String
    var kind: String  // install | signin
    var state: String // working | open | done | failed
    var url: String?
    var code: String?
    var until: Double?
    var browser: Bool?
    var error: String?
    var detail: String?
    var over: Bool { state == "done" || state == "failed" }

    /// The computer no longer tells of it. One that failed is forgotten there after a while, and is still what this screen is about; one that was
    /// going on has been called off on another device, or its server started anew.
    static func calledOff(_ was: AgentSetup?, _ now: AgentSetup?) -> Bool { now == nil && was.map { !$0.over } ?? false }
}

struct AgentSetups: Decodable {
    @RowByRow var setups: [AgentSetup]
    var signin: [String: String]
    @RowByRowIfAny var agents: [AgentInfo]?
}

extension Engine {
    /// As the computer calls it.
    var agentID: String { self == .openCode ? "opencode" : name.lowercased() }

    /// What a person has, and knows by its name.
    var subscription: String {
        switch self {
        case .claude: "Claude"
        case .codex: "ChatGPT"
        case .openCode: "OpenCode Go"
        case .antigravity: tr("A Google account", "Аккаунт Google")
        }
    }

    /// Who is signed in to: "Sign in to …".
    var account: String { self == .antigravity ? "Google" : self == .openCode ? "OpenCode" : subscription }

    /// The computer's word that an answer or a task broke off for want of a sign-in to this one: `signin`, and from a server before
    /// Dec 31, and in what was said then, the beginning of the error's `text`.
    init?(signedOut agent: String?, _ text: String?) {
        if let agent, let e = Self.allCases.first(where: { $0.agentID == agent }) { self = e; return }
        guard let text else { return nil }
        guard let e = Self.allCases.first(where: { text.hasPrefix($0.name + " is signed out: ") || $0 == .openCode && text.hasPrefix("OpenCode Go isn't connected on ") }) else { return nil }
        self = e
    }

    var signedOutWords: String { tr("\(name) is signed out", "\(name) вышел из аккаунта") }
}

extension AppStore {
    /// The computer can install agents and sign in to them.
    var setsUpAgents: Bool { server?.can("agent_setup") == true }
    /// It names new projects by itself, with the chat's agent (backend/naming.go). One from before sends the first message's start to Lunokod's server.
    var namesProjects: Bool { server?.can("naming") == true }
    /// Words to a task that waits or is done are a talk with its agent, not an answer at once (backend/task_talk.go).
    var talksOnTasks: Bool { server?.can("task_talk") == true }

    /// A task can be cancelled, and taken up again (backend/cancel.go).
    var cancelsTasks: Bool { server?.can("cancel") == true }

    func agent(_ e: Engine) -> Agent { agentList.first { $0.engine == e }! }

    /// Nothing can be written to it now, and the computer has said so.
    func cannotWork(_ e: Engine) -> Bool {
        guard setsUpAgents, listLoaded else { return false }
        let a = agent(e)
        return a.state == .absent || a.missing != nil
    }

    var anyAgentReady: Bool { agentList.contains { $0.state == .ready } }

    /// The app is on the very computer the agents are on, so its browser will do.
    var isThisMac: Bool {
        #if targetEnvironment(macCatalyst)
        return mac != nil && ThisMac.id == mac?.id
        #else
        return false
        #endif
    }

    func agentSetups() async -> AgentSetups? {
        guard let data = try? await call("GET", "/api/agents/setup"), let s = try? Coding.decoder.decode(AgentSetups.self, from: data) else { return nil }
        if let a = s.agents, a != agents { withAnimation(.snappy) { agents = a } }
        return s
    }
}

// MARK: One agent: installed, signed in

/// The way of one agent from nothing to working. It begins by itself: a button has just been pressed for that.
struct ConnectAgent: View {
    @Environment(AppStore.self) private var store
    @Environment(\.openURL) private var openURL
    @Environment(\.dismiss) private var dismiss
    let engine: Engine
    /// It works, but its sign-in ends soon: signed in once more.
    var anew = false

    @State private var setup: AgentSetup?
    /// anew: the end of the sign-in there was, till there's another.
    @State private var ends: Double?
    @State private var renewed = false
    @State private var way: String?
    @State private var asked: Set<String> = [] // what this screen has begun: each once, then by a button
    @State private var trouble: String?
    @State private var told = false
    @State private var copied = false
    /// It wasn't working when this opened, so becoming ready is news.
    @State private var wasMissing = false

    private var state: Agent.State { store.agent(engine).state }
    private var mac: String { store.mac?.name ?? trc("the Mac", "Маке") }
    /// Its page gives a code that would have to go through this app: not done (docs/agent-setup.md).
    private var elsewhere: Bool { way == "here" && !store.isThisMac }

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            ScrollView {
                VStack(alignment: .leading, spacing: 18) { content }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.horizontal, 22).padding(.top, 34).padding(.bottom, 12)
            }
            .scrollBounceBehavior(.basedOnSize)
            VStack(spacing: 6) { buttons }
                .padding(.horizontal, 22).padding(.top, 8).padding(.bottom, 16)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        .animation(.snappy, value: setup)
        .animation(.snappy, value: state)
        .task { await follow() }
        .panelLook()
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("connect." + engine.name)
    }

    private var renewing: Bool { anew && !renewed && state == .ready }

    // What's on the page now.

    private enum Now { case looking, installing, signing, code, browser, elsewhere, ready, noPlan, closed, failed }

    private var now: Now {
        if state == .ready, !renewing { return .ready }
        if state == .closed { return .closed }
        if trouble != nil { return .failed }
        if let s = setup, !s.over {
            if s.kind == "install" { return .installing }
            return s.state == "working" ? .signing : s.browser == true ? .browser : .code
        }
        if setup?.state == "failed" { return .failed }
        if state == .noPlan { return .noPlan }
        if state == .signedOut || renewing, elsewhere { return .elsewhere }
        return .looking
    }

    @ViewBuilder private var content: some View {
        switch now {
        case .looking: head(tr("Connecting \(engine.program)", "Подключаю \(engine.program)"), nil); waiting(tr("Looking what's there", "Смотрю, что уже есть"))
        case .installing:
            head(tr("Installing \(engine.program)", "Ставлю \(engine.program)"), tr("On \(mac), by its own installer. It usually takes less than a minute.", "На \(mac), его собственным установщиком. Обычно это меньше минуты."))
            waiting(tr("Downloading and installing", "Скачиваю и устанавливаю"))
        case .signing: head(signTitle, nil); waiting(tr("Asking for a link", "Получаю ссылку"))
        case .code:
            head(signTitle, tr("Open the page, sign in, and enter this code there.", "Откройте страницу, войдите и введите там этот код."))
            if let c = setup?.code { code(c) }
            if engine == .codex {
                box(tr("The page doesn't take the code?", "Страница не принимает код?"),
                    tr("Allow signing in with a code in ChatGPT's security settings and begin again.", "Разрешите вход по коду в настройках безопасности ChatGPT и начните заново."))
            }
        case .browser:
            head(signTitle, tr("Sign in on the page that has opened in the browser.", "Войдите на странице, которая открылась в браузере."))
            waiting(tr("Waiting for the sign-in", "Жду вход в браузере"))
        case .elsewhere:
            head(signTitle, tr("\(engine.program) is installed. This sign-in works only on the computer itself: from here its code would have to go through Lunokod, and we don't take part in signing in to \(engine.account).",
                               "\(engine.program) установлен. Этот вход работает только на самом компьютере: отсюда код пришлось бы передавать через Lunokod, а мы во вход в \(engine.account) не вмешиваемся."))
            VStack(alignment: .leading, spacing: 9) {
                Text(tr("In its terminal, over ssh too", "В терминале на нём, можно по ssh"))
                    .font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                CommandBox(command: engine.signInCommand(store))
                Text(tr("It shows a link: open it on any device, and paste the code from the page back into the terminal.", "Команда покажет ссылку: откройте её на любом устройстве и вставьте код со страницы обратно в терминал."))
                    .font(.ui(13.5)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
            }
            .connectBox()
            // After the terminal: who installed by the command has no app there.
            if !Computer.shared.linux {
                box(tr("If the Lunokod app is there", "Если там есть приложение Lunokod"), renewing ? tr("Open Lunokod there, this same line in its inbox, and press Sign in. The browser opens.", "Откройте там Lunokod, во входящих эту же запись, и нажмите «Войти». Откроется браузер.")
                    : tr("Open Lunokod there and press Sign in. The browser opens.", "Откройте там Lunokod и нажмите «Войти». Откроется браузер."))
            }
            waiting(tr("I'll notice when you're signed in", "Замечу сам, когда вы войдёте"))
        case .ready:
            head(tr("\(engine.program) is connected", "\(engine.program) подключён"), tr("It's ready to work on \(mac).", "Готов работать на \(mac)."))
            Image(systemName: "checkmark.circle.fill").font(.ui(44)).foregroundStyle(Theme.accent)
        case .noPlan:
            if Paying.shown {
                head(tr("A subscription is needed", "Нужна подписка"), tr("You're signed in, but without OpenCode Go, which Lunokod works through. It's $10 a month, bought on OpenCode's site.", "Вход есть, но нет OpenCode Go, через которую работает Lunokod. Она стоит $10 в месяц и оформляется на сайте OpenCode."))
            } else {
                head(tr("No OpenCode Go", "Нет OpenCode Go"), tr("You're signed in, but this account has no OpenCode Go subscription, which Lunokod works through. Nothing is lost: the chats and tasks can go on with another agent.", "Вход есть, но у этого аккаунта нет подписки OpenCode Go, через которую работает Lunokod. Ничего не потеряно: чаты и задачи можно продолжить с другим агентом."))
            }
        case .closed: head(tr("Access is closed", "Доступ закрыт"), tr("Google has closed Antigravity to this account.", "Google закрыл этому аккаунту доступ к Antigravity."))
        case .failed:
            // The server's "The sign-in didn't work" is the title itself.
            head(setup?.kind == "signin" ? tr("The sign-in didn't work", "Войти не получилось") : setup?.kind == "install" ? tr("The installation didn't work", "Установить не получилось") : tr("It didn't work", "Не получилось"),
                 trouble ?? setup?.error.flatMap { ["The sign-in didn't work", "The installation didn't work"].contains($0) ? nil : ServerText.show($0) })
            if trouble == nil, let d = setup?.detail, !d.isEmpty {
                VStack(alignment: .leading, spacing: 9) {
                    Text(tr("In the program's words", "Что сказала программа")).font(.ui(13.5)).foregroundStyle(Theme.muted)
                    Text(d).font(.code(12.5)).foregroundStyle(Theme.muted).textSelection(.enabled).lineLimit(8)
                }
                .connectBox()
            }
            VStack(alignment: .leading, spacing: 9) {
                Text(tr("By hand, in a terminal there", "Вручную, в терминале на нём")).font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                CommandBox(command: state == .absent ? engine.install.0 : engine.signInCommand(store))
            }
            .connectBox()
        }
    }

    @ViewBuilder private var buttons: some View {
        switch now {
        case .ready: loud(tr("Done", "Готово"), "done") { dismiss() }
        case .code:
            HStack(spacing: 9) { ProgressView().controlSize(.small).tint(Theme.accent); Text(tr("Waiting for the sign-in", "Жду, пока вы войдёте")).font(.ui(13.5)).foregroundStyle(Theme.muted) }
                .padding(.bottom, 6)
            loud(tr("Copy the code and open the page", "Скопировать код и открыть страницу"), "open") {
                copy()
                if let u = setup?.url.flatMap(URL.init(string:)) { openURL(u) }
            }
            quiet(tr("Cancel", "Отмена")) { cancel() }
        case .browser:
            Button { again() } label: { Text(tr("Open the page again", "Открыть страницу ещё раз")).frame(maxWidth: .infinity) }.buttonStyle(QuietButton())
            quiet(tr("Cancel", "Отмена")) { cancel() }
        case .installing, .signing: quiet(tr("Cancel", "Отмена")) { cancel() }
        case .noPlan:
            if Paying.shown {
                loud(tr("Open OpenCode Go", "Открыть OpenCode Go"), "plan") { openURL(URL(string: "https://opencode.ai/go")!) }
                quiet(tr("I have it now, check", "Уже оформлена, проверить")) { Task { await store.refreshAgents() } }
            } else {
                loud(tr("Check again", "Проверить снова"), "recheck") { Task { await store.refreshAgents() } }
                quiet(tr("Later", "Позже")) { dismiss() }
            }
        case .failed:
            loud(tr("Try again", "Попробовать снова"), "again") { again() }
            quiet(tr("Later", "Позже")) { cancel() }
        case .looking, .elsewhere, .closed: quiet(tr("Later", "Позже")) { dismiss() }
        }
    }

    private var signTitle: String { tr("Signing in to \(engine.account)", "Вход в \(engine.account)") }

    private func head(_ title: String, _ text: String?) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(title).font(.ui(26, .bold)).foregroundStyle(Theme.text).accessibilityAddTraits(.isHeader).accessibilityIdentifier("connect.title")
            if let text { Text(text).font(.ui(15.5)).foregroundStyle(Theme.muted).lineSpacing(2) }
        }
        .fixedSize(horizontal: false, vertical: true)
    }

    private func waiting(_ s: String) -> some View {
        HStack(spacing: 11) { ProgressView().controlSize(.small).tint(Theme.accent); Text(s).font(.ui(15.5)).foregroundStyle(Theme.text) }
    }

    private func box(_ title: String, _ text: String) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(title).font(.ui(15, .semibold)).foregroundStyle(Theme.text)
            Text(text).font(.ui(13.5)).foregroundStyle(Theme.muted)
        }
        .fixedSize(horizontal: false, vertical: true)
        .connectBox()
    }

    private func code(_ c: String) -> some View {
        VStack(spacing: 9) {
            Button(action: copy) {
                Text(c).font(.code(28, .semibold)).tracking(1.5).foregroundStyle(Theme.text).lineLimit(1).minimumScaleFactor(0.6)
                    .frame(maxWidth: .infinity).padding(.vertical, 18).padding(.horizontal, 10)
                    .background(Theme.codeBg, in: .rect(cornerRadius: 16, style: .continuous))
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(tr("Copy the code \(c)", "Скопировать код \(c)"))
            .accessibilityIdentifier("connect.code")
            TimelineView(.periodic(from: .now, by: 20)) { t in
                let left = setup?.until.map { Int((($0 / 1000 - t.date.timeIntervalSince1970) / 60).rounded()) }
                Text([copied ? tr("Copied", "Код скопирован") : nil, left.flatMap { $0 > 0 ? tr("good for \($0) min", "действует ещё \($0) мин") : nil }].compactMap { $0 }.joined(separator: " · "))
                    .font(.ui(13.5)).foregroundStyle(Theme.muted)
            }
        }
        .frame(maxWidth: .infinity)
    }

    private func loud(_ s: String, _ id: String, _ act: @escaping () -> Void) -> some View {
        Button { Haptics.tap(); act() } label: { Text(s).lineLimit(1).minimumScaleFactor(0.8).padding(.horizontal, 8).frame(maxWidth: .infinity) }
            .buttonStyle(AmberButton())
            .accessibilityIdentifier("connect." + id)
    }

    private func quiet(_ s: String, _ act: @escaping () -> Void) -> some View {
        Button(action: act) { Text(s).font(.ui(15.5, .medium)).foregroundStyle(Theme.muted).frame(maxWidth: .infinity, minHeight: 42).contentShape(Rectangle()) }
            .buttonStyle(.plain)
            .accessibilityIdentifier("connect.later")
    }

    // The work.

    private func copy() {
        guard let code = setup?.code else { return }
        // It lets somebody in: gone from the clipboard, and from the user's other devices', when it's no good any more.
        let until = setup?.until.map { Date(timeIntervalSince1970: $0 / 1000) } ?? .now + 15 * 60
        UIPasteboard.general.setItems([[UTType.utf8PlainText.identifier: code]], options: [.expirationDate: max(until, .now + 60)])
        Haptics.done()
        withAnimation { copied = true }
    }

    /// Looks every second and a half while the page is open, and begins what's next.
    private func follow() async {
        wasMissing = state != .ready || anew
        ends = store.agent(engine).signInEnds
        // One that failed before this page was opened is over and done with.
        if let s = await store.agentSetups() {
            way = s.signin[engine.agentID]
            if s.setups.contains(where: { $0.agent == engine.agentID && $0.over }) { _ = try? await store.call("DELETE", path("setup")) }
        }
        if state == .unknown { await store.refreshAgents() }
        var looked = Date.now
        while !Task.isCancelled {
            if let s = await store.agentSetups() {
                way = s.signin[engine.agentID]
                let now = s.setups.first { $0.agent == engine.agentID }
                if AgentSetup.calledOff(setup, now) {
                    trouble = tr("It was cancelled on another device, or Lunokod restarted on the computer.", "Отменено на другом устройстве, или Lunokod на компьютере перезапустился.")
                } else if let now {
                    setup = now
                    if !now.over { trouble = nil } // begun again there
                }
                if anew, setup?.state == "done" || store.agent(engine).signInEnds != ends { renewed = true }
                await next()
                // Signed in elsewhere, or a subscription bought: only the agent itself can tell.
                if self.now == .elsewhere || self.now == .noPlan, looked.timeIntervalSinceNow < -16 {
                    await store.refreshAgents()
                    looked = .now
                }
            }
            if state == .ready, !renewing, !told, setup == nil || setup?.over == true {
                told = true
                if wasMissing { Haptics.done() }
            }
            try? await Task.sleep(for: .seconds(1.5))
        }
    }

    private func next() async {
        guard trouble == nil, setup == nil || setup?.state == "done" else { return }
        switch state {
        case .absent: await begin("install")
        case .signedOut where !elsewhere && way != nil: await begin("signin")
        case .ready where renewing && !elsewhere && way != nil: await begin("signin")
        default: break
        }
    }

    private func path(_ s: String) -> String { "/api/agents/\(engine.agentID)/\(s)" }

    private func begin(_ kind: String) async {
        guard asked.insert(kind).inserted else { return }
        copied = false
        do {
            try await store.call("POST", path(kind), body: ["here": store.isThisMac])
            if let s = await store.agentSetups() { setup = s.setups.first { $0.agent == engine.agentID } }
        } catch { trouble = error.localizedDescription }
    }

    private func again() {
        Task {
            _ = try? await store.call("DELETE", path("setup"))
            asked = []
            trouble = nil
            setup = nil
            await next()
        }
    }

    private func cancel() {
        let store = store, path = path("setup")
        Task { _ = try? await store.call("DELETE", path) }
        dismiss()
    }
}

private extension View {
    func connectBox() -> some View {
        padding(15).frame(maxWidth: .infinity, alignment: .leading)
            .background(Theme.raised, in: .rect(cornerRadius: 16, style: .continuous))
    }
}

// MARK: Which one

/// "Which subscription do you have?": people know that, and not the agents' names. A tap installs the agent and goes on to the sign-in.
struct PickSubscription: View {
    @Environment(AppStore.self) private var store
    @Environment(\.scenePhase) private var phase
    /// The sheet is the page's: this list goes once one is ready.
    @Binding var chosen: Engine?
    @State private var asked = false

    var body: some View {
        let mac = store.mac?.name ?? trc("your Mac", "вашем Маке")
        VStack(alignment: .leading, spacing: 12) {
            Text(tr("Which subscription do you have?", "Какая подписка у вас есть?")).font(.ui(28, .bold)).foregroundStyle(Theme.text)
                .accessibilityAddTraits(.isHeader)
            Text(tr("The agent works on it. I'll install it on \(mac) and help you sign in. One is enough.", "По ней и будет работать агент. Поставлю его на \(mac) и помогу войти. Хватит одной."))
                .font(.ui(15.5)).foregroundStyle(Theme.muted).lineSpacing(2).padding(.bottom, 6)
            if !asked && store.agentList.contains(where: { $0.state == .unknown }) {
                HStack(spacing: 11) { ProgressView().controlSize(.small).tint(Theme.accent); Text(tr("Looking what's there", "Смотрю, что уже есть")).font(.ui(15.5)).foregroundStyle(Theme.text) }
                    .padding(.vertical, 12)
            } else {
                ForEach(Engine.allCases) { row($0) }
            }
        }
        .fixedSize(horizontal: false, vertical: true)
        .onChange(of: phase, initial: true) {
            if phase == .active { Task { await store.refreshAgents(); withAnimation(.snappy) { asked = true } } }
        }
    }

    private func row(_ e: Engine) -> some View {
        Button { Haptics.tap(); chosen = e } label: {
            HStack(spacing: 12) {
                VStack(alignment: .leading, spacing: 3) {
                    Text(e.subscription).font(.ui(17, .semibold)).foregroundStyle(Theme.text)
                    Text(e.maker).font(.ui(14)).foregroundStyle(Theme.muted)
                    switch store.agent(e).state {
                    case .signedOut: Text(tr("Installed, it's left to sign in", "Уже установлен, осталось войти")).font(.ui(13.5)).foregroundStyle(Theme.accent)
                    case .noPlan: Text(Paying.shown ? tr("Signed in, it's left to get the subscription", "Вход есть, осталось оформить подписку") : tr("Signed in, this account has no subscription", "Вход есть, у этого аккаунта нет подписки")).font(.ui(13.5)).foregroundStyle(Theme.attention)
                    case .closed: Text(tr("Google has closed it to this account", "Google закрыл доступ этому аккаунту")).font(.ui(13.5)).foregroundStyle(Theme.red)
                    default: Text(needs(e)).font(.ui(13.5)).foregroundStyle(e == .antigravity ? Theme.attention : Theme.faint)
                    }
                }
                .multilineTextAlignment(.leading)
                Spacer(minLength: 4)
                Image(systemName: "chevron.right").font(.ui(13, .semibold)).foregroundStyle(Theme.faint)
            }
            .padding(16)
            .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("pick." + e.name)
    }

    private func needs(_ e: Engine) -> String {
        switch e {
        case .claude: tr("Pro, Max or Ultra", "Pro, Max или Ultra")
        case .codex: tr("A ChatGPT plan that has Codex", "Подписка ChatGPT, в которой есть Codex")
        case .openCode: Paying.shown ? tr("OpenCode Go, $10 a month", "OpenCode Go, $10 в месяц") : tr("The OpenCode Go subscription", "Подписка OpenCode Go")
        case .antigravity: tr("Google keeps the conversations and may read them", "Google хранит разговоры и может их читать")
        }
    }
}

extension Engine {
    var maker: String {
        switch self {
        case .claude: tr("Claude Code, Anthropic's agent", "Claude Code, агент Anthropic")
        case .codex: tr("Codex, OpenAI's agent", "Codex, агент OpenAI")
        case .openCode: tr("OpenCode, an agent with many models", "OpenCode, агент со многими моделями")
        case .antigravity: tr("Antigravity, Google's agent", "Antigravity, агент Google")
        }
    }
}

struct PickSubscriptionSheet: View {
    @Environment(AppStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    @State private var chosen: Engine?

    var body: some View {
        ScrollView { PickSubscription(chosen: $chosen).padding(.horizontal, 22).padding(.top, 34).padding(.bottom, 24) }
            .scrollBounceBehavior(.basedOnSize)
            .connects($chosen, store)
            .onChange(of: chosen) { if chosen == nil, store.anyAgentReady { dismiss() } }
            .panelLook()
    }
}

// MARK: In the chat

/// In place of the message field while the chat's agent can't work: what's wrong and the button for it (the user, Dec 25).
struct NoAgentCard: View {
    @Environment(AppStore.self) private var store
    let engine: Engine
    /// The chat goes on by itself after the sign-in.
    var resumes = false
    var tasksLine: TasksLine?
    /// The others that can take it over, in a chat that has begun; or a pick, in one that hasn't.
    var others: ContinueOn?
    @Binding var connecting: Engine?
    @Binding var picking: Bool
    /// The screen of all the agents (UsageSheet).
    @Binding var agents: Bool

    var body: some View {
        let state = store.agent(engine).state, none = !store.anyAgentReady && state == .absent
        VStack(spacing: 0) {
            tasksLine
            VStack(alignment: .leading, spacing: 14) {
                VStack(alignment: .leading, spacing: 4) {
                    Text(title(state, none)).font(.ui(17, .semibold)).foregroundStyle(Theme.text)
                    Text(why(state, none)).font(.ui(14.5)).foregroundStyle(Theme.muted).lineSpacing(2)
                }
                .fixedSize(horizontal: false, vertical: true)
                if state != .closed {
                    Button { Haptics.tap(); if none { picking = true } else { connecting = engine } } label: { Text(button(state, none)).frame(maxWidth: .infinity) }
                        .buttonStyle(AmberButton())
                        .accessibilityIdentifier("noagent.go")
                }
                others
                if !none {
                    Button { Haptics.tap(); agents = true } label: {
                        HStack(spacing: 5) {
                            Text(tr("All agents", "Все агенты"))
                            Image(systemName: "chevron.right").font(.ui(10, .semibold))
                        }
                        .font(.ui(14, .medium)).foregroundStyle(Theme.muted).frame(minHeight: 28).contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("noagent.all")
                }
            }
            .padding(18)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(Theme.surface, in: .rect(cornerRadius: 26, style: .continuous))
            .overlay(RoundedRectangle(cornerRadius: 26, style: .continuous).strokeBorder(Theme.line))
        }
        .padding(.horizontal, 12).padding(.vertical, 8)
        .background(LinearGradient(colors: [Theme.ground.opacity(0), Theme.ground, Theme.ground], startPoint: .top, endPoint: .bottom).ignoresSafeArea())
        .onAppear { hideKeyboard() }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("noagent")
    }

    private func title(_ s: Agent.State, _ none: Bool) -> String {
        if none { return tr("Connect an agent first", "Сначала подключите агента") }
        switch s {
        case .absent: return tr("\(engine.program) isn't installed", "\(engine.program) не установлен")
        case .noPlan: return Paying.shown ? tr("OpenCode Go is needed", "Нужна подписка OpenCode Go") : tr("No OpenCode Go subscription", "Нет подписки OpenCode Go")
        case .closed: return tr("Google has closed Antigravity", "Google закрыл доступ к Antigravity")
        default: return tr("Sign in to \(engine.account)", "Войдите в \(engine.account)")
        }
    }

    private func why(_ s: Agent.State, _ none: Bool) -> String {
        let mac = store.mac?.name ?? trc("your Mac", "вашем Маке")
        if none { return tr("It does the work on \(mac), and none there is ready yet.", "Он и работает на \(mac), а там пока ни один не готов.") }
        switch s {
        case .absent: return tr("This chat works on it, and it isn't on \(mac).", "Этот чат работает на нём, а на \(mac) его нет.")
        case .noPlan: return tr("You're signed in, but there's no subscription this chat could work on.", "Вход есть, но нет подписки, по которой мог бы работать этот чат.")
        case .closed: return tr("It can't work with this account. Google's words are in the chat where it happened.", "С этим аккаунтом он работать не может. Слова Google есть в том чате, где это случилось.")
        default:
            return tr("\(engine.name) is signed out on \(mac).", "\(engine.name) на \(mac) вышел из аккаунта.") + (resumes ? tr(" Once you're in, it takes up your last message.", " После входа он возьмётся за ваше последнее сообщение.") : "")
        }
    }

    private func button(_ s: Agent.State, _ none: Bool) -> String {
        if none { return tr("Connect", "Подключить") }
        switch s {
        case .absent: return tr("Install", "Установить")
        case .noPlan: return tr("What to do", "Что сделать")
        default: return tr("Sign in", "Войти")
        }
    }
}

extension View {
    /// The sheet that installs an agent and signs in to it. On the screen, not on the button's card: the card goes once it's done.
    func connects(_ engine: Binding<Engine?>, _ store: AppStore?, anew: Bool = false) -> some View {
        panel(item: engine, height: 640) { e in if let store { ConnectAgent(engine: e, anew: anew).environment(store) } }
    }
}
