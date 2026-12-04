// Renders the 1024x1024 app icon: a control tower against a violet-to-pink twilight, its mint
// beacon sweeping two beams.
// Run: swift tools/Icon.swift <out.png>
import AppKit
import SwiftUI

extension Color {
    init(hex: UInt32, opacity: Double = 1) {
        self.init(.sRGB, red: Double(hex >> 16 & 0xFF) / 255, green: Double(hex >> 8 & 0xFF) / 255,
                  blue: Double(hex & 0xFF) / 255, opacity: opacity)
    }
}

/// The cab: wider at the top, like tower glass leaning out.
struct Cab: Shape {
    func path(in r: CGRect) -> Path {
        var p = Path()
        p.move(to: CGPoint(x: r.minX + r.width * 0.08, y: r.maxY))
        p.addLine(to: CGPoint(x: r.minX, y: r.minY))
        p.addLine(to: CGPoint(x: r.maxX, y: r.minY))
        p.addLine(to: CGPoint(x: r.maxX - r.width * 0.08, y: r.maxY))
        p.closeSubpath()
        return p
    }
}

/// A beam of light from the beacon: a wedge that fades as it widens.
struct Beam: Shape {
    var toLeft: Bool
    func path(in r: CGRect) -> Path {
        var p = Path()
        let o = CGPoint(x: r.midX, y: r.minY + 214)
        let x = toLeft ? r.minX - 40 : r.maxX + 40
        p.move(to: o)
        p.addLine(to: CGPoint(x: x, y: o.y - 120))
        p.addLine(to: CGPoint(x: x, y: o.y + 40))
        p.closeSubpath()
        return p
    }
}

struct Icon: View {
    let silhouette = Color(hex: 0x15122B)

    var body: some View {
        ZStack {
            // twilight sky: violet overhead, magenta, then pink and a warm glow at the horizon
            LinearGradient(stops: [
                .init(color: Color(hex: 0x3B2BB8), location: 0),
                .init(color: Color(hex: 0x7B4BF0), location: 0.32),
                .init(color: Color(hex: 0xD45BD8), location: 0.62),
                .init(color: Color(hex: 0xFF7FA8), location: 0.8),
                .init(color: Color(hex: 0xFFC59E), location: 0.9),
            ], startPoint: .top, endPoint: .bottom)
            // a few stars
            ForEach(Array([(150, 120, 7), (300, 70, 5), (820, 110, 8), (900, 260, 5), (110, 300, 5), (700, 60, 4)].enumerated()), id: \.offset) { _, s in
                Circle().fill(.white.opacity(0.85)).frame(width: CGFloat(s.2), height: CGFloat(s.2))
                    .position(x: CGFloat(s.0), y: CGFloat(s.1))
            }
            // beams sweeping out from the beacon
            ForEach([true, false], id: \.self) { left in
                Beam(toLeft: left)
                    .fill(LinearGradient(colors: [Color(hex: 0xB8FFF0, opacity: 0.75), Color(hex: 0x5CF2CF, opacity: 0)],
                                         startPoint: left ? .trailing : .leading, endPoint: left ? .leading : .trailing))
                    .blendMode(.screen)
            }
            // ground
            Rectangle().fill(silhouette).frame(height: 150).frame(maxHeight: .infinity, alignment: .bottom)
            // runway lights
            HStack(spacing: 64) {
                ForEach(0..<9) { _ in
                    Circle().fill(Color(hex: 0x7CFFE0)).frame(width: 14, height: 14).shadow(color: Color(hex: 0x5CF2CF), radius: 8)
                }
            }
            .offset(y: 420)
            // shaft
            Path { p in
                p.move(to: CGPoint(x: 446, y: 470)); p.addLine(to: CGPoint(x: 578, y: 470))
                p.addLine(to: CGPoint(x: 612, y: 880)); p.addLine(to: CGPoint(x: 412, y: 880)); p.closeSubpath()
            }
            .fill(silhouette)
            // cab deck
            RoundedRectangle(cornerRadius: 12).fill(silhouette).frame(width: 400, height: 40).position(x: 512, y: 462)
            // glass, lit from inside
            Cab().fill(LinearGradient(colors: [Color(hex: 0x9CFFE6), Color(hex: 0x4FD8C0)], startPoint: .top, endPoint: .bottom))
                .frame(width: 370, height: 116).position(x: 512, y: 384)
            ForEach(0..<5) { i in
                Rectangle().fill(silhouette).frame(width: 12, height: 116).position(x: 512 - 140 + CGFloat(i) * 70, y: 384)
            }
            // roof and mast
            RoundedRectangle(cornerRadius: 14).fill(silhouette).frame(width: 420, height: 38).position(x: 512, y: 310)
            Rectangle().fill(silhouette).frame(width: 16, height: 74).position(x: 512, y: 258)
            // beacon
            Circle().fill(Color(hex: 0x5CF2CF, opacity: 0.6)).frame(width: 150, height: 150).blur(radius: 26).position(x: 512, y: 214)
            Circle().fill(.white).frame(width: 52, height: 52).position(x: 512, y: 214)
                .shadow(color: Color(hex: 0x5CF2CF), radius: 24)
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
