import UserNotifications
import WidgetKit

/// iOS runs this for each notification before it's shown, also when the app isn't running: puts in what the
/// computer wrote, in place of the general text the relay sent. When that can't be read, the general text stays.
final class NotificationService: UNNotificationServiceExtension {
    private var done: ((UNNotificationContent) -> Void)?
    private var original: UNNotificationContent?

    override func didReceive(_ request: UNNotificationRequest, withContentHandler contentHandler: @escaping (UNNotificationContent) -> Void) {
        (done, original) = (contentHandler, request.content)
        let info = request.content.userInfo
        guard let content = request.content.mutableCopy() as? UNMutableNotificationContent,
              let mac = info["mac"] as? String, let box = info["box"] as? String,
              let key = PushKeys.get(mac), let note = PushBox.open(box, mac: mac, key: key) else {
            contentHandler(request.content)
            return
        }
        content.title = note.title
        content.body = note.body
        content.threadIdentifier = note.chat ?? ""
        // What the app goes by: a tap, the chat on screen, taking away what was seen (Push.swift).
        content.userInfo = ["mac": mac, "chat": note.chat, "task": note.task, "entry": note.entry].compactMapValues { $0 }
        original = content // should the time run out: without the buttons then
        #if !targetEnvironment(macCatalyst)
        if let g = note.glance, GlanceBoard.keep(g, of: mac) { WidgetCenter.shared.reloadAllTimelines() }
        guard let kind = note.do, let to = note.to, let c = NoteButtons.category(kind, note.picks ?? [], russian: GlanceBoard.russian) else {
            contentHandler(content)
            return
        }
        content.userInfo["to"] = to
        content.userInfo["picks"] = note.picks
        content.userInfo["agent"] = note.agent
        content.categoryIdentifier = c.identifier
        NoteButtons.register(c) { contentHandler(content) }
        #else
        contentHandler(content)
        #endif
    }

    override func serviceExtensionTimeWillExpire() {
        if let done, let original { done(original) }
    }
}
