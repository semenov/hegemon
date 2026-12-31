import SwiftUI

/// A picture of a question (backend/question_pictures.go): the computer keeps a copy of it, and a small one for the card. The question comes without
/// waiting for them.
struct QuestionPicture: Codable, Equatable, Identifiable, Sendable {
    var id: String
    var alt: String?
    /// The ready answer it stands for; none: it belongs to the whole question.
    var reply: String?
    var w: Double?
    var h: Double?
    /// The message in the chat shows it too.
    var inText: Bool?

    enum CodingKeys: String, CodingKey { case id, alt, reply, w, h, inText = "in_text" }

    /// Its shape, to keep its place while it comes.
    var size: CGSize { CGSize(width: max(w ?? 1, 1), height: max(h ?? 1, 1)) }
    var name: String { reply ?? alt ?? "" }

    /// Those of a notice in the feed, which has them among its parts.
    static func list(_ v: JSONValue?) -> [QuestionPicture] {
        guard let v, let data = try? JSONEncoder().encode(v) else { return [] }
        return (try? JSONDecoder().decode([QuestionPicture].self, from: data)) ?? []
    }

    /// A text without its Markdown images.
    static func without(_ text: String) -> String { taken(text).text }

    /// A ready answer without its picture; one that's only a picture is called as that is (the backend's replyOf).
    static func reply(_ raw: String) -> String {
        let t = taken(raw)
        guard let alt = t.alt else { return raw }
        let words = t.text.split(whereSeparator: \.isWhitespace).joined(separator: " ")
        return words.isEmpty ? alt : words
    }

    private static func taken(_ text: String) -> (text: String, alt: String?) {
        var out = "", rest = text[...], alt: String?
        while let m = rest.firstMatch(of: /!\[([^\]]*)\]\(/) {
            guard let t = LinkTarget.read(rest[m.range.upperBound...]) else {
                out += rest[..<m.range.upperBound]
                rest = rest[m.range.upperBound...]
                continue
            }
            alt = alt ?? m.1.trimmingCharacters(in: .whitespaces)
            out += rest[..<m.range.lowerBound]
            rest = rest[t.end...]
        }
        return (out + rest, alt)
    }
}

extension AppStore {
    /// The small one, for a card; opened, it's the whole.
    func picture(_ p: QuestionPicture, of entry: String) async throws -> ShownPicture {
        try await questionPictures.shown("small/" + p.id, for: .card, whole: (p.id, { [weak self] in try await self?.pictureBytes(p, of: entry, small: false) ?? Data() })) { [weak self] in
            guard let self else { throw CancellationError() }
            return try await pictureBytes(p, of: entry, small: true)
        }
    }

    /// The whole one as large as its card: a long sheet can be read there.
    func sharpPicture(_ p: QuestionPicture, of entry: String) async throws -> ShownPicture {
        try await questionPictures.shown(p.id, for: .card) { [weak self] in
            guard let self else { throw CancellationError() }
            return try await pictureBytes(p, of: entry, small: false)
        }
    }

    private func pictureBytes(_ p: QuestionPicture, of entry: String, small: Bool) async throws -> Data {
        let q = { (s: String) in s.addingPercentEncoding(withAllowedCharacters: .alphanumerics) ?? s }
        let data = try await call("GET", "/api/inbox/picture?id=\(q(entry))&p=\(q(p.id))" + (small ? "&small=1" : ""), timeout: 60)
        guard let json = try? JSONSerialization.jsonObject(with: data) as? [String: Any], let bytes = (json["data"] as? String).flatMap({ Data(base64Encoded: $0) }) else {
            throw StoreError.server(trc("The Mac sent no picture", "Мак не прислал картинку"))
        }
        return bytes
    }
}

/// A question's pictures as they come.
@MainActor @Observable final class QuestionShots {
    private(set) var got: [String: ShownPicture] = [:]
    private(set) var failed: Set<String> = []
    @ObservationIgnored private var sharp: Set<String> = []

    /// `whole`: then the whole ones take the small ones' place, where those are too small for the card.
    func load(_ list: [QuestionPicture], of entry: String, _ store: AppStore, whole: Bool = false) async {
        for p in list where got[p.id] == nil {
            do {
                got[p.id] = try await store.picture(p, of: entry)
                failed.remove(p.id)
            } catch {
                if Task.isCancelled { return }
                failed.insert(p.id)
            }
        }
        for p in list where whole && p.size.width > 800 && got[p.id] != nil && !sharp.contains(p.id) {
            guard let s = try? await store.sharpPicture(p, of: entry) else { continue }
            got[p.id] = s
            sharp.insert(p.id)
        }
    }
}
