// Renders the 1024x1024 app icon: an H of two capsule columns in the app's mint-to-violet,
// lit like glass, and between them, for the bar, a beam of light (the beacon). Nothing else.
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

/// One column of the H: a capsule, lit like a cylinder from the left.
struct Column: View {
    var beamOnRight: Bool
    var body: some View {
        ZStack {
            Capsule().fill(LinearGradient(colors: [Color(hex: 0x86FBE0), Color(hex: 0x8C7CFF)],
                                          startPoint: .top, endPoint: .bottom))
            // roundness: light on the left, shade on the right
            Capsule().fill(LinearGradient(stops: [
                .init(color: .white.opacity(0.30), location: 0),
                .init(color: .white.opacity(0.0), location: 0.38),
                .init(color: .black.opacity(0.0), location: 0.55),
                .init(color: Color(hex: 0x1A1145, opacity: 0.38), location: 1),
            ], startPoint: .leading, endPoint: .trailing))
            // a soft specular stripe
            Capsule().fill(.white.opacity(0.4)).frame(width: 12).blur(radius: 7)
                .padding(.vertical, 70).offset(x: -40)
            // the beam's light on the face it touches
            Ellipse().fill(Color(hex: 0xDFFFF6)).frame(width: 70, height: 230).blur(radius: 26)
                .opacity(0.75).offset(x: beamOnRight ? 78 : -78)
        }
        .clipShape(Capsule())
        .frame(width: 150, height: 560)
    }
}

struct Icon: View {
    let beamY: CGFloat = 512
    var body: some View {
        ZStack {
            // graphite, faintly lit from above
            LinearGradient(colors: [Color(hex: 0x26252D), Color(hex: 0x121214)], startPoint: .top, endPoint: .bottom)
            // the beam's light on the dark
            Ellipse().fill(mint.opacity(0.22)).frame(width: 620, height: 260).blur(radius: 70).position(x: 512, y: beamY)
            // shadows the columns cast below
            ForEach([342.0, 682.0], id: \.self) { x in
                Ellipse().fill(.black.opacity(0.55)).frame(width: 190, height: 40).blur(radius: 18)
                    .position(x: x, y: 812)
                Column(beamOnRight: x < 512).position(x: x, y: 512)
            }
            // the beam, from column to column: a white core in a mint bloom
            Capsule().fill(mint).frame(width: 230, height: 46).blur(radius: 22).position(x: 512, y: beamY)
            Capsule().fill(LinearGradient(colors: [Color(hex: 0xBFFFF0), .white, Color(hex: 0xD9D2FF)],
                                          startPoint: .leading, endPoint: .trailing))
                .frame(width: 200, height: 22).position(x: 512, y: beamY)
                .shadow(color: mint, radius: 12)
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
