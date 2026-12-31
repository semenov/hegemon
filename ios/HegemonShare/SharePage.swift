import SwiftUI

/// What is shared, a few words to it if there are any, and where it goes: one screen.
struct SharePage: View {
    let book: ShareBook
    let items: [NSExtensionItem]
    let close: (_ sent: Bool) -> Void
    let typed: (Bool) -> Void
    @State private var given = Given()
    @State private var words = ""
    @State private var query = ""
    @State private var computer = ""
    @State private var place: SharePlace?
    @State private var state = Stage.writing
    @FocusState private var writing: Bool

    private enum Stage: Equatable { case writing, consent(String), sending, sent, later(String) }

    private var at: ShareBook.Computer? { book.computers.first { $0.id == computer } }
    private var ready: Bool { state == .writing && !given.loading && place != nil && !(given.isEmpty && words.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty) }
    @State private var problem: String?

    var body: some View {
        VStack(spacing: 0) {
            top
            if book.computers.isEmpty { nowhere } else {
                switch state {
                case .writing, .sending: form.disabled(state == .sending).opacity(state == .sending ? 0.5 : 1)
                case .consent(let agent):
                    ScrollView {
                        ConsentCard(agent: agent) { yes in
                            if yes { Consent.shared.give(agent) }
                            withAnimation(.snappy) { state = .writing }
                            if yes { send() }
                        }
                    }
                case .sent: end("checkmark", tr("Sent", "Отправлено"), place?.name)
                case .later(let why): end("clock", tr("Will be sent later", "Отправится позже"), why)
                }
            }
        }
        .background(Theme.ground)
        .tint(Theme.accent)
        .environment(\.locale, Language.shared.locale)
        .task {
            turn(to: book.computers.first { $0.id == book.current }?.id ?? book.computers.first?.id ?? "")
            await given.load(items)
        }
        .onChange(of: words) { typed(!words.isEmpty) }
    }

    private var top: some View {
        HStack {
            Button { close(state == .sent || state == .sending) } label: {
                Text(state == .writing ? tr("Cancel", "Отмена") : tr("Close", "Закрыть")).font(.ui(16)).foregroundStyle(Theme.muted).frame(minHeight: 44).contentShape(Rectangle())
            }
            .accessibilityIdentifier("share.cancel")
            Spacer()
            if state == .writing || state == .sending {
                Button(action: send) {
                    Group {
                        if state == .sending { ProgressView().tint(Theme.ground) } else { Text(tr("Send", "Отправить")) }
                    }
                    .font(.ui(15.5, .semibold)).foregroundStyle(Theme.ground)
                    .padding(.horizontal, 16).frame(minWidth: 90, minHeight: 36)
                    .background(Theme.aurora.opacity(ready || state == .sending ? 1 : 0.35), in: Capsule())
                }
                .disabled(!ready)
                .accessibilityIdentifier("share.send")
            }
        }
        .overlay { Text("Hegemon").font(.ui(17, .semibold)).foregroundStyle(Theme.text) }
        .padding(.horizontal, 16).padding(.top, 14).padding(.bottom, 8)
    }

