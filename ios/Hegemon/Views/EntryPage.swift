import SwiftUI

/// What an entry of the inbox needs, said the same everywhere.
struct NeedBadge: View {
    let entry: InboxEntry
    var body: some View {
        let on = entry.waits, stands = entry.closed == nil || entry.kind == "notice"
        Label(entry.kind == "notice" ? tr("Important", "Важное") : stands ? entry.needs : tr("Closed", "Закрыт"), systemImage: stands ? entry.icon : entry.endedIcon)
            .font(.ui(12.5, .semibold)).foregroundStyle(on ? Theme.attention : Theme.muted)
            .padding(.horizontal, 9).padding(.vertical, 4)
            .background((on ? Theme.attention : Theme.muted).opacity(0.13), in: Capsule())
            .fixedSize()
            .accessibilityIdentifier("entry.need")
    }
}

/// A question, a request for a permission or an important notice, whole, for somebody who has read nothing else, with its comments below. A task's is the
/// task's own page (TaskDetails).
struct EntryPage: View {
    let id: String
    let chat: ChatModel
    /// Says an error that came once the page was closed.
    let late: (String) -> Bool
    @Environment(AppStore.self) private var store
    @Leaving private var dismiss
    @State private var whole: AppStore.EntryWhole?
    /// Written here, till the computer has them.
    @State private var mine: [Comment] = []
    @State private var problem: String?
    @State private var error: String?
    @State private var said = false
    @State private var signing: Engine?

    private var entry: InboxEntry? {
        guard var e = store.inbox?.open.first(where: { $0.id == id }) ?? whole?.entry else { return nil }
        if let w = whole?.entry, w.closed != nil { e = w }
        return e
    }
    private var comments: [Comment] {
        let theirs = whole?.comments ?? [], ids = Set(theirs.map(\.id))
        return theirs + mine.filter { !ids.contains($0.id) }
    }
    /// The last word is yours and no answer has come.
    private var answering: Bool {
        guard let e = entry, e.closed == nil || whole?.comments?.isEmpty == false else { return false }
        return e.busy == true || (comments.last.map { $0.by.kind == "user" && $0.state != "failed" && $0.decided != true && Date.now.timeIntervalSince($0.date) < 600 } ?? false)
    }

