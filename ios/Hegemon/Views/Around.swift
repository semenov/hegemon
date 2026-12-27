import SwiftUI

/// Projects around clean repositories (docs/workshop.md, backend/around.go): a private project for notes, tools and rules, the repositories
/// inside it in repos/, where nothing of one's own goes. What such a project has, how to begin one, and a word to those who may need it.
struct ProjectRepos: Codable, Equatable, Sendable {
    struct Repo: Codable, Equatable, Sendable, Identifiable {
        var name: String
        var url: String?
        /// Tasks begin from it.
        var branch: String?
        /// Of tasks, with work that isn't in it.
        var branches: [String]?
        /// Named in the project's file, but not on this computer.
        var missing: Bool?
        var id: String { name }
    }
    var around: Bool?
    var repos: [Repo]
    /// It isn't one, and might be: "shared", others work in its repository; "several", it holds several and has no git.
    var hint: String?
}

extension AppStore {
    /// API 10 (docs/versions.md).
    var knowsRepos: Bool { (server?.api ?? 0) >= 10 }

    func loadRepos(_ name: String) async {
        guard knowsRepos, !name.isEmpty, let data = try? await call("GET", projectPath(name) + "/repos", timeout: 20) else { return }
        if let r = try? JSONDecoder().decode(ProjectRepos.self, from: data), around[name] != r { around[name] = r }
    }
}

extension View {
    /// On what holds an AroundCard: the card is no view at all in most projects, and a task on it would never run.
    func asksRepos(_ project: String) -> some View { modifier(AsksRepos(project: project)) }
}

private struct AsksRepos: ViewModifier {
    let project: String
    @Environment(AppStore.self) private var store
    func body(content: Content) -> some View { content.task(id: store.knowsRepos ? project : "") { await store.loadRepos(project) } }
}

/// In a project's panel and in its draft: its repositories, or the word that it may want to be such a project. Nothing in any other.
/// What it's in asks for them (asksRepos).
struct AroundCard: View {
    let project: String
    /// Says it in the chat; nil: only the repositories are shown.
    var say: ((String) -> Void)?
    @Environment(AppStore.self) private var store
    /// In the session's panel, which doesn't scroll, and in a draft over the keyboard: the word without its explanation.
    var brief = false
    @State private var about = false
    @State private var shown = false
    /// The projects whose word was put away on this device.
    @AppStorage("aroundNo") private var no = ""

    private var has: ProjectRepos? { store.around[project] }
    private var refused: Bool { no.split(separator: "\n").contains(Substring(project)) }

    var body: some View {
        if let has, has.around == true {
            repos(has.repos)
        } else if let hint = has?.hint, let say, !refused {
            word(hint, say)
        }
    }

    /// One row: the session's panel doesn't scroll.
    private func repos(_ list: [ProjectRepos.Repo]) -> some View {
        Button { Haptics.tap(); shown = true } label: {
            HStack(spacing: 12) {
                VStack(alignment: .leading, spacing: 3) {
                    Text(tr("Repositories", "Репозитории")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                    Text(list.isEmpty ? tr("None yet", "Пока ни одного") : list.map(\.name).joined(separator: ", ")).font(.ui(13)).foregroundStyle(Theme.muted)
                    if let s = Self.state(list) { Text(s.0).font(.ui(13)).foregroundStyle(s.1) }
                }
                .lineLimit(1)
                Spacer(minLength: 0)
                Image(systemName: "chevron.right").font(.ui(12, .semibold)).foregroundStyle(Theme.faint)
            }
            .padding(16).frame(maxWidth: .infinity, alignment: .leading)
            .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous)).contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("around.repos")
        .sheet(isPresented: $shown) { ReposSheet(list: list) }
    }

    /// What's worth a word before one looks: a repository that isn't here, tasks' work that isn't merged.
    private static func state(_ list: [ProjectRepos.Repo]) -> (String, Color)? {
        let gone = list.filter { $0.missing == true }.count, n = list.reduce(0) { $0 + ($1.branches?.count ?? 0) }
        if gone > 0 { return (trc("Not on this Mac: \(gone)", "Нет на этом Маке: \(gone)"), Theme.attention) }
        return n > 0 ? (waiting(n), Theme.muted) : nil
    }

