import XCTest

/// Walks the app by hand, from a shell, without building anew for each step: `tools/drive.sh` writes commands, this carries them out.
/// LUNOKOD_DRIVE=<folder>: a file `do` there is a list of lines, taken away once read; what came of each goes to `done`. See `run` for the words.
final class Drive: XCTestCase {
    private var app: XCUIApplication!

    private func find(_ s: String) -> XCUIElement? {
        let all = app.descendants(matching: .any)
        for q in [all.matching(identifier: s), all.matching(NSPredicate(format: "label == %@", s)), all.matching(NSPredicate(format: "label CONTAINS %@", s))] {
            let n = min(q.count, 12)
            for i in 0..<n where q.element(boundBy: i).isHittable { return q.element(boundBy: i) }
        }
        return nil
    }

    @MainActor private func run(_ line: String, _ dir: String) -> String {
        let (word, rest) = { (String($0.first ?? ""), $0.count > 1 ? String($0[1]) : "") }(line.split(separator: " ", maxSplits: 1))
        switch word {
        case "launch": // launch <arguments, by |>
            app?.terminate()
            app = XCUIApplication()
            app.launchArguments = rest.split(separator: "|").map(String.init)
            app.launch()
        case "safari": // safari [<address>]: what follows is done there, till "launch" or "app"
            app = XCUIApplication(bundleIdentifier: "com.apple.mobilesafari")
            if let u = URL(string: rest), !rest.isEmpty { app.open(u) } else { app.activate() }
        case "app": app = XCUIApplication(); app.activate()
        case "tap", "hold": // tap <identifier, label or a part of it>
            for _ in 0..<6 {
                if let e = find(rest) { word == "tap" ? e.tap() : e.press(forDuration: 1.2); return "ok" }
                usleep(400_000)
            }
            return "NOT FOUND"
        case "at": // at <x> <y>, points
            let p = rest.split(separator: " ").compactMap { Double($0) }
            app.coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: p[0], dy: p[1])).tap()
        case "double": // double <x> <y>
            let p = rest.split(separator: " ").compactMap { Double($0) }
            app.coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: p[0], dy: p[1])).doubleTap()
        case "drag": // drag <x> <y> <x> <y> [<points a second> [<seconds held at the end>]]
            let p = rest.split(separator: " ").compactMap { Double($0) }, zero = app.coordinate(withNormalizedOffset: .zero)
            zero.withOffset(CGVector(dx: p[0], dy: p[1])).press(forDuration: 0.02, thenDragTo: zero.withOffset(CGVector(dx: p[2], dy: p[3])), withVelocity: XCUIGestureVelocity(p.count > 4 ? p[4] : 600), thenHoldForDuration: p.count > 5 ? p[5] : 0)
        case "pinch": // pinch <scale>, over the middle
            let k = Double(rest) ?? 2
            app.pinch(withScale: k, velocity: k > 1 ? 3 : -3)
        case "to": // to <identifier or words>: scrolls down till it's on the screen
            for _ in 0..<12 { if find(rest) != nil { return "ok" }; app.swipeUp(velocity: .slow) }
            return "NOT FOUND"
        case "up": app.swipeUp(velocity: rest == "slow" ? .slow : .default)
        case "down": app.swipeDown(velocity: rest == "slow" ? .slow : .default)
        case "left": (find(rest) ?? app).swipeLeft()
        case "right": (find(rest) ?? app).swipeRight()
        case "drag": // drag <x> <y> <x> <y>, points; from x 1 it's the gesture back
            let p = rest.split(separator: " ").compactMap { Double($0) }, zero = app.coordinate(withNormalizedOffset: .zero)
            zero.withOffset(CGVector(dx: p[0], dy: p[1])).press(forDuration: 0.02, thenDragTo: zero.withOffset(CGVector(dx: p[2], dy: p[3])), withVelocity: .default, thenHoldForDuration: 0.3)
        case "close": // a sheet, pulled down by its top
            app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.12)).press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.98)))
        case "back": app.navigationBars.buttons.firstMatch.tap()
        case "type": app.typeText(rest)
        case "fold": // fold <degrees>: an iPhone Duo's hinge, 0 closed, 180 open
            guard let hinge = XCUIDevice.shared.hinge else { return "NO HINGE" }
            hinge.angle = (Double(rest) ?? 0) * .pi / 180
        case "turn": // turn up|left|right|over
            XCUIDevice.shared.orientation = ["left": .landscapeLeft, "right": .landscapeRight, "over": .portraitUpsideDown][rest] ?? .portrait
        case "sleep": usleep(UInt32((Double(rest) ?? 1) * 1_000_000))
        case "shot":
            usleep(700_000)
            try? XCUIScreen.main.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: "\(dir)/\(rest).png"))
        case "tree": try? app.debugDescription.write(toFile: "\(dir)/\(rest).txt", atomically: true, encoding: .utf8)
        default: return "?"
        }
        return "ok"
    }

    @MainActor func testDrive() throws {
        guard let dir = ProcessInfo.processInfo.environment["LUNOKOD_DRIVE"] else { throw XCTSkip("LUNOKOD_DRIVE not set") }
        continueAfterFailure = true
        app = XCUIApplication()
        var quiet = Date()
        while Date().timeIntervalSince(quiet) < 900 { // left alone, it ends by itself
            guard let text = try? String(contentsOfFile: dir + "/do", encoding: .utf8) else { usleep(200_000); continue }
            try? FileManager.default.removeItem(atPath: dir + "/do")
            var out = ""
            for line in text.split(separator: "\n").map(String.init) where !line.isEmpty {
                if line == "end" { return }
                let r = run(line, dir)
                if r != "ok" { out += "\(line): \(r)\n" }
            }
            try? (out.isEmpty ? "ok\n" : out).write(toFile: dir + "/done", atomically: true, encoding: .utf8)
            quiet = Date()
        }
    }
}
