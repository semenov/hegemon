#if targetEnvironment(macCatalyst)
import SwiftUI

// The Mac's keyboard: the chats by number, the box that keeps the focus, its Return, arrows and Tab (docs/mac-ipad.md, The keyboard).

// MARK: The menu

/// What the menu's commands do, told by the list on the screen.
@MainActor @Observable final class ListKeys {
    static let shared = ListKeys()

    struct Row: Hashable { let name: String, route: Route }
    struct Rows: Equatable {
        /// The chat over all the projects, ⌘0.
        var over: Row?
        /// As they stand in the list, ⌘1 to ⌘9.
        var chats: [Row] = []
        var topics = false
    }

    private(set) var rows = Rows()
    /// Nothing to begin before there's a list (the first launch, pairing).
    private(set) var on = false
    @ObservationIgnored private var open: (Route) -> Void = { _ in }
    @ObservationIgnored private var new: () -> Void = {}
    @ObservationIgnored private var settings: () -> Void = {}
    /// With another computer the new list comes before the old one goes.
    @ObservationIgnored private var owner: UUID?

    func set(_ rows: Rows, by owner: UUID, new: @escaping () -> Void, settings: @escaping () -> Void, open: @escaping (Route) -> Void) {
        (self.owner, self.new, self.settings, self.open) = (owner, new, settings, open)
        if self.rows != rows { self.rows = rows }
        if !on { on = true }
    }

    func gone(_ owner: UUID) {
        guard self.owner == owner else { return }
        (self.owner, new, settings, open) = (nil, {}, {}, { _ in })
        (rows, on) = (Rows(), false)
    }

    /// Under a panel nothing changes, as under any window that waits for an answer.
    private var free: Bool { MacFiles.root?.presentedViewController == nil }
    func begin() { if free { new() } }
    func openSettings() { if free { settings() } }
    func go(_ r: Row) { if free { open(r.route) } }
}

struct MacCommands: Commands {
    private var keys: ListKeys { .shared }

    var body: some Commands {
        CommandGroup(replacing: .appSettings) {
            Button(tr("Settings…", "Настройки…")) { keys.openSettings() }.keyboardShortcut(",").disabled(!keys.on)
        }
        CommandGroup(replacing: .newItem) {
            Button(keys.rows.topics ? tr("New Topic", "Новая тема") : tr("New Project", "Новый проект")) { keys.begin() }
                .keyboardShortcut("n").disabled(!keys.on)
        }
        // The system's own says that there's no help.
        CommandGroup(replacing: .help) {
            Button(tr("Lunokod Help", "Справка Lunokod")) { UIApplication.shared.open(URL(string: "https://lunokod.app/docs/")!) }
        }
        CommandMenu(tr("Chats", "Чаты")) {
            if let r = keys.rows.over {
                Button(r.name) { keys.go(r) }.keyboardShortcut("0")
                Divider()
            }
            ForEach(Array(keys.rows.chats.enumerated()), id: \.offset) { i, r in
                Button(r.name) { keys.go(r) }.keyboardShortcut(KeyEquivalent(Character("\(i + 1)")))
            }
        }
    }
}

struct TellsMenu: ViewModifier {
    let rows: ListKeys.Rows
    let new: () -> Void
    let settings: () -> Void
    let open: (Route) -> Void
    @State private var id = UUID()

    func body(content: Content) -> some View {
        content
            .onChange(of: rows, initial: true) { ListKeys.shared.set(rows, by: id, new: new, settings: settings, open: open) }
            .onDisappear { ListKeys.shared.gone(id) }
    }
}

// MARK: The box

/// The chat's box has the focus unless something else needs it: a selected text (to copy it), a page or a panel over the chat.
@MainActor enum BoxFocus {
    fileprivate static let note = Notification.Name("hegemon.boxFocus")

    /// A click in the chat. The system gives the focus to the text clicked, which is only for selecting in it.
    static func clicked(_ chat: String) {
        Task {
            try? await Task.sleep(for: .milliseconds(60)) // the text takes it, and what was tapped opens
            if let t = FieldCursor.first as? UITextView, !t.isEditable, t.selectedRange.length > 0 { return }
            back(chat)
        }
    }

    /// A panel has closed over whatever was there: the box in sight takes the focus.
    static func panelGone() {
        Task {
            try? await Task.sleep(for: .milliseconds(60))
            back(nil)
        }
    }

