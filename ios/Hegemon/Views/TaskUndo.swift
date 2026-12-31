import SwiftUI

// Taking what a finished task changed out of the project again, and putting it back (backend/undo.go; docs/projects-list.md, Undoing what a
// task changed). Not cancelling (TaskCancel.swift), which is for one that isn't finished: here it's "undo changes" / «убрать изменения».

/// What would happen, as the computer sees it now.
struct UndoView: Decodable, Equatable, Sendable {
    struct Named: Decodable, Equatable, Sendable { var key: String; var name: String }
    /// The changes are out: it's about putting them back.
    var back: Bool?
    /// It can't be done by the computer itself: nothing, changed, open, shared, mixed, gone, many, busy.
    var why: String?
    var files: Int?
    var add: Int?
    var del: Int?
    /// Files where others' later work stays.
    var kept: [String]?
    /// Files in the way; with "shared", the tasks.
    var clash: [String]?
    /// It was sent to another repository already.
    var pushed: Bool?
    /// It's done once this one is over.
    var after: Named?
    /// Tasks that go on from it.
    var next: [Named]?
    /// Repositories where its work stays on a branch.
    var left: [String]?
}

/// Asked for and not done yet.
struct Undoing: Codable, Equatable, Sendable {
    var at: Double
    var back: Bool?
    var agent: Bool?
    var why: String?
    /// For its turn among the merges.
    var waits: Bool { agent != true && why == nil }
}

extension Todo {
    var isUndone: Bool { status == .done && (undone ?? 0) > 0 }
    /// It has brought something into the project itself, and is over.
    var canUndo: Bool { status == .done && undoing?.waits != true && work?.parts?.contains { $0.repo == nil && $0.branch == nil } == true }

    static func undoName(back: Bool) -> String { back ? tr("Bring changes back", "Вернуть изменения") : tr("Undo changes", "Убрать изменения") }
    static func undoneWords(back: Bool, by who: String, user: Bool) -> String {
        switch (back, user) {
        case (false, true): tr("You undid its changes", "Вы убрали её изменения из проекта")
        case (true, true): tr("You brought its changes back", "Вы вернули её изменения в проект")
        case (false, false): tr("\(who) undid its changes", "\(who) убрал её изменения из проекта")
        case (true, false): tr("\(who) brought its changes back", "\(who) вернул её изменения в проект")
        }
    }
}

extension AppStore {
    var undoesTasks: Bool { server?.can("undo") == true }
}

/// On the page of a task whose changes are out of the project, or are to be, or couldn't be taken out.
struct UndoneCard: View {
    let task: Todo
    let open: () -> Void
    let drop: () -> Void

    var body: some View {
        if let u = task.undoing, u.agent != true {
            if u.waits {
                card("hourglass", Theme.violet, u.back == true ? tr("The changes will be back soon", "Изменения скоро вернутся") : tr("The changes will be undone soon", "Изменения скоро уберутся"),
                     tr("Another task is being merged. This happens by itself right after it.", "Сейчас вливается другая задача. Это произойдёт само сразу после неё."),
                     tr("Don't do it", "Не нужно"), drop)
            } else {
                card("exclamationmark.triangle", Theme.attention, u.back == true ? tr("The changes couldn't be brought back", "Не удалось вернуть изменения") : tr("The changes couldn't be undone", "Не удалось убрать изменения"),
                     tr("Nothing in the project was touched.", "В проекте ничего не тронуто."), tr("Why, and what to do", "Почему и что делать"), open)
            }
        } else if task.isUndone {
            card("arrow.uturn.backward", Theme.muted, tr("Changes undone", "Изменения убраны"), tr("What this task changed isn't in the project now.", "Того, что изменила эта задача, сейчас в проекте нет.") + when,
                 Todo.undoName(back: true), open)
        }
    }

    private var when: String {
        let at = Date(timeIntervalSince1970: (task.undone ?? 0) / 1000)
        let day = Calendar.current.isDateInToday(at) ? "" : Language.shared.dates("dMMM").string(from: at) + ", "
        return " " + day + TimeStamp.clock(at) + "."
    }

    private func card(_ icon: String, _ color: Color, _ title: String, _ note: String, _ button: String, _ tap: @escaping () -> Void) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(alignment: .top, spacing: 12) {
                Image(systemName: icon).font(.ui(15, .semibold)).foregroundStyle(color)
                    .frame(width: 38, height: 38)
                    .background(color.opacity(0.16), in: .rect(cornerRadius: 11, style: .continuous))
                    .accessibilityHidden(true)
                VStack(alignment: .leading, spacing: 2) {
                    Text(title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text).accessibilityIdentifier("undone.title")
                    Text(note).font(.ui(13)).foregroundStyle(Theme.muted)
                }
                .fixedSize(horizontal: false, vertical: true)
                Spacer(minLength: 0)
            }
            Button { Haptics.tap(); tap() } label: {
                Text(button).font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                    .padding(.horizontal, 14).padding(.vertical, 9)
                    .overlay(RoundedRectangle(cornerRadius: 18, style: .continuous).strokeBorder(Theme.line))
                    .contentShape(.rect(cornerRadius: 18, style: .continuous))
            }
            .buttonStyle(.plain)
            .padding(.leading, 50)
            .accessibilityIdentifier("undone.button")
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .pageCard()
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("task.undone")
    }
}

