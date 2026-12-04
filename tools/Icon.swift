// Renders the 1024x1024 app icon: a control tower at night, its beacon lit in mint and violet.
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

struct Icon: View {
    var body: some View {
        ZStack {
            LinearGradient(colors: [Color(hex: 0x000000), Color(hex: 0x0B0B0E), Color(hex: 0x16161B)],
                           startPoint: .top, endPoint: .bottom)
            // beacon glow
            RadialGradient(colors: [Color(hex: 0x9D8CFF, opacity: 0.55), Color(hex: 0x5CF2CF, opacity: 0.12), Color(hex: 0x5CF2CF, opacity: 0)],
                           center: UnitPoint(x: 0.5, y: 0.2), startRadius: 0, endRadius: 330)
            // ground
            Rectangle().fill(Color(hex: 0x050506)).frame(height: 170).frame(maxHeight: .infinity, alignment: .bottom)
            // runway lights
            HStack(spacing: 70) {
                ForEach(0..<9) { _ in Circle().fill(Color(hex: 0x5CF2CF, opacity: 0.6)).frame(width: 12, height: 12) }
            }
            .offset(y: 380)
            // shaft
            Path { p in
                p.move(to: CGPoint(x: 452, y: 470)); p.addLine(to: CGPoint(x: 572, y: 470))
                p.addLine(to: CGPoint(x: 600, y: 860)); p.addLine(to: CGPoint(x: 424, y: 860)); p.closeSubpath()
            }
            .fill(LinearGradient(colors: [Color(hex: 0x2A2A30), Color(hex: 0x1A1A1F)], startPoint: .leading, endPoint: .trailing))
            // cab deck
            RoundedRectangle(cornerRadius: 10).fill(Color(hex: 0x2E2E35)).frame(width: 380, height: 36).position(x: 512, y: 462)
            // glass
            Cab().fill(LinearGradient(colors: [Color(hex: 0x6F6A9E), Color(hex: 0x2E3D45)], startPoint: .top, endPoint: .bottom))
                .frame(width: 360, height: 120).position(x: 512, y: 384)
            ForEach(0..<5) { i in
                Rectangle().fill(Color(hex: 0x16161B)).frame(width: 10, height: 120).position(x: 512 - 140 + CGFloat(i) * 70, y: 384)
            }
            // roof and mast
            RoundedRectangle(cornerRadius: 12).fill(Color(hex: 0x2E2E35)).frame(width: 400, height: 34).position(x: 512, y: 312)
            Rectangle().fill(Color(hex: 0x3A3A42)).frame(width: 12, height: 70).position(x: 512, y: 262)
            // beacon
            Circle().fill(Color(hex: 0x9D8CFF, opacity: 0.45)).frame(width: 120, height: 120).blur(radius: 18).position(x: 512, y: 214)
            Circle().fill(Color(hex: 0x8CFFE3)).frame(width: 46, height: 46).position(x: 512, y: 214)
                .shadow(color: Color(hex: 0x5CF2CF), radius: 30)
        }
        .frame(width: 1024, height: 1024)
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
