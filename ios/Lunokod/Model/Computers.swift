import Foundation
import Observation
import SwiftUI

/// What a computer whose chats aren't on the screen says of itself (backend/attention.go). The numbers are nil from a server from before it told.
struct Attention: Decodable, Equatable {
    /// Questions in its chats, and tasks that can't go on without the user.
    var waiting: Int?
    var unread: Int?
    var working: Int?
}

/// The computers this device is tied to, each with a store of its own: what's on the way to one can't land in another, and its list is
/// there again at once. One of them is on the screen and gets the list and the open chats; the others are only asked, while the menu with them is
/// open, whether anybody waits for the user there (docs/devices.md, Several computers).
@MainActor @Observable
final class Computers {
    static let shared = Computers()

    private(set) var current: AppStore { didSet { Computer.shared.turn(to: current.mac); current.syncProjectLinks(); current.syncTaskNames() } }
    /// All of them, in the order they were added.
    private(set) var all = Macs.all
    @ObservationIgnored private var stores: [String: AppStore] = [:]
    @ObservationIgnored private var watching: Task<Void, Never>?
    @ObservationIgnored private(set) var active = false

    /// The menu with the computers is open.
    @ObservationIgnored private var watched = false
    /// How often the others are asked then.
    private static let every = 5.0

    private init() {
        let mac = Macs.current
        current = AppStore(mac: mac)
        if let mac { stores[mac.id] = current }
    }

    private var others: [AppStore] { all.filter { $0.id != current.mac?.id }.map(store) }

    func store(_ mac: PairedMac) -> AppStore {
        if let s = stores[mac.id] { return s }
        let s = AppStore(mac: mac)
        stores[mac.id] = s
        return s
    }

    func start() {
        active = true
        Direct.shared.changed = { Computers.shared.current.networkChanged() }
        current.start()
        ShareInbox.shared.learn()
        ShareInbox.shared.start()
        ask()
        #if targetEnvironment(macCatalyst)
        if !all.isEmpty { ThisMac.learn() } // the way to the server here goes by this Mac's own address (Direct.isHere)
        #endif
    }

    func pause() {
        active = false
        watching?.cancel()
        current.pause()
        ShareInbox.shared.learn(current)
        ShareInbox.shared.pause()
    }

    /// Goes over to another computer; false if this device isn't tied to it.
    @discardableResult
    func show(_ id: String) -> Bool {
        if id == current.mac?.id { return true }
        guard let mac = all.first(where: { $0.id == id }) else { return false }
        let was = current
        Macs.select(id)
        current = store(mac)
        was.stepAside()
        if active { start() }
        return true
    }

    /// The example (Example.swift), only where there's no computer yet: it's never in `all`, nor on the disk.
    func showExample() {
        guard all.isEmpty, !current.isExample else { return }
        Example.clean()
        ExampleComputer.shared = ExampleComputer()
        current = AppStore(mac: .example)
        if active { start() }
    }

    func leaveExample() {
        guard current.isExample else { return }
        let was = current
        current = AppStore(mac: nil)
        was.leave()
        ExampleComputer.shared.end()
        Example.clean()
    }

    /// Newly tied, or again: goes to its chats.
    func paired(_ mac: PairedMac) {
        leaveExample()
        all = Macs.all
        ShareInbox.shared.learn()
        stores[mac.id]?.reattach(mac)
        if mac.id == current.mac?.id { current.start() } else { show(mac.id) }
    }

    /// Takes one computer away; the others stay as they are. The one on the screen gives way to the first of the rest.
    func forget(_ id: String) {
        guard let mac = all.first(where: { $0.id == id }) else { return }
        #if targetEnvironment(macCatalyst)
        // Another computer forgotten: this Mac may tie itself as before.
        if ThisMac.id == nil || ThisMac.id == id { ThisMac.forgotten = true }
        #endif
        store(mac).leave()
        stores[id] = nil
        Macs.remove(id)
        Outbox.shared.forget(computer: id)
        ShareInbox.shared.forget(computer: id)
        NoteAnswers.shared.forget(computer: id)
        SiteData.forget(computer: id)
        KeptPictures.here.forget(id)
        #if !targetEnvironment(macCatalyst)
        LiveWork.shared.forget(id)
        #endif
        all = Macs.all
        ShareInbox.shared.learn()
        guard current.mac?.id == id else { return }
        if let next = all.first {
            Macs.select(next.id)
            current = store(next)
        } else {
            current = AppStore(mac: nil)
        }
        if active { start() }
    }

    /// The menu opened or closed.
    func watch(_ on: Bool) {
        watched = on
        ask()
    }

    /// Asks the others: once as the app opens, which also gives them its address for notifications, and again and again while the menu is open.
    private func ask() {
        watching?.cancel()
        guard active, !others.isEmpty else { return }
        for s in others {
            Task { await s.askAttention() }
        }
        guard watched else { return }
        watching = Task {
            try? await Task.sleep(for: .seconds(Self.every))
            if !Task.isCancelled { ask() }
        }
    }
}
