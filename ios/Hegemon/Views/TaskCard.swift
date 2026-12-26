import SwiftUI

/// A task's card, the same everywhere it shows: all projects' list, a project's, the chat (the user,
/// Dec 23: "it should all look alike"). Of three they picked this: a colored edge for the state, the
/// title and the text on top, to scan; state, time and ID on a quiet line below. No play button: it
/// pushed the text aside and said nothing to them; tasks mostly start by themselves.
struct TaskCard: View {
    let task: Todo
    /// Over the title, where tasks of several projects are together.
    var project: String?
    /// It can be dragged to its place: a grip at the end of the last line, so nothing moves for it.
    var grip = false
    /// A limit is waited out in the middle of it.
    var later = false
    /// Instead of its state: a card in the chat of a task no longer in the list.
    var gone: String?
    /// Where a search found it, instead of the detail below the title.
    var found: String?
    /// How many others its session does now, where they aren't one card with it.
    var more = 0

    var body: some View {
        #if DEBUG
        let _ = Frames.note("card")
        #endif
        VStack(alignment: .leading, spacing: 4) {
            if let project {
                Text(project).font(.ui(13, .semibold)).foregroundStyle(Theme.violet).lineLimit(1)
            }
            if let title = task.title {
                LinkedText(title, size: 16, weight: .semibold, links: false).foregroundStyle(task.status == .cancelled ? Theme.muted : Theme.text).lineLimit(2)
                    .accessibilityIdentifier("task.title")
            } else if !task.text.isEmpty {
                LinkedText(task.plainText, size: 16, weight: .medium, links: false).foregroundStyle(task.status == .cancelled ? Theme.muted : Theme.text).lineLimit(3)
            }
            if let d = detail {
                line(d).foregroundStyle(task.status == .needsYou ? Theme.attention : Theme.muted)
                    .lineLimit(task.status == .needsYou ? 2 : 1)
                    .accessibilityIdentifier(task.status == .needsYou ? "task.skipped" : "task.detail")
            }
            if gone == nil, task.status == .new, let p = task.place {
                // The order is one for the user and the agent: whose doing it is, is seen where it's looked at.
                (Text("\(Image(systemName: "arrow.up.arrow.down")) ").font(.ui(11.5, .medium)) + Text([Todo.moved(by: p.by, to: p.to), MD.plain(p.why ?? "")].filter { !$0.isEmpty }.joined(separator: ": ")))
                    .font(.ui(13.5)).foregroundStyle(Theme.muted).lineLimit(2)
                    .accessibilityIdentifier("task.moved")
            }
            if gone == nil { BackgroundNote(task: task); LineNote(task: task) }
            TaskMeta(task: task, later: later, gone: gone, grip: grip, clip: true, more: more).padding(.top, 3)
        }
        .multilineTextAlignment(.leading)
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.leading, 18).padding(.trailing, 14).padding(.vertical, 12)
        .background(alignment: .leading) { tint.frame(width: 4) }
        // Flat: the state's color is in the edge and the badge only (the user, Dec 24: no gradients).
        .background(Theme.raised)
        .clipShape(.rect(cornerRadius: 18, style: .continuous))
        .contentShape(Rectangle())
        // Lifted to be moved, the row is drawn by this shape: without it, the whole width, black.
        .contentShape(.dragPreview, .rect(cornerRadius: 18, style: .continuous))
    }

    private var tint: Color { gone == nil ? task.edge : Theme.faint }

    /// The one thing that matters now, and what it is: these are the agent's words, never the task's text in their place
    /// (the user, Dec 25). One not begun has its title and its state.
    private var detail: (name: String?, text: String)? {
        if let found { return (nil, MD.plain(found)) }
        if let e = Engine(signedOut: task.skipped) { return (nil, e.signedOutWords) }
        if let why = task.skippedWords {
            return task.failed == true ? (nil, MD.plain(why)) : (tr("Question", "Вопрос"), MD.plain(QuickReplies.question(why)?.question ?? why))
        }
        if task.status == .cancelled { return task.reason.map { (tr("Why", "Почему"), MD.plain($0)) } }
        if let l = task.lost, task.status == .new { return (nil, tr("Continues the cancelled \(l.key)", "Продолжала отменённую \(l.key)")) }
        if let r = task.result, !r.isEmpty { return (tr("Result", "Результат"), MD.plain(r)) }
        if task.status == .new, let a = task.asker { return (tr("\(a.project) asks", "\(a.project) спрашивает"), MD.plain(a.asks ?? "")) }
        if task.isParked, let w = task.waitsFor { return (nil, w) }
        if task.toMerge { return (nil, task.mergeWords) }
        if task.status == .running, let s = task.steps?.last { return (tr("Now", "Сейчас"), MD.plain(s.text)) }
        return nil
    }

    private func line(_ d: (name: String?, text: String)) -> Text {
        let name = d.name.map { Text($0 + ": ").font(.ui(14, .semibold)) } ?? Text("")
        let words = TaskKey.ranges(in: d.text).isEmpty ? Text(d.text) : TaskKey.text(AttributedString(d.text), size: 14, links: false)
        return Text("\(name)\(words.font(.ui(14)))")
    }
}

