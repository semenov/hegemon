import SwiftUI

// The one question before something that's hard to undo (hgm-jqv2mv, docs/chat-ui.md): a window in the middle with Cancel, the same everywhere.
// Not `confirmationDialog`: since iOS 26 that's a popover whose arrow points at whatever it hangs on, over the rows beside it, and with no Cancel.

extension View {
    /// Asks `title`; `yes` does it, Cancel leaves everything as it is.
    func asks(_ title: String, _ shown: Binding<Bool>, yes: String, role: ButtonRole? = .destructive, note: String, _ act: @escaping () -> Void) -> some View {
        alert(title, isPresented: shown) {
            Button(tr("Cancel", "Отмена"), role: .cancel) {}
            Button(yes, role: role, action: act)
        } message: { Text(note) }
    }

    /// The same about one of several things: shown while `item` is there.
    func asks<T>(_ item: Binding<T?>, title: @escaping (T) -> String, yes: String, role: ButtonRole? = .destructive, note: @escaping (T) -> String, _ act: @escaping (T) -> Void) -> some View {
        modifier(AsksAbout(item: item, title: title, yes: yes, role: role, note: note, act: act))
    }
}

private struct AsksAbout<T>: ViewModifier {
    @Binding var item: T?
    let title: (T) -> String
    let yes: String
    let role: ButtonRole?
    let note: (T) -> String
    let act: (T) -> Void
    /// Its words stay while the window goes away.
    @State private var last: T?

    func body(content: Content) -> some View {
        let t = item ?? last
        content
            .asks(t.map(title) ?? "", Binding(get: { item != nil }, set: { if !$0 { item = nil } }), yes: yes, role: role, note: t.map(note) ?? "") { if let t { act(t) } }
            .onChange(of: item != nil) { if let item { last = item } }
    }
}
