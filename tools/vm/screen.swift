// The virtual Mac's screen (tools/vm.sh, docs/vm.md): looks at it and presses what's written there, over the VNC that
// Apple's virtualization gives out on this Mac alone. So clicks and keys there are real ones, and no window opens here.
//
//   screen <vnc url> shot <file.png>
//   screen <vnc url> texts                      every text on the screen, with its place
//   screen <vnc url> qr                         what the QR code on the screen says
//   screen <vnc url> wait <text> [seconds]      until it's there; exit 1 if it doesn't come (30 s)
//   screen <vnc url> click <text>[#2] [seconds] waits for it, then clicks its middle; #2: the second from the top; or <x>,<y>
//                                               <text> @ <other>: the one in line with the lowest <other> (a dialog's button: Restart @ Cancel)
//   screen <vnc url> double <x>,<y>             a double click
//   screen <vnc url> right <x>,<y>              the right button
//   screen <vnc url> type <text>                US keyboard
//   screen <vnc url> key <cmd+q>                return, tab, esc, space, delete, up, down, left, right, f1..., a letter
//   screen <vnc url> drag <x>,<y> <x>,<y>       a wheel can't be turned there: a list is scrolled by its bar
//   screen <vnc url> where <text>[#2] [seconds] the middle of it: <x>,<y> and the text
//   screen <vnc url> record <file.mp4>          until it's interrupted; prints when it began, in seconds since 1970 (the film, docs/film.md)
import AVFoundation
import CommonCrypto
import CoreGraphics
import Foundation
import ImageIO
import UniformTypeIdentifiers
import Vision

func die(_ s: String) -> Never { FileHandle.standardError.write(Data("screen: \(s)\n".utf8)); exit(1) }

final class Screen {
    private let url: String
    private var fd: Int32 = -1
    private(set) var width = 0, height = 0
    private var pixels: [UInt8] = []

    init(_ url: String) { self.url = url; join() }

    private func join() {
        if fd >= 0 { close(fd) }
        guard let u = URLComponents(string: url), let port = u.port else { die("not a VNC address: \(url)") }
        fd = socket(AF_INET, SOCK_STREAM, 0)
        var to = sockaddr_in()
        to.sin_family = sa_family_t(AF_INET)
        to.sin_port = in_port_t(port).bigEndian
        to.sin_addr.s_addr = inet_addr(u.host == "localhost" ? "127.0.0.1" : u.host ?? "127.0.0.1")
        var wait = timeval(tv_sec: 20, tv_usec: 0)
        setsockopt(fd, SOL_SOCKET, SO_RCVTIMEO, &wait, socklen_t(MemoryLayout<timeval>.size))
        let ok = withUnsafePointer(to: &to) { $0.withMemoryRebound(to: sockaddr.self, capacity: 1) { connect(fd, $0, socklen_t(MemoryLayout<sockaddr_in>.size)) } }
        guard ok == 0 else { die("no screen at \(url): is the virtual Mac on?") }
        _ = read(12)
        send(Array("RFB 003.008\n".utf8))
        let kinds = read(Int(read(1)[0]))
        guard !kinds.isEmpty else { die("the screen refused the connection") }
        if kinds.contains(2) {
            send([2])
            send(sealed(read(16), Array((u.password ?? "").utf8)))
        } else { send([1]) }
        guard number(4) == 0 else { die("wrong password for the screen") }
        send([1]) // others may look too
        width = number(2); height = number(2)
        _ = read(16)
        _ = read(number(4))
        send([0, 0, 0, 0, 32, 24, 0, 1, 0, 255, 0, 255, 0, 255, 16, 8, 0, 0, 0, 0]) // BGRA
        send([2, 0, 0, 2] + be(0, 4) + be(-223, 4)) // raw; a change of size
    }

