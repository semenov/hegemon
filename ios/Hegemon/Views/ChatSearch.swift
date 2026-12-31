import SwiftUI

// Search in one chat (docs/chat-ui.md, Search in a chat). The computer looks through all of the chat, its old part too, which the app doesn't have
// (backend/chat_search.go). What's found opens on a screen of its own, a piece of the conversation: the chat keeps its place and its scroll.

struct FoundMessage: Decodable, Identifiable, Hashable {
    let id: String
    let ts: Date
    /// The user's own; else `by`, or the chat's agent.
    let mine: Bool?
    let by: Author?
    let found: String

    func who(in chat: ChatMeta) -> String { mine == true ? Author.user.words : by.map { $0.words(here: chat.name) } ?? chat.agent }
}

/// What's looked for, as the computer reads it: every word, ё as е; and where it stands in a text.
struct SearchWords: Equatable, Hashable {
    let words: [String]
    init(_ query: String) { words = Self.plain(query).split(whereSeparator: \.isWhitespace).map(String.init) }

    /// Of the same length as before, for the places in it to be those in the text.
    private static func plain(_ s: String) -> String { s.replacingOccurrences(of: "ё", with: "е").replacingOccurrences(of: "Ё", with: "Е") }

    /// All the places: of the words together, or, if they stand nowhere so, of each.
    func places(in text: String) -> [NSRange] {
        guard !words.isEmpty else { return [] }
        let s = Self.plain(text) as NSString
        func all(_ w: String) -> [NSRange] {
            var out: [NSRange] = [], from = 0
            while from < s.length {
                let r = s.range(of: w, options: .caseInsensitive, range: NSRange(location: from, length: s.length - from))
                guard r.location != NSNotFound, r.length > 0 else { break }
                out.append(r)
                from = NSMaxRange(r)
            }
            return out
        }
        let together = all(words.joined(separator: " "))
        return together.isEmpty ? words.flatMap(all).sorted { $0.location < $1.location } : together
    }

    /// For a row of the list, the places in it bright.
    func shown(_ text: String) -> AttributedString {
        let out = NSMutableAttributedString(string: text)
        for r in places(in: text) {
            out.addAttributes([.foregroundColor: UIColor(Theme.text), .backgroundColor: UIColor(Theme.violet).withAlphaComponent(0.35)], range: r)
        }
        return (try? AttributedString(out, including: \.uiKit)) ?? AttributedString(text)
    }
}

extension NSAttributedString.Key {
    static let searchMark = NSAttributedString.Key("hegemon.searchMark")
}

extension EnvironmentValues {
    /// Words to mark in the texts below: what a search has found.
    @Entry var searchWords: SearchWords?
}

extension UITextView {
    /// Only colors: nothing is laid out anew.
    func mark(_ w: SearchWords?) {
        guard let w, textStorage.length > 0 else { return }
        let places = w.places(in: textStorage.string)
        guard !places.isEmpty else { return }
        textStorage.beginEditing()
        for r in places { textStorage.addAttributes([.searchMark: true, .backgroundColor: UIColor(Theme.violet).withAlphaComponent(0.45)], range: r) }
        textStorage.endEditing()
    }

    /// Where the first marked words stand, in the view.
    var firstMark: CGRect? {
        var at: NSRange?
        textStorage.enumerateAttribute(.searchMark, in: NSRange(location: 0, length: textStorage.length)) { v, r, stop in
            if v != nil { at = r; stop.pointee = true }
        }
        guard let at, let a = position(from: beginningOfDocument, offset: at.location), let b = position(from: a, offset: at.length), let r = textRange(from: a, to: b) else { return nil }
        let rect = firstRect(for: r)
        return rect.isNull || rect.isInfinite ? nil : rect
    }
}

/// The search's page, over the chat (`TaskOver.search`).
struct ChatSearch: View {
    let chat: ChatModel
    @State private var path: [FoundMessage] = []
    @State private var query = ""
    @State private var found: [FoundMessage]?
    /// What `found` is for.
    @State private var words = SearchWords("")
    @State private var next = ""
    @State private var problem: String?
    @State private var again = 0
    @FocusState private var typing: Bool
    @Environment(AppStore.self) private var store
    private var aside = Beside()

