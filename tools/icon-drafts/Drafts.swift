// Five icon directions for Hegemon, each to 1024 px, and a sheet comparing them.
import AppKit
import SwiftUI

extension Color {
    init(hex: UInt32, opacity: Double = 1) {
        self.init(.sRGB, red: Double(hex >> 16 & 0xFF) / 255, green: Double(hex >> 8 & 0xFF) / 255,
                  blue: Double(hex & 0xFF) / 255, opacity: opacity)
    }
}
let mint = Color(hex: 0x5CF2CF), violet = Color(hex: 0x9D8CFF), pink = Color(hex: 0xFF6BA8), ink = Color(hex: 0x111014)

struct Rand { var seed: UInt64
    mutating func next() -> Double { seed = seed &* 6364136223846793005 &+ 1442695040888963407; return Double(seed >> 11) / Double(1 << 53) } }

// 1. Mark: a bold flat monogram, black on mint. An H whose bar is a diamond.
struct V1: View {
    var body: some View {
        ZStack {
            LinearGradient(colors: [Color(hex: 0x6AF7D6), Color(hex: 0x3ED6B5)], startPoint: .top, endPoint: .bottom)
            RoundedRectangle(cornerRadius: 16).fill(ink).frame(width: 150, height: 560).position(x: 322, y: 512)
            RoundedRectangle(cornerRadius: 16).fill(ink).frame(width: 150, height: 560).position(x: 702, y: 512)
            Rectangle().fill(ink).frame(width: 230, height: 230).rotationEffect(.degrees(45)).position(x: 512, y: 512)
            // the diamond's facet of light
            Rectangle().fill(mint).frame(width: 74, height: 74).rotationEffect(.degrees(45)).position(x: 512, y: 512)
        }.frame(width: 1024, height: 1024)
    }
}

// 2. Planet: a ringed world in violet and pink, rim-lit in mint, on deep night.
struct V2: View {
    var body: some View {
        ZStack {
            RadialGradient(colors: [Color(hex: 0x2A1E4E), Color(hex: 0x0E0C18)], center: UnitPoint(x: 0.6, y: 0.35), startRadius: 0, endRadius: 760)
            Canvas { ctx, _ in
                var r = Rand(seed: 3)
                for _ in 0..<40 { let s = 2 + r.next() * 3
                    ctx.fill(Path(ellipseIn: CGRect(x: r.next() * 1024, y: r.next() * 1024, width: s, height: s)), with: .color(.white.opacity(0.3 + r.next() * 0.5))) }
            }
            ring(0.5, 1)
            ZStack {
                Circle().fill(LinearGradient(colors: [Color(hex: 0xFF8FBF), Color(hex: 0xB377F2), Color(hex: 0x5B44C8), Color(hex: 0x24184F)],
                                             startPoint: UnitPoint(x: 0.85, y: 0.1), endPoint: UnitPoint(x: 0.15, y: 0.95)))
                Circle().strokeBorder(AngularGradient(colors: [mint, mint.opacity(0), mint.opacity(0), mint], center: .center,
                                                      startAngle: .degrees(-120), endAngle: .degrees(240)), lineWidth: 10).blur(radius: 3)
            }
            .frame(width: 500, height: 500).position(x: 512, y: 512)
            ring(0, 0.5)
        }.frame(width: 1024, height: 1024)
    }
    func ring(_ a: CGFloat, _ b: CGFloat) -> some View {
        Ellipse().trim(from: a, to: b)
            .stroke(LinearGradient(colors: [.white, mint, violet.opacity(0.6)], startPoint: .leading, endPoint: .trailing), lineWidth: 18)
            .frame(width: 860, height: 200).rotationEffect(.degrees(-16)).position(x: 512, y: 512)
    }
}
extension V2 {
    // trim on the rotated ellipse needs the shape itself
}

