import SwiftUI

/// Dark graphite, lit by an aurora: mint for what is alive, violet in its glow, pink for
/// what needs you.
enum Theme {
    static let ground = Color(hex: 0x161618)
    static let surface = Color(hex: 0x212125)
    /// The Mac's chat list sidebar: a step lighter than the ground, with a line at its edge.
    static let sidebar = Color(hex: 0x1C1C1F)
    static let raised = Color(hex: 0x2C2C31)
    static let line = Color.white.opacity(0.08)
    static let accent = Color(hex: 0x5CF2CF)
    static let violet = Color(hex: 0x9D8CFF)
    static let attention = Color(hex: 0xFF6BA8)
    static let link = Color(hex: 0x79B8FF)
    static let codeText = Color(hex: 0xC9B8FF)
    static let codeBg = Color(hex: 0x0F0F11)
    static let text = Color(hex: 0xECECEE)
    static let muted = Color(hex: 0x8B8B93)
    static let faint = Color(hex: 0x5E5E66)
    static let green = Color(hex: 0x4ADE9A)
    static let red = Color(hex: 0xFF5C6C)
    static let yellow = Color(hex: 0xFFD166)
    static let userBubble = Color(hex: 0x2E2E34)
    static let aurora = LinearGradient(colors: [accent, violet], startPoint: .topLeading, endPoint: .bottomTrailing)

    static let prose = Font.ui(17)
    static let mono = Font.code(13)
    static let monoSmall = Font.code(12)
}

/// Exo 2 for everything, JetBrains Mono for code (both SIL OFL, in Fonts/).
enum Fonts {
    /// One knob for all text sizes. The Mac draws the app at 77%, so its text is set a bit larger.
    #if targetEnvironment(macCatalyst)
    static let scale: CGFloat = 1.25
    #else
    static let scale: CGFloat = 1.12
    #endif

    /// How much larger than usual the phone's settings ask the text to be; 1 at the usual size. `Font.ui` grows by itself, a `UIFont` by this.
    /// A view that reads it, through any font here too, is drawn again when it changes.
    static var grow: CGFloat { TypeSize.shared.grow }
    /// What a size is multiplied by. Also for the measures that go with the letters.
    static var k: CGFloat { scale * grow }
    /// The largest size the app takes: beyond it a line of an answer has two words. The root view holds `Font.ui` to the same.
    static let largest = DynamicTypeSize.accessibility3
    /// Code that isn't wrapped (or is a file) stops earlier: a line has to have more than a word on the screen.
    static let largestCode = DynamicTypeSize.accessibility1
    static func block(_ size: CGFloat) -> UIFont { code(size * min(1, TypeSize.most(largestCode) / grow)) }
    /// Rows of buttons of a set height (the composer, the list's bar) stop before that: they'd come out of their shapes.
    static let largestControls = DynamicTypeSize.xxxLarge
    static func control(_ size: CGFloat, _ w: UIFont.Weight = .regular) -> UIFont { ui(size * min(1, TypeSize.most(largestControls) / grow), w) }
    /// The same for measuring a width: through the system's metrics, as `Font.ui` is drawn. Without them a name comes out a point
    /// narrower at the usual size; its line's height is another than `control`'s, so not for heights.
    static func controlWidth(_ size: CGFloat, _ w: UIFont.Weight = .regular) -> UIFont {
        guard grow == 1 else { return control(size, w) }
        return UIFontMetrics.default.scaledFont(for: ui(size, w), compatibleWith: UITraitCollection(preferredContentSizeCategory: .large))
    }

    static func name(_ w: Font.Weight) -> String {
        switch w {
        case .medium: "Exo2-Medium"
        case .semibold: "Exo2-SemiBold"
        case .bold, .heavy, .black: "Exo2-Bold"
        default: "Exo2-Regular"
        }
    }
    static func ui(_ size: CGFloat, _ w: UIFont.Weight = .regular) -> UIFont {
        let n = w == .medium ? "Exo2-Medium" : w == .semibold ? "Exo2-SemiBold" : w == .bold ? "Exo2-Bold" : "Exo2-Regular"
        return UIFont(name: n, size: size * k) ?? .systemFont(ofSize: size * k, weight: w)
    }
    static func italic(_ size: CGFloat) -> UIFont { UIFont(name: "Exo2-Italic", size: size * k) ?? .italicSystemFont(ofSize: size * k) }
    static func code(_ size: CGFloat) -> UIFont { UIFont(name: "JetBrainsMono-Regular", size: size * k) ?? .monospacedSystemFont(ofSize: size * k, weight: .regular) }
}