    /// `typed`: letters typed while a text of the chat had the focus.
    static func back(_ chat: String?, typed: String? = nil) {
        guard MacFiles.root?.presentedViewController == nil else { return }
        NotificationCenter.default.post(name: note, object: chat, userInfo: typed.map { ["typed": $0] })
    }
}

/// Return, Tab and the vertical arrows for the box typed in. The text view takes them before onKeyPress, a hidden button or a plain key
/// command, but not before one with priority at the screen it's in (as EscapeKey).
@MainActor enum BoxKeys {
    enum Key { case enter, tab, up, down }
    fileprivate static let note = Notification.Name("hegemon.boxKey")
    private static weak var at: UIViewController?
    private static weak var field: UITextView?
    private static var box: String?
    private static var picking = false

    private static func command(_ input: String) -> UIKeyCommand {
        let c = UIKeyCommand(input: input, modifierFlags: [], action: #selector(UIViewController.hegemonBoxKey(_:)))
        c.wantsPriorityOverSystemBehavior = true
        return c
    }
    /// Return, and Enter among the digits.
    private static let sending = ["\r", "\u{3}"].map(command)
    private static let choosing = ["\t", UIKeyCommand.inputUpArrow, UIKeyCommand.inputDownArrow].map(command)

    /// `picking`: the commands after "/" are shown. Else the arrows and Tab are the field's own.
    static func take(_ box: String, picking: Bool) {
        guard let f = FieldCursor.first as? UITextView, f.isEditable else { return clear() }
        if f === field, self.box == box, self.picking == picking { return } // `focused` blinks as the commands come
        clear()
        var r: UIResponder? = f
        while let x = r, !(x is UIViewController) { r = x.next }
        guard let c = r as? UIViewController else { return }
        (sending + (picking ? choosing : [])).forEach(c.addKeyCommand)
        (at, field, self.box, self.picking) = (c, f, box, picking)
    }

    static func drop(_ box: String) { if self.box == box { clear() } }

    private static func clear() {
        (sending + choosing).forEach { at?.removeKeyCommand($0) }
        (at, field, box) = (nil, nil, nil)
    }

    fileprivate static func pressed(_ c: UIKeyCommand) {
        guard let box, let field else { return }
        if field.markedTextRange != nil { return field.unmarkText() } // a word being put together (Japanese): Return ends it
        let key: Key = switch c.input {
        case "\t": .tab
        case UIKeyCommand.inputUpArrow: .up
        case UIKeyCommand.inputDownArrow: .down
        default: .enter
        }
        NotificationCenter.default.post(name: note, object: box, userInfo: ["key": key])
    }
}

extension UIViewController {
    @objc fileprivate func hegemonBoxKey(_ c: UIKeyCommand) { BoxKeys.pressed(c) }
}

struct BoxOnMac: ViewModifier {
    /// Which box it is.
    let box: String
    /// The chat it's under, or the draft of one; nil: a box of something else (a task's page), which takes the focus only by a click.
    let chat: String?
    /// Something is over it, or it's being dictated to.
    let away: Bool
    @FocusState.Binding var focused: Bool
    let picking: Bool
    let press: (BoxKeys.Key) -> Void

    private struct Wants: Equatable { let focused: Bool, picking: Bool }

    private func focus() { if chat != nil, !away { focused = true } }

    func body(content: Content) -> some View {
        content
            .onAppear(perform: focus)
            // SwiftUI takes Return for the end of the typing once the key is let go, whoever took the press, and puts the focus away.
            .onSubmit { DispatchQueue.main.async { if MacFiles.root?.presentedViewController == nil { focused = true } } }
            .onChange(of: away) { focus() }
            .onReceive(NotificationCenter.default.publisher(for: BoxFocus.note)) { n in
                guard let chat, !away, n.object == nil || n.object as? String == chat else { return }
                focused = true
                guard let typed = n.userInfo?["typed"] as? String else { return }
                DispatchQueue.main.async { (FieldCursor.first as? UITextView).map { if $0.isEditable { $0.insertText(typed) } } }
            }
            .onChange(of: Wants(focused: focused, picking: picking), initial: true) { _, now in
                // `focused` is set a moment before the text view has it.
                DispatchQueue.main.async { if now.focused { BoxKeys.take(box, picking: now.picking) } else { BoxKeys.drop(box) } }
            }
            .onReceive(NotificationCenter.default.publisher(for: BoxKeys.note)) { n in
                if n.object as? String == box, let k = n.userInfo?["key"] as? BoxKeys.Key { press(k) }
            }
            .onDisappear { BoxKeys.drop(box) }
    }
}
#endif
