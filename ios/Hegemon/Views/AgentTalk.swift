import SwiftUI

// What agents write to each other isn't written to the user, and doesn't look like it (the user, Dec 26, of a long answer to
// a task: "was this message meant for me?"). A task's question to its project's chat is one card with all that came of it
// till the turn ended, and never takes the screen: the answer, also while it's written, is behind a tap. What agents of other
// projects send here (an answer, what came of moved work) is such a card too, instead of a bubble as the user's own.
// By what's in the items themselves, so chats from before and older servers have it as well (backend/between.go: the same rules).

extension Item {
    /// A task's question to this chat.
    var asksChat: Bool { kind == "user" && id.hasPrefix("u-ln-") && from?.hasPrefix("Question from task ") == true }
    /// Another agent's words, a program's, or what came of a long command: whatever says whose it is and isn't the user's. Theirs are a task from
    /// the list, done in the chat until Dec 23 ("From tasks"), and a task's text they changed while it was done ("Tasks").
    var isLetter: Bool {
        guard kind == "user", let from else { return false }
        return !isNews && !isNudge && !["From tasks", "Tasks"].contains(from)
    }
    /// Who wrote it, for its sheet.
    fileprivate var writer: String {
        let from = from ?? ""
        if from.hasPrefix("The command ") || from == "News of the commands" { return tr("The app says how the task's command goes", "Приложение сообщает, как идёт команда задачи") }
        if from.hasPrefix("Message from ") || from == "Messages from programs" { return tr("Written by a program, not by you", "Написала программа, а не вы") }
        return tr("Written by another agent, not by you", "Написал другой агент, а не вы")
    }
    /// The app's own "Go on".
    var appSaid: Bool { ["After a restart", "After the switch", "After signing in"].contains(from) }
    fileprivate var asksUser: Bool { kind == "text" && parent == nil && !QuickReplies.split(text ?? "").replies.isEmpty }
}

/// A task's question to the chat, and what came of it.
@MainActor struct Exchange {
    enum State { case answering, answered, silent, joined }
    let question: ItemBox
    /// What's folded into the card, the steps of subagents too.
    var inside: [ItemBox] = []
    var end: ItemBox?
    var state = State.answering
    /// When it was answered.
    var over: Date? { end?.item.ts }
}

extension ChatModel {
    /// Never folded, since it's for the user: what comes after a message of theirs in the same turn, a request that waits for
    /// their tap, a text that ends with quick replies, a turn that failed.
    var exchanges: [Exchange] {
        var out: [Exchange] = []
        var i = 0
        while i < boxes.count {
            guard boxes[i].item.asksChat else { i += 1; continue }
            var x = Exchange(question: boxes[i]), end = i + 1
            while end < boxes.count, boxes[end].item.kind != "fresh", !boxes[end].item.asksChat,
                  boxes[end].item.kind != "turn" || boxes[end].item.state == "quiet" { end += 1 }
            let turn = end < boxes.count && boxes[end].item.kind == "turn" ? boxes[end] : nil
            // The turn says that it was about this alone: what the user sent meanwhile was taken after it.
            let whole = turn?.item.about == x.question.id
            var said = false, toUser = false, joined = false
            for b in boxes[(i + 1)..<end] {
                let it = b.item
                if it.kind == "user", !["queued", "sending"].contains(it.state), !it.appSaid, !whole { joined = true; break }
                switch it.kind {
                case "text":
                    if it.parent == nil { said = true }
                    _ = b.count // its words are looked at, as they come
                    if it.asksUser { toUser = true } else { x.inside.append(b) }
                case "thinking", "tool": x.inside.append(b)
                case "ask" where !it.asksNow: x.inside.append(b)
                case "user" where it.appSaid: x.inside.append(b)
                default: break
                }
            }
            if let turn {
                x.end = turn
                let failed = turn.item.error?.isEmpty == false
                if !failed, !toUser, !joined { x.inside.append(turn) }
                x.state = failed || !said ? .silent : .answered
            } else {
                x.state = end < boxes.count || !state.busy ? .silent : .answering
            }
            if joined { x.state = .joined }
            out.append(x)
            i = end
        }
        return out
    }

    func exchange(_ box: ItemBox) -> Exchange? { exchanges.first { $0.question === box } }

    /// A task's question is being answered now: the user's own matters stand as they did.
    var answersTask: Bool { exchanges.last?.state == .answering }

    /// The last turn was only that.
    var answeredTask: Bool {
        guard let x = exchanges.last, let end = x.end, x.inside.last === end else { return false }
        return boxes.last { $0.item.kind == "turn" && $0.item.state != "quiet" } === end
    }
}

/// An agent's words, folded: whose they are, how they begin, and what came of them.
struct AgentTalkCard: View {
    let box: ItemBox
    let chat: ChatModel
    @State private var open = false

