import SwiftUI

/// How many of the project's tasks that change files go at once, and the project's own rules for them
/// (backend/parallel.go). The number is changed here or in the chat; the rules in the chat, where Claude
/// looks at the project first. Without git in the project's own folder there's nothing to choose: why, in a line.
struct AtOnce: View {
    let chat: ChatModel
    let run: (@escaping () async -> String?) -> Void
    /// Opens a task's page in the list this is in.
    let open: (String) -> Void
    /// Why it can't be more than one, once the Mac has looked.
    @State private var why: String?
    @State private var rulesShown = false

    private var auto: AutoMode? { chat.meta.auto }
    private var now: Int { auto?.together ?? 1 }
    /// A server from before there was a number can do two.
    private var most: Int { auto?.atOnce == nil ? 2 : 3 }

    /// The project's tasks go one at a time, and there's nothing to choose.
    private var serial: String? { auto?.serial.map(ServerText.show) ?? why }

    private var note: String {
        if let serial { return serial }
        if now == 1 {
            return tr("Tasks that change files go one after another, each in a copy of the project.",
                      "Задачи, которые меняют файлы, идут по одной, каждая в своей копии проекта.")
        }
        return tr("Each in a copy of the project, merged one at a time. Those that change no files go beside them.",
                  "Каждая в своей копии проекта, сливаются по очереди. Те, что не меняют файлы, идут рядом.")
    }

    private var few: String? { auto?.fewWords(chat.todos) }
    private var rules: String { chat.meta.taskRules ?? "" }

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            if serial == nil {
                HStack(spacing: 12) {
                    Text(tr("At once", "Сколько сразу")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                    Spacer(minLength: 8)
                    picker
                }
            }
            if serial == nil, let few { // first: else it looks as if the number did nothing (the user, Dec 24)
                LinkedText(few, size: 13.5).foregroundStyle(Theme.text)
                    .fixedSize(horizontal: false, vertical: true)
                    .accessibilityIdentifier("tasks.atonce.few")
                    .environment(\.openURL, OpenURLAction { url in
                        guard TaskKey.of(url) != nil, let id = auto?.few?.task else { return .systemAction }
                        Haptics.tap()
                        open(id)
                        return .handled
                    })
            }
            Text(note).font(.ui(13)).foregroundStyle(Theme.muted)
                .fixedSize(horizontal: false, vertical: true)
                .accessibilityIdentifier("tasks.atonce.note")
            if serial != nil { AroundCard(project: chat.meta.project) { chat.send($0, images: []) }.padding(.top, 6) }
            if !rules.isEmpty {
                Button { rulesShown = true } label: {
                    HStack(spacing: 5) {
                        Text(tr("The project's rules for tasks", "Правила проекта для задач")).font(.ui(14, .medium))
                        Image(systemName: "chevron.right").font(.ui(11, .semibold))
                    }
                    .foregroundStyle(Theme.link)
                    .padding(.vertical, 4)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("tasks.rules")
            } else if auto?.atOnce != nil, serial == nil {
                Text(tr("What they share here and what must go alone, say in the chat.", "Что у них здесь общее и что делать только по одной, скажите в чате."))
                    .font(.ui(13)).foregroundStyle(Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
            }
        }
        .padding(.vertical, 4)
        .padding(.trailing, 2)
        .asksRepos(chat.meta.project)
        .task(id: auto?.atOnce) { if auto?.atOnce != nil { why = await chat.whyOneAtATime() } }
        .sheet(isPresented: $rulesShown) { TaskRules(text: rules) }
    }

    private var picker: some View {
        HStack(spacing: 2) {
            ForEach(1...most, id: \.self) { n in
                let on = n == now
                Button { if !on { run { await chat.setAtOnce(n) } } } label: {
                    Text("\(n)").font(.ui(15, .semibold).monospacedDigit())
                        .foregroundStyle(on ? Theme.accent : Theme.text)
                        .frame(width: 44, height: 34)
                        .background(on ? Theme.accent.opacity(0.16) : .clear, in: Capsule())
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityAddTraits(on ? .isSelected : [])
                .accessibilityIdentifier("tasks.atonce.\(n)")
            }
        }
        .padding(3)
        .background(Theme.raised, in: Capsule())
    }
}

/// The project's rules as every task gets them.
private struct TaskRules: View {
    let text: String
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                HStack {
                    Text(tr("Rules for tasks", "Правила для задач")).font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                    Spacer()
                    #if !targetEnvironment(macCatalyst)
                    Button { dismiss() } label: {
                        Image(systemName: "xmark").font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                            .frame(width: 38, height: 38).background(Theme.raised, in: Circle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(tr("Close", "Закрыть"))
                    .accessibilityIdentifier("rules.close")
                    #endif
                }
                Text(tr("Every task of this project gets them. To change them, say so in the chat.", "Их получает каждая задача этого проекта. Чтобы поменять, скажите в чате."))
                    .font(.ui(14)).foregroundStyle(Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
                MarkdownView(text: text)
            }
            .padding(.horizontal, 22).padding(.vertical, 20)
        }
        .macCloseButton()
        .background(Theme.surface)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
        .presentationDetents([.medium, .large])
    }
}
