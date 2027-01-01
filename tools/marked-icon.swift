// The app's icon with a letter in its corner: two Lunokods stand side by side in the Dock while the user picks one (docs/electron-app.md).
//   swift tools/marked-icon.swift <icon.png> <letter> <out.icns>
import AppKit
let a = CommandLine.arguments, icon = NSImage(contentsOfFile: a[1])!, set = a[3].replacingOccurrences(of: ".icns", with: ".iconset")
try! FileManager.default.createDirectory(atPath: set, withIntermediateDirectories: true)
func draw(_ n: Int) -> Data {
    let r = NSBitmapImageRep(bitmapDataPlanes: nil, pixelsWide: n, pixelsHigh: n, bitsPerSample: 8, samplesPerPixel: 4, hasAlpha: true, isPlanar: false, colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!, s = CGFloat(n)
    NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: r)
    icon.draw(in: NSRect(x: s * 0.1, y: s * 0.1, width: s * 0.8, height: s * 0.8)) // Apple's margin
    let d = s * 0.36, at = NSRect(x: s * 0.6, y: s * 0.04, width: d, height: d)
    NSColor(red: 0.36, green: 0.95, blue: 0.81, alpha: 1).setFill(); NSBezierPath(ovalIn: at).fill()
    let t = NSAttributedString(string: a[2], attributes: [.font: NSFont.systemFont(ofSize: d * 0.68, weight: .bold), .foregroundColor: NSColor(white: 0.08, alpha: 1)]), z = t.size()
    t.draw(at: NSPoint(x: at.midX - z.width / 2, y: at.midY - z.height / 2))
    return r.representation(using: .png, properties: [:])!
}
for n in [16, 32, 128, 256, 512] { try! draw(n).write(to: URL(fileURLWithPath: "\(set)/icon_\(n)x\(n).png")); try! draw(n * 2).write(to: URL(fileURLWithPath: "\(set)/icon_\(n)x\(n)@2x.png")) }
let p = Process(); p.executableURL = URL(fileURLWithPath: "/usr/bin/iconutil"); p.arguments = ["-c", "icns", set, "-o", a[3]]
try! p.run(); p.waitUntilExit(); try? FileManager.default.removeItem(atPath: set); exit(p.terminationStatus)
