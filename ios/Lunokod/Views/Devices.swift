import CoreImage.CIFilterBuiltins
import SwiftUI

// What's tied to the computer, and whose the computer is: two rows of the settings and the panels they open
// (backend/devices.go, account.go).

struct DeviceRow: Decodable, Identifiable, Equatable {
    var id: String
    var name: String
    var kind: String?
    var added: Date
    var lastSeen: Date?
    var online: Bool?
    var me: Bool?
    /// The app's version there, and whether it's too old to show everything; nil until it has connected since Dec 25.
    var app: String?
    var old: Bool?

    enum CodingKeys: String, CodingKey { case id, name, kind, added, online, me, app, old, lastSeen = "last_seen" }

    var icon: String {
        switch kind {
        case "ipad": "ipad"
        case "mac", "linux": "laptopcomputer"
        default: "iphone"
        }
    }
}

struct AccountState: Decodable, Equatable {
    struct Waiting: Decodable, Equatable { var mail: String, check: String, until: Date }
    var mail: String?
    /// How many are signed in with it, this one among them.
    var computers: Int?
    /// It can be deleted whole.
    var erase: Bool?
    var waiting: Waiting?
}

struct DeviceList: Decodable, Equatable {
    var computer: String
    var kind: String?
    var account: AccountState
    @RowByRow var devices: [DeviceRow]
}

/// A code for one more device.
struct NewCode: Decodable, Equatable {
    var id: String, link: String, digits: String?, until: Date
}

extension AppStore {
    func deviceList() async throws -> DeviceList {
        try Coding.decoder.decode(DeviceList.self, from: try await call("GET", "/api/devices"))
    }

    /// The email, asked of Lunokod's server now.
    func freshAccount() async throws -> AccountState {
        try Coding.decoder.decode(AccountState.self, from: try await call("GET", "/api/account", timeout: 40))
    }
}

/// The panels' frame, as the settings' own.
struct Panel<Content: View>: View {
    let title: String
    @ViewBuilder var content: Content

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                Text(title).font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                content
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 22)
            .padding(.top, 28)
            .padding(.bottom, 24)
        }
        .scrollBounceBehavior(.basedOnSize)
        .panelLook()
    }
}

private func note(_ text: String) -> some View {
    Text(text).font(.ui(15)).foregroundStyle(Theme.muted).lineSpacing(2)
        .fixedSize(horizontal: false, vertical: true)
}

// MARK: Devices

struct DevicesSheet: View {
    @Environment(AppStore.self) private var store
    @State private var list: DeviceList?
    @State private var error: String?
    @State private var adding = false
    @State private var renaming: DeviceRow?
    @State private var removing: DeviceRow?
    @State private var name = ""