/// A task's last line: its state as a colored badge, then quietly when, and its ID at the end.
struct TaskMeta: View {
    let task: Todo
    var later = false
    var gone: String?
    var grip = false
    /// A paperclip if something is attached, an eye if it changes no files; the page says it in words.
    var clip = false
    /// How many others its session does now.
    var more = 0
    /// On the task's page a tap on the number copies it; on a card it opens the task, as all of the card.
    var copies = false
    /// Of several done in one session (`SharedCard`): it leads there, in the number's place.
    var toSession = false

    var body: some View {
        if task.status == .running, gone == nil {
            TimelineView(.everyMinute) { _ in content } // the time goes on, also while nothing comes from the Mac
        } else {
            content
        }
    }

    @ViewBuilder private var content: some View {
        if let waiting {
            // What it waits for is there whole ("answered, goe…", the user's screenshot of Dec 24): without the
            // time if there's no room for both, else on a line of its own.
            ViewThatFits(in: .horizontal) {
                line(rest)
                line(waiting)
                VStack(alignment: .leading, spacing: 5) {
                    Text(waiting).font(.ui(13)).foregroundStyle(Theme.faint)
                    line(when)
                }
            }
        } else if let forecast {
            // On an iPhone there's no room beside the badge and the number.
            ViewThatFits(in: .horizontal) {
                line(forecast)
                VStack(alignment: .leading, spacing: 5) {
                    Text(forecast).font(.ui(13)).foregroundStyle(Theme.faint).lineLimit(1)
                    line("")
                }
            }
        } else {
            line(rest)
        }
    }

    /// "7m · usually 5–20m": how long it has been worked on, and what's usual in its project.
    private var forecast: String? {
        guard task.status == .running, gone == nil, let u = task.usual, u.count == 2, let began = task.began else { return nil }
        let usual = tr("usually \(TaskSpan.range(u[0], u[1]))", "обычно \(TaskSpan.range(u[0], u[1]))")
        let ms = Self.since(began)
        return ms < 60000 ? usual : TaskSpan.short(ms) + " · " + usual
    }

    private static func since(_ ms: Double) -> Double { Date().timeIntervalSince1970 * 1000 - ms }

    private func line(_ rest: String) -> some View {
        HStack(spacing: 5) {
            badge
            if !rest.isEmpty { Text(rest).foregroundStyle(Theme.faint) }
            if task.engine != .claude, gone == nil {
                ViewThatFits(in: .horizontal) {
                    Text(task.agentAndMoney)
                    if let m = task.money { Text(m).fixedSize() } else { Text(task.agent) }
                }
                .foregroundStyle(Theme.muted)
                    .padding(.leading, 3)
                    .accessibilityElement(children: .ignore)
                    .accessibilityAddTraits(.isStaticText)
                    .accessibilityLabel(task.agentAndMoney)
                    .accessibilityIdentifier("task.engine")
            }
            if clip, task.readonly == true, gone == nil {
                Image(systemName: "eye").font(.ui(12, .medium)).foregroundStyle(Theme.faint)
                    .padding(.leading, 3)
                    .accessibilityLabel(Todo.readOnlyName)
                    .accessibilityIdentifier("task.readonly")
            }
            if clip, let a = task.attached { paperclip(a) }
            if gone == nil, task.status == .running, more > 0 { together(more) }
            Spacer(minLength: 8)
            if let k = task.key {
                Group {
                    if copies { CopiedKey(key: k) } else { TaskKey.label(k, size: 12.75).fixedSize() }
                }
                .accessibilityLabel(k)
                .accessibilityIdentifier("task.key")
            }
            if toSession {
                HStack(spacing: 5) {
                    Text(tr("Session", "Сессия"))
                    Image(systemName: "chevron.right").font(.ui(11, .semibold))
                }
                .foregroundStyle(Theme.muted).fixedSize()
            }
            if grip {
                // Press and hold, then drag: the list's own move. Nothing showed it could be done.
                Image(systemName: "line.3.horizontal").font(.ui(13, .medium)).foregroundStyle(Theme.faint)
                    .padding(.leading, 5)
                    .accessibilityHidden(true)
            }
        }
        .font(.ui(13)).lineLimit(1)
    }