/// The text size of the phone's settings, for what's drawn by UIKit (`Fonts.grow`). The app sets it (`TypeSize.follow`), an extension leaves it at 1.
@Observable final class TypeSize {
    nonisolated(unsafe) static let shared = TypeSize()
    private(set) var grow: CGFloat = 1

    func set(_ size: UIContentSizeCategory) {
        set(times: min(Self.times(size), Self.most(Fonts.largest)))
    }
    func set(times new: CGFloat) { if new != grow { grow = new } }

    static func most(_ size: DynamicTypeSize) -> CGFloat { limits[size] ?? times(UIContentSizeCategory(size)) }
    private static let limits = Dictionary(uniqueKeysWithValues: [Fonts.largest, Fonts.largestCode, Fonts.largestControls].map { ($0, times(UIContentSizeCategory($0))) })
    /// As `Font.custom` grows: with the system's body text.
    private static func times(_ size: UIContentSizeCategory) -> CGFloat {
        UIFontMetrics(forTextStyle: .body).scaledValue(for: 17, compatibleWith: UITraitCollection(preferredContentSizeCategory: size)) / 17
    }
}

extension Font {
    static func ui(_ size: CGFloat, _ weight: Font.Weight = .regular) -> Font { .custom(Fonts.name(weight), size: size * Fonts.scale) }
    static func code(_ size: CGFloat, _ weight: Font.Weight = .regular) -> Font {
        .custom(weight == .regular ? "JetBrainsMono-Regular" : "JetBrainsMono-Medium", size: size * Fonts.scale)
    }
}

extension Color {
    init(hex: UInt32, alpha: Double = 1) {
        self.init(.sRGB, red: Double((hex >> 16) & 0xFF) / 255, green: Double((hex >> 8) & 0xFF) / 255,
                  blue: Double(hex & 0xFF) / 255, opacity: alpha)
    }
}

/// The tower light: pulses while Claude works, burns steady with a ring when it needs you,
/// dims when idle.
struct Beacon: View {
    enum Mode { case idle, working, waiting, unread, offline }
    let mode: Mode
    var size: CGFloat = 9
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    var body: some View {
        ZStack {
            if mode == .working && !reduceMotion {
                Pulse()
            }
            if mode == .waiting {
                Circle().strokeBorder(Theme.attention.opacity(0.6), lineWidth: 1.5)
                    .frame(width: size * 2, height: size * 2)
            }
            Circle()
                .fill(color)
                .shadow(color: mode == .idle || mode == .offline ? .clear : (mode == .waiting ? Theme.attention : Theme.accent).opacity(0.85), radius: size * 0.7)
                .frame(width: size, height: size)
        }
        .frame(width: size * 2, height: size * 2)
        .accessibilityLabel(label)
    }

    private var color: Color {
        switch mode {
        case .idle: Theme.faint
        case .working, .unread: Theme.accent
        case .waiting: Theme.attention
        case .offline: Theme.red.opacity(0.7)
        }
    }

    private var label: String {
        switch mode {
        case .idle: tr("Idle", "Не занят")
        case .working: tr("Working", "Работает")
        case .waiting: tr("Waiting for you", "Ждёт вас")
        case .unread: tr("New answer", "Новый ответ")
        case .offline: tr("Offline", "Не в сети")
        }
    }

    static func mode(status: String, waiting: Bool, unread: Bool = false) -> Mode {
        if waiting || status == "waiting" { return .waiting }
        if status == "idle" { return unread ? .unread : .idle }
        return .working
    }
}

