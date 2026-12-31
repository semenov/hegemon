// The game on the wrist: the streets from above, the runner, how much of the city is taken (tools/film/city/build.sh).
import SwiftUI

@main struct CityWatch: App { var body: some Scene { WindowGroup { Run() } } }

struct Run: View {
    let mint = Color(red: 0.36, green: 0.95, blue: 0.81), pink = Color(red: 1, green: 0.33, blue: 0.63), n = 7
    // The run: corner after corner of a loop, then the next loop. A loop that's closed takes the blocks inside.
    let loops: [[(Int, Int)]] = [[(2, 5), (4, 5), (4, 3), (2, 3), (2, 5)], [(2, 5), (2, 6), (6, 6), (6, 4), (4, 4), (4, 5), (2, 5)], [(2, 5), (1, 5), (1, 1), (4, 1), (4, 3), (2, 3), (2, 5)]]
    @State private var began = Date()

    var body: some View {
        TimelineView(.animation) { t in
            let s = max(0, t.date.timeIntervalSince(began) - 0.6) * 4.2, r = run(s)
            ZStack(alignment: .bottom) {
                Canvas { g, size in draw(&g, size, r, t.date.timeIntervalSince(began)) }.ignoresSafeArea()
                HStack(alignment: .lastTextBaseline) {
                    Text("\(4 + r.taken.count * 2)%").font(.system(size: 44, weight: .black, design: .rounded)).foregroundStyle(mint).contentTransition(.numericText())
                    Spacer()
                    Text("мой район").font(.system(size: 15, weight: .bold, design: .rounded)).foregroundStyle(.white.opacity(0.8))
                }.padding(.horizontal, 6)
            }
        }
    }

    func run(_ s: Double) -> (at: CGPoint, way: [CGPoint], taken: Set<Int>) {
        var left = s, taken = Set<Int>()
        for l in loops {
            var way = [CGPoint(x: l[0].0, y: l[0].1)]
            for i in 1..<l.count {
                let a = l[i - 1], b = l[i], d = Double(abs(a.0 - b.0) + abs(a.1 - b.1))
                if left < d { let k = left / d, p = CGPoint(x: Double(a.0) + Double(b.0 - a.0) * k, y: Double(a.1) + Double(b.1 - a.1) * k); return (p, way + [p], taken) }
                left -= d; way.append(CGPoint(x: b.0, y: b.1))
            }
            for y in 0..<n { for x in 0..<n where inside(l, Double(x) + 0.5, Double(y) + 0.5) { taken.insert(y * n + x) } }
        }
        return (CGPoint(x: 2, y: 5), [], taken)
    }
    func inside(_ l: [(Int, Int)], _ x: Double, _ y: Double) -> Bool {
        var odd = false
        for i in 1..<l.count where l[i].0 == l[i - 1].0 && Double(l[i].0) > x && (Double(l[i].1) > y) != (Double(l[i - 1].1) > y) { odd.toggle() }
        return odd
    }

    func draw(_ g: inout GraphicsContext, _ size: CGSize, _ r: (at: CGPoint, way: [CGPoint], taken: Set<Int>), _ now: Double) {
        let k = size.width / 6.6, o = CGPoint(x: size.width / 2 - 3.6 * k, y: size.height * 0.13 - k)
        func p(_ q: CGPoint) -> CGPoint { CGPoint(x: o.x + q.x * k, y: o.y + q.y * k) }
        for y in -1...(n + 1) { for x in -1...n {
            let mine = r.taken.contains(y * n + x) && x >= 0 && x < n, theirs = x >= 5 && y <= 2
            let b = Path(roundedRect: CGRect(x: o.x + (Double(x) + 0.09) * k, y: o.y + (Double(y) + 0.09) * k, width: k * 0.82, height: k * 0.82), cornerRadius: 4)
            g.fill(b, with: .color(mine ? mint.opacity(0.75) : theirs ? pink.opacity(0.6) : Color(red: 0.12, green: 0.12, blue: 0.2)))
        } }
        var way = Path(); way.addLines(r.way.map(p))
        g.stroke(way, with: .color(mint.opacity(0.35)), style: .init(lineWidth: 11, lineCap: .round, lineJoin: .round))
        g.stroke(way, with: .color(.white), style: .init(lineWidth: 3.5, lineCap: .round, lineJoin: .round))
        let c = p(r.at), big = 15 + 4 * sin(now * 8)
        g.fill(Path(ellipseIn: CGRect(x: c.x - big, y: c.y - big, width: 2 * big, height: 2 * big)), with: .color(mint.opacity(0.4)))
        g.fill(Path(ellipseIn: CGRect(x: c.x - 7, y: c.y - 7, width: 14, height: 14)), with: .color(.white))
        let low = CGRect(x: 0, y: size.height * 0.62, width: size.width, height: size.height * 0.38)
        g.fill(Path(low), with: .linearGradient(Gradient(colors: [.clear, .black.opacity(0.9), .black]), startPoint: CGPoint(x: 0, y: low.minY), endPoint: CGPoint(x: 0, y: size.height * 0.88)))
    }
}
