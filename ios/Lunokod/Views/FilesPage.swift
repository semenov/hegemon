import SwiftUI

/// A project's files (docs/files.md): the branch, the tree with what git says of each file, a search by name. Only to look at. Opened from the chat's
/// capsule and the project's panel, as a page (`TaskOver.files`).
struct FilesPage: View {
    @State private var files: ProjectFiles
    @State private var path: [Step] = []
    @State private var query = ""
    @State private var found: [Found]?
    @State private var foundMore = false
    @FocusState private var typing: Bool
    @Environment(AppStore.self) private var store
    private var aside = Beside()

    enum Step: Hashable {
        case file(String, was: Bool, lines: ClosedRange<Int>? = nil)
        case changes
    }
    struct Found: Decodable, Identifiable { let path: String; let secret: Bool?; var id: String { path } }

    init(project: String, store: AppStore) { _files = State(initialValue: ProjectFiles(project: project, store: store)) }

    var body: some View {
        NavigationStack(path: $path) {
            VStack(spacing: 0) {
                SearchField(query: $query, hint: tr("Find a file by name", "Найти файл по имени"), id: "files", typing: $typing, ground: .clear)
                if !query.trimmingCharacters(in: .whitespaces).isEmpty { results } else { tree }
            }
            .pageGround()
            .navigationTitle(files.project)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar { ToolbarItem(placement: .topBarLeading) { CloseBack(list: true) } }
            .edgeBack(path.isEmpty)
            .navigationDestination(for: Step.self) { step in
                Group {
                    switch step {
                    case .file(let p, let was, let lines): FilePage(path: p, was: was, lines: lines, files: files, store: store) { path.append($0) }
                    case .changes: ChangesPage(files: files) { path.append($0) }
                    }
                }
                .environment(store)
                .pushed(aside)
                .besideList(aside.list)
            }
        }
        .tint(Theme.accent)
        .presentationBackground(Theme.ground)
        .presentationCornerRadius(28)
        .task { await files.watch() }
        .task(id: query) { await find() }
        #if DEBUG
        .onAppear { // -demoOpenFile <path>: opens it at once, for the Mac, where tests can't click
            if let p = UserDefaults.standard.string(forKey: "demoOpenFile"), path.isEmpty { path = [p == "*" ? .changes : .file(p, was: false)] }
        }
        #endif
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("files.page")
    }

    private func find() async {
        let q = query.trimmingCharacters(in: .whitespaces)
        guard !q.isEmpty else { found = nil; return }
        try? await Task.sleep(for: .milliseconds(200))
        guard !Task.isCancelled else { return }
        struct Answer: Decodable { let files: [Found]; let more: Bool? }
        if let data = try? await store.call("GET", store.projectPath(files.project) + "/find?q=" + ChatModel.query(q), timeout: 30),
           let a = try? JSONDecoder().decode(Answer.self, from: data), !Task.isCancelled {
            (found, foundMore) = (a.files, a.more == true)
        }
    }

    private func open(_ p: String, _ state: FileState?) {
        Haptics.tap()
        hideKeyboard()
        path.append(.file(p, was: state == .deleted))
    }

