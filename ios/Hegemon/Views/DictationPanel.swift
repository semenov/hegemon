import SwiftUI

/// What's being dictated, over the composer (the user asked: in the field it was hard to see).
/// The words come in one by one, once two readings agree on them (`SteadyText`), and a corrected
/// word quietly fades into the new one. Stop puts the final text into the field; the cross drops it.
struct DictationPanel: View {
    let dictation: Dictation
    let onDiscard: () -> Void

    @State private var words = SpokenWords()
    @State private var textHeight: CGFloat = 0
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
            ZStack(alignment: .topLeading) {
                if words.shown.isEmpty {
                    Text("Speak…").font(.ui(20)).foregroundStyle(Theme.faint)
                        .transition(.opacity)
                }
                WordFlow(space: 5.5, line: 5) {
                    ForEach(words.shown) { WordView(text: $0.text, fresh: $0.fresh) }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
            }
            .padding(.vertical, 4)
            .fixedSize(horizontal: false, vertical: true)
            .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { old, h in
                withAnimation(SpokenWords.motion) {
                    textHeight = h
                    lift = lift > 0 ? min(max(0, lift + h - old), overflow) : 0 // reading above: stay there
                }
            }
            .offset(y: lift)
            .frame(height: min(max(textHeight, 32), Self.maxText), alignment: .bottom)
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
        .onChange(of: dictation.heard, initial: true) { words.update(dictation.heard) }
        .onDisappear { words.stop() }
    }
}

/// The words on the panel. Each keeps its identity from one version of the text to the next, so
/// only what really changed moves; new ones at the end are let out one by one, since the Mac
/// sends them in bunches.
@MainActor @Observable
final class SpokenWords {
    struct Word: Identifiable, Equatable {
        let id: Int
        var text: String
        /// Came in at the end, not as a correction in the middle.
        var fresh = false
    }

    static let motion = Animation.smooth(duration: 0.4)

    private(set) var shown: [Word] = []
    @ObservationIgnored private var waiting: [Word] = []
    @ObservationIgnored private var nextID = 0
    @ObservationIgnored private var drip: Task<Void, Never>?

    @ObservationIgnored private var steady = SteadyText()
    @ObservationIgnored private var settling: Task<Void, Never>?

    /// A new reading from the Mac; only what's steady gets to the screen (`SteadyText`).
    func update(_ text: String) {
        settling?.cancel()
        if steady.read(text.split(whereSeparator: \.isWhitespace).map(String.init), now: Date().timeIntervalSinceReferenceDate) {
            put(steady.shown)
        }
        settling = Task { [weak self] in
            try? await Task.sleep(for: .seconds(1.2))
            guard let self, !Task.isCancelled else { return }
            if self.steady.settle(now: Date().timeIntervalSinceReferenceDate) { self.put(self.steady.shown) }
        }
    }

    private func put(_ target: [String]) {
        let old = shown + waiting
        let now = Self.merge(old, target) {
            nextID += 1
            return nextID
        }
        // Up to the last word already on the screen (corrections in place) at once, the rest
        // one by one.
        let onScreen = Set(shown.map(\.id))
        let last = now.lastIndex { onScreen.contains($0.id) } ?? -1
        let count = max(last + 1, min(shown.count, now.count))
        let visible = Array(now.prefix(count))
        waiting = Array(now.dropFirst(count))
        if visible != shown { withAnimation(Self.motion) { shown = visible } }
        if drip == nil, !waiting.isEmpty {
            drip = Task { [weak self] in
                while let self, !Task.isCancelled, !self.waiting.isEmpty {
                    var w = self.waiting.removeFirst()
                    w.fresh = true
                    withAnimation(Self.motion) { self.shown.append(w) }
                    // The whole bunch in about the time to the next one.
                    let gap = min(0.09, max(0.02, 0.6 / Double(self.waiting.count + 1)))
                    try? await Task.sleep(for: .seconds(gap))
                }
                self?.drip = nil
            }
        }
    }

