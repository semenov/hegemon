import SwiftUI

/// The chat's session at a glance: how full the context is, the subscription's limits, and
/// what to do when the context fills up.
struct SessionSheet: View {
    enum Action { case search, compact, reset, delete, archive(Bool), pin(Bool), rename(String) }
    /// On the phone the name opens the session, the limit ring the limits; the Mac's pill both.
    enum Part: Identifiable { case all, session, limits; var id: Self { self } }

    let chat: ChatModel
    var part = Part.all
    let act: (Action) -> Void
    @Environment(AppStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    @State private var height: CGFloat = 420
    @State private var confirmReset = false
    @State private var confirmDelete = false
    /// The folder deleting would move to the Trash, asked from the Mac before confirming.
    @State private var folder: FolderInfo?
    @State private var askingFolder = false
    @State private var renaming = false
    /// The panel of models, from the Model row.
    @State private var choosing = false
    @State private var secrets = false
    @State private var projectName = ""

    var body: some View {
        VStack(alignment: .leading, spacing: 22) {
            // Named after the chat it opens from; no model in the title (the user asked): it has a row below.
            VStack(alignment: .leading, spacing: 6) {
                Text(part != .limits ? chat.meta.name : chat.meta.engine == .openCode ? tr("OpenCode Go usage", "Лимиты OpenCode Go") : chat.meta.engine == .codex ? tr("Codex usage", "Лимиты Codex") : chat.meta.engine == .antigravity ? tr("Antigravity usage", "Лимиты Antigravity") : tr("Claude usage", "Лимиты Claude"))
                    .font(.ui(20, .semibold)).foregroundStyle(Theme.text)
                    .lineLimit(1)
                    .besideCross()
                // What the project is (describe.go), as the list shows it.
                if part != .limits, chat.meta.isPlanning {
                    HStack(spacing: 5) {
                        PlanningMark(size: 13)
                        Text(ChatMeta.planningOf).font(.ui(14, .medium)).foregroundStyle(Theme.violet)
                    }
                    Text(ChatMeta.planningAbout).font(.ui(14)).foregroundStyle(Theme.muted)
                        .fixedSize(horizontal: false, vertical: true)
                } else if part != .limits, chat.meta.isTopic {
                    if let from = chat.meta.topicOf { TopicFrom(project: from, size: 14) }
                } else if part != .limits,
                   let d = store.projects.first(where: { $0.name == chat.meta.project })?.about, !d.isEmpty {
                    Text(d).font(.ui(14)).foregroundStyle(Theme.muted)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }

            if part != .limits, !chat.meta.isPlanning, !chat.meta.isTopic {
                FolderTrouble(project: chat.meta.project)
                AroundCard(project: chat.meta.project, say: { text in
                    dismiss()
                    chat.send(text, images: [])
                }, brief: true)
            }

            if part != .limits, chat.state.busy, !chat.state.works { OwnTurn(chat: chat) }

            if part != .limits, let tasks = chat.state.background, !tasks.isEmpty {
                BackgroundTasks(tasks: tasks, chat: chat)
            }

            VStack(spacing: 18) {
                if part != .limits {
                    Meter(title: tr("Context", "Контекст"), value: contextValue, fraction: chat.meta.contextUsed,
                          note: chat.meta.contextTokens.map { ContextLevel(tokens: $0).note } ?? tr("Known after \(chat.meta.agent)'s next answer", "Станет известно после следующего ответа \(chat.meta.agent)"),
                          tint: ContextLevel(tokens: chat.meta.contextTokens ?? 0).color,
                          marks: chat.meta.contextWindow.map { w in [100_000, 250_000, 500_000].map { Double($0) / Double(w) } } ?? [])
                    SessionCost(meta: chat.meta)
                }
                if part != .session {
                    LimitBars(pool: chat.meta.limitPool)
                }
            }

            if part != .limits {
                // What to do with the conversation: rows that say what each does (instead of a
                // paragraph under buttons).
                VStack(spacing: 0) {
                    // The bar's name leads here, and under it are the agent and the model: this changes them.
                    Button { Haptics.tap(); choosing = true } label: {
                        rowLabel(tr("Model", "Модель"), icon: "cpu", color: Theme.text,
                                 note: chat.meta.engine.name + " · " + chat.modelAndLevel, opens: true)
                    }
                    .buttonStyle(.plain)
                    .panel(isPresented: $choosing, width: 580, closes: false) { chat.modelSheet(store) }
                    .accessibilityIdentifier("session.model")
                    divider
                    if store.server?.can("chat_search") == true {
                        row(tr("Search", "Поиск"), icon: "magnifyingglass", color: Theme.text, note: tr("In this whole chat, old messages too", "По всему чату, и по старым сообщениям")) { act(.search) }
                            .accessibilityIdentifier("session.search")
                        divider
                    }
                    if store.keepsSecrets {
                        row(SecretsSheet.title, icon: "key", color: Theme.text, note: tr("Tokens and passwords for the agents", "Токены и пароли для агентов")) { secrets = true }
                            .accessibilityIdentifier("session.secrets")
                            .panel(isPresented: $secrets) { SecretsSheet(project: chat.meta.project.isEmpty ? nil : chat.meta.project, topic: chat.meta.isTopic).environment(store) }
                        divider
                    }
                    row(tr("Compact", "Сжать"), icon: "arrow.down.right.and.arrow.up.left", color: Theme.text,
                        note: chat.state.busy ? tr("Sums up the conversation once \(chat.meta.agent) is done", "Перескажет разговор, когда \(chat.meta.agent) закончит") : tr("Sums up the conversation so far", "Перескажет разговор до этого места")) {
                        act(.compact)
                    }
                    .accessibilityIdentifier("session.compact")
                    divider
                    row(tr("Start fresh", "Начать заново"), icon: "arrow.counterclockwise", color: Theme.red,
                        note: chat.state.busy ? tr("Once \(chat.meta.agent) stops", "Когда \(chat.meta.agent) остановится") : tr("A new conversation, the history stays", "Новый разговор, история останется")) {
                        confirmReset = true
                    }
                    .disabled(chat.state.busy)
                    .opacity(chat.state.busy ? 0.4 : 1)
                    .accessibilityIdentifier("session.reset")
                    .asks(tr("Start a new conversation?", "Начать новый разговор?"), $confirmReset, yes: tr("Start fresh", "Начать заново"),
                          note: trc("\(chat.meta.agent) forgets what was said here. The history stays, and the old conversation is kept on the Mac.", "\(chat.meta.agent) забудет всё, что здесь было сказано. История останется, прежний разговор сохранится на Маке.")) { act(.reset) }
                    if !chat.meta.project.isEmpty {
                        divider
                        row(tr("Rename", "Переименовать"), icon: "pencil", color: Theme.text,
                            note: chat.meta.isTopic ? tr("Its title in the list", "Название в списке") : chat.state.busy ? tr("Once \(chat.meta.agent) stops", "Когда \(chat.meta.agent) остановится")
                                : connected ? tr("Only in Lunokod, not the folder", "Только в Lunokod, не саму папку") : tr("Its folder too; the conversation goes on", "Вместе с папкой; разговор продолжится")) {
                            projectName = chat.meta.isTopic ? chat.meta.name : chat.meta.project
                            renaming = true
                        }
                        .disabled(chat.state.busy && !chat.meta.isTopic)
                        .opacity(chat.state.busy && !chat.meta.isTopic ? 0.4 : 1)
                        .accessibilityIdentifier("session.rename")
                    }
                }
                .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))

                // Archive hides it under "Archived" at the end of the list (a message brings it
                // back); Delete moves its folder to the Mac's Trash too (the user asked).
                if chat.meta.isTopic {
                    Button { confirmDelete = true } label: {
                        Label(tr("Delete", "Удалить"), systemImage: "trash").font(.ui(14, .medium)).foregroundStyle(Theme.muted)
                            .frame(maxWidth: .infinity).frame(height: 36).contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .disabled(chat.state.busy)
                    .opacity(chat.state.busy ? 0.4 : 1)
                    .accessibilityIdentifier("session.delete")
                    .asks(TopicRows.deleteTitle(chat.meta.name), $confirmDelete, yes: tr("Delete", "Удалить"), note: TopicRows.deleteNote) { act(.delete) }
                } else if !chat.meta.isPlanning { // that one always stays
                    HStack(spacing: 0) {
                        let pinned = chat.meta.pinned == true
                        Button {
                            act(.pin(!pinned))
                        } label: {
                            Label(pinned ? tr("Unpin", "Открепить") : tr("Pin", "Закрепить"), systemImage: pinned ? "pin.slash" : "pin")
                                .font(.ui(14, .medium)).lineLimit(1).minimumScaleFactor(0.75).padding(.horizontal, 6)
                                .foregroundStyle(Theme.muted)
                                .frame(maxWidth: .infinity)
                                .frame(height: 36)
                        }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("session.pin")
                        Rectangle().fill(Theme.line).frame(width: 1, height: 18)
                        let archived = chat.meta.archived == true
                        Button {
                            act(.archive(!archived))
                        } label: {
                            Label(archived ? tr("Unarchive", "Вернуть из архива") : tr("Archive", "В архив"), systemImage: archived ? "tray.and.arrow.up" : "archivebox")
                                .font(.ui(14, .medium)).lineLimit(1).minimumScaleFactor(0.75).padding(.horizontal, 6)
                                .foregroundStyle(Theme.muted)
                                .frame(maxWidth: .infinity)
                                .frame(height: 36)
                        }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier("session.archive")
                        Rectangle().fill(Theme.line).frame(width: 1, height: 18)
                        Button {
                            askingFolder = true
                            Task {
                                folder = await store.folder(chat.id)
                                askingFolder = false
                                confirmDelete = true
                            }
                        } label: {
                            HStack(spacing: 6) {
                                if askingFolder { ProgressView().controlSize(.mini).tint(Theme.muted) }
                                Label(connected ? tr("Remove", "Убрать") : tr("Delete", "Удалить"), systemImage: connected ? "minus.circle" : "trash")
                            }
                            .font(.ui(14, .medium)).lineLimit(1).minimumScaleFactor(0.75).padding(.horizontal, 6)
                            .foregroundStyle(Theme.muted)
                            .frame(maxWidth: .infinity)
                            .frame(height: 36)
                        }
                        .buttonStyle(.plain)
                        .disabled(askingFolder || chat.state.busy)
                        .opacity(chat.state.busy ? 0.4 : 1)
                        .accessibilityIdentifier("session.delete")
                        .asks(Self.deleteTitle(folder, chat.meta.name), $confirmDelete, yes: Self.deleteWord(folder), note: Self.deleteNote(folder, chat: true)) { act(.delete) }
                    }
                }
            }
        }
        .padding(.horizontal, 22)
        .padding(.top, 26)
        .padding(.bottom, 12)
        .asksRepos(chat.meta.isPlanning || chat.meta.isTopic ? "" : chat.meta.project)
        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
        .frame(maxHeight: .infinity, alignment: .top)
        .panelLook([.height(height)])
        .alert(tr("Rename", "Переименовать"), isPresented: $renaming) {
            TextField("name", text: $projectName)
                .textInputAutocapitalization(chat.meta.isTopic ? .sentences : .never)
                .autocorrectionDisabled(!chat.meta.isTopic)
            Button(tr("Rename", "Переименовать")) { act(.rename(chat.meta.isTopic ? projectName : connected ? ProjectName.free(projectName) : ProjectName.slug(projectName))) }
                .disabled(chat.meta.isTopic ? projectName.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty : !(connected ? ProjectName.validFree(projectName) : ProjectName.valid(ProjectName.slug(projectName))))
            Button(tr("Cancel", "Отмена"), role: .cancel) {}
        } message: {
            Text(chat.meta.isTopic ? "" : connected ? tr("Only the name in Lunokod changes. The folder keeps its own and stays where it is.", "Поменяется только имя в Lunokod. Папка останется со своим именем и на своём месте.")
                 : tr("The folder in your projects gets the new name, and \(chat.meta.agent) goes on with the conversation there.",
                    "Папка среди ваших проектов получит новое имя, и \(chat.meta.agent) продолжит разговор там."))
        }
    }

    /// The chat's project lies outside the projects' folder.
    private var connected: Bool { store.projects.first { $0.name == chat.meta.project }?.connected == true }

    static func deleteTitle(_ f: FolderInfo?, _ name: String) -> String {
        f?.connected == true ? tr("Remove “\(name)” from Lunokod?", "Убрать «\(name)» из Lunokod?") : tr("Delete \(name)?", "Удалить \(name)?")
    }
    static func deleteWord(_ f: FolderInfo?) -> String {
        f?.connected == true ? tr("Remove from the list", "Убрать из списка") : f?.exists == true && f?.deletable == true ? trashWord(f) : tr("Delete", "Удалить")
    }
    static func trashWord(_ f: FolderInfo?) -> String { f?.trash == nil ? tr("Move to Trash", "В Корзину") : tr("Delete", "Удалить") }

    /// What deleting does, from what the Mac says about the folder: where it goes, how big it
    /// is, and what only exists there (changes git hasn't committed or pushed).
    static func deleteNote(_ f: FolderInfo?, chat: Bool) -> String {
        let leaves = chat ? tr("The chat leaves the list.", "Чат уйдёт из списка.") : tr("The project leaves the list.", "Проект уйдёт из списка.")
        guard let f else { return leaves + trc(" Couldn't ask the Mac about its folder, so it stays.", " Узнать у Мака о папке не удалось, поэтому она останется.") }
        if f.connected == true {
            return (f.exists ? tr("The folder \(f.path) stays where it is with everything in it. ", "Папка \(f.path) останется на месте со всем, что в ней есть. ")
                    : tr("The folder \(f.path) isn't there any more. ", "Папки \(f.path) уже нет. "))
                + (chat ? tr("The project's chat and tasks leave the app.", "Из приложения уйдут чат и задачи проекта.") : leaves)
        }
        guard f.exists else { return leaves + tr(" Its folder, \(f.path), is gone already.", " Его папки \(f.path) уже нет.") }
        guard f.deletable else { return leaves + tr(" Its folder, \(f.path), isn't its own and stays.", " Папка \(f.path) не только его, поэтому останется.") }
        var s = "\(f.path)"
        if f.bytes > 0 { s += " (" + Int64(f.bytes).formatted(.byteCount(style: .file).locale(Language.shared.locale)) + ")" }
        if let t = f.trash {
            s += tr(" moves to \(t) on that computer, and stays there until somebody deletes it. ", " переедет в \(t) на том же компьютере и останется там, пока её не удалят. ") + leaves
        } else if Computer.shared.linux {
            s += tr(" goes to the computer's Trash, from where it can be restored until the Trash is emptied. ", " отправится в Корзину компьютера: пока её не очистили, папку можно вернуть. ") + leaves
        } else {
            // One with no chat isn't among the deleted ones: only the Finder brings it back.
            s += (chat ? tr(" goes to the Mac's Trash. Until the Trash is emptied, all of it can be brought back: Settings, “Deleted chats”. ", " отправится в Корзину Мака. Пока её не очистили, всё можно вернуть: «Настройки», «Удалённые чаты». ")
                : tr(" goes to the Mac's Trash, where Put Back restores it until the Trash is emptied. ", " отправится в Корзину Мака: пока её не очистили, папку вернёт «Возвратить на место». ")) + leaves
        }
        var lost: [String] = []
        if f.changed > 0 { lost.append(tr(f.changed == 1 ? "1 uncommitted change" : "\(f.changed) uncommitted changes", many(f.changed, "незакоммиченное изменение", "незакоммиченных изменения", "незакоммиченных изменений"))) }
        if f.noRemote == true { lost.append(tr("no copy on a server, its whole history is only here", "нет копии на сервере, вся история только здесь")) }
        else if f.unpushed > 0 { lost.append(tr(f.unpushed == 1 ? "1 commit not pushed anywhere" : "\(f.unpushed) commits not pushed anywhere", many(f.unpushed, "коммит", "коммита", "коммитов") + ", которых больше нигде нет")) }
        for r in f.repos ?? [] {
            var only: [String] = []
            if let n = r.changed, n > 0 { only.append(tr("\(n) uncommitted", "не закоммичено \(n)")) }
            if let n = r.unpushed, n > 0 { only.append(tr(n == 1 ? "1 commit on no server" : "\(n) commits on no server", "нет на сервере: " + many(n, "коммит", "коммита", "коммитов"))) }
            if !only.isEmpty { lost.append(tr("in \(r.name) ", "в \(r.name) ") + only.joined(separator: tr(" and ", " и "))) }
        }
        let all = lost.joined(separator: ", ")
        if !lost.isEmpty { s += "\n\n" + tr("The git repo has \(all).", "В репозитории git: \(all).") }
        return s
    }

    private var contextValue: String {
        guard let t = chat.meta.contextTokens, t > 0 else { return "—" }
        guard let w = chat.meta.contextWindow, w > 0 else { return ChatView.tokens(t) + tr(" tokens", " токенов") }
        return ChatView.tokens(t) + tr(" of ", " из ") + ChatView.tokens(w)
    }

    private var divider: some View {
        Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 56)
    }

