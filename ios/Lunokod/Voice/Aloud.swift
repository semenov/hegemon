import AVFoundation
import MediaPlayer
import NaturalLanguage
import SwiftUI

/// What of an answer is said, and in which voice (docs/dictation.md, Answers read aloud).
enum AloudText {
    struct Piece: Equatable {
        var text: String
        var tongue: Tongue
        /// Seconds of silence after it.
        var pause: Double = 0
    }

    static func pieces(_ markdown: String, interface: Tongue = Language.shared.tongue) -> [Piece] {
        let all = lines(MD.parse(markdown))
        let tongue = tongue(of: all.map(\.text).joined(separator: "\n"), interface: interface)
        return all.flatMap { line -> [Piece] in
            var out = switch tongue {
            case .russian: split(line.text)
            case .english: [Piece(text: line.text, tongue: .english)]
            default: splitRussian(line.text, tongue)
            }
            if !out.isEmpty { out[out.count - 1].pause = line.pause }
            return out
        }
    }

    /// The language of a whole answer. Japanese and Korean go by their letters: the recognizer calls "main에 push 했습니다" English. Between the others it
    /// decides; when it's in doubt, it's the interface's language, and with the Russian one English, since there's hardly a Russian letter then.
    static func tongue(of s: String, interface: Tongue) -> Tongue {
        func count(_ ranges: ClosedRange<UInt32>...) -> Int { s.unicodeScalars.count { c in ranges.contains { $0.contains(c.value) } } }
        let latin = s.matches(of: /[A-Za-zÀ-ɏ]+/).count, russian = s.matches(of: /[Ѐ-ӿ]+/).count
        let kana = count(0x3041...0x30FA), hangul = count(0xAC00...0xD7A3), han = count(0x4E00...0x9FFF)
        // One such letter is about as much as a word.
        if kana + hangul + han > latin + russian { return hangul > kana + han ? .korean : .japanese }
        // A Russian answer has English words in it, one in another language at most quotes a Russian word.
        if russian > 0, latin <= russian * 2 { return .russian }
        let known: [NLLanguage: Tongue] = [.english: .english, .german: .german, .french: .french, .spanish: .spanish, .portuguese: .portuguese]
        let r = NLLanguageRecognizer()
        r.languageConstraints = Array(known.keys)
        r.processString(s.replacing(/[Ѐ-ӿ]+/, with: " "))
        let best = r.languageHypotheses(withMaximum: 1).first.flatMap { $0.value >= 0.8 ? known[$0.key] : nil }
        if russian > 0 { return best == nil || best == .english ? .russian : best! }
        return best ?? (interface == .russian ? .english : interface)
    }

    private struct Line { var text: String, pause: Double }

    /// No code, tables or pictures.
    private static func lines(_ blocks: [MD.Block]) -> [Line] {
        blocks.flatMap { b -> [Line] in
            switch b {
            case .paragraph(let s): return s.components(separatedBy: "\n").map { Line(text: clean($0), pause: 0.35) }
            case .heading(_, let s): return [Line(text: clean(s), pause: 0.5)]
            case .list(let items):
                return items.map { i in
                    let words = clean(i.text)
                    return Line(text: words.isEmpty || i.marker.first?.isNumber != true ? words : i.marker + " " + words, pause: 0.25)
                }
            case .quote(let inner): return lines(inner)
            case .code, .table, .image, .rule: return []
            }
        }
        .filter { $0.text.contains { $0.isLetter || $0.isNumber } }
    }

    static func hasRussian(_ s: String) -> Bool { s.unicodeScalars.contains { (0x400...0x4FF).contains($0.value) } }