    private var results: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: 0) {
                if let found {
                    if found.isEmpty { Text(tr("No such file", "Такого файла нет")).font(.ui(15)).foregroundStyle(Theme.muted).padding(16) }
                    ForEach(found) { f in
                        PathRow(path: f.path, state: files.state(f.path), secret: f.secret == true) { open(f.path, files.state(f.path)) }
                    }
                    if foundMore { Text(tr("There are more: add a word", "Есть ещё: добавьте слово")).font(.ui(13.5)).foregroundStyle(Theme.muted).padding(16) }
                } else {
                    ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.top, 40)
                }
            }
            .padding(.bottom, 24)
            .readable()
        }
        .scrollDismissesKeyboard(.immediately)
    }

    private var tree: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: 0) {
                GitHead(files: files) { Haptics.tap(); path.append(.changes) }
                if let e = files.problem, files.rows.isEmpty {
                    Text(e).font(.ui(15)).foregroundStyle(Theme.muted).padding(16)
                } else if !files.loaded {
                    ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.top, 60)
                } else if files.rows.isEmpty {
                    Text(tr("The folder is empty", "Папка пуста")).font(.ui(15)).foregroundStyle(Theme.muted).padding(16)
                }
                ForEach(files.rows) { r in
                    TreeRow(row: r) {
                        if r.dir { Haptics.tap(); withAnimation(.snappy(duration: 0.2)) { files.toggle(r.path) } } else { open(r.path, r.state) }
                    }
                }
            }
            .padding(.bottom, 24)
            .readable()
        }
        .scrollDismissesKeyboard(.immediately)
        .refreshable { await files.loadTree(); await files.loadChanges() }
        .accessibilityIdentifier("files.tree")
    }
}

/// The branch, and the way to what's changed. Nothing in a project without git.
private struct GitHead: View {
    let files: ProjectFiles
    let changes: () -> Void

    var body: some View {
        let own = files.repos.first { $0.path.isEmpty }
        if own != nil || files.changed > 0 {
            HStack(spacing: 10) {
                if let own { Branch(repo: own, size: 14.5) }
                Spacer(minLength: 0)
                if files.changed > 0 {
                    Button(action: changes) {
                        HStack(spacing: 7) {
                            Text(tr("Changed", "Изменения")).foregroundStyle(Theme.text.opacity(0.9))
                            Text("\(files.changed)").font(.ui(14, .bold).monospacedDigit()).foregroundStyle(FileState.changed.color)
                        }
                        .font(.ui(14, .medium)).lineLimit(1).fixedSize()
                        .padding(.horizontal, 14).frame(height: 34)
                        .background(Theme.raised, in: Capsule()).contentShape(Capsule())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("files.changes")
                } else {
                    Text(tr("No changes", "Изменений нет")).font(.ui(13.5)).foregroundStyle(Theme.muted).lineLimit(1).fixedSize()
                }
            }
            .padding(.horizontal, 16).padding(.top, 4).padding(.bottom, 10)
        }
    }
}

struct Branch: View {
    let repo: RepoState
    var size: CGFloat = 13

    var body: some View {
        HStack(spacing: 6) {
            Image(systemName: "arrow.triangle.branch").font(.ui(size - 2, .semibold)).foregroundStyle(Theme.violet)
            Text(repo.branch ?? repo.commit.map { tr("commit \($0)", "коммит \($0)") } ?? tr("no commits yet", "коммитов ещё нет"))
                .font(.code(size - 1.5)).foregroundStyle(Theme.text.opacity(0.9)).lineLimit(1).truncationMode(.middle)
        }
        .accessibilityElement(children: .combine)
        .accessibilityLabel(tr("Branch ", "Ветка ") + (repo.branch ?? repo.commit ?? ""))
        .accessibilityIdentifier("files.branch")
    }
}

/// M, A, D: not by the color alone.
struct StateLetter: View {
    let state: FileState
    var body: some View {
        Text(state.letter).font(.code(13, .medium)).foregroundStyle(state.color).frame(width: 16)
            .accessibilityLabel(state.words)
    }
}

private struct TreeRow: View {
    let row: FileRow
    let tap: () -> Void
    #if targetEnvironment(macCatalyst)
    private static let height: CGFloat = 36
    #else
    private static let height: CGFloat = 42
    #endif

    var body: some View {
        if let n = row.more {
            Text(tr("And \(n) more, not shown", "И ещё \(n), здесь не показаны")).font(.ui(13.5)).foregroundStyle(Theme.muted)
                .padding(.leading, 16 + CGFloat(row.depth) * 18 + 48).frame(height: Self.height)
        } else {
            Button(action: tap) { line }
                .buttonStyle(.plain)
                .disabled(row.out)
                .contextMenu {
                    Button(tr("Copy the path", "Скопировать путь"), systemImage: "doc.on.doc") { UIPasteboard.general.string = row.path }
                }
                .accessibilityIdentifier("file:" + row.path)
        }
    }

