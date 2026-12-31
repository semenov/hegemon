import SwiftUI

// A finished task's branch sent to its repository's server for review (backend/requests.go; docs/workshop.md, A request for the branch). It's
// public and can't be taken back, so the panel shows what would go, and only its button sends it. Then the task is in review: the reviewers'
// remarks come here, and go on to the task by another tap.

/// A task's branch as it was sent.
struct ReviewRequest: Codable, Equatable, Sendable, Identifiable {
    var repo: String
    /// sent (the branch is there, a request may not be), open, merged, closed, over.
    var state: String
    var branch: String?
    var url: String?
    var number: Int?
    /// Since the last ones passed on to the task.
    var remarks: Int?
    /// The task has done more since.
    var unsent: Bool?

    var id: String { repo }
    var live: Bool { state == "sent" || state == "open" }
    /// Only a page of the web: the server there may say anything.
    var link: URL? { url.flatMap(URL.init(string:)).flatMap { ["https", "http"].contains($0.scheme?.lowercased() ?? "") ? $0 : nil } }

    var words: String {
        let n = number.map { " #\($0)" } ?? ""
        return switch state {
        case "open": tr("Request\(n) is open", "Запрос\(n) открыт")
        case "merged": tr("Request\(n) is merged", "Запрос\(n) принят и влит")
        case "closed": tr("Request\(n) is closed, not merged", "Запрос\(n) закрыт без слияния")
        case "over": tr("Review is over", "Проверка закончена")
        default: link == nil ? tr("The branch is on the server", "Ветка на сервере") : tr("The branch is on the server. Open a request", "Ветка на сервере. Открыть запрос")
        }
    }
    var color: Color {
        switch state {
        case "merged": Theme.accent
        case "closed": Theme.attention
        case "over": Theme.muted
        default: Theme.violet
        }
    }
}

/// What would be sent, and what the reviewers wrote, as the computer sees it now.
struct ReviewView: Decodable, Equatable, Sendable {
    struct Repo: Decodable, Equatable, Sendable, Identifiable {
        struct Commit: Decodable, Equatable, Sendable { var hash: String; var subject: String }
        var repo: String
        var to: String?
        var base: String?
        var branch: String?
        var title: String?
        var text: String?
        var commits: [Commit]?
        /// Files that may have keys in them.
        var secret: [String]?
        /// Commits that name Hegemon or the task.
        var `private`: [String]?
        /// The request is there, these commits are added to it.
        var update: Bool?
        /// Why it can't go; `agent`: the task can put that right.
        var trouble: String?
        var agent: Bool?
        /// The commit that goes, if it can: what's agreed to.
        var head: String?
        var request: ReviewRequest?
        var id: String { repo }
    }
    struct Remark: Decodable, Equatable, Sendable { var repo: String; var at: Double; var by: String; var text: String; var `where`: String? }
    var repos: [Repo]
    var remarks: [Remark]?
}

extension Todo {
    /// The repositories where its work stays on a branch.
    var branches: [String] {
        (work?.parts ?? []).filter { $0.branch != nil }.compactMap { $0.repo }.filter { $0.hasPrefix("repos/") }.map { String($0.dropFirst(6)) }
    }

    /// What happened to its branch at the server (evReview).
    static func reviewed(_ how: String?) -> String {
        switch how {
        case "sent", "open": tr("Sent for review", "Отправлена на проверку")
        case "update": tr("New commits sent for review", "Новые коммиты отправлены на проверку")
        case "remarks": tr("Remarks from the reviewers", "Замечания проверяющих")
        case "merged": tr("The request is merged", "Запрос принят и влит")
        case "closed": tr("The request is closed, not merged", "Запрос закрыт без слияния")
        default: tr("Review is over", "Проверка закончена")
        }
    }
}

extension ChatModel {
    /// nil, or why not. The branch may be large and the server slow.
    func sendForReview(_ todo: String, _ heads: [String: String]) async -> String? { await review(["id": todo, "heads": heads]) }
    func reviewOver(_ todo: String) async -> String? { await review(["id": todo, "over": true]) }
    func passRemarks(_ todo: String) async -> String? {
        await review(["id": todo, "pass": true, "client_id": UUID().uuidString, "text": tr("Look at the reviewers' remarks and put right what's needed.", "Разбери замечания проверяющих и исправь, что нужно.")])
    }
    func fixBranch(_ todo: String) async -> String? {
        await review(["id": todo, "fix": true, "client_id": UUID().uuidString, "text": tr("Get the branch ready to be sent for review.", "Приведи ветку в порядок, чтобы её можно было отправить на проверку.")])
    }
    private func review(_ body: [String: Any]) async -> String? {
        let e = await todoCall("POST", "requesttodo", body, timeout: 240)
        if let t = body["id"] as? String { await refind(t) }
        return e
    }
}