    /// Something is attached; what, its page says. A picture here pushed the text and the ID aside
    /// and couldn't be made out (the user, Dec 24).
    private func paperclip(_ what: String) -> some View {
        HStack(spacing: 2) {
            Image(systemName: "paperclip").font(.ui(12, .medium))
            if task.attachments > 1 { Text("\(task.attachments)") }
        }
        .foregroundStyle(Theme.faint)
        .padding(.leading, 3)
        .fixedSize()
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(tr("Attached: \(what)", "Прикреплено: \(what)"))
        .accessibilityIdentifier("task.attached")
    }

    /// Its session does others too.
    private func together(_ n: Int) -> some View {
        HStack(spacing: 3) {
            Image(systemName: "square.stack").font(.ui(12, .medium))
            Text("+\(n)")
        }
        .foregroundStyle(Theme.faint)
        .padding(.leading, 3)
        .fixedSize()
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(tr("In one session with \(n) more", "В одной сессии, ещё \(n)"))
        .accessibilityIdentifier("task.with")
    }

    private var badge: some View {
        let color = gone == nil ? task.status.color : Theme.muted
        return HStack(spacing: 4) {
            if gone == nil { Image(systemName: task.isParked || task.toMerge || task.waitsForRun ? "hourglass" : task.status.icon).font(.ui(10.5, .semibold)).accessibilityHidden(true) }
            Text(gone ?? task.stateName(later: later)).font(.ui(12.5, .semibold)).accessibilityIdentifier("task.state")
        }
        .foregroundStyle(color)
        .padding(.horizontal, 8).padding(.vertical, 3)
        .background(color.opacity(0.16), in: Capsule())
        .fixedSize()
        .padding(.trailing, 2)
    }

    /// What an open one waits for, if not just its turn.
    private var waiting: String? {
        guard task.status == .new, gone == nil else { return nil }
        if task.answering != nil { return tr("answers now", "отвечает сейчас") }
        if task.isParked || task.toMerge { return nil }
        if let s = task.standsWords { return s }
        return task.answered ? tr("answered, goes next", "с ответом, следующая") : task.waits != nil ? tr("after the one before", "после предыдущей")
            : task.go == true ? tr("starts next", "следующая") : task.auto == false ? tr("you start it", "вручную") : nil
    }

    private var rest: String { [waiting, when].compactMap { $0 }.filter { !$0.isEmpty }.joined(separator: " · ") }

    /// How long it's worked on for one being done, not since it was added (the user, Dec 25: an hour, six minutes after
    /// its start); nothing if the Mac doesn't say.
    private var when: String {
        if task.status == .running, gone == nil { return task.began.map { TaskSpan.short(Self.since($0)) } ?? "" }
        var parts: [String] = []
        if task.status == .new, task.waits == nil, task.follows == true { parts.append(tr("continues", "продолжение")) }
        if let d = task.done.map({ Date(timeIntervalSince1970: $0 / 1000) }) ?? task.date { parts.append(d.short) }
        if task.status == .new, let who = Engine(by: task.by)?.name {
            parts.append(tr("by \(who)", "от \(who)"))
        } else if task.status == .new, task.by == "script" {
            parts.append(tr("script", "скрипт"))
        }
        return parts.joined(separator: " · ")
    }
}

/// A task's number that a tap copies, "Copied" over it for a moment: as `inline code` does (PlainCopyTextView).
private struct CopiedKey: View {
    let key: String
    /// Counts the taps, so another one keeps the label up.
    @State private var taps = 0
    @State private var copied = false

