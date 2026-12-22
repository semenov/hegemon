import SwiftUI

/// What's being dictated, over the composer (the user asked: in the field it was hard to see).
/// The Mac sends the text in bunches; they are typed
/// out letter by letter (`Typing`), and a correction just takes the old text's place.
/// Stop puts the final text into the field; the cross drops it.
struct DictationPanel: View {
    let dictation: Dictation
    let onDiscard: () -> Void

    @State private var typing = Typing()
    @State private var textHeight: CGFloat = 0
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    /// How far the text is pulled down to read what went up; 0 stays with the newest words.
    @State private var lift: CGFloat = 0
    @State private var pulledFrom: CGFloat?

    #if targetEnvironment(macCatalyst)
    private static let maxText: CGFloat = 360
    #else
    private static let maxText: CGFloat = 240
    #endif
    private var overflow: CGFloat { max(0, textHeight - Self.maxText) }
    private var finishing: Bool { dictation.phase == .finishing }

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 10) {
                VoiceBars(dictation: dictation)
                Text(finishing ? "Finishing" : "Listening")
                    .font(.ui(14, .medium))
                    .foregroundStyle(finishing ? Theme.muted : Theme.accent)
                    .shimmer(finishing)
                Text(dictation.startedAt, style: .timer)
                    .font(.ui(14)).monospacedDigit()
                    .foregroundStyle(Theme.faint)
                    .opacity(finishing ? 0 : 1)
                Spacer(minLength: 0)
                #if !targetEnvironment(macCatalyst)
                NoiseMenu(dictation: dictation)
                #endif
                Button(action: onDiscard) {
                    Image(systemName: "xmark")
                        .font(.ui(12, .bold))
                        .foregroundStyle(Theme.muted)
                        .frame(width: 30, height: 30)
                        .background(Theme.raised, in: Circle())
                        .contentShape(Circle().inset(by: -7))
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("dictation.discard")
                .accessibilityLabel("Discard dictation")
            }
            // Not a ScrollView: following a text that grows, it stopped short and left the last
            // line cut in half. Here the bottom is held by the layout itself, and a drag pulls
            // the older lines back.
            // An overlay on a box of a set height: letters typed there don't reach the layout around.
            // In it, every frame measured the composer's field again (150 ms with a long text).
            Color.clear
            .frame(height: min(max(textHeight, 32), Self.maxText))
            .overlay(alignment: .top) {
                TimelineView(.animation(paused: !typing.running)) { ctx in
                    (typing.isEmpty ? Text("Speak…").foregroundStyle(Theme.faint) : Text(typing.text(at: ctx.date)))
                        .font(.ui(20))
                        .lineSpacing(3)
                        .contentTransition(.identity)
                        .frame(maxWidth: .infinity, alignment: .leading)
                }
            .padding(.vertical, 4)
            .fixedSize(horizontal: false, vertical: true)
            .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { old, h in
                // A new line slides in: the panel's top and the text move together.
                withAnimation(old > 0 && !reduceMotion ? .smooth(duration: 0.25) : nil) {
                    textHeight = h
                    lift = lift > 0 ? min(max(0, lift + h - old), overflow) : 0 // reading above: stay there
                }
            }
            .offset(y: lift - overflow)
            }
            .clipped()
            .contentShape(Rectangle())
            .gesture(DragGesture(minimumDistance: 8)
                .onChanged { g in
                    let from = pulledFrom ?? lift
                    pulledFrom = from
                    lift = min(max(0, from + g.translation.height), overflow)
                }
                .onEnded { g in
                    let to = min(max(0, (pulledFrom ?? lift) + g.predictedEndTranslation.height), overflow)
                    pulledFrom = nil
                    withAnimation(.smooth(duration: 0.5)) { lift = to < 16 ? 0 : to }
                })
            .mask { // lines going up fade out, once there are more than fit
                VStack(spacing: 0) {
                    LinearGradient(colors: [.black.opacity(overflow > lift ? 0 : 1), .black], startPoint: .top, endPoint: .bottom)
                        .frame(height: 22)
                    Rectangle()
                }
            }
            .opacity(finishing ? 0.6 : 1)
            .accessibilityElement(children: .ignore)
            .accessibilityLabel(dictation.heard)
            .accessibilityIdentifier("dictation.text")
        }
        .padding(.leading, 16).padding(.trailing, 12)
        .padding(.top, 12).padding(.bottom, 12)
        .background(Theme.surface, in: .rect(cornerRadius: 24, style: .continuous))
        .overlay(
            RoundedRectangle(cornerRadius: 24, style: .continuous)
                .strokeBorder(Theme.aurora.opacity(finishing ? 0.2 : 0.5))
        )
        .shadow(color: Theme.violet.opacity(0.18), radius: 18, y: 4)
        .animation(.smooth(duration: 0.3), value: finishing)
        .onChange(of: dictation.heard, initial: true) { typing.take(dictation.heard, at: .now, instantly: reduceMotion) }
        .task(id: typing.ends) { // rests once all is typed
            guard typing.running else { return }
            try? await Task.sleep(for: .seconds(max(0, typing.ends.timeIntervalSinceNow) + 0.05))
            if !Task.isCancelled { typing.running = false }
        }
    }
}