    static func waiting(_ n: Int) -> String {
        tr("\(n) task " + (n == 1 ? "branch" : "branches") + " not merged", "Не влито: " + many(n, "ветка задачи", "ветки задач", "веток задач"))
    }

    private func word(_ hint: String, _ say: @escaping (String) -> Void) -> some View {
        let several = hint == "several"
        return VStack(alignment: .leading, spacing: 8) {
            HStack(alignment: .firstTextBaseline) {
                Text(several ? tr("Several repositories in one folder", "В папке несколько репозиториев") : tr("Others work in this repository too", "В этот репозиторий пишут и другие"))
                    .font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                Spacer(minLength: 8)
                Button { withAnimation(.snappy) { no += project + "\n" } } label: {
                    Image(systemName: "xmark").font(.ui(12, .semibold)).foregroundStyle(Theme.faint).padding(8).contentShape(Rectangle())
                }
                .buttonStyle(.plain).padding(-8)
                .accessibilityLabel(tr("Hide", "Скрыть"))
                .accessibilityIdentifier("around.no")
            }
            if !brief { Text(several ? tr("A private project around them does several tasks at once, and your notes and tools get a history of their own.", "В личном проекте вокруг них задачи пойдут по нескольку сразу, а у ваших заметок и инструментов будет своя история.")
                 : tr("Notes, plans and tools of your own can lie beside it, in a private project around it, and never get into it.", "Свои заметки, планы и инструменты можно держать рядом, в личном проекте вокруг него: в сам репозиторий они не попадут."))
                .font(.ui(13.5)).foregroundStyle(Theme.muted) }
            Button { Haptics.tap(); about = true } label: {
                Text(tr("How it works", "Как это устроено")).font(.ui(14, .medium)).foregroundStyle(Theme.link).padding(.vertical, 4).contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("around.how")
        }
        .fixedSize(horizontal: false, vertical: true)
        .padding(16).frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
        .sheet(isPresented: $about) {
            AroundSheet(name: project, several: several) { text, _ in
                about = false
                say(text)
            }
        }
    }
}

/// The project's repositories: where each is from, what tasks begin from, which of their branches wait.
private struct ReposSheet: View {
    let list: [ProjectRepos.Repo]

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                Text(tr("Repositories", "Репозитории")).font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                Text(tr("Nothing of this project goes into them: notes and tools stay beside them.", "Из проекта в них ничего не попадает: заметки и инструменты лежат рядом."))
                    .font(.ui(15)).foregroundStyle(Theme.muted)
                if list.isEmpty {
                    Text(tr("None yet. Give the chat an address, and it brings the repository in.", "Пока ни одного. Дайте чату адрес, и он склонирует репозиторий.")).font(.ui(15)).foregroundStyle(Theme.text)
                }
                ForEach(list) { r in
                    VStack(alignment: .leading, spacing: 4) {
                        Text(r.name).font(.code(15)).foregroundStyle(Theme.text)
                        Text(line(r)).font(.ui(13.5)).foregroundStyle(r.missing == true ? Theme.attention : Theme.muted)
                        if let b = r.branches, !b.isEmpty {
                            Text(AroundCard.waiting(b.count)).font(.ui(13.5)).foregroundStyle(Theme.muted).padding(.top, 4)
                            ForEach(b, id: \.self) { Text($0).font(.code(13)).foregroundStyle(Theme.codeText) }
                        }
                    }
                    .padding(14).frame(maxWidth: .infinity, alignment: .leading)
                    .background(Theme.raised, in: .rect(cornerRadius: 14, style: .continuous))
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("repo.\(r.name)")
                }
            }
            .fixedSize(horizontal: false, vertical: true)
            .padding(.horizontal, 22).padding(.top, 28).padding(.bottom, 24)
        }
        .macCloseButton()
        .background(Theme.surface)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
        .presentationDetents([.medium, .large])
        .presentationDragIndicator(.visible)
    }

    private func line(_ r: ProjectRepos.Repo) -> String {
        if r.missing == true { return trc("Not on this Mac. Ask the chat to bring it in", "На этом Маке его нет. Попросите чат склонировать") }
        var parts = [r.url.map(Self.short) ?? trc("only on this Mac", "только на этом Маке")]
        if let b = r.branch { parts.append(b) }
        return parts.joined(separator: " · ")
    }

    /// git@gitlab.com:team/shop.git → gitlab.com/team/shop
    static func short(_ url: String) -> String {
        var s = url
        if let r = s.range(of: "://") { s = String(s[r.upperBound...]) } else { s = s.replacingOccurrences(of: ":", with: "/") }
        if let at = s.firstIndex(of: "@"), at < s.firstIndex(of: "/") ?? s.endIndex { s = String(s[s.index(after: at)...]) }
        return s.hasSuffix(".git") ? String(s.dropLast(4)) : s
    }
}