    private func row(_ title: String, icon: String, color: Color, note: String, _ run: @escaping () -> Void) -> some View {
        Button {
            Haptics.tap()
            run()
        } label: {
            rowLabel(title, icon: icon, color: color, note: note)
        }
        .buttonStyle(.plain)
    }

    private func rowLabel(_ title: String, icon: String, color: Color, note: String, opens: Bool = false) -> some View {
        HStack(spacing: 14) {
            Image(systemName: icon)
                .font(.ui(16, .semibold))
                .foregroundStyle(color)
                .frame(width: 26)
            VStack(alignment: .leading, spacing: 2) {
                Text(title).font(.ui(15.5, .semibold)).foregroundStyle(color)
                Text(note).font(.ui(12.5)).foregroundStyle(Theme.muted)
            }
            Spacer(minLength: 0)
            if opens { Image(systemName: "chevron.up.chevron.down").font(.ui(12, .semibold)).foregroundStyle(Theme.muted) }
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 12)
        .contentShape(Rectangle())
    }

    /// "Monday at 03:00"; a date when it's further than that weekday.
    static func day(_ d: Date, now: Date) -> String {
        Language.shared.dates(d.timeIntervalSince(now) < 6 * 86400 ? "EEEEjmm" : "dMMMMjmm").string(from: d)
    }