/// The glow that goes out from a working beacon. The system's animation, not SwiftUI's: drawn by SwiftUI it took the app through each
/// frame of the screen, 4% of a processor for as long as anything was at work (docs/speed.md).
private struct Pulse: UIViewRepresentable {
    func makeUIView(context: Context) -> PulseView { PulseView() }
    func updateUIView(_ v: PulseView, context: Context) {}
    func sizeThatFits(_ size: ProposedViewSize, uiView: PulseView, context: Context) -> CGSize? { size.replacingUnspecifiedDimensions() }
}

private final class PulseView: UIView {
    private static let period = 1.3
    private let ring = CALayer()

    override init(frame: CGRect) {
        super.init(frame: frame)
        isUserInteractionEnabled = false
        ring.backgroundColor = UIColor(Theme.violet.opacity(0.4)).cgColor
        ring.opacity = 0
        layer.addSublayer(ring)
    }
    required init?(coder: NSCoder) { fatalError() }

    override func layoutSubviews() {
        super.layoutSubviews()
        CATransaction.begin()
        CATransaction.setDisableActions(true)
        ring.bounds = CGRect(origin: .zero, size: bounds.size)
        ring.position = CGPoint(x: bounds.midX, y: bounds.midY)
        ring.cornerRadius = min(bounds.width, bounds.height) / 2
        CATransaction.commit()
    }

    /// A row that scrolls away and back begins anew, at the clock's place: all beacons pulse together.
    override func didMoveToWindow() {
        super.didMoveToWindow()
        ring.removeAllAnimations()
        guard window != nil else { return }
        let grow = CABasicAnimation(keyPath: "transform.scale"), fade = CABasicAnimation(keyPath: "opacity"), both = CAAnimationGroup()
        (grow.fromValue, grow.toValue) = (1, 2.4)
        (fade.fromValue, fade.toValue) = (1, 0)
        both.animations = [grow, fade]
        both.duration = Self.period
        both.repeatCount = .infinity
        both.timingFunction = CAMediaTimingFunction(name: .easeOut)
        both.beginTime = ring.convertTime(CACurrentMediaTime(), from: nil) - Date.timeIntervalSinceReferenceDate.truncatingRemainder(dividingBy: Self.period)
        both.preferredFrameRateRange = CAFrameRateRange(minimum: 20, maximum: 60, preferred: 30)
        both.isRemovedOnCompletion = false // the app in the background and back
        ring.add(both, forKey: "pulse")
    }
}

/// A moving highlight over text, for "Thinking".
struct Shimmer: ViewModifier {
    var active: Bool
    @State private var phase: CGFloat = -1
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    func body(content: Content) -> some View {
        if active && !reduceMotion {
            content
                .overlay {
                    GeometryReader { g in
                        LinearGradient(colors: [.clear, Theme.text.opacity(0.9), .clear], startPoint: .leading, endPoint: .trailing)
                            .frame(width: g.size.width * 0.6)
                            .offset(x: phase * g.size.width * 1.6)
                    }
                    .mask(content)
                }
                .onAppear {
                    withAnimation(.linear(duration: 1.6).repeatForever(autoreverses: false)) { phase = 1 }
                }
        } else {
            content
        }
    }
}

extension View {
    func shimmer(_ active: Bool) -> some View { modifier(Shimmer(active: active)) }
}

extension Date {
    /// "now", "4m", "2h", "Tue", "3 Dec"
    var short: String {
        let s = -timeIntervalSinceNow
        if s < 60 { return tr("now", "сейчас") }
        if s < 3600 { return tr("\(Int(s / 60))m", "\(Int(s / 60)) мин") }
        if s < 86400 { return tr("\(Int(s / 3600))h", "\(Int(s / 3600)) ч") }
        return Language.shared.dates(s < 6 * 86400 ? "EEE" : "dMMM").string(from: self)
    }
}

func formatDuration(_ ms: Int) -> String {
    let s = Double(ms) / 1000
    if s < 60 { return tr("\(s < 10 ? Language.shared.decimal(String(format: "%.1f", s)) : String(Int(s)))s", "\(s < 10 ? Language.shared.decimal(String(format: "%.1f", s)) : String(Int(s))) с") }
    let m = Int(s) / 60
    return tr("\(m)m \(Int(s) % 60)s", "\(m) мин \(Int(s) % 60) с")
}
