import SwiftUI

// What a task changed (docs/files.md, What a task changed): a row on its page, the list of files, a file with the lines put in and taken out. Only to look at.

/// Lines put in and taken out, as git's own colors have them.
struct LineCounts: View {
    let add: Int, del: Int
    var size: CGFloat = 12

    var body: some View {
        if add + del > 0 {
            HStack(spacing: 6) {
                if add > 0 { Text("+\(add)").foregroundStyle(FileState.added.color) }
                if del > 0 { Text("\u{2212}\(del)").foregroundStyle(FileState.deleted.color) }
            }
            .font(.code(size)).lineLimit(1).fixedSize()
            .accessibilityElement(children: .ignore)
            .accessibilityLabel(tr("\(add) lines added, \(del) taken out", "Добавлено строк: \(add), убрано: \(del)"))
        }
    }

    static func files(_ n: Int) -> String { tr(n == 1 ? "1 file" : "\(n) files", many(n, "файл", "файла", "файлов")) }
}

/// On the task's page, under the way into its chat.
struct ChangesRow: View {
    let changes: TaskChanges
    let commits: Int
    let open: () -> Void

    var body: some View {
        Button { Haptics.tap(); hideKeyboard(); open() } label: {
            HStack(spacing: 12) {
                Image(systemName: "plus.forwardslash.minus").font(.ui(15, .semibold)).foregroundStyle(Theme.violet)
                    .frame(width: 38, height: 38)
                    .background(Theme.violet.opacity(0.16), in: .rect(cornerRadius: 11, style: .continuous))
                    .accessibilityHidden(true)
                VStack(alignment: .leading, spacing: 2) {
                    Text(tr("What changed", "Что изменилось")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                    HStack(spacing: 8) {
                        // The commits are known at once, so the row doesn't move what's under it.
                        Text(changes.parts == nil ? tr(commits == 1 ? "1 commit" : "\(commits) commits", many(commits, "коммит", "коммита", "коммитов")) : LineCounts.files(changes.count))
                            .font(.ui(13)).foregroundStyle(Theme.muted)
                        LineCounts(add: changes.add, del: changes.del)
                    }
                    .lineLimit(1)
                }
                Spacer(minLength: 8)
                Image(systemName: "chevron.right").font(.ui(11, .medium)).foregroundStyle(Theme.faint).accessibilityHidden(true)
            }
            .pageCard()
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("task.changes")
    }
}

struct TaskChangesPage: View {
    let changes: TaskChanges
    let task: Todo?
    let chat: ChatModel
    @State private var shown: TouchedPlace?
    private var aside = Beside()

    init(changes: TaskChanges, task: Todo?, chat: ChatModel) { (self.changes, self.task, self.chat) = (changes, task, chat) }

    var body: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: 0) {
                if let parts = changes.parts {
                    HStack(spacing: 10) {
                        Text(LineCounts.files(changes.count)).font(.ui(14.5, .medium)).foregroundStyle(Theme.muted)
                        LineCounts(add: changes.add, del: changes.del, size: 13)
                    }
                    .padding(.horizontal, 16).padding(.bottom, 6)
                    ForEach(Array(parts.enumerated()), id: \.offset) { i, p in
                        if !p.files.isEmpty || p.gone != nil { part(i, p, several: parts.count > 1) }
                    }
                } else if let e = changes.problem {
                    Text(e).font(.ui(15)).foregroundStyle(Theme.muted).padding(16)
                } else {
                    ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.top, 60)
                }
            }
            .padding(.top, 6).padding(.bottom, 24)
            .readable()
        }
        .pageGround()
        .navigationTitle(tr("What changed", "Что изменилось"))
        .navigationBarTitleDisplayMode(.inline)
        .navigationDestination(item: $shown) { TaskFilePage(changes: changes, task: task, chat: chat, at: $0).pushed(aside) }
        .refreshable { await changes.load() }
        .task { if changes.parts == nil { await changes.load() } }
        #if DEBUG
        .onAppear {
            if let want = UserDefaults.standard.string(forKey: "demoChanges"), shown == nil { shown = changes.places.first { changes.file($0)?.file.path == want } }
        }
        #endif
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("taskChanges.page")
    }

    @ViewBuilder private func part(_ i: Int, _ p: TouchedPart, several: Bool) -> some View {
        if several || p.repo != nil || p.branch != nil {
            VStack(alignment: .leading, spacing: 4) {
                if several || p.repo != nil {
                    Text(p.repo ?? tr("The project itself", "Сам проект")).font(.ui(14, .semibold)).foregroundStyle(Theme.muted).lineLimit(1).truncationMode(.head)
                }
                if let b = p.branch {
                    HStack(spacing: 8) {
                        Branch(repo: RepoState(path: "", branch: b, files: []))
                        if let task { Text(task.branchWord).font(.ui(13)).foregroundStyle(Theme.muted).lineLimit(1).fixedSize() }
                    }
                }
            }
            .padding(.horizontal, 16).padding(.top, 16).padding(.bottom, 4)
        }
        ForEach(Array(p.files.enumerated()), id: \.element.path) { j, f in
            PathRow(path: f.path, state: f.state, secret: f.secret == true, lines: LineCounts(add: f.add ?? 0, del: f.del ?? 0)) {
                Haptics.tap()
                shown = TouchedPlace(part: i, file: j)
            }
        }
        if let n = p.more { note(tr("And \(n) more, not shown", "И ещё \(n), здесь не показаны")) }
        if let n = p.gone { note(tr(n == 1 ? "Git no longer has 1 commit of this task: what was in it isn't shown." : "Git no longer has \(n) commits of this task: what was in them isn't shown.", "В git больше нет \(many(n, "коммита", "коммитов", "коммитов")) этой задачи: что в них было, не показано.")) }
        if p.cut == true { note(tr("The task has very many commits: only the last ones are counted.", "У задачи очень много коммитов: учтены только последние.")) }
    }

    private func note(_ s: String) -> some View {
        Text(s).font(.ui(13.5)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true).padding(.horizontal, 16).padding(.vertical, 10)
    }
}

