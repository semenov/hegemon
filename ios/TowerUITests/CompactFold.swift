import XCTest

/// Scrolls a chat that was compacted to its top: the "Earlier conversation" row and the compact
/// card, opens the summary, then unfolds the earlier history. Needs TOWER_CHAT=<id>;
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
        let earlier = app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'Earlier conversation'")).firstMatch
        sleep(4)
        for _ in 0..<40 where !earlier.isHittable {
            app.swipeDown(velocity: .fast)
        }
        XCTAssertTrue(earlier.isHittable)
        shot("fold1")
        app.buttons["Show the summary"].firstMatch.tap()
        shot("fold2")
        earlier.tap()
        sleep(1)
        shot("fold3")
        XCTAssertFalse(earlier.exists)
    }
}
