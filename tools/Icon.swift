// Renders the 1024x1024 app icon, staged like a product shot: an H of two glass capsule columns in
// the app's mint-to-violet, the bar a beam of white-mint light (the beacon) with a lens flare, the
// H standing on a dark glossy floor that reflects it. Graphite, a vignette, a little grain.
// Run: swift tools/Icon.swift <out.png>
import AppKit
import SwiftUI

extension Color {
    init(hex: UInt32, opacity: Double = 1) {
        self.init(.sRGB, red: Double(hex >> 16 & 0xFF) / 255, green: Double(hex >> 8 & 0xFF) / 255,
                  blue: Double(hex & 0xFF) / 255, opacity: opacity)
    }
}

let mint = Color(hex: 0x5CF2CF)
let colW: CGFloat = 140, colH: CGFloat = 560, gap: CGFloat = 196
let midY: CGFloat = 462          // the columns' centre and the beam
let floorY: CGFloat = midY + colH / 2 + 6

/// One column: a capsule of tinted glass, lit from the upper left, the beam's light on its inner face.
struct Column: View {
    var beamOnRight: Bool
    var body: some View {
        ZStack {
            Capsule().fill(LinearGradient(colors: [Color(hex: 0x8CFCE3), Color(hex: 0x86A8FF), Color(hex: 0x8A72FF)],
                                          startPoint: .top, endPoint: .bottom))
            // roundness
            Capsule().fill(LinearGradient(stops: [
                .init(color: .white.opacity(0.34), location: 0),
                .init(color: .white.opacity(0.0), location: 0.34),
                .init(color: .clear, location: 0.55),
                .init(color: Color(hex: 0x160D40, opacity: 0.45), location: 1),
            ], startPoint: .leading, endPoint: .trailing))
            // depth toward the foot
            Capsule().fill(LinearGradient(colors: [.clear, Color(hex: 0x1B0F55, opacity: 0.28)],
                                          startPoint: UnitPoint(x: 0.5, y: 0.55), endPoint: .bottom))
            // specular stripe
            Capsule().fill(.white.opacity(0.5)).frame(width: 10).blur(radius: 5)
                .padding(.vertical, 64).offset(x: -38)
            // the beam's light on the face it touches
            Ellipse().fill(Color(hex: 0xE2FFF7)).frame(width: 64, height: 240).blur(radius: 24)
                .opacity(0.8).offset(x: beamOnRight ? 72 : -72)
            // a rim of light, brightest at the top
            Capsule().strokeBorder(LinearGradient(colors: [.white.opacity(0.75), .white.opacity(0.08), .white.opacity(0.22)],
                                                  startPoint: .topLeading, endPoint: .bottomTrailing), lineWidth: 2.5)
        }
        .clipShape(Capsule())
        .frame(width: colW, height: colH)
    }
}

/// The H with its beam, drawn about its own centre.
struct Mark: View {
    var body: some View {
        ZStack {
            HStack(spacing: gap) { Column(beamOnRight: true); Column(beamOnRight: false) }
            Capsule().fill(mint).frame(width: gap + 30, height: 44).blur(radius: 22)
            Capsule().fill(LinearGradient(colors: [Color(hex: 0xC6FFF2), .white, Color(hex: 0xDCD4FF)],
                                          startPoint: .leading, endPoint: .trailing))
                .frame(width: gap + 6, height: 20).shadow(color: mint, radius: 12)
        }
        .frame(width: 1024, height: colH)
    }
}

/// Fine grain, the same every run.
struct Grain: View {
    var body: some View {
        Canvas { ctx, size in
            var seed: UInt64 = 0x9E3779B97F4A7C15
            func next() -> Double { seed = seed &* 6364136223846793005 &+ 1442695040888963407; return Double(seed >> 11) / Double(1 << 53) }
            for _ in 0..<60000 {
                let r = CGRect(x: next() * size.width, y: next() * size.height, width: 1.4, height: 1.4)
                ctx.fill(Path(r), with: .color(.white.opacity(next() * 0.05)))
            }
        }
    }
}

struct Icon: View {
    var body: some View {
        ZStack {
            // graphite, lit from above, falling off at the edges
            RadialGradient(colors: [Color(hex: 0x2B2A34), Color(hex: 0x17171B), Color(hex: 0x0C0C0E)],
                           center: UnitPoint(x: 0.5, y: 0.3), startRadius: 0, endRadius: 760)
            // the beam's light in the air
            Ellipse().fill(mint.opacity(0.2)).frame(width: 700, height: 300).blur(radius: 80).position(x: 512, y: midY)
            // the floor: a slightly lighter, glossy plane
            Rectangle().fill(LinearGradient(colors: [Color(hex: 0x18171D), Color(hex: 0x0A0A0C)], startPoint: .top, endPoint: .bottom))
                .frame(height: 1024 - floorY).position(x: 512, y: floorY + (1024 - floorY) / 2)
            // the reflection, fading into the floor
            Mark().scaleEffect(x: 1, y: -1)
                .mask(LinearGradient(stops: [.init(color: .white.opacity(0.4), location: 0), .init(color: .clear, location: 0.5)],
                                     startPoint: .top, endPoint: .bottom))
                .blur(radius: 2.5)
                .position(x: 512, y: floorY + colH / 2 + 4)
            // the horizon: a hairline of light where the floor begins
            Rectangle().fill(LinearGradient(colors: [.clear, .white.opacity(0.1), .clear], startPoint: .leading, endPoint: .trailing))
                .frame(height: 1.5).position(x: 512, y: floorY)
            // contact shadows
            ForEach([-(gap + colW) / 2, (gap + colW) / 2], id: \.self) { dx in
                Ellipse().fill(.black.opacity(0.6)).frame(width: colW + 30, height: 22).blur(radius: 10)
                    .position(x: 512 + dx, y: floorY)
            }
            Mark().position(x: 512, y: midY)
            // the lens flare through the beam, and its glint
            Capsule().fill(LinearGradient(stops: [.init(color: .clear, location: 0), .init(color: Color(hex: 0xBFFFF0, opacity: 0.55), location: 0.5),
                                                  .init(color: .clear, location: 1)], startPoint: .leading, endPoint: .trailing))
                .frame(width: 1000, height: 3).position(x: 512, y: midY).blendMode(.screen)
            Circle().fill(.white).frame(width: 18, height: 18).blur(radius: 4).position(x: 512, y: midY)
            Grain().blendMode(.screen)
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
