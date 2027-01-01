import Foundation
import Observation
import SwiftUI

/// What was shared from other apps and couldn't go at once: the app sends it as soon as the computer answers, by itself, also woken in the background
/// (docs/share.md). Unlike a message written in a chat (Outbox), which waits for a tap: this one the user has left behind in another app.
@MainActor @Observable final class ShareInbox {
    static let shared = ShareInbox(ShareQueue())
    /// All that isn't sent, the oldest first.
    private(set) var messages: [SharedMessage] = []
    @ObservationIgnored private let queue: ShareQueue?
    @ObservationIgnored private let connect: (PairedMac) -> RelayConnection
    @ObservationIgnored private let macs: () -> [PairedMac]
    @ObservationIgnored private var sending: Task<Void, Never>?
    @ObservationIgnored private var watching: Task<Void, Never>?

    init(_ queue: ShareQueue?, macs: @escaping () -> [PairedMac] = { Macs.all }, connect: @escaping (PairedMac) -> RelayConnection = { .shared(for: $0) }) {
        (self.queue, self.macs, self.connect) = (queue, macs, connect)
        look()
    }

    func look() {
        let now = queue?.all() ?? []
        if now != messages { withAnimation(.snappy) { messages = now } }
    }

    /// While the app is open: now, and every half a minute as long as something waits.
    func start() {
        guard queue != nil else { return }
        watching?.cancel()
        watching = Task { [weak self] in
            while !Task.isCancelled, let self {
                await self.drain()
                guard self.messages.contains(where: { $0.error == nil }) else { return }
                try? await Task.sleep(for: .seconds(30))
            }
        }
    }

    func pause() {
        watching?.cancel()
        look()
        if messages.contains(where: { $0.error == nil }) { ShareWake.ask() }
    }

    /// Sends what can go; one try each.
    func drain() async {
        if let sending { return await sending.value }
        let t = Task { await tryAll() }
        sending = t
        await t.value
        sending = nil
    }

    private func tryAll() async {
        look()
        guard let queue else { return }
        let macs = macs()
        var silent: Set<String> = [] // no use trying the rest of these
        for m in messages where m.error == nil && !silent.contains(m.computer) {
            guard let now = queue[m.id], (now.until ?? .distantPast) < .now else { continue } // gone meanwhile, or the extension is at it
            guard let mac = macs.first(where: { $0.id == m.computer }) else { forget(computer: m.computer); continue }
            if let agent = m.place.agent, !Consent.shared.has(agent) { // taken back since; "Send again" asks
                var no = now
                no.error = ConsentWords.no(agent)
                queue.keep(no)
                look()
                continue
            }
            do {
                try await Behind.finish("shared") { try await queue.send(m.id, over: connect(mac)) }
                Log.add("share: sent")
            } catch {
                Log.add("share: \(error.localizedDescription)")
                if !ShareQueue.final(error) { silent.insert(m.computer) }
            }
            look()
        }
    }

    // MARK: One written here and left behind (Views/QuickDictation.swift)

    enum End: Equatable { case sent, later, refused(String) }

    /// Keeps it and sends it. `later`: no answer in `patience`; it goes by itself like the shared ones. Refused, it isn't kept.
    func send(_ m: SharedMessage, patience: TimeInterval = 4) async -> End {
        guard let queue else { return .refused("") }
        do { try queue.add(m) } catch { return .refused(error.localizedDescription) }
        look()
        Task {
            await drain() // perhaps one that was under way and didn't know of it
            if queue[m.id]?.error == nil, queue[m.id] != nil { start() }
        }
        let until = Date.now.addingTimeInterval(patience)
        while true {
            guard let now = queue[m.id] else { return .sent }
            if let why = now.error { remove(m); return .refused(why) }
            if .now > until { return .later }
            try? await Task.sleep(for: .milliseconds(50))
        }
    }

    // MARK: What the user does with one the computer refused

    func again(_ m: SharedMessage, to place: SharePlace? = nil) {
        guard var now = queue?[m.id] else { return look() }
        now.error = nil
        if let place { now.place = place }
        queue?.keep(now)
        look()
        start()
    }

    func remove(_ m: SharedMessage) { queue?.remove(m.id); look() }

    func forget(computer: String) {
        for m in queue?.all() ?? [] where m.computer == computer { queue?.remove(m.id) }
        look()
    }

    // MARK: What the extension has to know

