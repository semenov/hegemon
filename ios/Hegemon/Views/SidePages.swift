import SwiftUI
import UIKit

/// The pages beside the list, on the Mac and the wide iPad: a task, a project's tasks, a question open there, over the chat, and the list
/// stays in reach (the user, Dec 28: "these small windows open, and they look wretched, and to close one you press Back"). The phone, and
/// the iPad while narrow, have them over the whole screen (`TaskOver`).
/// Whoever is over what: the last one is seen, and leaving it shows the one before, at the end the chat, which was there all along.
@MainActor @Observable
final class SidePages {
    static let shared = SidePages()

    struct Page: Identifiable {
        let over: TaskOver
        /// Opened from the list, or by a notification: nothing led to it, so it closes with a cross; one opened from
        /// what's beside the list has the arrow back to that.
        let first: Bool
        let steps = LeavePage.Steps()
        var id: UUID { over.id }
    }

    private(set) var pages: [Page] = []
    /// What Escape does on a page while the user types in the Mac's search over the list.
    var leaveSearch: (() -> Void)?
    /// What went wrong once its page was closed.
    var problem: String?
    /// The list and the chat are side by side now. Counted: with another computer the new ones come before the old ones go.
    private var sides = 0
    var on: Bool { sides > 0 }

    func appeared() { sides += 1 }
    func gone() {
        sides -= 1
        closeAll()
        if sides == 0 { (columnRoom, column) = (nil, nil) }
    }

    /// An iPhone Duo folded: what's open stays, over the whole screen (PhoneStack).
    func folded() {
        sides -= 1
        if sides == 0 { (columnRoom, column) = (nil, nil) }
    }

    /// The chats on the screens (ChatScreen). Several screens have the same one for a moment as an iPad's window changes between narrow and
    /// wide: one comes before the last one goes, another only comes and goes.
    private var screens: [(id: UUID, chat: ChatModel)] = []
    func chat(_ id: String?) -> ChatModel? { screens.last { $0.chat.id == id }?.chat }
    func shows(_ chat: ChatModel, on screen: UUID) {
        screens.removeAll { $0.id == screen }
        screens.append((screen, chat))
    }
    /// Says whether that was the chat's last screen: only then it's closed.
    func gone(_ screen: UUID, with chat: ChatModel) -> Bool {
        screens.removeAll { $0.id == screen }
        return !screens.contains { $0.chat === chat }
    }

    /// The chat whose tasks have room beside it as a column (TasksColumn), put away or not.
    var columnRoom: String?
    /// The chat whose tasks are in the column now.
    var column: String?
    /// The user has put it away: remembered on this device, for all the projects. The button of the tasks over the field brings it back.
    var columnAway = UserDefaults.standard.bool(forKey: "tasksColumnAway") { didSet { UserDefaults.standard.set(columnAway, forKey: "tasksColumnAway") } }

    /// The column has come while these very tasks were open as a page: a task open in that stays, in its place.
    func listGoes(_ chat: String, task: TaskOver?) {
        guard let i = pages.firstIndex(where: { $0.over.chat.id == chat && $0.over.isList }) else { return }
        if let task { pages[i] = Page(over: task, first: true) } else { pages.remove(at: i) }
    }

    /// `fresh`: in place of what's open, else over it. A panel that's open goes first: the page would be under it.
    func open(_ over: TaskOver, fresh: Bool) {
        hideKeyboard()
        if let root = MacFiles.root, root.presentedViewController != nil {
            root.dismiss(animated: true) { self.add(over, fresh: fresh) }
        } else {
            add(over, fresh: fresh)
        }
    }

    private func add(_ over: TaskOver, fresh: Bool) {
        if let top = pages.last, top.over.same(as: over) { return }
        if over.isList, over.chat.id == column { return closeAll() } // it's there already, beside the chat
        withAnimation(.easeOut(duration: 0.15)) {
            if fresh { pages = [Page(over: over, first: true)] } else { pages.append(Page(over: over, first: false)) }
        }
    }

    func close(_ id: UUID) {
        guard let i = pages.firstIndex(where: { $0.id == id }) else { return }
        hideKeyboard()
        withAnimation(.easeOut(duration: 0.15)) { pages.removeSubrange(i...) }
    }

    func closeAll() { if !pages.isEmpty { pages = [] } }
}