// 3. Eye: the all-seeing eye of the hegemon, an aurora iris in a white almond, on graphite.
struct Almond: Shape {
    func path(in r: CGRect) -> Path {
        var p = Path()
        p.move(to: CGPoint(x: r.minX, y: r.midY))
        p.addQuadCurve(to: CGPoint(x: r.maxX, y: r.midY), control: CGPoint(x: r.midX, y: r.minY - r.height * 0.5))
        p.addQuadCurve(to: CGPoint(x: r.minX, y: r.midY), control: CGPoint(x: r.midX, y: r.maxY + r.height * 0.5))
        p.closeSubpath(); return p
    }
}
struct V3: View {
    var body: some View {
        ZStack {
            RadialGradient(colors: [Color(hex: 0x26222F), Color(hex: 0x111014)], center: .center, startRadius: 0, endRadius: 700)
            ZStack {
                Almond().fill(Color(hex: 0x0C0B10))
                Circle().fill(AngularGradient(colors: [mint, violet, pink, violet, mint], center: .center))
                    .frame(width: 330, height: 330)
                Circle().fill(RadialGradient(colors: [.clear, .black.opacity(0.45)], center: .center, startRadius: 90, endRadius: 165))
                    .frame(width: 330, height: 330)
                Circle().fill(Color(hex: 0x08070B)).frame(width: 130, height: 130)
                Circle().fill(.white).frame(width: 46, height: 46).offset(x: -62, y: -66)
                Almond().stroke(.white, lineWidth: 30)
            }
            .frame(width: 720, height: 400)
            .clipShape(Almond().inset(by: -15))
            .position(x: 512, y: 512)
        }.frame(width: 1024, height: 1024)
    }
}
extension Almond: InsettableShape { func inset(by a: CGFloat) -> some InsettableShape { InsetAlmond(a: a) } }
struct InsetAlmond: InsettableShape {
    var a: CGFloat
    func path(in r: CGRect) -> Path { Almond().path(in: r.insetBy(dx: a, dy: a)) }
    func inset(by x: CGFloat) -> InsetAlmond { InsetAlmond(a: a + x) }
}

// 4. Gem: a faceted jewel in mint, violet and pink, on near-black.
struct Poly: Shape {
    var pts: [CGPoint]
    func path(in r: CGRect) -> Path { var p = Path(); p.addLines(pts); p.closeSubpath(); return p }
}
struct V4: View {
    var body: some View {
        let t0 = CGPoint(x: 400, y: 292), tm = CGPoint(x: 512, y: 292), t1 = CGPoint(x: 624, y: 292)
        let g0 = CGPoint(x: 232, y: 440), g1 = CGPoint(x: 372, y: 440), g2 = CGPoint(x: 512, y: 440)
        let g3 = CGPoint(x: 652, y: 440), g4 = CGPoint(x: 792, y: 440), b = CGPoint(x: 512, y: 812)
        let facets: [([CGPoint], Color)] = [
            ([g0, t0, g1], Color(hex: 0x9BFBE6)),
            ([t0, tm, g2, g1], Color(hex: 0xD9FFF6)),
            ([tm, t1, g3, g2], Color(hex: 0xB9A9FF)),
            ([t1, g4, g3], Color(hex: 0x8C78F5)),
            ([g0, g1, b], Color(hex: 0x4FD9BC)),
            ([g1, g2, b], Color(hex: 0x7EEAD8)),
            ([g2, g3, b], Color(hex: 0x7B63EE)),
            ([g3, g4, b], Color(hex: 0xD8609F)),
        ]
        return ZStack {
            RadialGradient(colors: [Color(hex: 0x241C3C), Color(hex: 0x0C0B10)], center: UnitPoint(x: 0.5, y: 0.45), startRadius: 0, endRadius: 700)
            Ellipse().fill(violet.opacity(0.5)).frame(width: 560, height: 120).blur(radius: 60).position(x: 512, y: 860)
            ForEach(0..<facets.count, id: \.self) { i in
                Poly(pts: facets[i].0).fill(facets[i].1)
                Poly(pts: facets[i].0).stroke(Color(hex: 0x0C0B10, opacity: 0.25), style: StrokeStyle(lineWidth: 3, lineJoin: .round))
            }
            // a glint on the table
            Path { p in
                let c = CGPoint(x: 452, y: 330), s: CGFloat = 40
                p.move(to: CGPoint(x: c.x, y: c.y - s)); p.addQuadCurve(to: CGPoint(x: c.x + s, y: c.y), control: c)
                p.addQuadCurve(to: CGPoint(x: c.x, y: c.y + s), control: c); p.addQuadCurve(to: CGPoint(x: c.x - s, y: c.y), control: c)
                p.addQuadCurve(to: CGPoint(x: c.x, y: c.y - s), control: c)
            }.fill(.white)
        }.frame(width: 1024, height: 1024)
    }
}