/// Types a text out evenly while newer versions of it keep coming: a bunch takes about the time
/// until the next one, so the letters never stop and never burst.
private struct Typing {
    private var chars: [Character] = []
    private var from: Double = 0      // letters typed at `start`
    /// The letters of the version before, still coming up: they go on from `oldFrom`, past the
    /// old end, while the new ones start from nothing.
    private var oldCount = 0
    private var oldFrom: Double = 0
    private var start = Date.distantPast
    private var rate: Double = 1      // letters a second
    private(set) var ends = Date.distantPast
    var running = false

    var isEmpty: Bool { chars.isEmpty }
    /// The newest letters come up softly, over this many.
    private static let edge: Double = 4
    private static let bunch: Double = 0.7

    private func typed(at t: Date) -> Double {
        min(Double(chars.count) + Self.edge, from + max(0, t.timeIntervalSince(start)) * rate)
    }

    /// A new version: what was typed stays typed (corrected in place), the rest follows.
    mutating func take(_ text: String, at t: Date, instantly: Bool) {
        let done = typed(at: t)
        oldFrom = done
        oldCount = chars.count
        chars = Array(text)
        let all = Double(chars.count) + Self.edge
        from = instantly ? all : min(done, Double(min(oldCount, chars.count)))
        start = t
        rate = max(16, (all - from) / Self.bunch)
        ends = t.addingTimeInterval((all - from) / rate)
        running = true
    }

    /// Up to the end of the word being typed, its letters to come invisible: so a word starts on
    /// the line where it will end up, instead of jumping there halfway.
    func text(at t: Date) -> AttributedString {
        let n = typed(at: t)
        let old = oldFrom + n - from
        func opacity(_ i: Int) -> Double { min(1, max(0, ((i < oldCount ? max(old, n) : n) - Double(i)) / Self.edge)) }
        let solid = (0..<chars.count).suffix(80).first { opacity($0) < 1 } ?? chars.count
        var out = AttributedString(String(chars[..<solid]))
        out.foregroundColor = Theme.text
        var i = solid
        while i < chars.count, Double(i) < n || !chars[i].isWhitespace {
            var c = AttributedString(String(chars[i]))
            c.foregroundColor = Theme.text.opacity(opacity(i))
            out += c
            i += 1
        }
        return out
    }
}

/// Five bars that move with the voice.
private struct VoiceBars: View {
    let dictation: Dictation
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    var body: some View {
        // Drawn, not laid out: see the text's box above.
        TimelineView(.animation(minimumInterval: 1 / 60, paused: reduceMotion)) { ctx in
            let t = ctx.date.timeIntervalSinceReferenceDate
            let level = CGFloat(dictation.level)
            Canvas { g, size in
                for i in 0..<5 {
                    let wave = 0.6 + 0.4 * sin(t * (6 + Double(i) * 1.3) + Double(i) * 1.7)
                    let h = 4 + 16 * level * [0.55, 0.85, 1, 0.8, 0.5][i] * wave
                    let bar = CGRect(x: CGFloat(i) * 6, y: (size.height - h) / 2, width: 3, height: h)
                    g.fill(Path(roundedRect: bar, cornerRadius: 1.5),
                           with: .linearGradient(Gradient(colors: [Theme.accent, Theme.violet]), startPoint: .zero,
                                                 endPoint: CGPoint(x: size.width, y: size.height)))
                }
            }
        }
        .frame(width: 27, height: 20)
        .accessibilityHidden(true)
    }
}

/// The ring around Stop that follows the voice. A view of its own, so the level (20 times a
/// second) redraws only it and not the whole composer.
struct VoiceRing: View {
    let dictation: Dictation
    var body: some View {
        Circle().fill(Theme.accent.opacity(0.28))
            .scaleEffect(1 + CGFloat(dictation.level) * 0.55)
            .animation(.easeOut(duration: 0.12), value: dictation.level)
    }
}

/// Against music, a TV and noise around (the user asked): Apple's voice processing, and the way
/// to its Voice Isolation, which only the user can choose, and only while it records.
private struct NoiseMenu: View {
    let dictation: Dictation

    var body: some View {
        Menu {
            Toggle(isOn: Binding(get: { dictation.reducesNoise }, set: { dictation.setReducesNoise($0) })) {
                Text("Reduce background sound")
                Text(dictation.noiseFailed ? "Didn't start: the plain microphone is on" : "Music, TV, noise")
            }
            if dictation.reducesNoise {
                Button { Dictation.showMicModes() } label: {
                    Text("Microphone mode…")
                    Text("Choose Voice Isolation")
                }
            }
        } label: {
            Image(systemName: "slider.horizontal.3")
                .font(.ui(12, .bold))
                .foregroundStyle(dictation.noiseFailed && dictation.reducesNoise ? Theme.yellow : dictation.reducesNoise ? Theme.accent : Theme.muted)
                .frame(width: 30, height: 30)
                .background(Theme.raised, in: Circle())
                .contentShape(Circle().inset(by: -5))
        }
        .menuOrder(.fixed)
        .disabled(dictation.phase != .recording)
        .accessibilityIdentifier("dictation.noise")
        .accessibilityLabel("Background sound")
    }
}