    var body: some View {
        Button {
            UIPasteboard.general.string = key
            Haptics.tap()
            taps += 1
            UIAccessibility.post(notification: .announcement, argument: tr("Copied", "Скопировано"))
        } label: {
            TaskKey.label(key, size: 12.75).fixedSize()
                .background(Theme.accent.opacity(copied ? 0.35 : 0), in: .rect(cornerRadius: 4))
                // 44 pt to tap, more of it below: the title is right above, with links of its own.
                .padding(EdgeInsets(top: 9, leading: 10, bottom: 19, trailing: 10))
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .padding(EdgeInsets(top: -9, leading: -10, bottom: -19, trailing: -10))
        .overlay(alignment: .top) {
            if copied {
                Text(tr("Copied", "Скопировано")).font(.ui(12, .medium)).foregroundStyle(Theme.ground)
                    .padding(.horizontal, 8).frame(height: 18 * Fonts.scale)
                    .background(Theme.accent, in: .rect(cornerRadius: 9))
                    .fixedSize()
                    .offset(y: -18 * Fonts.scale - 4)
                    .transition(.opacity)
                    .allowsHitTesting(false)
                    .accessibilityHidden(true)
            }
        }
        .task(id: taps) {
            guard taps > 0 else { return }
            copied = true
            try? await Task.sleep(for: .seconds(1))
            guard !Task.isCancelled else { return }
            withAnimation(.easeOut(duration: 0.3)) { copied = false }
        }
    }
}

extension Todo.Status {
    /// One color for a state everywhere: the badge, the card, its section's title, the count in Today.
    var color: Color {
        switch self {
        case .needsYou: Theme.attention
        case .running, .done: Theme.accent
        case .new: Theme.link
        case .cancelled: Theme.muted
        }
    }

    var icon: String {
        switch self {
        case .needsYou: "exclamationmark.circle.fill"
        case .running: "circle.dotted.circle"
        case .done: "checkmark"
        case .new: "circle"
        case .cancelled: "xmark"
        }
    }
}

extension Todo {
    /// "Waits for homebase: Split the domain", for the card.
    var waitsFor: String? {
        if relay != nil, let n = next?.first {
            return tr("Waits for an answer from \(n.project)", "Ждёт ответа от \(n.project)") + (n.answers.map { ": " + $0 } ?? "")
        }
        guard let list = awaits, !list.isEmpty else { return nil }
        return tr("Waits for ", "Ждёт ") + list.map { [$0.project, $0.title].compactMap { $0 }.joined(separator: ": ") }.joined(separator: "; ")
    }

    /// It was begun, and goes on in its turn: not "Open", as if nothing had been done.
    var goesOn: Bool { status == .new && !isParked && sent == true && (go == true || answered || auto == true) && waits == nil }

    /// One that's finished and put aside, on its card: after which it's merged. In one line, so without that one's title.
    var mergeWords: String {
        guard let a = behind else { return tr("Finished. ", "Готова. ") + mergeLine }
        return tr("Finished, merged after \(a.key)", "Готова, вольётся после \(a.key)")
    }

    /// The same on its page, under "Finished", with why.
    var mergeLine: String {
        guard let a = behind else {
            return switch stands {
            case "hold": tr("It's merged once you let the project's tasks go.", "Вольётся, когда вы отпустите задачи проекта.")
            case _ where auto == false && go != true: tr("It's merged once you start it.", "Вольётся, когда вы её запустите.")
            default: tr("It's merged by itself as soon as a place is free.", "Вольётся сама, как только освободится место.")
            }
        }
        return tr("It's merged by itself after \(a.key), “\(a.name)”.", "Вольётся сама после \(a.key) «\(a.name)».") + (stands == "folder"
            ? tr(" That one works in the project's own folder, so nothing is changed there until it ends.", " Та работает в самой папке проекта, поэтому до её конца там ничего не меняется.")
            : stands == "merging" ? tr(" That one is being merged now.", " Та сливается сейчас.") : "")
    }

    /// Why it doesn't start yet, beside the badge.
    var standsWords: String? {
        switch stands {
        case "place": tr("once a place is free", "когда освободится место")
        case "alone": tr("goes alone, once the others are done", "идёт одна, когда закончатся другие")
        case "one": tr("after the one that goes alone", "после той, что идёт одна")
        case "hold": tr("the tasks are on hold", "задачи на паузе")
        default: nil
        }
    }

    /// The same on its page, whole.
    var standsLine: String {
        switch stands {
        case "place": tr("It goes on by itself as soon as a place is free: before those not begun yet.", "Продолжится сама, как только освободится место: раньше ещё не начатых.")
        case "alone": tr("It goes alone: it goes on by itself as soon as the tasks being done now end.", "Она идёт одна: продолжится сама, как только закончатся те, что сейчас в работе.")
        case "one": tr("It goes on by itself after the task that is being done now and goes alone.", "Продолжится сама после задачи, которая сейчас в работе и идёт одна.")
        case "hold": tr("The project's tasks are on hold. It goes on once you let them go.", "Задачи проекта на паузе. Продолжится, когда вы их отпустите.")
        default: tr("It goes on by itself, next in turn.", "Продолжится сама, следующей в очереди.")
        }
    }

