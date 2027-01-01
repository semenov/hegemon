import XCTest

/// The hand on the phone in the film (docs/film.md): does the steps of a list, tools/film/takes/*.toml as JSON, and notes when and where each was.
/// FILM_STEPS=<the list>, FILM_LOG=<the file for the notes, a JSON object a line>. Without them it's skipped.
///   launch: [arguments]         tap: what, or at: [x, y] in shares of the screen      type: text       wait: what (for: seconds)
///   home: true (the home button; after it "board": true beside an `at`, as the app isn't in front)
///   gone: what                  swipe: up | down | left | right (on: what)            sleep: seconds   mark: a name for this moment, beside any
/// "what" is an identifier, the words of an element, or a part of them; "maybe": true goes on without it, "whole": true wants all its words.
final class FilmHand: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private let app = XCUIApplication()
    private let board = XCUIApplication(bundleIdentifier: "com.apple.springboard")
    private var log: FileHandle?

    func testTake() throws {
        guard let list = env["FILM_STEPS"], let notes = env["FILM_LOG"] else { throw XCTSkip("FILM_STEPS not set") }
        continueAfterFailure = false
        FileManager.default.createFile(atPath: notes, contents: nil)
        log = FileHandle(forWritingAtPath: notes)
        let steps = try XCTUnwrap(JSONSerialization.jsonObject(with: Data(contentsOf: URL(fileURLWithPath: list))) as? [[String: Any]])
        for (n, s) in steps.enumerated() { step(n, s) }
        note(["do": "end"])
    }

    private func note(_ what: [String: Any]) {
        var line = what
        line["t"] = line["t"] ?? Date().timeIntervalSince1970
        if let d = try? JSONSerialization.data(withJSONObject: line, options: [.sortedKeys]) { log?.write(d + Data("\n".utf8)) }
    }

    private func find(_ what: String, _ seconds: Double, whole: Bool) -> XCUIElement? {
        let ways = ["identifier == %@", "label == %@", "label CONTAINS %@ OR value CONTAINS %@"].prefix(whole ? 2 : 3).map { NSPredicate(format: $0, argumentArray: [what, what]) }
        let end = Date().addingTimeInterval(seconds)
        repeat {
            for way in ways {
                for place in [app, board] {
                    let all = place.descendants(matching: .any).matching(way), first = all.firstMatch
                    guard first.exists else { continue }
                    // The same words may be on a screen underneath: what a finger can reach goes first.
                    if first.isHittable { return first }
                    for i in 1..<max(2, min(all.count, 8)) { let e = all.element(boundBy: i); if e.exists, e.isHittable { return e } }
                    if place == app, way == ways.last { return first }
                }
            }
            usleep(200_000)
        } while Date() < end
        return nil
    }

    private func step(_ n: Int, _ s: [String: Any]) {
        let seconds = s["for"] as? Double ?? 20, maybe = s["maybe"] as? Bool ?? false
        let mark: [String: Any] = (s["mark"] as? String).map { ["mark": $0] } ?? [:]
        func got(_ what: String) -> XCUIElement? {
            let e = find(what, seconds, whole: s["whole"] as? Bool ?? false)
            if e == nil, !maybe { note(["do": "failed", "what": what, "step": n]); XCTFail("step \(n): no \(what)\n\(app.debugDescription.prefix(6000))") }
            return e
        }
        func touch(_ at: XCUICoordinate) {
            let all = board.frame
            note(["do": "tap", "x": at.screenPoint.x / all.width, "y": at.screenPoint.y / all.height].merging(mark) { $1 })
            at.tap()
        }
        if let args = s["launch"] as? [String] {
            app.launchArguments = args
            app.launch()
            note(["do": "launch"].merging(mark) { $1 })
        } else if let what = s["tap"] as? String {
            if let e = got(what) { touch(e.coordinate(withNormalizedOffset: CGVector(dx: s["dx"] as? Double ?? 0.5, dy: s["dy"] as? Double ?? 0.5))) }
        } else if s["home"] as? Bool == true {
            XCUIDevice.shared.press(.home)
            note(["do": "home"].merging(mark) { $1 })
        } else if let at = s["at"] as? [Double] {
            touch((s["board"] as? Bool == true ? board : app).coordinate(withNormalizedOffset: CGVector(dx: at[0], dy: at[1])))
        } else if let text = s["type"] as? String {
            note(["do": "type"].merging(mark) { $1 })
            app.typeText(text)
            note(["do": "typed"])
        } else if let what = s["wait"] as? String {
            if got(what) != nil { note(["do": "seen", "what": what].merging(mark) { $1 }) }
        } else if let what = s["gone"] as? String {
            let end = Date().addingTimeInterval(seconds)
            while Date() < end, app.descendants(matching: .any).matching(NSPredicate(format: "identifier == %@ OR label == %@", what, what)).firstMatch.exists { usleep(300_000) }
            note(["do": "gone", "what": what].merging(mark) { $1 })
        } else if let way = s["swipe"] as? String {
            let by = s["by"] as? Double ?? 0.35, x = s["x"] as? Double ?? 0.5, y = s["y"] as? Double ?? 0.55
            let d = ["up": CGVector(dx: 0, dy: -by), "down": CGVector(dx: 0, dy: by), "left": CGVector(dx: -by, dy: 0), "right": CGVector(dx: by, dy: 0)][way]!
            note(["do": "swipe", "x": x, "y": y, "dx": d.dx, "dy": d.dy].merging(mark) { $1 })
            app.coordinate(withNormalizedOffset: CGVector(dx: x, dy: y))
                .press(forDuration: 0.03, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: x + d.dx, dy: y + d.dy)), withVelocity: XCUIGestureVelocity(rawValue: 700), thenHoldForDuration: 0.15)
        } else if !mark.isEmpty { note(["do": "mark"].merging(mark) { $1 }) }
        if let rest = s["sleep"] as? Double { usleep(UInt32(rest * 1_000_000)) }
    }
}