    var body: some View {
        ScrollViewReader { scroll in
            ScrollView {
                Group {
                    if let e = entry { page(e) } else if let problem {
                        Text(problem).font(.ui(15)).foregroundStyle(Theme.muted).padding(.top, 20)
                    } else {
                        ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.top, 60)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 22).padding(.top, 12).padding(.bottom, 20)
                .readable()
            }
            .environment(\.replyBox, entry.map(talks) == true ? Composer.draftKey(store.mac?.id, "entry:" + id) : nil)
            .simultaneousGesture(TapGesture().onEnded { hideKeyboard() }) // not .onTapGesture: the system's Paste on a card gets no touch under it
            .scrollDismissesKeyboard(.immediately)
            .onChange(of: comments.last?.id) { _, last in
                guard said, let last else { return }
                let anchor: UnitPoint = comments.last?.by.kind == "user" ? .center : .top
                Task { // once it has its height: before that the page is as short as it was, and a long answer stayed under the field
                    try? await Task.sleep(for: .milliseconds(80))
                    withAnimation(.smooth(duration: 0.4)) { scroll.scrollTo("comment-" + last, anchor: anchor) }
                }
            }
        }
        .safeAreaInset(edge: .bottom, spacing: 0) {
            if let e = entry, talks(e) {
                Composer(project: chat.meta.project, agent: store.engine(of: e), chatID: chat.id, busy: false, onSend: { say(e, $0, Enclosed(images: $1, files: $2, secrets: $3)) },
                         draftID: "entry:" + id, placeholderText: tr("Write a comment", "Написать комментарий"))
                    .readable()
            }
        }
        .ignoresSafeArea(.keyboard, edges: .bottom)
        .pageGround()
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .topBarLeading) { CloseBack() }
            if let e = entry, e.closed == nil, e.kind == "question" {
                ToolbarItem(placement: .topBarTrailing) {
                    Menu {
                        Button(tr("Leave it unanswered", "Оставить без ответа"), systemImage: "xmark") { act { await store.drop(e) } }
                    } label: { Image(systemName: "ellipsis").font(.ui(16, .semibold)).foregroundStyle(Theme.text) }
                        .accessibilityLabel(tr("More", "Ещё"))
                        .accessibilityIdentifier("entry.menu")
                }
            }
        }
        .edgeBack(true)
        .taskLinks(chat)
        .connects($signing, store, anew: true)
        .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) { Button("OK") {} } message: { Text(error ?? "") }
        .task(id: Key(row: store.inbox?.open.first { $0.id == id }, online: store.connection == .online)) { await load() }
        // While an answer is awaited; its words come only whole.
        .task(id: answering) {
            while answering, !Task.isCancelled {
                try? await Task.sleep(for: .seconds(2.5))
                if !Task.isCancelled { await load() }
            }
        }
        .onChange(of: entry?.id, initial: true) { // seen: it needs nothing else
            if let e = entry, e.kind == "notice", e.closed == nil { Task { await store.read(e) } }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("entry.page")
    }

    /// There's an agent to ask about it: with a field, and only then the words that one can ask.
    private func talks(_ e: InboxEntry) -> Bool { e.kind != "stopped" && e.kind != "signin" && e.item != nil }

    private struct Key: Equatable { let row: InboxEntry?, online: Bool }

    private func load() async {
        do {
            let w = try await store.inboxEntry(id)
            withAnimation(whole == nil ? nil : .smooth(duration: 0.3)) {
                whole = w
                let ids = Set((w.comments ?? []).map(\.id))
                mine.removeAll { ids.contains($0.id) }
            }
        } catch {
            if !Task.isCancelled, entry == nil { problem = error.localizedDescription }
        }
    }

    @ViewBuilder private func page(_ e: InboxEntry) -> some View {
        VStack(alignment: .leading, spacing: 18) {
            VStack(alignment: .leading, spacing: 10) {
                HStack(spacing: 8) {
                    Text(e.place).font(.ui(15, .semibold)).foregroundStyle(Theme.violet).lineLimit(1)
                    Spacer(minLength: 8)
                    NeedBadge(entry: e)
                }
                AuthorLine(by: e.by, here: e.project, at: e.date)
            }
            if e.kind == "notice", let card = e.brief?.secret, let item = e.item {
                GivenSecret(chat: e.chat, item: item, card: card)
            } else if e.kind == "notice" {
                RichQuestion(text: e.asks)
                SharedPictures(entry: e.id, list: e.pictures ?? [])
            }
            if let h = happened(e) { part(e.brief?.secret != nil && e.kind == "notice" ? tr("From the task", "Из задачи") : tr("What happened", "Что произошло"), h, "happened") }
            if let n = e.brief?.need, e.brief?.secret == nil { // the card says it
                part(tr("What is needed from you", "Что нужно от вас"), n, "wants")
            }
            if e.kind == "notice" {
            } else if e.closed == nil { asks(e) } else {
                RichQuestion(text: e.asks)
                SharedPictures(entry: e.id, list: e.pictures ?? [])
                if let c = e.command, !c.isEmpty { OutputBox(text: c, color: Theme.codeText, limit: 14) }
            }
            if e.brief?.secret?.asks == true {
                part(tr("What follows", "Что будет дальше"), tr("Once the key is here, the work goes on by itself. Until then it waits.", "Как только ключ будет здесь, работа пойдёт дальше сама. До этого она ждёт."), "then")
            } else if let t = e.brief?.then ?? allowed(e) { part(tr("What follows", "Что будет дальше"), t, "then") }
            if let a = e.brief?.advice { part(tr("The agent's advice", "Совет агента"), a, "advice") }
            if let s = e.ended, e.kind != "notice" {
                Label(s, systemImage: e.endedIcon).font(.ui(15, .medium)).foregroundStyle(e.how == "allowed" || e.how == "answered" ? Theme.accent : Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
                    .accessibilityIdentifier("entry.ended")
            }
            if let item = e.item { toChat(item) }
            if talks(e) || !comments.isEmpty { CommentsFeed(comments: comments, chat: chat, answering: answering ? e.by : nil, open: e.closed == nil && e.waits) }
        }
        .animation(.snappy, value: e)
    }

    /// The parts; for one asked without them, what its message says before the question.
    private func happened(_ e: InboxEntry) -> String? {
        if let h = e.brief?.happened, !h.isEmpty { return ServerText.show(h) }
        guard e.kind == "question", let it = whole?.item, it.question != nil else { return nil }
        let rest = QuestionPicture.without(it.rest).trimmingCharacters(in: .whitespacesAndNewlines) // they stand at the question
        return rest.isEmpty ? nil : rest
    }

    /// What follows a permission is the same each time, so it's there also when the agent hasn't said it.
    private func allowed(_ e: InboxEntry) -> String? {
        guard e.need == "allow", e.closed == nil, e.command?.isEmpty == false else { return nil }
        return tr("If you allow it, the step runs once and the work goes on. If not, it doesn't run. Until you answer, it waits.",
                  "Если разрешить, шаг выполнится один раз, и работа пойдёт дальше. Если нет, он не выполнится. Пока ответа нет, шаг ждёт.")
    }

    @ViewBuilder private func part(_ name: String, _ text: String, _ id: String) -> some View {
        if !text.isEmpty {
            VStack(alignment: .leading, spacing: 5) {
                Text(name).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted).accessibilityAddTraits(.isHeader)
                MarkdownView(text: text)
            }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("entry." + id)
        }
    }

    /// What is asked, and the buttons.
    @ViewBuilder private func asks(_ e: InboxEntry) -> some View {
        if e.kind == "ask", let it = whole?.item, it.tool == "AskUserQuestion" {
            AskCard(item: it, chat: chat, done: { dismiss() })
        } else {
            VStack(alignment: .leading, spacing: 14) {
                RichQuestion(text: e.asks)
                SharedPictures(entry: e.id, list: (e.pictures ?? []).filter { $0.reply == nil })
                if let c = e.command, !c.isEmpty {
                    OutputBox(text: c, color: Theme.codeText, limit: 14).accessibilityIdentifier("entry.command")
                }
                switch e.kind {
                case _ where e.brief?.secret?.asks == true:
                    if let card = e.brief?.secret {
                        KeyForm(card: card, everywhere: e.project.isEmpty) { value, shared, id in
                            hideKeyboard()
                            let wrong = await store.give(value, shared: shared, for: e.id, chat: e.chat, clientID: id)
                            if wrong == nil { dismiss() }
                            return wrong
                        }
                    }
                case "ask":
                    HStack(spacing: 10) {
                        Button { if let it = whole?.item { act { await store.answer(e, it, allow: false) } } } label: { Text(tr("Don't allow", "Не разрешать")).frame(maxWidth: .infinity) }
                            .buttonStyle(QuietButton()).accessibilityIdentifier("entry.deny")
                        Button { if let it = whole?.item { act { await store.answer(e, it, allow: true) } } } label: { Text(tr("Allow", "Разрешить")).frame(maxWidth: .infinity) }
                            .buttonStyle(AmberButton()).accessibilityIdentifier("entry.allow")
                    }
                    .disabled(whole?.item == nil)
                case "signin":
                    if store.setsUpAgents, let a = Engine.allCases.first(where: { $0.agentID == e.signin }) {
                        Button { Haptics.tap(); signing = a } label: { Text(tr("Sign in", "Войти")).frame(maxWidth: .infinity) }
                            .buttonStyle(AmberButton()).accessibilityIdentifier("entry.signin")
                    }
                case "stopped":
                    Button { act { await store.goOn(e) } } label: { Text(tr("Let the tasks go on", "Продолжить задачи")).frame(maxWidth: .infinity) }
                        .buttonStyle(AmberButton()).accessibilityIdentifier("entry.goOn")
                default:
                    if let r = e.replies, !r.isEmpty { PictureReplies(entry: e.id, pictures: e.pictures ?? [], replies: r) { reply in act { await store.answer(e, reply) } } }
                }
            }
        }
    }

    private func toChat(_ item: String) -> some View {
        Button {
            Haptics.tap()
            hideKeyboard()
            Push.shared.goTo = (chat.id, item)
            Push.shared.opened = chat.id
        } label: {
            HStack(spacing: 7) {
                Image(systemName: "text.bubble").font(.ui(13, .semibold))
                Text(tr("Show it in the chat", "Показать в чате"))
                Image(systemName: "chevron.right").font(.ui(10.5, .semibold)).foregroundStyle(Theme.faint)
            }
            .font(.ui(14.5, .medium)).foregroundStyle(Theme.violet)
            .padding(.vertical, 6).contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("entry.toChat")
    }

    /// A decision: the page goes, back to where it was opened.
    private func act(_ go: @escaping () async -> String?) {
        Haptics.send()
        hideKeyboard()
        dismiss()
        Task {
            guard let e = await go() else { return }
            try? await Task.sleep(for: .milliseconds(600))
            if !late(e) { error = e }
        }
    }

    private func say(_ e: InboxEntry, _ text: String, _ with: Enclosed) {
        let place = "say:" + id
        let cid = SameAgain.id(place, text, with), uid = "u-" + cid
        Haptics.send()
        said = true
        let n = with.images.count + with.secrets.count
        let att = n + with.files.count == 0 ? nil : Attached(pictures: with.images.count, files: with.files.map { FileRef(name: $0.name, size: $0.data.count) }, secrets: with.secrets.count)
        withAnimation(.smooth(duration: 0.3)) { mine.append(Comment(id: uid, at: Date.now.timeIntervalSince1970 * 1000, by: .user, kind: "say", text: text, with: att, state: "sending")) }
        Task {
            let failed = await Drafts.send(text, with, from: Composer.draftKey(store.mac?.id, "entry:" + id)) {
                do { try await store.comment(chat: e.chat, item: e.item ?? "", text, with, clientID: cid); SameAgain.arrived(place); return nil } catch { return error.localizedDescription }
            }
            if let failed {
                mine.removeAll { $0.id == uid } // the words are back in the box
                error = failed
            } else if let i = mine.firstIndex(where: { $0.id == uid }) { mine[i].state = nil }
            await load()
        }
    }
}

