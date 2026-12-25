import SwiftUI

/// This app's version, and what goes together with which server (docs/versions.md).
enum AppVersion {
    /// From MARKETING_VERSION in project.yml, the one place.
    static let number = Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? ""
    /// What this app can show, said in the hello. The server says which it wants (`appWanted` in backend/relay.go).
    static let api = 1
    /// The server everything here works with (`apiVersion` there). One with less: "Update the computer".
    static let server = 3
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

    enum CodingKeys: String, CodingKey { case api, version, newer, ready, newerWhy = "newer_why", appApi = "app_api" }

    var old: Bool { (api ?? 1) < AppVersion.server }
    var wantsNewerApp: Bool { (appApi ?? 0) > AppVersion.api }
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