    private var line: some View {
        HStack(spacing: 8) {
            Group {
                if row.loading { ProgressView().controlSize(.mini).tint(Theme.muted) }
                else if row.dir { Image(systemName: "chevron.right").font(.ui(11, .bold)).foregroundStyle(Theme.faint).rotationEffect(.degrees(row.open ? 90 : 0)) }
                else { Color.clear }
            }
            .frame(width: 14)
            Image(systemName: FileIcon.name(row)).font(.ui(14)).foregroundStyle(row.dir && !row.dim ? Theme.violet : Theme.muted).frame(width: 22)
                .opacity(row.dim ? 0.55 : 1)
            Text(row.name)
                .font(.ui(15.5, row.dir ? .medium : .regular))
                .strikethrough(row.state == .deleted, color: FileState.deleted.color.opacity(0.7))
                .foregroundStyle(row.state?.color ?? (row.dim ? Theme.faint : Theme.text))
                .lineLimit(1).truncationMode(.middle)
            Spacer(minLength: 6)
            trailing.layoutPriority(1)
        }
        .padding(.leading, 12 + CGFloat(min(row.depth, 12)) * 18).padding(.trailing, 16)
        .frame(height: Self.height)
        .contentShape(Rectangle())
    }

    @ViewBuilder private var trailing: some View {
        HStack(spacing: 8) {
            if let b = row.repo, !b.isEmpty {
                HStack(spacing: 4) {
                    Image(systemName: "arrow.triangle.branch").font(.ui(10, .semibold))
                    Text(b).font(.code(11.5)).lineLimit(1).truncationMode(.middle).frame(maxWidth: 130, alignment: .trailing).fixedSize(horizontal: false, vertical: true)
                }
                .foregroundStyle(Theme.muted)
            }
            if row.says {
                Text("gitignore").font(.code(10.5)).foregroundStyle(Theme.muted)
                    .padding(.horizontal, 6).padding(.vertical, 2)
                    .overlay(Capsule().strokeBorder(Color.white.opacity(0.16)))
                    .accessibilityLabel(tr("left out of git", "исключено из git"))
            }
            if row.out {
                Text(tr("outside", "вне проекта")).font(.ui(12)).foregroundStyle(Theme.faint)
            } else if row.dir {
                if row.inside > 0, row.state == nil {
                    HStack(spacing: 5) {
                        Circle().fill(FileState.changed.color).frame(width: 6, height: 6)
                        Text("\(row.inside)").font(.ui(12.5, .medium).monospacedDigit()).foregroundStyle(Theme.muted)
                    }
                    .accessibilityLabel(tr("Changed inside: \(row.inside)", "Изменено внутри: \(row.inside)"))
                }
            } else if let s = row.size, row.state != .deleted {
                Text(FileIcon.size(s)).font(.ui(12).monospacedDigit()).foregroundStyle(Theme.faint)
            }
            if let s = row.state { StateLetter(state: s) }
        }
        .fixedSize()
    }
}

enum FileIcon {
    static func name(_ r: FileRow) -> String {
        if r.out { return "arrow.up.right.square" }
        if r.dir { return r.repo != nil ? "shippingbox" : r.open ? "folder" : "folder.fill" }
        return name(r.name, secret: r.secret)
    }