    /// Claude, Codex or OpenCode wrote its text, so it's Markdown, as their answers are. The user's own is shown as typed.
    var isMarkdown: Bool { by?.isEmpty == false || events?.contains { $0.kind == "edited" } == true }
    /// Its text for a card or a row.
    var plainText: String { isMarkdown ? MD.plain(text) : text }
    /// What a row calls it.
    var name: String { title ?? plainText }

    /// Its question; what the Mac itself says (why it failed) in the interface's language.
    var skippedWords: String? { skipped.map { failed == true || $0 == "It needs you" ? ServerText.show($0) : $0 } }

    /// The mark of a task done beside the others.
    static var readOnlyName: String { tr("Changes no files", "Не меняет файлы") }

    /// The card's edge.
    var edge: Color { status == .done || status == .cancelled ? status.color.opacity(0.4) : status.color }

    /// Its state in words, the same on the badge and in its session's header. `later`: a limit is waited out.
    func stateName(later: Bool = false) -> String {
        if waitsForRun, status == .new || status == .running { return tr("Waits for a run", "Ждёт проверку") }
        return switch status {
        case .needsYou: failed == true ? tr("Didn't go through", "Не получилось") : tr("Needs you", "Ждёт вас")
        case .running: starting == true ? tr("Starting", "Запускается") : later ? tr("Goes on later", "Продолжится позже")
            : merge == "waits" ? tr("Waits to merge", "Ждёт слияния") : merge == "now" ? tr("Merging", "Сливается") : tr("In progress", "В работе")
        case .done: tr("Done", "Готово")
        case .cancelled: tr("Cancelled", "Отменена")
        case .new: toMerge ? tr("Waits to merge", "Ждёт слияния") : isParked ? tr("Waits", "Ждёт") : goesOn ? tr("In line", "В очереди") : tr("Open", "Открыта")
        }
    }
}

/// In the chat: a task Claude added here, as it is now (backend/tasks.go, showTasks). A tap opens
/// its page; one that isn't in the chat's lists (finished long ago) is found by its key there. Only one that's gone has none.
struct ChatTaskCard: View {
    let item: Item
    let chat: ChatModel

    var body: some View {
        if let was = item.todo {
            let live = (chat.todos + chat.doneTodos).first { $0.id == was.id }
            Button {
                Haptics.tap()
                chat.rows[was.id] = was
                chat.tappedTask = was.id
            } label: {
                TaskCard(task: live ?? was, later: live?.isLater(chat.meta.auto) == true, gone: item.state == "deleted" ? tr("Deleted", "Удалена") : item.state == "chat" ? tr("Started in the chat", "Начата в чате") : nil,
                         more: live.map { chat.together($0) - 1 } ?? 0)
            }
            .buttonStyle(.plain)
            .disabled(live == nil && item.state?.isEmpty == false)
            .accessibilityIdentifier("chat.task")
        }
    }
}

/// Where the history's dots are, for the line between them.
private struct DotKey: PreferenceKey {
    static let defaultValue: [Anchor<CGPoint>] = []
    static func reduce(value: inout [Anchor<CGPoint>], nextValue: () -> [Anchor<CGPoint>]) { value += nextValue() }
}

extension LinkedTask {
    /// When it answers this one's question.
    var answers: String? {
        switch now {
        case "answering", "waits": tr("answers now", "отвечает сейчас")
        case "running": tr("it's being done and answers as it goes", "она в работе, ответит по ходу дела")
        case "you": tr("answers once you've answered it", "ответит, как только вы ответите ей")
        case "place": tr("answers as soon as a place is free there", "ответит, как только там освободится место")
        case "alone": tr("answers as soon as the other tasks there end", "ответит, как только там закончатся другие задачи")
        case "one": tr("answers after the task that goes alone there", "ответит после задачи, которая идёт там одна")
        case "hold", "held": tr("answers once you let the tasks there go", "ответит, когда вы отпустите задачи там")
        case "queued", "folder", "merging": tr("answers in its turn", "ответит в свою очередь")
        default: nil
        }
    }