    private var form: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: 0) {
                if let problem {
                    Text(problem).font(.ui(14)).foregroundStyle(Theme.red).padding(.bottom, 10).accessibilityIdentifier("share.problem")
                }
                TextField("", text: $words, prompt: Text(tr("Add a few words", "Добавить слова")).foregroundStyle(Theme.faint), axis: .vertical)
                    .font(.ui(17)).foregroundStyle(Theme.text).lineLimit(1...6).focused($writing)
                    .padding(.horizontal, 14).padding(.vertical, 12)
                    .background(Theme.surface, in: .rect(cornerRadius: 18, style: .continuous))
                    .accessibilityIdentifier("share.words")
                what.padding(.top, 10)
                HStack {
                    Text(tr("Where to", "Куда")).font(.ui(15, .semibold)).foregroundStyle(Theme.muted)
                    Spacer()
                    if book.computers.count > 1 { computers }
                }
                .padding(.top, 20).padding(.bottom, 6)
                if (at?.places.count ?? 0) > 8 { search }
                if at?.places.isEmpty != false {
                    Text(tr("Open Hegemon once: it learns there which projects there are.", "Откройте Hegemon один раз: так он узнает, какие есть проекты."))
                        .font(.ui(15)).foregroundStyle(Theme.muted).padding(.vertical, 12)
                }
                ForEach(places) { p in
                    row(p)
                    Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 34)
                }
            }
            .padding(.horizontal, 16).padding(.top, 6).padding(.bottom, 30)
        }
        .scrollDismissesKeyboard(.interactively)
    }

    // MARK: What is shared

    @ViewBuilder private var what: some View {
        if given.loading { ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.vertical, 14) }
        if !given.pictures.isEmpty || !given.files.isEmpty {
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: 8) {
                    ForEach(Array(given.pictures.enumerated()), id: \.offset) { i, p in
                        if let im = UIImage(data: p.thumb) {
                            Image(uiImage: im).resizable().scaledToFill().frame(width: 72, height: 72).clipShape(.rect(cornerRadius: 16, style: .continuous))
                                .overlay(alignment: .topTrailing) { cross { given.drop(picture: i) } }
                                .accessibilityIdentifier("share.picture")
                        }
                    }
                    ForEach(Array(given.files.enumerated()), id: \.offset) { i, f in
                        VStack(alignment: .leading, spacing: 2) {
                            Image(systemName: "doc.fill").font(.ui(16)).foregroundStyle(Theme.violet)
                            Spacer(minLength: 0)
                            Text(f.ref.name).font(.ui(12.5, .medium)).foregroundStyle(Theme.text).lineLimit(1).truncationMode(.middle)
                            Text(f.ref.sizeText).font(.ui(11)).foregroundStyle(Theme.muted)
                        }
                        .padding(9).frame(width: 140, height: 72, alignment: .topLeading)
                        .background(Theme.raised, in: .rect(cornerRadius: 16, style: .continuous))
                        .overlay(alignment: .topTrailing) { cross { given.drop(file: i) } }
                        .accessibilityIdentifier("share.file")
                    }
                }
            }
            .padding(.bottom, 8)
        }
        if !given.text.isEmpty {
            Text(given.text).font(.ui(15)).foregroundStyle(Theme.text).lineLimit(5)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.leading, 12)
                .overlay(alignment: .leading) { Capsule().fill(Theme.violet).frame(width: 3) }
                .padding(.vertical, 4)
                .accessibilityIdentifier("share.text")
        }
        if !given.loading, given.isEmpty {
            Text(tr("Couldn't read what was shared.", "Не удалось прочитать то, чем вы поделились.")).font(.ui(15)).foregroundStyle(Theme.muted)
        }
        if let left = given.left { Text(left).font(.ui(13)).foregroundStyle(Theme.muted).padding(.top, 6) }
    }

    private func cross(_ act: @escaping () -> Void) -> some View {
        Button { withAnimation(.snappy) { act() } } label: {
            Image(systemName: "xmark").font(.ui(9, .bold)).foregroundStyle(Theme.text).frame(width: 20, height: 20).background(Theme.ground.opacity(0.8), in: Circle())
                .padding(4).contentShape(Rectangle())
        }
        .accessibilityLabel(tr("Remove", "Убрать"))
    }

    // MARK: Where it goes

    /// The one chosen is at the top as the page opens, the rest by when they were last used.
    private var places: [SharePlace] {
        let all = at?.places ?? [], q = query.trimmingCharacters(in: .whitespaces)
        if !q.isEmpty { return all.filter { $0.name.localizedCaseInsensitiveContains(q) } }
        guard let last, let i = all.firstIndex(where: { $0.id == last }), i > 0 else { return all }
        return [all[i]] + all[..<i] + all[(i + 1)...]
    }

    private var lastKey: String { "last." + computer }
    @State private var last: String?

    private func turn(to id: String) {
        computer = id
        query = ""
        last = UserDefaults.standard.string(forKey: "last." + id)
        let all = at?.places ?? []
        place = all.first { $0.id == last } ?? all.first
    }

    private var computers: some View {
        Menu {
            ForEach(book.computers) { c in Button(c.mac.name) { turn(to: c.id) } }
        } label: {
            HStack(spacing: 5) {
                Text(at?.mac.name ?? "").lineLimit(1)
                Image(systemName: "chevron.up.chevron.down").font(.ui(11, .semibold))
            }
            .font(.ui(15)).foregroundStyle(Theme.link)
        }
        .accessibilityIdentifier("share.computer")
    }

    private var search: some View {
        HStack(spacing: 8) {
            Image(systemName: "magnifyingglass").font(.ui(15)).foregroundStyle(Theme.muted)
            TextField("", text: $query, prompt: Text(tr("Search", "Поиск")).foregroundStyle(Theme.faint)).font(.ui(16)).foregroundStyle(Theme.text)
                .autocorrectionDisabled().textInputAutocapitalization(.never)
                .accessibilityIdentifier("share.search")
        }
        .padding(.horizontal, 12).padding(.vertical, 9)
        .background(Theme.surface, in: .rect(cornerRadius: 14, style: .continuous))
        .padding(.bottom, 4)
    }

    private func row(_ p: SharePlace) -> some View {
        let on = place?.id == p.id
        return Button {
            UISelectionFeedbackGenerator().selectionChanged()
            place = p
            writing = false
        } label: {
            HStack(spacing: 12) {
                Image(systemName: p.kind == .newTopic ? "plus.bubble" : p.kind == .topic ? "bubble.left" : p.kind == .general ? "square.grid.2x2" : "folder")
                    .font(.ui(15)).foregroundStyle(p.kind == .newTopic ? Theme.accent : Theme.muted).frame(width: 22)
                Text(p.name).font(.ui(16, on ? .semibold : .regular)).foregroundStyle(p.kind == .project ? Theme.violet : Theme.text).lineLimit(1)
                Spacer(minLength: 8)
                if on { Image(systemName: "checkmark").font(.ui(15, .semibold)).foregroundStyle(Theme.accent) }
            }
            .frame(minHeight: 48).contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("share.place." + p.id)
    }

    // MARK: Sending

    private func send() {
        guard let place, let mac = at?.mac, ready else { return }
        guard let agent = place.agent else { // the list is from before the app knew
            problem = tr("Open Hegemon once: it learns there which agent gets this.", "Откройте Hegemon один раз: так он узнает, какому агенту это уйдёт.")
            return
        }
        guard Consent.shared.has(agent) else {
            writing = false
            withAnimation(.snappy) { state = .consent(agent) }
            return
        }
        UIImpactFeedbackGenerator(style: .medium).impactOccurred(intensity: 0.7)
        writing = false
        problem = nil
        UserDefaults.standard.set(place.id, forKey: lastKey)
        withAnimation(.snappy) { state = .sending }
        let m = SharedMessage(computer: mac.id, place: place, text: ShareText.message(words, given.text), files: given.files.map(\.ref))
        Task {
            let end = await Sending.go(m, mac, given)
            if case .refused = end {} else { given.clean() }
            switch end {
            case .sent:
                UINotificationFeedbackGenerator().notificationOccurred(.success)
                withAnimation(.snappy) { state = .sent }
                try? await Task.sleep(for: .seconds(0.9))
                close(true)
            case .later(let why):
                withAnimation(.snappy) { state = .later(why) }
                try? await Task.sleep(for: .seconds(3.5))
                close(true)
            case .refused(let why):
                withAnimation(.snappy) { (state, problem) = (.writing, why) }
            }
        }
    }

    private func end(_ icon: String, _ title: String, _ text: String?) -> some View {
        VStack(spacing: 12) {
            Image(systemName: icon).font(.ui(30, .semibold)).foregroundStyle(Theme.accent).frame(height: 40)
            Text(title).font(.ui(20, .semibold)).foregroundStyle(Theme.text).accessibilityIdentifier("share.end")
            if let text { Text(text).font(.ui(15)).foregroundStyle(Theme.muted).multilineTextAlignment(.center) }
        }
        .padding(.horizontal, 32).frame(maxWidth: .infinity, maxHeight: .infinity).padding(.bottom, 60)
    }

    private var nowhere: some View {
        end("laptopcomputer.and.iphone", tr("No computer yet", "Компьютера пока нет"),
            tr("Open Hegemon and connect your computer. If it's connected, open Hegemon once, and share again.", "Откройте Hegemon и подключите компьютер. Если он уже подключён, просто откройте Hegemon один раз и поделитесь снова."))
    }
}
