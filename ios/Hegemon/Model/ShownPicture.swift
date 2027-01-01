import ImageIO
import UIKit

/// A picture where it's read: unpacked no bigger than its place there, which is what takes the memory (a phone's screenshot whole is 12 MB, a big
/// one 30). The whole one is unpacked when it's opened, and only for as long as it is (docs/chat-ui.md).
struct ShownPicture {
    enum Place {
        /// `card`: a question's, as wide as the text, a long sheet at that width too.
        /// `sent`: a message's own, a square filled by it.
        case answer, strip, card, sent

        /// How much of its own size it's shown at, in points.
        func scale(_ s: CGSize, width: CGFloat) -> CGFloat {
            switch self {
            case .answer: min(width / s.width, Self.tall / s.height)
            case .card: min(width / s.width, Self.longest / s.height)
            case .sent: max(Self.square / s.width, Self.square / s.height)
            case .strip: max(Self.stripWidth(s) / s.width, Self.stripTall / s.height)
            }
        }

        static let square: CGFloat = 88
        static let tall: CGFloat = 360, stripTall: CGFloat = 120, longest: CGFloat = 2000
        /// As wide as the picture's shape at that height, within reason.
        static func stripWidth(_ s: CGSize) -> CGFloat { s.height > 0 ? min(max(stripTall * s.width / s.height, 60), 280) : stripTall }
    }

    let small: UIImage
    /// The whole one's: what's laid out goes by it.
    let size: CGSize
    let whole: @MainActor () async -> UIImage?

    @MainActor init(_ data: Data, for place: Place, whole: @escaping @MainActor () async -> UIImage?) async throws {
        // The phone's width, or the reading column of an iPad and the Mac (`readable`).
        let screen = UIScreen.main, dots = max(screen.scale, 2)
        let column = UIDevice.current.userInterfaceIdiom == .phone ? min(screen.bounds.width, screen.bounds.height) : 820
        guard let (small, size) = await Unpacking.one.small(data, for: place, width: column, dots: dots) else {
            throw AppStore.StoreError.server(tr("This isn't a picture the phone can show", "Такую картинку телефон показать не может"))
        }
        (self.small, self.size, self.whole) = (small, size, whole)
    }

    static func small(_ data: Data, for place: Place, width: CGFloat, dots: CGFloat) -> (UIImage, CGSize)? {
        guard let src = CGImageSourceCreateWithData(data as CFData, [kCGImageSourceShouldCache: false] as CFDictionary),
              let p = CGImageSourceCopyPropertiesAtIndex(src, 0, nil) as? [CFString: Any],
              let w = p[kCGImagePropertyPixelWidth] as? CGFloat, let h = p[kCGImagePropertyPixelHeight] as? CGFloat, w > 0, h > 0 else { return nil }
        let turned = (p[kCGImagePropertyOrientation] as? Int ?? 1) > 4
        let size = turned ? CGSize(width: h, height: w) : CGSize(width: w, height: h)
        let side = max(w, h) * min(1, place.scale(size, width: width) * dots)
        let how: [CFString: Any] = [kCGImageSourceCreateThumbnailFromImageAlways: true, kCGImageSourceCreateThumbnailWithTransform: true,
                                    kCGImageSourceThumbnailMaxPixelSize: max(1, Int((side - 0.01).rounded(.up))), kCGImageSourceShouldCacheImmediately: true]
        return CGImageSourceCreateThumbnailAtIndex(src, 0, how as CFDictionary).map { (UIImage(cgImage: $0), size) }
    }
}

/// One at a time, off the main thread: a chat's pictures all come at once, and unpacked together they'd take for a moment what they no longer take after.
private actor Unpacking {
    static let one = Unpacking()

    func small(_ data: Data, for place: ShownPicture.Place, width: CGFloat, dots: CGFloat) -> (UIImage, CGSize)? {
        autoreleasepool { ShownPicture.small(data, for: place, width: width, dots: dots) }
    }
}

/// The latest used, up to so many bytes together; what's over goes, the longest unused first.
struct Latest<Value> {
    private var held: [(key: String, value: Value, bytes: Int)] = []
    let limit: Int

    init(limit: Int) { self.limit = limit }

    var bytes: Int { held.reduce(0) { $0 + $1.bytes } }

    mutating func get(_ key: String) -> Value? {
        guard let i = held.firstIndex(where: { $0.key == key }) else { return nil }
        let h = held.remove(at: i)
        held.append(h)
        return h.value
    }

    mutating func put(_ key: String, _ value: Value, bytes: Int) {
        held.removeAll { $0.key == key }
        held.append((key, value, bytes))
        var all = self.bytes
        while all > limit, held.count > 1 { all -= held.removeFirst().bytes }
    }

    mutating func clear() { held = [] }
}

/// The pictures of one chat: as they came, packed, so that opening one doesn't ask the computer again, and the small ones, for a card
/// folded and unfolded. Both have a limit and go when the phone is short of memory; then what's asked for comes from the computer anew.
@MainActor final class ChatPictures {
    private var packed = Latest<Data>(limit: 24 << 20)
    private var small = Latest<ShownPicture>(limit: 32 << 20)
    private var warned: NSObjectProtocol?

    init() {
        warned = NotificationCenter.default.addObserver(forName: UIApplication.didReceiveMemoryWarningNotification, object: nil, queue: .main) { [weak self] _ in
            MainActor.assumeIsolated { self?.clear() }
        }
    }

    deinit { if let warned { NotificationCenter.default.removeObserver(warned) } }

    func clear() {
        packed.clear()
        small.clear()
    }

    var bytes: Int { packed.bytes + small.bytes }

    /// Already here: shown at once, with nothing before it.
    func now(_ key: String) -> UIImage? { small.get(key)?.small }

    func data(_ key: String, _ load: () async throws -> Data) async throws -> Data {
        if let d = packed.get(key) { return d }
        let d = try await load()
        packed.put(key, d, bytes: d.count)
        return d
    }

    func shown(_ key: String, for place: ShownPicture.Place, unpack: @escaping (Data) -> UIImage? = { UIImage(data: $0) },
               whole: (key: String, load: @MainActor () async throws -> Data)? = nil, _ load: @escaping @MainActor () async throws -> Data) async throws -> ShownPicture {
        if let p = small.get(key) { return p }
        let p = try await ShownPicture(try await data(key, load), for: place) { [weak self] in
            guard let d = try? await self?.data(whole?.key ?? key, whole?.load ?? load) else { return nil }
            return await Task.detached { unpack(d) }.value
        }
        small.put(key, p, bytes: (p.small.cgImage?.bytesPerRow ?? 0) * (p.small.cgImage?.height ?? 0))
        return p
    }
}