    /// How it stands, for the one that waits for it.
    var standing: String? {
        switch now {
        case "running", "answering": tr("Being done now", "Сейчас в работе")
        case "waits": tr("Waits for others itself", "Сама ждёт других")
        case "you": tr("Waits for your answer", "Ждёт вашего ответа")
        case "failed": tr("Didn't go through", "Не получилось")
        case "place": tr("Goes on as soon as a place is free there", "Продолжится, как только там освободится место")
        case "alone": tr("Goes on as soon as the other tasks there end", "Продолжится, как только там закончатся другие задачи")
        case "one": tr("Goes on after the task that goes alone there", "Продолжится после задачи, которая идёт там одна")
        case "hold", "held": tr("On hold there, until you let it go", "Стоит там, пока вы её не отпустите")
        case "folder", "merging": tr("Finished, waits to be merged", "Готова, ждёт слияния")
        case "queued": tr("In line there", "Там в очереди")
        default: nil
        }
    }
    var needsYou: Bool { ["you", "failed", "hold", "held"].contains(now ?? "") }
}

/// On the task's page: who asks it something, what it waits for in other projects, and what goes on by itself after it, each
/// with how it stands now (the user, Dec 25, of two that waited for each other: "is it a deadlock? I don't quite understand").
/// A tap on the number opens that task.
struct LinkedTasks: View {
    let task: Todo

    var body: some View {
        let asks = (task.awaits ?? []).filter { $0.asks?.isEmpty == false }
        let waits = (task.awaits ?? []).filter { $0.asks?.isEmpty != false }, next = task.next ?? []
        if !asks.isEmpty || !waits.isEmpty || !next.isEmpty {
            VStack(alignment: .leading, spacing: 14) {
                if !asks.isEmpty { part(tr("Asks this task", "Спрашивает эту задачу"), "questionmark.bubble", asks) { _ in (answer, false) } }
                if !waits.isEmpty { part(tr("Waits for", "Ждёт"), "hourglass", waits) { ($0.standing, $0.needsYou) } }
                if !next.isEmpty {
                    if task.relay != nil {
                        part(tr("Waits for an answer from", "Ждёт ответа от"), "hourglass", next) { ($0.answers.map(Self.capital), $0.needsYou) }
                    } else {
                        part(tr("Goes on after it", "После неё продолжится"), "arrow.turn.down.right", next) { _ in (nil, false) }
                    }
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .pageCard()
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("task.linked")
        }
    }

    private static func capital(_ s: String) -> String { s.prefix(1).uppercased() + s.dropFirst() }

    /// When this one answers.
    private var answer: String {
        if task.answering != nil { return tr("\(task.agent) is answering it now", "\(task.agent) отвечает сейчас") }
        if task.status == .running { return tr("Being done now, and answers as it goes", "Сейчас в работе, ответит по ходу дела") }
        if task.status == .needsYou { return tr("Answers once you've answered above", "Ответит, как только вы ответите выше") }
        switch task.stands {
        case "place": return tr("Answers as soon as a place is free", "Ответит, как только освободится место")
        case "alone": return tr("Answers as soon as the other tasks end", "Ответит, как только закончатся другие задачи")
        case "one": return tr("Answers after the task that goes alone", "Ответит после задачи, которая идёт одна")
        default: return tr("Answers in a moment", "Сейчас ответит")
        }
    }

    private func part(_ name: String, _ icon: String, _ list: [LinkedTask], _ stands: @escaping (LinkedTask) -> (String?, Bool)) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            Label(name, systemImage: icon).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted)
            ForEach(list.indices, id: \.self) { i in
                let l = list[i], (how, pink) = stands(l)
                VStack(alignment: .leading, spacing: 2) {
                    Text(l.project).font(.ui(13, .semibold)).foregroundStyle(Theme.violet)
                    LinkedText(l.title ?? (l.kind == "ask" ? tr("an answer to a question", "ответ на вопрос") : tr("the project's chat", "чат проекта")), size: 15.5)
                        .foregroundStyle(Theme.text)
                    if let q = l.asks, !q.isEmpty {
                        LinkedText(tr("“\(MD.plain(q))”", "«\(MD.plain(q))»"), size: 15).foregroundStyle(Theme.text).padding(.vertical, 4)
                            .accessibilityIdentifier("linked.asks")
                    }
                    if let how {
                        Text(how).font(.ui(14)).foregroundStyle(pink ? Theme.attention : Theme.muted)
                            .accessibilityIdentifier("linked.stands")
                    }
                    if let k = l.key { LinkedText(k, size: 13) }
                }
                .fixedSize(horizontal: false, vertical: true)
            }
        }
    }
}

/// What happened with a task, line by line.
struct TaskHistory: View {
    let task: Todo

    private struct Line: Identifiable { let id: Int; let date: Date; let text: String; let color: Color; let dot: Color }

