import SwiftUI

/// This app's version, and what goes together with which server (docs/versions.md).
enum AppVersion {
    /// From MARKETING_VERSION in project.yml, the one place.
    static let number = Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? ""
    /// Which app this is, said in the hello: each has numbers and releases of its own (`appRules` in backend/versions.go). The iPad's is the iPhone's.
    #if targetEnvironment(macCatalyst)
    static let client = "mac"
    #else
    static let client = "ios"
    #endif
    /// What this app can show, a number for "too old", said in the hello. The server says which it wants.
    static let api = 1
    /// What this app shows and does, by name, told to the server on each connection: things that it has to know of before it sends them.
    static let can = ["unknown_items", "inbox", "agent_setup", "task_talk", "cancel", "topics", "repos", "files", "task_changes", "usage", "sites", "undo", "requests", "question_pictures"] + glance
    #if targetEnvironment(macCatalyst)
    private static let glance: [String] = []
    #else
    private static let glance = ["glance", "note_picture"] // a widget and the lock screen (LiveWork); a notification fetches its picture (HegemonNotify)
    #endif
    /// The server everything here works with (`apiVersion` there). One with less: "Update the computer", in the settings.
    static let server = 3
    /// The oldest one this app is made for: with one from before it chats, tasks and answers still go, and a line over the list says what's wrong
    /// (docs/versions.md, How long the old is kept).
    static let oldestServer = 3

    /// Whether this version, "0.3.1", is later than that one.
    static func later(_ a: String, than b: String) -> Bool { a.compare(b, options: .numeric) == .orderedDescending }
}

/// What the server says of itself: GET /api/version.
struct ServerInfo: Decodable, Equatable {
    var api: Int?
    /// A released one's number; none for one built from the sources.
    var version: String?
    /// One that's out and couldn't be installed by itself, and why.
    var newer: String?
    var newerWhy: String?
    /// A new version is there already: the server goes over to it within ten minutes.
    var ready: Bool?
    /// The app it wants, `AppVersion.api`. Nil from a server before Dec 25.
    var appApi: Int?
    /// What it can, by name. Nil from a server before Dec 31: then its number says it (`since`).
    var can: [String]?
    /// The version of this app that people can get now; nil if it isn't known.
    var appVersion: String?
    /// Where a device in the same network finds it; nil if it isn't reached so.
    var direct: DirectInfo?

    enum CodingKeys: String, CodingKey { case api, version, newer, ready, can, direct, newerWhy = "newer_why", appApi = "app_api", appVersion = "app_version" }

    /// The number each thing came with, for servers that name nothing. Closed: what's new has only a name (`serverCan` in backend/versions.go).
    static let since: [String: Int] = [
        "repeat": 3, "places": 4, "agent_setup": 5, "task_talk": 6, "cancel": 7, "topics": 8, "speech": 9, "repos": 10, "files": 11,
        "naming": 12, "task_changes": 13, "usage": 14, "sites": 15, "undo": 16,
    ]

    func can(_ name: String) -> Bool { can?.contains(name) ?? (Self.since[name].map { (api ?? 1) >= $0 } ?? false) }

    var old: Bool { (api ?? 1) < AppVersion.server }
    var tooOld: Bool { (api ?? 1) < AppVersion.oldestServer }
    var wantsNewerApp: Bool { (appApi ?? 0) > AppVersion.api }
    /// A newer version of this app that's out.
    var newerApp: String? { appVersion.flatMap { AppVersion.later($0, than: AppVersion.number) ? $0 : nil } }
}

/// "Update the computer" and "Update the app", and how that's done.
enum Update {
    static var appTitle: String { tr("Update the app", "Обновите приложение") }
    static var computerTitle: String { tr("Update the computer", "Обновите компьютер") }

    static var appHow: String {
        let own = tr(" Built from the sources, it has to be built and installed again.", " Если приложение собрано из исходников, соберите и установите его заново.")
        #if targetEnvironment(macCatalyst)
        return tr("Install the new version of Lunokod from where you got this one.", "Установите новую версию Lunokod оттуда же, откуда ставили эту.") + own
        #else
        return tr("Open TestFlight and update Lunokod there.", "Откройте TestFlight и обновите там Lunokod.") + own
        #endif
    }

    /// What to do, and the command for the computer's terminal if one is needed.
    static func computerHow(_ s: ServerInfo?) -> (String, String?) {
        let released = "~/.local/bin/hegemon update"
        guard let s else { return (tr("Its Lunokod needs a newer version.", "Там нужна более новая версия Lunokod."), nil) }
        if s.ready == true {
            return (tr("The new version is there already. The computer goes over to it by itself, in ten minutes at most.",
                       "Новая версия там уже установлена. Компьютер перейдёт на неё сам, самое большее через десять минут."), nil)
        }
        if let v = s.newer, !v.isEmpty {
            let why = s.newerWhy.map { ": " + ServerText.show($0) } ?? ""
            return (tr("Version \(v) is out, but it couldn't be installed by itself\(why). Try it in a terminal on the computer:",
                       "Вышла версия \(v), но сама она не установилась\(why). Попробуйте в терминале на компьютере:"), released)
        }
        if let v = s.version, !v.isEmpty {
            return (tr("It has \(v). Within hours of a new version it updates by itself. To do it now, run this in a terminal on it:",
                       "Сейчас там \(v). После выхода новой версии он за несколько часов обновится сам. Чтобы обновить сейчас, выполните в терминале на нём:"), released)
        }
        if Computer.shared.linux {
            return (tr("Its Lunokod is built from the sources: build it anew and put it there as the first time.",
                       "Lunokod там собран из исходников: соберите его заново и установите так же, как в первый раз."), nil)
        }
        return (tr("Its Lunokod is built from the sources. In a terminal on it, in the project's folder, run:",
                   "Lunokod там собран из исходников. В терминале на нём, в папке проекта, выполните:"), "git pull && make install")
    }

    /// The same as one text, for an error.
    static func cannot(_ s: ServerInfo?) -> String {
        let (how, command) = computerHow(s)
        return tr("The Lunokod on the computer is older than this app and can't do this yet. Update the computer. ",
                  "На компьютере Lunokod старее этого приложения и пока так не умеет. Обновите компьютер. ") + how + (command.map { "\n" + $0 } ?? "")
    }
}
