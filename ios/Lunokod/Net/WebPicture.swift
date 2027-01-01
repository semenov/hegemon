import ImageIO
import UIKit

/// A picture at a web address that an answer shows. The phone asks for it only after a tap.
@MainActor
struct WebPicture {
    static let limit = 20 << 20
    private static let pixels = 100_000_000, side = 4096
    /// Those tapped since the app opened: shown again without a word.
    private static var taps: Set<String> = []

    let url: URL
    /// As it's asked: a name in other letters comes as xn--…, so one can't pass for another.
    let host: String

    init?(_ src: String) {
        guard let url = URL(string: src), let scheme = url.scheme?.lowercased(), scheme == "https" || scheme == "http",
              let host = url.host(percentEncoded: true), !host.isEmpty else { return nil }
        (self.url, self.host) = (url, host)
    }

    var allowed: Bool { Self.taps.contains(url.absoluteString) }
    func allow() { Self.taps.insert(url.absoluteString) }

    /// As it came, once it's known to be a picture that isn't too big.
    func load() async throws -> Data {
        guard allowed else { throw CancellationError() } // nobody but the tap asks for it
        let data = try await Fetch.data(url, limit: Self.limit)
        guard await Task.detached(operation: { Self.fits(data) != nil }).value else {
            throw AppStore.StoreError.server(tr("This isn't a picture the phone can show", "Такую картинку телефон показать не может"))
        }
        return data
    }

    /// Few bytes can unpack into gigabytes: its size is looked at first.
    nonisolated private static func fits(_ data: Data) -> (CGImageSource, side: Int)? {
        guard let src = CGImageSourceCreateWithData(data as CFData, nil),
              let p = CGImageSourceCopyPropertiesAtIndex(src, 0, nil) as? [CFString: Any],
              let w = p[kCGImagePropertyPixelWidth] as? Int, let h = p[kCGImagePropertyPixelHeight] as? Int,
              w > 0, h > 0, w <= pixels, h <= pixels, w * h <= pixels else { return nil }
        return (src, max(w, h))
    }

    /// The whole one, unpacked no bigger than a screen needs.
    nonisolated static func image(_ data: Data) -> UIImage? {
        guard let (src, longest) = fits(data) else { return nil }
        let how: [CFString: Any] = [kCGImageSourceCreateThumbnailFromImageAlways: true, kCGImageSourceCreateThumbnailWithTransform: true,
                                    kCGImageSourceThumbnailMaxPixelSize: min(longest, side)]
        return CGImageSourceCreateThumbnailAtIndex(src, 0, how as CFDictionary).map { UIImage(cgImage: $0) }
    }

    /// Stops at the limit whatever the server says of the length, and keeps no cookies.
    private final class Fetch: NSObject, URLSessionDataDelegate, @unchecked Sendable {
        private let limit: Int
        private var got = Data(), failure: Error?
        private var done: CheckedContinuation<Data, Error>?

        private init(_ limit: Int) { self.limit = limit }

        static func data(_ url: URL, limit: Int) async throws -> Data {
            let f = Fetch(limit), q = OperationQueue()
            q.maxConcurrentOperationCount = 1
            let c = URLSessionConfiguration.ephemeral
            c.timeoutIntervalForRequest = 30
            c.timeoutIntervalForResource = 120
            let session = URLSession(configuration: c, delegate: f, delegateQueue: q)
            defer { session.finishTasksAndInvalidate() }
            let task = session.dataTask(with: url)
            return try await withTaskCancellationHandler {
                try await withCheckedThrowingContinuation { f.done = $0; task.resume() }
            } onCancel: { task.cancel() }
        }

        private func tooBig() -> Bool {
            failure = AppStore.StoreError.server(tr("The picture is over \(limit >> 20) MB", "Картинка больше \(limit >> 20) МБ"))
            return true
        }

        func urlSession(_ s: URLSession, dataTask: URLSessionDataTask, didReceive r: URLResponse, completionHandler go: @escaping (URLSession.ResponseDisposition) -> Void) {
            let status = (r as? HTTPURLResponse)?.statusCode ?? 200
            if status != 200 {
                failure = AppStore.StoreError.server(tr("The site didn't give the picture (\(status))", "Сайт не отдал картинку (\(status))"))
                return go(.cancel)
            }
            go(r.expectedContentLength > Int64(limit) && tooBig() ? .cancel : .allow)
        }

        func urlSession(_ s: URLSession, dataTask: URLSessionDataTask, didReceive d: Data) {
            got.append(d)
            if got.count > limit, tooBig() { got = Data(); dataTask.cancel() }
        }

        func urlSession(_ s: URLSession, task: URLSessionTask, didCompleteWithError e: Error?) {
            if let e = failure ?? e { done?.resume(throwing: (e as? URLError)?.code == .cancelled ? CancellationError() : e) } else { done?.resume(returning: got) }
            done = nil
        }
    }
}