    init(chat: ChatModel) { self.chat = chat }

    private var asked: String { query.trimmingCharacters(in: .whitespacesAndNewlines) }

    var body: some View {
        NavigationStack(path: $path) {
            VStack(spacing: 0) {
                SearchField(query: $query, hint: tr("Words from any message", "Слова из любого сообщения"), id: "chatsearch", typing: $typing, ground: .clear)
                results
            }
            .frame(maxHeight: .infinity, alignment: .top)
            .pageGround()
            .navigationTitle(tr("Search in the chat", "Поиск по чату"))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar { ToolbarItem(placement: .topBarLeading) { CloseBack(list: true) } }
            .edgeBack(path.isEmpty)
            .navigationDestination(for: FoundMessage.self) { m in
                ChatPlace(chat: chat, found: m, words: words)
                    .environment(store)
                    .pushed(aside)
                    .besideList(aside.list)
            }
        }
        .tint(Theme.accent)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
        .onAppear { if path.isEmpty, found == nil { typing = true } }
        .task(id: "\(again) \(asked)") { await find() }
    }

    private struct Page: Decodable { let found: [FoundMessage]; let next: String }

    private func ask(_ q: String, before: String = "") async throws -> Page {
        let data = try await store.call("GET", "/api/chats/\(chat.id)/search?q=\(ChatModel.query(q))&before=\(ChatModel.query(before))", timeout: 40)
        return try Coding.decoder.decode(Page.self, from: data)
    }

    private func find() async {
        let q = asked
        problem = nil
        guard !q.isEmpty else { (found, next) = (nil, ""); return }
        try? await Task.sleep(for: .milliseconds(250))
        guard !Task.isCancelled else { return }
        do {
            let p = try await ask(q)
            guard !Task.isCancelled else { return }
            (found, next, words) = (p.found, p.next, SearchWords(q))
        } catch {
            guard !Task.isCancelled else { return }
            (found, next, problem) = (nil, "", error.localizedDescription)
        }
    }

    private func more() async {
        let q = asked, from = next
        guard let p = try? await ask(q, before: from), q == asked, from == next, let have = found else { return }
        (found, next) = (have + p.found, p.next)
    }

    private var results: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: 10) {
                if let problem {
                    VStack(spacing: 14) {
                        note(problem)
                        Button(tr("Try again", "Попробовать снова")) { again += 1 }.font(.ui(15, .medium)).foregroundStyle(Theme.link).buttonStyle(.plain)
                    }
                    .frame(maxWidth: .infinity)
                } else if let found {
                    if found.isEmpty { note(tr("Nothing found", "Ничего не нашлось")) }
                    ForEach(found) { m in
                        Button { Haptics.tap(); hideKeyboard(); path = [m] } label: { row(m) }
                            .buttonStyle(.plain)
                            .accessibilityIdentifier("chatsearch.found")
                    }
                    if !next.isEmpty {
                        ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).frame(height: 50)
                            .id(next)
                            .task { await more() }
                    }
                } else if !asked.isEmpty {
                    ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.top, 40)
                }
            }
            .padding(.horizontal, 16).padding(.top, 4).padding(.bottom, 24)
            .readable()
        }
        .scrollDismissesKeyboard(.immediately)
    }

    private func note(_ s: String) -> some View {
        Text(s).font(.ui(15)).foregroundStyle(Theme.muted).multilineTextAlignment(.center)
            .frame(maxWidth: .infinity).padding(.top, 40)
    }

    private func row(_ m: FoundMessage) -> some View {
        VStack(alignment: .leading, spacing: 5) {
            HStack(spacing: 8) {
                Text(m.who(in: chat.meta)).font(.ui(13.5, .semibold)).foregroundStyle(m.mine == true ? Theme.text : Theme.violet).lineLimit(1)
                Spacer(minLength: 0)
                Text(TimeStamp.moment(m.ts)).font(.ui(12.5).monospacedDigit()).foregroundStyle(Theme.faint).fixedSize()
            }
            Text(words.shown(MD.plain(m.found))).font(.ui(15)).foregroundStyle(Theme.muted).lineLimit(4).multilineTextAlignment(.leading)
        }
        .padding(14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.raised, in: .rect(cornerRadius: 16, style: .continuous))
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
    }
}

