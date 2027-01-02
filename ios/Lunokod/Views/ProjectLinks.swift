import SwiftUI
import UIKit

/// Known projects of the computer on the screen, so `#project` and exact `` `project` `` mentions
/// become clickable links that open that project (hgm-97ds7x).
@Observable final class ProjectRegistry {
    nonisolated(unsafe) static let shared = ProjectRegistry()

    /// Lowercased project name -> canonical project name.
    @ObservationIgnored private(set) var known: [String: String] = [:]
    /// Bumped only when the set of project names changes, so open views re-render once projects load.
    private(set) var revision = 0

    private init() {
        #if DEBUG
        if let raw = UserDefaults.standard.string(forKey: "demoProjects") {
            let names = raw.split(separator: ",").map { $0.trimmingCharacters(in: .whitespaces) }
            update(names)
        }
        #endif
    }

    func update(_ names: [String]) {
        var map: [String: String] = [:]
        for n in names where !n.isEmpty {
            let k = n.lowercased()
            if map[k] == nil { map[k] = n }
        }
        guard map != known else { return }
        known = map
        revision += 1
        TableBlock.clearCache()
    }
}

/// Project names in text (`#shop`, or exact inline code `` `shop` `` from older messages) are links
/// that open that project's chat (or draft if it has none yet).
enum ProjectLink {
    static let scheme = "hgm-project"
    static let color = Theme.violet
    /// Zero-width word joiner after `-`: keeps hyphenated project names on one line while using Exo 2's own `-` glyph.
    private static let joiner = "\u{2060}"

    /// Of the tasks' names too: whatever keeps a text ready goes by it.
    static var revision: Int { ProjectRegistry.shared.revision &+ TaskNames.shared.revision }
    static var known: [String: String] { ProjectRegistry.shared.known }

    static func update(_ names: [String]) { ProjectRegistry.shared.update(names) }

    static func url(_ name: String) -> URL {
        let encoded = name.addingPercentEncoding(withAllowedCharacters: .urlPathAllowed) ?? name
        return URL(string: scheme + ":" + encoded) ?? URL(string: scheme + ":project")!
    }

    /// The project name a link leads to; nil for any other link.
    static func of(_ url: URL) -> String? {
        guard url.scheme?.lowercased() == scheme else { return nil }
        let raw = String(url.absoluteString.dropFirst(scheme.count + 1))
        return raw.removingPercentEncoding ?? raw
    }

    @MainActor static func open(_ name: String) {
        Haptics.tap()
        hideKeyboard()
        Push.shared.openedProject = name
    }

    struct Match {
        let range: NSRange
        let name: String
        let hasHash: Bool
    }

    private static let hashRe = try! NSRegularExpression(
        pattern: #"(?:^|[^\p{L}\p{N}_/+=#-])(#([\p{L}\p{N}][\p{L}\p{N}._-]{0,63}))"#,
        options: []
    )

    /// Matches explicit `#project` mentions of known projects in plain text.
    static func matches(in s: String) -> [Match] {
        let known = ProjectRegistry.shared.known
        guard !known.isEmpty, s.contains("#") else { return [] }
        let ns = s as NSString
        var out: [Match] = []
        for m in hashRe.matches(in: s, range: NSRange(location: 0, length: ns.length)) {
            var full = m.range(at: 1)
            var nameRange = m.range(at: 2)
            var raw = ns.substring(with: nameRange)
            var canonical = known[raw.lowercased()]
            while canonical == nil, let last = raw.last, last == "." || last == "-" || last == "_" {
                raw.removeLast()
                full.length -= 1
                nameRange.length -= 1
                guard nameRange.length > 0 else { break }
                canonical = known[raw.lowercased()]
            }
            guard let name = canonical, let r = Range(full, in: s) else { continue }
            if r.upperBound < s.endIndex {
                let next = s[r.upperBound]
                if next.isLetter || next.isNumber || next == "_" || next == "-" || next == "/" { continue }
            }
            out.append(Match(range: full, name: name, hasHash: true))
        }
        return out
    }

    /// Quick check for views that only drop down to RichText when a markdown/plain text might have a project link.
    static func mightMatch(_ s: String) -> Bool {
        guard !ProjectRegistry.shared.known.isEmpty else { return false }
        if s.contains("`") { return true }
        return !matches(in: s).isEmpty
    }

