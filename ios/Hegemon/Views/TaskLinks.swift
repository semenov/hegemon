import SwiftUI

/// Task keys in text (hgm-k7f3xq) are links to the task's page (the user, Dec 24): in answers, the
/// user's messages, a task's text, result and history. The text only says which key was tapped
/// (`TaskLinks`, in the environment); the screen it's on opens the page over itself (`.taskLinks`),
/// so Back is where the tap was.
enum TaskKey {
    static let scheme = "hgm"

    /// As the backend's keyRe: not inside a path or base64.
    private static let re = try! NSRegularExpression(pattern: #"(?:^|[^\w/+=-])(hgm-[a-z0-9]{6})\b"#, options: .caseInsensitive)

    static func ranges(in s: String) -> [NSRange] {
        guard s.range(of: "hgm-", options: .caseInsensitive) != nil else { return [] }
        return re.matches(in: s, range: NSRange(s.startIndex..., in: s)).map { $0.range(at: 1) }
    }

    static func url(_ key: String) -> URL { URL(string: scheme + ":" + key.lowercased())! }

    /// The key a link leads to; nil for any other link.
    static func of(_ url: URL) -> String? {
        url.scheme?.lowercased() == scheme ? String(url.absoluteString.dropFirst(scheme.count + 1)) : nil
    }

    /// Links the keys in a text for a text view. Not those in another link, nor inside a longer `code`
    /// (a command: a tap copies all of it).
    static func link(_ s: NSMutableAttributedString) {
        let all = NSRange(location: 0, length: s.length)
        for r in ranges(in: s.string) {
            var span = NSRange()
            if s.attribute(.link, at: r.location, effectiveRange: nil) != nil { continue }
            if s.attribute(.inlineCode, at: r.location, longestEffectiveRange: &span, in: all) != nil, span != r { continue }
            s.removeAttribute(.inlineCode, range: r)
            s.addAttribute(.link, value: url((s.string as NSString).substring(with: r)), range: r)
        }
    }

    /// The same for a SwiftUI Text.
    static func link(_ a: AttributedString) -> AttributedString {
        let s = String(a.characters)
        var out = a
        for r in ranges(in: s) {
            guard let r = Range(r, in: s) else { continue }
            let from = out.index(out.startIndex, offsetByCharacters: s.distance(from: s.startIndex, to: r.lowerBound))
            let range = from..<out.index(from, offsetByCharacters: s.distance(from: r.lowerBound, to: r.upperBound))
            let runs = out[range].runs
            if runs.contains(where: { $0.link != nil }) { continue }
            if let run = out.runs[from].inlinePresentationIntent, run.contains(.code), out.runs[from].range != range { continue }
            out[range].link = url(String(s[r]))
            out[range].foregroundColor = Theme.link
            out[range].underlineStyle = .single
        }
        return out
    }
}

/// Plain text with its task keys as links.
struct LinkedText: View {
    let text: String
    init(_ text: String) { self.text = text }

    var body: some View {
        if TaskKey.ranges(in: text).isEmpty { Text(text) } else { Text(TaskKey.link(AttributedString(text))) }
    }
}

/// Where a tapped key goes: an object, not a closure, so the texts that read it aren't redrawn with
/// each update of the screen.
@MainActor @Observable
final class TaskLinks {
    var tapped: String?
}

extension EnvironmentValues {
    @Entry var taskLinks: TaskLinks? = nil
}

extension View {
    /// Opens the tasks whose keys are tapped inside. `chat`: the project's, looked in first.
    /// `current`: the task whose page this is; its own key leads nowhere.
    func taskLinks(_ chat: ChatModel, current: String? = nil) -> some View {
        modifier(TaskLinkOpener(chat: chat, current: current))
    }
}

private struct TaskLinkOpener: ViewModifier {
    let chat: ChatModel
    let current: String?
    /// Not from the environment: a sheet on the Mac doesn't have it, and reading it there crashes.
    private var store: AppStore? { chat.store }
    @State private var links = TaskLinks()
    @State private var opened: Opened?
    @State private var problem: ActionError?
    @State private var busy = false

    /// A task found, and its project's chat. `borrowed`: opened for this page only.
    private struct Opened: Identifiable {
        let id: String
        let chat: ChatModel
        let borrowed: Bool
    }

    func body(content: Content) -> some View {
        content
            .environment(\.taskLinks, links)
            .environment(\.openURL, OpenURLAction { [links] url in
                guard let key = TaskKey.of(url) else { return .systemAction }
                links.tapped = key
                return .handled
            })
            .onChange(of: links.tapped) { _, key in
                guard let key else { return }
                links.tapped = nil
                open(key)
            }
            .background { // apart: the screen may have a cover and alerts of its own
                Color.clear
                    .taskScreen(item: $opened) { o in
                        if let store {
                            TaskList(chat: o.chat, open: o.id, alone: true) { e in
                                if opened != nil { return false }
                                problem = ActionError(title: "Couldn't do that", message: e)
                                return true
                            }
                            .environment(store)
                            .onDisappear { if o.borrowed { store.close(o.chat.id) } }
                        }
                    }
                    .alert(problem?.title ?? "", isPresented: Binding(get: { problem != nil }, set: { if !$0 { problem = nil } })) {
                        Button("OK") {}
                    } message: {
                        Text(problem?.message ?? "")
                    }
            }
    }

    private func open(_ key: String) {
        guard !busy, opened == nil, let store else { return }
        Haptics.tap()
        hideKeyboard()
        if let t = (chat.todos + chat.doneTodos).first(where: { $0.key == key }) {
            if t.id != current { opened = Opened(id: t.id, chat: chat, borrowed: false) }
            return
        }
        busy = true
        // Another project's, or finished long ago: the Mac has them all. It's quick, so the pill is for when it isn't.
        let hud = Task {
            try await Task.sleep(for: .milliseconds(500))
            return MacFiles.wait("Getting \(key)")
        }
        Task {
            defer { busy = false }
            let found: Result<(todo: Todo, chat: String?)?, Error>
            do { found = .success(try await store.findTask(key)) } catch { found = .failure(error) }
            hud.cancel()
            if let done = try? await hud.value { done() }
            switch found {
            case .failure(let e):
                problem = ActionError(title: "Couldn't open \(key)", message: e.localizedDescription)
            case .success(nil):
                problem = ActionError(title: "No task \(key)", message: "It was deleted, or it's from another Mac.")
            case .success(let t?):
                guard t.todo.id != current else { return }
                guard let id = t.chat else {
                    problem = ActionError(title: "Couldn't open \(key)", message: "Its project's chat is gone.")
                    return
                }
                let (m, borrowed) = id == chat.id ? (chat, false) : store.borrow(id)
                m.found[t.todo.id] = t.todo
                opened = Opened(id: t.todo.id, chat: m, borrowed: borrowed)
            }
        }
    }
}
