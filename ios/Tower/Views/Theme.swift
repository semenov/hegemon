import SwiftUI

/// Night apron and tower lights: navy ground, slate instruments, one amber signal.
enum Theme {
    static let ground = Color(hex: 0x0D1320)
    static let surface = Color(hex: 0x161E2C)
    static let raised = Color(hex: 0x202A3B)
    static let line = Color.white.opacity(0.07)
    static let amber = Color(hex: 0xF4B23E)
    static let amberDeep = Color(hex: 0xC98A1E)
    static let text = Color(hex: 0xE8ECF2)
    static let muted = Color(hex: 0x7E8AA0)
    static let faint = Color(hex: 0x4E5A6E)
    static let green = Color(hex: 0x5BC98C)
    static let red = Color(hex: 0xEF6B6B)
    static let userBubble = Color(hex: 0x26324A)

    static let prose = Font.system(size: 17, weight: .regular)
    static let mono = Font.system(size: 13, design: .monospaced)
    static let monoSmall = Font.system(size: 12, design: .monospaced)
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
    enum Mode { case idle, working, waiting, offline }
    let mode: Mode
    var size: CGFloat = 9
    @State private var pulse = false
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    var body: some View {
        ZStack {
            if mode == .working && !reduceMotion {
                Circle()
                    .fill(Theme.amber.opacity(0.35))
                    .scaleEffect(pulse ? 2.4 : 1)
                    .opacity(pulse ? 0 : 1)
            }
            if mode == .waiting {
                Circle().strokeBorder(Theme.amber.opacity(0.55), lineWidth: 1.5)
                    .frame(width: size * 2, height: size * 2)
            }
            Circle()
                .fill(color)
                .shadow(color: mode == .idle || mode == .offline ? .clear : Theme.amber.opacity(0.8), radius: size * 0.6)
                .frame(width: size, height: size)
        }
        .frame(width: size * 2, height: size * 2)
        .onAppear { startPulse() }
        .onChange(of: mode) { startPulse() }
        .accessibilityLabel(label)
    }

    private var color: Color {
        switch mode {
        case .idle: Theme.faint
        case .working, .waiting: Theme.amber
        case .offline: Theme.red.opacity(0.7)
        }
    }

    private var label: String {
        switch mode {
        case .idle: "Idle"
        case .working: "Working"
        case .waiting: "Waiting for you"
        case .offline: "Offline"
        }
    }

    private func startPulse() {
        pulse = false
        guard mode == .working, !reduceMotion else { return }
        withAnimation(.easeOut(duration: 1.3).repeatForever(autoreverses: false)) { pulse = true }
    }

    static func mode(status: String, waiting: Bool) -> Mode {
        if waiting || status == "waiting" { return .waiting }
        return status == "idle" ? .idle : .working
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
        if s < 60 { return "now" }
        if s < 3600 { return "\(Int(s / 60))m" }
        if s < 86400 { return "\(Int(s / 3600))h" }
        let f = DateFormatter()
        f.dateFormat = s < 6 * 86400 ? "EEE" : "d MMM"
        return f.string(from: self)
    }
}

func formatDuration(_ ms: Int) -> String {
    let s = Double(ms) / 1000
    if s < 60 { return s < 10 ? String(format: "%.1fs", s) : "\(Int(s))s" }
    let m = Int(s) / 60
    return "\(m)m \(Int(s) % 60)s"
}
