import XCTest

/// Whether what's on screen moved, by its pixels.
enum ScreenRows {
    /// How light each row of pixels is between the bar and the composer, without the arrow at the right.
    static func of(_ app: XCUIApplication) throws -> [Double] {
        let i = try XCTUnwrap(app.screenshot().image.cgImage)
        let (w, h) = (i.width, i.height)
        var px = [UInt8](repeating: 0, count: w * h)
        let c = try XCTUnwrap(CGContext(data: &px, width: w, height: h, bitsPerComponent: 8, bytesPerRow: w, space: CGColorSpaceCreateDeviceGray(), bitmapInfo: 0))
        c.draw(i, in: CGRect(x: 0, y: 0, width: w, height: h))
        return (h * 25 / 100..<h * 80 / 100).map { y in (w / 20..<w * 4 / 5).reduce(0.0) { $0 + Double(px[y * w + $1]) } / Double(w * 3 / 4) }
    }

    /// By how many pixels what was on screen moved down (not an exact comparison: a place between two pixels draws a little otherwise).
    static func moved(_ a: [Double], _ b: [Double]) -> Int {
        func off(_ d: Int) -> Double {
            let r = max(0, -d)..<min(a.count, a.count - d)
            return r.reduce(0.0) { $0 + abs(a[$1] - b[$1 + d]) } / Double(r.count)
        }
        let far = a.count * 2 / 3
        return (-far...far).min { (off($0), abs($0)) < (off($1), abs($1)) }!
    }
}
