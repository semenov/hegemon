import SwiftUI

// Questions and permissions.

struct AskCard: View {
    @Environment(AppStore.self) private var store
    let item: Item
    let chat: ChatModel
    /// With the way to its comments, in the feed.
    var discusses = false
    /// The computer has the answer: its page closes.
    var done: () -> Void = {}
    @State private var picked: [String: Set<String>] = [:]
    @State private var other: [String: String] = [:]

    var body: some View {
        let pending = item.asksNow, way = pending ? chat.answering[item.id] : nil, waits = way == .sending || way == .taken
        VStack(alignment: .leading, spacing: 14) {
            if item.tool == "AskUserQuestion" {
                ForEach(Array((item.input?["questions"]?.array ?? []).enumerated()), id: \.offset) { _, q in
                    question(q, pending: pending)
                }
                if pending && multi {
                    Button { submit() } label: {
                        Text(tr("Send answers", "Отправить ответы")).frame(maxWidth: .infinity)
                    }
                    .buttonStyle(AmberButton())
                    .disabled(!complete)
                }
            } else {
                permission(pending: pending)
            }
            if waits {
                HStack(spacing: 8) {
                    ProgressView().controlSize(.mini).tint(Theme.muted)
                    Text(tr("Sending the answer…", "Отправляю ответ…")).font(.ui(14)).foregroundStyle(Theme.muted)
                }
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("ask.sending")
            } else if case .failed(let why) = way {
                Label(tr("The answer wasn't sent: ", "Ответ не отправлен: ") + why, systemImage: "exclamationmark.triangle.fill")
                    .font(.ui(14)).foregroundStyle(Theme.red).fixedSize(horizontal: false, vertical: true)
                    .accessibilityIdentifier("ask.failed")
            }
            if pending, discusses, chat.store?.inbox != nil {
                let e = chat.entry(of: item.id)
                DiscussLink(comments: e?.comments ?? 0, busy: e?.busy == true) { chat.tappedEntry = e?.id ?? "a/\(chat.id)/\(item.id)" }
            }
            if !pending { outcome.font(.ui(15, .medium)) }
        }
        .disabled(waits)
        .padding(14)
        .background(Theme.surface, in: .rect(cornerRadius: 18, style: .continuous))
        .overlay(RoundedRectangle(cornerRadius: 18, style: .continuous)
            .strokeBorder(pending ? Theme.attention.opacity(0.6) : Theme.line, lineWidth: pending ? 1.5 : 1))
        .animation(.snappy, value: item.state)
        .animation(.snappy, value: way)
    }

    private var questions: [JSONValue] { item.input?["questions"]?.array ?? [] }
    private var multi: Bool { questions.count > 1 || questions.contains { $0["multiSelect"]?.bool == true } }
    private var complete: Bool {
        questions.allSatisfy { q in
            let k = q["question"]?.string ?? ""
            return !(picked[k] ?? []).isEmpty || !own(k).isEmpty
        }
    }
    /// Written in "Something else…"; blanks are nothing.
    private func own(_ key: String) -> String { (other[key] ?? "").trimmingCharacters(in: .whitespacesAndNewlines) }

