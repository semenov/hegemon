import Foundation

/// Links to what a project shows in a browser on the computer: `http://localhost:5173/`, or a page among its files (docs/site.md).
enum SiteLink {
    /// The server's API since when sites open (backend/relay.go).
    static let server = 15

    private static let hosts: Set<String> = ["localhost", "127.0.0.1", "0.0.0.0", "[::1]", "::1"]

    /// The address as the web view asks for it; nil for any other link.
    static func of(_ src: String) -> URL? {
        guard let c = URLComponents(string: src), let scheme = c.scheme?.lowercased(), scheme == "http" || scheme == "https",
              let host = c.host?.lowercased(), hosts.contains(host) else { return nil }
        var out = c
        (out.scheme, out.host, out.user, out.password) = (scheme, "localhost", nil, nil)
        return out.url
    }

    static func port(_ url: URL) -> Int { url.port ?? (url.scheme == "https" ? 443 : 80) }

    static func isPage(_ src: String) -> Bool {
        let path = src.components(separatedBy: CharacterSet(charactersIn: "#?")).first ?? src
        return ["html", "htm"].contains((path as NSString).pathExtension.lowercased())
    }

    private static let re = try! NSRegularExpression(
        pattern: #"(?<![\w/.@:-])(?:https?://)?(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1\]):\d{2,5}(?:/[^\s<>"'`|)\]}«»]*)?"#, options: .caseInsensitive)

    /// Those written without being made links, in `code` too, as agents mostly do.
    static func ranges(in s: String) -> [(NSRange, URL)] {
        guard s.contains(":"), s.contains("localhost") || s.contains("0.0.") || s.contains("[::1]") else { return [] }
        return re.matches(in: s, range: NSRange(s.startIndex..., in: s)).compactMap { m in
            var text = (s as NSString).substring(with: m.range)
            while let l = text.last, ".,;:!?…".contains(l) { text.removeLast() }
            let full = text.lowercased().hasPrefix("http") ? text : "http://" + text
            return of(full).map { (NSRange(location: m.range.location, length: (text as NSString).length), $0) }
        }
    }
}