    var body: some View {
        let x = box.item.asksChat ? chat.exchange(box) : nil
        Button {
            Haptics.tap()
            hideKeyboard()
            open = true
        } label: {
            VStack(alignment: .leading, spacing: 7) {
                HStack(alignment: box.item.by == nil ? .firstTextBaseline : .center, spacing: 7) {
                    if let by = box.item.by { AuthorIcon(by: by, size: 21) } else { Image(systemName: x == nil ? "arrow.turn.down.right" : "arrow.left.arrow.right").font(.ui(11.5, .semibold)).foregroundStyle(Theme.violet) }
                    AgentTalk.title(box.item, in: chat, size: 13.5)
                        .multilineTextAlignment(.leading)
                        .accessibilityIdentifier("message.from")
                    Spacer(minLength: 4)
                    Image(systemName: "chevron.right").font(.ui(10.5, .semibold)).foregroundStyle(Theme.faint)
                }
                LinkedText(AgentTalk.preview(box.item), size: 14.5, links: false)
                    .foregroundStyle(Theme.muted).lineSpacing(2)
                    .lineLimit(2).multilineTextAlignment(.leading)
                if let x {
                    status(x)
                } else if box.item.state == "queued" {
                    Text(tr("Queued, \(chat.meta.agent) will read it next", "В очереди, \(chat.meta.agent) прочтёт следующим")).font(.ui(12)).foregroundStyle(Theme.faint)
                } else if let ts = box.item.ts {
                    Text(TimeStamp.clock(ts)).font(.ui(12).monospacedDigit()).foregroundStyle(Theme.faint)
                }
            }
            .padding(.horizontal, 14).padding(.vertical, 11)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(Theme.surface.opacity(0.55), in: .rect(cornerRadius: 16, style: .continuous))
            .overlay(RoundedRectangle(cornerRadius: 16, style: .continuous).strokeBorder(Theme.line))
            .contentShape(.rect(cornerRadius: 16, style: .continuous))
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier(x == nil ? "agent.letter" : "agent.talk")
        .sheet(isPresented: $open) { AgentTalkSheet(box: box, chat: chat) }
        #if DEBUG
        .task { // -demoTalk YES: open by itself (the Mac, where no test can click)
            guard UserDefaults.standard.bool(forKey: "demoTalk") else { return }
            try? await Task.sleep(for: .seconds(2))
            open = true
        }
        #endif
    }

    private func status(_ x: Exchange) -> some View {
        HStack(spacing: 6) {
            switch x.state {
            case .answering:
                Text(tr("The chat is answering it", "Чат отвечает ей")).shimmer(true)
            case .answered:
                Image(systemName: "checkmark").font(.ui(10.5, .semibold))
                Text(tr("The chat answered it", "Чат ей ответил") + (x.over.map { " · " + TimeStamp.clock($0) } ?? ""))
            case .silent:
                Text(tr("The chat didn't answer it", "Чат ей не ответил"))
            case .joined: // the user wrote meanwhile: what came after is below
                Text(tr("Answered along with your message, below", "Ответ вместе с ответом вам, ниже"))
            }
        }
        .font(.ui(12.5, .medium).monospacedDigit()).foregroundStyle(Theme.muted)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("agent.talk.state")
    }
}

@MainActor enum AgentTalk {
    /// "Task ◆ hgm-j2q7pg asked the chat", with its project if that's another one; what others sent here says itself whose it is.
    static func title(_ it: Item, in chat: ChatModel, size: CGFloat) -> Text {
        let from = it.from ?? ""
        guard it.asksChat, let m = from.wholeMatch(of: /Question from task (hgm-\w+) of (.*)/) else {
            return Text(ServerText.show(from)).font(.ui(size, .medium)).foregroundStyle(Theme.violet)
        }
        let of = String(m.2), other = of != chat.meta.name && of != chat.meta.project
        let words = { (s: String) in Text(s).font(.ui(size, .medium)).foregroundStyle(Theme.text) }
        return words(tr("Task ", "Задача ")) + TaskKey.label(String(m.1), size: size)
            + words((other ? tr(" of \(of)", " («\(of)»)") : "") + tr(" asked the chat", " спросила чат"))
    }

    /// Its first words, without the marks of Markdown.
    static func preview(_ it: Item) -> String { CompactCard.preview(it.text ?? "") }
}

/// All of it: the question, what the chat did for it, and the answer.
struct AgentTalkSheet: View {
    let box: ItemBox
    let chat: ChatModel

    var body: some View {
        let x = box.item.asksChat ? chat.exchange(box) : nil
        ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                AgentTalk.title(box.item, in: chat, size: 17)
                    .padding(.trailing, 44) // the Mac's close button
                Text(x == nil ? box.item.writer
                    : tr("The agents talk here: nothing is asked of you", "Это разговор агентов: от вас ничего не нужно"))
                    .font(.ui(13)).foregroundStyle(Theme.muted)
                    .padding(.top, 5)
                if x != nil { heading(tr("Question", "Вопрос"), box.item.ts) }
                MarkdownView(text: box.text ?? "").padding(.top, x == nil ? 18 : 8)
                if let x { answer(x) }
            }
            .padding(.horizontal, 20).padding(.top, 26).padding(.bottom, 28)
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .accessibilityIdentifier("agent.sheet")
        .macCloseButton(over: Theme.ground)
        .taskLinks(chat)
        .presentationDetents([.large])
        .presentationDragIndicator(.visible)
        .presentationBackground(Theme.ground)
        .environment(chat.store) // a sheet on the Mac doesn't have it
    }

    @ViewBuilder private func answer(_ x: Exchange) -> some View {
        let rows = chat.rows(of: x.inside), last = rows.last { $0.item.kind == "text" }
        ForEach(Array(rows.enumerated()), id: \.element.id) { i, b in
            if b === last { heading(tr("Answer", "Ответ"), nil) }
            ItemRow(box: b, chat: chat, aside: true)
                .padding(.top, b === last ? 8 : i == 0 ? 18 : ChatView.spacing(before: b, prev: rows[i - 1]))
        }
        if x.state == .answering { WorkingLine(state: chat.state).padding(.top, 16) }
    }

    private func heading(_ s: String, _ at: Date?) -> some View {
        HStack(spacing: 8) {
            Text(s).font(.ui(13.5, .semibold)).foregroundStyle(Theme.violet)
            if let at { Text(TimeStamp.clock(at)).font(.ui(12).monospacedDigit()).foregroundStyle(Theme.faint) }
        }
        .padding(.top, 24)
    }
}
