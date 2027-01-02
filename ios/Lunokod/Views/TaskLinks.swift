import SwiftUI

/// Task keys in text (t-k7f3xq, and hgm-k7f3xq from before Jan 2, 2027) are links to the task's page (the user, Dec 24), shown as its
/// title after a diamond (Jan 2; TaskNames), or as the key where the title isn't known: in answers, the
/// user's messages, a task's text, result and history. The text only says which key was tapped
/// (`TaskLinks`, in the environment); the screen it's on opens the page over itself (`.taskLinks`),
/// so Back is where the tap was.
enum TaskKey {
    static let scheme = "hgm"

    /// As the backend's keyRe: not inside a path or base64. A new one has a digit, so no word is taken for it.
    private static let re = try! NSRegularExpression(pattern: #"(?:^|[^\w/+=-])(hgm-[a-z0-9]{6}|t-(?=[a-z]*[0-9])[a-z0-9]{6})\b"#, options: .caseInsensitive)

    static func ranges(in s: String) -> [NSRange] {
        guard s.range(of: "hgm-", options: .caseInsensitive) != nil || s.range(of: "t-", options: .caseInsensitive) != nil else { return [] }
        return re.matches(in: s, range: NSRange(s.startIndex..., in: s)).map { $0.range(at: 1) }
    }

    static func keys(in s: String) -> Set<String> {
        Set(ranges(in: s).map { (s as NSString).substring(with: $0).lowercased() })
    }

    static func url(_ key: String) -> URL { URL(string: scheme + ":" + key.lowercased())! }

    /// The key a link leads to; nil for any other link.
    static func of(_ url: URL) -> String? {
        url.scheme?.lowercased() == scheme ? String(url.absoluteString.dropFirst(scheme.count + 1)) : nil
    }

    // How a key looks, the same everywhere (the user, Dec 24): a diamond, as in the app's icon, then the
    // key in the code font, violet. Violet is the tasks' own (their capsule by the composer) and no state
    // has it; no underline, the diamond tells it from a link.
    // The diamond is a character of JetBrains Mono, not a picture: with an attachment in a text view,
    // holding the key crashed in UIKit's drag code.
    static let color = Theme.violet
    #if DEBUG
    static let symbol = UserDefaults.standard.string(forKey: "demoKeyIcon") ?? "\u{25C6}" // -demoKeyIcon <character>, to compare
    #else
    static let symbol = "\u{25C6}"
    #endif

    /// The diamond and the key in a text of this size: their font sizes, the gap between, and how far
    /// the diamond is lifted to the middle of the key's letters.
    private static func look(_ text: CGFloat) -> (icon: CGFloat, key: CGFloat, gap: CGFloat, lift: CGFloat) {
        let key = text * 0.9, icon = key * 1.05
        return (icon, key, text * 0.25 * Fonts.k, (Fonts.code(key).capHeight - Fonts.code(icon).capHeight) / 2)
    }

    /// A hyphen a line can't end at (the user, Dec 24: a key was split in two); in both fonts it looks as the plain one.
    /// Only in what's shown: `.taskMark` has the plain one for what's copied.
    private static let hyphen = "\u{2011}"
    private static func whole(_ key: String) -> String { key.replacingOccurrences(of: "-", with: hyphen) }

    /// Keeps the diamond and the first word of a title on one line.
    private static let joiner = "\u{2060}"

    private static func title(_ key: String) -> String? { TaskNames.shared.name(key.lowercased()) }

    /// A text with the titles in place of the keys, as it's seen: for measuring and for reading aloud.
    static func named(in s: String, mark: String = symbol + " ", unknown: (String) -> String = { $0 }) -> String {
        let out = NSMutableString(string: s)
        for r in ranges(in: s).reversed() {
            let key = out.substring(with: r)
            out.replaceCharacters(in: r, with: title(key).map { mark + $0 } ?? unknown(key))
        }
        return out as String
    }

    /// The task's title after the diamond, where the key was written; the key if nobody knows it.
    static func named(_ key: String, size: CGFloat) -> Text {
        guard let name = title(key) else { return label(key, size: size) }
        return label("", size: size) + Text(joiner + name).font(.ui(size, .medium)).foregroundStyle(color)
    }

    /// The key itself: on the task's page, where it's copied.
    static func label(_ key: String, size: CGFloat) -> Text {
        let l = look(size)
        return (Text(symbol).font(.code(l.icon)).kerning(l.gap).baselineOffset(l.lift) + Text(whole(key)).font(.code(l.key))).foregroundStyle(color)
    }

    /// Links the keys in a text for a text view. Not those in another link, nor inside a longer `code`
    /// (a command: a tap copies all of it). The diamond is left out when copied (`Clipboard`).
    static func link(_ s: NSMutableAttributedString, size: CGFloat) {
        let all = NSRange(location: 0, length: s.length), l = look(size)
        for r in ranges(in: s.string).reversed() {
            var span = NSRange()
            let key = (s.string as NSString).substring(with: r), dash = NSRange(location: r.location + (key as NSString).range(of: "-").location, length: 1)
            s.replaceCharacters(in: dash, with: hyphen)
            s.addAttribute(.taskMark, value: "-", range: dash)
            if s.attribute(.link, at: r.location, effectiveRange: nil) != nil { continue }
            if s.attribute(.inlineCode, at: r.location, longestEffectiveRange: &span, in: all) != nil, span != r { continue }
            s.removeAttribute(.inlineCode, range: r)
            s.removeAttribute(.backgroundColor, range: r)
            s.addAttributes([.link: url(key), .foregroundColor: UIColor(color),
                             .font: Fonts.code(l.key)], range: r)
            var at = s.attributes(at: r.location, effectiveRange: nil)
            if let name = title(key) {
                at[.font] = Fonts.ui(size, .medium)
                at[.taskMark] = key
                s.replaceCharacters(in: r, with: NSAttributedString(string: joiner + name, attributes: at))
            }
            at[.font] = Fonts.code(l.icon)
            at[.kern] = l.gap
            at[.baselineOffset] = l.lift
            at[.taskMark] = ""
            s.insert(NSAttributedString(string: symbol, attributes: at), at: r.location)
        }
    }

    /// The same as a SwiftUI Text; `links`: the keys can be tapped.
    static func text(_ a: AttributedString, size: CGFloat, links: Bool = true) -> Text {
        let s = String(a.characters)
        var out = Text(""), done = a.startIndex
        for r in ranges(in: s) {
            let length = r.length
            guard let r = Range(r, in: s) else { continue }
            let from = a.index(a.startIndex, offsetByCharacters: s.distance(from: s.startIndex, to: r.lowerBound))
            let to = a.index(from, offsetByCharacters: length)
            let range = from..<to
            if a[range].runs.contains(where: { $0.link != nil }) { continue }
            if let run = a.runs[from].inlinePresentationIntent, run.contains(.code), a.runs[from].range != range { continue }
            let key = String(s[r])
            out = out + Text(AttributedString(a[done..<from]))
            if links {
                let name = title(key)
                var k = AttributedString(name.map { joiner + $0 } ?? whole(key))
                k.link = url(key)
                k.foregroundColor = color
                k.font = name == nil ? .code(look(size).key) : .ui(size, .medium)
                out = out + label("", size: size) + Text(k)
            } else {
                out = out + named(key, size: size)
            }
            done = to
        }
        return out + Text(AttributedString(a[done...]))
    }
}

extension NSAttributedString.Key {
    /// What's in a text view only to be seen, in a task's key; its value is the text it stands for.
    static let taskMark = NSAttributedString.Key("lunokod.taskMark")
}

/// Plain text with its task keys and project names marked, and as links unless it's a row or a card with a tap of its own.
struct LinkedText: View {
    let text: String
    let size: CGFloat
    let weight: Font.Weight
    let links: Bool
    init(_ text: String, size: CGFloat, weight: Font.Weight = .regular, links: Bool = true) {
        (self.text, self.size, self.weight, self.links) = (text, size, weight, links)
    }