/// Before it's done: what goes and what doesn't. The button promises no more than that.
struct UndoPanel: View {
    let chat: ChatModel
    let id: String
    @Environment(\.dismiss) private var dismiss
    @State private var view: UndoView?
    @State private var problem: String?
    @State private var error: String?
    @State private var busy = false
    @State private var height: CGFloat = 420

    private var todo: Todo? { chat.todo(id) }
    private var back: Bool { view?.back ?? todo?.isUndone ?? false }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                HStack {
                    Text(Todo.undoName(back: back)).font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                        .accessibilityAddTraits(.isHeader)
                    Spacer()
                    #if !targetEnvironment(macCatalyst)
                    Button { dismiss() } label: {
                        Image(systemName: "xmark").font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                            .frame(width: 38, height: 38).background(Theme.raised, in: Circle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(tr("Close", "Закрыть"))
                    .accessibilityIdentifier("undo.close")
                    #endif
                }
                if let v = view {
                    if let why = v.why { cannot(v, why) } else { will(v) }
                } else if let problem {
                    Text(problem).font(.ui(15)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                } else {
                    ProgressView().tint(Theme.muted).frame(maxWidth: .infinity).padding(.vertical, 40)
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
        .accessibilityIdentifier("undo.panel")
    }

    private func load() async {
        guard let store = chat.store else { return }
        do {
            let data = try await store.call("GET", "/api/chats/\(chat.id)/undo?todo=" + ChatModel.query(id), timeout: 60)
            view = try JSONDecoder().decode(UndoView.self, from: data)
            problem = nil
        } catch {
            if !Task.isCancelled { problem = error.localizedDescription }
        }
    }

    @ViewBuilder private func will(_ v: UndoView) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(back ? tr("What the task changed will be in the project again.", "То, что изменила задача, снова будет в проекте.")
                 : tr("What the task changed goes out of the project, and only that.", "Из проекта уйдёт то, что изменила задача, и только это."))
                .font(.ui(16)).foregroundStyle(Theme.text).fixedSize(horizontal: false, vertical: true)
            HStack(spacing: 10) {
                Text(LineCounts.files(v.files ?? 0)).font(.ui(14.5, .medium)).foregroundStyle(Theme.muted)
                LineCounts(add: v.add ?? 0, del: v.del ?? 0, size: 13)
            }
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("undo.files")
        }
        VStack(alignment: .leading, spacing: 13) {
            if let a = v.after {
                row("hourglass", Theme.violet, tr("Not at once: \(a.key), “\(a.name)”, is being merged. It happens by itself right after.", "Не сразу: сейчас вливается \(a.key) «\(a.name)». Это произойдёт само сразу после неё."), "undo.after")
            }
            if let n = v.next, !n.isEmpty {
                row("exclamationmark.triangle", Theme.attention, next(n), "undo.next")
            }
            if !back {
                row("shippingbox", Theme.muted, tr("What it did outside the project stays: installed apps, what was deployed to a server, published or sent, and created things.",
                                                  "Что она сделала вне проекта, останется: установленное, выложенное на сервер, опубликованное, отправленное и созданное."), "undo.outside")
            } else {
                row("shippingbox", Theme.muted, tr("Nothing is installed or deployed by this.", "Ничего при этом не устанавливается и не выкладывается."), "undo.outside")
            }
            if v.pushed == true {
                row("arrow.up.circle", Theme.muted, tr("It was pushed to a remote repository. Nothing changes there until the project is pushed again.",
                                                      "Это уже отправлено в удалённый репозиторий. Там всё останется как есть, пока проект не отправят снова."), "undo.pushed")
            }
            if let l = v.left, !l.isEmpty {
                row("arrow.triangle.branch", Theme.muted, tr("Its work in \(l.joined(separator: ", ")) stays there, on a branch.", "Её работа в \(l.joined(separator: ", ")) останется там, на своей ветке."), "undo.left")
            }
            if let k = v.kept, !k.isEmpty {
                let n = k.count
                row("person.2", Theme.muted, tr("Later changes in \(n == 1 ? "1 of these files" : "\(n) of these files") stay.", "Более поздние изменения в \(n) из этих файлов останутся."), "undo.kept")
            }
            row("arrow.uturn.backward", Theme.muted, back ? tr("You can undo it again.", "Потом их снова можно убрать.") : tr("You can bring the changes back later.", "Потом изменения можно вернуть."), "undo.later")
        }
        Button { act(agent: false) } label: { label(back ? tr("Bring back", "Вернуть в проект") : tr("Undo changes", "Убрать из проекта")) }
            .buttonStyle(AmberButton())
            .disabled(busy)
            .accessibilityIdentifier("undo.go")
    }

    @ViewBuilder private func cannot(_ v: UndoView, _ why: String) -> some View {
        Text(words(v, why)).font(.ui(16)).foregroundStyle(Theme.text).fixedSize(horizontal: false, vertical: true)
            .accessibilityIdentifier("undo.why")
        if let c = v.clash, !c.isEmpty {
            VStack(alignment: .leading, spacing: 6) {
                ForEach(c.prefix(5), id: \.self) { x in
                    if why == "shared" { TaskKey.label(x, size: 14) } else { Text(x).font(.code(13)).foregroundStyle(Theme.muted).lineLimit(1).truncationMode(.head) }
                }
                if c.count > 5 { Text(tr("and \(c.count - 5) more", "и ещё \(c.count - 5)")).font(.ui(13)).foregroundStyle(Theme.faint) }
            }
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("undo.clash")
        }
        if why != "nothing", why != "busy", let t = todo {
            Text(tr("\(t.agent) can sort it out in this task's chat: it takes the task up again, and tells you what came of it.", "С этим может разобраться \(t.agent) в чате этой задачи: возьмёт её снова в работу и напишет, что получилось."))
                .font(.ui(14.5)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
            if let n = v.next, !n.isEmpty { row("exclamationmark.triangle", Theme.attention, next(n), "undo.next") }
            Button { act(agent: true) } label: { label(tr("Have \(t.agent) do it", "Поручить \(t.agent)")) }
                .buttonStyle(AmberButton())
                .disabled(busy)
                .accessibilityIdentifier("undo.agent")
        }
    }

    private func next(_ n: [UndoView.Named]) -> String {
        let names = n.prefix(3).map { tr("\($0.key), “\($0.name)”", "\($0.key) «\($0.name)»") }.joined(separator: ", ") + (n.count > 3 ? tr(" and \(n.count - 3) more", " и ещё \(n.count - 3)") : "")
        return n.count == 1 ? tr("Another task goes on from this one and may need its changes: \(names).", "Эту задачу продолжает другая, ей могут быть нужны эти изменения: \(names).")
            : tr("Other tasks go on from this one and may need its changes: \(names).", "Эту задачу продолжают другие, им могут быть нужны эти изменения: \(names).")
    }

    private func words(_ v: UndoView, _ why: String) -> String {
        let safe = tr(" Nothing was touched.", " В проекте ничего не тронуто.")
        switch why {
        case "nothing": return back ? tr("There's nothing to bring back: the project has it already.", "Возвращать нечего: в проекте всё это уже есть.")
            : tr("There's nothing to undo: none of what this task changed is in the project now.", "Убирать нечего: того, что изменила эта задача, в проекте сейчас нет.")
        case "changed": return tr("The same places have been changed since, so it can't be done cleanly automatically.", "Те же места с тех пор изменили ещё раз, поэтому автоматически это чисто не сделать.") + safe
        case "open": return tr("In the project's folder there are changes in the same places that aren't committed yet, so it can't be done cleanly automatically.", "В папке проекта в тех же местах есть ещё не закоммиченные изменения, поэтому автоматически это чисто не сделать.") + safe
        case "shared": return tr("Its changes are in one commit with those of other tasks, so they can't be told apart automatically.", "Её изменения лежат в одном коммите с изменениями других задач, и автоматически их не разделить.") + safe
        case "mixed": return tr("It worked in the project's folder itself, and some of the commits made meanwhile may not be its own.", "Она работала в самой папке проекта, и часть сделанных за это время коммитов может быть не её.") + safe
        case "busy": return tr("Somebody is in the middle of a merge or a rebase in the project's folder. Once that's over, it can be done here.", "В папке проекта сейчас не закончено слияние или rebase. Когда оно закончится, это можно будет сделать здесь.")
        default: return tr("Not all of its commits can be found in the project, so it can't be done cleanly automatically.", "В проекте нашлись не все её коммиты, поэтому автоматически это чисто не сделать.") + safe
        }
    }

    private func row(_ icon: String, _ color: Color, _ text: String, _ name: String) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 11) {
            Image(systemName: icon).font(.ui(13.5, .medium)).foregroundStyle(color).frame(width: 22).accessibilityHidden(true)
            LinkedText(text, size: 14.5, links: false).foregroundStyle(color == Theme.attention ? Theme.text : Theme.muted).fixedSize(horizontal: false, vertical: true)
                .accessibilityIdentifier(name)
        }
    }

    private func label(_ s: String) -> some View {
        ZStack {
            Text(s).opacity(busy ? 0 : 1)
            if busy { ProgressView().tint(Theme.ground) }
        }
        .frame(maxWidth: .infinity)
    }

    private func act(agent: Bool) {
        let back = back
        busy = true
        Task {
            let e = await chat.undoTodo(id, back: back, agent: agent)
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
