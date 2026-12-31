import SwiftUI

// News of the tasks, which the app tells the project's chat by itself (backend/manager.go). Mostly nothing of them is seen; when the chat
// does or says something, they are. They were a bubble like the user's own, with titles and not a word of what had happened, and under
// it a command's card, as an answer broken off (the user, Dec 27: "what's this message, why does it look so odd?"). Now it's one quiet
// card: each task and what happened to it, and what the chat did, folded in. What it writes to the user stays an answer of its own.

/// One task's part of the news (backend/news_shown.go).
struct NewsLine: Codable, Equatable, Sendable {
    var what: String
    var key: String?
    var title: String?
    var project: String?
    var how: String?
    var text: String?

    /// What happened, after the task's title.
    var happened: String? {
        switch what {
        case "added": tr("new on the list", "новая в списке")
        case "started": tr("started", "началась")
        case "goes on": tr("goes on", "продолжается")
        case "joined": tr("started, along with another", "началась вместе с другой")
        case "left": tr("back on the list", "вернулась в список")
        case "answered": tr("you answered in it", "вы ответили в ней")
        case "done": tr("done", "готова")
        case "asks", "talked": tr("needs you", "ждёт вас")
        case "failed": tr("didn't go through", "не получилась")
        case "holds": tr("holds up others", "задерживает другие")
        case "stopped": tr("stopped", "остановлена")
        case "quiet": tr("its command has gone quiet", "её команда замолчала")
        case "cancelled": tr("cancelled", "отменена")
        case "restored": tr("to be done after all", "снова в работе")
        case "undone": tr("its changes undone", "изменения убраны")
        case "returned": tr("its changes are back", "изменения возвращены")
        case "waits": tr("waits", "ждёт")
        case "others": tr("in touch with another project", "на связи с другим проектом")
        case "held": tr("The tasks are on hold", "Задачи на паузе")
        case "let go": tr("The tasks go on", "Задачи идут дальше")
        case "halted": tr("The tasks stopped", "Задачи остановились")
        case "limit": tr("The tasks wait for a limit", "Задачи ждут лимита")
        case "apart": tr("nothing yet", "пока нет вестей")
        case "given":
            switch how {
            case "done": tr("done", "готова")
            case "asks": tr("asks something", "спрашивает")
            case "blocked", "held", "paused": tr("needs you", "ждёт вас")
            case "cancelled": tr("cancelled", "отменена")
            case "late": tr("nothing yet", "пока нет вестей")
            case nil, "": nil
            default: tr("didn't go through", "не получилась")
            }
        default: nil
        }
    }

    var look: (icon: String, color: Color) {
        switch what == "given" ? how ?? "" : what {
        case "done": ("checkmark", Theme.accent)
        case "asks", "talked", "blocked", "paused": ("exclamationmark", Theme.attention)
        case "failed", "gone", "halted": ("exclamationmark.triangle", Theme.red)
        case "started", "goes on", "joined", "restored", "let go": ("play.fill", Theme.accent)
        case "stopped", "held": ("pause.fill", Theme.muted)
        case "cancelled": ("xmark", Theme.muted)
        case "undone": ("arrow.uturn.backward", Theme.muted)
        case "returned": ("arrow.uturn.forward", Theme.accent)
        case "waits", "limit", "apart", "late", "quiet", "holds": ("hourglass", Theme.muted)
        case "said", "refused": ("terminal", Theme.muted)
        default: ("circle.fill", Theme.muted)
        }
    }
}

extension Item {
    /// The app's own news of the tasks; a program's message alone is a letter.
    var isNews: Bool { kind == "user" && id.hasPrefix("u-tn-") && !(id.hasPrefix("u-tn-s") && (news ?? []).allSatisfy { ["said", "refused"].contains($0.what) }) }

    /// What the app says to an agent by itself, to have it go on: not the user's words, and nothing to read in them.
    var isNudge: Bool {
        guard kind == "user", let from else { return false }
        if appSaid || from == "Before the next task" { return true }
        return from == "Tasks" && !isNews && (ServerText.knows(text ?? "") || (text ?? "").wholeMatch(of: /hgm-\w+ is cancelled\./) != nil)
    }
}

/// The news, and what the chat did about them.
@MainActor struct NewsTurn {
    let news: ItemBox
    /// Without those whose card stands right above.
    var lines: [NewsLine] = []
    var inside: [ItemBox] = []
    var working = false
    var over: Date?

    /// The commands and the like, without subagents' own.
    var steps: [ItemBox] { inside.filter { $0.item.kind == "tool" && $0.item.parent == nil } }
    /// Nothing that isn't beside it already.
    var isEmpty: Bool { lines.isEmpty && steps.isEmpty && news.item.news != nil }
}

