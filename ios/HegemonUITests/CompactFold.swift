import XCTest

/// Scrolls a chat that was compacted to its top: the "Earlier conversation" row and the compact
/// card, unfolds the earlier history (nothing on screen should move), then opens the summary. Needs TOWER_CHAT=<id>;
/// TOWER_SHOTS=<dir> saves screenshots there.
final class CompactFold: XCTestCase {
    func testFold() throws {
        let env = ProcessInfo.processInfo.environment
        let app = XCUIApplication()
        app.launchArguments += ["-openChat", env["TOWER_CHAT"] ?? ""]
        app.launch()
        func shot(_ name: String) {
            sleep(1)
            if let dir = env["TOWER_SHOTS"] {
                try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            }
        }
        // How light each row of pixels is between the bar and the composer, without the arrow at the right.
        func rows() throws -> [Double] {
            let i = try XCTUnwrap(app.screenshot().image.cgImage)
            let (w, h) = (i.width, i.height)
            var px = [UInt8](repeating: 0, count: w * h)
            let c = try XCTUnwrap(CGContext(data: &px, width: w, height: h, bitsPerComponent: 8, bytesPerRow: w, space: CGColorSpaceCreateDeviceGray(), bitmapInfo: 0))
            c.draw(i, in: CGRect(x: 0, y: 0, width: w, height: h))
            return (h * 25 / 100..<h * 80 / 100).map { y in (w / 20..<w * 4 / 5).reduce(0.0) { $0 + Double(px[y * w + $1]) } / Double(w * 3 / 4) }
        }
        // By how many pixels what was on screen moved down (not an exact comparison: a place between two pixels draws a little otherwise).
        func moved(_ a: [Double], _ b: [Double]) -> Int {
            func off(_ d: Int) -> Double {
                let r = max(0, -d)..<min(a.count, a.count - d)
                return r.reduce(0.0) { $0 + abs(a[$1] - b[$1 + d]) } / Double(r.count)
            }
            let far = a.count * 2 / 3
            return (-far...far).min { (off($0), abs($0)) < (off($1), abs($1)) }!
        }
        let earlier = app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'Earlier conversation'")).firstMatch
        sleep(4)
        for _ in 0..<40 where !earlier.isHittable {
            app.swipeDown(velocity: .fast)
        }
        XCTAssertTrue(earlier.isHittable)
        shot("fold1")
        sleep(2) // TOWER_SHOTS + a recording: the frames around the tap show whether anything moves
        let folded = try rows()
        earlier.tap()
        sleep(2)
        shot("fold2")
        XCTAssertLessThanOrEqual(abs(moved(folded, try rows())), 1, "Earlier conversation moved what was on screen, by pixels")
        XCTAssertFalse(earlier.exists)
        app.buttons["Show the summary"].firstMatch.tap()
        shot("fold3")
        // Then "Show earlier" above what's laid out: it too should leave the screen in place.
        let more = app.buttons["Show earlier"]
        for _ in 0..<30 where !more.isHittable { for _ in 0..<4 { app.swipeDown(velocity: 6000) } }
        XCTAssert(more.isHittable, "no Show earlier: the chat wants more than 120 items above the compact")
        sleep(3)
        shot("fold4")
        let above = try rows()
        more.tap()
        sleep(2)
        shot("fold5")
        XCTAssertLessThanOrEqual(abs(moved(above, try rows())), 1, "Show earlier moved what was on screen, by pixels")
    }
}
