import Foundation

/// Links to what a project shows in a browser on the computer: `http://localhost:5173/`, or a page among its files (docs/site.md).
enum SiteLink {
    private static let hosts: Set<String> = ["localhost", "127.0.0.1", "0.0.0.0", "[::1]", "::1", mac]

    /// WebKit on macOS never asks a proxy for `localhost` itself, only for names under it: a Mac asks for its page by such a name (docs/site.md).
    private static let mac = "site.localhost"
    #if targetEnvironment(macCatalyst)
    static let host = mac
    #else
    static let host = "localhost"
    #endif

    /// Any of these names, as a proxy hears them.
    static func isOurs(_ host: String) -> Bool { host == "localhost" || host == mac }

    /// What the web view is to load for an address of `of`.
    static func inside(_ url: URL) -> URL {
        guard url.host() != host, var c = URLComponents(url: url, resolvingAgainstBaseURL: false) else { return url }
        c.host = host
        return c.url ?? url
    }

    /// The address as people write it; nil for any other link.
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
