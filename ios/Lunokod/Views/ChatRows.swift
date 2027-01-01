import SwiftUI

// The rows of a conversation. Tool cards are in ToolViews.swift, questions and permissions in AskCard.swift.

/// The end of an answer that asks something with ready answers: its question set apart, these under it. The computer says what they are (Item.question);
/// only while the words still come are they looked for here.
@MainActor struct Closing {
    var rest: String
    var question: String?
    var replies: [String]

    init?(_ box: ItemBox, streaming: Bool) {
        guard box.item.parent == nil else { return nil }
        if streaming {
            let split = QuickReplies.split(box.visibleText)
            guard split.found else { return nil }
            let q = QuickReplies.question(split.text)
            (rest, question, replies) = (q?.rest ?? split.text, q?.question, split.replies)
        } else {
            guard let r = box.item.replies else { return nil }
            (rest, question, replies) = (box.item.rest, box.item.question, r)
        }
    }
    /// All but the ready answers.
    var words: String { [rest, question ?? ""].filter { !$0.isEmpty }.joined(separator: "\n\n") }
}

struct ItemRow: View {
    @Environment(\.siteTask) private var siteTask
    let box: ItemBox
    let chat: ChatModel
    /// In the sheet of a talk between agents (AgentTalk.swift).
    var aside = false

    var body: some View {
        #if DEBUG
        let _ = Frames.note("row")
        #endif
        switch box.item.kind {
        case "user" where box.item.isNews: NewsCard(box: box, chat: chat)
        case "user" where box.item.isNudge: NudgeRow(item: box.item)
        case "user" where box.item.isLetter: AgentTalkCard(box: box, chat: chat)
        case "user": UserBubble(item: box.item, chat: chat).environment(\.discuss, discuss)
        case "text":
            // An answer ending with quick replies: its question set apart, the replies under it,
            // until the next message: then it's ordinary text.
            let streaming = box.item.state == "streaming" || box.revealing
            let end = Closing(box, streaming: streaming)
            let settled = box.item.settled != nil
            let live = chat.meta.holds != true && chat.repliesLive(box)
            if let end, let stand = stand(streaming, settled) {
                VStack(alignment: .leading, spacing: 14) {
                    if !end.rest.isEmpty { prose(end.rest, streaming: streaming) }
                    QuestionCard(id: box.id, question: end.question ?? tr("Your answer?", "Что ответить?"), replies: end.replies, stand: stand, chat: chat)
                }
            } else if let end, !chat.isLastWord(box) || chat.meta.holds == true {
                prose(end.words, streaming: streaming)
            } else if let end, let question = end.question {
                VStack(alignment: .leading, spacing: 14) {
                    if !end.rest.isEmpty { prose(end.rest, streaming: streaming) }
                    QuestionBlock(question: question, replies: live || settled ? end.replies : [], settled: settled) { [chat] in
                        chat.send($0, images: [])
                    }
                }
            } else if let end {
                // Replies after an answer that doesn't end with its question: the buttons alone.
                VStack(alignment: .leading, spacing: 14) {
                    prose(end.rest, streaming: streaming)
                    if live || settled, !end.replies.isEmpty { QuickReplies(replies: end.replies, settled: settled) { [chat] in chat.send($0, images: []) } }
                }
            } else {
                prose(streaming ? QuickReplies.withoutBareBullet(box.visibleText) : box.visibleText, streaming: streaming)
            }
        case "thinking":
            ThinkingRow(run: chat.thinkingRun(box))
        case "tool": ToolCard(box: box, chat: chat)
            .environment(\.openMacFile) { [id = box.item.id, chat, siteTask] src in MacFiles.open(chat: chat, item: id, src: src, of: siteTask) }
        case "ask": AskCard(item: box.item, chat: chat, discusses: true).disabled(chat.isPiece && box.item.asksNow) // answered in the chat itself
        case "notice" where box.item.secretCard != nil: if let card = box.item.secretCard { SecretCardRow(item: box.item, card: card, chat: chat) }
        case "notice" where box.item.state == "important": ImportantCard(item: box.item, chat: chat)
        case "notice": NoticeRow(item: box.item)
        case "compact" where box.item.auto == true: AutoCompactRow(item: box.item, agent: chat.meta.agent)
        case "compact": CompactCard(item: box.item, agent: chat.meta.agent)
        case "fresh": FreshRow(item: box.item)
        case "task": ChatTaskCard(item: box.item, chat: chat)
        case "turn" where box.item.state == "quiet": EmptyView() // a turn that said nothing (backend onResult)
        case "turn": 
            VStack(alignment: .leading, spacing: 12) {
                TurnFooter(item: box.item, copy: { [chat] in chat.answerMarkdown(endingAt: box) },
                           aloud: AloudButton(key: Aloud.key(chat, box), title: chat.meta.name) { [chat] in chat.lastWords(endingAt: box) },
                           discuss: chat.canDiscuss && !aside ? { [chat] in if let it = chat.answer(endingAt: box) { chat.discuss(it) } } : nil)
                if let at = box.item.goesOn {
                    LimitWait(at: Date(timeIntervalSince1970: at), known: box.item.until != nil) { [chat] in await chat.dontGoOn() }
                        .padding(.top, -8)
                }
                if chat.wasCut(box) {
                    GoOnButton { [chat] in await chat.goOnCut() }
                }
                if chat.canContinue(box), let store = chat.store {
                    chat.continueOn(store)
                }
            }
        default: UnknownRow(run: chat.unknownRun(box)) { AnyView(prose($0, streaming: false)) }
        }
    }

