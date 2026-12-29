import SwiftUI

/// How a task that hasn't begun is to be done: what it goes on from, whether it changes files, whether others may go beside it. Rare, and the
/// chat sets them itself, so they're a panel behind an item of the page's ••• menu. In the menu itself, with their explanations, they
/// made it higher than the screen (the user, Dec 29; docs/projects-list.md, The page's menu).
struct TaskWays: View {
    let chat: ChatModel
    let id: String
    /// Not the first one: there's one to go on from.
    let canFollow: Bool
    @Environment(\.dismiss) private var dismiss
    /// Its own: the page under it can't show an alert over a panel.
    @State private var error: String?
    @State private var height: CGFloat = 340

    private static func follows(_ t: Todo, _ canFollow: Bool) -> Bool { canFollow || t.follows == true }
    private static func reads(_ t: Todo) -> Bool { !t.toMerge && t.readonly != nil }
    /// Where several go at once, one that changes files may be told to go by itself.
    static func goesAlone(_ t: Todo, _ chat: ChatModel) -> Bool {
        t.status == .new && !t.toMerge && t.alone != nil && t.readonly != true && (chat.meta.auto?.together ?? 1) > 1
    }
    /// Whether there's anything to choose.
    static func any(_ t: Todo, _ chat: ChatModel, _ canFollow: Bool) -> Bool {
        t.status == .new && (follows(t, canFollow) || reads(t) || goesAlone(t, chat))
    }

    private var todo: Todo? { chat.todo(id) }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                HStack {
                    Text(tr("How to do it", "Как выполнять")).font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                        .accessibilityAddTraits(.isHeader)
                    Spacer()
                    #if !targetEnvironment(macCatalyst)
                    Button { dismiss() } label: {
                        Image(systemName: "xmark").font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                            .frame(width: 38, height: 38).background(Theme.raised, in: Circle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(tr("Close", "Закрыть"))
                    .accessibilityIdentifier("ways.close")
                    #endif
                }
                if let t = todo { switches(t) }
            }
            .animation(.snappy, value: todo)
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 22).padding(.top, 20).padding(.bottom, 24)
            .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
        }
        .scrollBounceBehavior(.basedOnSize)
        .panelLook([.height(height)], grabber: .hidden)
        .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) {
            Button("OK") {}
        } message: {
            Text(error ?? "")
        }
        // Begun meanwhile, or deleted: nothing to choose any more.
        .onChange(of: todo.map { Self.any($0, chat, canFollow) } ?? false) { _, any in if !any { dismiss() } }
    }

    @ViewBuilder private func switches(_ t: Todo) -> some View {
        if Self.follows(t, canFollow) {
            AutoSwitch(title: tr("Continues the previous one", "Продолжает предыдущую"), on: t.follows == true,
                       note: (t.follows == true ? t.continues : nil).map { tr("After \($0.key), in the same chat", "После \($0.key), в том же чате") }
                           ?? tr("Begins after it, in the same chat", "Начнётся после неё, в том же чате")) { v in run { await chat.setTodoFollows(id, v) } }
                .accessibilityIdentifier("ways.follows")
        }
        if Self.reads(t) {
            AutoSwitch(title: Todo.readOnlyName, on: t.readonly == true,
                       note: t.readonly == true ? tr("\(t.agent) can't write in the project", "Писать в проект \(t.agent) не может")
                           : tr("Then it needn't wait for its turn", "Тогда ей не нужно ждать очереди")) { v in run { await chat.setTodoReadOnly(id, v) } }
                .accessibilityIdentifier("ways.readonly")
        }
        if Self.goesAlone(t, chat) {
            AutoSwitch(title: Todo.aloneName, on: t.alone == true,
                       note: tr("Others that change files wait meanwhile", "Другие, что меняют файлы, ждут её конца")) { v in run { await chat.setTodoAlone(id, v) } }
                .accessibilityIdentifier("ways.alone")
        }
    }

    private func run(_ call: @escaping () async -> String?) { Haptics.tap(); Task { if let e = await call() { error = e } } }
}
