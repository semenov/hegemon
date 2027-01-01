import SwiftUI

// Dictation in the composer: the microphone, and where the words go. What the box shows meanwhile is in
// DictationPanel.swift.

extension Composer {
    /// In the plus's place while dictating: drops what was said.
    var discardButton: some View {
        Button {
            Haptics.tap()
            dropDictation()
        } label: {
            Image(systemName: "xmark")
                .font(.ui(17, .semibold))
                .foregroundStyle(Theme.muted)
                .frame(width: side, height: side)
                .background(Theme.raised, in: Circle())
        }
        .buttonStyle(.plain)
        .transition(.opacity)
        .accessibilityIdentifier("dictation.discard")
        .accessibilityLabel(tr("Discard dictation", "Отменить диктовку"))
    }

    private func dropDictation() {
        sendAfterDictation = false
        dictation.cancel()
        Drafts.keep(whole(text), for: draftKey)
    }

    /// There's no model yet where speech is to be recognized: the microphone is of another color, and a tap asks to load it.
    var micAsks: Bool { SpeechPlace.shared.place == .computer ? !ComputerVoice.shared.ready(store) && !SpeechPlace.shared.spare : !VoiceModel.shared.ready }

    func micTapped() {
        let place = SpeechPlace.shared, model = VoiceModel.shared
        if place.place == .computer {
            if ComputerVoice.shared.ready(store) { return store.connection == .online || place.spare ? dictate() : tap { speechAsk = .away } }
            return tap { askComputer() }
        }
        guard model.ready else {
            return tap {
                if model.state != .absent { showsModel = true; return }
                if !place.picked, let l = Language.spoken.first, l != "ru", l != "en", ComputerVoice.shared.chooses(store) { return suggest() }
                place.look()
                speechAsk = place.offers && ComputerVoice.shared.can(store) ? .weak : .download
            }
        }
        place.look()
        if place.offers, ComputerVoice.shared.can(store) { return tap { speechAsk = .weak } }
        dictate()
    }

    private func tap(_ then: () -> Void) { Haptics.tap(); then() }

    /// The computer is to do it, and as far as we know it has no model.
    private func askComputer() {
        Task { speechAsk = await SpeechAsk.ofComputer(store, shows: $showsModel) { dictate() } }
    }

    /// The model here doesn't know the phone's language: one on the computer may.
    private func suggest() {
        Task {
            try? await ComputerVoice.shared.refresh(store)
            speechAsk = ComputerVoice.shared.suited(store).map { .suited($0) } ?? .download
        }
    }

    func dictate() {
        dictationBegan = .now
        splice = Splice(text, at: focused ? FieldCursor.range(in: text) : nil)
        #if !targetEnvironment(macCatalyst)
        // Given up here, not left to `disabled`: a field disabled with the focus takes it back by
        // itself once enabled, after the message went, and the keyboard came up again.
        refocus = focused
        focused = false
        #endif
        dictation.start(store: store, chat: chatID) { said in
            text = with(said)
            // Sent right away, the box has nothing to stay open for.
            if !said.isEmpty, !sendAfterDictation || dictation.error != nil { spoken = true }
        }
    }

    /// The field's text with what was dictated in its place. Nothing heard changes nothing: what
    /// was selected stays.
    func with(_ said: String) -> String {
        said.isEmpty ? text : splice.text(splice.fit(said, isWord: FieldCursor.isWord))
    }

    /// Dictation: tap to talk, the text grows in the box (`DictationText`) as it's
    /// heard; tap again to stop, which puts it into the field (or send, which stops first). Mint while it listens, the ring follows
    /// the voice.
    var micButton: some View {
        Button {
            guard !justBegan else { return }
            switch dictation.phase {
            case .idle:
                micTapped()
            // Tapped here, the mic stays here, also when nothing was heard: at the edge again, it would leave Send under the finger.
            case .recording: micAlone = false; dictation.finish()
            case .starting: micAlone = false; dictation.cancel()
            case .finishing: break
            }
        } label: {
            ZStack {
                if dictation.phase == .recording {
                    VoiceRing(dictation: dictation)
                    Circle().fill(Theme.accent)
                    RoundedRectangle(cornerRadius: 3).fill(Theme.ground).frame(width: small ? 12 : 15, height: small ? 12 : 15)
                } else if dictation.phase == .idle, micAsks {
                    MicWithoutModel(small: small)
                } else if dictation.phase == .idle {
                    Circle().fill(micBright ? AnyShapeStyle(Theme.aurora) : AnyShapeStyle(Theme.raised))
                        .shadow(color: micBright ? Theme.violet.opacity(0.45) : .clear, radius: 10, y: 2)
                    Image(systemName: "mic.fill").font(.ui(small ? 16 : 20, .semibold))
                        .foregroundStyle(micBright ? Theme.ground : Theme.muted)
                } else {
                    Circle().fill(Theme.raised)
                    ProgressView().controlSize(.small).tint(Theme.accent)
                }
            }
            .frame(width: side, height: side)
        }
        .accessibilityIdentifier("composer.mic" + idSuffix)
        .accessibilityLabel(dictation.phase == .recording ? tr("Stop dictation", "Закончить диктовку") : micAsks ? tr("Dictate, needs a download", "Диктовать, нужна загрузка") : tr("Dictate", "Диктовать"))
    }
}

/// The microphone before its model is here: violet on dark, with a small arrow down, and the loading round its edge. Not the mint of the
/// one that listens, nor the pink of what's wrong.
private struct MicWithoutModel: View {
    let small: Bool
    @Environment(AppStore.self) private var store
    /// Of what's being loaded, there or here.
    private var progress: Double? {
        if SpeechPlace.shared.place == .computer { return ComputerVoice.shared.state(store).flatMap { $0.going ? $0.progress : nil } }
        return VoiceModel.shared.going ? VoiceModel.shared.progress : nil
    }
    var body: some View {
        ZStack {
            Circle().fill(Theme.raised)
            Circle().fill(Theme.violet.opacity(0.2))
            Circle().strokeBorder(Theme.violet.opacity(0.55), lineWidth: 1.5)
            if let progress {
                Circle().inset(by: 1.25).trim(from: 0, to: max(0.02, progress))
                    .stroke(Theme.accent, style: .init(lineWidth: 2.5, lineCap: .round)).rotationEffect(.degrees(-90))
            }
            Image(systemName: "mic.fill").font(.ui(small ? 15 : 18, .semibold)).foregroundStyle(Theme.violet)
            Image(systemName: "arrow.down").font(.ui(small ? 7 : 8.5, .bold)).foregroundStyle(Theme.ground)
                .frame(width: small ? 13 : 16, height: small ? 13 : 16)
                .background(Theme.violet, in: Circle())
                .overlay(Circle().strokeBorder(Theme.surface, lineWidth: 1.5).padding(-1.5))
                .offset(x: small ? 11 : 14, y: small ? 11 : 14)
        }
    }
}
