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
        let earlier = app.buttons.matching(NSPredicate(format: "label BEGINSWITH 'Earlier conversation'")).firstMatch
        sleep(4)
        for _ in 0..<40 where !earlier.isHittable {
            app.swipeDown(velocity: .fast)
        }
        XCTAssertTrue(earlier.isHittable)
        shot("fold1")
        sleep(2) // TOWER_SHOTS + a recording: the frames around the tap show whether anything moves
        earlier.tap()
        sleep(2)
        shot("fold2")
        XCTAssertFalse(earlier.exists)
        app.buttons["Show the summary"].firstMatch.tap()
        shot("fold3")
        // Then "Show earlier" above what's laid out: it too should leave the screen in place.
        let more = app.buttons["Show earlier"]
        for _ in 0..<60 where !more.isHittable {
            app.swipeDown(velocity: .fast)
        }
        guard more.isHittable else { return }
        sleep(3)
        shot("fold4")
        more.tap()
        sleep(2)
        shot("fold5")
    }
}