    /// Without the marks, and without what only an eye can use: addresses, commits' numbers, emoji.
    static func clean(_ markdown: String) -> String {
        let a = LinkTarget.inline(markdown)
        var s = ""
        for run in a.runs {
            let part = String(a[run.range].characters)
            s += run.inlinePresentationIntent?.contains(.code) == true ? code(part) : part
        }
        s = s.replacing(/https?:\/\/(?:www\.)?([^\/\s)]+)[^\s)]*/) { String($0.output.1) }
        s = TaskKey.named(in: s, mark: "") { _ in "" } // a task by its title, and no number nobody can place
        s = s.replacing(/\b(?:(?=[0-9a-f]*[0-9])(?=[0-9a-f]*[a-f])[0-9a-f]{7,40})\b/, with: "")
        s = s.replacing(/\s*(?:→|⇒|->|=>|·)\s*/, with: ", ")
        s = s.replacing(/[#*_`|◆<>]/, with: " ")
        s = String(s.unicodeScalars.filter { !($0.properties.isEmojiPresentation || $0.value == 0xFE0F || $0.value == 0x200D || (0x2600...0x27BF).contains($0.value)) }
            .reduce(into: String.UnicodeScalarView()) { $0.append($1) })
        s = s.replacing(/\(\s*[,;]?\s*\)/, with: "")
        s = s.replacing(/\s+/, with: " ")
        s = s.replacing(/\s([,.;:!?)])/) { String($0.output.1) }
        return s.trimmingCharacters(in: .whitespaces)
    }

    /// `ios/Views/ChatRows.swift:471` is "Chat Rows.swift", `--dry_run` "dry run".
    private static func code(_ raw: String) -> String {
        var s = raw.trimmingCharacters(in: .whitespaces)
        if s.contains("/"), !s.contains(" "), let last = s.split(separator: "/").last { s = String(last) }
        s = s.replacing(/(\.\w+):\d+(?:-\d+)?$/) { String($0.output.1) }
        s = s.replacing(/([a-z])([A-Z])/) { "\($0.output.1) \($0.output.2)" }
        s = s.replacing(/(^|\s)-+/) { String($0.output.1) }
        s = s.replacing(/[{}\[\]<>$=\\\x22_~]/, with: " ")
        return s
    }

    /// The Russian voice says an English word or two in a sentence well and in one breath; changing the voice for each breaks the sentence apart. From
    /// three words in a row they're for the English voice, which in its turn can't read a Russian letter.
    static func split(_ s: String) -> [Piece] {
        // \x22 is a straight quote: tools/words.py would take it for the beginning of a string.
        let run = /[A-Za-z](?:[A-Za-z0-9.+\/'’&\-]*[A-Za-z0-9+])?(?:,? (?:[A-Za-z](?:[A-Za-z0-9.+\/'’&\-]*[A-Za-z0-9+])?|\d+(?![\d.,]*\s*[А-Яа-яЁё])))*[.,:;!?»”\x22)]*/
        var out: [Piece] = [], at = s.startIndex
        func add(_ part: Substring, _ tongue: Tongue) {
            let t = String(part).trimmingCharacters(in: .whitespaces)
            guard t.contains(where: { $0.isLetter || $0.isNumber }) else { return }
            out.append(Piece(text: t, tongue: tongue))
        }
        for m in s.matches(of: run) where m.output.split(separator: " ").filter({ $0.contains(where: \.isLetter) }).count >= 3 {
            add(s[at..<m.range.lowerBound], .russian)
            add(m.output, .english)
            at = m.range.upperBound
        }
        add(s[at...], .russian)
        return out
    }

    /// The other voices say English words themselves; only what's in Russian letters, which they can't read, is for the Russian one.
    static func splitRussian(_ s: String, _ tongue: Tongue) -> [Piece] {
        var out: [Piece] = [], at = s.startIndex
        func add(_ part: Substring, _ tongue: Tongue) {
            let t = String(part).trimmingCharacters(in: .whitespaces)
            guard t.contains(where: { $0.isLetter || $0.isNumber }) else { return }
            out.append(Piece(text: t, tongue: tongue))
        }
        for m in s.matches(of: /[Ѐ-ӿ]+(?:[ ,\-]+[Ѐ-ӿ]+)*[.,:;!?»”\x22)]*/) {
            add(s[at..<m.range.lowerBound], tongue)
            add(m.output, .russian)
            at = m.range.upperBound
        }
        add(s[at...], tongue)
        return out
    }

    /// Where to go on from after a long break: the start of the sentence.
    static func sentence(in s: String, before offset: Int) -> Int {
        let ns = s as NSString, end = min(max(0, offset), ns.length)
        let ends = ns.substring(to: end).matches(of: /[.!?…][\x22»”)]*\s+/)
        return ends.last.map { NSRange(s.startIndex..<$0.range.upperBound, in: s).length } ?? 0
    }
}