    var body: some View {
        Panel(title: tr("Devices", "Устройства")) {
            if let list {
                note(tr("Connected to \(list.computer). Each sees all the chats and can give the agents work.",
                        "Подключены к компьютеру \(list.computer). Каждое видит все чаты и может давать агентам работу."))
                VStack(spacing: 0) {
                    ForEach(list.devices) { d in
                        if d.id != list.devices.first?.id { Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 56) }
                        row(d)
                    }
                }
                .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
                Button { Haptics.tap(); adding = true } label: {
                    Label(tr("Add a device", "Добавить устройство"), systemImage: "plus").frame(maxWidth: .infinity)
                }
                .buttonStyle(AmberButton())
                .accessibilityIdentifier("devices.add")
                .panel(isPresented: $adding, onDismiss: { Task { await load() } }) {
                    AddDeviceSheet(known: Set(list.devices.map(\.id))).environment(store)
                }
            } else if let error {
                note(error)
            } else {
                ProgressView().tint(Theme.accent).frame(maxWidth: .infinity)
            }
        }
        .task {
            while !Task.isCancelled {
                await load()
                try? await Task.sleep(for: .seconds(5))
            }
        }
        .alert(tr("Rename", "Переименовать"), isPresented: Binding(get: { renaming != nil }, set: { if !$0 { renaming = nil } }), presenting: renaming) { d in
            TextField(tr("Name", "Имя"), text: $name)
            Button(tr("Cancel", "Отмена"), role: .cancel) {}
            Button(tr("Save", "Сохранить")) { change("PATCH", d, ["name": name]) }
        }
        .asks($removing, title: { tr("Remove \($0.name)?", "Убрать \($0.name)?") }, yes: tr("Remove", "Убрать"),
              note: { _ in tr("It will no longer see the chats. To bring it back, connect it with a new code.", "Оно больше не увидит чаты. Чтобы вернуть его, подключите его по новому коду.") }) { change("DELETE", $0, nil) }
    }

    private func row(_ d: DeviceRow) -> some View {
        HStack(spacing: 12) {
            Image(systemName: d.icon).font(.ui(20)).foregroundStyle(Theme.muted).frame(width: 28)
            VStack(alignment: .leading, spacing: 2) {
                Text(d.name).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                Text(when(d)).font(.ui(13)).foregroundStyle(d.me == true || d.online == true ? Theme.green : Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
                if d.old == true, let v = d.app {
                    Text(tr("Lunokod \(v): update the app there", "Lunokod \(v): обновите там приложение")).font(.ui(13)).foregroundStyle(Theme.muted)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
            Spacer(minLength: 8)
            Menu {
                Button(tr("Rename", "Переименовать"), systemImage: "pencil") { name = d.name; renaming = d }
                if d.me != true { // this one: "Forget this Mac" in the settings
                    Button(tr("Remove", "Убрать"), systemImage: "trash", role: .destructive) { removing = d }
                }
            } label: {
                Image(systemName: "ellipsis").font(.ui(16, .semibold)).foregroundStyle(Theme.muted)
                    .frame(width: 44, height: 44).contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(tr("More for \(d.name)", "Ещё для \(d.name)"))
            .accessibilityIdentifier("devices.more." + d.name)
        }
        .padding(.leading, 16).padding(.trailing, 6).padding(.vertical, 8)
    }

    private func when(_ d: DeviceRow) -> String {
        if d.me == true { return tr("This device", "Это устройство") }
        if d.online == true { return tr("Connected now", "Сейчас на связи") }
        let day = Language.shared.dates("dMMM")
        let added = tr("added \(day.string(from: d.added))", "добавлено \(day.string(from: d.added))")
        guard let seen = d.lastSeen, seen.timeIntervalSince1970 > 0 else { return added }
        return tr("Last here \(day.string(from: seen)), \(added)", "Последний раз \(day.string(from: seen)), \(added)")
    }

    private func load() async {
        do {
            let l = try await store.deviceList()
            if l != list { withAnimation(list == nil ? nil : .snappy) { list = l } }
        } catch {
            if list == nil { self.error = error.localizedDescription }
        }
    }

    private func change(_ method: String, _ d: DeviceRow, _ body: [String: Any]?) {
        Task {
            do { try await store.call(method, "/api/devices/" + d.id, body: body) } catch { Log.add("devices: \(error)") }
            await load()
        }
    }
}

/// The code of this computer, for a new device to scan or type; closes over with a word once it's in.
struct AddDeviceSheet: View {
    @Environment(AppStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    let known: Set<String>
    @State private var code: NewCode?
    @State private var error: String?
    @State private var added: String?

    var body: some View {
        Panel(title: tr("Add a device", "Добавить устройство")) {
            if let added {
                Label(tr("Connected: \(added)", "Подключено: \(added)"), systemImage: "checkmark.circle.fill")
                    .font(.ui(18, .semibold)).foregroundStyle(Theme.green)
                    .accessibilityIdentifier("devices.added")
                Button { dismiss() } label: { Text(tr("Done", "Готово")).frame(maxWidth: .infinity) }.buttonStyle(AmberButton())
            } else if let code {
                note(tr("Open Lunokod on the new device and point it at this code, or type the digits there.",
                        "Откройте Lunokod на новом устройстве и наведите его камеру на этот код или введите там цифры."))
                VStack(spacing: 18) {
                    if let qr = Self.qr(code.link) {
                        Image(uiImage: qr).interpolation(.none).resizable().scaledToFit()
                            .padding(14).background(.white, in: .rect(cornerRadius: 18, style: .continuous))
                            .frame(maxWidth: 280)
                            .accessibilityLabel(tr("The code to scan", "Код для сканирования"))
                    }
                    if let digits = code.digits {
                        Text(PairView.grouped(digits))
                            .font(.code(30)).foregroundStyle(Theme.text).lineLimit(1).minimumScaleFactor(0.6)
                            .textSelection(.enabled)
                            .accessibilityIdentifier("devices.digits")
                    }
                    TimelineView(.periodic(from: .now, by: 1)) { t in
                        let left = max(0, Int(code.until.timeIntervalSince(t.date)))
                        Text(left > 0 ? tr("Works once, for another ", "Сработает один раз, ещё ") + String(format: "%d:%02d", left / 60, left % 60)
                             : tr("The code expired", "Код устарел"))
                            .font(.ui(14)).monospacedDigit().foregroundStyle(Theme.muted)
                    }
                }
                .frame(maxWidth: .infinity)
                Button { Haptics.tap(); Task { await make() } } label: { Text(tr("New code", "Новый код")).frame(maxWidth: .infinity) }.buttonStyle(QuietButton())
            } else if let error {
                note(error)
                Button { Task { await make() } } label: { Text(tr("Try again", "Попробовать снова")).frame(maxWidth: .infinity) }.buttonStyle(QuietButton())
            } else {
                ProgressView().tint(Theme.accent).frame(maxWidth: .infinity)
            }
        }
        .task {
            await make()
            while !Task.isCancelled, added == nil {
                try? await Task.sleep(for: .seconds(2))
                if let d = try? await store.deviceList().devices.first(where: { !known.contains($0.id) }) {
                    Haptics.done()
                    withAnimation(.snappy) { added = d.name }
                }
            }
        }
        .onDisappear { drop() } // a code nobody looks at any more shouldn't work
    }

    private func make() async {
        drop()
        code = nil
        error = nil
        do { code = try Coding.decoder.decode(NewCode.self, from: try await store.call("POST", "/api/pairing")) } catch { self.error = error.localizedDescription }
    }

    private func drop() {
        guard let id = code?.id, added == nil else { return }
        Task { try? await store.call("DELETE", "/api/pairing/" + id) }
    }

    private static func qr(_ s: String) -> UIImage? {
        let f = CIFilter.qrCodeGenerator()
        f.message = Data(s.utf8)
        f.correctionLevel = "L"
        guard let out = f.outputImage, let cg = CIContext().createCGImage(out, from: out.extent) else { return nil }
        return UIImage(cgImage: cg)
    }
}

// MARK: The computer's email

struct AccountSheet: View {
    var body: some View {
        Panel(title: tr("The computer's email", "Почта компьютера")) { AccountForm() }
    }
}

struct AccountForm: View {
    @Environment(AppStore.self) private var store
    @State private var list: DeviceList?
    @State private var mail = ""
    @State private var error: String?
    @State private var trouble: String? // nothing to show at all
    @State private var busy = false
    @State private var another = false // signed in or waiting, and asks for another address
    @State private var leaving = false
    @State private var counting = false
    @State private var erasing: AccountState? // asks whether to delete it, for how many computers
    @State private var erased: String? // the email that's just been deleted
    @FocusState private var typing: Bool

    private var looksLikeMail: Bool { mail.contains("@") && mail.split(separator: "@").last?.contains(".") == true }

    var body: some View {
        VStack(alignment: .leading, spacing: 20) {
            if let erased {
                gone(erased)
            } else if let list {
                if let w = list.account.waiting, !another { waiting(w) }
                else if let m = list.account.mail, !another { signedIn(m, list.computer) }
                else { ask(list.computer) }
                if let error {
                    Text(error).font(.ui(14)).foregroundStyle(Theme.red).fixedSize(horizontal: false, vertical: true)
                }
            } else if let trouble {
                note(trouble)
                note(Self.unreachable)
            } else {
                ProgressView().tint(Theme.accent).frame(maxWidth: .infinity)
            }
        }
        .task {
            while !Task.isCancelled {
                await load()
                try? await Task.sleep(for: .seconds(2.5))
            }
        }
    }

    private func ask(_ computer: String) -> some View {
        Group {
            note(tr("The email says whose computer \(computer) is. We'll send a letter with a link, which can be opened on any device. Your devices need no email, a code is enough for them.",
                    "По почте понятно, чей это компьютер \(computer). Пришлём письмо со ссылкой, её можно открыть на любом устройстве. Устройствам почта не нужна, им хватает кода."))
            TextField(String("you@example.com"), text: $mail) // as a literal it's Markdown, and came out a blue link
                .keyboardType(.emailAddress).textContentType(.emailAddress)
                .textInputAutocapitalization(.never).autocorrectionDisabled()
                .font(.ui(17)).foregroundStyle(Theme.text)
                .padding(.horizontal, 14).padding(.vertical, 13)
                .background(Theme.raised, in: .rect(cornerRadius: 12, style: .continuous))
                .focused($typing).submitLabel(.send)
                .contentShape(Rectangle()).onTapGesture { typing = true }
                .onSubmit(send)
                .accessibilityIdentifier("account.mail")
            Button(action: send) {
                Text(busy ? tr("Sending…", "Отправляю…") : tr("Send the letter", "Отправить письмо")).frame(maxWidth: .infinity)
            }
            .buttonStyle(AmberButton()).disabled(busy || !looksLikeMail)
            .accessibilityIdentifier("account.send")
            if another { Button { another = false; error = nil } label: { Text(tr("Cancel", "Отмена")).frame(maxWidth: .infinity) }.buttonStyle(QuietButton()) }
            keeps
        }
    }

    private func waiting(_ w: AccountState.Waiting) -> some View {
        Group {
            note(tr("A letter is on its way to \(w.mail). Open its link on any device, check that the page shows this number, and press “Let it in”.",
                    "Письмо отправлено на \(w.mail). Откройте ссылку из него на любом устройстве, проверьте, что на странице это же число, и нажмите «Впустить»."))
            Text(w.check).font(.code(40)).kerning(8).foregroundStyle(Theme.text).frame(maxWidth: .infinity)
                .accessibilityIdentifier("account.check")
            HStack(spacing: 10) {
                ProgressView().tint(Theme.accent)
                Text(tr("Waiting", "Жду")).font(.ui(15)).foregroundStyle(Theme.muted)
            }
            .frame(maxWidth: .infinity)
            Button { mail = w.mail; another = true } label: { Text(tr("No letter, or another address", "Письма нет или другой адрес")).frame(maxWidth: .infinity) }.buttonStyle(QuietButton())
        }
    }

    private func signedIn(_ m: String, _ computer: String) -> some View {
        Group {
            VStack(alignment: .leading, spacing: 3) {
                Text(m).font(.ui(17, .semibold)).foregroundStyle(Theme.text).textSelection(.enabled)
                    .accessibilityIdentifier("account.now")
                Text(tr("\(computer) is signed in", "Компьютер \(computer) вошёл")).font(.ui(14)).foregroundStyle(Theme.green)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(16).background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
            Button { mail = ""; another = true } label: { Text(tr("Another address", "Другой адрес")).frame(maxWidth: .infinity) }.buttonStyle(QuietButton())
            Button { leaving = true } label: { Text(tr("Sign out", "Выйти")).foregroundStyle(Theme.red).frame(maxWidth: .infinity) }.buttonStyle(QuietButton())
                .asks(tr("Sign the computer out?", "Выйти на этом компьютере?"), $leaving, yes: tr("Sign out", "Выйти"),
                      note: tr("Lunokod's server forgets this computer and the names of its devices. The email itself goes with its last computer. The devices stay connected.", "Сервер Lunokod забудет этот компьютер и имена его устройств. Саму почту забудет с последним её компьютером. Устройства останутся подключены.")) { change("DELETE", nil) }
            if list?.account.erase == true {
                Button { Haptics.tap(); count() } label: {
                    Text(counting ? tr("One moment…", "Секунду…") : tr("Delete the email from the server", "Удалить почту с сервера")).foregroundStyle(Theme.red).frame(maxWidth: .infinity)
                }
                .buttonStyle(QuietButton()).disabled(counting || busy)
                .accessibilityIdentifier("account.erase")
                .asks($erasing, title: { tr("Delete \($0.mail ?? "")?", "Удалить \($0.mail ?? "")?") }, yes: tr("Delete", "Удалить"), note: Self.takes) { a in
                    if let m = a.mail { erase(m) }
                }
            }
            keeps
        }
    }

    private static func takes(_ a: AccountState) -> String {
        let n = a.computers ?? 1
        return (n > 1 ? tr("\(n) computers are signed in with it, this one among them. All of them will be signed out, and Lunokod's server forgets their names and their devices' names.",
                           "С ней вошли компьютеры, вместе с этим их \(n). Все они выйдут, а сервер Lunokod забудет их имена и имена их устройств.")
                : tr("Only this computer is signed in with it. Lunokod's server forgets its name and its devices' names.",
                     "С ней вошёл только этот компьютер. Сервер Lunokod забудет его имя и имена его устройств."))
            + " " + tr("The chats stay, and the devices stay connected.", "Чаты останутся, устройства останутся подключены.")
    }

    private static var unreachable: String {
        tr("To delete the email from Lunokod's server, turn this computer on and come back here. If it's gone for good, sign in another computer with the same email and delete it there.",
           "Чтобы удалить почту с сервера Lunokod, включите этот компьютер и вернитесь сюда. Если его больше нет, войдите с той же почтой на другом компьютере и удалите её там.")
    }

    private func gone(_ m: String) -> some View {
        Group {
            VStack(alignment: .leading, spacing: 3) {
                Text(m).font(.ui(17, .semibold)).foregroundStyle(Theme.text)
                Text(tr("Deleted from Lunokod's server", "Удалена с сервера Lunokod")).font(.ui(14)).foregroundStyle(Theme.green)
                    .accessibilityIdentifier("account.erased")
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(16).background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
            note(tr("The chats are where they were, and the devices are still connected. Other computers with this email will notice within an hour; one that's off, once it's on.",
                    "Чаты на месте, устройства по-прежнему подключены. Другие компьютеры с этой почтой узнают об этом в течение часа, выключенные после включения."))
            Button { erased = nil } label: { Text(tr("Sign in with an email", "Войти с почтой")).frame(maxWidth: .infinity) }.buttonStyle(QuietButton())
        }
    }

    private var keeps: some View {
        Text(tr("Lunokod's server keeps the email, the computer's name, and the names of its devices with when they were here. ",
                "Сервер Lunokod хранит почту, имя компьютера, имена его устройств и когда они были на связи. ")
             + (store.namesProjects || store.server == nil ? tr("It can't see the chats.", "Чатов он не видит.")
                : tr("It can't see the chats, except the start of a new project's first message, for its name: this version on the computer still sends it.",
                     "Чатов он не видит, кроме начала первого сообщения нового проекта, для его имени: эта версия на компьютере его ещё отправляет.")))
            .font(.ui(13)).foregroundStyle(Theme.muted)
            .fixedSize(horizontal: false, vertical: true)
    }

    private func send() {
        guard looksLikeMail, !busy else { return }
        typing = false
        change("POST", ["mail": mail, "lang": Language.shared.code])
    }

    /// How many computers it would take is asked anew: what the computer remembers may be an hour old.
    private func count() {
        counting = true
        error = nil
        Task {
            do {
                let a = try await store.freshAccount()
                if a.mail != nil { erasing = a } else { await load() } // deleted meanwhile from another computer
            } catch { self.error = Self.why(error) }
            counting = false
        }
    }

    private func erase(_ m: String) {
        busy = true
        error = nil
        Task {
            do {
                try await store.call("POST", "/api/account/erase", body: ["mail": m], timeout: 40)
                await load()
                Haptics.done()
                withAnimation(.snappy) { erased = m }
            } catch {
                self.error = Self.why(error)
                await load()
            }
            busy = false
        }
    }

    /// With what to do, when it's the computer that can't be reached.
    private static func why(_ e: Error) -> String {
        e.localizedDescription + (e is RelayConnection.RelayError ? "\n\n" + unreachable : "")
    }

    private func change(_ method: String, _ body: [String: Any]?) {
        busy = true
        error = nil
        Task {
            do {
                try await store.call(method, "/api/account", body: body, timeout: 40)
                await load()
                another = false
            } catch { self.error = error.localizedDescription }
            busy = false
        }
    }

    private func load() async {
        do {
            let l = try await store.deviceList()
            if l != list { withAnimation(list == nil ? nil : .snappy) { list = l } }
        } catch {
            if list == nil { trouble = error.localizedDescription }
        }
    }
}