/// Over the chat, in the split view's right part, but laid over the split view, not in that part: in there a page's stack became one with the
/// chat's, so it had no bar (the chat hides its own on the Mac), and Escape closed a page from under the one pushed in it.
struct SidePagesView: View {
    private var side: SidePages { .shared }

    var body: some View {
        ZStack {
            ForEach(side.pages) { p in
                let top = p.id == side.pages.last?.id
                if let store = p.over.chat.store {
                    TaskOverPage(over: p.over, store: store) { e in
                        if side.pages.contains(where: { $0.id == p.id }) { return false }
                        side.problem = e
                        return true
                    }
                    .environment(\.leavePage, LeavePage(first: p.first, go: { side.close(p.id) }, steps: p.steps))
                    .environment(\.coveredByPage, !top)
                    .environment(\.pageSteps, p.steps)
                    .disabled(!top)
                    .accessibilityHidden(!top)
                    .besideList()
                    .transition(.opacity)
                }
            }
        }
        // Once for all of them, not on each page's arrow in the bar.
        .background {
            if let p = side.pages.last {
                Button("") {
                    if let leave = side.leaveSearch { return leave() } // the list's search goes first
                    LeavePage(first: p.first, go: { side.close(p.id) }, steps: p.steps).back()
                }
                .keyboardShortcut(.cancelAction).opacity(0).accessibilityHidden(true)
            }
        }
        .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { side.problem != nil }, set: { if !$0 { side.problem = nil } })) {
            Button("OK") {}
        } message: {
            Text(side.problem ?? "")
        }
    }
}

@MainActor struct LeavePage {
    let first: Bool
    let go: () -> Void
    var steps: Steps?

    /// What's pushed in the page, by its way back. Escape comes to the page, whatever is pushed in it.
    final class Steps { var back: [(id: UUID, go: () -> Void)] = [] }

    /// By the button or Escape: a step back, and from the page itself out of it.
    func back() { if let last = steps?.back.last { last.go() } else { go() } }
}

extension EnvironmentValues {
    /// How a page beside the list is left: it isn't presented, so `dismiss` does nothing there. Only for the page itself,
    /// not for what's pushed in it (`pushed()`).
    @Entry var leavePage: LeavePage?
    @Entry var pageSteps: LeavePage.Steps?
    /// A page lies over this: its field doesn't follow the keyboard.
    @Entry var coveredByPage = false
    /// In the list itself: what's opened from there takes the place of the open page.
    @Entry var isList = false
}

extension View {
    /// A screen pushed in a page. Back there is the stack's own, and Escape, which the stack doesn't take, is it too. What the page has in its
    /// environment doesn't come to what's pushed, so the one that pushes gives its own (`Beside`).
    func pushed(_ from: Beside) -> some View { modifier(Pushed(list: from.list, covered: from.covered, steps: from.steps)) }
}

struct Beside: DynamicProperty {
    @Environment(\.isBesideList) var list
    @Environment(\.coveredByPage) var covered
    @Environment(\.pageSteps) var steps
}

private struct Pushed: ViewModifier {
    let list: Bool, covered: Bool, steps: LeavePage.Steps? // values: a `Beside` in here would read the pushed screen's own
    @Environment(\.dismiss) private var dismiss
    @State private var id = UUID()

    func body(content: Content) -> some View {
        content
            .background {
                if list, !covered, steps == nil { Button("") { dismiss() }.keyboardShortcut(.cancelAction).opacity(0).accessibilityHidden(true) }
            }
            .onAppear { if let steps, !steps.back.contains(where: { $0.id == id }) { steps.back.append((id, { dismiss() })) } }
            .onDisappear { steps?.back.removeAll { $0.id == id } }
            .environment(\.leavePage, nil)
            .environment(\.isBesideList, list)
            .environment(\.coveredByPage, covered)
            .environment(\.pageSteps, steps)
    }
}

extension View {
    /// Beside the list a page is of the chat's color, over everything a little lighter, as a panel.
    func pageGround() -> some View { modifier(PageGround()) }
}

private struct PageGround: ViewModifier {
    @Environment(\.isBesideList) private var beside
    func body(content: Content) -> some View { content.background(beside ? Theme.ground : Theme.surface) }
}

/// `dismiss` for the screens that open both over everything and beside the list.
@propertyWrapper struct Leaving: DynamicProperty {
    @Environment(\.dismiss) private var dismiss
    @Environment(\.leavePage) private var page
    var wrappedValue: () -> Void { page?.go ?? { dismiss() } }
}