private extension Tongue {
    var voice: String {
        switch self {
        case .english: "en-US"
        case .russian: "ru-RU"
        case .german: "de-DE"
        case .french: "fr-FR"
        case .spanish: "es-ES"
        case .portuguese: "pt-BR"
        case .japanese: "ja-JP"
        case .korean: "ko-KR"
        }
    }
}

/// Reads one answer aloud with the system's own voices, on the device; goes on with the screen locked, where the system shows its buttons.
@MainActor @Observable
final class Aloud: NSObject, AVSpeechSynthesizerDelegate {
    static let shared = Aloud()

    /// The answer being read: its chat and the turn it ends with.
    private(set) var reading: String?
    private(set) var paused = false

    @ObservationIgnored private var pieces: [AloudText.Piece] = []
    /// Which piece each utterance is of, and from where in it.
    @ObservationIgnored private var said: [ObjectIdentifier: (piece: Int, from: Int)] = [:]
    @ObservationIgnored private var place = (piece: 0, at: 0)
    @ObservationIgnored private var synth: AVSpeechSynthesizer?
    @ObservationIgnored private var title = ""
    /// Another sound took over: the synthesizer isn't trusted to go on, it's begun anew.
    @ObservationIgnored private var cut = false
    @ObservationIgnored private var resumes = false
    @ObservationIgnored private var listening = false

    static func key(_ chat: ChatModel, _ box: ItemBox) -> String { chat.id + "/" + box.id }

    /// The button under an answer: reads it, or pauses and goes on.
    func toggle(_ key: String, title: String, text: () -> String) {
        if reading == key { paused ? resume() : pause(); return }
        guard !Microphone.listens else { return } // it would hear itself
        var p = AloudText.pieces(text())
        if p.isEmpty {
            p = [.init(text: tr("There's only code or a table here.", "Здесь только код или таблица."), tongue: Language.shared.tongue)]
        }
        pieces = p
        self.title = title
        listen()
        reading = key
        begin(0, 0)
    }

    func pause() {
        guard reading != nil, !paused else { return }
        paused = true
        if synth?.pauseSpeaking(at: .immediate) != true { cut = true }
        tell()
    }

    func resume() {
        guard reading != nil, paused, !Microphone.listens else { return }
        if !cut, synth?.isPaused == true, synth?.continueSpeaking() == true {
            paused = false
            tell()
        } else {
            begin(place.piece, AloudText.sentence(in: pieces[place.piece].text, before: place.at))
        }
    }

    func stop() {
        guard reading != nil else { return }
        reading = nil
        paused = false
        silence()
        pieces = []
        MPNowPlayingInfoCenter.default().nowPlayingInfo = nil
        MPNowPlayingInfoCenter.default().playbackState = .stopped
        // A moment later: while the voice still ends the session is busy. Music that played before goes on then.
        Task {
            try? await Task.sleep(for: .seconds(0.3))
            guard reading == nil, !Microphone.listens else { return }
            try? AVAudioSession.sharedInstance().setActive(false, options: .notifyOthersOnDeactivation)
        }
    }

