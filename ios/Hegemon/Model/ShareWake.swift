import BackgroundTasks
import Foundation

/// iOS starts the app in the background for what waits: as soon as there's a network (a small download that waits for one; the extension leaves it
/// too), and now and then after that, for a computer that was asleep. iOS decides when, and doesn't at all for an app the user has swiped away.
enum ShareWake {
    static let task = "ai.semenov.hegemon.shared", session = "ai.semenov.hegemon.shared.net"

    #if targetEnvironment(macCatalyst)
    static func ask() {}
    #else
    static func ask() {
        let r = BGAppRefreshTaskRequest(identifier: task)
        r.earliestBeginDate = .now.addingTimeInterval(5 * 60)
        do { try BGTaskScheduler.shared.submit(r) } catch { Log.add("share: no background task: \(error.localizedDescription)") }
    }

    /// Only that the relay is up; it says nothing about who asks.
    static func onNetwork(relay: String?) {
        guard let relay, var u = URLComponents(string: relay) else { return }
        (u.scheme, u.path) = (u.scheme == "ws" ? "http" : "https", "/healthz")
        guard let url = u.url else { return }
        let s = open(nil)
        s.downloadTask(with: url).resume()
        s.finishTasksAndInvalidate()
    }

    private static func open(_ delegate: URLSessionDelegate?) -> URLSession {
        let c = URLSessionConfiguration.background(withIdentifier: session)
        c.sharedContainerIdentifier = AppGroup.id
        c.sessionSendsLaunchEvents = true
        c.isDiscretionary = false
        c.timeoutIntervalForResource = 3 * 86400
        return URLSession(configuration: c, delegate: delegate, delegateQueue: .main)
    }

    #if !SHARE_EXTENSION
    /// Before the app has finished launching.
    static func register() {
        BGTaskScheduler.shared.register(forTaskWithIdentifier: task, using: .main) { t in
            MainActor.assumeIsolated {
                let work = Task { @MainActor in
                    await ShareInbox.shared.drain()
                    let left = ShareInbox.shared.messages.contains { $0.error == nil }
                    if left { ask() }
                    t.setTaskCompleted(success: !left)
                }
                t.expirationHandler = { work.cancel(); ask(); t.setTaskCompleted(success: false) }
            }
        }
    }

    private final class Ear: NSObject, URLSessionDownloadDelegate {
        func urlSession(_ s: URLSession, downloadTask: URLSessionDownloadTask, didFinishDownloadingTo location: URL) {}
    }
    private static var held: URLSession?

    /// The network is there (AppDelegate).
    @MainActor static func woken(_ done: @escaping () -> Void) {
        held = open(Ear()) // taken over, or iOS would wake the app for it again
        held?.finishTasksAndInvalidate()
        Task {
            await ShareInbox.shared.drain()
            if ShareInbox.shared.messages.contains(where: { $0.error == nil }) { ask() }
            done()
        }
    }
    #endif
    #endif
}