    /// VNC's own use of DES: the password's bits in each byte the other way round.
    private func sealed(_ challenge: [UInt8], _ password: [UInt8]) -> [UInt8] {
        let key = (0..<8).map { i -> UInt8 in
            let b = i < password.count ? password[i] : 0
            return (0..<8).reduce(0) { $0 | ((b >> UInt8($1)) & 1) << UInt8(7 - $1) }
        }
        var out = [UInt8](repeating: 0, count: 16), n = 0
        CCCrypt(CCOperation(kCCEncrypt), CCAlgorithm(kCCAlgorithmDES), CCOptions(kCCOptionECBMode), key, 8, nil, challenge, 16, &out, 16, &n)
        return out
    }

    private func be(_ n: Int, _ size: Int) -> [UInt8] { (0..<size).map { UInt8(truncatingIfNeeded: n >> (8 * (size - 1 - $0))) } }
    private func number(_ size: Int) -> Int { read(size).reduce(0) { $0 << 8 | Int($1) } }

    private func read(_ n: Int) -> [UInt8] {
        var out = [UInt8](repeating: 0, count: n), got = 0
        while got < n {
            let r = out.withUnsafeMutableBytes { Darwin.read(fd, $0.baseAddress! + got, n - got) }
            guard r > 0 else { die("the screen doesn't answer") }
            got += r
        }
        return out
    }

    private func send(_ b: [UInt8]) { if write(fd, b, b.count) != b.count { die("the connection to the screen is lost") } }

    func look() -> CGImage {
        pixels = [UInt8](repeating: 0, count: width * height * 4)
        send([3, 0] + be(0, 4) + be(width, 2) + be(height, 2))
        var whole = false, asked = 1
        while !whole {
            // While nothing moves there, a connection is answered only once: then a new one is.
            var there = pollfd(fd: fd, events: Int16(POLLIN), revents: 0)
            if poll(&there, 1, 700) == 0 {
                guard asked < 20 else { die("the screen doesn't answer") }
                asked += 1
                join()
                pixels = [UInt8](repeating: 0, count: width * height * 4) // it may have another size by now
                send([3, 0] + be(0, 4) + be(width, 2) + be(height, 2))
                continue
            }
            switch read(1)[0] {
            case 0:
                _ = read(1)
                for _ in 0..<number(2) {
                    let x = number(2), y = number(2), w = number(2), h = number(2), kind = Int32(truncatingIfNeeded: number(4))
                    if kind == -223 {
                        width = w; height = h
                        return look()
                    }
                    guard kind == 0 else { die("an encoding nobody asked for: \(kind)") }
                    let part = read(w * h * 4)
                    for row in 0..<h where y + row < height {
                        let to = ((y + row) * width + x) * 4
                        pixels.replaceSubrange(to..<to + w * 4, with: part[row * w * 4..<(row + 1) * w * 4])
                    }
                    whole = true
                }
            case 1: _ = read(3); _ = read(number(2) * 6)
            case 2: break
            case 3: _ = read(3); _ = read(number(4))
            case let k: die("a message nobody knows: \(k)")
            }
        }
        return picture()
    }

    private func picture() -> CGImage {
        let info = CGBitmapInfo.byteOrder32Little.rawValue | CGImageAlphaInfo.noneSkipFirst.rawValue
        return CGImage(width: width, height: height, bitsPerComponent: 8, bitsPerPixel: 32, bytesPerRow: width * 4, space: CGColorSpace(name: CGColorSpace.sRGB)!,
                       bitmapInfo: CGBitmapInfo(rawValue: info), provider: CGDataProvider(data: Data(pixels) as CFData)!, decode: nil, shouldInterpolate: false, intent: .defaultIntent)!
    }

    /// The screen as it is now, after what has changed in the given time, if anything has.
    func change(_ image: inout CGImage, _ milliseconds: Int32) -> Bool {
        if !waiting { send([3, 1] + be(0, 4) + be(width, 2) + be(height, 2)); waiting = true }
        var there = pollfd(fd: fd, events: Int16(POLLIN), revents: 0)
        guard poll(&there, 1, milliseconds) > 0 else { return false }
        image = read1() ?? image
        return true
    }
    private var waiting = false

