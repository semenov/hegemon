import SwiftUI

// The app's look (Views/Theme.swift), as much as a widget needs of it.

enum Look {
    static let ground = Color(red: 0x16 / 255, green: 0x16 / 255, blue: 0x18 / 255)
    static let text = Color(red: 0xEC / 255, green: 0xEC / 255, blue: 0xEE / 255)
    static let muted = Color(red: 0x9A / 255, green: 0x9A / 255, blue: 0xA3 / 255)
    static let mint = Color(red: 0x5C / 255, green: 0xF2 / 255, blue: 0xCF / 255)
    static let violet = Color(red: 0x9D / 255, green: 0x8C / 255, blue: 1)
    static let pink = Color(red: 1, green: 0x6B / 255, blue: 0xA8 / 255)
}

extension Font {
    static func exo(_ size: CGFloat, _ w: Font.Weight = .regular) -> Font {
        .custom(w == .bold ? "Exo2-Bold" : w == .semibold ? "Exo2-SemiBold" : w == .medium ? "Exo2-Medium" : "Exo2-Regular", size: size)
    }
}

func tr(_ english: Phrase, _ russian: @autoclosure () -> String) -> String {
    switch GlanceBoard.tongue {
    case .english: english.text
    case .russian: russian()
    case let t: Wordbook.of(t).say(english, russian)
    }
}

private func many(_ n: Int, _ one: String, _ few: String, _ many: String) -> String {
    let d = n % 10, h = n % 100
    return "\(n) " + (h > 10 && h < 20 ? many : d == 1 ? one : d > 1 && d < 5 ? few : many)
}

enum Words {
    static func working(_ n: Int) -> String { tr(n == 1 ? "1 task at work" : "\(n) tasks at work", many(n, "задача идёт", "задачи идут", "задач идёт")) }
    static func waiting(_ n: Int) -> String { tr(n == 1 ? "1 waits for you" : "\(n) wait for you", many(n, "ждёт вас", "ждут вас", "ждут вас")) }
    static var answering: String { tr("Answering", "Отвечает") }
}

/// The app's sign in one color: the moon and its two tracks, cut by the square around them (tools/Icon.swift has the numbers).
struct Monogram: Shape {
    func path(in r: CGRect) -> Path {
        let side: CGFloat = 744, u = min(r.width, r.height) / side, moon: CGFloat = 262, gap: CGFloat = 56, near = gap / 2, halo = moon + gap, k = CGFloat(0.5).squareRoot()
        let box = CGPoint(x: r.midX - side / 2 * u, y: r.midY - side / 2 * u), c = CGPoint(x: box.x + 482 * u, y: box.y + moon * u)
        var p = Path(ellipseIn: CGRect(x: c.x - moon * u, y: c.y - moon * u, width: 2 * moon * u, height: 2 * moon * u))
        for upper in [true, false] {
            // `v` from the middle line of both, on this track's side: its edges are at `near` and `moon`
            func start(_ v: CGFloat) -> Angle { .radians(.pi * 3 / 4 + (upper ? 1 : -1) * asin(v / halo)) }
            func end(_ v: CGFloat) -> CGPoint { upper ? CGPoint(x: box.x, y: box.y + (side - v / k) * u) : CGPoint(x: box.x + v / k * u, y: box.y + side * u) }
            var t = Path()
            t.addArc(center: c, radius: halo * u, startAngle: start(near), endAngle: start(moon), clockwise: !upper)
            t.addLine(to: end(moon)); t.addLine(to: end(near)); t.closeSubpath()
            p.addPath(t)
        }
        return p
    }
}

/// A task at work: what, and what it's at.
struct WorkRow: View {
    let w: Glance.Work
    var lines = 1
    var body: some View {
        VStack(alignment: .leading, spacing: 1) {
            HStack(spacing: 5) {
                Circle().fill(Look.mint).frame(width: 6, height: 6)
                Text(w.title ?? w.project).font(.exo(14, .semibold)).foregroundStyle(Look.text).lineLimit(1)
            }
            (Text(w.title == nil ? "" : w.project).foregroundStyle(Look.violet) + Text(w.title == nil ? Words.answering : w.step.map { "  " + $0 } ?? "").foregroundStyle(Look.muted))
                .font(.exo(12)).lineLimit(lines).padding(.leading, 11)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

/// What waits for an answer.
struct AskRow: View {
    let a: Glance.Ask
    var lines = 1
    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 5) {
            Image(systemName: "questionmark.circle.fill").font(.system(size: 11)).foregroundStyle(Look.pink)
            (Text(a.project).foregroundStyle(Look.violet).font(.exo(13, .medium)) + Text("  " + a.text).foregroundStyle(Look.text).font(.exo(13))).lineLimit(lines)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}