/// On the page of a task whose work waits on a branch in a repository, or was sent from there.
struct ReviewCard: View {
    let task: Todo
    let project: String
    let open: () -> Void
    @Environment(AppStore.self) private var store
    @Environment(\.openURL) private var openURL

    private var sent: [ReviewRequest] { task.requests ?? [] }
    /// Without an address there's nowhere to send it.
    private var homeless: Bool {
        guard let repos = store.around[project]?.repos else { return false }
        return !repos.contains { task.branches.contains($0.name) && $0.url?.isEmpty == false }
    }

    var body: some View {
        if store.server?.can("requests") == true, !sent.isEmpty || task.status == .done && !task.branches.isEmpty {
            ZStack {
                if sent.isEmpty && homeless { Color.clear.frame(height: 0) } else { card }
            }
            .asksRepos(project)
        }
    }

    private var card: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(alignment: .top, spacing: 12) {
                Image(systemName: "arrow.triangle.pull").font(.ui(15, .semibold)).foregroundStyle(Theme.violet)
                    .frame(width: 38, height: 38)
                    .background(Theme.violet.opacity(0.16), in: .rect(cornerRadius: 11, style: .continuous))
                    .accessibilityHidden(true)
                VStack(alignment: .leading, spacing: 2) {
                    Text(sent.isEmpty ? trc("The work is only on this Mac", "Работа пока только на этом Маке") : sent.contains(where: \.live) ? tr("In review", "На проверке") : tr("Review", "Проверка"))
                        .font(.ui(15.5, .semibold)).foregroundStyle(Theme.text).accessibilityIdentifier("review.title")
                    if sent.isEmpty {
                        Text(tr("On a branch in \(task.branches.joined(separator: ", ")). It can be sent to the server for review.", "На ветке в \(task.branches.joined(separator: ", ")). Её можно отправить на сервер, на проверку."))
                            .font(.ui(13)).foregroundStyle(Theme.muted)
                    }
                    ForEach(sent) { row($0) }
                }
                .fixedSize(horizontal: false, vertical: true)
                Spacer(minLength: 0)
            }
            if let b = button {
                Button { Haptics.tap(); open() } label: {
                    Text(b).font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                        .padding(.horizontal, 14).padding(.vertical, 9)
                        .overlay(RoundedRectangle(cornerRadius: 18, style: .continuous).strokeBorder(Theme.line))
                        .contentShape(.rect(cornerRadius: 18, style: .continuous))
                }
                .buttonStyle(.plain)
                .padding(.leading, 50)
                .accessibilityIdentifier("review.button")
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .pageCard()
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("task.review")
    }

    private var button: String? {
        let n = sent.reduce(0) { $0 + ($1.remarks ?? 0) }
        if n > 0 { return tr("New remarks: \(n)", "Новые замечания: \(n)") }
        guard task.status == .done else { return nil }
        if sent.isEmpty { return tr("See what will be sent", "Посмотреть, что уйдёт") }
        if sent.contains(where: { $0.unsent == true }) { return tr("Send the new commits", "Отправить новые коммиты") }
        return sent.contains(where: \.live) ? tr("More", "Подробнее") : nil
    }

    private func row(_ r: ReviewRequest) -> some View {
        Button { if let u = r.link { Haptics.tap(); openURL(u) } } label: {
            HStack(spacing: 6) {
                Text((sent.count > 1 ? r.repo + ": " : "") + r.words).font(.ui(14)).foregroundStyle(r.link == nil ? r.color : Theme.link).multilineTextAlignment(.leading)
                if r.link != nil { Image(systemName: "arrow.up.right").font(.ui(10.5, .semibold)).foregroundStyle(Theme.link).accessibilityHidden(true) }
            }
            .padding(.vertical, 5).contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .disabled(r.link == nil)
        .accessibilityIdentifier("review.link.\(r.repo)")
    }
}

/// Before it's sent: where to, under what words, which commits. And what came back.
struct ReviewPanel: View {
    let chat: ChatModel
    let id: String
    @Environment(\.dismiss) private var dismiss
    @State private var view: ReviewView?
    @State private var problem: String?
    @State private var error: String?
    @State private var busy = false
    @State private var height: CGFloat = 420