extension ChatModel {
    /// Folded: the thinking and the steps, and the footer if the chat wrote nothing. Not what's for the user: its words, a request that
    /// waits for a tap, a turn that failed, and all that comes after a message of theirs.
    var newsTurns: [NewsTurn] {
        var out: [NewsTurn] = []
        for i in boxes.indices where boxes[i].item.isNews {
            var x = NewsTurn(news: boxes[i])
            let near = cards(above: i)
            x.lines = (boxes[i].item.news ?? []).filter { $0.key == nil || !near.contains($0.key!) }
            var said = false, ended = false
            for b in boxes[(i + 1)...] {
                let it = b.item
                if it.kind == "fresh" || it.kind == "user" && !["queued", "sending"].contains(it.state) { ended = true; break }
                if it.kind == "turn" {
                    ended = true
                    x.over = it.ts
                    if !said, it.error?.isEmpty != false { x.inside.append(b) }
                    break
                }
                if it.kind == "thinking" || it.kind == "tool" { x.inside.append(b) }
                if it.kind == "text", it.parent != nil { x.inside.append(b) } else if ["text", "ask"].contains(it.kind) { said = true }
            }
            x.working = !ended && state.busy
            out.append(x)
        }
        return out
    }

    /// The tasks whose cards stand right above, with no words between.
    private func cards(above i: Int) -> Set<String> {
        var keys: Set<String> = []
        for b in boxes[..<i].reversed() {
            switch b.item.kind {
            case "task": if let k = b.item.todo?.key { keys.insert(k) }
            case "notice", "thinking": continue
            case "turn" where b.item.state == "quiet": continue
            default: return keys
            }
        }
        return keys
    }

    func newsTurn(_ box: ItemBox) -> NewsTurn? { newsTurns.first { $0.news === box } }
}

struct NewsCard: View {
    let box: ItemBox
    let chat: ChatModel
    @State private var open = false

    private static let most = 3

    var body: some View {
        let x = chat.newsTurn(box) ?? NewsTurn(news: box)
        Button {
            Haptics.tap()
            hideKeyboard()
            open = true
        } label: {
            VStack(alignment: .leading, spacing: 8) {
                HStack(spacing: 7) {
                    if let by = box.item.by {
                        AuthorIcon(by: by, size: 21)
                        Text(by.words(here: chat.meta.name)).font(.ui(12.5, .semibold)).foregroundStyle(by.color)
                    } else {
                        Image(systemName: "checklist").font(.ui(11.5, .semibold))
                    }
                    Text(News.title(box.item)).font(.ui(12.5, .medium)).lineLimit(1)
                    Spacer(minLength: 4)
                    if let ts = box.item.ts { Text(TimeStamp.clock(ts)).font(.ui(12).monospacedDigit()).foregroundStyle(Theme.faint) }
                    Image(systemName: "chevron.right").font(.ui(10.5, .semibold)).foregroundStyle(Theme.faint)
                }
                .foregroundStyle(Theme.muted)
                if box.item.news == nil { // a server from before Dec 27 doesn't say
                    LinkedText(AgentTalk.preview(box.item), size: 14.5, links: false).foregroundStyle(Theme.text).lineLimit(3).multilineTextAlignment(.leading)
                }
                ForEach(Array(x.lines.prefix(Self.most).enumerated()), id: \.offset) { _, l in News.row(l) }
                if x.lines.count > Self.most {
                    Text(tr("and \(x.lines.count - Self.most) more", "и ещё \(x.lines.count - Self.most)")).font(.ui(12.5)).foregroundStyle(Theme.muted)
                }
                status(x)
            }
            .padding(.horizontal, 14).padding(.vertical, 11)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(Theme.surface.opacity(0.55), in: .rect(cornerRadius: 16, style: .continuous))
            .overlay(RoundedRectangle(cornerRadius: 16, style: .continuous).strokeBorder(Theme.line))
            .contentShape(.rect(cornerRadius: 16, style: .continuous))
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("news.card")
        .panel(isPresented: $open, width: 860) { NewsSheet(box: box, chat: chat) }
        #if DEBUG
        .task { // -demoNews YES: open by itself (the Mac, where no test can click)
            guard UserDefaults.standard.bool(forKey: "demoNews") else { return }
            try? await Task.sleep(for: .seconds(2))
            open = true
        }
        #endif
    }

    /// The chat's own agent, by the name it has everywhere (Authors.swift).
    private var manager: String { Author(kind: chat.meta.isPlanning ? "hq" : "chat").words }

    /// What the chat did, by its last step's name.
    @ViewBuilder private func status(_ x: NewsTurn) -> some View {
        if x.working {
            Text(tr("\(manager) is on it", "\(manager) занимается этим")).shimmer(true)
                .font(.ui(12.5, .medium)).foregroundStyle(Theme.muted)
                .accessibilityIdentifier("news.state")
        } else if let last = x.steps.last {
            let more = x.steps.count - 1
            HStack(alignment: .firstTextBaseline, spacing: 6) {
                Image(systemName: "arrow.turn.down.right").font(.ui(10.5, .semibold))
                Text(manager + ": " + ToolInfo(last.item).title + (more > 0 ? tr(" and \(more) more", " и ещё \(more)") : ""))
                    .lineLimit(2).multilineTextAlignment(.leading)
            }
            .font(.ui(12.5, .medium)).foregroundStyle(Theme.muted)
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("news.state")
        }
    }
}

@MainActor enum News {
    static func title(_ it: Item) -> String {
        let n = it.news ?? []
        if n.contains(where: { ["given", "apart"].contains($0.what) }) { return tr("News from the projects", "Новости из проектов") }
        return n.count == 1 && n[0].key != nil ? tr("News of a task", "Новость задачи") : tr("News of the tasks", "Новости задач")
    }

