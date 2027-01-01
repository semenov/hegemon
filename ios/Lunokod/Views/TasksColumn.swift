import SwiftUI

/// The open project's tasks as a third column, right of its chat, where the window has room for it (the user, Dec 31: "on a big screen a lot
/// of space is left, and I think we can show the tasks as a third column"). It comes and goes by the width, and only for a chat that has
/// tasks. A task tapped there opens over the chat, beside the column. docs/mac-ipad.md, The tasks as a third column.
struct TasksColumn: View {
    let chat: ChatModel
    let store: AppStore

    var body: some View {
        Group {
            if store.overAll(chat) {
                NavigationStack { AllTasksView().modifier(TasksColumnBar()) }
            } else {
                TaskList(chat: chat)
            }
        }
        .environment(store)
        .environment(\.isTasksColumn, true)
        .environment(\.isList, true) // a task from here takes the place of the open page
        .environment(\.coveredByPage, !SidePages.shared.pages.isEmpty) // Escape is the page's then
        .besideList()
        .overlay(alignment: .leading) { Rectangle().fill(Color.white.opacity(0.1)).frame(width: 1).ignoresSafeArea() }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("tasks.column")
    }

    /// How wide the column is where `free` is what the list of chats leaves; nil: no room. Counted from that, not from the device, so a
    /// hidden list, half a screen and a window being dragged need nothing of their own. The chat keeps its 820 while it can, and never gets
    /// narrower than beside the list on an iPad Pro held upright. Once there, the column stays a little below the width it came at, or
    /// it would blink at a window dragged about there.
    static func width(in free: CGFloat, shown: Bool) -> CGFloat? {
        let k = Fonts.scale / 1.12 // the Mac's letters are larger
        let least = 340 * k, chat = 600 * k
        guard free >= least + chat - (shown ? 30 : 0) else { return nil }
        return min(max(free - 820, least), 420 * k).rounded()
    }
}

/// Tells whether the open chat has tasks for the column; nil while it's loading and nothing is known: then all stays as it was.
/// Apart, so that a change of a task draws this anew and not the whole window.
struct HasTasks: View {
    @Environment(AppStore.self) private var store
    let chat: ChatModel?
    let tell: (Bool?) -> Void

    private var has: Bool? {
        guard let chat, chat.loaded || store.row(chat.id) != nil else { return nil }
        if chat.meta.isTopic { return false }
        let over = store.overAll(chat)
        if store.allTasks.contains(where: { over || $0.chat == chat.id }) { return true }
        if over { return store.listLoaded ? false : nil }
        return chat.loaded ? !(chat.todos.isEmpty && chat.doneTodos.isEmpty) : nil
    }

    var body: some View {
        Color.clear.onChange(of: Now(chat: chat?.id, has: has), initial: true) { _, now in tell(now.has) }
    }

    private struct Now: Equatable { let chat: String?, has: Bool? }
}

private extension AppStore {
    /// The chat over all the projects? The list knows it first: a chat opened before the list came has no project yet, and looks like that one.
    /// The column begun with everybody's tasks kept them then, beside a project.
    func overAll(_ chat: ChatModel) -> Bool { row(chat.id)?.isPlanning ?? chat.meta.isPlanning }
}

/// The column's bar: only the button that puts it away.
struct TasksColumnBar: ViewModifier {
    func body(content: Content) -> some View {
        content.toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Button { Haptics.tap(); SidePages.shared.columnAway = true } label: {
                    Image(systemName: "sidebar.right").font(.ui(16, .medium)).foregroundStyle(Theme.text)
                }
                .accessibilityLabel(tr("Hide the tasks", "Скрыть задачи"))
                .accessibilityIdentifier("tasks.column.hide")
            }
        }
    }
}

extension EnvironmentValues {
    @Entry var isTasksColumn = false
}

extension View {
    /// A card in the column whose task is open beside it.
    func openBeside(_ tasks: [String], of chat: String) -> some View { modifier(OpenBeside(tasks: tasks, chat: chat)) }
}

private struct OpenBeside: ViewModifier {
    let tasks: [String]
    let chat: String
    @Environment(\.isTasksColumn) private var column

    func body(content: Content) -> some View {
        let over = column ? SidePages.shared.pages.last?.over : nil
        let open = over?.chat.id == chat && over?.task.map(tasks.contains) == true
        content.overlay { if open { RoundedRectangle(cornerRadius: 18, style: .continuous).strokeBorder(Theme.violet, lineWidth: 1.5).allowsHitTesting(false) } }
    }
}
