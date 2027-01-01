import CryptoKit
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
              let note = PushBox.open(box, mac: mac, as: PushBox.self, by: "a notification") else {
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
        let pic = note.pic
        guard let kind = note.do, let to = note.to, let c = NoteButtons.category(kind, note.picks ?? [], in: GlanceBoard.tongue) else {
            finish(content, pic, contentHandler)
            return
        }
        content.userInfo["to"] = to
        content.userInfo["picks"] = note.picks
        content.userInfo["agent"] = note.agent
        content.categoryIdentifier = c.identifier
        NoteButtons.register(c) { [self] in finish(content, pic, contentHandler) }
        #else
        contentHandler(content)
        #endif
    }

    #if !targetEnvironment(macCatalyst)
    /// Its picture is fetched and opened here: the relay has it sealed, Apple not at all. If it doesn't come soon, the note goes without.
    private func finish(_ content: UNMutableNotificationContent, _ pic: PushBox.Pic?, _ show: @escaping (UNNotificationContent) -> Void) {
        original = content // whole but for the picture
        guard let pic, let url = URL(string: pic.url), let key = Data(base64Encoded: pic.key), key.count == 32 else { return show(content) }
        var r = URLRequest(url: url, timeoutInterval: 12)
        r.setValue("Bearer " + pic.token, forHTTPHeaderField: "Authorization")
        URLSession.shared.dataTask(with: r) { data, answer, _ in
            let with = content.mutableCopy() as? UNMutableNotificationContent
            if (answer as? HTTPURLResponse)?.statusCode == 200, let data, let box = try? ChaChaPoly.SealedBox(combined: data),
               let plain = try? ChaChaPoly.open(box, using: SymmetricKey(data: key)), let a = Self.attached(plain) {
                with?.attachments = [a]
            }
            show(with ?? content)
        }.resume()
    }

    private static func attached(_ data: Data) -> UNNotificationAttachment? {
        let kind = data.starts(with: [0x89, 0x50]) ? "png" : data.starts(with: [0x47, 0x49]) ? "gif" : "jpg"
        let f = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString + "." + kind)
        guard (try? data.write(to: f)) != nil else { return nil }
        return try? UNNotificationAttachment(identifier: "picture", url: f) // iOS moves the file away
    }
    #endif

    override func serviceExtensionTimeWillExpire() {
        if let done, let original { done(original) }
    }
}