/// An important notice in the feed.
struct ImportantCard: View {
    let item: Item
    let chat: ChatModel

    var body: some View {
        Button { Haptics.tap(); hideKeyboard(); chat.tappedEntry = "n/\(chat.id)/\(item.id)" } label: {
            HStack(alignment: .top, spacing: 11) {
                Image(systemName: "info.circle.fill").font(.ui(16)).foregroundStyle(Theme.accent)
                VStack(alignment: .leading, spacing: 4) {
                    Text(tr("Important", "Важное")).font(.ui(12.5, .semibold)).foregroundStyle(Theme.accent)
                    Text(MD.plain(item.text ?? "")).font(.ui(15.5, .medium)).foregroundStyle(Theme.text)
                    if let h = item.input?["happened"]?.string, !h.isEmpty { Text(MD.plain(h)).font(.ui(14)).foregroundStyle(Theme.muted).lineLimit(3) }
                    PictureThumbs(entry: "n/\(chat.id)/\(item.id)", list: QuestionPicture.list(item.input?["pictures"]))
                }
                Spacer(minLength: 4)
                Image(systemName: "chevron.right").font(.ui(11, .semibold)).foregroundStyle(Theme.faint)
            }
            .multilineTextAlignment(.leading)
            .padding(14)
            .background(Theme.surface, in: .rect(cornerRadius: 18, style: .continuous))
            .overlay(RoundedRectangle(cornerRadius: 18, style: .continuous).strokeBorder(Theme.accent.opacity(0.35)))
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("notice.important")
    }
}
