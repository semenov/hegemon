import SwiftUI

/// What's being dictated, over the composer (the user asked: in the field it was hard to see).
/// Each reading from the Mac replaces the text at once, with no animation: words that came in one
/// by one and glided made every change Whisper makes look like jumping (the user). Stop puts the final text into the field; the cross drops it.
struct DictationPanel: View {
    let dictation: Dictation
    let onDiscard: () -> Void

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
                Text(dictation.heard.isEmpty ? "Speak…" : dictation.heard)
                    .font(.ui(20))
                    .foregroundStyle(dictation.heard.isEmpty ? Theme.faint : Theme.text)
                    .lineSpacing(3)
                    .contentTransition(.identity)
                    .frame(maxWidth: .infinity, alignment: .leading)
            }
            .padding(.vertical, 4)
            .fixedSize(horizontal: false, vertical: true)
            .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { old, h in
                textHeight = h
                lift = lift > 0 ? min(max(0, lift + h - old), overflow) : 0 // reading above: stay there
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
