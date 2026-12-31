// Renders the 1024x1024 app icon: a bold flat monogram, black on mint. An H whose bar is a
// diamond, its points touching the posts, with a mint facet at its heart. The user picked this
// out of five directions (a planet, an eye, a gem, a monolith).
// Run: swift tools/Icon.swift <out.png>
import AppKit
import SwiftUI

extension Color {
    init(hex: UInt32, opacity: Double = 1) {
        self.init(.sRGB, red: Double(hex >> 16 & 0xFF) / 255, green: Double(hex >> 8 & 0xFF) / 255,
                  blue: Double(hex & 0xFF) / 255, opacity: opacity)
    }
}

let ink = Color(hex: 0x111014)
let postW: CGFloat = 150, postH: CGFloat = 560, gap: CGFloat = 230

/// The glyph as one shape, so it can be filled and shadowed at once.
struct Monogram: Shape {
    func path(in r: CGRect) -> Path {
        var p = Path()
        let c = CGPoint(x: 512, y: 512)
        let left = CGRect(x: c.x - gap / 2 - postW, y: c.y - postH / 2, width: postW, height: postH)
        let right = left.offsetBy(dx: postW + gap, dy: 0)
        p.addRoundedRect(in: left, cornerSize: CGSize(width: 14, height: 14), style: .continuous)
        p.addRoundedRect(in: right, cornerSize: CGSize(width: 14, height: 14), style: .continuous)
        // the diamond, its side points sunk a little into the posts
        let h = gap / 2 + 18
        p.move(to: CGPoint(x: c.x, y: c.y - h))
        p.addLine(to: CGPoint(x: c.x + h, y: c.y))
        p.addLine(to: CGPoint(x: c.x, y: c.y + h))
        p.addLine(to: CGPoint(x: c.x - h, y: c.y))
        p.closeSubpath()
        return p
    }
}

struct Icon: View {
    var body: some View {
        ZStack {
            LinearGradient(colors: [Color(hex: 0x74F9DB), Color(hex: 0x4DE3C2), Color(hex: 0x36CFAE)],
                           startPoint: .top, endPoint: .bottom)
            // a soft light from the top left
            RadialGradient(colors: [.white.opacity(0.22), .clear], center: UnitPoint(x: 0.2, y: 0.05),
                           startRadius: 0, endRadius: 700)
            Monogram().fill(ink, style: FillStyle(eoFill: false))
                .shadow(color: Color(hex: 0x0B5D4C, opacity: 0.35), radius: 18, y: 10)
            // the facet at the heart of the diamond
            Rectangle().fill(LinearGradient(colors: [Color(hex: 0x8FFFE6), Color(hex: 0x3FD9B8)],
                                            startPoint: .topLeading, endPoint: .bottomTrailing))
                .frame(width: 64, height: 64).rotationEffect(.degrees(45)).position(x: 512, y: 512)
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
    // Drawn once more without an alpha channel: App Store Connect turns down an icon that has one, opaque or not (docs/release.md).
    let c = CGContext(data: nil, width: cg.width, height: cg.height, bitsPerComponent: 8, bytesPerRow: 0, space: CGColorSpace(name: CGColorSpace.sRGB)!,
                      bitmapInfo: CGImageAlphaInfo.noneSkipLast.rawValue)!
    c.draw(cg, in: CGRect(x: 0, y: 0, width: cg.width, height: cg.height))
    let rep = NSBitmapImageRep(cgImage: c.makeImage()!)
    try! rep.representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: out))
    print("wrote", out)
}