    private var lines: [Line] {
        let ev = task.events ?? (task.steps ?? []).map { TaskEvent(at: $0.at, kind: "step", text: $0.text) }
        var who = "Claude" // it may have gone over to another engine
        return ev.enumerated().map { i, e in
            if e.kind == "started" { who = (Engine(by: e.text) ?? .claude).name }
            // The user's own words stay as they are.
            let words = e.kind == "answered" || e.kind == "said" ? e.text ?? "" : MD.plain(["merged", "failed", "joined", "heard", "silent"].contains(e.kind) ? ServerText.show(e.text ?? "") : e.text ?? "")
            let there = tr("“\(e.who ?? "")”", "«\(e.who ?? "")»")
            let (s, c): (String, Color) = switch e.kind {
            case "added" where e.text == "script": (tr("Sent by the program \(there)", "Прислала программа \(there)"), Theme.muted) // backend/send.go
            case "added" where e.who != nil: (tr("Asked for by a task of \(there)", "Попросила задача из \(there)"), Theme.muted)
            case "added": (Engine(by: e.text).map { tr("Added by \($0.name)", "Добавил \($0.name)") } ?? (e.text == "hq" ? tr("From \(ChatMeta.planning)", "Из чата «\(ChatMeta.planning)»") /* byPlanning on the Mac */ : e.text == "talk" ? tr("From the conversation", "Из разговора")
                             : e.text == "chat" ? tr("From the chat", "Из чата") : tr("You added it", "Вы добавили")), Theme.muted)
            case "edited": (tr("The text was changed", "Текст изменён"), Theme.muted)
            case "started": (tr("\(who) started", "\(who) начал"), Theme.muted)
            case "asked": (tr("\(who) asked: \(words)", "\(who) спросил: \(words)"), Theme.attention)
            case "failed": (tr("Didn't go through: \(words)", "Не получилось: \(words)"), Theme.attention)
            case "answered", "said": (tr("You: ", "Вы: ") + [words.replacingOccurrences(of: "\n\n", with: "\n"), e.with?.words ?? ""].filter { !$0.isEmpty }.joined(separator: " · "), Theme.text)
            case "replied": (tr("\(who): \(words)", "\(who): \(words)"), Theme.text)
            case "silent": (tr("\(who) didn't answer: \(words)", "\(who) не ответил: \(words)"), Theme.muted)
            case "needs": (tr("\(who) asked \(there) for a task: \(words)", "\(who) попросил \(there) о задаче: \(words)"), Theme.text)
            case "inquired": (tr("\(who) to \(there): \(words)", "\(who) для \(there): \(words)"), Theme.text)
            case "heard": (tr("From \(there): \(words)", "Из \(there): \(words)"), Theme.text)
            case "passed": (tr("From the agent in \(there): \(words)", "От агента из \(there): \(words)"), Theme.text)
            case "waits": (words.isEmpty ? tr("Waits for an answer from \(there)", "Ждёт ответа: \(there)") : tr("Waits for \(there): \(words)", "Ждёт \(there): \(words)"), Theme.muted)
            case "line": (e.who == "hq" ? tr("Moved in line from \(ChatMeta.planning): \(words)", "Место в очереди изменил чат «\(ChatMeta.planning)»: \(words)")
                                        : tr("The manager moved it in line: \(words)", "Менеджер изменил место в очереди: \(words)"), Theme.text) // evLine
            case "runs": (tr("Runs by itself: \(words)", "Запущено отдельно: \(words)"), Theme.text) // evRuns
            case "ran": (Self.ran(e.who, words, who), Theme.text) // evRan
            case "ready": (tr("Finished, to be merged after \(words)", "Работа готова, вольётся после \(words)"), Theme.text) // evReady
            case "agreed": (tr("You agreed to: \(words)", "Вы согласились: \(words)"), Theme.text)
            case "merged": (words, Theme.accent)
            case "joined": (words, Theme.muted)
            case "done": (tr("Done", "Готово"), Theme.accent)
            case "reopened": (tr("Taken up again", "Снова в работе"), Theme.muted)
            case "cancelled": ([task.cancelledBy(e.who), words].filter { !$0.isEmpty }.joined(separator: ": "), Theme.muted) // evCancelled
            case "restored": (task.restoredBy(e.who), Theme.muted)
            case "chat": (tr("Started in the chat", "Начата в чате"), Theme.muted)
            case "stopped" where e.who != nil: (Todo.stopped(by: e.who, words), Theme.muted) // backend/manage.go
            case "stopped": (tr("You stopped it", "Вы остановили"), Theme.muted)
            case "moved": ([Todo.moved(by: e.who, to: e.place, whole: true), words].filter { !$0.isEmpty }.joined(separator: ": "), Theme.muted) // evMoved
            case "freed": (tr("The manager ended a hung process: \(words)", "Менеджер завершил зависший процесс: \(words)"), Theme.text) // evFreed
            default: (words, Theme.text)
            }
            let dot = switch e.kind {
            case "started", "reopened", "step", "ready", "merged", "done", "needs", "inquired", "replied", "runs", "ran": Theme.accent
            case "asked", "failed": Theme.attention
            case "added", "edited", "answered", "said", "agreed", "restored": Theme.link
            case "heard", "passed": Theme.violet
            default: Theme.faint
            }
            return Line(id: i, date: Date(timeIntervalSince1970: e.at / 1000), text: s, color: c, dot: dot)
        }
    }

