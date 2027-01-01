import XCTest
@testable import Hegemon

/// Pictures in a chat: small where they're read, whole when opened, within a limit.
@MainActor final class PictureTests: XCTestCase {
    private func png(_ w: CGFloat, _ h: CGFloat) -> Data {
        let f = UIGraphicsImageRendererFormat()
        f.scale = 1
        return UIGraphicsImageRenderer(size: CGSize(width: w, height: h), format: f).pngData { c in UIColor.red.setFill(); c.fill(CGRect(x: 0, y: 0, width: w, height: h)) }
    }

    private func small(_ w: CGFloat, _ h: CGFloat, _ place: ShownPicture.Place) throws -> (CGSize, CGSize) {
        let (s, size) = try XCTUnwrap(ShownPicture.small(png(w, h), for: place, width: 400, dots: 3))
        return (s.size, size)
    }

    func testNoBiggerThanItsPlace() throws {
        var (s, whole) = try small(1206, 2622, .answer) // a phone's screenshot, 360 pt tall
        XCTAssertEqual(s.height, 1080)
        XCTAssertEqual(whole, CGSize(width: 1206, height: 2622))
        (s, _) = try small(2400, 1200, .answer) // as wide as the column
        XCTAssertEqual(s, CGSize(width: 1200, height: 600))
        (s, _) = try small(100, 50, .answer) // never bigger than it is
        XCTAssertEqual(s, CGSize(width: 100, height: 50))
        (s, _) = try small(1200, 2400, .strip) // 60 pt wide, 120 tall
        XCTAssertEqual(s, CGSize(width: 180, height: 360))
        (s, _) = try small(300, 3000, .strip) // filled by its width: 60 pt
        XCTAssertEqual(s.width, 180)
        XCTAssertNil(ShownPicture.small(Data("no".utf8), for: .answer, width: 400, dots: 3))
    }

    func testLimit() {
        var l = Latest<Int>(limit: 10)
        l.put("a", 1, bytes: 4); l.put("b", 2, bytes: 4)
        XCTAssertEqual(l.get("a"), 1)
        l.put("c", 3, bytes: 4) // b was used longest ago
        XCTAssertNil(l.get("b"))
        XCTAssertEqual(l.get("a"), 1)
        l.put("d", 4, bytes: 50) // one over the limit by itself is held alone
        XCTAssertEqual(l.bytes, 50)
        XCTAssertEqual(l.get("d"), 4)
    }

    func testAskedOnceAndAgainAfterAWarning() async throws {
        let all = ChatPictures(), data = png(900, 900)
        var asked = 0
        func shown() async throws -> ShownPicture { try await all.shown("a", for: .answer) { asked += 1; return data } }
        let p = try await shown()
        _ = try await shown()
        let whole = await p.whole()
        XCTAssertEqual(whole?.size, CGSize(width: 900, height: 900))
        XCTAssertEqual(asked, 1)
        NotificationCenter.default.post(name: UIApplication.didReceiveMemoryWarningNotification, object: nil)
        XCTAssertEqual(all.bytes, 0)
        let again = await p.whole()
        XCTAssertNotNil(again)
        XCTAssertEqual(asked, 2)
    }

    func testSentFillsItsSquare() throws {
        let (s, _) = try small(369, 800, .sent) // a phone's screenshot as the computer makes it smaller: 88 pt wide, three dots each
        XCTAssertEqual(s.width, 264, accuracy: 1)
    }

    func testKeptOnTheDevice() throws {
        let home = URL.temporaryDirectory.appendingPathComponent(UUID().uuidString), kept = KeptPictures(home: home, limit: 250)
        defer { try? FileManager.default.removeItem(at: home) }
        for n in 1...3 {
            kept.put(Data(repeating: UInt8(n), count: 100), "c/u-\(n)#0", of: "mac")
            Thread.sleep(forTimeInterval: 0.02)
        }
        XCTAssertNil(kept.get("c/u-1#0", of: "mac")) // the first one gave way
        XCTAssertEqual(kept.get("c/u-3#0", of: "mac")?.first, 3)
        XCTAssertNil(kept.get("c/u-3#0", of: "other"))
        kept.forget("mac")
        XCTAssertNil(kept.get("c/u-3#0", of: "mac"))
    }
}