/// One file of the task's, and from it to the next: a result is looked through without going back to the list each time.
struct TaskFilePage: View {
    let changes: TaskChanges
    let task: Todo?
    let chat: ChatModel
    @State private var at: TouchedPlace
    @State private var writing = false

    init(changes: TaskChanges, task: Todo?, chat: ChatModel, at: TouchedPlace) {
        (self.changes, self.task, self.chat) = (changes, task, chat)
        _at = State(initialValue: at)
    }

    var body: some View {
        let all = changes.places, now = all.firstIndex(of: at)
        Group {
            if let f = changes.file(at) {
                ChangeView(OpenedChange(f.part, f.file, of: changes), place: now.map { tr("\($0 + 1) of \(all.count)", "\($0 + 1) из \(all.count)") } ?? "", write: task.map(chat.writes) == true ? { write($0) } : nil).id(f.file.path + (f.part.repo ?? "") + (f.part.branch ?? ""))
            } else {
                Color.clear
            }
        }
        // What's written about the lines goes to the task's own agent, as from the task's page. The box is the page's, not the file's: lines of several can go together.
        .modifier(WritesAbout(project: chat.meta.project, agent: chat.engine(ofTask: changes.task), chat: chat.id, box: box, words: tr("Write a comment", "Написать комментарий"),
                              went: tr("The task has it", "Передано в задачу"), on: $writing) { text, with in
            await chat.answerTodo(changes.task, text, with, talk: chat.store?.talksOnTasks == true)
        })
        .pageGround()
        .navigationTitle(splitPath(changes.file(at)?.file.path ?? "").name)
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItemGroup(placement: .topBarTrailing) {
                if all.count > 1 {
                    step("chevron.up", tr("The file before", "Предыдущий файл"), "change.previous", to: now.flatMap { $0 > 0 ? all[$0 - 1] : nil })
                    step("chevron.down", tr("The next file", "Следующий файл"), "change.next", to: now.flatMap { $0 + 1 < all.count ? all[$0 + 1] : nil })
                }
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("change.page")
    }

    private var box: String { "change:" + changes.task }

    private func write(_ q: Quote) {
        withAnimation(.snappy) { writing = true }
        Drafts.quote(q, in: Composer.draftKey(chat.store?.mac?.id, box))
    }

    private func step(_ icon: String, _ name: String, _ id: String, to: TouchedPlace?) -> some View {
        Button { if let to { Haptics.tap(); at = to } } label: {
            Image(systemName: icon).font(.ui(15, .semibold)).foregroundStyle(to == nil ? Theme.faint : Theme.text)
        }
        .disabled(to == nil)
        .accessibilityLabel(name)
        .accessibilityIdentifier(id)
    }
}

private struct ChangeView: View {
    @State private var opened: OpenedChange
    @State private var sheet: CodeSheet?
    let place: String
    let write: ((Quote) -> Void)?

    init(_ opened: OpenedChange, place: String, write: ((Quote) -> Void)?) {
        _opened = State(initialValue: opened)
        (self.place, self.write) = (place, write)
    }

    private var file: TouchedFile { opened.file }

    var body: some View {
        VStack(spacing: 0) {
            about
            Rectangle().fill(Theme.line).frame(height: 1)
            content.frame(maxWidth: .infinity, maxHeight: .infinity)
        }
        .task { await opened.load() }
        .task(id: "\(Fonts.grow) " + opened.text) { await draw() }
    }

