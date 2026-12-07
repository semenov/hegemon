// Renders the 1024x1024 app icon in the manner of a 1970s science-fiction paperback: flat colour,
// a striped setting sun in pink and violet, the citadel's needle (Hegemon's seat) black against it
// with the mint beacon on top, stars, the decade's three-colour stripes along the horizon, grain.
// Run: swift tools/Icon.swift <out.png>
import AppKit
import SwiftUI

extension Color {
    init(hex: UInt32, opacity: Double = 1) {
        self.init(.sRGB, red: Double(hex >> 16 & 0xFF) / 255, green: Double(hex >> 8 & 0xFF) / 255,
                  blue: Double(hex & 0xFF) / 255, opacity: opacity)
    }
}

let mint = Color(hex: 0x5CF2CF), violet = Color(hex: 0x9D8CFF), pink = Color(hex: 0xFF6BA8)
let ink = Color(hex: 0x111014)
let horizon: CGFloat = 742

/// Deterministic random numbers, so every run draws the same stars and grain.
struct Rand {
    var seed: UInt64
    mutating func next() -> Double {
        seed = seed &* 6364136223846793005 &+ 1442695040888963407
        return Double(seed >> 11) / Double(1 << 53)
    }
}

/// The sun, cut by dark slits that widen toward the horizon.
struct Sun: View {
    var body: some View {
        let d: CGFloat = 600
        ZStack {
            Circle().fill(LinearGradient(colors: [Color(hex: 0xFFB0C8), pink, Color(hex: 0xB070F0), violet],
                                         startPoint: .top, endPoint: .bottom))
            ForEach(0..<7) { i in
                let y = 0.36 * d + CGFloat(i) * 34 + CGFloat(i * i) * 2
                Rectangle().fill(Color(hex: 0x1E1830)).frame(width: d, height: 4 + CGFloat(i) * 4)
                    .position(x: d / 2, y: y)
            }
        }
        .frame(width: d, height: d)
        .clipShape(Circle())
    }
}

/// The citadel: a needle with a ringed deck, flaring at the foot.
struct Needle: Shape {
    func path(in r: CGRect) -> Path {
        var p = Path()
        let cx: CGFloat = 512
        // shaft, flaring into the ground
        p.move(to: CGPoint(x: cx - 18, y: 330))
        p.addLine(to: CGPoint(x: cx + 18, y: 330))
        p.addCurve(to: CGPoint(x: cx + 120, y: horizon), control1: CGPoint(x: cx + 22, y: 560),
                   control2: CGPoint(x: cx + 40, y: 700))
        p.addLine(to: CGPoint(x: cx - 120, y: horizon))
        p.addCurve(to: CGPoint(x: cx - 18, y: 330), control1: CGPoint(x: cx - 40, y: 700),
                   control2: CGPoint(x: cx - 22, y: 560))
        p.closeSubpath()
        // the deck: a lens, wide and thin
        p.addEllipse(in: CGRect(x: cx - 150, y: 318, width: 300, height: 54))
        p.addEllipse(in: CGRect(x: cx - 70, y: 286, width: 140, height: 60))
        // mast
        p.addRect(CGRect(x: cx - 5, y: 196, width: 10, height: 100))
        return p
    }
}

struct Icon: View {
    var body: some View {
        ZStack {
            // night sky, warming to violet at the horizon
            LinearGradient(stops: [.init(color: Color(hex: 0x141318), location: 0),
                                   .init(color: Color(hex: 0x1F1A33), location: 0.5),
                                   .init(color: Color(hex: 0x3A2A5E), location: 0.72)],
                           startPoint: .top, endPoint: .bottom)
            Canvas { ctx, _ in
                var r = Rand(seed: 7)
                for _ in 0..<90 {
                    let x = r.next() * 1024, y = r.next() * 600, s = 1.5 + r.next() * 3.5
                    ctx.fill(Path(ellipseIn: CGRect(x: x, y: y, width: s, height: s)), with: .color(.white.opacity(0.35 + r.next() * 0.5)))
                }
                // a few four-pointed stars
                for (x, y, s) in [(170.0, 170.0, 26.0), (860.0, 120.0, 20.0), (800.0, 330.0, 14.0), (120.0, 420.0, 12.0)] {
                    var p = Path()
                    p.move(to: CGPoint(x: x, y: y - s)); p.addQuadCurve(to: CGPoint(x: x + s, y: y), control: CGPoint(x: x, y: y))
                    p.addQuadCurve(to: CGPoint(x: x, y: y + s), control: CGPoint(x: x, y: y))
                    p.addQuadCurve(to: CGPoint(x: x - s, y: y), control: CGPoint(x: x, y: y))
                    p.addQuadCurve(to: CGPoint(x: x, y: y - s), control: CGPoint(x: x, y: y))
                    ctx.fill(p, with: .color(Color(hex: 0xEFFFFA)))
                }
            }
            Sun().position(x: 512, y: horizon - 110)
            // ground
            Rectangle().fill(ink).frame(height: 1024 - horizon).position(x: 512, y: horizon + (1024 - horizon) / 2)
            // the decade's stripes, along the horizon
            VStack(spacing: 10) {
                Rectangle().fill(pink).frame(height: 16)
                Rectangle().fill(violet).frame(height: 16)
                Rectangle().fill(mint).frame(height: 16)
            }
            .position(x: 512, y: horizon + (1024 - horizon) / 2)
            Needle().fill(ink)
            // the beacon
            Circle().fill(mint.opacity(0.55)).frame(width: 110, height: 110).blur(radius: 22).position(x: 512, y: 192)
            Circle().fill(Color(hex: 0xE8FFF9)).frame(width: 30, height: 30).position(x: 512, y: 192)
            // print grain
            Canvas { ctx, size in
                var r = Rand(seed: 42)
                for _ in 0..<70000 {
                    let rect = CGRect(x: r.next() * size.width, y: r.next() * size.height, width: 1.5, height: 1.5)
                    ctx.fill(Path(rect), with: .color((r.next() > 0.5 ? Color.white : Color.black).opacity(r.next() * 0.08)))
                }
            }
        }
        .frame(width: 1024, height: 1024)
        .clipped()
    }
}

let out = CommandLine.arguments.dropFirst().first ?? "icon.png"
MainActor.assumeIsolated {
    let r = ImageRenderer(content: Icon())
    r.scale = 1
    guard let cg = r.cgImage else { fatalError("render failed") }
    let rep = NSBitmapImageRep(cgImage: cg)
    try! rep.representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: out))
    print("wrote", out)
}