    var body: some View {
        let _ = ProjectLink.revision
        let keys = TaskKey.ranges(in: text)
        let projects = ProjectLink.matches(in: text).filter { m in !keys.contains { NSIntersectionRange($0, m.range).length > 0 } }
        Group {
            if keys.isEmpty && projects.isEmpty {
                Text(text)
            } else if projects.isEmpty {
                TaskKey.text(AttributedString(text), size: size, links: links)
            } else {
                combined(keys: keys, projects: projects)
            }
        }
        .font(.ui(size, weight))
    }

    private func combined(keys: [NSRange], projects: [ProjectLink.Match]) -> Text {
        enum Hit { case key(NSRange), project(ProjectLink.Match)
            var range: NSRange { switch self { case .key(let r): r; case .project(let m): m.range } }
        }
        let all = (keys.map(Hit.key) + projects.map(Hit.project)).sorted { $0.range.location < $1.range.location }
        var out = Text(""), pos = text.startIndex
        for hit in all {
            guard let r = Range(hit.range, in: text), r.lowerBound >= pos else { continue }
            if r.lowerBound > pos { out = out + Text(String(text[pos..<r.lowerBound])) }
            switch hit {
            case .key:
                let key = String(text[r])
                out = out + TaskKey.text(AttributedString(key), size: size, links: links)
            case .project(let m):
                out = out + ProjectLink.label(String(text[r]), name: m.name, size: size, links: links)
            }
            pos = r.upperBound
        }
        if pos < text.endIndex { out = out + Text(String(text[pos...])) }
        return out
    }
}

/// Text that can be selected, its task keys and project names marked. With a link in it it's a text view, as answers are: the
/// system's Copy of a SwiftUI Text would take the diamond too.
struct SelectableText: View {
    let text: String
    let size: CGFloat
    var color = Theme.text
    var spacing: CGFloat = 0
    @Environment(\.discuss) private var discuss
    @Environment(\.searchWords) private var searched // SwiftUI's own text can't mark them
    @Environment(\.replyBox) private var replyBox