    /// "✓ Call beside a download · done"
    static func row(_ l: NewsLine) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 8) {
            Image(systemName: l.look.icon).font(.ui(10.5, .bold)).foregroundStyle(l.look.color).frame(width: 14)
            words(l).lineLimit(2).multilineTextAlignment(.leading)
        }
        .accessibilityElement(children: .combine)
    }

    private static func words(_ l: NewsLine) -> Text {
        let state = Text(l.happened ?? "").font(.ui(14)).foregroundStyle(Theme.muted)
        guard var title = l.title, !title.isEmpty else { return Text(l.happened ?? "").font(.ui(14.5)).foregroundStyle(Theme.text) }
        if let p = l.project { title = p + ": " + title }
        let name = Text(title).font(.ui(14.5)).foregroundStyle(Theme.text)
        return l.happened == nil ? name : name + Text("\u{00A0}· ").font(.ui(14)).foregroundStyle(Theme.muted) + state
    }
}

/// The news with the tasks' numbers to tap, and every step of the chat.
struct NewsSheet: View {
    let box: ItemBox
    let chat: ChatModel

    var body: some View {
        let x = chat.newsTurn(box) ?? NewsTurn(news: box)
        ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                Text(News.title(box.item)).font(.ui(17, .medium)).foregroundStyle(Theme.text)
                    .padding(.trailing, 44) // the Mac's close button
                Text(tr("The app told the chat of this by itself", "Приложение само сообщило об этом чату"))
                    .font(.ui(13)).foregroundStyle(Theme.muted).padding(.top, 5)
                if let news = box.item.news {
                    ForEach(Array(news.enumerated()), id: \.offset) { i, l in
                        VStack(alignment: .leading, spacing: 5) {
                            News.row(l)
                            if let k = l.key { LinkedText(k, size: 13.5).padding(.leading, 22) }
                            if let t = l.text, !t.isEmpty { MarkdownView(text: t).padding(.leading, 22) }
                        }
                        .padding(.top, i == 0 ? 20 : 14)
                    }
                } else {
                    MarkdownView(text: box.text ?? "").padding(.top, 18)
                }
                let rows = chat.rows(of: x.inside)
                if !rows.isEmpty {
                    Text(chat.meta.isPlanning ? tr("What the general chat did", "Что сделал общий чат") : tr("What the project chat did", "Что сделал чат проекта")).font(.ui(13.5, .semibold)).foregroundStyle(Theme.violet).padding(.top, 26)
                    ForEach(Array(rows.enumerated()), id: \.element.id) { i, b in
                        ItemRow(box: b, chat: chat, aside: true)
                            .padding(.top, i == 0 ? 10 : ChatView.spacing(before: b, prev: rows[i - 1]))
                    }
                }
                if x.working { WorkingLine(state: chat.state).padding(.top, 16) }
            }
            .padding(.horizontal, 20).padding(.top, 26).padding(.bottom, 28)
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .accessibilityIdentifier("news.sheet")
        .taskLinks(chat)
        .panelLook([.medium, .large], ground: Theme.ground, corners: nil)
        .environment(chat.store) // a sheet on the Mac doesn't have it
    }
}

/// "After a restart · Go on.": the app's word to the agent, in one quiet line.
struct NudgeRow: View {
    let item: Item

    var body: some View {
        let from = item.from == "Tasks" ? tr("From the app", "От приложения") : ServerText.show(item.from ?? "")
        HStack(alignment: .firstTextBaseline, spacing: 7) {
            Image(systemName: "arrow.clockwise").font(.ui(11, .semibold))
            Text(from + " · " + ServerText.show(item.text ?? "")).multilineTextAlignment(.leading)
        }
        .font(.ui(13.5)).foregroundStyle(Theme.muted)
        .frame(maxWidth: .infinity)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("message.nudge")
    }
}
