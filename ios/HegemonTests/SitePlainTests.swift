import XCTest
@testable import Hegemon

/// A page's way past the proxy (docs/site.md).
final class SitePlainTests: XCTestCase {
    func testAddress() {
        XCTAssertEqual(SitePlain.url(URL(string: "http://site.localhost/docs/my%20page.html#top")!)?.absoluteString, "hegemon-page://localhost/docs/my%20page.html#top")
        XCTAssertNil(SitePlain.url(URL(string: "http://site.localhost:5173/")!)) // a server's
        XCTAssertNil(SitePlain.url(URL(string: "http://example.com/a")!))
        XCTAssertEqual(SitePlace.address(URL(string: "hegemon-page://localhost/docs/my%20page.html"), page: true), "docs/my page.html")
        XCTAssertEqual(SiteLink.inside(SiteLink.of("http://localhost:5173/x")!).absoluteString, "http://site.localhost:5173/x")
    }

    func testAnswer() throws {
        let all = Data("HTTP/1.0 200 OK\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 4\r\n\r\na\r\nb".utf8)
        XCTAssertNil(SitePlain.parse(all.prefix(40)))
        let a = try XCTUnwrap(SitePlain.parse(all))
        XCTAssertEqual(a.status, 200)
        XCTAssertEqual(a.fields, ["Content-Type": "text/html; charset=utf-8", "Content-Length": "4"])
        XCTAssertEqual(a.body, Data("a\r\nb".utf8))
    }
}
