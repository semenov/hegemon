import SwiftUI

/// The settings (the user asked, Dec 23): what the agents ask about and what they do by themselves, new
/// chats, notifications, the Mac. Kept on the Mac (settings.go), the same for every device, and in
/// effect from the next message. Opened by the gear over the list, in place of the "…" menu, whose
/// lines are at the end here. The interface's language is this device's own (Language.swift).
struct SettingsSheet: View {
    @Environment(AppStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    @State private var error: String?
    @State private var choosing = false
    @State private var confirmForget = false
    @State private var agents = false
    @State private var devices = false
    @State private var account = false
    @State private var again = false
    @State private var adding = false
    @State private var tied: DeviceList?

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 26) {
                Text(tr("Settings", "Настройки")).font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                app
                if let s = store.settings {
                    conversations(s)
                    newChats(s)
                    notifications(s)
                } else {
                    Group {
                        if store.connection == .online && store.listLoaded {
                            UpdateComputerNote(why: tr("The Hegemon there is from before the settings.", "Hegemon там ещё без настроек."))
                        } else {
                            Text(tr("The settings are kept on \(store.mac?.name ?? ""). They show up here once there's a connection.", "Настройки хранятся на \(store.mac?.name ?? ""). Они появятся здесь, когда будет связь."))
                                .font(.ui(15)).foregroundStyle(Theme.muted)
                                .fixedSize(horizontal: false, vertical: true)
                        }
                    }
                    .accessibilityIdentifier("settings.none")
                }
                mac
                section(tr("Another computer", "Другой компьютер")) {
                    opens(tr("Add a computer", "Добавить компьютер"), "", id: "addComputer") { adding = true }
                }
                .addComputer($adding, store)
                #if targetEnvironment(macCatalyst)
                section(tr("This Mac", "Этот Мак")) { ThisMacRows(close: { dismiss() }) }
                #endif
            }
            .padding(.horizontal, 22)
            .padding(.top, 28)
            .padding(.bottom, 24)
        }
        .scrollBounceBehavior(.basedOnSize)
        .macCloseButton()
        .presentationDetents([.large])
        .presentationDragIndicator(.visible)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
        .connectAgain($again, store)
        .alert(tr("Couldn't save it", "Не удалось сохранить"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) {
            Button("OK") {}
        } message: {
            Text(error ?? "")
        }
    }

    // MARK: Sections

    private var app: some View {
        let device = UIDevice.current.userInterfaceIdiom == .phone ? tr("iPhone", "айфоне") : ProcessInfo.processInfo.isMacCatalystApp ? tr("Mac", "Маке") : tr("iPad", "айпаде")
        let system = Language.systemRussian ? tr("Russian", "русский") : tr("English", "английский")
        return section(tr("App", "Приложение")) {
            picker(tr("Language", "Язык"), id: "appLanguage", now: Language.shared.choice, [
                Option(Language.Choice.system, tr("System", "Как в системе"), tr("As on this \(device), now \(system).", "Как на этом \(device), сейчас \(system).")),
                Option(.english, "English", tr("Only here. The language of answers is set apart, below.", "Только здесь. Язык ответов настраивается отдельно, ниже.")),
                Option(.russian, "Русский", tr("Only here. The language of answers is set apart, below.", "Только здесь. Язык ответов настраивается отдельно, ниже.")),
            ]) { c in
                Haptics.tap()
                Language.shared.pick(c)
                store.sendPushToken() // the pushes' language too
            }
            divider
            says(tr("Version", "Версия"), AppVersion.number, id: "appVersion")
            if store.server?.wantsNewerApp == true {
                divider
                UpdateText(title: Update.appTitle, text: tr("The computer has a newer Hegemon, and this app doesn't show all it can do. ", "На компьютере Hegemon новее, и это приложение показывает не всё, что он умеет. ") + Update.appHow)
                    .padding(.horizontal, 16).padding(.vertical, 13)
                    .accessibilityIdentifier("update.app")
            }
        }
    }

    private func conversations(_ s: ServerSettings) -> some View {
        section(tr("Conversations", "Разговоры")) {
            if s.language != nil {
                choice(tr("Answer language", "Язык ответов"), id: "language", \.language, .language, [
                    Option("user", tr("The one I write in", "На котором пишу"), tr("Agents answer in the language of your messages, in chats and tasks.", "Агенты отвечают на языке ваших сообщений, в чатах и задачах.")),
                    Option("russian", tr("Always Russian", "Всегда русский"), tr("Whatever language you write in, in chats and tasks.", "На каком бы языке вы ни писали, в чатах и задачах.")),
                    Option("english", tr("Always English", "Всегда английский"), tr("Whatever language you write in, in chats and tasks.", "На каком бы языке вы ни писали, в чатах и задачах.")),
                ] + (s.language == "claude" ? [ // means nothing to the others: only where it was picked before
                    Option("claude", tr("As in Claude Code", "Как в Claude Code"), trc("For Claude, what's set for Claude Code on your Mac. The other agents choose for themselves.", "Для Claude то, что задано в Claude Code на Маке. Остальные агенты выбирают сами.")),
                ] : []))
                divider
            }
            if let at = s.compactAt { // a server from before had another setting here
                choice(tr("Compact a project's chat", "Сжимать чат проекта"), id: "compactAt", \.compactAt, .compactAt, compactSizes(at))
                divider
            }
            choice(tr("Work for another project", "Работа для другого проекта"), id: "otherProject", \.otherProject, .otherProject, [
                Option("ask", tr("Ask me", "Спросить"), tr("The agent offers to move it to that project's chat before starting.", "Агент сначала предложит перенести её в чат того проекта.")),
                Option("here", tr("Do it here", "Делать здесь"), tr("The agent does it in the chat where you asked.", "Агент сделает её в том чате, где попросили.")),
            ])
            if let on = s.workTasks {
                divider
                Toggle(isOn: Binding(get: { on }, set: { save(\.workTasks, .workTasks, $0) })) {
                    texts(tr("Work becomes tasks", "Работа становится задачами"), tr("What you ask for in a project's chat is done as a task, in a session of its own. Off: right in the chat.", "То, о чём просите в чате проекта, делается задачей, в своей сессии. Если выключить: прямо в чате."))
                }
                .tint(Theme.accent.opacity(0.7))
                .padding(.horizontal, 16).padding(.vertical, 12)
                .accessibilityIdentifier("settings.workTasks")
            }
            divider
            toggle(tr("Quick replies", "Быстрые ответы"), tr("Buttons with possible answers under an agent's questions.", "Кнопки с вариантами ответа под вопросами агента."), id: "quickReplies", \.quickReplies, .quickReplies)
        }
    }

    /// The agent and the model of new chats, one choice: every model belongs to an agent.
    private func newChats(_ s: ServerSettings) -> some View {
        // Nothing chosen: what the Mac takes then, Claude where there is one.
        let model = s.model.isEmpty ? store.startsOn?.model ?? "" : s.model
        let engine = Engine(model)
        let pick = ModelPick(model, (s.model.isEmpty ? s.effort ?? store.startsOn?.effort : s.effort) ?? "")
        let level = store.models.level(pick).map { " · " + ModelInfo.effortName($0) } ?? ""
        let name = (model.isEmpty ? tr("Default", "По умолчанию") + (store.models.of("")?.note.map { tr(", now \($0)", ", сейчас \($0)") } ?? "")
            : Models.label((model, nil), list: store.models)) + level
        return section(tr("New chats", "Новые чаты")) {
            Button { Haptics.tap(); choosing = true } label: {
                VStack(alignment: .leading, spacing: 3) {
                    HStack(alignment: .firstTextBaseline, spacing: 8) {
                        Text(tr("Agent and model", "Агент и модель")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                        Spacer(minLength: 8)
                        HStack(spacing: 5) {
                            Text(engine.name)
                            Image(systemName: "chevron.right").font(.ui(10.5, .semibold))
                        }
                        .font(.ui(14.5, .medium)).foregroundStyle(Theme.accent)
                        .fixedSize()
                    }
                    Text(name).font(.ui(14.5, .medium)).foregroundStyle(Theme.text)
                    if let why = store.startsOn?.why, let on = store.startsOn?.model {
                        Text(ServerText.show(why) + "." + (on == model ? "" : tr(" New chats start on ", " Новые чаты пока начинаются на ") + (Engine(on) == engine ? Models.label((on, nil), list: store.models) : Engine(on).name) + "."))
                            .foregroundStyle(Theme.attention)
                    }
                    Text(tr("Every new project starts with it, also one made from another chat. Each chat's own is by its message box, and its tasks go on that one.",
                            "С ней начинается каждый новый проект, и созданный из другого чата тоже. У каждого чата своя, рядом с полем ввода, на ней идут и его задачи."))
                    if ModelInfo.isPaid(model) {
                        Text(tr("Paid from your OpenRouter balance, the chats and their tasks.", "Оплачивается с вашего баланса OpenRouter: и чаты, и их задачи."))
                    }
                    if engine == .antigravity { Text(Engine.googleKeeps) }
                }
                .font(.ui(13)).foregroundStyle(Theme.muted)
                .multilineTextAlignment(.leading)
                .fixedSize(horizontal: false, vertical: true)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 16).padding(.vertical, 12)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .sheet(isPresented: $choosing) {
                ModelSheet(store: store, now: pick) { p in
                    if let p { Task { if let e = await store.setStart(p) { error = e } } }
                }
            }
            .accessibilityLabel(tr("Agent and model", "Агент и модель"))
            .accessibilityValue(engine.name + ", " + name)
            .accessibilityIdentifier("settings.model")
        }
    }

    private func notifications(_ s: ServerSettings) -> some View {
        section(tr("Notifications", "Уведомления")) {
            toggle(tr("An agent needs you", "Агент ждёт вас"), tr("It asks something, or stopped unexpectedly.", "Он что-то спрашивает или неожиданно остановился."), id: "pushWaiting", \.pushWaiting, .pushWaiting)
            divider
            toggle(tr("Answers", "Ответы"), tr("The agent is done.", "Агент закончил."), id: "pushAnswers", \.pushAnswers, .pushAnswers)
            divider
            toggle(tr("A task is done", "Задача готова"), tr("Without a sound, with what came of it.", "Без звука, с тем, что получилось."), id: "pushTaskDone", \.pushTaskDone, .pushTaskDone)
            divider
            toggle(tr("A task needs you", "Задача ждёт вас"), tr("With its question. The other tasks go on meanwhile.", "С вопросом. Другие задачи пока идут дальше."), id: "pushTaskBlocked", \.pushTaskBlocked, .pushTaskBlocked)
            divider
            toggle(tr("The tasks stopped", "Задачи остановились"), tr("None of them can go on, and why.", "Ни одна не может идти дальше, и почему."), id: "pushTaskStop", \.pushTaskStop, .pushTaskStop)
            if s.pushAnswers || s.pushWaiting || s.pushTaskDone || s.pushTaskBlocked || s.pushTaskStop {
                divider
                toggle(tr("Show the text", "Показывать текст"), tr("Off: only the chat's name on the lock screen.", "Если выключить: на экране блокировки только имя чата."), id: "pushText", \.pushText, .pushText)
            }
        }
    }

    private var mac: some View {
        section(trc("Mac", "Мак")) {
            HStack(spacing: 12) {
                Text(store.mac?.name ?? "").font(.ui(15.5, .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                Spacer(minLength: 8)
                Text(store.connection == .online ? tr("Connected", "На связи") : store.connection == .connecting ? tr("Connecting", "Подключение") : tr("Offline", "Не в сети"))
                    .font(.ui(14)).foregroundStyle(store.connection == .online ? Theme.green : Theme.muted)
            }
            .padding(.horizontal, 16).frame(minHeight: 50)
            if case .offline(let trouble) = store.connection {
                divider
                OfflineNote(trouble: trouble, name: store.mac?.name ?? "") { again = true }
            }
            if let v = store.server {
                divider
                says(tr("Hegemon's version", "Версия Hegemon"), v.version.flatMap { $0.isEmpty ? nil : $0 } ?? tr("From the sources", "Из исходников"), id: "computerVersion")
                if v.old, store.settings != nil { // without the settings it's said in their place
                    divider
                    UpdateComputerNote(why: tr("The Hegemon there is older than this app, and some things don't work.", "Hegemon там старее этого приложения, и кое-что не работает."))
                        .padding(.horizontal, 16).padding(.vertical, 13)
                }
            }
            divider
            Button { Haptics.tap(); agents = true } label: {
                HStack(spacing: 12) {
                    Text(tr("Agents", "Агенты")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                    Spacer(minLength: 8)
                    Text(store.agentsKnown ? store.agentsWord : "").font(.ui(14)).foregroundStyle(Theme.muted).lineLimit(1)
                    Image(systemName: "chevron.right").font(.ui(12, .semibold)).foregroundStyle(Theme.faint)
                }
                .padding(.horizontal, 16).frame(minHeight: 50)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("settings.agents")
            .sheet(isPresented: $agents) { AgentsSheet().environment(store) }
            divider
            opens(tr("Devices", "Устройства"), tied.map { "\($0.devices.count)" } ?? "", id: "devices") { devices = true }
                .sheet(isPresented: $devices, onDismiss: look) { DevicesSheet().environment(store) }
            divider
            opens(tr("Email", "Почта"), tied.map { $0.account.mail ?? tr("Not signed in", "Не введена") } ?? "", id: "account") { account = true }
                .sheet(isPresented: $account, onDismiss: look) { AccountSheet().environment(store) }
            divider
            Button { confirmForget = true } label: {
                Text(trc("Forget this Mac", "Забыть этот Мак")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.red)
                    .frame(maxWidth: .infinity, minHeight: 50, alignment: .leading)
                    .padding(.horizontal, 16)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("settings.forget")
            .confirmationDialog(trc("Forget this Mac?", "Забыть этот Мак?"), isPresented: $confirmForget, titleVisibility: .visible) {
                Button(tr("Forget", "Забыть"), role: .destructive) {
                    dismiss()
                    guard let id = store.mac?.id else { return }
                    Task { // the panel goes first: with the other computer's screens it was drawn anew for a moment
                        try? await Task.sleep(for: .seconds(0.45))
                        Computers.shared.forget(id)
                    }
                }
            } message: {
                Text(LocalizedStringKey(tr("The chats stay on the computer. To see them here again, connect with a new code: from another device, or from `hegemon pair` on the computer.",
                                           "Чаты останутся на компьютере. Чтобы снова видеть их здесь, подключитесь по новому коду: с другого устройства или из `hegemon pair` на компьютере.")))
            }
        }
        .onAppear {
            look()
            #if DEBUG
            switch UserDefaults.standard.string(forKey: "demoPanel") { // with -demoSettings YES
            case "devices": devices = true
            case "account": account = true
            default: break
            }
            #endif
        }
    }

    private func look() { Task { if let l = try? await store.deviceList() { tied = l } } }

    private func says(_ title: String, _ value: String, id: String) -> some View {
        HStack(spacing: 12) {
            Text(title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
            Spacer(minLength: 8)
            Text(value).font(.ui(14)).foregroundStyle(Theme.muted).lineLimit(1)
        }
        .padding(.horizontal, 16).frame(minHeight: 50)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("settings." + id)
    }

    private func opens(_ title: String, _ now: String, id: String, _ open: @escaping () -> Void) -> some View {
        Button { Haptics.tap(); open() } label: {
            HStack(spacing: 12) {
                Text(title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                Spacer(minLength: 8)
                Text(now).font(.ui(14)).foregroundStyle(Theme.muted).lineLimit(1).truncationMode(.middle)
                Image(systemName: "chevron.right").font(.ui(12, .semibold)).foregroundStyle(Theme.faint)
            }
            .padding(.horizontal, 16).frame(minHeight: 50)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("settings." + id)
    }

    // MARK: Rows

    private struct Option<V: Hashable>: Identifiable {
        let value: V, name: String, note: String
        var id: V { value }
        init(_ value: V, _ name: String, _ note: String) { self.value = value; self.name = name; self.note = note }
    }

    private func compactSizes(_ now: Int) -> [Option<Int?>] {
        let usual = [100_000, 200_000, 400_000]
        let sizes = usual.contains(now) || now == 0 ? usual : (usual + [now]).sorted()
        return sizes.map { n in
            Option(n, tr("From \(n / 1000)k tokens", "От \(n / 1000)k токенов"),
                   tr("Once it's that long, the agent sums it up for itself between answers, while you aren't writing. All of it stays on the screen. Sooner with models that hold less.",
                      "Когда чат дорастёт, агент между ответами сделает себе пересказ, пока вы не пишете. Вся переписка останется на экране. У моделей с меньшей памятью раньше."))
        } + [Option(0, tr("Never", "Никогда"), tr("Only when you press Compact in the chat, or when the model has no room left.", "Только когда вы нажмёте «Сжать» в чате или когда у модели кончится место."))]
    }

    private func section(_ title: String, @ViewBuilder _ rows: () -> some View) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            Text(title).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted).padding(.leading, 16)
            VStack(spacing: 0) { rows() }
                .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
        }
    }

    private var divider: some View {
        Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 16)
    }

    private func texts(_ title: String, _ note: String) -> some View {
        VStack(alignment: .leading, spacing: 3) {
            Text(title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
            Text(note).font(.ui(13)).foregroundStyle(Theme.muted)
        }
        .multilineTextAlignment(.leading)
        .fixedSize(horizontal: false, vertical: true)
    }

    /// The setting, what the chosen value means under it, and the value, which opens the others.
    private func choice<V: Hashable>(_ title: String, id: String, _ key: WritableKeyPath<ServerSettings, V>,
                                     _ name: ServerSettings.CodingKeys, _ options: [Option<V>]) -> some View {
        picker(title, id: id, now: store.settings?[keyPath: key], options) { save(key, name, $0) }
    }

    private func picker<V: Hashable>(_ title: String, id: String, now: V?, _ options: [Option<V>], _ set: @escaping (V) -> Void) -> some View {
        let chosen = options.first { $0.value == now }
        return Menu {
            ForEach(options) { o in
                Toggle(o.name, isOn: Binding(get: { o.value == now }, set: { _ in set(o.value) }))
            }
        } label: {
            VStack(alignment: .leading, spacing: 3) {
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    Text(title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                    Spacer(minLength: 8)
                    HStack(spacing: 5) {
                        Text(chosen?.name ?? "")
                        Image(systemName: "chevron.up.chevron.down").font(.ui(10.5, .semibold))
                    }
                    .font(.ui(14.5, .medium)).foregroundStyle(Theme.accent)
                    .fixedSize()
                }
                Text(chosen?.note ?? "").font(.ui(13)).foregroundStyle(Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .multilineTextAlignment(.leading)
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 16).padding(.vertical, 12)
            .contentShape(Rectangle())
        }
        .menuOrder(.fixed)
        .buttonStyle(.plain)
        .accessibilityLabel(title)
        .accessibilityValue(chosen?.name ?? "")
        .accessibilityIdentifier("settings." + id)
    }

    private func toggle(_ title: String, _ note: String, id: String, _ key: WritableKeyPath<ServerSettings, Bool>,
                        _ name: ServerSettings.CodingKeys) -> some View {
        Toggle(isOn: Binding(get: { store.settings?[keyPath: key] ?? true }, set: { save(key, name, $0) })) {
            texts(title, note)
        }
        .tint(Theme.accent.opacity(0.7))
        .padding(.horizontal, 16).padding(.vertical, 12)
        .accessibilityIdentifier("settings." + id)
    }

    private func save<V: Equatable>(_ key: WritableKeyPath<ServerSettings, V>, _ name: ServerSettings.CodingKeys, _ value: V) {
        Haptics.tap()
        Task { if let e = await store.set(key, name, value) { error = e } }
    }
}
