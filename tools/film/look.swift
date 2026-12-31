// Finds words in pictures (docs/film.md): look <words, one per line, a file> <picture>... prints "<picture>\t<word>\t<the line it's in>".
import CoreGraphics
import Foundation
import ImageIO
import Vision

let words = try! String(contentsOfFile: CommandLine.arguments[1], encoding: .utf8).split(separator: "\n").map { $0.lowercased() }
let files = Array(CommandLine.arguments.dropFirst(2)), lock = NSLock()
let gate = DispatchQueue(label: "look", attributes: .concurrent), few = DispatchSemaphore(value: 4), all = DispatchGroup()
for f in files {
    few.wait()
    gate.async(group: all) {
        defer { few.signal() }
        autoreleasepool {
            guard let s = CGImageSourceCreateWithURL(URL(fileURLWithPath: f) as CFURL, nil), let i = CGImageSourceCreateImageAtIndex(s, 0, nil) else { print("\(f)\t?\tnot a picture"); return }
            let r = VNRecognizeTextRequest(); r.recognitionLevel = .accurate; r.usesLanguageCorrection = false; r.recognitionLanguages = ["ru-RU", "en-US"]
            do { try VNImageRequestHandler(cgImage: i).perform([r]) } catch { print("\(f)\t?\t\(error)"); return }
            for t in (r.results ?? []).compactMap({ $0.topCandidates(1).first?.string }) {
                let low = t.lowercased()
                for w in words where low.range(of: w == "<cyrillic>" ? "[\\p{Cyrillic}]{3}" : "(?<![\\p{L}\\d])" + NSRegularExpression.escapedPattern(for: w), options: .regularExpression) != nil { lock.lock(); print("\(f)\t\(w)\t\(t)"); lock.unlock() }
            }
        }
    }
}
all.wait()
