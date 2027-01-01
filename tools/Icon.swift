// The app's icon, "Track" (7a of tools/icon-drafts/lunokod): a pale moon and the two mint tracks behind it, on black. The user picked it (docs/look.md).
// Every form of it comes from the numbers here: the iPhone's, iPad's and Mac's pictures (usual, dark, tinted), Android's layers, the SVGs for pages.
// By hand after them only: `Monogram` in ios/LunokodWidget/Look.swift, the logo in docs/architecture.html, `Sign` in tools/film/remotion/src/Look.tsx.
// Run in the project's folder: swift tools/Icon.swift
import AppKit

// In a square of 1024. One gap everywhere, between the tracks and around the moon, in every form of the sign.
// The tracks together are as wide as the moon: 2 * 234 + 56 = 2 * 262. Their middle goes at 45° into the corner of the square
// around the sign (140...884), so the sign alone, cut by that square, is even too.
let cx = 622.0, cy = 402.0, moon = 262.0, gap = 56.0, near = gap / 2, far = moon
let cream = "#FFF6E0", mint = "#5CF2CF", deep = "#2FB597"
let top = "#31313B", bottom = "#1B1B22"  // lighter than the draft's #2A2A33 and #15151A: that was lost on dark wallpapers

typealias P = (x: Double, y: Double)
/// A point `u` ahead of the moon's middle along the way it goes, `v` to the right of it.
func at(_ u: Double, _ v: Double) -> P { let k = 0.5.squareRoot(); return (cx + (u + v) * k, cy + (v - u) * k) }

/// Both tracks, the moon's end hollowed by the gap: as a path to fill and as SVG's words, scaled by `s` and moved by `d`.
func tracks() -> [(start: [P], v: (Double, Double))] {
    let h = moon + gap
    return [-1.0, 1.0].map { side in
        let a = side * near, b = side * far
        return ([at(-(h * h - a * a).squareRoot(), a), at(-(h * h - b * b).squareRoot(), b), at(-1500, b), at(-1500, a)], (a, b))
    }
}
func n(_ x: Double) -> String { let s = String(format: "%.2f", x); return s.replacingOccurrences(of: #"\.?0+$"#, with: "", options: .regularExpression) }
func words(_ s: Double = 1, _ d: Double = 0) -> (tracks: String, moon: String) {
    func p(_ q: P) -> String { n(q.x * s + d) + "," + n(q.y * s + d) }
    let h = n((moon + gap) * s), r = n(moon * s)
    let t = zip(tracks(), [1, 0]).map { t, sweep in "M\(p(t.start[0]))A\(h),\(h) 0 0 \(sweep) \(p(t.start[1]))L\(p(t.start[2]))L\(p(t.start[3]))Z" }.joined()
    return (t, "M\(p((cx - moon, cy)))A\(r),\(r) 0 1 1 \(p((cx + moon, cy)))A\(r),\(r) 0 1 1 \(p((cx - moon, cy)))Z")
}

func write(_ text: String, _ path: String) { try! text.write(toFile: path, atomically: true, encoding: .utf8); print("wrote", path) }

// MARK: pictures

let space = CGColorSpace(name: CGColorSpace.sRGB)!
func color(_ hex: String) -> CGColor {
    let v = UInt32(hex.dropFirst(), radix: 16)!
    return CGColor(colorSpace: space, components: [CGFloat(v >> 16 & 255) / 255, CGFloat(v >> 8 & 255) / 255, CGFloat(v & 255) / 255, 1])!
}
func picture(_ path: String, ground: (String, String), rails: (String, String), moon m: String) {
    // No alpha channel: App Store Connect turns down an icon that has one, opaque or not (docs/release.md).
    let c = CGContext(data: nil, width: 1024, height: 1024, bitsPerComponent: 8, bytesPerRow: 0, space: space, bitmapInfo: CGImageAlphaInfo.noneSkipLast.rawValue)!
    c.translateBy(x: 0, y: 1024); c.scaleBy(x: 1, y: -1)
    func fade(_ k: (String, String), _ a: P, _ b: P) {
        c.drawLinearGradient(CGGradient(colorsSpace: space, colors: [color(k.0), color(k.1)] as CFArray, locations: nil)!, start: CGPoint(x: a.x, y: a.y), end: CGPoint(x: b.x, y: b.y),
                             options: [.drawsBeforeStartLocation, .drawsAfterEndLocation])
    }
    fade(ground, (0, 0), (0, 1024))
    let p = CGMutablePath()
    for (i, t) in tracks().enumerated() {
        func angle(_ q: P) -> Double { atan2(q.y - cy, q.x - cx) }
        p.move(to: CGPoint(x: t.start[0].x, y: t.start[0].y))  // else the arc is joined to the other track
        p.addArc(center: CGPoint(x: cx, y: cy), radius: moon + gap, startAngle: angle(t.start[0]), endAngle: angle(t.start[1]), clockwise: i == 1)
        for q in t.start[2...] { p.addLine(to: CGPoint(x: q.x, y: q.y)) }
        p.closeSubpath()
    }
    c.saveGState(); c.addPath(p); c.clip(); fade(rails, at(-262, 0), at(-820, 0)); c.restoreGState()
    c.setFillColor(color(m)); c.fillEllipse(in: CGRect(x: cx - moon, y: cy - moon, width: 2 * moon, height: 2 * moon))
    try! NSBitmapImageRep(cgImage: c.makeImage()!).representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: path)); print("wrote", path)
}
let set = "ios/Lunokod/Assets.xcassets/AppIcon.appiconset/"
picture(set + "icon.png", ground: (top, bottom), rails: (mint, deep), moon: cream)
// Dark is the same: without a picture of its own iOS makes one up. Tinted is by brightness alone: the moon the brightest, on black.
picture(set + "icon-dark.png", ground: (top, bottom), rails: (mint, deep), moon: cream)
picture(set + "icon-tinted.png", ground: ("#000000", "#000000"), rails: ("#B4B4B4", "#7C7C7C"), moon: "#FFFFFF")
// Linux masks nothing: its tile has round corners and a margin of its own (docs/linux-app.md, The package)
do {
    let side = 512.0, tile = CGRect(x: 0, y: 0, width: side, height: side).insetBy(dx: 28, dy: 28)
    let c = CGContext(data: nil, width: Int(side), height: Int(side), bitsPerComponent: 8, bytesPerRow: 0, space: space, bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)!
    c.interpolationQuality = .high
    c.addPath(CGPath(roundedRect: tile, cornerWidth: 100, cornerHeight: 100, transform: nil)); c.clip()
    c.draw(NSBitmapImageRep(data: try! Data(contentsOf: URL(fileURLWithPath: set + "icon.png")))!.cgImage!, in: tile)
    let path = "android/desktop/package/icon.png"
    try! NSBitmapImageRep(cgImage: c.makeImage()!).representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: path)); print("wrote", path)
}

