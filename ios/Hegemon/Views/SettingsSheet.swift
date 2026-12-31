import SwiftUI

/// The settings: only what differs between people and can't be found out; the rest has one way of working, in the code (the user, Dec
/// 25; docs/settings.md, Settings). The model and the notifications are kept on the computer (settings.go), the same for every
/// device; the interface's language is this device's own (Language.swift). Opened by the gear over the list.
struct SettingsSheet: View {
    @Environment(AppStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    @Environment(\.openURL) private var openURL
    @State private var error: String?
    @State private var choosing = false
    @State private var confirmForget = false
    @State private var agents = false
    @State private var devices = false
    @State private var account = false
    @State private var again = false
    @State private var adding = false
    @State private var tied: DeviceList?
    @State private var report = false
    @State private var deleted = false
    @State private var gone = 0
    @State private var consent = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 26) {
                Text(tr("Settings", "Настройки")).font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                app
                if let s = store.settings {
                    newChats(s)
                    if let on = s.pushDone { notifications(on) }
                } else {
                    Group {
                        if store.connection == .online && store.listLoaded {
                            UpdateComputerNote(why: tr("To see the settings, update Hegemon on the computer.", "Чтобы видеть настройки, обновите Hegemon на компьютере."))
                        } else {
                            Text(tr("The settings are kept on \(store.mac?.name ?? ""). They show up here once there's a connection.", "Настройки хранятся на \(store.mac?.name ?? ""). Они появятся здесь, когда будет связь."))
                                .font(.ui(15)).foregroundStyle(Theme.muted)
                                .fixedSize(horizontal: false, vertical: true)
                        }
                    }
                    .accessibilityIdentifier("settings.none")
                }
                mac
                section(tr("Another computer", "Другой компьютер")) {
                    opens(tr("Add a computer", "Добавить компьютер"), "", id: "addComputer") { adding = true }
                }
                .addComputer($adding, store)
                #if targetEnvironment(macCatalyst)
                section(tr("This Mac", "Этот Мак")) { ThisMacRows(close: { dismiss() }) }
                #endif
            }
            .padding(.horizontal, 22)
            .padding(.top, 28)
            .padding(.bottom, 24)
        }
        .scrollBounceBehavior(.basedOnSize)
        .panelLook()
        .connectAgain($again, store)
        .alert(tr("Couldn't save it", "Не удалось сохранить"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) {
            Button("OK") {}
        } message: {
            Text(error ?? "")
        }
    }

    // MARK: Sections

    private var app: some View {
        let device = UIDevice.current.userInterfaceIdiom == .phone ? tr("iPhone", "айфоне") : ProcessInfo.processInfo.isMacCatalystApp ? tr("Mac", "Маке") : tr("iPad", "айпаде")
        let l = Language.system, system = l == .russian ? tr("Russian", "русский") : l == .english ? tr("English", "английский") : l.name
        let here = tr("On this device only. The agents answer in the language you write in.", "Только на этом устройстве. Агенты отвечают на языке, на котором пишете вы.")
        // The system's own is there as "System"; picked in the settings of iOS, any other is shown too.
        let more = Language.shared.choice.flatMap { $0 == .english || $0 == .russian ? nil : [Option(Optional($0), $0.name, here)] } ?? []
        return section(tr("App", "Приложение")) {
            picker(tr("Language", "Язык"), id: "appLanguage", now: Language.shared.choice, [
                Option(Tongue?.none, tr("System", "Как в системе"), tr("As on this \(device), now \(system).", "Как на этом \(device), сейчас \(system).")),
                Option(.english, "English", here),
                Option(.russian, "Русский", here),
            ] + more) { c in
                Haptics.tap()
                Language.shared.pick(c)
                store.sendPushToken() // the pushes' language too
            }
            divider
            SpeechModelRow()
            divider
            if !store.isExample {
                opens(ConsentSheet.title, Engine.allCases.filter { Consent.shared.has($0) }.map(\.name).joined(separator: ", "), id: "consent") { consent = true }
                    .panel(isPresented: $consent) { ConsentSheet().environment(store) }
                divider
            }
            says(tr("Version", "Версия"), AppVersion.number, id: "appVersion")
            if store.server?.wantsNewerApp == true {
                divider
                UpdateText(title: Update.appTitle, text: tr("The computer has a newer Hegemon, and this app doesn't show all it can do. ", "На компьютере Hegemon новее, и это приложение показывает не всё, что он умеет. ") + Update.appHow)
                    .padding(.horizontal, 16).padding(.vertical, 13)
                    .accessibilityIdentifier("update.app")
            } else if let v = store.server?.newerApp {
                divider
                UpdateText(title: tr("Version \(v) is out", "Вышла версия \(v)"), text: Update.appHow)
                    .padding(.horizontal, 16).padding(.vertical, 13)
                    .accessibilityIdentifier("newer.app")
            }
            if !store.isExample { // nothing leaves the device from there; the first screen has it
                divider
                opens(ReportSheet.title, "", id: "report") { report = true }
                    .panel(isPresented: $report) { ReportSheet().environment(store) }
            }
            divider
            opens(Privacy.title, "", id: "privacy") { openURL(Privacy.url) }
        }
    }

    /// The agent and the model of new chats, one choice: every model belongs to an agent.
    private func newChats(_ s: ServerSettings) -> some View {
        // Nothing chosen: what the Mac takes then, Claude where there is one.
        let model = s.model.isEmpty ? store.startsOn?.model ?? "" : s.model
        let engine = Engine(model)
        let pick = ModelPick(model, (s.model.isEmpty ? s.effort ?? store.startsOn?.effort : s.effort) ?? "")
        let level = store.models.level(pick).map { " · " + ModelInfo.effortName($0) } ?? ""
        let name = (model.isEmpty ? tr("Default", "По умолчанию") + (store.models.of("")?.note.map { tr(", now \($0)", ", сейчас \($0)") } ?? "")
            : Models.label((model, nil), list: store.models)) + level
        return section(tr("New chats", "Новые чаты")) {
            Button { Haptics.tap(); choosing = true } label: {
                VStack(alignment: .leading, spacing: 3) {
                    HStack(alignment: .firstTextBaseline, spacing: 8) {
                        Text(tr("Agent and model", "Агент и модель")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                        Spacer(minLength: 8)
                        HStack(spacing: 5) {
                            Text(engine.name)
                            Image(systemName: "chevron.right").font(.ui(10.5, .semibold))
                        }
                        .font(.ui(14.5, .medium)).foregroundStyle(Theme.accent)
                        .fixedSize()
                    }
                    Text(name).font(.ui(14.5, .medium)).foregroundStyle(Theme.text)
                    if let why = store.startsOn?.why, let on = store.startsOn?.model {
                        Text(ServerText.show(why) + "." + (on == model ? "" : tr(" New chats start on ", " Новые чаты пока начинаются на ") + (Engine(on) == engine ? Models.label((on, nil), list: store.models) : Engine(on).name) + "."))
                            .foregroundStyle(Theme.attention)
                    }
                    Text(tr("Every new project starts with it, also one made from another chat. Each chat's own is by its message box, and its tasks go on that one.",
                            "С ней начинается каждый новый проект, и созданный из другого чата тоже. У каждого чата своя, рядом с полем ввода, на ней идут и его задачи."))
                    if engine == .antigravity { Text(Engine.googleKeeps) }
                }
                .font(.ui(13)).foregroundStyle(Theme.muted)
                .multilineTextAlignment(.leading)
                .fixedSize(horizontal: false, vertical: true)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 16).padding(.vertical, 12)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .panel(isPresented: $choosing, width: 580, closes: false) {
                ModelSheet(store: store, now: pick) { p in
                    if let p { Task { if let e = await store.setStart(p) { error = e } } }
                }
            }
            .accessibilityLabel(tr("Agent and model", "Агент и модель"))
            .accessibilityValue(engine.name + ", " + name)
            .accessibilityIdentifier("settings.model")
        }
    }

    /// That an agent waits, or that the work stopped, is always told; what's finished may be too much for some.
    private func notifications(_ on: Bool) -> some View {
        section(tr("Notifications", "Уведомления")) {
            Toggle(isOn: Binding(get: { on }, set: { save(\.pushDone, .pushDone, $0) })) {
                texts(tr("When it's done", "Когда готово"), tr("An answer is ready, a task is done. Off: only when an agent waits for you or the work stopped.",
                                                              "Ответ готов, задача сделана. Если выключить: только когда агент ждёт вас или работа остановилась."))
            }
            .tint(Theme.accent.opacity(0.7))
            .padding(.horizontal, 16).padding(.vertical, 12)
            .accessibilityIdentifier("settings.pushDone")
        }
    }

    /// The computer as a server (backend/stay_awake.go). What it can't do is said here: a closed lid.
    private func awake(_ on: Bool, _ sleep: SleepState) -> some View {
        let title = sleep.laptop ? tr("Don't sleep while plugged in", "Не засыпать на зарядке") : tr("Don't fall asleep", "Не засыпать")
        let reach = trc("The Mac can always be reached from your phone; its display still goes off.", "Мак всегда доступен с телефона, экран при этом гаснет.")
        let lid = sleep.laptop ? tr(" On battery or with the lid closed it sleeps as usual.", " От батареи и с закрытой крышкой он засыпает как обычно.") : ""
        return Toggle(isOn: Binding(get: { on }, set: { save(\.stayAwake, .stayAwake, $0) })) {
            VStack(alignment: .leading, spacing: 5) {
                texts(title, reach + lid)
                if sleep.off {
                    Text(trc("Sleep on the Mac is already off right now, without Hegemon: it stays awake whatever is chosen here.",
                             "Сейчас сон на Маке уже отключён без Hegemon: он не заснёт, что бы здесь ни было выбрано."))
                        .font(.ui(13)).foregroundStyle(Theme.text)
                        .multilineTextAlignment(.leading)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
        }
        .tint(Theme.accent.opacity(0.7))
        .padding(.horizontal, 16).padding(.vertical, 12)
        .accessibilityIdentifier("settings.stayAwake")
    }

    private var mac: some View {
        section(trc("Mac", "Мак")) {
            HStack(spacing: 12) {
                Text(store.mac?.name ?? "").font(.ui(15.5, .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                Spacer(minLength: 8)
                Text(store.connection == .online ? tr("Connected", "На связи") : store.connection == .connecting ? tr("Connecting", "Подключение") : tr("Offline", "Не в сети"))
                    .font(.ui(14)).foregroundStyle(store.connection == .online ? Theme.green : Theme.muted)
            }
            .padding(.horizontal, 16).frame(minHeight: 50)
            if case .offline(let trouble) = store.connection {
                divider
                OfflineNote(trouble: trouble, name: store.mac?.name ?? "") { again = true }
            }
            divider
            WayRow()
            if let v = store.server {
                divider
                says(tr("Hegemon's version", "Версия Hegemon"), v.version.flatMap { $0.isEmpty ? nil : $0 } ?? tr("From the sources", "Из исходников"), id: "computerVersion")
                if v.old, store.settings != nil { // without the settings it's said in their place
                    divider
                    UpdateComputerNote(why: tr("The Hegemon there is older than this app, and some things don't work.", "Hegemon там старее этого приложения, и кое-что не работает."))
                        .padding(.horizontal, 16).padding(.vertical, 13)
                }
            }
            if let on = store.settings?.stayAwake, let sleep = store.sleep {
                divider
                awake(on, sleep)
            }
            divider
            Button { Haptics.tap(); agents = true } label: {
                HStack(spacing: 12) {
                    Text(UsageView.title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                    Spacer(minLength: 8)
                    Text(store.agentsKnown ? store.agentsWord : "").font(.ui(14)).foregroundStyle(Theme.muted).lineLimit(1)
                    Image(systemName: "chevron.right").font(.ui(12, .semibold)).foregroundStyle(Theme.faint)
                }
                .padding(.horizontal, 16).frame(minHeight: 50)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("settings.agents")
            .panel(isPresented: $agents, height: 720) { UsageSheet().environment(store) }
            divider
            opens(tr("Devices", "Устройства"), tied.map { "\($0.devices.count)" } ?? "", id: "devices") { devices = true }
                .panel(isPresented: $devices, onDismiss: look) { DevicesSheet().environment(store) }
            divider
            opens(tr("Email", "Почта"), tied.map { $0.account.mail ?? tr("Not signed in", "Не указана") } ?? "", id: "account") { account = true }
                .panel(isPresented: $account, onDismiss: look) { AccountSheet().environment(store) }
            if gone > 0 {
                divider
                opens(tr("Deleted chats", "Удалённые чаты"), "\(gone)", id: "deleted") { deleted = true }
                    .panel(isPresented: $deleted, onDismiss: look) { DeletedChatsSheet().environment(store) }
            }
            if !store.isExample { divider; forget }
        }
        .onAppear {
            look()
            #if DEBUG
            switch UserDefaults.standard.string(forKey: "demoPanel") { // with -demoSettings YES
            case "devices": devices = true
            case "account": account = true
            case "report": report = true
            default: break
            }
            #endif
        }
    }

    private var forget: some View {
        Button { confirmForget = true } label: {
            Text(trc("Forget this Mac", "Забыть этот Мак")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.red)
                .frame(maxWidth: .infinity, minHeight: 50, alignment: .leading)
                .padding(.horizontal, 16)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("settings.forget")
        .asks(trc("Forget this Mac?", "Забыть этот Мак?"), $confirmForget, yes: tr("Forget", "Забыть"),
              note: tr("The chats stay on the computer. To see them here again, connect with a new code: from another device, or from “~/.local/bin/hegemon pair” on the computer.",
                       "Чаты останутся на компьютере. Чтобы снова видеть их здесь, подключитесь по новому коду: с другого устройства или командой «~/.local/bin/hegemon pair» на компьютере.")) {
            dismiss()
            guard let id = store.mac?.id else { return }
            Task { // the panel goes first: with the other computer's screens it was drawn anew for a moment
                try? await Task.sleep(for: .seconds(0.45))
                Computers.shared.forget(id)
            }
        }
    }

    private func look() {
        Task { if let l = try? await store.deviceList() { tied = l } }
        if store.server?.can("deleted") == true { Task { if let d = try? await store.deletedChats() { gone = d.count } } }
    }

    private func says(_ title: String, _ value: String, id: String) -> some View {
        HStack(spacing: 12) {
            Text(title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
            Spacer(minLength: 8)
            Text(value).font(.ui(14)).foregroundStyle(Theme.muted).lineLimit(1)
        }
        .padding(.horizontal, 16).frame(minHeight: 50)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("settings." + id)
    }

    private func opens(_ title: String, _ now: String, id: String, _ open: @escaping () -> Void) -> some View {
        Button { Haptics.tap(); open() } label: {
            HStack(spacing: 12) {
                Text(title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                Spacer(minLength: 8)
                Text(now).font(.ui(14)).foregroundStyle(Theme.muted).lineLimit(1).truncationMode(.middle)
                Image(systemName: "chevron.right").font(.ui(12, .semibold)).foregroundStyle(Theme.faint)
            }
            .padding(.horizontal, 16).frame(minHeight: 50)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("settings." + id)
    }

    // MARK: Rows

    private struct Option<V: Hashable>: Identifiable {
        let value: V, name: String, note: String
        var id: V { value }
        init(_ value: V, _ name: String, _ note: String) { self.value = value; self.name = name; self.note = note }
    }

    private func section(_ title: String, @ViewBuilder _ rows: () -> some View) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            Text(title).font(.ui(13.5, .medium)).foregroundStyle(Theme.muted).padding(.leading, 16)
            VStack(spacing: 0) { rows() }
                .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
        }
    }

    private var divider: some View {
        Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 16)
    }

    private func texts(_ title: String, _ note: String) -> some View {
        VStack(alignment: .leading, spacing: 3) {
            Text(title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
            Text(note).font(.ui(13)).foregroundStyle(Theme.muted)
        }
        .multilineTextAlignment(.leading)
        .fixedSize(horizontal: false, vertical: true)
    }

    /// The setting, what the chosen value means under it, and the value, which opens the others.
    private func picker<V: Hashable>(_ title: String, id: String, now: V?, _ options: [Option<V>], _ set: @escaping (V) -> Void) -> some View {
        let chosen = options.first { $0.value == now }
        return Menu {
            ForEach(options) { o in
                Toggle(o.name, isOn: Binding(get: { o.value == now }, set: { _ in set(o.value) }))
            }
        } label: {
            VStack(alignment: .leading, spacing: 3) {
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    Text(title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                    Spacer(minLength: 8)
                    HStack(spacing: 5) {
                        Text(chosen?.name ?? "")
                        Image(systemName: "chevron.up.chevron.down").font(.ui(10.5, .semibold))
                    }
                    .font(.ui(14.5, .medium)).foregroundStyle(Theme.accent)
                    .fixedSize()
                }
                Text(chosen?.note ?? "").font(.ui(13)).foregroundStyle(Theme.muted)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .multilineTextAlignment(.leading)
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 16).padding(.vertical, 12)
            .contentShape(Rectangle())
        }
        .menuOrder(.fixed)
        .buttonStyle(.plain)
        .accessibilityLabel(title)
        .accessibilityValue(chosen?.name ?? "")
        .accessibilityIdentifier("settings." + id)
    }

    private func save<V: Equatable>(_ key: WritableKeyPath<ServerSettings, V>, _ name: ServerSettings.CodingKeys, _ value: V) {
        Haptics.tap()
        Task { if let e = await store.set(key, name, value) { error = e } }
    }
}
