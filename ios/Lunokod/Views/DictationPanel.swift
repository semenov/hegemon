import SwiftUI

/// What's being dictated, in the composer's box in place of its field (the user asked: large
/// text, and not a panel over an empty field). The text comes in bunches; they are typed
/// out letter by letter (`Typing`), and a correction just takes the old text's place.
struct DictationText: View {
    let dictation: Dictation
    /// What the field already had, around the new words: shown dimmer.
    let splice: Splice
    @Environment(AppStore.self) private var store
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

    /// Nothing until the microphone hears: a word said before that is lost.
    private var hint: String {
        dictation.phase == .starting ? "" : dictation.cut ? tr("Goes on by itself once the microphone is free", "Продолжится сама, когда микрофон освободится")
            : dictation.waiting ? tr("Speak, the text comes once the computer answers…", "Говорите, текст появится, когда компьютер ответит…")
            : dictation.preparing ? tr("Speak, the text comes in a moment…", "Говорите, текст появится через пару секунд…") : tr("Speak…", "Говорите…")
    }

    private var lead: Text {
        let t = splice.before + splice.gapBefore
        guard t.contains(where: { !$0.isWhitespace }) else { return Text(verbatim: "") }
        return dim(t.count > 300 ? "…" + t.suffix(300) : t)
    }

    /// Only the start of it: the box holds its bottom, and the new words are to be seen.
    private var tail: Text {
        let t = splice.gapAfter + splice.after
        guard t.contains(where: { !$0.isWhitespace }) else { return Text(verbatim: "") }
        return dim(t.count > 90 ? t.prefix(90) + "…" : t)
    }

    /// The numbers of tasks keep the color they have in the field (`FieldKeys`).
    private func dim(_ s: String) -> Text {
        var a = AttributedString(s)
        a.foregroundColor = Theme.muted
        for r in TaskKey.ranges(in: s) where store.knowsTask((s as NSString).substring(with: r).lowercased()) {
            if let r = Range(r, in: a) { a[r].foregroundColor = TaskKey.color }
        }
        return Text(a)
    }

    private var said: String { splice.fit(dictation.heard, isWord: FieldCursor.isWord) }

    var body: some View {
            // Not a ScrollView: following a text that grows, it stopped short and left the last
            // line cut in half. Here the bottom is held by the layout itself, and a drag pulls
            // the older lines back.
            // An overlay on a box of a set height: letters typed there don't reach the layout around.
            // In it, every frame measured the composer's field again (150 ms with a long text).
            Color.clear
            .frame(height: min(max(textHeight, 32), Self.maxText))
            .overlay(alignment: .top) {
                TimelineView(.animation(paused: !typing.running)) { ctx in
                    (lead + (typing.isEmpty ? Text(hint).foregroundStyle(Theme.faint) : Text(typing.text(at: ctx.date))) + tail)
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
        .animation(.smooth(duration: 0.3), value: finishing)
        .onChange(of: dictation.heard, initial: true) { typing.take(said, at: .now, instantly: reduceMotion) }
        .task(id: typing.ends) { // rests once all is typed
            guard typing.running else { return }
            try? await Task.sleep(for: .seconds(max(0, typing.ends.timeIntervalSinceNow) + 0.05))
            if !Task.isCancelled { typing.running = false }
        }
    }
}

/// The dictation's line among the composer's buttons: the voice, and for how long.
struct DictationStatus: View {
    let dictation: Dictation
    private var finishing: Bool { dictation.phase == .finishing }

    var body: some View {
        HStack(spacing: 10) {
            VoiceBars(dictation: dictation)
            if dictation.cut, !finishing {
                Text(tr("Not recording", "Запись прервана")).font(.ui(14, .medium)).foregroundStyle(Theme.attention)
                    .accessibilityIdentifier("dictation.cut")
            } else if dictation.waiting {
                Text(tr("No connection", "Нет связи")).font(.ui(14, .medium)).foregroundStyle(Theme.attention)
                    .accessibilityIdentifier("dictation.waiting")
            } else if finishing {
                Text(tr("Finishing", "Заканчиваю")).font(.ui(14, .medium)).foregroundStyle(Theme.muted).shimmer(true)
            } else {
                Text(dictation.startedAt, style: .timer)
                    .font(.ui(15, .medium)).monospacedDigit()
                    .foregroundStyle(Theme.muted)
            }
        }
        .fixedSize()
        .accessibilityElement(children: .combine)
        .accessibilityLabel(finishing ? tr("Finishing", "Заканчиваю") : dictation.cut ? tr("Not recording", "Запись прервана") : tr("Listening", "Слушаю"))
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
    /// How long a bunch is typed: the usual time between bunches. The live model's words come
    /// one by one, every 0.3 s or so; Whisper's in larger ones.
    private var bunch: Double = 0.35

    private func typed(at t: Date) -> Double {
        min(Double(chars.count) + Self.edge, from + max(0, t.timeIntervalSince(start)) * rate)
    }

    /// A new version: what was typed stays typed (corrected in place), the rest follows.
    mutating func take(_ text: String, at t: Date, instantly: Bool) {
        let gap = t.timeIntervalSince(start)
        if gap < 1.5 { bunch = min(0.7, max(0.3, bunch * 0.7 + gap * 0.3)) } // longer: a pause
        let done = typed(at: t)
        oldFrom = done
        oldCount = chars.count
        chars = Array(text)
        let all = Double(chars.count) + Self.edge
        from = instantly ? all : min(done, Double(min(oldCount, chars.count)))
        start = t
        rate = max(24, (all - from) / bunch)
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
            .scaleEffect(1 + CGFloat(dictation.level) * 0.28)
            .animation(.easeOut(duration: 0.12), value: dictation.level)
    }
}