    static func inTime(_ d: Date) -> String {
        let m = Int(d.timeIntervalSinceNow / 60)
        guard m > 0 else { return "" }
        return m < 60 ? tr(" · in \(m) min", " · через \(m) мин") : tr(" · in \(m / 60) h \(m % 60) min", " · через \(m / 60) ч \(m % 60) мин")
    }

}

/// What the current session has cost, in the session panel: since the last Start fresh, through
/// compacts (the user asked). Claude's is at API prices (the subscription pays), OpenCode's real.
struct SessionCost: View {
    let meta: ChatMeta

    static func money(_ v: Double) -> String {
        v >= 0.01 || v == 0 ? String(format: "$%.2f", v) : String(format: "$%.4f", v)
    }

    static func answers(_ n: Int) -> String { tr(n == 1 ? "1 answer" : "\(n) answers", many(n, "ответ", "ответа", "ответов")) }

    var body: some View {
        let openCode = meta.engine == .openCode
        VStack(alignment: .leading, spacing: 6) {
            HStack(alignment: .firstTextBaseline) {
                Text(tr("This conversation", "Этот разговор")).font(.ui(15, .medium)).foregroundStyle(Theme.text)
                Spacer()
                if meta.engine != .codex, meta.engine != .antigravity, !openCode, let paid = meta.sessionCost, paid > 0 { // they name no price
                    Text("≈ " + Self.money(paid))
                        .font(.ui(15, .semibold).monospacedDigit()).foregroundStyle(Theme.text)
                }
            }
            Text(note(openCode: openCode)).font(.ui(12.5)).foregroundStyle(Theme.faint)
                .fixedSize(horizontal: false, vertical: true)
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("session.cost")
    }

    /// On the subscription; money went to OpenRouter's models, until Dec 31.
    private var go: String {
        let paid = meta.sessionCost ?? 0
        return tr("your OpenCode Go plan covers it", "входит в подписку OpenCode Go")
            + (paid >= 0.00005 ? tr(", and \(Self.money(paid)) was paid on OpenRouter", ", ещё \(Self.money(paid)) оплачено в OpenRouter") : "")
    }

    private func note(openCode: Bool) -> String {
        var parts = [Self.answers(meta.sessionTurns ?? 0)]
        if let s = meta.sessionSince {
            let d = Date(timeIntervalSince1970: s)
            let cal = Calendar.current
            let day = cal.isDateInToday(d) ? "" : (cal.isDateInYesterday(d) ? tr("yesterday", "вчера") : TimeStamp.day(d)) + ", "
            parts.append(tr("since ", "начало: ") + ([.english, .german].contains(Language.shared.tongue) ? day : day.lowercasedFirst) + TimeStamp.clock(d))
        }
        parts.append(meta.engine == .codex ? tr("your ChatGPT plan covers it", "входит в вашу подписку ChatGPT") : meta.engine == .antigravity ? tr("your Google account covers it", "входит в ваш аккаунт Google") : openCode ? go : (meta.sessionCost ?? 0) <= 0 ? tr("your plan covers it", "входит в вашу подписку") : tr("at API prices, your plan covers it", "по ценам API, входит в вашу подписку"))
        return parts.joined(separator: " · ")
    }
}

/// The chat menu's button: three dots in a ring that fills as the context does. Violet, pink
/// when it is nearly full.
/// How heavy the context is, by its size in tokens rather than its share of the window: every
/// step of an answer reads the whole context again (from the cache, at a twentieth of the
/// input price on Opus 5.5), so a step at 400k uses about eight times as much of the limits as
/// one at 50k, whatever the window. A long context also makes Claude less sharp.
enum ContextLevel: Int, Comparable {
    case light, medium, heavy, huge

