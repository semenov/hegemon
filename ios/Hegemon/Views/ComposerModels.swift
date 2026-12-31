import SwiftUI

// The composer's model button, and what the places where a model is picked share (ModelSheet).

extension AppStore {
    /// The models of an agent that can be picked: Claude's current ones only, without "More models" (the user asked, Dec 11);
    /// none of an agent that isn't on the Mac, nor OpenRouter's without its key.
    func offered(_ e: Engine) -> [ModelInfo] {
        let agent = agentList.first { $0.engine == e }
        guard agent?.state != .absent else { return [] }
        let paid = agent?.state != .ready || agent?.openRouter == true
        return (models.isEmpty ? Models.fallback : models).filter { $0.on == e && $0.overflow != true && (paid || !ModelInfo.isPaid($0.value)) }
    }
}

/// The composer's model: what's chosen, its name, and what to do on a change.
struct ComposerModel {
    var pick: ModelPick
    var label: String
    var set: (ModelPick) -> Void
}

/// The places left for the model's button in the box: at rest before the microphone, with the keyboard in the row of buttons.
struct ModelSlots: PreferenceKey {
    enum Place { case rest, row }
    static let defaultValue: [Place: Anchor<CGRect>] = [:]
    static func reduce(value: inout [Place: Anchor<CGRect>], nextValue: () -> [Place: Anchor<CGRect>]) { value.merge(nextValue()) { $1 } }
}

/// The face of the model's button. At rest a quiet name with a small arrow; open, "Opus 5.6 · High" on a plate. One view for both, its
/// name as wide in either, so that nothing is cut or jumps on the way between them.
struct ModelFace: View {
    let name: String
    let level: String?
    let open: Bool
    let size: CGSize

    var body: some View {
        let tail = level.map { Self.width("· " + $0, 15, .medium) + 5 } ?? 0
        let room = size.width - (open ? 28 + tail : Self.closed(""))
        HStack(spacing: 5) {
            Text(name)
                .foregroundStyle(Theme.text).opacity(open ? 0.9 : 0.58) // not another color: the text then went its own way to the new place
                .truncationMode(.middle)
                .frame(width: max(0, min(Self.width(name, 15, .medium), room)), alignment: .leading)
            ZStack(alignment: .leading) {
                Image(systemName: "chevron.down").font(.ui(9, .bold)).foregroundStyle(Theme.muted).opacity(open ? 0 : 1)
                if let level { Text("· " + level).foregroundStyle(Theme.muted).fixedSize().opacity(open ? 1 : 0) }
            }
            .fixedSize()
        }
        .font(.ui(15, .medium))
        .lineLimit(1)
        .padding(.leading, open ? 14 : 10)
        .frame(width: size.width, height: size.height, alignment: .leading)
        .background(Theme.raised.opacity(open ? 1 : 0))
        .clipShape(Capsule())
        .contentShape(Rectangle())
    }

    /// The button's width at rest and open.
    static func closed(_ name: String) -> CGFloat { 10 + width(name, 15, .medium) + 5 + 11 + 6 }
    static func open(_ name: String, _ level: String?) -> CGFloat { 28 + width(name, 15, .medium) + (level.map { width("· " + $0, 15, .medium) + 5 } ?? 0) }

    /// As wide as `Font.ui` draws it, with the text size of the phone's settings.
    static func width(_ s: String, _ size: CGFloat, _ w: UIFont.Weight) -> CGFloat {
        guard !s.isEmpty else { return 0 }
        return ceil((s as NSString).size(withAttributes: [.font: UIFontMetrics.default.scaledFont(for: Fonts.ui(size, w))]).width) + 1
    }
}

extension ChatModel {
    /// The panel for this chat's model: the composer's and the session panel's.
    func modelSheet(_ store: AppStore) -> ModelSheet {
        ModelSheet(store: store, now: pick, begun: true, ask: { [self] in $0.flatMap { question(to: $0) } },
                   waits: state.busy && store.moves == nil) { [self] p in if let p { setModel(p) } }
    }

    var pick: ModelPick { ModelPick(meta.model ?? "", meta.effort ?? "") }
    /// "Opus 5.6 · High".
    var modelAndLevel: String { (store?.models ?? []).named(pick, id: meta.modelId) }
}