    /// The computer's chats have changed, or the computers have.
    func learn(_ store: AppStore? = nil) {
        guard AppGroup.folder != nil else { return }
        let was = ShareBook.read()
        var book = ShareBook(language: Language.shared.code, current: Macs.current?.id)
        book.computers = Macs.all.filter { $0.kind == .relay }.map { mac in
            let places = store?.mac?.id == mac.id && store?.listLoaded == true && store?.projectsLoaded == true ? store?.sharePlaces : nil
            return .init(mac: mac, places: places ?? was?.computers.first { $0.id == mac.id }?.places ?? [])
        }
        book.write()
    }
}

extension AppStore {
    var sharePlaces: [SharePlace] {
        let chats = chats.filter { !$0.isTopic }, talked = Set(chats.map(\.project))
        var out = chats.filter { !$0.isPlanning && $0.archived != true }.map { SharePlace(kind: .project, chat: $0.id, project: $0.project, title: $0.name, at: $0.updated, agent: $0.engine.tag) }
        out += projects.filter { !talked.contains($0.name) && $0.archived != true }.map { SharePlace(kind: .project, project: $0.name, title: $0.name, at: $0.active, agent: firstEngine.tag) }
        out += (topics ?? []).map { SharePlace(kind: .topic, chat: $0.id, title: $0.name, at: $0.updated, agent: $0.engine.tag) }
        if let hq = chats.first(where: \.isPlanning) { out.append(SharePlace(kind: .general, chat: hq.id, at: hq.updated, agent: hq.engine.tag)) }
        out.sort { ($0.at ?? .distantPast) > ($1.at ?? .distantPast) }
        return (hasTopics ? [SharePlace(kind: .newTopic, agent: firstEngine.tag)] : []) + out
    }
}

// MARK: On the main list

/// Over the list, while something shared isn't sent: where it goes, that it goes by itself, or why the computer didn't take it and what to do.
struct SharedWaiting: View {
    @Environment(AppStore.self) private var store
    let messages: [SharedMessage]

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            ForEach(Array(messages.enumerated()), id: \.element.id) { n, m in
                if n > 0 { Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 16) }
                row(m)
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("list.shared")
    }

    private func row(_ m: SharedMessage) -> some View {
        HStack(alignment: .top, spacing: 12) {
            Image(systemName: m.error == nil ? "clock" : "exclamationmark.circle").font(.ui(16, .medium))
                .foregroundStyle(m.error == nil ? Theme.muted : Theme.red).frame(width: 22, height: 22)
            VStack(alignment: .leading, spacing: 3) {
                Text(m.error == nil ? tr("Not sent yet", "Ещё не отправлено") : tr("Not sent", "Не отправлено"))
                    .font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                Text(what(m)).font(.ui(14)).foregroundStyle(Theme.text).lineLimit(2)
                Text(m.error ?? tr("To: \(m.place.name). It will go by itself once the computer answers.", "Куда: \(m.place.name). Уйдёт само, когда компьютер ответит."))
                    .font(.ui(13)).foregroundStyle(Theme.muted)
            }
            .fixedSize(horizontal: false, vertical: true)
            .frame(maxWidth: .infinity, alignment: .leading)
            Menu {
                Button(tr("Send again", "Отправить ещё раз"), systemImage: "arrow.up") { send(m) }
                if m.error != nil, m.place.kind != .newTopic, store.hasTopics {
                    Button(tr("Send to a new topic", "Отправить в новую тему"), systemImage: "bubble.left") { send(m, to: SharePlace(kind: .newTopic, agent: store.firstEngine.tag)) }
                }
                Button(tr("Remove", "Убрать"), systemImage: "trash", role: .destructive) { ShareInbox.shared.remove(m) }
            } label: {
                Image(systemName: "ellipsis").font(.ui(16, .semibold)).foregroundStyle(Theme.muted).frame(width: 34, height: 30).contentShape(Rectangle())
            }
            .accessibilityLabel(tr("Actions", "Действия"))
            .accessibilityIdentifier("list.shared.menu")
        }
        .padding(.leading, 16).padding(.trailing, 8).padding(.vertical, 13)
    }

    private func send(_ m: SharedMessage, to place: SharePlace? = nil) {
        Task {
            if let e = Engine(by: (place ?? m.place).agent) { guard await Consent.shared.ask(e) else { return } }
            ShareInbox.shared.again(m, to: place)
        }
    }

    private func what(_ m: SharedMessage) -> String {
        let files = m.files.map(\.name).joined(separator: ", ")
        if !m.text.isEmpty { return m.text.replacingOccurrences(of: "\n", with: " ") }
        return files.isEmpty ? tr(m.images == 1 ? "Picture" : "\(m.images) pictures", m.images == 1 ? "Картинка" : many(m.images, "картинка", "картинки", "картинок")) : files
    }
}
