import SwiftUI

// Where the conversation begins anew for Claude: a new session, a compact, and the history folded above them.

/// The conversation above the last compact, folded: one row that unfolds it.
struct EarlierRow: View {
    let count: Int
    var loading = false
    let open: () -> Void

    var body: some View {
        Button(action: open) {
            HStack(spacing: 8) {
                if loading {
                    ProgressView().controlSize(.mini).tint(Theme.muted)
                } else {
                    Image(systemName: "chevron.up").font(.ui(12, .semibold))
                }
                Text(tr("Earlier conversation · \(count) messages", "Разговор раньше · " + many(count, "сообщение", "сообщения", "сообщений")))
                    .font(.ui(14, .medium))
            }
            .foregroundStyle(Theme.muted)
            .padding(.horizontal, 16).padding(.vertical, 8)
            .background(Theme.surface, in: Capsule())
        }
        .buttonStyle(.plain)
        .frame(maxWidth: .infinity)
    }
}

/// Where a new Claude session began (Start fresh, /clear): Claude remembers nothing above it.
struct FreshRow: View {
    let item: Item
    /// The task whose own session went on here, before tasks had conversations of their own.
    private var task: String? {
        item.text.flatMap { $0.hasPrefix("Back to the task: ") ? String($0.dropFirst(18)) : nil }
    }

    var body: some View {
        VStack(spacing: 4) {
            HStack(spacing: 10) {
                Rectangle().fill(Theme.violet.opacity(0.35)).frame(height: 1)
                HStack(spacing: 6) {
                    Image(systemName: task == nil ? "sparkles" : "arrow.uturn.backward").font(.ui(12)).foregroundStyle(Theme.violet)
                    Text(task == nil ? tr("New conversation", "Новый разговор") : tr("Back to a task", "Назад к задаче")).font(.ui(13.5, .semibold)).foregroundStyle(Theme.text)
                }
                .fixedSize()
                Rectangle().fill(Theme.violet.opacity(0.35)).frame(height: 1)
            }
            Text(task ?? tr("It starts fresh, it remembers nothing above", "Начинает заново и не помнит того, что выше")).lineLimit(2).multilineTextAlignment(.center)
                .font(.ui(12)).foregroundStyle(Theme.faint)
            // What the session above cost: the count starts over here (the user asked).
            if let turns = item.turns, turns > 0 {
                // Codex doesn't say what its answers would cost.
                Text(tr("The conversation above: ", "Разговор выше: ") + (item.costUsd.map { $0 > 0 ? SessionCost.money($0) + " · " : "" } ?? "") + SessionCost.answers(turns))
                    .font(.ui(12).monospacedDigit()).foregroundStyle(Theme.faint)
            }
        }
        .accessibilityIdentifier("chat.fresh")
    }
}

/// Where the chat compacted itself between two answers (backend/autocompact.go): a line, with the summary on a tap. The
/// conversation above it stays as it was.
struct AutoCompactRow: View {
    let item: Item
    let agent: String
    @State private var open = false

    private var summary: String? { item.summary.flatMap { $0.isEmpty ? nil : $0 } }
    /// "212.0k → 9.1k tokens", where the agent says it.
    private var sizes: String? {
        item.text.flatMap { t in t.range(of: ": ").map { String(t[$0.upperBound...]).replacingOccurrences(of: "tokens", with: tr("tokens", "токенов")) } }
    }

    var body: some View {
        VStack(spacing: 4) {
            HStack(spacing: 10) {
                Rectangle().fill(Theme.line).frame(height: 1)
                HStack(spacing: 6) {
                    Image(systemName: "rectangle.compress.vertical").font(.ui(12)).foregroundStyle(Theme.violet)
                    Text(tr("Compacted", "Разговор сжат")).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted)
                }
                .fixedSize()
                Rectangle().fill(Theme.line).frame(height: 1)
            }
            Text(sizes ?? tr("\(agent) remembers it in short", "\(agent) помнит его вкратце"))
                .font(.ui(12).monospacedDigit()).foregroundStyle(Theme.faint)
            if let summary {
                Button { withAnimation(.snappy) { open.toggle() } } label: {
                    Text(open ? tr("Hide", "Скрыть") : tr("Show the summary", "Показать пересказ"))
                        .font(.ui(12.5, .medium)).foregroundStyle(Theme.violet)
                        .padding(.vertical, 6).padding(.horizontal, 12)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                if open {
                    MarkdownView(text: summary)
                        .padding(14)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(Theme.surface, in: RoundedRectangle(cornerRadius: 16, style: .continuous))
                }
            }
        }
        .accessibilityIdentifier("chat.compacted")
    }
}

/// Where Claude compacted the conversation: its summary, which is what it remembers of what
/// came before. A few lines of it, all on a tap.
struct CompactCard: View {
    let item: Item
    var agent = "Claude"
    @State private var open = false

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            VStack(alignment: .leading, spacing: 3) {
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    Image(systemName: "rectangle.compress.vertical").font(.ui(13)).foregroundStyle(Theme.violet)
                    Text(tr("What \(agent) remembers", "Что помнит \(agent)")).font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                }
                if let t = item.text, let r = t.range(of: ": ") {
                    Text(tr("Compacted \(t[r.upperBound...])", "Сжат: " + t[r.upperBound...].replacingOccurrences(of: "tokens", with: "токенов"))).font(.ui(12).monospacedDigit()).foregroundStyle(Theme.faint)
                }
            }
            if let summary = item.summary, !summary.isEmpty {
                if open {
                    MarkdownView(text: summary)
                } else {
                    Text(Self.preview(summary))
                        .font(.ui(14)).foregroundStyle(Theme.muted)
                        .lineLimit(3)
                }
                Button {
                    withAnimation(.snappy) { open.toggle() }
                } label: {
                    Text(open ? tr("Hide", "Скрыть") : tr("Show the summary", "Показать пересказ"))
                        .font(.ui(13.5, .medium)).foregroundStyle(Theme.violet)
                }
                .buttonStyle(.plain)
            } else {
                Text(trc("\(agent) compacted the conversation; its summary isn't on the Mac.", "\(agent) сжал разговор; пересказа на Маке нет."))
                    .font(.ui(14)).foregroundStyle(Theme.muted)
            }
        }
        .padding(14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.surface, in: RoundedRectangle(cornerRadius: 16, style: .continuous))
        .overlay(RoundedRectangle(cornerRadius: 16, style: .continuous).stroke(Theme.violet.opacity(0.35), lineWidth: 1))
    }

    /// The summary as plain words: no list numbers or markup, for a few lines of preview.
    static func preview(_ s: String) -> String {
        s.split(separator: "\n").map {
            $0.trimmingCharacters(in: .whitespaces)
                .replacingOccurrences(of: "**", with: "").replacingOccurrences(of: "`", with: "")
                .replacing(/^(\d+\.|-)\s*/, with: "")
        }
        .filter { !$0.isEmpty }.joined(separator: " ")
    }
}