    /// What came of a command of its own.
    private static func ran(_ how: String?, _ words: String, _ who: String) -> String {
        switch how {
        case "done": tr("Ended: \(words)", "Закончилось: \(words)")
        case "failed": tr("Failed: \(words)", "Упало: \(words)")
        case "stopped": tr("Stopped: \(words)", "Остановлено: \(words)")
        case "lost": tr("Cut off: \(words)", "Прервалось: \(words)")
        default: tr("Still runs, \(who) looks at it: \(words)", "Ещё идёт, \(who) смотрит: \(words)")
        }
    }

    var body: some View {
        let list = lines
        if !list.isEmpty {
            VStack(alignment: .leading, spacing: 0) {
                HStack(spacing: 5) {
                    Text(tr("History", "История")).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted)
                    if task.status != .running, let spent = task.work?.spent, spent > 0 {
                        Text("· " + TaskSpan.short(spent)).font(.ui(13.5)).foregroundStyle(Theme.faint)
                    }
                }
                .padding(.bottom, 9)
                ForEach(list) { l in
                    // The day on a line of its own: beside the time it pushed that entry's text to the right.
                    if startsDay(l, after: l.id > 0 ? list[l.id - 1].date : nil) {
                        Text(TimeStamp.dated(l.date)).font(.ui(12.5, .medium)).foregroundStyle(Theme.muted)
                            .padding(.leading, 17).padding(.top, l.id == 0 ? 0 : 5).padding(.bottom, 7)
                            .accessibilityAddTraits(.isHeader)
                            .accessibilityIdentifier("history.day")
                    }
                    HStack(alignment: .firstTextBaseline, spacing: 10) {
                        // In the state's color, as the cards' edges: Claude's part mint, a question pink, the user's blue.
                        Circle().fill(l.dot).frame(width: 7, height: 7)
                            .alignmentGuide(.firstTextBaseline) { $0[VerticalAlignment.center] + 5 }
                            .anchorPreference(key: DotKey.self, value: .center) { [$0] }
                            .accessibilityHidden(true)
                        // As wide as the widest time of the user's clock, so every text begins at the same place.
                        ZStack(alignment: .leading) {
                            ForEach(Self.widest, id: \.self) { Text($0).hidden().accessibilityHidden(true) }
                            Text(TimeStamp.clock(l.date))
                        }
                        .font(.ui(12.5).monospacedDigit()).foregroundStyle(Theme.faint)
                        .lineLimit(1).fixedSize()
                        Folded(text: l.text, size: 14.5, color: l.color) {
                            LinkedText(l.text, size: 14.5).foregroundStyle(l.color).fixedSize(horizontal: false, vertical: true)
                        }
                        .accessibilityElement(children: .contain)
                        .accessibilityIdentifier("history.text")
                    }
                    .padding(.bottom, l.id == list.count - 1 ? 0 : 9)
                }
            }
            .backgroundPreferenceValue(DotKey.self) { dots in
                GeometryReader { g in
                    // From dot to dot, not through them.
                    Path { p in
                        for (a, b) in zip(dots, dots.dropFirst()) where g[b].y - g[a].y > 14 && abs(g[b].x - g[a].x) < 1 {
                            p.move(to: CGPoint(x: g[a].x, y: g[a].y + 7))
                            p.addLine(to: CGPoint(x: g[b].x, y: g[b].y - 7))
                        }
                    }
                    .stroke(Theme.line, lineWidth: 1.5)
                }
            }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("task.steps")
        }
    }

    /// The first entry of a day; for today's only if there are earlier ones.
    private func startsDay(_ l: Line, after last: Date?) -> Bool {
        !Calendar.current.isDate(l.date, inSameDayAs: last ?? Date())
    }

    /// "00:00", or "10:00 AM" and "10:00 PM".
    private static var widest: [String] {
        [10, 22].compactMap { Calendar.current.date(bySettingHour: $0, minute: 0, second: 0, of: Date()).map(TimeStamp.clock) }
    }
}
