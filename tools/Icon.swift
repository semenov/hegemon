// Renders the 1024x1024 app icon: Hegemon's sigil on graphite, nothing else. An H of two spires and a central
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
            // graphite, a little lighter behind the sigil
            RadialGradient(colors: [Color(hex: 0x24232B), Color(hex: 0x131315)], center: UnitPoint(x: 0.5, y: 0.45),
                           startRadius: 0, endRadius: 720)
            // one soft glow
            Sigil().fill(violet).blur(radius: 60).opacity(0.45)
            // the sigil: mint at the top to violet at the foot, the right faces in shade
            Sigil().fill(LinearGradient(colors: [Color(hex: 0x7DF7DA), Color(hex: 0x8F7BFF)],
                                        startPoint: UnitPoint(x: 0.5, y: 0.23), endPoint: UnitPoint(x: 0.5, y: 0.75)))
            Facets().fill(Color(hex: 0x120C33, opacity: 0.22))
            // the beacon over the spike
            Circle().fill(mint.opacity(0.35)).frame(width: 120, height: 120).blur(radius: 24).position(x: 512, y: 262)
            Circle().fill(Color(hex: 0xE8FFF9)).frame(width: 40, height: 40).position(x: 512, y: 262)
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