// 5. Monolith: a black slab against a pink dusk, a mint edge of light, a star above (an homage to 2001).
struct V5: View {
    var body: some View {
        ZStack {
            LinearGradient(stops: [.init(color: Color(hex: 0x120F1C), location: 0), .init(color: Color(hex: 0x3A2466), location: 0.5),
                                   .init(color: Color(hex: 0xE0619C), location: 0.78), .init(color: Color(hex: 0xFFB08A), location: 0.86)],
                           startPoint: .top, endPoint: .bottom)
            Rectangle().fill(Color(hex: 0x0B0A0E)).frame(height: 150).position(x: 512, y: 1024 - 75)
            // the slab, and its lit edge
            Rectangle().fill(LinearGradient(colors: [Color(hex: 0x1A1822), Color(hex: 0x08070B)], startPoint: .leading, endPoint: .trailing))
                .frame(width: 230, height: 640).position(x: 512, y: 874 - 320)
            Rectangle().fill(LinearGradient(colors: [mint, mint.opacity(0.2)], startPoint: .top, endPoint: .bottom))
                .frame(width: 8, height: 640).position(x: 512 - 115, y: 874 - 320)
            Rectangle().fill(mint.opacity(0.8)).frame(width: 230, height: 5).position(x: 512, y: 874 - 640)
            // the star, aligned over it
            Circle().fill(mint.opacity(0.6)).frame(width: 120, height: 120).blur(radius: 26).position(x: 512, y: 150)
            Circle().fill(.white).frame(width: 34, height: 34).position(x: 512, y: 150)
        }.frame(width: 1024, height: 1024)
    }
}

@MainActor func save(_ v: some View, _ path: String, size: CGFloat? = nil) {
    let r = ImageRenderer(content: v); r.scale = 1
    let rep = NSBitmapImageRep(cgImage: r.cgImage!)
    try! rep.representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: path))
}

@MainActor func tile(_ v: some View, _ side: CGFloat) -> some View {
    v.scaleEffect(side / 1024).frame(width: side, height: side)
        .clipShape(RoundedRectangle(cornerRadius: side * 0.2237, style: .continuous))
}

struct Sheet: View {
    let all: [AnyView] = [AnyView(V1()), AnyView(V2()), AnyView(V3()), AnyView(V4()), AnyView(V5())]
    var body: some View {
        VStack(spacing: 40) {
            HStack(spacing: 40) {
                ForEach(0..<5) { i in
                    VStack(spacing: 18) {
                        tile(all[i], 300)
                        Text("\(i + 1)").font(.system(size: 44, weight: .semibold)).foregroundStyle(.white)
                    }
                }
            }
            HStack(spacing: 70) {
                ForEach(0..<5) { i in tile(all[i], 120).frame(width: 300) }
            }
        }
        .padding(60)
        .background(LinearGradient(colors: [Color(hex: 0x2A2740), Color(hex: 0x14131C)], startPoint: .topLeading, endPoint: .bottomTrailing))
    }
}

MainActor.assumeIsolated {
    save(V1(), "/tmp/icons/1.png"); save(V2(), "/tmp/icons/2.png"); save(V3(), "/tmp/icons/3.png")
    save(V4(), "/tmp/icons/4.png"); save(V5(), "/tmp/icons/5.png")
    save(Sheet(), "/tmp/icons/sheet.png")
    print("ok")
}
