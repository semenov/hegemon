import XCTest

/// A project's sites opened from its chat and a task's report (docs/site.md, Trying it): with tools/site.sh running.
/// LUNOKOD_SHOTS=<dir> saves screenshots there, LUNOKOD_WEB=<the project's web folder> changes a module on the go. SLOW=1: over a slow wire. LUNOKOD_RU=1.
/// NOPROXY=1: testPage by the way without the proxy.
final class SiteLook: XCTestCase {
    private let env = ProcessInfo.processInfo.environment
    private var app: XCUIApplication!
    private let chat = "aaaaaaa9-1111-4222-8333-444444444444"

    override func setUpWithError() throws {
        continueAfterFailure = true
        guard env["LUNOKOD_SHOTS"] != nil else { throw XCTSkip("LUNOKOD_SHOTS not set") }
        app = XCUIApplication()
        app.launchArguments = ["-directAsked", "YES", "-openChat", chat] + (env["LUNOKOD_RU"] == nil ? [] : ["-AppleLanguages", "(ru)"]) + (env["NOPROXY"] == nil ? [] : ["-siteNoProxy", "YES"])
        app.launch()
        let allow = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow"] // notifications, after a fresh install
        if allow.waitForExistence(timeout: 4) { allow.tap() }
    }

    private func shot(_ name: String) {
        try? app.screenshot().pngRepresentation.write(to: URL(fileURLWithPath: env["LUNOKOD_SHOTS"]!).appendingPathComponent("site-" + name + ".png"))
    }

    private func open(_ words: String) {
        let link = app.links[words].firstMatch
        XCTAssertTrue(link.waitForExistence(timeout: 25), "no link \(words)")
        sleep(1)
        let all = app.links.matching(identifier: words).allElementsBoundByIndex
        (all.last { $0.isHittable } ?? link).tap() // a task's page has the chat under it, with the same link
        XCTAssertTrue(app.buttons["site.close"].waitForExistence(timeout: 8), "\(words) didn't open")
    }

    private func close() {
        app.buttons["site.close"].tap()
        XCTAssertTrue(app.buttons["site.close"].waitForNonExistence(timeout: 5))
    }

    private func says(_ words: String, _ timeout: Double = 20) {
        let t = app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", words)).firstMatch
        XCTAssertTrue(t.waitForExistence(timeout: timeout), "not there: \(words)")
    }

    /// A page as it lies among the files.
    func testPage() {
        open("страница")
        says("Built page"); says("script: works"); says("secrets: 403")
        shot("page")
        app.links["Second page"].firstMatch.tap()
        says("Second page")
        XCTAssertTrue(app.buttons["site.back"].waitForExistence(timeout: 5))
        app.buttons["site.back"].tap()
        says("script: works")
        close()
    }

    /// Not running, started by a tap, looked at, gone to the background and back, opened again.
    func testVite() {
        let slow = env["SLOW"] != nil
        open("магазин")
        let start = app.buttons["site.start"]
        if start.waitForExistence(timeout: 8) { shot("stopped"); start.tap() }
        says("Hello from Vite", slow ? 120 : 40); says("foreign: refused")
        shot(slow ? "vite-slow" : "vite")
        if slow { close(); return }
        says("big: 9000000", 60)
        if let web = env["LUNOKOD_WEB"] {
            let f = web + "/text.js"
            try? "export const text = 'Changed on the go'\n".write(toFile: f, atomically: true, encoding: .utf8)
            says("Changed on the go"); says("socket: works")
            XCUIDevice.shared.press(.home)
            sleep(40)
            app.activate()
            sleep(4)
            try? "export const text = 'After the background'\n".write(toFile: f, atomically: true, encoding: .utf8)
            says("After the background", 30)
            shot("back")
            try? "export const text = 'Hello from Vite'\n".write(toFile: f, atomically: true, encoding: .utf8)
        }
        app.links["Get the file"].firstMatch.tap()
        XCTAssertTrue(app.staticTexts["site.word"].waitForExistence(timeout: 10))
        shot("download")
        close()
        open("localhost:5183") // written as code, not as a link
        says("Hello from Vite")
        close()
    }

    func testCannot() {
        open("чужой"); XCTAssertTrue(app.staticTexts["site.why"].waitForExistence(timeout: 10)); shot("foreign")
        XCTAssertFalse(app.webViews.firstMatch.exists); close()
        open("забытый"); XCTAssertTrue(app.buttons["site.ask"].waitForExistence(timeout: 10)); shot("unknown"); close()
        open("сломанный")
        let start = app.buttons["site.start"]
        XCTAssertTrue(start.waitForExistence(timeout: 10)); start.tap()
        says("no such module", 40); shot("failed"); close()
    }

    /// A place shown on a page: the tap presses nothing there, a second one moves the outline, and it goes to the chat; from a report to its task.
    func testPlace() {
        for report in [false, true] {
            app.terminate()
            app.launchArguments = (report ? ["-demoTask", chat + "/T-hgm-site22"] : ["-openChat", chat]) + (env["LUNOKOD_RU"] == nil ? [] : ["-AppleLanguages", "(ru)"]) + (env["NOPROXY"] == nil ? [] : ["-siteNoProxy", "YES"])
            app.launch()
            open("страница"); says("script: works")
            let web = app.webViews.firstMatch, box = app.descendants(matching: .any)["composer.quote"].firstMatch
            let link = web.links["Second page"].firstMatch.frame, head = web.staticTexts["Built page"].firstMatch.frame
            func tap(_ f: CGRect) {
                web.coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: f.minX + 20 - web.frame.minX, dy: f.midY - web.frame.minY)).tap()
            }
            app.buttons["site.point"].tap()
            if !report { shot("place-hint") }
            tap(head)
            XCTAssertTrue(box.waitForExistence(timeout: 10)); XCTAssertTrue(box.label.contains("h1"), box.label)
            tap(link)
            XCTAssertTrue(app.descendants(matching: .any).matching(NSPredicate(format: "identifier == 'composer.quote' AND label CONTAINS '> a'")).firstMatch.waitForExistence(timeout: 10), box.label)
            says("Built page") // the link wasn't followed
            shot(report ? "place-task" : "place")
            let field = app.textFields["composer.field.site"]
            field.tap(); field.typeText("This link is crooked")
            if !report { shot("place-typing") }
            app.buttons["composer.send.site"].tap()
            XCTAssertTrue(app.descendants(matching: .any)["about.sent"].firstMatch.waitForExistence(timeout: 20))
            shot(report ? "place-task-sent" : "place-sent")
            app.links["Second page"].firstMatch.tap() // a page again
            says("Second page")
            close()
            let words = NSPredicate(format: "label CONTAINS %@ OR value CONTAINS %@", "This link is crooked", "This link is crooked")
            XCTAssertTrue(app.descendants(matching: .any).matching(words).firstMatch.waitForExistence(timeout: 20))
            sleep(2); shot(report ? "place-in-task" : "place-in-chat")
        }
    }

    func testReport() {
        app.terminate()
        app.launchArguments = ["-demoTask", chat + "/T-hgm-site22"] + (env["LUNOKOD_RU"] == nil ? [] : ["-AppleLanguages", "(ru)"]) + (env["NOPROXY"] == nil ? [] : ["-siteNoProxy", "YES"])
        app.launch()
        open("страница"); says("Built page"); shot("report"); close()
    }
}