    var body: some View {
        let _ = ProjectLink.revision
        // SwiftUI's own selectable text has no place for "Reply" and "Discuss separately" in its menu.
        if discuss == nil, searched == nil, replyBox == nil, TaskKey.ranges(in: text).isEmpty, ProjectLink.matches(in: text).isEmpty {
            Text(text).font(.ui(size)).lineSpacing(spacing).foregroundStyle(color).textSelection(.enabled)
        } else {
            RichText(attributed: attributed, hugs: true)
                .alignmentGuide(.firstTextBaseline) { _ in Fonts.ui(size).ascender }
        }
    }

    private var attributed: NSAttributedString {
        let p = NSMutableParagraphStyle()
        p.lineSpacing = spacing
        let s = NSMutableAttributedString(string: text, attributes: [.font: Fonts.ui(size), .foregroundColor: UIColor(color), .paragraphStyle: p])
        TaskKey.link(s, size: size)
        ProjectLink.link(s, size: size)
        return s
    }
}

/// What tells of a task leads to it: as its key in a text would, where the title is there already.
struct OpensTask<Words: View>: View {
    let key: String?
    @ViewBuilder let words: Words
    @Environment(\.taskLinks) private var links

    var body: some View {
        if let key, let links {
            Button { links.tapped = key } label: {
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    words
                    Image(systemName: "chevron.right").font(.ui(11, .medium)).foregroundStyle(Theme.faint).accessibilityHidden(true)
                }
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("task.opens." + key)
        } else {
            words
        }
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
    @Environment(\.siteTask) private var siteTask
    @State private var opened: TaskOver?
    @State private var problem: ActionError?
    @State private var busy = false

    func body(content: Content) -> some View {
        content
            .environment(\.taskLinks, links)
            .environment(\.openURL, OpenURLAction { [links, siteTask] url in
                if let key = TaskKey.of(url) {
                    links.tapped = key
                    return .handled
                }
                if let project = ProjectLink.of(url) {
                    ProjectLink.open(project)
                    return .handled
                }
                if let site = SiteLink.of(url.absoluteString), let store = chat.store {
                    Sites.open(.port(site), chat: chat.id, task: siteTask, store: store)
                    return .handled
                }
                return .systemAction
            })
            .onChange(of: links.tapped) { _, key in
                guard let key else { return }
                links.tapped = nil
                open(key)
            }
            .background { // apart: the screen may have a cover and alerts of its own
                Color.clear
                    .taskOver($opened)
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
            if t.id != current { opened = TaskOver(chat: chat, task: t.id) }
            return
        }
        busy = true
        let said = TaskKey.named(in: key)
        // Another project's, or finished long ago: the Mac has them all. It's quick, so the pill is for when it isn't.
        let hud = Task {
            try await Task.sleep(for: .milliseconds(500))
            return MacFiles.wait(tr("Getting \(said)", "Получаю \(said)"))
        }
        Task {
            defer { busy = false }
            let found: Result<(todo: Todo, chat: String?)?, Error>
            do { found = .success(try await store.findTask(key)) } catch { found = .failure(error) }
            hud.cancel()
            if let done = try? await hud.value { done() }
            switch found {
            case .failure(let e):
                problem = ActionError(title: tr("Couldn't open \(said)", "Не удалось открыть \(said)"), message: e.localizedDescription)
            case .success(nil):
                store.forgetName(key)
                problem = ActionError(title: tr("No task \(key)", "Задачи \(key) нет"), message: trc("It was deleted, or it's from another Mac.", "Её удалили, или она с другого Мака."))
            case .success(let t?):
                guard t.todo.id != current else { return }
                guard let id = t.chat else {
                    problem = ActionError(title: tr("Couldn't open \(said)", "Не удалось открыть \(said)"), message: tr("Its project's chat is gone.", "Чата её проекта больше нет."))
                    return
                }
                let (m, borrowed) = id == chat.id ? (chat, false) : store.borrow(id)
                m.found[t.todo.id] = t.todo
                opened = TaskOver(chat: m, task: t.todo.id, borrowed: borrowed)
            }
        }
    }
}
