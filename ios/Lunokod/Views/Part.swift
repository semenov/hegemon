import SwiftUI

/// A piece of a screen that SwiftUI builds by itself, not inside what's around it. A screen written as one `body`, its functions and `@ViewBuilder`s
/// included, is one value with all its rows and modifiers in it, and each layer of SwiftUI's holds that value on the stack once more: a task's page took
/// 916 KB of the 1008 an iPhone has, and one line more crashed it (hgm-mfnsfp, Dec 29). A part is a pointer in there, whatever is in it.
/// So: each section of a large screen in a `Part`, and a long chain of modifiers cut by one. How much a screen takes: docs/testing.md, The stack.
struct Part<Content: View>: View {
    @ViewBuilder let content: () -> Content
    var body: some View { content() }
}

/// A large value kept as a pointer, for the same reason: in a view's `@State` or in `.animation(value:)` it would lie in the view whole.
final class Boxed<Value: Equatable>: Equatable {
    let value: Value
    init(_ value: Value) { self.value = value }
    static func == (a: Boxed, b: Boxed) -> Bool { a === b || a.value == b.value }
}

extension Binding {
    /// Of what's kept boxed.
    func unboxed<V: Equatable>() -> Binding<V?> where Value == Boxed<V>? {
        Binding<V?>(get: { wrappedValue?.value }, set: { wrappedValue = $0.map(Boxed.init) })
    }
}