/// The conversation around a found message, as it was: to read, with more of it above and below. Its words are marked.
struct ChatPlace: View {
    let chat: ChatModel
    let found: FoundMessage
    let words: SearchWords
    @State private var talk: ChatModel?
    @State private var over: TaskOver?
    @State private var position = ScrollPosition(edge: .top)
    @State private var end = ChatEnd() // for its scroll view
    @State private var geo = ScrollGeo()
    /// Before something went in above: what's on the screen stays (as in the chat).
    @State private var keep: (offset: CGFloat, height: CGFloat)?
    @State private var loading: ChatModel.Side?
    /// Where the found row stands, till the screen has come to it.
    @State private var row = CGRect.zero
    @State private var landed = false
    @State private var lit = true
    private static let column = "place.column"

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                NoScrollToTop(end: end, taps: true).frame(width: 0, height: 0)
                if let talk {
                    if talk.loaded { rows(talk) } else if let e = talk.partError {
                        VStack(spacing: 14) {
                            Text(e).font(.ui(15)).foregroundStyle(Theme.muted).multilineTextAlignment(.center)
                            Button(tr("Try again", "Попробовать снова")) { Task { await load(talk) } }.font(.ui(15, .medium)).foregroundStyle(Theme.link).buttonStyle(.plain)
                        }
                        .frame(maxWidth: .infinity).padding(.top, 60)
                    }
                }
            }
            .padding(.horizontal, 16).padding(.top, 12).padding(.bottom, 24)
            .readable()
            .coordinateSpace(.named(Self.column))
            .opacity(landed || talk?.loaded != true ? 1 : 0)
        }
        .overlay { if !landed, talk?.partError == nil { ProgressView().tint(Theme.muted) } }
        .scrollPosition($position)
        .defaultScrollAnchor(.top, for: .sizeChanges)
        .onScrollGeometryChange(for: CGPoint.self) { g in
            CGPoint(x: g.contentOffset.y + g.contentInsets.top, y: g.contentSize.height)
        } action: { _, p in
            geo.at(p.x, of: p.y)
        }
        .onScrollGeometryChange(for: CGFloat.self) { $0.contentSize.height } action: { _, new in
            guard let k = keep, new != k.height else { return }
            keep = nil
            jump(to: k.offset + new - k.height)
        }
        .overlay(alignment: .topTrailing) { AloudPill() }
        .background(Theme.ground)
        .navigationTitle(TimeStamp.dated(found.ts))
        .navigationBarTitleDisplayMode(.inline)
        .taskLinks(chat)
        .taskOver($over)
        .onChange(of: talk?.tappedTask) { _, id in
            guard let id else { return }
            talk?.tappedTask = nil
            over = TaskOver(chat: chat, task: id)
        }
        .onChange(of: talk?.tappedEntry) { _, id in
            guard let id else { return }
            talk?.tappedEntry = nil
            var o = TaskOver(chat: chat)
            o.entry = id
            over = o
        }
        .task {
            guard talk == nil, let t = chat.piece() else { return }
            talk = t
            await load(t)
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("chat.place")
    }

    private func load(_ t: ChatModel) async {
        await t.loadPiece(around: found.id)
        guard t.loaded else { return }
        try? await Task.sleep(for: .milliseconds(120)) // the rows are laid out
        land()
        withAnimation(.easeOut(duration: 0.15)) { landed = true }
        try? await Task.sleep(for: .seconds(1.4))
        withAnimation(.easeOut(duration: 0.6)) { lit = false }
    }

    /// To the found words: the message from its beginning, or, if they're far down in a long one, to them.
    private func land() {
        guard let v = end.view, row != .zero else { return }
        v.layoutIfNeeded()
        let seen = v.bounds.height - v.adjustedContentInset.top - v.adjustedContentInset.bottom
        var y = row.minY - 40
        if let mark = Self.mark(in: v), mark - row.minY > seen * 0.6 { y = mark - seen * 0.35 }
        jump(to: min(max(0, y), max(0, v.contentSize.height - seen)))
    }

    /// The first marked words among all the texts in it, in the scroll's content.
    private static func mark(in v: UIScrollView) -> CGFloat? {
        var best: CGFloat?
        func look(_ x: UIView) {
            if let t = x as? UITextView, let r = t.firstMark {
                let y = t.convert(r, to: v).minY
                if y < best ?? .infinity { best = y }
            }
            for s in x.subviews { look(s) }
        }
        look(v)
        return best
    }

    private func jump(to y: CGFloat) {
        var t = Transaction()
        t.disablesAnimations = true
        withTransaction(t) { position.scrollTo(y: y) }
    }

    private func more(_ side: ChatModel.Side, _ talk: ChatModel) {
        guard loading == nil else { return }
        Haptics.tap()
        loading = side
        Task { @MainActor in
            defer { loading = nil }
            await talk.loadPiece(side) { if side == .before { keep = (geo.offset, geo.height) } }
        }
    }

    private func moreButton(_ side: ChatModel.Side, _ talk: ChatModel) -> some View {
        Button { more(side, talk) } label: {
            Text(side == .before ? tr("Show earlier", "Показать раньше") : tr("Show later", "Показать дальше")).font(.ui(14, .medium)).foregroundStyle(Theme.muted)
                .opacity(loading == side ? 0 : 1)
                .overlay { if loading == side { ProgressView().controlSize(.mini).tint(Theme.muted) } }
                .padding(.horizontal, 16).padding(.vertical, 8)
                .background(Theme.surface, in: Capsule())
        }
        .buttonStyle(.plain)
        .frame(maxWidth: .infinity)
        .accessibilityIdentifier(side == .before ? "place.earlier" : "place.later")
    }

    @ViewBuilder private func rows(_ talk: ChatModel) -> some View {
        let all = talk.visible, stamps = TimeStamp.marks(all.map(\.item))
        // The found one may stand in another's card: that has its place.
        let target = all.contains { $0.id == found.id } ? found.id : talk.index[found.id].flatMap { i in
            let before = Set(talk.boxes[...i].map(\.id))
            return all.last { before.contains($0.id) }?.id
        }
        if talk.earlier > 0 { moreButton(.before, talk).padding(.bottom, 20) }
        ForEach(Array(all.enumerated()), id: \.element.id) { i, box in
            ColumnRow {
                VStack(alignment: .leading, spacing: 0) {
                    if let day = stamps[i].day {
                        TimeStamp(date: day).padding(.top, i > 0 ? 12 : 0).padding(.bottom, 14)
                    }
                    ItemRow(box: box, chat: talk)
                        .environment(\.searchWords, box.id == target ? words : nil)
                    if let date = stamps[i].step {
                        Text(TimeStamp.clock(date)).font(.ui(12).monospacedDigit()).foregroundStyle(Theme.faint).padding(.top, 6)
                    }
                }
            }
            .background {
                if box.id == target {
                    Color.clear.onGeometryChange(for: CGRect.self) { $0.frame(in: .named(Self.column)) } action: { row = $0 }
                    RoundedRectangle(cornerRadius: 18, style: .continuous).fill(Theme.violet.opacity(0.13)).padding(-8).opacity(lit ? 1 : 0)
                }
            }
            .padding(.top, ChatView.spacing(before: box, prev: i > 0 ? all[i - 1] : nil))
            .onHeightChange(in: Self.column) { end, by in
                // A picture above came from the computer: what you read below it stays in place.
                guard landed, keep == nil, let to = geo.grew(end, by: by) else { return }
                jump(to: to)
            }
        }
        if talk.later > 0 { moreButton(.after, talk).padding(.top, 20) }
    }
}