    @ViewBuilder
    private func question(_ q: JSONValue, pending: Bool) -> some View {
        let key = q["question"]?.string ?? ""
        let isMulti = q["multiSelect"]?.bool == true
        VStack(alignment: .leading, spacing: 10) {
            Text(key).font(.ui(17, .semibold)).foregroundStyle(Theme.text)
            if pending {
                ForEach(Array(q["options"]?.array.enumerated() ?? [].enumerated()), id: \.offset) { _, o in
                    let label = o["label"]?.string ?? ""
                    let on = picked[key]?.contains(label) == true
                    Button {
                        Haptics.tap()
                        if isMulti {
                            var s = picked[key] ?? []
                            if on { s.remove(label) } else { s.insert(label) }
                            picked[key] = s
                        } else {
                            picked[key] = [label]
                            other[key] = nil
                            if !multi { submit() }
                        }
                    } label: {
                        HStack(alignment: .top, spacing: 10) {
                            if isMulti {
                                Image(systemName: on ? "checkmark.square.fill" : "square")
                                    .foregroundStyle(on ? Theme.accent : Theme.faint)
                            }
                            VStack(alignment: .leading, spacing: 2) {
                                Text(label).font(.ui(16, .medium)).foregroundStyle(Theme.text)
                                if let d = o["description"]?.string, !d.isEmpty {
                                    Text(d).font(.ui(13.5)).foregroundStyle(Theme.muted)
                                }
                            }
                            Spacer(minLength: 0)
                        }
                        .padding(12)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(on ? Theme.accent.opacity(0.14) : Theme.raised, in: .rect(cornerRadius: 12, style: .continuous))
                        .overlay(RoundedRectangle(cornerRadius: 12, style: .continuous).strokeBorder(on ? Theme.accent.opacity(0.6) : .clear))
                    }
                    .buttonStyle(.plain)
                }
                HStack {
                    TextField(tr("Something else…", "Другое…"), text: Binding(get: { other[key] ?? "" }, set: { other[key] = $0; if !$0.isEmpty { picked[key] = nil } }))
                        .font(.ui(15))
                        .padding(10)
                        .background(Theme.raised, in: .rect(cornerRadius: 12, style: .continuous))
                        .onSubmit { if !multi, !own(key).isEmpty { submit() } }
                    if !multi, !own(key).isEmpty {
                        Button { submit() } label: { Image(systemName: "arrow.up").font(.ui(14, .bold)) }
                            .buttonStyle(AmberCircle())
                            .accessibilityLabel(tr("Send the answer", "Отправить ответ"))
                    }
                }
            }
        }
    }

    private func submit() {
        guard complete else { return }
        var answers: [String: String] = [:]
        for q in questions {
            let k = q["question"]?.string ?? ""
            if !own(k).isEmpty { answers[k] = own(k) }
            else { answers[k] = (picked[k] ?? []).sorted().joined(separator: ", ") }
        }
        hideKeyboard()
        Task { if await chat.answer(item, allow: true, answers: answers) { done() } }
    }

    @ViewBuilder
    private func permission(pending: Bool) -> some View {
        let info = ToolInfo(Item(id: item.id, kind: "ask", tool: item.tool, input: item.input))
        // An OpenCode chat's question comes from our gate (gate.go), with its reason in text.
        // Codex's has its own reason.
        let engine = chat.meta.engine
        let who = engine == .openCode ? Models.label((chat.meta.model, chat.meta.modelId), list: store.models) : engine.agent
        VStack(alignment: .leading, spacing: 10) {
            Text(who + tr(" wants to: ", " просит разрешения: ") + (Language.shared.tongue == .german ? info.title : info.title.lowercasedFirst))
                .font(.ui(16, .semibold)).foregroundStyle(Theme.text)
            if let d = info.detail ?? (engine == .claude ? item.text : nil), !d.isEmpty {
                OutputBox(text: d, color: Theme.codeText, limit: 10)
            }
            if engine != .claude, let why = item.text, !why.isEmpty {
                Label(ServerText.show(why), systemImage: "shield.lefthalf.filled")
                    .font(.ui(14)).foregroundStyle(Theme.muted)
            }
            if pending {
                HStack(spacing: 10) {
                    Button { Task { await chat.answer(item, allow: false) } } label: { Text(tr("Don't allow", "Не разрешать")).frame(maxWidth: .infinity) }
                        .buttonStyle(QuietButton())
                    Button { Task { await chat.answer(item, allow: true) } } label: { Text(tr("Allow", "Разрешить")).frame(maxWidth: .infinity) }
                        .buttonStyle(AmberButton())
                }
            }
        }
    }

    @ViewBuilder private var outcome: some View {
        switch item.state {
        case "answered": Label(item.answer ?? tr("Answered", "Есть ответ"), systemImage: "checkmark.circle.fill").foregroundStyle(Theme.green)
        case "allowed": Label(tr("Allowed", "Разрешено"), systemImage: "checkmark.circle.fill").foregroundStyle(Theme.green)
        case "denied": Label(tr("Not allowed", "Не разрешено"), systemImage: "hand.raised.fill").foregroundStyle(Theme.red)
        default: Label(tr("No longer needed", "Уже не нужно"), systemImage: "minus.circle").foregroundStyle(Theme.muted)
        }
    }
}
