import SwiftUI
import UIKit

/// The one way to a task from anywhere (the user, Dec 24: from the main screen, Back fell out into the
/// project's chat): its page is a screen of its own over the place where it was tapped, so Back is there
/// again. The same for a project's tasks. `.taskOver` opens it from a screen, `TaskOver.show` from a notification.
struct TaskOver: Identifiable {
    let chat: ChatModel
    /// nil: the project's list of tasks.
    var task: String?
    /// A line of the inbox, or all of this chat's (EntryPage, InboxView).
    var entry: String?
    var questions = false
    /// The files of this project (FilesPage.swift); the chat is only its way to the computer.
    var files: String?
    /// The search in this chat (ChatSearch.swift).
    var search = false
    /// The task's session first, its page a step further (a running one in the main list).
    var session = false
    /// The chat wasn't open: it's closed with the page.
    var borrowed = false
    let id = UUID()

    init(chat: ChatModel, task: String? = nil, session: Bool = false, borrowed: Bool = false) {
        (self.chat, self.task, self.session, self.borrowed) = (chat, task, session, borrowed)
    }

    /// A project's files, whether it has a chat or not.
    @MainActor init(_ store: AppStore, files project: String) {
        self.init(chat: ChatModel(id: "files:" + project, store: store))
        files = project
    }

    /// From outside the chat: it's opened for the page only, and what's unread in it stays so.
    @MainActor init(_ store: AppStore, chat: String, task: String? = nil, session: Bool = false) {
        let (m, new) = store.borrow(chat)
        self.init(chat: m, task: task, session: session, borrowed: new)
    }

    /// A project's tasks, or everybody's.
    var isList: Bool { task == nil && entry == nil && !questions && files == nil && !search }

    func same(as o: TaskOver) -> Bool {
        chat.id == o.chat.id && task == o.task && entry == o.entry && questions == o.questions && files == o.files && search == o.search && session == o.session
    }

    /// What a notification is about, a task or a line of the inbox, over whatever is open: by UIKit, as SwiftUI presents only from a screen
    /// with nothing over it yet.
    @MainActor static func show(_ store: AppStore, chat: String, task: String? = nil, entry: String? = nil, tries: Int = 40) {
        if let id = task ?? entry, Push.shared.visibleTasks.last == id {
            // It's there already; a picture or a panel over it goes.
            if let page = Push.shared.pageTop, page.presentedViewController != nil { page.dismiss(animated: true) }
            return
        }
        if SidePages.shared.on {
            var over = TaskOver(store, chat: chat, task: task)
            over.entry = entry
            SidePages.shared.open(over, fresh: true)
            return
        }
        hideKeyboard()
        guard let top = MacFiles.topController() else { return }
        // Something is just coming or going: nothing can be presented on it, and UIKit wouldn't say so.
        if top.isBeingPresented || top.isBeingDismissed, tries > 0 {
            Task {
                try? await Task.sleep(for: .milliseconds(50))
                show(store, chat: chat, task: task, entry: entry, tries: tries - 1)
            }
            return
        }
        // An alert or a menu can't hold it: it goes, as it would by a tap beside it.
        if let from = top.presentingViewController, top is UIAlertController {
            from.dismiss(animated: false) { show(store, chat: chat, task: task, entry: entry) }
            return
        }
        weak var shown: UIViewController?
        var over = TaskOver(store, chat: chat, task: task)
        over.entry = entry
        let page = UIHostingController(rootView: TaskOverPage(over: over, store: store) { e in
            if shown?.viewIfLoaded?.window != nil { return false }
            let alert = UIAlertController(title: tr("Couldn't do that", "Не получилось"), message: e, preferredStyle: .alert)
            alert.addAction(UIAlertAction(title: "OK", style: .cancel))
            MacFiles.topController()?.present(alert, animated: true)
            return true
        }.followingApp())
        shown = page
        page.overrideUserInterfaceStyle = .dark
        page.view.backgroundColor = UIColor(Theme.surface)
        page.modalPresentationStyle = .overFullScreen // .fullScreen takes what's below away, and a chat closes then
        page.modalPresentationCapturesStatusBarAppearance = true
        top.present(page, animated: true)
    }
}