// MARK: SVG

let a = at(-262, 0), b = at(-820, 0), sign = words()
write("""
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024"><linearGradient id="g" x2="0" y2="1"><stop stop-color="\(top)"/><stop offset="1" stop-color="\(bottom)"/></linearGradient>\
<linearGradient id="t" gradientUnits="userSpaceOnUse" x1="\(n(a.x))" y1="\(n(a.y))" x2="\(n(b.x))" y2="\(n(b.y))"><stop stop-color="\(mint)"/><stop offset="1" stop-color="\(deep)"/></linearGradient>\
<path fill="url(#g)" d="M0 0h1024v1024H0z"/><path fill="url(#t)" d="\(sign.tracks)"/><circle cx="622" cy="402" r="262" fill="\(cream)"/></svg>

""", "tools/icon-drafts/lunokod.svg")
write("""
<svg xmlns="http://www.w3.org/2000/svg" viewBox="140 140 744 744"><path fill="currentColor" d="\(sign.tracks)\(sign.moon)"/></svg>

""", "tools/icon-drafts/lunokod-mono.svg")

// MARK: Android. A phone shows the middle 72 of 108, cut to its own shape: our square is those 72, the tracks go on to the edge.

let res = "android/app/src/main/res/drawable/", s = 72.0 / 1024
func vector(_ size: Int, _ view: String, _ inside: String) -> String {
    """
    <?xml version="1.0" encoding="utf-8"?>
    <!-- made by tools/Icon.swift -->
    <vector xmlns:android="http://schemas.android.com/apk/res/android" xmlns:aapt="http://schemas.android.com/aapt"
        android:width="\(size)dp" android:height="\(size)dp" android:viewportWidth="\(view)" android:viewportHeight="\(view)">
    \(inside)
    </vector>

    """
}
func faded(_ path: String, _ a: P, _ b: P, _ from: String, _ to: String) -> String {
    """
        <path android:pathData="\(path)">
            <aapt:attr name="android:fillColor">
                <gradient android:type="linear" android:startX="\(n(a.x))" android:startY="\(n(a.y))" android:endX="\(n(b.x))" android:endY="\(n(b.y))"
                    android:startColor="\(from)" android:endColor="\(to)" />
            </aapt:attr>
        </path>
    """
}
func flat(_ path: String, _ fill: String) -> String { "    <path android:fillColor=\"\(fill)\" android:pathData=\"\(path)\" />" }
let layer = words(s, 18), k = 24.0 / 860, note = words(k, -(512.0 - 430) * k)
write(vector(108, "108", faded("M0,0h108v108h-108z", (0, 18), (0, 90), top, bottom)), res + "icon_ground.xml")
write(vector(108, "108", faded(layer.tracks, (a.x * s + 18, a.y * s + 18), (b.x * s + 18, b.y * s + 18), mint, deep) + "\n" + flat(layer.moon, cream)), res + "icon_glyph.xml")
write(vector(108, "108", flat(layer.tracks + layer.moon, "#FFFFFF")), res + "icon_one_color.xml")
// The status bar's: the sign alone, cut by the square around it.
let edge = (from: n((140 - 82) * k), side: n(744 * k))
write(vector(24, "24", """
    <group>
        <clip-path android:pathData="M\(edge.from),\(edge.from)h\(edge.side)v\(edge.side)h-\(edge.side)z" />
    \(flat(note.tracks + note.moon, "#FFFFFF"))
    </group>
"""), res + "icon_note.xml")
