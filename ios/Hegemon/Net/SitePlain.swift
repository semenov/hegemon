import Foundation
import WebKit

/// A project's page without the proxy (docs/site.md): when the web view can't open it by its address, its files are asked for by a scheme of our own and
/// come through the same sealed connection, from the same handler on the computer. Not for a project's server: a scheme has no WebSocket and no cookies.
@MainActor
final class SitePlain: NSObject, WKURLSchemeHandler {
    nonisolated static let scheme = "hegemon-page"

    private let pipe: () -> SitePipe?
    private var going: [ObjectIdentifier: () -> Void] = [:]

    init(_ pipe: @escaping () -> SitePipe?) { self.pipe = pipe }

    /// The same page by our scheme; nil if it isn't the files' own.
    nonisolated static func url(_ url: URL) -> URL? {
        guard SiteLink.isOurs(url.host() ?? ""), url.scheme == "http", SiteLink.port(url) == 80, var c = URLComponents(url: url, resolvingAgainstBaseURL: false) else { return nil }
        (c.scheme, c.host, c.port) = (scheme, "localhost", nil)
        return c.url
    }

    func webView(_ v: WKWebView, start task: any WKURLSchemeTask) {
        let key = ObjectIdentifier(task)
        guard let pipe = pipe(), let url = task.request.url, let c = URLComponents(url: url, resolvingAgainstBaseURL: false) else {
            return task.didFailWithError(URLError(.cannotConnectToHost))
        }
        // 1.0: the answer comes whole, not in chunks, and the connection ends with it.
        var head = "\(task.request.httpMethod == "HEAD" ? "HEAD" : "GET") \(c.percentEncodedPath.isEmpty ? "/" : c.percentEncodedPath) HTTP/1.0\r\nHost: localhost\r\n"
        if let r = task.request.value(forHTTPHeaderField: "Range"), !r.contains(where: \.isNewline) { head += "Range: \(r)\r\n" }
        let answer = Answer()
        // The pieces come on the pipe's queue, and the main one keeps their order.
        let stop = pipe.get(Data((head + "\r\n").utf8)) { [weak self] piece in
            DispatchQueue.main.async { MainActor.assumeIsolated { self?.came(piece, answer, task, key, url) } }
        }
        going[key] = stop
    }

    func webView(_ v: WKWebView, stop task: any WKURLSchemeTask) { going.removeValue(forKey: ObjectIdentifier(task))?() }

    private final class Answer {
        var head: Data? = Data() // nil once it's been given
        var left: Int?
    }

    private func came(_ piece: Data?, _ a: Answer, _ task: any WKURLSchemeTask, _ key: ObjectIdentifier, _ url: URL) {
        guard going[key] != nil else { return } // stopped: the task may not be spoken to any more
        guard let piece else {
            going[key] = nil
            if a.head == nil, a.left ?? 0 <= 0 { task.didFinish() } else { task.didFailWithError(URLError(.networkConnectionLost)) }
            return
        }
        guard var head = a.head else { return give(piece, a, task) }
        head.append(piece)
        a.head = head
        guard let (status, fields, body) = Self.parse(head) else { return }
        a.head = nil
        if (301...308).contains(status), let to = fields["Location"] { // a scheme can't send elsewhere by itself
            let page = Data("<meta http-equiv=\"refresh\" content=\"0;url=\(to.replacingOccurrences(of: "\"", with: "%22"))\">".utf8)
            task.didReceive(HTTPURLResponse(url: url, statusCode: 200, httpVersion: nil, headerFields: ["Content-Type": "text/html"])!)
            task.didReceive(page)
            task.didFinish()
            going.removeValue(forKey: key)?()
            return
        }
        a.left = task.request.httpMethod == "HEAD" ? 0 : fields["Content-Length"].flatMap { Int($0) }
        task.didReceive(HTTPURLResponse(url: url, statusCode: status, httpVersion: "HTTP/1.1", headerFields: fields)!)
        if !body.isEmpty { give(body, a, task) }
    }

    private func give(_ d: Data, _ a: Answer, _ task: any WKURLSchemeTask) {
        a.left = a.left.map { $0 - d.count }
        task.didReceive(d)
    }

    /// An answer's beginning, once all of its head is there.
    nonisolated static func parse(_ d: Data) -> (status: Int, fields: [String: String], body: Data)? {
        guard let end = d.range(of: Data("\r\n\r\n".utf8)) else { return nil }
        let lines = String(decoding: d[..<end.lowerBound], as: UTF8.self).components(separatedBy: "\r\n")
        let first = lines[0].split(separator: " ")
        guard first.count > 1, let status = Int(first[1]) else { return nil }
        var fields: [String: String] = [:]
        for l in lines.dropFirst() {
            guard let colon = l.firstIndex(of: ":") else { continue }
            fields[String(l[..<colon])] = l[l.index(after: colon)...].trimmingCharacters(in: .whitespaces)
        }
        return (status, fields, Data(d[end.upperBound...]))
    }
}