    private func silence() {
        said = [:]
        synth?.delegate = nil
        synth?.stopSpeaking(at: .immediate)
        synth = nil
    }

    private func begin(_ piece: Int, _ from: Int) {
        silence()
        let session = AVAudioSession.sharedInstance()
        do {
            try session.setCategory(.playback, mode: .spokenAudio)
            try session.setActive(true)
        } catch {
            Log.add("aloud: \(error.localizedDescription)")
            // A call, say: it waits for a tap.
            (place, cut, paused) = ((piece, from), true, true)
            tell()
            return
        }
        let synth = AVSpeechSynthesizer()
        synth.delegate = self
        self.synth = synth
        (place, cut, paused, resumes) = ((piece, from), false, false, false)
        let voices = Dictionary(uniqueKeysWithValues: Set(pieces.map(\.tongue)).map { ($0, Self.voice($0.voice)) })
        for i in piece..<pieces.count {
            let start = i == piece ? from : 0
            let u = AVSpeechUtterance(string: (pieces[i].text as NSString).substring(from: start))
            u.voice = voices[pieces[i].tongue] ?? nil
            u.postUtteranceDelay = pieces[i].pause
            #if DEBUG
            if UserDefaults.standard.bool(forKey: "demoAloudMute") { u.volume = 0 } // for the simulator: it plays on the Mac
            #endif
            said[ObjectIdentifier(u)] = (i, start)
            synth.speak(u)
        }
        tell()
    }

    /// The best one on the device: a better one the person has downloaded in the system's settings, else the system's own choice.
    /// Siri's aren't for apps, the rest left out are toys and robots.
    private static func voice(_ language: String) -> AVSpeechSynthesisVoice? {
        let own = AVSpeechSynthesisVoice(language: language)
        let better = AVSpeechSynthesisVoice.speechVoices().filter { v in
            v.language == language && v.quality.rawValue > (own?.quality.rawValue ?? 0)
                && !["siri", "gryphon", "eloquence", "speech.synthesis"].contains { v.identifier.contains($0) } && !v.voiceTraits.contains(.isPersonalVoice)
        }
        return better.max { ($0.quality.rawValue, $1.identifier) < ($1.quality.rawValue, $0.identifier) } ?? own
    }

    // MARK: From the synthesizer

    nonisolated func speechSynthesizer(_ s: AVSpeechSynthesizer, willSpeakRangeOfSpeechString r: NSRange, utterance u: AVSpeechUtterance) {
        let id = ObjectIdentifier(u)
        Task { @MainActor in if let p = self.said[id] { self.place = (p.piece, p.from + r.location) } }
    }

    nonisolated func speechSynthesizer(_ s: AVSpeechSynthesizer, didFinish u: AVSpeechUtterance) {
        let id = ObjectIdentifier(u)
        Task { @MainActor in
            guard let p = self.said.removeValue(forKey: id) else { return }
            Log.probe("aloud: \(p.piece + 1)/\(self.pieces.count) said, app \(UIApplication.shared.applicationState.rawValue)")
            if p.piece == self.pieces.count - 1 { self.stop() } else { self.place = (p.piece + 1, 0) }
        }
    }

    // MARK: The locked screen, headphones, calls

    private func tell() {
        guard reading != nil else { return }
        let c = MPNowPlayingInfoCenter.default()
        c.nowPlayingInfo = [MPMediaItemPropertyTitle: title, MPMediaItemPropertyArtist: "Lunokod", MPNowPlayingInfoPropertyPlaybackRate: paused ? 0.0 : 1.0]
        c.playbackState = paused ? .paused : .playing
    }