    /// Links known projects in a text for a text view: explicit `#project` (in prose or alone in `code`),
    /// and exact inline-code `` `project` `` spans (for existing messages). Not inside another link or a longer `code`.
    static func link(_ s: NSMutableAttributedString, size: CGFloat) {
        let known = ProjectRegistry.shared.known
        guard !known.isEmpty, s.length > 0 else { return }
        let all = NSRange(location: 0, length: s.length)
        let ns = s.string as NSString
        var found: [Match] = []

        // Pass A: explicit #project-name (in prose or as the whole inline-code span)
        for m in matches(in: s.string) {
            if s.attribute(.link, at: m.range.location, effectiveRange: nil) != nil { continue }
            var span = NSRange()
            if s.attribute(.inlineCode, at: m.range.location, longestEffectiveRange: &span, in: all) != nil, span != m.range { continue }
            found.append(m)
        }

        // Pass B: exact inline code `project-name` (retroactive support for existing messages)
        s.enumerateAttribute(.inlineCode, in: all, options: []) { value, span, _ in
            guard value != nil, span.length >= 2 else { return }
            if s.attribute(.link, at: span.location, effectiveRange: nil) != nil { return }
            if found.contains(where: { NSIntersectionRange($0.range, span).length > 0 }) { return }
            let raw = ns.substring(with: span)
            guard let name = known[raw.lowercased()] else { return }
            found.append(Match(range: span, name: name, hasHash: false))
        }

        guard !found.isEmpty else { return }
        let linkColor = UIColor(color)
        let hashColor = linkColor.withAlphaComponent(0.65)
        let hashKern = 0.5 * Fonts.k

        for m in found.sorted(by: { $0.range.location > $1.range.location }) {
            let r = m.range
            let existingFont = s.attribute(.font, at: r.location, effectiveRange: nil) as? UIFont
            let bold = existingFont?.fontName.contains("Bold") == true || existingFont?.fontName.contains("SemiBold") == true
            let linkFont = Fonts.ui(size, bold ? .semibold : .medium)

            s.removeAttribute(.inlineCode, range: r)
            s.removeAttribute(.backgroundColor, range: r)
            s.removeAttribute(.underlineStyle, range: r)

            s.addAttributes([
                .link: url(m.name),
                .foregroundColor: linkColor,
                .font: linkFont,
            ], range: r)

            // Keep hyphenated project names whole on one line without U+2011 fallback spacing; stripped on copy via .taskMark.
            var dashAt: [Int] = []
            var idx = r.location
            for u in (s.string as NSString).substring(with: r).utf16 {
                if u == 45 { dashAt.append(idx) }
                idx += 1
            }
            for d in dashAt.reversed() {
                var at = s.attributes(at: d, effectiveRange: nil)
                at[.taskMark] = ""
                s.insert(NSAttributedString(string: joiner, attributes: at), at: d + 1)
            }

            if m.hasHash {
                s.addAttributes([.foregroundColor: hashColor, .kern: hashKern], range: NSRange(location: r.location, length: 1))
            } else {
                var at = s.attributes(at: r.location, effectiveRange: nil)
                at[.foregroundColor] = hashColor
                at[.kern] = hashKern
                at[.taskMark] = ""
                s.insert(NSAttributedString(string: "#", attributes: at), at: r.location)
            }
        }
    }

    static func whole(_ name: String) -> String { name.replacingOccurrences(of: "-", with: "-" + joiner) }

    /// A project link as a SwiftUI Text (`LinkedText`).
    static func label(_ raw: String, name: String, size: CGFloat, links: Bool) -> Text {
        let display = whole(raw.hasPrefix("#") ? String(raw.dropFirst()) : raw)
        let hash = Text("#").font(.ui(size, .medium)).kerning(0.5 * Fonts.k).foregroundStyle(color.opacity(0.65))
        if links {
            var k = AttributedString(display)
            k.link = url(name)
            k.foregroundColor = color
            k.font = .ui(size, .medium)
            var h = AttributedString("#")
            h.link = url(name)
            h.foregroundColor = color.opacity(0.65)
            h.font = .ui(size, .medium)
            return Text(h).kerning(0.5 * Fonts.k) + Text(k)
        }
        return hash + Text(display).font(.ui(size, .medium)).foregroundStyle(color)
    }
}

extension AppStore {
    /// Keeps `ProjectLink`'s registry in sync with the computer currently on screen.
    func syncProjectLinks() {
        guard self === Computers.shared.current else { return }
        var names = chats.compactMap { (!$0.isPlanning && !$0.isTopic && !$0.project.isEmpty) ? $0.project : nil }
        names += projects.map(\.name)
        ProjectLink.update(names)
    }
}
