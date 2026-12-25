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
        Drafts.keep(text, for: draftKey)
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

    /// Dictation: tap to talk, the text grows in the box (`DictationText`) as the Mac's
    /// Whisper hears it; tap again to stop, which puts it into the field (or send, which stops first). Mint while it listens, the ring follows
    /// the voice.
    var micButton: some View {
        Button {
            guard !justBegan else { return }
            switch dictation.phase {
            case .idle:
                dictate()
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
        .accessibilityLabel(dictation.phase == .recording ? tr("Stop dictation", "Закончить диктовку") : tr("Dictate", "Диктовать"))
    }
}