    static func name(_ file: String, secret: Bool) -> String {
        if secret { return "key" }
        switch (file as NSString).pathExtension.lowercased() {
        case "png", "jpg", "jpeg", "gif", "webp", "heic", "svg", "ico", "icns", "tif", "tiff", "bmp", "avif": return "photo"
        case "md", "markdown", "txt", "rtf", "doc", "docx", "log": return "doc.text"
        case "pdf": return "doc.richtext"
        case "json", "yaml", "yml", "toml", "ini", "xml", "plist", "csv", "tsv", "lock", "conf", "cfg", "xcconfig": return "curlybraces"
        case "mp4", "mov", "m4v", "webm", "avi", "mkv": return "film"
        case "mp3", "wav", "m4a", "aac", "ogg", "flac", "caf": return "waveform"
        case "zip", "gz", "tar", "tgz", "xz", "bz2", "7z", "dmg", "jar", "rar": return "archivebox"
        case "ttf", "otf", "woff", "woff2": return "textformat"
        case "sh", "bash", "zsh", "fish", "command", "ps1": return "terminal"
        default: return Syntax.lang(forPath: file) == nil ? "doc" : "chevron.left.forwardslash.chevron.right"
        }
    }

    static func size(_ n: Int64) -> String { n.formatted(.byteCount(style: .file).locale(Language.shared.locale)) }
}

/// A file outside the tree: its name, and under it the folder.
struct PathRow: View {
    let path: String
    var under = ""
    let state: FileState?
    var secret = false
    var lines: LineCounts?
    let tap: () -> Void

    var body: some View {
        let p = splitPath(path)
        let folder = under.isEmpty || !p.folder.hasPrefix(under) ? p.folder : String(p.folder.dropFirst(under.count).drop { $0 == "/" })
        Button(action: tap) {
            HStack(spacing: 10) {
                Image(systemName: FileIcon.name(p.name, secret: secret)).font(.ui(14)).foregroundStyle(Theme.muted).frame(width: 24)
                VStack(alignment: .leading, spacing: 2) {
                    Text(p.name).font(.ui(15.5)).foregroundStyle(state?.color ?? Theme.text)
                        .strikethrough(state == .deleted, color: FileState.deleted.color.opacity(0.7))
                        .lineLimit(1).truncationMode(.middle)
                    if !folder.isEmpty { Text(folder).font(.ui(12.5)).foregroundStyle(Theme.muted).lineLimit(1).truncationMode(.head) }
                }
                Spacer(minLength: 6)
                lines
                if let state { StateLetter(state: state) }
            }
            .padding(.horizontal, 16).padding(.vertical, 8)
            .frame(minHeight: 46)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("file:" + path)
    }
}

/// Only what's changed since the last commit, each repository by itself.
private struct ChangesPage: View {
    let files: ProjectFiles
    let open: (FilesPage.Step) -> Void

    var body: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: 0) {
                ForEach(files.repos.filter { $0.count > 0 }) { r in
                    if files.repos.count > 1 {
                        HStack(spacing: 10) {
                            Text(r.path.isEmpty ? files.project : r.path).font(.ui(14, .semibold)).foregroundStyle(Theme.muted).lineLimit(1)
                            Branch(repo: r)
                        }
                        .padding(.horizontal, 16).padding(.top, 18).padding(.bottom, 4)
                    }
                    ForEach(r.files) { f in
                        PathRow(path: f.path, under: r.path, state: f.state, secret: f.secret == true) { Haptics.tap(); open(.file(f.path, was: f.state == .deleted)) }
                    }
                    if let n = r.more { Text(tr("And \(n) more, not shown", "И ещё \(n), здесь не показаны")).font(.ui(13.5)).foregroundStyle(Theme.muted).padding(16) }
                }
                if files.changed == 0 {
                    Text(tr("Nothing has changed since the last commit", "С последнего коммита ничего не изменилось")).font(.ui(15)).foregroundStyle(Theme.muted).padding(16)
                }
            }
            .padding(.top, 6).padding(.bottom, 24)
            .readable()
        }
        .pageGround()
        .navigationTitle(tr("Changed", "Изменения"))
        .navigationBarTitleDisplayMode(.inline)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("changes.page")
    }
}