    func stop() { drip?.cancel(); settling?.cancel() }

    /// The new words, with the identities of the old ones they match. Case and punctuation
    /// don't count: Whisper changes them all the time, and the word is the same.
    static func merge(_ old: [Word], _ new: [String], id: () -> Int) -> [Word] {
        let diff = new.map(SteadyText.key).difference(from: old.map { SteadyText.key($0.text) })
        var removed = Set<Int>(), inserted = Set<Int>()
        for c in diff {
            switch c {
            case .remove(let i, _, _): removed.insert(i)
            case .insert(let i, _, _): inserted.insert(i)
            }
        }
        var kept = old.indices.filter { !removed.contains($0) }.makeIterator()
        return new.indices.map { i in
            if !inserted.contains(i), let k = kept.next() { return Word(id: old[k].id, text: new[i], fresh: old[k].fresh) }
            return Word(id: id(), text: new[i])
        }
    }
}

/// A new word comes up out of a blur; a corrected one only fades over the old. No color on
/// either: mint on a correction looked like an error being pointed out (the user).
private struct WordView: View {
    let text: String
    let fresh: Bool
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    var body: some View {
        Text(text)
            .font(.ui(20))
            .fixedSize() // never "м…" while its width catches up with a correction
            .foregroundStyle(Theme.text)
            .contentTransition(.interpolate)
            .transition(fresh && !reduceMotion
                ? .asymmetric(insertion: AnyTransition(.blurReplace(.downUp)), removal: .opacity)
                : .opacity)
    }
}

/// Words in lines, wrapping at the width; each is a view of its own, so it can move.
private struct WordFlow: Layout {
    var space: CGFloat
    var line: CGFloat

    struct Cache { var sizes: [CGSize] }
    func makeCache(subviews: Subviews) -> Cache { Cache(sizes: subviews.map { $0.sizeThatFits(.unspecified) }) }

    private func place(_ sizes: [CGSize], width: CGFloat) -> (points: [CGPoint], size: CGSize) {
        var points: [CGPoint] = []
        var x: CGFloat = 0, y: CGFloat = 0, row: CGFloat = 0, widest: CGFloat = 0
        for s in sizes {
            let w = min(s.width, width)
            if x > 0, x + w > width { x = 0; y += row + line; row = 0 }
            points.append(CGPoint(x: x, y: y))
            x += w + space
            row = max(row, s.height)
            widest = max(widest, x - space)
        }
        return (points, CGSize(width: widest, height: y + row))
    }

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout Cache) -> CGSize {
        place(cache.sizes, width: proposal.width ?? .infinity).size
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout Cache) {
        let points = place(cache.sizes, width: bounds.width).points
        for (i, v) in subviews.enumerated() {
            v.place(at: CGPoint(x: bounds.minX + points[i].x, y: bounds.minY + points[i].y),
                    proposal: ProposedViewSize(width: min(cache.sizes[i].width, bounds.width), height: cache.sizes[i].height))
        }
    }
}

/// Five bars that move with the voice.
private struct VoiceBars: View {
    let dictation: Dictation
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    var body: some View {
        TimelineView(.animation(minimumInterval: 1 / 60, paused: reduceMotion)) { ctx in
            let t = ctx.date.timeIntervalSinceReferenceDate
            HStack(spacing: 3) {
                ForEach(0..<5, id: \.self) { i in
                    let wave = 0.6 + 0.4 * sin(t * (6 + Double(i) * 1.3) + Double(i) * 1.7)
                    let shape = [0.55, 0.85, 1, 0.8, 0.5][i]
                    Capsule()
                        .frame(width: 3, height: 4 + 16 * CGFloat(dictation.level) * shape * wave)
                }
            }
            .animation(.easeOut(duration: 0.12), value: dictation.level)
        }
        .foregroundStyle(Theme.aurora)
        .frame(width: 27, height: 20)
        .accessibilityHidden(true)
    }
}
