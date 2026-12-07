// Renders the 1024x1024 app icon: Hegemon's sigil on graphite. An H of two spires and a central
// spike (three points, a crown), in the app's mint-to-violet aurora, the mint beacon on top.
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
let violet = Color(hex: 0x9D8CFF)
let pink = Color(hex: 0xFF6BA8)

/// The shaded halves of the faces, cut like a gem: the right half of each spire and of the spike.
struct Facets: Shape {
    func path(in r: CGRect) -> Path {
        var p = Path()
        for (x0, x1) in [(272.0, 392.0), (632.0, 752.0)] {
            let mid = (x0 + x1) / 2
            p.move(to: CGPoint(x: mid, y: 236))
            p.addLine(to: CGPoint(x: x1, y: 340))
            p.addLine(to: CGPoint(x: x1, y: 772))
            p.addLine(to: CGPoint(x: mid, y: 772))
            p.closeSubpath()
        }
        p.move(to: CGPoint(x: 512, y: 318))
        p.addLine(to: CGPoint(x: 566, y: 522))
        p.addLine(to: CGPoint(x: 512, y: 522))
        p.closeSubpath()
        // the underside of the bar
        p.addRect(CGRect(x: 392, y: 568, width: 240, height: 32))
        return p
    }
}

/// The sigil: two spires joined by a bar, a spike rising from the bar's middle.
struct Sigil: Shape {
    func path(in r: CGRect) -> Path {
        var p = Path()
        func spire(_ x0: CGFloat, _ x1: CGFloat) {
            let mid = (x0 + x1) / 2
            p.move(to: CGPoint(x: x0, y: 772))
            p.addLine(to: CGPoint(x: x0, y: 340))
            p.addLine(to: CGPoint(x: mid, y: 236))
            p.addLine(to: CGPoint(x: x1, y: 340))
            p.addLine(to: CGPoint(x: x1, y: 772))
            p.closeSubpath()
        }
        spire(272, 392)
        spire(632, 752)
        // the bar, and the spike standing on it
        p.move(to: CGPoint(x: 392, y: 600))
        p.addLine(to: CGPoint(x: 392, y: 522))
        p.addLine(to: CGPoint(x: 458, y: 522))
        p.addLine(to: CGPoint(x: 512, y: 318))
        p.addLine(to: CGPoint(x: 566, y: 522))
        p.addLine(to: CGPoint(x: 632, y: 522))
        p.addLine(to: CGPoint(x: 632, y: 600))
        p.closeSubpath()
        return p
    }
}

struct Icon: View {
    var body: some View {
        ZStack {
            Color(hex: 0x161618)
            // the aurora's glow behind the sigil: violet above, a breath of pink below
            RadialGradient(colors: [violet.opacity(0.42), violet.opacity(0)], center: UnitPoint(x: 0.5, y: 0.4),
                           startRadius: 0, endRadius: 560)
            RadialGradient(colors: [pink.opacity(0.2), pink.opacity(0)], center: UnitPoint(x: 0.5, y: 1.05),
                           startRadius: 0, endRadius: 520)
            RadialGradient(colors: [mint.opacity(0.18), mint.opacity(0)], center: UnitPoint(x: 0.5, y: 0.22),
                           startRadius: 0, endRadius: 300)
            // a thin orbit ring
            Circle().stroke(LinearGradient(colors: [mint.opacity(0.5), violet.opacity(0.08), pink.opacity(0.35)],
                                           startPoint: .topLeading, endPoint: .bottomTrailing), lineWidth: 5)
                .frame(width: 800, height: 800)
            // the sigil, glowing
            Sigil().fill(violet).blur(radius: 40).opacity(0.7)
            Sigil().fill(LinearGradient(stops: [
                .init(color: Color(hex: 0x9CFFE6), location: 0),
                .init(color: mint, location: 0.25),
                .init(color: violet, location: 0.75),
                .init(color: Color(hex: 0x7A63F0), location: 1),
            ], startPoint: UnitPoint(x: 0.3, y: 0.2), endPoint: UnitPoint(x: 0.7, y: 0.78)))
            Facets().fill(Color(hex: 0x1A1040, opacity: 0.28))
            // a fine edge of light
            Sigil().stroke(.white.opacity(0.12), lineWidth: 2)
            // the base it stands on
            Capsule().fill(LinearGradient(colors: [mint.opacity(0), violet.opacity(0.9), mint.opacity(0)],
                                          startPoint: .leading, endPoint: .trailing))
                .frame(width: 600, height: 10).position(x: 512, y: 812)
            // the beacon over the spike
            Circle().fill(mint.opacity(0.65)).frame(width: 170, height: 170).blur(radius: 30).position(x: 512, y: 262)
            Circle().fill(.white).frame(width: 46, height: 46).position(x: 512, y: 262)
                .shadow(color: mint, radius: 22)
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
