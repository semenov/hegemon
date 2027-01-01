import Foundation
#if !targetEnvironment(macCatalyst)
import ActivityKit
import UIKit
import WidgetKit

/// How the work goes, on the lock screen, in the Dynamic Island and in the widget (docs/lock-screen.md). While the app is open it asks the computer
/// for the glance as the list changes; closed, the computer sends it (backend/live.go), and all the app does is to tell it the addresses.
@MainActor final class LiveWork {
    static let shared = LiveWork()
    private var watched: Set<String> = []
    private var start: String?
    private var asking: Task<Void, Never>?
    private let wiped = "liveWiped" // the stretch of work whose activity the user wiped away

    /// As the app starts, also in the background: iOS starts it for a moment when a push has put an activity there.
    func watch() {
        // The keychain outlives the app: of a computer tied before it was installed anew the widget would go on counting.
        let mine = Set(Macs.all.map(\.id))
        if !mine.isEmpty { for g in GlanceBoard.all where !mine.contains(g.mac) { GlanceBoard.forget(g.mac) } }
        Task {
            for await t in Activity<WorkAttributes>.pushToStartTokenUpdates {
                start = t.map { String(format: "%02x", $0) }.joined()
                await tellStart()
            }
        }
        Task { for await a in Activity<WorkAttributes>.activityUpdates { follow(a) } }
        Activity<WorkAttributes>.activities.forEach(follow)
    }

    private func follow(_ a: Activity<WorkAttributes>) {
        guard watched.insert(a.id).inserted else { return }
        // Of a computer this device has forgotten: one that was away then doesn't know it, and goes on putting them here. Before the first unlock the
        // list reads as empty.
        let mine = Macs.all.map(\.id)
        if !mine.contains(a.attributes.mac), !mine.isEmpty || UIApplication.shared.isProtectedDataAvailable {
            Log.add("lock screen: of a computer that's not here any more")
            Task { await a.end(nil, dismissalPolicy: .immediate) }
            return
        }
        // A second one of the same computer, put there at the same moment by a push: the first stays.
        if let other = Activity<WorkAttributes>.activities.first(where: { $0.id != a.id && $0.attributes.mac == a.attributes.mac && $0.activityState == .active && watched.contains($0.id) }) {
            Log.add("lock screen: two at once, \(other.id.prefix(4)) stays")
            Task { await a.end(nil, dismissalPolicy: .immediate) }
            return
        }
        Task { for await t in a.pushTokenUpdates { await tell(a.attributes.mac, ["id": a.id, "to": t.map { String(format: "%02x", $0) }.joined()]) } }
        Task {
            for await s in a.activityStateUpdates where s == .dismissed || s == .ended {
                if s == .dismissed, let since = GlanceBoard.glance(a.attributes.mac)?.since { UserDefaults.standard.set(since, forKey: wiped) }
                await tell(a.attributes.mac, ["id": a.id, "over": true])
                break
            }
        }
    }

    private func tellStart() async {
        guard let start else { return }
        for m in Macs.all { await tell(m.id, ["start": start]) }
    }

    private func tell(_ mac: String, _ what: [String: Any]) async {
        guard let m = Macs.all.first(where: { $0.id == mac && $0.kind == .relay }), let body = try? JSONSerialization.data(withJSONObject: what) else { return }
        let r = try? await Behind.finish("lock screen") { try await RelayConnection.shared(for: m).request("POST", "/api/live", body: body, timeout: 15) }
        Log.add("lock screen: \(what.keys.sorted().joined(separator: ",")) \(r.map { "\($0.0)" } ?? "not told")")
    }

    /// Connected: the computer may have lost it.
    func connected(_ store: AppStore) {
        logUnopened()
        guard let mac = store.mac?.id else { return }
        Task { await tellAll(mac) }
        look(store)
    }

    /// What the extensions couldn't open since the last time.
    private func logUnopened() {
        for l in Unopened.take() { Log.add("not opened \(Int(Date.now.timeIntervalSince(l.at))) s ago, \(ours: l.words)") }
    }