    private func draw() async {
        guard !opened.text.isEmpty else { return }
        let raw = opened.text, lang = Syntax.lang(forPath: file.path)
        // The column doesn't grow with the parts, or all that's read would move.
        let digits = max(sheet?.look.digits ?? 0, await Task.detached(priority: .userInitiated) { DiffSheet.digits(raw) }.value)
        let look = CodeSheet.Look(digits: digits, signs: true)
        let later = tr("Later, after other work on this file", "Позже, после чужих изменений в этом файле")
        #if DEBUG
        let began = CACurrentMediaTime()
        #endif
        let s = await Task.detached(priority: .userInitiated) { DiffSheet.make(raw, lang: lang, look: look, later: later) }.value
        #if DEBUG
        Log.probe("change: \(s.lines.count) lines, \(raw.utf16.count) letters, colored in \(Int((CACurrentMediaTime() - began) * 1000)) ms")
        #endif
        if !Task.isCancelled { sheet = s }
    }

    private var about: some View {
        HStack(spacing: 10) {
            #if targetEnvironment(macCatalyst)
            let place = file.path // the Mac's bar has no title beside the list
            #else
            let place = splitPath(file.path).folder
            #endif
            let folder = [opened.part.repo ?? "", place].filter { !$0.isEmpty }.joined(separator: "/")
            Text(folder.isEmpty ? file.path : folder).font(.code(11.5)).foregroundStyle(Theme.muted).lineLimit(1).truncationMode(.head)
            Spacer(minLength: 0)
            Text(self.place).font(.ui(12.5).monospacedDigit()).foregroundStyle(Theme.faint).lineLimit(1).fixedSize()
                .accessibilityIdentifier("change.place")
            LineCounts(add: file.add ?? 0, del: file.del ?? 0)
            Text(file.state.words).font(.ui(12, .semibold)).foregroundStyle(file.state.color)
                .padding(.horizontal, 8).padding(.vertical, 3).background(file.state.color.opacity(0.13), in: Capsule()).fixedSize()
        }
        .padding(.horizontal, 16).padding(.top, 4).padding(.bottom, 9)
    }

    private var runs: String? {
        opened.change?.runs.map { $0 ? tr("It may be run as a program now", "Теперь его можно запускать как программу") : tr("It may no longer be run as a program", "Его больше нельзя запускать как программу") }
    }

    @ViewBuilder private var content: some View {
        switch opened.change?.kind {
        case "text" where opened.text.isEmpty:
            note(runs ?? tr("The file is empty", "Файл пустой"))
        case "text":
            if let sheet {
                VStack(spacing: 0) {
                    if let runs { Text(runs).font(.ui(13.5)).foregroundStyle(Theme.muted).frame(maxWidth: .infinity, alignment: .leading).padding(.horizontal, 16).padding(.vertical, 8) }
                    CodeView(sheet: sheet, path: [opened.part.repo ?? "", file.path].filter { !$0.isEmpty }.joined(separator: "/"), write: file.secret == true || opened.unlocked ? nil : write) { if opened.next != nil { Task { await opened.loadNext() } } }
                        .ignoresSafeArea(edges: .bottom)
                }
                .frame(maxWidth: 1100)
            } else { wait }
        case "picture" where opened.noPicture:
            note(notText)
        case "picture":
            ScrollView {
                VStack(spacing: 22) {
                    if let i = opened.old { picture(i, file.state == .deleted ? nil : tr("Before", "Было")) }
                    if let i = opened.new { picture(i, file.state == .added ? nil : tr("Now", "Стало")) } else if file.state != .deleted { wait }
                }
                .padding(16)
                .frame(maxWidth: .infinity)
            }
        case "secret":
            VStack(spacing: 14) {
                Image(systemName: "key").font(.ui(30)).foregroundStyle(Theme.muted)
                Text(tr("There may be keys or passwords in this file", "В этом файле могут быть ключи или пароли"))
                    .font(.ui(16)).foregroundStyle(Theme.text).multilineTextAlignment(.center)
                Button { Haptics.tap(); Task { await opened.unlock() } } label: {
                    Text(tr("Show it", "Показать")).font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                        .padding(.horizontal, 20).frame(height: 42).background(Theme.raised, in: Capsule()).contentShape(Capsule())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("change.unlock")
            }
            .padding(32)
        case "big":
            note(tr("The file is too big to compare: \(sizes)", "Файл слишком большой, чтобы сравнить: \(sizes)"))
        case .some:
            note(notText)
        case nil:
            if let p = opened.problem { note(p) } else { wait }
        }
    }

    private var notText: String { tr("It isn't text: \(sizes)", "Это не текст: \(sizes)") }

    private var sizes: String {
        let c = opened.change
        return [file.state == .added ? nil : c?.was ?? 0, file.state == .deleted ? nil : c?.size ?? 0].compactMap { $0.map(FileIcon.size) }.joined(separator: " → ")
    }

    private func picture(_ i: UIImage, _ name: String?) -> some View {
        VStack(spacing: 8) {
            if let name { Text(name).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted) }
            Image(uiImage: i).resizable().scaledToFit().frame(maxWidth: i.size.width, maxHeight: min(i.size.height, 520)).background(Checks())
        }
    }

    private var wait: some View { ProgressView().tint(Theme.muted) }
    private func note(_ s: String) -> some View { Text(s).font(.ui(15)).foregroundStyle(Theme.muted).multilineTextAlignment(.center).padding(32) }
}