    init(tokens: Int) {
        switch tokens {
        case ..<100_000: self = .light
        case ..<250_000: self = .medium
        case ..<500_000: self = .heavy
        default: self = .huge
        }
    }

    static func < (a: Self, b: Self) -> Bool { a.rawValue < b.rawValue }

    var color: Color {
        switch self {
        case .light: Theme.green
        case .medium: Theme.link
        case .heavy: Theme.yellow
        case .huge: Theme.red
        }
    }

    var note: String {
        switch self {
        case .light: tr("Light: each step is cheap", "Лёгкий: каждый шаг стоит мало")
        case .medium: tr("Medium: each step reads it all again, so costs more of your limits", "Средний: каждый шаг перечитывает всё заново и тратит больше лимита")
        case .heavy: tr("Heavy: steps eat into your limits fast. Compact soon", "Тяжёлый: шаги быстро съедают лимит. Скоро пора сжать")
        case .huge: tr("Very heavy: each step costs several times more. Compact or start fresh", "Очень тяжёлый: каждый шаг стоит в разы больше. Сожмите или начните заново")
        }
    }
}

/// What went wrong with an action from the session panel, for an alert.
struct ActionError: Equatable {
    var title: String
    var message: String
}

extension String {
    var lowercasedFirst: String { prefix(1).lowercased() + dropFirst() }
}

/// The agent's own turn: the chat and its field say nothing of it, so what it does, and Stop, are here.
private struct OwnTurn: View {
    let chat: ChatModel

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text(tr("Busy by itself: news of the tasks, a command that has ended", "Занят сам: новости задач, закончилась команда"))
                .font(.ui(13)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
            HStack(spacing: 12) {
                WorkingLine(state: chat.state)
                Button { chat.interrupt() } label: {
                    Label(tr("Stop", "Остановить"), systemImage: "stop.fill").font(.ui(14, .medium)).foregroundStyle(Theme.text)
                        .padding(.horizontal, 14).frame(height: 36).background(Theme.surface, in: Capsule())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("session.stop")
            }
        }
        .padding(14)
        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
    }
}