    private func tellAll(_ mac: String) async {
        if let start { await tell(mac, ["start": start]) }
        for a in Activity<WorkAttributes>.activities where a.attributes.mac == mac && a.activityState == .active {
            if let t = a.pushToken { await tell(mac, ["id": a.id, "to": t.map { String(format: "%02x", $0) }.joined()]) }
        }
    }

    /// An answer has gone from a notification: what it was about goes from the screen now. And the computer hears where the activity is: for one put
    /// there by a push `pushTokenUpdates` says nothing to an app started later, and it stood there with a question long answered.
    func answered(_ mac: String, _ conn: RelayConnection) async {
        let path = "/api/glance?lang=" + Language.shared.code
        if let (status, data) = try? await Behind.finish("lock screen", { try await conn.request("GET", path, body: nil, timeout: 10) }), status == 200,
           let g = try? JSONDecoder().decode(Glance.self, from: data) { await show(g, mac) }
        await tellAll(mac)
    }

    /// Something in the list has changed: a moment later all of it is asked for.
    func look(_ store: AppStore) {
        guard store.server?.can("glance") == true, asking == nil else { return }
        asking = Task {
            try? await Task.sleep(for: .seconds(1.5))
            asking = nil
            guard let mac = store.mac?.id, let data = try? await store.call("GET", "/api/glance?lang=" + Language.shared.code),
                  let g = try? JSONDecoder().decode(Glance.self, from: data) else { return }
            await show(g, mac)
        }
    }

    private func show(_ g: Glance, _ mac: String) async {
        guard Macs.all.contains(where: { $0.id == mac }) else { return } // forgotten while the answer was on its way
        GlanceBoard.tongue = Language.shared.tongue
        if GlanceBoard.keep(g, of: mac) { WidgetCenter.shared.reloadAllTimelines() }
        guard let key = PushKeys.get(mac), let box = PushBox.seal(g, mac: mac, key: key) else { return }
        let state = ActivityContent(state: WorkAttributes.ContentState(box: box), staleDate: .now.addingTimeInterval(40 * 60))
        if let a = Activity<WorkAttributes>.activities.first(where: { $0.attributes.mac == mac && $0.activityState != .dismissed && $0.activityState != .ended }) {
            await a.update(state)
        } else if g.working > 0, let since = g.since, since != UserDefaults.standard.double(forKey: wiped), ActivityAuthorizationInfo().areActivitiesEnabled,
                  UIApplication.shared.applicationState == .active {
            do {
                follow(try Activity.request(attributes: WorkAttributes(mac: mac), content: state, pushType: .token))
                Log.add("lock screen: begun")
            } catch { Log.add("lock screen: \(error.localizedDescription)") }
        }
    }

    /// A push without a word: only for the widget.
    func woken(_ info: [AnyHashable: Any]) -> Bool {
        guard let mac = info["mac"] as? String, let box = info["box"] as? String,
              let g = PushBox.open(box, mac: mac, as: Glance.self, by: "a push for the widget") else { return false }
        if GlanceBoard.keep(g, of: mac) { WidgetCenter.shared.reloadAllTimelines() }
        return true
    }

    func forget(_ mac: String) {
        GlanceBoard.forget(mac)
        WidgetCenter.shared.reloadAllTimelines()
        for a in Activity<WorkAttributes>.activities where a.attributes.mac == mac { Task { await a.end(nil, dismissalPolicy: .immediate) } }
    }
}
#endif

extension AppStore {
    /// What the glance depends on, as far as the list tells.
    var workMark: [String] {
        allTasks.filter { $0.todo.running == true }.map { $0.id + ($0.todo.steps?.last?.text ?? "") } + (inbox?.waiting.map(\.id) ?? [])
            + (chats + (topics ?? [])).filter { $0.status != "idle" }.map(\.id) + [Language.shared.code, server?.can("glance") == true ? "can" : ""]
    }
}