    private var todo: Todo? { chat.todo(id) }
    private var going: [ReviewView.Repo] { view?.repos.filter { $0.head != nil && $0.trouble == nil } ?? [] }
    private var stuck: [ReviewView.Repo] { view?.repos.filter { $0.trouble != nil } ?? [] }
    private var remarks: [ReviewView.Remark] { view?.remarks ?? [] }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                HStack {
                    Text(tr("Review", "Проверка")).font(.ui(22, .semibold)).foregroundStyle(Theme.text).accessibilityAddTraits(.isHeader)
                    Spacer()
                    #if !targetEnvironment(macCatalyst)
                    Button { dismiss() } label: {
                        Image(systemName: "xmark").font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                            .frame(width: 38, height: 38).background(Theme.raised, in: Circle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(tr("Close", "Закрыть"))
                    .accessibilityIdentifier("review.close")
                    #endif
                }
                if view != nil {
                    Part { if !remarks.isEmpty { written } }
                    Part { if !going.isEmpty { sending } }
                    Part { if !stuck.isEmpty { cannot } }
                    Part { ending }
                } else if let problem {
                    Text(problem).font(.ui(15)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                } else {
                    VStack(spacing: 12) {
                        ProgressView().tint(Theme.muted)
                        Text(tr("Asking the repository's server", "Спрашиваю сервер репозитория")).font(.ui(14)).foregroundStyle(Theme.muted)
                    }
                    .frame(maxWidth: .infinity).padding(.vertical, 40)
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 22).padding(.top, 20).padding(.bottom, 24)
            .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
        }
        .scrollBounceBehavior(.basedOnSize)
        .panelLook([.height(height)], grabber: .hidden)
        .task { await load() }
        .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) {
            Button("OK") {}
        } message: {
            Text(error ?? "")
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("review.panel")
    }

    private func load() async {
        guard let store = chat.store else { return }
        do {
            let data = try await store.call("GET", "/api/chats/\(chat.id)/request?todo=" + ChatModel.query(id), timeout: 120)
            view = try JSONDecoder().decode(ReviewView.self, from: data)
            problem = nil
        } catch {
            if !Task.isCancelled { problem = error.localizedDescription }
        }
    }

    // What goes.

    @ViewBuilder private var sending: some View {
        ForEach(going) { r in
            VStack(alignment: .leading, spacing: 10) {
                VStack(alignment: .leading, spacing: 3) {
                    Text(r.repo).font(.ui(16, .semibold)).foregroundStyle(Theme.text)
                    Text((r.to.map(ReposSheet.short) ?? "") + " · " + (r.branch ?? "") + " → " + (r.base ?? "")).font(.code(12.5)).foregroundStyle(Theme.muted)
                        .fixedSize(horizontal: false, vertical: true)
                }
                if r.update != true, let title = r.title {
                    VStack(alignment: .leading, spacing: 4) {
                        Text(title).font(.ui(15.5, .medium)).foregroundStyle(Theme.text)
                        if let t = r.text, !t.isEmpty { Text(t).font(.ui(14)).foregroundStyle(Theme.muted) }
                    }
                    .fixedSize(horizontal: false, vertical: true)
                    .textSelection(.enabled)
                    .accessibilityIdentifier("review.words")
                }
                VStack(alignment: .leading, spacing: 5) {
                    ForEach(Array((r.commits ?? []).prefix(12).enumerated()), id: \.offset) { _, c in
                        HStack(alignment: .firstTextBaseline, spacing: 8) {
                            Text(c.hash.prefix(7)).font(.code(12)).foregroundStyle(Theme.faint)
                            Text(c.subject).font(.ui(13.5)).foregroundStyle(Theme.text).fixedSize(horizontal: false, vertical: true)
                        }
                    }
                    if let n = r.commits?.count, n > 12 { Text(tr("and \(n - 12) more", "и ещё \(n - 12)")).font(.ui(13)).foregroundStyle(Theme.faint) }
                }
                if let s = r.secret, !s.isEmpty { mind(tr("There may be keys in these files: \(s.joined(separator: ", "))", "В этих файлах могут быть ключи: \(s.joined(separator: ", "))"), "review.secret") }
                if let p = r.private, !p.isEmpty { mind(tr("These commits name Hegemon or the task's number: \(p.joined(separator: "; "))", "В этих коммитах упомянут Hegemon или номер задачи: \(p.joined(separator: "; "))"), "review.private") }
            }
            .padding(14).frame(maxWidth: .infinity, alignment: .leading)
            .background(Theme.raised, in: .rect(cornerRadius: 14, style: .continuous))
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("review.repo.\(r.repo)")
        }
        Text(tr("Everyone who sees the repository will see this. It can't be fully taken back.", "Это увидят все, кому виден репозиторий. Полностью отменить отправку нельзя."))
            .font(.ui(14)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
        main(going.allSatisfy { $0.update == true } ? tr("Send the new commits", "Отправить новые коммиты") : tr("Send for review", "Отправить на проверку"), "review.go") {
            await chat.sendForReview(id, Dictionary(uniqueKeysWithValues: going.map { ($0.repo, $0.head ?? "") }))
        }
    }

    @ViewBuilder private var cannot: some View {
        ForEach(stuck) { r in
            VStack(alignment: .leading, spacing: 4) {
                Text(r.repo).font(.ui(16, .semibold)).foregroundStyle(Theme.text)
                mind(ServerText.show(r.trouble ?? "") + fullStop, "review.trouble")
            }
        }
        if let t = todo, stuck.contains(where: { $0.agent == true }) {
            Text(tr("\(t.agent) can put that right in this task. Nothing is sent until you say so here.", "\(t.agent) может исправить это в этой же задаче. Без вашего нажатия здесь ничего не уйдёт."))
                .font(.ui(14)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
            main(tr("Have \(t.agent) do it", "Поручить \(t.agent)"), "review.fix") { await chat.fixBranch(id) }
        }
    }

    // What came back.

    @ViewBuilder private var written: some View {
        ForEach(Array(remarks.enumerated()), id: \.offset) { _, m in
            VStack(alignment: .leading, spacing: 4) {
                Text(m.by).font(.ui(14, .semibold)).foregroundStyle(Theme.violet)
                if let w = m.where, !w.isEmpty { Text(w).font(.code(12)).foregroundStyle(Theme.muted).lineLimit(1).truncationMode(.head) }
                Text(m.text).font(.ui(14.5)).foregroundStyle(Theme.text).fixedSize(horizontal: false, vertical: true).textSelection(.enabled)
            }
            .padding(14).frame(maxWidth: .infinity, alignment: .leading)
            .background(Theme.raised, in: .rect(cornerRadius: 14, style: .continuous))
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("review.remark")
        }
        if let t = todo {
            main(tr("Pass to \(t.agent)", "Передать \(t.agent)"), "review.pass") { await chat.passRemarks(id) }
        }
    }

    @ViewBuilder private var ending: some View {
        if going.isEmpty, stuck.isEmpty, remarks.isEmpty {
            Text((todo?.requests ?? []).contains(where: \.live) ? tr("Everything is sent, and there are no new remarks.", "Всё отправлено, новых замечаний нет.") : tr("There's nothing to send.", "Отправлять нечего."))
                .font(.ui(16)).foregroundStyle(Theme.text).fixedSize(horizontal: false, vertical: true)
                .accessibilityIdentifier("review.nothing")
        }
        if (todo?.requests ?? []).contains(where: \.live) {
            Button { act { await chat.reviewOver(id) } } label: {
                Text(tr("The review is over", "Проверка закончена")).font(.ui(15, .medium)).foregroundStyle(Theme.link)
                    .frame(maxWidth: .infinity).padding(.vertical, 8).contentShape(Rectangle())
            }
            .buttonStyle(.plain).disabled(busy)
            .accessibilityIdentifier("review.over")
        }
    }

    private func mind(_ s: String, _ name: String) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 9) {
            Image(systemName: "exclamationmark.triangle").font(.ui(13, .medium)).foregroundStyle(Theme.attention).accessibilityHidden(true)
            Text(s).font(.ui(14)).foregroundStyle(Theme.text).fixedSize(horizontal: false, vertical: true).accessibilityIdentifier(name)
        }
    }

    private func main(_ s: String, _ name: String, _ run: @escaping () async -> String?) -> some View {
        Button { act(run) } label: {
            ZStack {
                Text(s).opacity(busy ? 0 : 1)
                if busy { ProgressView().tint(Theme.ground) }
            }
            .frame(maxWidth: .infinity)
        }
        .buttonStyle(AmberButton())
        .disabled(busy)
        .accessibilityIdentifier(name)
    }

    private func act(_ run: @escaping () async -> String?) {
        busy = true
        Task {
            let e = await run()
            busy = false
            if let e {
                error = e
                await load() // as it is now
            } else {
                Haptics.done()
                dismiss()
            }
        }
    }
}