extension View {
    /// Opens a task or a project's tasks over this screen; an error that comes once it's closed shows here.
    func taskOver(_ over: Binding<TaskOver?>) -> some View { modifier(TaskOverOpener(over: over)) }
}

private struct TaskOverOpener: ViewModifier {
    @Binding var over: TaskOver?
    @Environment(\.isList) private var isList
    @State private var problem: String?
    /// It came over the whole screen, on an iPhone Duo still folded: it stays so when that is opened.
    @State private var covers = false

    func body(content: Content) -> some View {
        content.background { // apart: the screen may have a cover and alerts of its own
            Color.clear
                // Beside the list, where there's one, it's a page there.
                .onChange(of: over?.id) {
                    guard let o = over, SidePages.shared.on, !covers else { return covers = over != nil }
                    over = nil
                    SidePages.shared.open(o, fresh: isList)
                }
                .fullScreenCover(item: Binding(get: { SidePages.shared.on && !covers ? nil : over }, set: { over = $0 })) { o in
                    if let store = o.chat.store { // not from the environment: a sheet on the Mac doesn't have it
                        TaskOverPage(over: o, store: store) { e in
                            if over != nil { return false }
                            problem = e
                            return true
                        }
                        .exampleBar(store.isExample) // it covers the list's
                        // Opened from a page that was beside the list: this one is left by itself.
                        .environment(\.leavePage, nil).environment(\.pageSteps, nil).environment(\.coveredByPage, false).environment(\.isBesideList, false)
                    }
                }
                // A chat opens (a notification): it would come under the page.
                .onChange(of: Push.shared.chatsOpened) { over = nil }
                .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { problem != nil }, set: { if !$0 { problem = nil } })) {
                    Button("OK") {}
                } message: {
                    Text(problem ?? "")
                }
        }
    }
}

struct TaskOverPage: View {
    let over: TaskOver
    let store: AppStore
    let late: (String) -> Bool
    @Environment(\.leavePage) private var beside
    @Leaving private var dismiss

    /// The chat over all the projects has no tasks of its own: its capsule opens everybody's.
    @ViewBuilder private var screen: some View {
        if let p = over.files {
            FilesPage(project: p, store: store)
        } else if over.search {
            ChatSearch(chat: over.chat)
        } else if let e = over.entry {
            NavigationStack { EntryPage(id: e, chat: over.chat, late: late) }
                .tint(Theme.accent).presentationBackground(Theme.surface).presentationCornerRadius(28)
        } else if over.questions {
            NavigationStack {
                InboxView(chat: over.chat.meta.isPlanning ? nil : over.chat.id)
                    .toolbar { ToolbarItem(placement: .topBarLeading) { CloseBack() } }
            }
            .tint(Theme.accent).presentationBackground(Theme.ground).presentationCornerRadius(28)
        } else if over.chat.meta.isPlanning, over.task == nil {
            NavigationStack {
                AllTasksView()
                    .toolbar {
                        ToolbarItem(placement: .topBarLeading) {
                            if beside != nil { CloseBack(list: true) } else {
                                Button { dismiss() } label: { Image(systemName: "xmark").foregroundStyle(Theme.text) }
                                    .accessibilityLabel(tr("Close", "Закрыть"))
                                    .accessibilityIdentifier("tasks.close")
                            }
                        }
                    }
            }
            .onChange(of: SidePages.shared.column == over.chat.id, initial: true) { _, now in
                if now, beside != nil { SidePages.shared.listGoes(over.chat.id, task: nil) }
            }
        } else {
            TaskList(chat: over.chat, task: over.task, session: over.session, late: late)
        }
    }

    var body: some View {
        screen
            .environment(store)
            .onAppear {
                guard let t = over.task ?? over.entry else { return }
                Push.shared.visibleTasks.append(t)
                Push.shared.pageTop = MacFiles.topController()
            }
            .onDisappear {
                if let i = Push.shared.visibleTasks.lastIndex(where: { $0 == over.task ?? over.entry }) { Push.shared.visibleTasks.remove(at: i) }
                // Closed from the task's page, the session under it had already gone off the screen.
                if over.session, let t = over.task, let room = over.chat.todo(t)?.room { store.close(room) }
                // Not if the chat itself has opened meanwhile (Change, a notification): it's its screen's now.
                if over.borrowed, over.chat.borrowed { store.close(over.chat.id) }
            }
    }
}
