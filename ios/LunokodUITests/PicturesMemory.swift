import XCTest

/// Through a chat of big pictures and back, two of them opened: what memory it takes is watched from outside, by the marks left in
/// LUNOKOD_SHOTS (tools/pictures-memory.sh, tools/stage-pictures.py). LUNOKOD_CHAT.
final class PicturesMemory: XCTestCase {
    func testThrough() throws {
        let env = ProcessInfo.processInfo.environment
        guard let chat = env["LUNOKOD_CHAT"], let dir = env["LUNOKOD_SHOTS"] else { throw XCTSkip("LUNOKOD_CHAT, LUNOKOD_SHOTS not set") }
        let app = XCUIApplication()
        app.launchArguments = ["-openChat", chat]
        app.launch()
        func mark(_ name: String) throws {
            sleep(2)
            try app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
            let ask = dir + "/ask-" + name
            FileManager.default.createFile(atPath: ask, contents: nil)
            for _ in 0..<60 where FileManager.default.fileExists(atPath: ask) { usleep(500_000) }
        }
        let pics = app.buttons.matching(identifier: "answer.picture")
        XCTAssertTrue(pics.firstMatch.waitForExistence(timeout: 90))
        let all = Int(env["LUNOKOD_COUNT"] ?? "24")!
        for _ in 0..<60 where pics.count < all { usleep(500_000) }
        XCTAssertEqual(pics.count, all)
        try mark("1-open")
        for _ in 0..<all { app.swipeDown() }
        try mark("2-read")
        for n in 0..<2 {
            let pic = try XCTUnwrap(pics.allElementsBoundByIndex.first(where: \.isHittable))
            pic.tap()
            XCTAssertTrue(app.buttons["viewer.close"].waitForExistence(timeout: 5))
            if n == 0 { try mark("3-whole") } else { sleep(2) }
            app.buttons["viewer.close"].tap()
            XCTAssertTrue(app.buttons["viewer.close"].waitForNonExistence(timeout: 5))
            app.swipeUp()
        }
        try mark("4-closed")
        try mark("5-warned") // the script sends the warning before this is measured
        XCTAssertEqual(pics.count, all, "a picture that was let go of lost its place")
        for _ in 0..<4 { app.swipeUp() }
        try mark("6-back")
    }
}
