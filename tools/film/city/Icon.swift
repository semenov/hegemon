// The three icons the film's hero chooses from: neon towers under a moon, a runner's comet, a captured block. swift Icon.swift <folder>
import AppKit
let out = CommandLine.arguments[1]; try! FileManager.default.createDirectory(atPath: out, withIntermediateDirectories: true)
let space = CGColorSpace(name: CGColorSpace.sRGB)!
func color(_ hex: Int, _ a: Double = 1) -> CGColor { CGColor(srgbRed: Double(hex >> 16 & 255) / 255, green: Double(hex >> 8 & 255) / 255, blue: Double(hex & 255) / 255, alpha: a) }
let mint = 0x5CF2CF, pink = 0xFF54A0, amber = 0xFFB03C, cream = 0xFFF6E0

func icon(_ name: String, _ ground: (Int, Int), _ draw: (CGContext) -> Void) { // in a square of 100, up is up
    let c = CGContext(data: nil, width: 600, height: 600, bitsPerComponent: 8, bytesPerRow: 0, space: space, bitmapInfo: CGImageAlphaInfo.noneSkipLast.rawValue)!
    c.scaleBy(x: 6, y: 6); fade(c, [color(ground.0), color(ground.1)], CGPoint(x: 0, y: 100), .zero); draw(c)
    try! NSBitmapImageRep(cgImage: c.makeImage()!).representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: "\(out)/\(name).png"))
}
func fade(_ c: CGContext, _ colors: [CGColor], _ a: CGPoint, _ b: CGPoint) {
    c.drawLinearGradient(CGGradient(colorsSpace: space, colors: colors as CFArray, locations: nil)!, start: a, end: b, options: [.drawsBeforeStartLocation, .drawsAfterEndLocation])
}
func shape(_ c: CGContext, _ p: [(Double, Double)], _ k: CGColor) { c.setFillColor(k); c.beginPath(); c.addLines(between: p.map { CGPoint(x: $0.0, y: $0.1) }); c.closePath(); c.fillPath() }
func glow(_ c: CGContext, _ k: CGColor, _ r: Double, _ body: () -> Void) { c.saveGState(); c.setShadow(offset: .zero, blur: r * 6, color: k); body(); c.restoreGState() }

icon("towers", (0x1B1147, 0xA0338F)) { c in
    glow(c, color(cream, 0.9), 14) { c.setFillColor(color(cream)); c.fillEllipse(in: CGRect(x: 58, y: 60, width: 25, height: 25)) }
    for (x, w, h, k) in [(13.0, 22.0, 46.0, pink), (39, 24, 70, mint), (67, 21, 38, amber)] {
        glow(c, color(k, 0.8), 7) { c.setFillColor(color(k)); c.fill(CGRect(x: x, y: -5, width: w, height: h + 5)) }
        c.setFillColor(color(0x120C2C, 0.78))
        var y = h - 12; while y > 3 { for u in [x + 4, x + w / 2 + 1.5] { c.fill(CGRect(x: u, y: y, width: w / 2 - 5.5, height: 5.5)) }; y -= 11.5 }
    }
}
icon("comet", (0x12131F, 0x0A2A2A)) { c in
    for (n, k) in [pink, amber, mint].enumerated() { // three ways, the runner ahead
        let d = Double(n - 1) * 13
        c.saveGState(); c.beginPath(); c.addLines(between: [CGPoint(x: -30 + d, y: -10 - d), CGPoint(x: -22 + d, y: -18 - d), CGPoint(x: 66 + d * 0.55, y: 58 - d * 0.55), CGPoint(x: 58 + d * 0.55, y: 66 - d * 0.55)]); c.closePath(); c.clip()
        fade(c, [color(k, 0), color(k)], CGPoint(x: 5, y: 5), CGPoint(x: 62, y: 62)); c.restoreGState()
    }
    glow(c, color(mint), 16) { c.setFillColor(color(0xFFFFFF)); c.fillEllipse(in: CGRect(x: 47, y: 47, width: 34, height: 34)) }
}
icon("block", (0x2A2F63, 0x11122A)) { c in // a house of four seen from its corner, one taken
    func box(_ x: Double, _ y: Double, _ h: Double, _ k: Int, _ dark: Double) {
        let w = 20.0, d = 11.5
        shape(c, [(x - w, y), (x, y - d), (x, y - d + h), (x - w, y + h)], color(k)); shape(c, [(x - w, y), (x, y - d), (x, y - d + h), (x - w, y + h)], color(0, 0.28 + dark))
        shape(c, [(x + w, y), (x, y - d), (x, y - d + h), (x + w, y + h)], color(k)); shape(c, [(x + w, y), (x, y - d), (x, y - d + h), (x + w, y + h)], color(0, 0.5 + dark))
        shape(c, [(x - w, y + h), (x, y + h - d), (x + w, y + h), (x, y + h + d)], color(k))
    }
    box(50, 56, 12, 0x4A5096, 0); box(28, 43, 10, 0x4A5096, 0); 
    glow(c, color(mint, 0.8), 12) { box(72, 43, 34, mint, -0.1) }
    box(50, 30, 8, 0x4A5096, 0)
}