    private func listen() {
        guard !listening else { return }
        listening = true
        let c = MPRemoteCommandCenter.shared()
        func on(_ command: MPRemoteCommand, _ run: @escaping @MainActor (Aloud) -> Void) {
            command.addTarget { _ in
                Task { @MainActor in run(.shared) }
                return .success
            }
        }
        on(c.playCommand) { $0.resume() }
        on(c.pauseCommand) { $0.pause() }
        on(c.togglePlayPauseCommand) { $0.paused ? $0.resume() : $0.pause() }
        on(c.stopCommand) { $0.stop() }
        let n = NotificationCenter.default
        n.addObserver(forName: AVAudioSession.interruptionNotification, object: nil, queue: .main) { note in
            let kind = (note.userInfo?[AVAudioSessionInterruptionTypeKey] as? UInt).flatMap(AVAudioSession.InterruptionType.init)
            let goOn = (note.userInfo?[AVAudioSessionInterruptionOptionKey] as? UInt).map { AVAudioSession.InterruptionOptions(rawValue: $0).contains(.shouldResume) } ?? false
            MainActor.assumeIsolated {
                let a = Aloud.shared
                guard a.reading != nil else { return }
                if kind == .began {
                    a.resumes = !a.paused
                    a.pause()
                    a.cut = true
                } else if kind == .ended, a.resumes, goOn {
                    a.resume()
                }
            }
        }
        // The headphones went away: not on through the speaker, for everybody to hear.
        n.addObserver(forName: AVAudioSession.routeChangeNotification, object: nil, queue: .main) { note in
            guard (note.userInfo?[AVAudioSessionRouteChangeReasonKey] as? UInt) == AVAudioSession.RouteChangeReason.oldDeviceUnavailable.rawValue else { return }
            MainActor.assumeIsolated { Aloud.shared.pause() }
        }
    }
}

/// Under an answer, beside the copy button.
struct AloudButton: View {
    let key: String
    let title: String
    let text: () -> String

    var body: some View {
        let aloud = Aloud.shared, mine = aloud.reading == key
        Button { Haptics.tap(); aloud.toggle(key, title: title, text: text) } label: {
            Image(systemName: !mine ? "speaker.wave.2" : aloud.paused ? "play.fill" : "pause.fill")
                .font(.ui(12, .medium)).foregroundStyle(mine ? Theme.accent : Theme.faint)
                .contentTransition(.symbolEffect(.replace))
                .frame(width: 32, height: 28)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(!mine ? tr("Read aloud", "Прочитать вслух") : aloud.paused ? tr("Go on reading", "Читать дальше") : tr("Pause", "Пауза"))
        .accessibilityIdentifier("answer.aloud")
        .padding(.vertical, -6)
        .padding(.leading, -6)
    }
}

/// While something is read: pause and stop, wherever the answer itself has gone.
struct AloudPill: View {
    var body: some View {
        let aloud = Aloud.shared
        ZStack {
            if aloud.reading != nil {
                HStack(spacing: 0) {
                    button(aloud.paused ? "play.fill" : "pause.fill", Theme.accent, aloud.paused ? tr("Go on reading", "Читать дальше") : tr("Pause", "Пауза"), "aloud.pause") {
                        aloud.paused ? aloud.resume() : aloud.pause()
                    }
                    button("stop.fill", Theme.text, tr("Stop reading", "Остановить чтение"), "aloud.stop") { aloud.stop() }
                }
                .padding(.horizontal, 4)
                .background(.ultraThinMaterial, in: Capsule())
                .overlay(Capsule().strokeBorder(Theme.line))
                .padding(12)
                .transition(.scale.combined(with: .opacity))
            }
        }
        .animation(.snappy, value: aloud.reading != nil)
    }

    private func button(_ icon: String, _ color: Color, _ label: String, _ id: String, _ run: @escaping () -> Void) -> some View {
        Button { Haptics.tap(); run() } label: {
            Image(systemName: icon).font(.ui(15, .semibold)).foregroundStyle(color)
                .contentTransition(.symbolEffect(.replace))
                .frame(width: 44, height: 40).contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(label)
        .accessibilityIdentifier(id)
    }
}
