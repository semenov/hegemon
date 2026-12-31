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
    static let can = ["unknown_items", "inbox", "agent_setup", "task_talk", "cancel", "topics", "repos", "files", "task_changes", "usage", "sites", "undo"]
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
        return tr("Install the new version of Hegemon from where you got this one.", "Установите новую версию Hegemon оттуда же, откуда ставили эту.") + own
        #else
        return tr("Open TestFlight and update Hegemon there.", "Откройте TestFlight и обновите там Hegemon.") + own
        #endif
    }

    /// What to do, and the command for the computer's terminal if one is needed.
    static func computerHow(_ s: ServerInfo?) -> (String, String?) {
        let released = "~/.local/bin/hegemon update"
        guard let s else { return (tr("Its Hegemon needs a newer version.", "Там нужна более новая версия Hegemon."), nil) }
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
            return (tr("Its Hegemon is built from the sources: build it anew and put it there as the first time.",
                       "Hegemon там собран из исходников: соберите его заново и установите так же, как в первый раз."), nil)
        }
        return (tr("Its Hegemon is built from the sources. In a terminal on it, in the project's folder, run:",
                   "Hegemon там собран из исходников. В терминале на нём, в папке проекта, выполните:"), "git pull && make install")
    }

    /// The same as one text, for an error.
    static func cannot(_ s: ServerInfo?) -> String {
        let (how, command) = computerHow(s)
        return tr("The Hegemon on the computer is older than this app and can't do this yet. Update the computer. ",
                  "На компьютере Hegemon старее этого приложения и пока так не умеет. Обновите компьютер. ") + how + (command.map { "\n" + $0 } ?? "")
    }
}

/// "Update the computer" with how, where something is missing because of its old server.
struct UpdateComputerNote: View {
    @Environment(AppStore.self) private var store
    var why: String?

    var body: some View {
        let (how, command) = Update.computerHow(store.server)
        VStack(alignment: .leading, spacing: 8) {
            UpdateText(title: Update.computerTitle, text: (why.map { $0 + " " } ?? "") + how)
            if let command { CommandBox(command: command) }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("update.computer")
    }
}

/// Over the list, when the computer's server is from before what this app is made for. One line; a tap shows how to update it.
struct OldComputerNote: View {
    @State private var open = false

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            Button {
                Haptics.tap()
                withAnimation(.snappy) { open.toggle() }
            } label: {
                HStack(spacing: 8) {
                    Text(tr("The computer has an old Hegemon", "На компьютере старый Hegemon")).font(.ui(15, .medium)).foregroundStyle(Theme.text)
                        .fixedSize(horizontal: false, vertical: true)
                    Spacer(minLength: 0)
                    if open { Image(systemName: "chevron.up").font(.ui(11, .semibold)).foregroundStyle(Theme.faint) } else {
                        Text(tr("Update", "Обновить")).font(.ui(14, .medium)).foregroundStyle(Theme.link).fixedSize()
                    }
                }
                .padding(.horizontal, 16).padding(.vertical, 13)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("list.oldComputer")
            if open {
                UpdateComputerNote(why: tr("Chats and tasks work, some other things don't.", "Чаты и задачи работают, кое-что другое нет."))
                    .padding(.horizontal, 16).padding(.bottom, 13)
            }
        }
    }
}

struct UpdateText: View {
    let title: String, text: String

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
            Text(text).font(.ui(14)).foregroundStyle(Theme.muted).lineSpacing(2)
        }
        .multilineTextAlignment(.leading)
        .fixedSize(horizontal: false, vertical: true)
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .combine)
    }
}

/// A command for a terminal; a tap copies it.
struct CommandBox: View {
    let command: String

    var body: some View {
        Button { UIPasteboard.general.string = command; Haptics.done() } label: {
            HStack(alignment: .firstTextBaseline, spacing: 10) {
                Text(command).font(.code(13)).foregroundStyle(Theme.text)
                    .multilineTextAlignment(.leading).fixedSize(horizontal: false, vertical: true)
                Spacer(minLength: 4)
                Image(systemName: "doc.on.doc").font(.ui(13)).foregroundStyle(Theme.muted)
            }
            .padding(.horizontal, 12).padding(.vertical, 10)
            .background(Theme.codeBg, in: .rect(cornerRadius: 10, style: .continuous))
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(tr("Copy \(command)", "Скопировать \(command)"))
    }
}