    /// How a question that the computer keeps stands; nil: it's past, and is ordinary text, or the computer keeps none.
    private func stand(_ streaming: Bool, _ settled: Bool) -> QuestionCard.Stand? {
        guard chat.meta.holds == true, !aside, chat.task == nil, !chat.isPiece else { return nil }
        let last = chat.isLastWord(box)
        if settled { return last ? .settled : nil }
        if !streaming, let q = chat.openQuestions.first(where: { $0.id == box.id }) { return .open(q) }
        if chat.answeredHere.contains(box.id) { return nil }
        if chat.gone[box.id] != nil { return .gone }
        return last && (streaming || chat.state.works) ? .coming : nil
    }

    /// "Discuss separately" in the menu of the message's text.
    private var discuss: ((String?) -> Void)? {
        guard chat.canDiscuss, !aside, box.item.parent == nil else { return nil }
        return { [chat, item = box.item] in chat.discuss(item, part: $0) }
    }

    private func prose(_ text: String, streaming: Bool) -> some View {
        MarkdownView(text: text, streaming: streaming, fade: box.fade)
            .environment(\.discuss, streaming ? nil : discuss)
            .transformEnvironment(\.replyBox) { if streaming { $0 = nil } }
            .environment(\.loadPicture) { [id = box.item.id, chat] src in try await chat.answerPicture(item: id, src: src) }
            .environment(\.openMacFile) { [id = box.item.id, chat, siteTask] src in MacFiles.open(chat: chat, item: id, src: src, of: siteTask) }
    }
}

/// In place of what this app can't show: of a kind from after it, or with something in it that it can't read (`Item.isUnknown`). What of it has
/// words of its own is shown, and under them all, once for those one after another, that the app is too old for it. The user, Dec 30: it's bad that
/// it skips messages it doesn't understand; "message isn't supported by this version of the app".
struct UnknownRow: View {
    let run: [ItemBox]
    let prose: (String) -> AnyView
    @State private var open = false

    static let icon = "questionmark.square.dashed"
    static func words(_ n: Int) -> String {
        n == 1 ? tr("This message isn’t supported by this version of the app.", "Это сообщение не поддерживается этой версией приложения.")
            : tr("\(n) messages here aren’t supported by this version of the app.",
                 many(n, "сообщение", "сообщения", "сообщений") + (n % 10 == 1 && n % 100 != 11 ? " здесь не поддерживается" : " здесь не поддерживаются") + " этой версией приложения.")
    }