    private func read1() -> CGImage? {
        switch read(1)[0] {
        case 0:
            waiting = false
            _ = read(1)
            for _ in 0..<number(2) {
                let x = number(2), y = number(2), w = number(2), h = number(2), kind = Int32(truncatingIfNeeded: number(4))
                guard kind == 0 else { if kind == -223, w == width, h == height { continue }; die("the screen changed its size") }
                let part = read(w * h * 4)
                for row in 0..<h where y + row < height {
                    let to = ((y + row) * width + x) * 4
                    pixels.replaceSubrange(to..<to + w * 4, with: part[row * w * 4..<(row + 1) * w * 4])
                }
            }
            return picture()
        case 1: _ = read(3); _ = read(number(2) * 6)
        case 2: break
        case 3: _ = read(3); _ = read(number(4))
        case let k: die("a message nobody knows: \(k)")
        }
        return nil
    }

    func pointer(_ x: Int, _ y: Int, _ buttons: UInt8) { send([5, buttons] + be(x, 2) + be(y, 2)); usleep(60_000) }

    func click(_ x: Int, _ y: Int) {
        pointer(x - 1, y, 0); pointer(x, y, 0); usleep(150_000)
        pointer(x, y, 1); usleep(60_000)
        pointer(x, y, 0); usleep(200_000)
    }

    func key(_ sym: Int, _ down: Bool) { send([4, down ? 1 : 0, 0, 0] + be(sym, 4)); usleep(25_000) }
}

struct Seen { let text: String; let box: CGRect } // the box in pixels from the top left

func texts(_ image: CGImage, _ find: String? = nil) -> [Seen] {
    let r = VNRecognizeTextRequest()
    r.recognitionLevel = .accurate
    r.recognitionLanguages = ["en-US", "ru-RU"]
    r.usesLanguageCorrection = false
    try? VNImageRequestHandler(cgImage: image).perform([r])
    let w = CGFloat(image.width), h = CGFloat(image.height)
    return (r.results ?? []).compactMap { o -> Seen? in
        guard let c = o.topCandidates(1).first else { return nil }
        var b = o.boundingBox
        if let find {
            guard let part = c.string.range(of: find, options: [.caseInsensitive, .diacriticInsensitive]) else { return nil }
            if let just = try? c.boundingBox(for: part) { b = just.boundingBox }
        }
        return Seen(text: c.string, box: CGRect(x: b.minX * w, y: (1 - b.maxY) * h, width: b.width * w, height: b.height * h))
    }
    .sorted { ($0.box.minY, $0.box.minX) < ($1.box.minY, $1.box.minX) }
}

let a = Array(CommandLine.arguments.dropFirst())
guard a.count >= 2 else { die("screen <vnc url> shot|texts|qr|wait|click|double|right|type|key|drag ...") }
let screen = Screen(a[0])
func arg(_ i: Int) -> String { a.count > i ? a[i] : { die("\(a[1]): something is missing") }() }
func point(_ s: String) -> (Int, Int)? { s.wholeMatch(of: /(\d+),(\d+)/).map { (Int($0.1)!, Int($0.2)!) } }

