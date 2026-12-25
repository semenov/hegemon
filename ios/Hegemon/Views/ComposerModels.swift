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

extension Composer {
    func modelPill(_ m: ComposerModel) -> some View {
        let level = store.models.level(m.pick)
        return Button {
            Haptics.tap()
            choosing = true
        } label: {
            HStack(spacing: 5) {
                Text(m.label).foregroundStyle(Theme.text.opacity(0.9)).truncationMode(.middle)
                if let level {
                    Text("· " + ModelInfo.effortName(level)).foregroundStyle(Theme.muted).fixedSize()
                }
            }
            .font(.ui(15, .medium))
            .lineLimit(1)
            .padding(.horizontal, 14)
            .frame(height: 36)
            .background(Theme.raised, in: Capsule())
            .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .ignore)
        .accessibilityAddTraits(.isButton)
        .accessibilityLabel(m.label + (level.map { " · " + ModelInfo.effortName($0) } ?? ""))
        .accessibilityIdentifier("composer.model")
    }
}

extension ChatModel {
    /// The panel for this chat's model: the composer's and the session panel's.
    func modelSheet(_ store: AppStore) -> ModelSheet {
        ModelSheet(store: store, now: pick, ask: { [self] p, going in asksSwitch(to: p) { going(); self.setModel(p) } },
                   waits: state.busy && store.moves == nil) { [self] p in if let p { setModel(p) } }
    }

    var pick: ModelPick { ModelPick(meta.model ?? "", meta.effort ?? "") }
    /// "Opus 5.6 · High".
    var modelAndLevel: String { (store?.models ?? []).named(pick, id: meta.modelId) }
}