    var body: some View {
        let texts = run.filter { !($0.text ?? "").trimmingCharacters(in: .whitespacesAndNewlines).isEmpty }
        VStack(alignment: .leading, spacing: 10) {
            ForEach(texts) { prose($0.visibleText) }
            Button {
                Haptics.tap()
                withAnimation(.snappy) { open.toggle() }
            } label: {
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    Image(systemName: Self.icon).font(.ui(12))
                    VStack(alignment: .leading, spacing: 4) {
                        Text(Self.words(run.count)).font(.ui(13.5))
                        if open { Text(Update.appHow).font(.ui(13.5)) } else { Text(Update.appTitle).font(.ui(13.5, .medium)).foregroundStyle(Theme.link) }
                    }
                    .multilineTextAlignment(.leading)
                    .fixedSize(horizontal: false, vertical: true)
                }
                .foregroundStyle(Theme.muted)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("item.unknown")
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

/// One of a message's pictures in the chat. The small one came with the message (240 px) and is there at once, without a connection too; the sharp one takes
/// its place, of the same size, once it's here.
private struct SentPicture: View {
    let small: UIImage
    let item: String
    let n: Int
    let chat: ChatModel
    @State private var sharp: UIImage?

    private var online: Bool { chat.store?.connection == .online }

    var body: some View {
        Image(uiImage: sharp ?? chat.sentNow(item, n) ?? small).resizable().scaledToFill()
            .frame(width: ShownPicture.Place.square, height: ShownPicture.Place.square)
            .task(id: online) { if sharp == nil { sharp = await chat.sentPicture(item, n) } }
    }
}

struct UserBubble: View {
    let item: Item
    let chat: ChatModel
    /// The picture open full screen, if any; the zoom goes back to the one shown last.
    @State private var viewing = false
    @State private var page = 0
    @Namespace private var ns
    @Environment(\.taskMarkdown) private var taskMarkdown

    private var thumbs: [UIImage] {
        (item.images ?? []).compactMap { Data(base64Encoded: $0).flatMap(UIImage.init(data:)) }
    }

    var body: some View {
        HStack {
            Spacer(minLength: 48)
            VStack(alignment: .trailing, spacing: 6) {
                if let from = item.from, chat.task == nil || from != "Tasks" { // the app's own words in a task's conversation say nothing new
                    if let by = item.by {
                        AuthorLine(by: by, here: chat.meta.name)
                    } else {
                        Label(ServerText.show(from), systemImage: "arrow.turn.down.right")
                            .font(.ui(12.5, .medium)).foregroundStyle(Theme.violet)
                            .accessibilityIdentifier("message.from")
                    }
                }
                if let re = item.re { // what it answers is no longer right above it
                    Text(MD.inline(re, codeSize: 12.5))
                        .font(.ui(13.5)).foregroundStyle(Theme.muted).lineLimit(2).multilineTextAlignment(.leading)
                        .padding(.leading, 10)
                        .overlay(alignment: .leading) { Capsule().fill(Theme.aurora).frame(width: 2.5) }
                        .accessibilityIdentifier("message.re")
                }
                let thumbs = thumbs
                if !thumbs.isEmpty {
                    HStack(spacing: 6) {
                        ForEach(thumbs.indices, id: \.self) { n in
                            Button {
                                Haptics.tap()
                                page = n
                                viewing = true
                            } label: {
                                SentPicture(small: thumbs[n], item: item.id, n: n, chat: chat)
                                    .clipShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
                            }
                            .buttonStyle(.plain)
                            .matchedTransitionSource(id: n, in: ns) {
                                $0.clipShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
                            }
                        }
                    }
                    .fullScreenCover(isPresented: $viewing) {
                        ImageViewer(thumbs: thumbs.indices.map { chat.sentNow(item.id, $0) ?? thumbs[$0] }, page: $page) { n in await chat.fullImage(item: item.id, n: n) }
                            .navigationTransition(.zoom(sourceID: page, in: ns))
                    }
                    #if DEBUG
                    .task {
                        // -demoViewer: open the first message's picture full screen.
                        guard UserDefaults.standard.bool(forKey: "demoViewer") else { return }
                        try? await Task.sleep(for: .seconds(1.5))
                        viewing = true
                    }
                    #endif
                }
                ForEach(item.files ?? [], id: \.self) { f in
                    HStack(spacing: 10) {
                        Image(systemName: "doc.fill").font(.ui(17)).foregroundStyle(Theme.violet)
                        VStack(alignment: .leading, spacing: 1) {
                            Text(f.name).font(.ui(15, .medium)).foregroundStyle(Theme.text)
                                .lineLimit(1).truncationMode(.middle)
                            Text(f.sizeText).font(.ui(12)).foregroundStyle(Theme.muted)
                        }
                    }
                    .padding(.horizontal, 14)
                    .padding(.vertical, 10)
                    .background(Theme.userBubble, in: .rect(cornerRadius: 20, style: .continuous))
                }
                ForEach(item.secrets ?? [], id: \.self) { _ in
                    HStack(spacing: 10) {
                        Image(systemName: "key.fill").font(.ui(17)).foregroundStyle(Theme.accent)
                        VStack(alignment: .leading, spacing: 1) {
                            Text(tr("Secret", "Секрет")).font(.ui(15, .medium)).foregroundStyle(Theme.text)
                            Text(tr("Hidden from \(chat.meta.agent)", "Скрыт от \(chat.meta.agent)")).font(.ui(12)).foregroundStyle(Theme.muted)
                        }
                    }
                    .padding(.horizontal, 14)
                    .padding(.vertical, 10)
                    .background(Theme.userBubble, in: .rect(cornerRadius: 20, style: .continuous))
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("message.secret")
                }
                if let t = item.text, !t.isEmpty {
                    words(t)
                        .padding(.horizontal, 14)
                        .padding(.vertical, 10)
                        .background(Theme.userBubble, in: .rect(cornerRadius: 20, style: .continuous))
                }
                switch item.state {
                case "sending" where chat.waits(item):
                    Label(tr("No connection. It will go by itself.", "Нет связи. Отправится само."), systemImage: "clock")
                        .font(.ui(12)).foregroundStyle(Theme.muted)
                        .accessibilityIdentifier("message.waits")
                    NotSent(item: item, chat: chat)
                case "sending", "queued":
                    HStack(spacing: 10) {
                        Text(item.state == "queued" ? tr("Queued, \(chat.meta.agent) will read it next", "В очереди, \(chat.meta.agent) прочтёт следующим") : tr("Sending…", "Отправляется…"))
                            .font(.ui(12)).foregroundStyle(Theme.faint)
                        if chat.canTakeBack(item) { TakeBack(item: item, chat: chat) }
                    }
                case "failed":
                    Label(item.error.map(ServerText.show) ?? tr("Not sent", "Не отправлено"), systemImage: "exclamationmark.circle")
                        .font(.ui(12)).foregroundStyle(Theme.red)
                    if chat.canSendAgain(item) { NotSent(item: item, chat: chat) }
                default:
                    if let ts = item.ts {
                        Text(TimeStamp.clock(ts)).font(.ui(12).monospacedDigit()).foregroundStyle(Theme.faint)
                    }
                }
                if let why = chat.notTaken[item.id] {
                    Text(why).font(.ui(12)).foregroundStyle(Theme.muted).multilineTextAlignment(.trailing)
                        .accessibilityIdentifier("message.notTaken")
                }
            }
        }
        .opacity(item.state == "sending" ? 0.75 : 1)
    }

    /// As written; the task's own text at the start of its session is Markdown, if Claude or Codex wrote it.
    @ViewBuilder private func words(_ t: String) -> some View {
        if let task = taskMarkdown, !task.isEmpty, t.hasPrefix(task) {
            let more = t.dropFirst(task.count).trimmingCharacters(in: .whitespacesAndNewlines) // the user's answer after it
            VStack(alignment: .leading, spacing: 12) {
                MarkdownView(text: task, hugs: true)
                if !more.isEmpty { SaidWords(text: more) }
            }
        } else {
            let known = item.from == nil ? t : ServerText.message(t)
            if item.from != nil, known == t { // an agent's, from another chat or task
                MarkdownView(text: t, hugs: true)
            } else {
                SaidWords(text: known)
            }
        }
    }
}

/// Beside "Queued": back into the box, while the agent hasn't read it. In the line, so that nothing moves as it comes and goes.
private struct TakeBack: View {
    let item: Item
    let chat: ChatModel

    var body: some View {
        let going = chat.taking.contains(item.id)
        Button { Haptics.tap(); chat.takeBack(item) } label: {
            Text(going ? tr("Taking back…", "Забираем…") : tr("Take back", "Забрать"))
                .font(.ui(13, .medium)).foregroundStyle(going ? Theme.muted : Theme.link).fixedSize()
                .padding(.vertical, 14).padding(.leading, 8).contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .disabled(going)
        .padding(.vertical, -14).padding(.leading, -8)
        .accessibilityIdentifier("message.takeBack")
    }
}

/// Under a message that didn't go: once more, or away with it. One whose secret or file isn't on the device any more goes back into the box.
private struct NotSent: View {
    let item: Item
    let chat: ChatModel
    @State private var asking = false

    var body: some View {
        let mine = chat.unsent(item)
        VStack(alignment: .trailing, spacing: 4) {
            if let m = mine, !m.whole {
                Text(m.lostSecrets ? tr("Secrets aren't kept on this device: attach it again.", "Секреты не хранятся на этом устройстве: приложите его снова.")
                     : tr("The file wasn't kept: attach it again.", "Файл не сохранился: приложите его снова."))
                    .font(.ui(13)).foregroundStyle(Theme.muted).multilineTextAlignment(.trailing)
            }
            HStack(spacing: 8) {
                if mine != nil {
                    button(tr("Remove", "Убрать"), Theme.muted, "message.remove") { asking = true }
                }
                if let m = mine, !m.whole {
                    button(tr("Back to the field", "Вернуть в поле"), Theme.link, "message.toField") { chat.unsentToBox(item) }
                } else if item.state == "failed" {
                    button(tr("Send again", "Отправить ещё раз"), Theme.link, "message.again") { chat.sendAgain(item) }
                }
            }
        }
        .asks(tr("Remove this message?", "Убрать это сообщение?"), $asking, yes: tr("Remove", "Убрать"),
              note: tr("It wasn't sent, and it's only on this device.", "Оно не отправлено и есть только на этом устройстве.")) { chat.dropUnsent(item) }
    }

    private func button(_ title: String, _ color: Color, _ id: String, _ run: @escaping () -> Void) -> some View {
        Button { Haptics.tap(); run() } label: {
            Text(title).font(.ui(14, .medium)).foregroundStyle(color)
                .padding(.horizontal, 14).frame(height: 36)
                .background(Theme.raised, in: .capsule).contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier(id)
    }
}

extension EnvironmentValues {
    /// In a task's session: the task's text, when it's Markdown.
    @Entry var taskMarkdown: String? = nil
}

/// What Claude thought, in its own words: they say where the work is, so the row shows their start and
/// a tap the rest. Without words only a long pause is worth a row, "Thought for 24s": "Thought for
/// 1.1s" between all the steps said nothing (the user, Dec 24).
struct ThinkingRow: View {
    /// Thinking blocks that came one after another, shown as one.
    let run: [ItemBox]
    @State private var open = false
    /// The words don't fit in the closed row.
    @State private var more = false

    private static let lines = 3
    /// A pause without words shorter than this has no row.
    private static let pause = 10_000

    static func duration(_ run: [ItemBox]) -> Int { run.reduce(0) { $0 + ($1.item.durationMs ?? 0) } }

    /// While it streams without words, the status line below already says "Thinking".
    static func shows(_ run: [ItemBox]) -> Bool {
        run.contains { !($0.item.text ?? "").isEmpty }
            || run.last?.item.state != "streaming" && duration(run) >= pause
    }

    private func joined(_ part: (ItemBox) -> String) -> String {
        run.map { part($0).trimmingCharacters(in: .whitespacesAndNewlines) }.filter { !$0.isEmpty }.joined(separator: "\n\n")
    }

    var body: some View {
        let streaming = run.last?.item.state == "streaming"
        // A quiet line, not an answer: the marks of code and bold only get in the way.
        let text = joined { streaming ? $0.visibleText : $0.text ?? "" }
            .replacingOccurrences(of: "`", with: "").replacingOccurrences(of: "**", with: "")
        if text.isEmpty {
            if !streaming {
                HStack(spacing: 8) {
                    icon
                    Text(tr("Thought for ", "Думал ") + formatDuration(Self.duration(run))).font(.ui(14, .medium))
                }
                .foregroundStyle(Theme.muted)
            }
        } else {
            Button {
                guard more || open else { return }
                Haptics.tap()
                withAnimation(.spring(response: 0.35, dampingFraction: 0.86)) { open.toggle() }
            } label: {
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    icon
                    words(text)
                        .lineLimit(open ? nil : Self.lines)
                        .background {
                            // The same words unlimited, to know whether a tap has anything to open.
                            ViewThatFits(in: .vertical) {
                                words(text).hidden().onAppear { more = false }
                                Color.clear.onAppear { more = true }
                            }
                        }
                        .frame(maxWidth: .infinity, alignment: .leading)
                    if more || open {
                        Image(systemName: "chevron.right").font(.ui(10, .semibold))
                            .rotationEffect(.degrees(open ? 90 : 0))
                    }
                }
                .foregroundStyle(Theme.muted)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("thinking")
        }
    }

    private var icon: some View { Image(systemName: "sparkle").font(.ui(12)) }

    private func words(_ text: String) -> some View {
        Text(text).font(.ui(14.5)).lineSpacing(3).multilineTextAlignment(.leading)
    }
}

struct NoticeRow: View {
    let item: Item

    var body: some View {
        if let chat = item.chat, let about = item.summary {
            // A topic begun from a message: which, and the way there.
            Button {
                Haptics.tap()
                Push.shared.opened = chat
            } label: {
                AsideCard(title: ServerText.show(item.text ?? ""), text: about, opens: true)
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("notice.about")
        } else if let chat = item.chat {
            // A task moved to another project's chat: a tap opens it.
            Button {
                Haptics.tap()
                Push.shared.opened = chat
            } label: {
                HStack(spacing: 8) {
                    Image(systemName: "arrow.turn.up.right").font(.ui(12))
                    Text(ServerText.show(item.text ?? "")).font(.ui(14, .medium)).lineLimit(2).multilineTextAlignment(.leading)
                    Image(systemName: "chevron.right").font(.ui(10, .semibold)).foregroundStyle(Theme.muted)
                }
                .foregroundStyle(Theme.violet)
                .padding(.horizontal, 14)
                .padding(.vertical, 9)
                .background(Theme.surface, in: .capsule)
                .contentShape(.capsule)
            }
            .buttonStyle(.plain)
            .frame(maxWidth: .infinity)
            .accessibilityIdentifier("notice.chat")
        } else {
            notice
        }
    }

    private var notice: some View {
        let error = item.state == "error"
        return HStack(alignment: .firstTextBaseline, spacing: 8) {
            Image(systemName: error ? "exclamationmark.triangle" : "info.circle").font(.ui(12))
            SelectableText(text: ServerText.show(item.text ?? ""), size: 13.5, color: error ? Theme.red : Theme.muted)
        }
        .foregroundStyle(error ? Theme.red : Theme.muted)
        .frame(maxWidth: .infinity, alignment: error ? .leading : .center)
    }
}

struct TurnFooter: View {
    let item: Item
    /// The answer's text as Markdown, read when the copy button is pressed.
    let copy: () -> String
    let aloud: AloudButton
    /// Begins a topic from the answer; nil where there are none.
    var discuss: (() -> Void)? = nil
    @State private var copied = false
    @Environment(AppStore.self) private var store: AppStore?
    /// Broken off for want of a sign-in to this one: short, since the button is under the chat.
    private var signedOut: Engine? { store?.setsUpAgents == true ? Engine(signedOut: item.signin, item.error) : nil }

    /// The agent says it in English, whatever the app speaks; when it's back is said below.
    private func why(_ e: String) -> String {
        let ours = ServerText.show(e)
        return item.limit == true && item.until != nil && ours == e ? tr("The agent's limit is used up", "Лимит агента исчерпан") : ours
    }

    var body: some View {
        if let e = item.error, !e.isEmpty {
            VStack(alignment: .leading, spacing: 4) {
                Label(signedOut?.signedOutWords ?? why(e), systemImage: "exclamationmark.triangle").font(.ui(13)).foregroundStyle(Theme.red)
                if let until = item.until, item.goesOn == nil { // a limit; else LimitWait says it
                    TimelineView(.everyMinute) { t in
                        Text(Self.back(Date(timeIntervalSince1970: until), now: t.date))
                            .font(.ui(13)).foregroundStyle(Theme.muted)
                            .fixedSize(horizontal: false, vertical: true)
                    }
                }
                PayLink(at: item.pay)
            }
            .accessibilityElement(children: Paying.shown && item.pay != nil ? .contain : .combine)
            .accessibilityIdentifier("turn.error")
        } else if let ms = item.durationMs, ms > 0 {
            // When the answer finished, then how long it took and what it cost, and a button that
            // copies the whole answer (a selection can't span its code blocks and quotes).
            let parts = [item.ts.map(TimeStamp.clock), formatDuration(ms),
                         item.costUsd.flatMap { $0 >= 0.01 ? String(format: "$%.2f", $0) : $0 >= 0.00005 ? String(format: "$%.4f", $0) : nil }]
            HStack(spacing: 10) {
                Text(parts.compactMap { $0 }.joined(separator: " · "))
                    .font(.ui(12).monospacedDigit())
                    .foregroundStyle(Theme.faint)
                Button(action: copyAnswer) {
                    Image(systemName: copied ? "checkmark" : "doc.on.doc")
                        .font(.ui(12, .medium))
                        .foregroundStyle(copied ? Theme.accent : Theme.faint)
                        .contentTransition(.symbolEffect(.replace))
                        .frame(width: 32, height: 28)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel(tr("Copy answer", "Скопировать ответ"))
                .padding(.vertical, -6)
                aloud
                if let discuss {
                    Button(action: discuss) {
                        Image(systemName: "bubble.left.and.text.bubble.right").font(.ui(12, .medium)).foregroundStyle(Theme.faint)
                            .frame(width: 32, height: 28)
                            .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(tr("Discuss separately", "Обсудить отдельно"))
                    .accessibilityIdentifier("answer.discuss")
                    .padding(.vertical, -6)
                    .padding(.leading, -6)
                }
            }
            .dynamicTypeSize(...Fonts.largestControls)
        }
    }

    /// When the limit is back.
    static func back(_ d: Date, now: Date) -> String {
        guard d > now else { return tr("It has reset: send the message again", "Лимит уже обновился: отправьте сообщение ещё раз") }
        return d.timeIntervalSince(now) < 86400 ? tr("Resets at ", "Обновится в ") + TimeStamp.clock(d) + SessionSheet.inTime(d)
            : tr("Resets ", "Обновится: ") + SessionSheet.day(d, now: now)
    }

    private func copyAnswer() {
        let text = copy()
        guard !text.isEmpty else { return }
        // Markdown as it came: code keeps its fences, so it pastes whole into another chat.
        UIPasteboard.general.string = text
        Haptics.tap()
        withAnimation { copied = true }
        Task {
            try? await Task.sleep(for: .seconds(1.5))
            withAnimation { copied = false }
        }
    }
}

/// The light at the end of the conversation while Claude works.
struct WorkingLine: View {
    let state: ChatState

    var body: some View {
        HStack(spacing: 10) {
            Beacon(mode: state.status == "waiting" ? .waiting : .working, size: 8)
            Text(label)
                .font(.ui(14, .medium))
                .foregroundStyle(Theme.muted)
                .lineLimit(1)
                .contentTransition(.opacity)
                .animation(.easeInOut(duration: 0.2), value: label)
            Spacer()
            if let start = state.turnStart {
                TimelineView(.periodic(from: .now, by: 1)) { ctx in
                    Text(formatDuration(Int(ctx.date.timeIntervalSince(start) * 1000) / 1000 * 1000))
                        .font(.ui(12).monospacedDigit())
                        .foregroundStyle(Theme.faint)
                }
            }
        }
    }

    private var label: String {
        if let a = state.words { return a }
        switch state.status {
        case "starting": return tr("Starting Claude", "Запускаю Claude")
        case "thinking": return tr("Thinking", "Думает")
        case "writing": return tr("Writing", "Пишет")
        case "waiting": return tr("Waiting for you", "Ждёт вас")
        default: return tr("Working", "Работает")
        }
    }
}

/// Every message has its time under it; a quiet label names the day above the first message
/// of each day, as messengers do.
struct TimeStamp: View {
    let date: Date

    /// A step of an answer that ends a minute or more after the last time shown gets its own.
    static let stepGap: TimeInterval = 60

    /// For each item: the day label above it, and the time under a step that ended a minute or
    /// more after the last time on screen (the answer's last step has the footer instead).
    static func marks(_ items: [Item]) -> [(day: Date?, step: Date?)] {
        var last: Date?   // the last item's time, for days
        var shown: Date?  // the last time on screen: a message, an answer's footer, a step
        return items.indices.map { i in
            let it = items[i]
            guard let ts = it.ts else { return (nil, nil) }
            defer { last = ts }
            var day: Date? = ts
            if let last, Calendar.current.isDate(ts, inSameDayAs: last) { day = nil }
            var step: Date?
            switch it.kind {
            case "user", "turn":
                shown = ts
            default:
                let end = ts.addingTimeInterval(Double(it.durationMs ?? 0) / 1000)
                let last = i + 1 == items.count || items[i + 1].kind == "turn" || items[i + 1].kind == "user"
                if !last, it.state != "running", it.state != "streaming",
                   let s = shown, end.timeIntervalSince(s) >= stepGap {
                    step = end
                    shown = end
                }
            }
            return (day, step)
        }
    }

    var body: some View {
        Text(Self.day(date))
            .font(.ui(12.5, .medium))
            .foregroundStyle(Theme.faint)
            .frame(maxWidth: .infinity)
            .accessibilityIdentifier("chat.timestamp")
    }

    /// "Wednesday", "Wed, 3 December": a label of its own, so with a capital in Russian too.
    private static func label(_ template: String, _ d: Date) -> String {
        let t = Language.shared.dates(template).string(from: d)
        return t.prefix(1).uppercased() + t.dropFirst()
    }

    static func clock(_ d: Date) -> String { Language.shared.dates("jmm").string(from: d) }

    /// "Yesterday", "Friday, 26 December": the date always there, for what's looked at days later. From midnight,
    /// as the clock beside it; the lists of done tasks (`DoneDays.title`) begin their day at 5:00.
    static func dated(_ d: Date, now: Date = .now) -> String {
        let cal = Calendar.current
        if cal.isDateInToday(d) || cal.isDateInYesterday(d) { return day(d, now: now) }
        return label(cal.isDate(d, equalTo: now, toGranularity: .year) ? "EEEEdMMMM" : "dMMMMy", d)
    }

    static func day(_ d: Date, now: Date = .now) -> String {
        let cal = Calendar.current
        if cal.isDateInToday(d) { return tr("Today", "Сегодня") }
        if cal.isDateInYesterday(d) { return tr("Yesterday", "Вчера") }
        if let days = cal.dateComponents([.day], from: cal.startOfDay(for: d), to: cal.startOfDay(for: now)).day, days < 7 {
            return label("EEEE", d)
        }
        return cal.isDate(d, equalTo: now, toGranularity: .year) ? label("EEEdMMMM", d) : label("dMMMMy", d)
    }
}
