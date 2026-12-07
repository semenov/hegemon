// Renders the 1024x1024 app icon the way the best home-screen icons are made (WhatsApp, Telegram):
// one bold white glyph on a bright gradient. A chat bubble with a crown cut out of it (Hegemon),
// on the app's violet-to-pink with a mint glow in the corner.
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

/// A round chat bubble with its tail at the lower left.
struct Bubble: Shape {
    func path(in r: CGRect) -> Path {
        var p = Path(ellipseIn: CGRect(x: 512 - 330, y: 500 - 318, width: 660, height: 636))
        // the tail, drawn the same way round as the circle so they add up
        p.move(to: CGPoint(x: 420, y: 780))
        p.addQuadCurve(to: CGPoint(x: 214, y: 846), control: CGPoint(x: 330, y: 836))
        p.addQuadCurve(to: CGPoint(x: 268, y: 640), control: CGPoint(x: 262, y: 770))
        p.closeSubpath()
        return p
    }
}

/// The crown: three points with a ball on each, and a band below.
struct Crown: Shape {
    func path(in r: CGRect) -> Path {
        var p = Path()
        p.move(to: CGPoint(x: 362, y: 588))
        p.addLine(to: CGPoint(x: 344, y: 418))
        p.addLine(to: CGPoint(x: 438, y: 496))
        p.addLine(to: CGPoint(x: 512, y: 380))
        p.addLine(to: CGPoint(x: 586, y: 496))
        p.addLine(to: CGPoint(x: 680, y: 418))
        p.addLine(to: CGPoint(x: 662, y: 588))
        p.closeSubpath()
        for c in [CGPoint(x: 344, y: 404), CGPoint(x: 512, y: 362), CGPoint(x: 680, y: 404)] {
            p.addEllipse(in: CGRect(x: c.x - 30, y: c.y - 30, width: 60, height: 60))
        }
        p.addRoundedRect(in: CGRect(x: 362, y: 614, width: 300, height: 46), cornerSize: CGSize(width: 23, height: 23))
        return p
    }
}

struct Icon: View {
    var body: some View {
        ZStack {
            LinearGradient(colors: [Color(hex: 0x7E6BFF), Color(hex: 0xB36CF4), Color(hex: 0xFF6BA8)],
                           startPoint: .topLeading, endPoint: .bottomTrailing)
            // mint light from the upper left
            RadialGradient(colors: [mint.opacity(0.75), mint.opacity(0)], center: UnitPoint(x: 0.05, y: 0.0),
                           startRadius: 0, endRadius: 560)
            // a soft sheen across the top
            LinearGradient(colors: [.white.opacity(0.18), .clear], startPoint: .top, endPoint: .center)
            // the glyph: white bubble, crown cut out
            ZStack {
                Bubble().fill(.white)
                Bubble().stroke(.white, style: StrokeStyle(lineWidth: 24, lineJoin: .round))
                Group {
                    Crown().fill(.black)
                    Crown().stroke(.black, style: StrokeStyle(lineWidth: 18, lineJoin: .round))
                }
                .blendMode(.destinationOut)
            }
            .compositingGroup()
            .shadow(color: Color(hex: 0x3A1670, opacity: 0.35), radius: 24, y: 12)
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
