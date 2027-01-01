import SwiftUI

/// How many of the project's tasks that change files go at once, and the project's own rules for them
/// (backend/parallel.go). The number is changed here or in the chat; the rules in the chat, where Claude
/// looks at the project first. In the list it's a quiet row with the number; the choice, what it means and the rules are
/// a tap away (Dec 29: most never touch it, and it stood over the first task they saw).
struct AtOnce: View {
    let chat: ChatModel
    let open: (String) -> Void
    @State private var choosing = false
    /// Why it can't be more than one, once the Mac has looked.
    @State private var why: String?
    /// How many its server lets go at once.
    @State private var most: Int?

    private var auto: AutoMode? { chat.meta.auto }
    /// The project's tasks go one at a time, and there's nothing to choose.
    private var serial: String? { auto?.serial.map(ServerText.show) ?? why }

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Button { Haptics.tap(); choosing = true } label: {
                HStack(spacing: 8) {
                    Text(tr("At once", "Сколько сразу")).font(.ui(15)).foregroundStyle(Theme.muted)
                    Spacer(minLength: 8)
                    Text("\(serial == nil ? auto?.together ?? 1 : 1)").font(.ui(15, .medium).monospacedDigit()).foregroundStyle(Theme.text)
                    Image(systemName: "chevron.right").font(.ui(11, .medium)).foregroundStyle(Theme.faint).accessibilityHidden(true)
                }
                .padding(.vertical, 8)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("tasks.atonce")
            // Not a setting but how it stands: else it looks as if the number did nothing (the user, Dec 24).
            if serial == nil, let few = auto?.fewWords(chat.todos) {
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
            if serial != nil { AroundCard(project: chat.meta.project) { chat.send($0, images: []) }.padding(.top, 2) }
        }
        .padding(.trailing, 2)
        .asksRepos(chat.meta.project)
        .task(id: auto?.atOnce) { if auto?.atOnce != nil { (why, most) = await chat.atOnceHere() } }
        .panel(isPresented: $choosing, width: 640) { AtOncePanel(chat: chat, serial: serial, most: $most) }
    }
}

/// Without git in the project's own folder there's nothing to choose: why, in a line.
private struct AtOncePanel: View {
    let chat: ChatModel
    let serial: String?
    /// A binding, since the body above doesn't read it: a plain value stayed as it was before the server's answer.
    @Binding var most: Int?
    @Environment(\.dismiss) private var dismiss
    /// Its own: the list under it can't show an alert over a panel.
    @State private var error: String?
    /// Picked and not yet sent.
    @State private var picked: Int?
    @State private var sending: Task<Void, Never>?

    private var auto: AutoMode? { chat.meta.auto }
    private var now: Int { picked ?? auto?.together ?? 1 }
    /// A server from before there was a number can do two, one that hasn't said how many three. Never fewer than are set.
    private var choices: Int { auto?.atOnce == nil ? 2 : max(most ?? 3, auto?.together ?? 1) }

    private var note: String {
        if let serial { return serial }
        if now == 1 {
            return tr("Tasks that change files go one after another, each in a copy of the project.",
                      "Задачи, которые меняют файлы, идут по одной, каждая в своей копии проекта.")
        }
        return tr("Each in a copy of the project, merged one at a time. Those that change no files go beside them.",
                  "Каждая в своей копии проекта, сливаются по очереди. Те, что не меняют файлы, идут рядом.")
    }

    private var rules: String { chat.meta.taskRules ?? "" }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                HStack {
                    Text(tr("Tasks at once", "Сколько задач сразу")).font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                    Spacer()
                    #if !targetEnvironment(macCatalyst)
                    Button { dismiss() } label: {
                        Image(systemName: "xmark").font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                            .frame(width: 38, height: 38).background(Theme.raised, in: Circle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(tr("Close", "Закрыть"))
                    .accessibilityIdentifier("atonce.close")
                    #endif
                }
                if serial == nil { picker }
                Text(note).font(.ui(15)).foregroundStyle(Theme.text)
                    .fixedSize(horizontal: false, vertical: true)
                    .accessibilityIdentifier("tasks.atonce.note")
                if !rules.isEmpty {
                    VStack(alignment: .leading, spacing: 6) {
                        Text(tr("The project's rules for tasks", "Правила проекта для задач")).font(.ui(17, .semibold)).foregroundStyle(Theme.text)
                            .accessibilityAddTraits(.isHeader)
                            .accessibilityIdentifier("tasks.rules")
                        Text(tr("Every task of this project gets them. To change them, say so in the chat.", "Их получает каждая задача этого проекта. Чтобы поменять, скажите в чате."))
                            .font(.ui(14)).foregroundStyle(Theme.muted)
                            .fixedSize(horizontal: false, vertical: true)
                    }
                    .padding(.top, 8)
                    MarkdownView(text: rules)
                } else if auto?.atOnce != nil, serial == nil {
                    Text(tr("What they share here and what must go alone, say in the chat.", "Что у них здесь общее и что делать только по одной, скажите в чате."))
                        .font(.ui(14)).foregroundStyle(Theme.muted)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 22).padding(.vertical, 20)
        }
        .background(Theme.surface)
        .panelLook([.medium, .large], grabber: .automatic)
        .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) {
            Button("OK") {}
        } message: {
            Text(error ?? "")
        }
    }

    /// As wide as the text under it. Twelve numbers in two rows looked like a switch broken in half (the user, Jan 1).
    private var picker: some View {
        HStack(spacing: 8) {
            step(-1, "minus", tr("One fewer", "На одну меньше"), id: "tasks.atonce.less")
            Text("\(now)").font(.ui(30, .semibold).monospacedDigit()).foregroundStyle(Theme.text)
                .contentTransition(.numericText(value: Double(now)))
                .frame(maxWidth: .infinity)
                .accessibilityIdentifier("tasks.atonce.number")
            step(1, "plus", tr("One more", "На одну больше"), id: "tasks.atonce.more")
        }
        .padding(8)
        .background(Theme.raised, in: RoundedRectangle(cornerRadius: 20))
    }

    /// Held, it goes on by itself.
    private func step(_ by: Int, _ sign: String, _ label: String, id: String) -> some View {
        let can = (1...choices).contains(now + by)
        return Button { pick(now + by) } label: {
            Image(systemName: sign).font(.ui(17, .semibold)).foregroundStyle(can ? Theme.accent : Theme.faint)
                .frame(width: 64, height: 48)
                .background(Color.white.opacity(can ? 0.08 : 0.03), in: RoundedRectangle(cornerRadius: 14))
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .buttonRepeatBehavior(.enabled)
        .disabled(!can)
        .accessibilityLabel(label)
        .accessibilityIdentifier(id)
    }

    /// Sent once the finger has stopped: on the way from 2 to 8 the numbers between start nothing. Goes on if the panel is closed.
    private func pick(_ n: Int) {
        guard (1...choices).contains(n) else { return }
        Haptics.tap()
        withAnimation(.snappy(duration: 0.2)) { picked = n }
        sending?.cancel()
        sending = Task {
            try? await Task.sleep(for: .seconds(0.6))
            if Task.isCancelled { return }
            let e = n == auto?.together ? nil : await chat.setAtOnce(n)
            if Task.isCancelled { return }
            (error, picked) = (e, nil)
        }
    }
}