/// How such a project is laid out, and the way to one: for a new one the repositories' addresses, for one that's there a word to its chat.
struct AroundSheet: View {
    /// The project that would become one; nil: a new one.
    var name: String?
    var several = false
    /// The new project is being made, or couldn't be: the addresses stay here to be corrected.
    var sending = false
    var error: String?
    /// What to say in the chat, and the addresses.
    let go: (String, [String]) -> Void
    @State private var links = ""
    @FocusState private var typing: Bool

    /// One in a line, or several with spaces or commas between.
    private var addresses: [String] { links.split { $0.isWhitespace || $0 == "," }.map(String.init) }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                Text(name == nil ? tr("Around repositories", "Вокруг репозиториев") : several ? tr("A private project around them", "Личный проект вокруг репозиториев") : tr("A private project around it", "Личный проект вокруг репозитория")).font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                Text(tr("For code where nothing of your own may go: a company's, a public or somebody else's repository. Or for one project made of several.",
                        "Для кода, в который нельзя класть своё: рабочего, публичного или чужого репозитория. Или когда репозиториев в проекте несколько."))
                    .font(.ui(15)).foregroundStyle(Theme.muted)
                if name == nil { field }
                layout
                VStack(alignment: .leading, spacing: 10) {
                    point("lock", tr("Notes, tools and rules for the agents stay in the project, with a private history. Nothing of them gets into the repositories.", "Заметки, инструменты и правила для агентов остаются в проекте, со своей личной историей. В репозитории ничего из этого не попадает."))
                    point("square.on.square", tr("Each task works in a copy of its own with all the repositories, so several can go at once.", "Каждая задача работает в своей копии со всеми репозиториями, поэтому можно делать несколько сразу."))
                    point("arrow.triangle.branch", tr("What a task does in a repository stays there on a branch of its own. Merging it or sending it to the server is up to you.", "Сделанное задачей остаётся в репозитории отдельной веткой. Влить её или отправить на сервер, решаете вы."))
                }
                if name != nil {
                    Text(several ? tr("The repositories move into repos/ as they are, with everything uncommitted. First the chat says what goes where, and asks.", "Репозитории переедут в repos/ как есть, со всем незакоммиченным. Сначала чат расскажет, что куда ляжет, и спросит.")
                         : tr("The repository moves one folder down, into repos/, as it is, with everything uncommitted. The project keeps its name, chat and tasks. First the chat says what goes where, and asks.", "Репозиторий переедет на папку глубже, в repos/, как есть, со всем незакоммиченным. Имя, чат и задачи проекта останутся. Сначала чат расскажет, что куда ляжет, и спросит."))
                        .font(.ui(14)).foregroundStyle(Theme.muted)
                    button(tr("Prepare it in the chat", "Подготовить в чате")) {
                        go(tr("Make this a private project around \(several ? "its repositories" : "this repository"). First tell me what goes where and what might break, and ask.",
                              "Сделай этот проект личным вокруг \(several ? "его репозиториев" : "этого репозитория"). Сначала расскажи, что куда ляжет и что может сломаться, и спроси."), [])
                    }
                }
            }
            .fixedSize(horizontal: false, vertical: true)
            .padding(.horizontal, 22).padding(.top, 28).padding(.bottom, 24)
        }
        .scrollDismissesKeyboard(.interactively)
        .macCloseButton()
        .background(Theme.surface)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
        .presentationDetents([.large])
        .presentationDragIndicator(.visible)
    }

    @ViewBuilder private var field: some View {
        VStack(alignment: .leading, spacing: 10) {
            TextField("", text: $links, prompt: Text(verbatim: "git@gitlab.com:team/shop.git").foregroundStyle(Theme.faint), axis: .vertical)
                .font(.code(14)).foregroundStyle(Theme.text)
                .lineLimit(2...6)
                .textInputAutocapitalization(.never).autocorrectionDisabled().keyboardType(.URL)
                .focused($typing)
                .padding(14)
                .background(Theme.ground, in: .rect(cornerRadius: 14, style: .continuous))
                .accessibilityIdentifier("around.links")
            Text(trc("The address of a repository; several, each on a line of its own. From any server: GitHub, GitLab, your company's. Git on the Mac brings them with the sign-in it has.",
                     "Адрес репозитория; если их несколько, каждый с новой строки. С любого сервера: GitHub, GitLab, сервер компании. Их склонирует git на Маке с тем входом, что у него есть."))
                .font(.ui(13)).foregroundStyle(Theme.muted)
            button(tr("Create the project", "Создать проект")) {
                go(tr("Make a project around " + (addresses.count == 1 ? "this repository:" : "these repositories:"), "Сделай проект вокруг " + (addresses.count == 1 ? "этого репозитория:" : "этих репозиториев:")) + "\n" + addresses.joined(separator: "\n"), addresses)
            }
            .disabled(addresses.isEmpty || sending).opacity(addresses.isEmpty || sending ? 0.4 : 1)
            if let error {
                Text(error).font(.ui(14)).foregroundStyle(Theme.red).accessibilityIdentifier("around.error")
            }
        }
    }

    private func button(_ title: String, _ run: @escaping () -> Void) -> some View {
        Button { Haptics.tap(); run() } label: {
            Text(title).font(.ui(16, .semibold)).foregroundStyle(Theme.ground)
                .frame(maxWidth: .infinity).frame(height: 48).background(Theme.aurora, in: Capsule())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("around.go")
    }

    private var layout: some View {
        VStack(alignment: .leading, spacing: 5) {
            folder(name ?? tr("project", "проект"), 0, tr("yours, private", "ваше, личное"), Theme.violet)
            folder(tr("notes, tools", "заметки, инструменты"), 1, nil, Theme.violet)
            folder("repos", 1, nil, Theme.muted)
            if name != nil, !several {
                folder(tr("the repository", "репозиторий"), 2, tr("stays clean", "остаётся чистым"), Theme.accent)
            } else {
                folder("backend", 2, tr("stays clean", "остаётся чистым"), Theme.accent)
                folder("frontend", 2, tr("stays clean", "остаётся чистым"), Theme.accent)
            }
        }
        .padding(14).frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.ground, in: .rect(cornerRadius: 14, style: .continuous))
        .accessibilityElement(children: .combine)
    }

    private func folder(_ s: String, _ deep: CGFloat, _ note: String?, _ color: Color) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 7) {
            Image(systemName: "folder.fill").font(.ui(11)).foregroundStyle(color)
            Text(s).font(.code(13)).foregroundStyle(Theme.text)
            if let note { Text(note).font(.ui(12.5)).foregroundStyle(color) }
        }
        .lineLimit(1)
        .padding(.leading, deep * 18)
    }

    private func point(_ icon: String, _ text: String) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 12) {
            Image(systemName: icon).font(.ui(14, .semibold)).foregroundStyle(Theme.accent).frame(width: 22)
            Text(text).font(.ui(14.5)).foregroundStyle(Theme.text)
        }
    }
}