/// The text once it's on the screen; a button that says just that goes before a sentence with it inside.
func appears(_ what: String, _ seconds: Double) -> Seen {
    var text = what, nth = 1, beside: String?
    if let m = what.wholeMatch(of: /(.+) @ (.+)/) { text = String(m.1); beside = String(m.2) }
    if let m = what.wholeMatch(of: /(.+)#(\d)/) { text = String(m.1); nth = Int(m.2)! }
    let end = Date().addingTimeInterval(seconds)
    repeat {
        let image = screen.look(), all = texts(image, text)
        if let beside {
            if let by = texts(image, beside).last,
               let t = all.filter({ abs($0.box.midY - by.box.midY) < 20 && $0.box != by.box }).min(by: { abs($0.box.midX - by.box.midX) < abs($1.box.midX - by.box.midX) }) { return t }
            usleep(700_000)
            continue
        }
        let just = all.filter { $0.text.compare(text, options: [.caseInsensitive, .diacriticInsensitive]) == .orderedSame }
        let from = just.count >= nth ? just : all
        if from.count >= nth { return from[nth - 1] }
        usleep(700_000)
    } while Date() < end
    die("\"\(what)\" isn't on the screen")
}

/// A film of the screen, a picture whenever something has changed, with the time it was at.
func record(_ file: String) {
    let to = URL(fileURLWithPath: file)
    try? FileManager.default.removeItem(at: to)
    guard let writer = try? AVAssetWriter(outputURL: to, fileType: .mp4) else { die("can't write \(file)") }
    let input = AVAssetWriterInput(mediaType: .video, outputSettings: [AVVideoCodecKey: AVVideoCodecType.h264, AVVideoWidthKey: screen.width, AVVideoHeightKey: screen.height,
                                                                       AVVideoCompressionPropertiesKey: [AVVideoAverageBitRateKey: 40_000_000]])
    input.expectsMediaDataInRealTime = true
    let feed = AVAssetWriterInputPixelBufferAdaptor(assetWriterInput: input, sourcePixelBufferAttributes: [kCVPixelBufferPixelFormatTypeKey as String: kCVPixelFormatType_32BGRA,
                                                                                                           kCVPixelBufferWidthKey as String: screen.width, kCVPixelBufferHeightKey as String: screen.height])
    writer.add(input)
    guard writer.startWriting() else { die("can't write \(file): \(writer.error.map(String.init(describing:)) ?? "")") }
    writer.startSession(atSourceTime: .zero)
    var over = false
    let stops = [SIGINT, SIGTERM].map { s -> DispatchSourceSignal in
        signal(s, SIG_IGN)
        let d = DispatchSource.makeSignalSource(signal: s, queue: .global()); d.setEventHandler { over = true }; d.resume()
        return d
    }
    var image = screen.look()
    let from = Date()
    func add(_ image: CGImage, _ at: Double) {
        guard input.isReadyForMoreMediaData, let pool = feed.pixelBufferPool else { return }
        var made: CVPixelBuffer?
        CVPixelBufferPoolCreatePixelBuffer(nil, pool, &made)
        guard let b = made else { return }
        CVPixelBufferLockBaseAddress(b, [])
        CGContext(data: CVPixelBufferGetBaseAddress(b), width: image.width, height: image.height, bitsPerComponent: 8, bytesPerRow: CVPixelBufferGetBytesPerRow(b), space: CGColorSpace(name: CGColorSpace.sRGB)!,
                  bitmapInfo: CGBitmapInfo.byteOrder32Little.rawValue | CGImageAlphaInfo.noneSkipFirst.rawValue)?.draw(image, in: CGRect(x: 0, y: 0, width: image.width, height: image.height))
        CVPixelBufferUnlockBaseAddress(b, [])
        feed.append(b, withPresentationTime: CMTime(seconds: at, preferredTimescale: 6000))
    }
    add(image, 0)
    print(from.timeIntervalSince1970); fflush(stdout)
    var last = 0.0, owed = false
    while !over {
        let changed = screen.change(&image, 30)
        let now = Date().timeIntervalSince(from)
        // Thirty a second at most; and one a second when nothing moves, so that its end is where it was stopped.
        if changed { owed = true }
        if owed && now - last >= 0.03 || now - last >= 1 { add(image, now); last = now; owed = false }
    }
    add(image, Date().timeIntervalSince(from))
    input.markAsFinished()
    let done = DispatchSemaphore(value: 0)
    writer.finishWriting { done.signal() }
    done.wait()
    withExtendedLifetime(stops) {}
    if writer.status != .completed { die("the film broke off: \(writer.error.map(String.init(describing:)) ?? "")") }
}

let symbols = ["return": 0xff0d, "tab": 0xff09, "esc": 0xff1b, "space": 0x20, "delete": 0xff08, "up": 0xff52, "down": 0xff54, "left": 0xff51, "right": 0xff53,
               "cmd": 0xffe9, "shift": 0xffe1, "ctrl": 0xffe3, "opt": 0xffe7] // Apple's server takes Alt for Command, Meta for Option
let shifted = Set("~!@#$%^&*()_+{}|:\"<>?ABCDEFGHIJKLMNOPQRSTUVWXYZ")

switch a[1] {
case "shot":
    let to = URL(fileURLWithPath: arg(2)) as CFURL
    guard let d = CGImageDestinationCreateWithURL(to, UTType.png.identifier as CFString, 1, nil) else { die("can't write \(arg(2))") }
    CGImageDestinationAddImage(d, screen.look(), nil)
    if !CGImageDestinationFinalize(d) { die("can't write \(arg(2))") }
case "texts":
    for t in texts(screen.look()) { print("\(Int(t.box.midX)),\(Int(t.box.midY))\t\(t.text)") }
case "qr":
    let r = VNDetectBarcodesRequest()
    r.symbologies = [.qr]
    try? VNImageRequestHandler(cgImage: screen.look()).perform([r])
    guard let said = r.results?.compactMap(\.payloadStringValue).first else { die("no QR code on the screen") }
    print(said)
case "where":
    let t = appears(arg(2), a.count > 3 ? Double(a[3]) ?? 30 : 30)
    print("\(Int(t.box.midX)),\(Int(t.box.midY))\t\(t.text)")
case "record": record(arg(2))
case "wait":
    print(appears(arg(2), a.count > 3 ? Double(a[3]) ?? 30 : 30).text)
case "click":
    if let (x, y) = point(arg(2)) { screen.click(x, y) } else {
        let t = appears(arg(2), a.count > 3 ? Double(a[3]) ?? 30 : 30)
        screen.click(Int(t.box.midX), Int(t.box.midY))
        print(t.text)
    }
case "type":
    for c in arg(2) {
        guard let v = c.unicodeScalars.first?.value, v < 128 else { die("only what a US keyboard has") }
        let sym = c == "\n" ? 0xff0d : Int(v)
        if shifted.contains(c) { screen.key(0xffe1, true) }
        screen.key(sym, true); screen.key(sym, false)
        if shifted.contains(c) { screen.key(0xffe1, false) }
    }
case "key":
    let keys = arg(2).split(separator: "+").map { k -> Int in
        if let s = symbols[String(k)] { return s }
        if k.count > 1, k.first == "f", let n = Int(k.dropFirst()) { return 0xffbd + n }
        return Int(k.unicodeScalars.first!.value)
    }
    keys.forEach { screen.key($0, true) }
    keys.reversed().forEach { screen.key($0, false) }
case "right": // the right button; the menu it opens
    guard let (x, y) = point(arg(2)) else { die("right <x>,<y>") }
    screen.pointer(x, y, 0); screen.pointer(x, y, 4); usleep(120_000); screen.pointer(x, y, 0)
case "double": // a word selected, by both clicks of one connection: two commands are too slow for it
    guard let (x, y) = point(arg(2)) else { die("double <x>,<y>") }
    screen.pointer(x, y, 0)
    for _ in 1...2 { screen.pointer(x, y, 1); screen.pointer(x, y, 0) }
case "drag":
    guard let (x, y) = point(arg(2)), let (x2, y2) = point(arg(3)) else { die("drag <x>,<y> <x>,<y>") }
    screen.pointer(x, y, 0); screen.pointer(x, y, 1)
    // As a hand does: a file let go the moment it comes is held over the window and never dropped.
    for i in 1...10 { screen.pointer(x + (x2 - x) * i / 10, y + (y2 - y) * i / 10, 1); usleep(60_000) }
    usleep(700_000)
    screen.pointer(x2, y2, 0)
default: die("unknown \(a[1])")
}
usleep(100_000) // the last of it on its way
