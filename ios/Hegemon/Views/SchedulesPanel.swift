import SwiftUI

/// Over a list of tasks: what goes by the clock, in a quiet line with the next time; the rest is a tap away. Nothing while there's none, since
/// they're made by words in the chat (docs/projects-list.md, By the clock).
struct SchedulesRow: View {
    let store: AppStore
    /// Only this chat's; nil: all.
    var chat: String?
    @State private var open = false

    private var list: [Schedule] { store.schedules.filter { chat == nil || $0.chat == chat } }

    var body: some View {
        let list = list
        if !list.isEmpty {
            Button { Haptics.tap(); open = true } label: {
                HStack(spacing: 8) {
                    Text(tr("On schedule", "По расписанию")).font(.ui(15)).foregroundStyle(Theme.muted)
                    Text("\(list.count)").font(.ui(15).monospacedDigit()).foregroundStyle(Theme.faint)
                    Spacer(minLength: 8)
                    Text(list.filter { $0.next != nil }.min { $0.next! < $1.next! }?.nextWords ?? tr("Paused", "На паузе"))
                        .font(.ui(15, .medium).monospacedDigit()).foregroundStyle(Theme.text).lineLimit(1)
                    Image(systemName: "chevron.right").font(.ui(11, .medium)).foregroundStyle(Theme.faint).accessibilityHidden(true)
                }
                .padding(.vertical, 8)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("schedules.open")
            .panel(isPresented: $open, width: 600, height: 640) { SchedulesPanel(store: store, chat: chat) }
            #if DEBUG
            .onAppear { if UserDefaults.standard.string(forKey: "demoSchedule") != nil { open = true } } // -demoSchedule list | <its ID> | edit:<its ID>
            #endif
        }
    }
}

private struct SchedulesPanel: View {
    let store: AppStore
    let chat: String?
    @Environment(\.dismiss) private var dismiss
    @State private var path: [String] = []

    private var list: [Schedule] { store.schedules.filter { chat == nil || $0.chat == chat } }

    var body: some View {
        NavigationStack(path: $path) {
            ScrollView {
                VStack(alignment: .leading, spacing: 10) {
                    ForEach(list) { s in
                        Button { Haptics.tap(); path.append(s.id) } label: { card(s) }
                            .buttonStyle(.plain)
                            .accessibilityElement(children: .combine)
                            .accessibilityIdentifier("schedules.row")
                    }
                    Text(tr("To add one, say in the chat what is to be done and when.", "Чтобы добавить, скажите в чате, что и когда делать."))
                        .font(.ui(14)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                        .padding(.top, 6).padding(.leading, 4)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 18).padding(.vertical, 12)
            }
            .background(Theme.surface)
            .navigationTitle(tr("On schedule", "По расписанию"))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                #if !targetEnvironment(macCatalyst)
                ToolbarItem(placement: .topBarTrailing) {
                    Button { dismiss() } label: { Image(systemName: "xmark").foregroundStyle(Theme.text) }
                        .accessibilityLabel(tr("Close", "Закрыть")).accessibilityIdentifier("schedules.close")
                }
                #endif
            }
            .navigationDestination(for: String.self) { SchedulePage(store: store, id: $0) { path = [] } }
        }
        .tint(Theme.accent)
        .panelLook([.large], grabber: .hidden)
        .onChange(of: list.isEmpty) { _, none in if none { dismiss() } }
        #if DEBUG
        .onAppear {
            if let id = UserDefaults.standard.string(forKey: "demoSchedule"), id != "list" { path = [id.replacingOccurrences(of: "edit:", with: "")] }
        }
        #endif
    }

    private func card(_ s: Schedule) -> some View {
        HStack(spacing: 10) {
            VStack(alignment: .leading, spacing: 4) {
                if chat == nil { Text(s.project).font(.ui(13, .medium)).foregroundStyle(Theme.violet) }
                Text(s.title).font(.ui(16.5, .medium)).foregroundStyle(Theme.text)
                Text(s.rule).font(.ui(14)).foregroundStyle(Theme.muted)
                if s.once == nil || s.isPaused {
                    Text(s.isPaused ? s.nextWords : tr("Next: \(s.nextWords)", "Следующий раз: \(s.nextWords)"))
                        .font(.ui(14)).foregroundStyle(s.isPaused ? Theme.faint : Theme.accent)
                }
            }
            .multilineTextAlignment(.leading)
            .fixedSize(horizontal: false, vertical: true)
            Spacer(minLength: 6)
            Image(systemName: "chevron.right").font(.ui(12, .semibold)).foregroundStyle(Theme.faint)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .pageCard()
        .contentShape(Rectangle())
    }
}

/// One of them: when, what, its runs, and what can be done with it.
private struct SchedulePage: View {
    let store: AppStore
    let id: String
    let gone: () -> Void
    @State private var editing = false
    @State private var deleting = false
    @State private var busy = false
    @State private var error: String?
    @State private var over: TaskOver?

    private var schedule: Schedule? { store.schedules.first { $0.id == id } }

    var body: some View {
        ScrollView {
            if let s = schedule {
                VStack(alignment: .leading, spacing: 18) {
                    VStack(alignment: .leading, spacing: 5) {
                        Text(s.title).font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                        Text(s.rule).font(.ui(16)).foregroundStyle(Theme.text)
                        if s.readonly == true { Text(tr("Changes no files", "Не меняет файлы")).font(.ui(14)).foregroundStyle(Theme.muted) }
                    }
                    AutoSwitch(title: s.isPaused ? tr("Paused", "На паузе") : tr("On", "Включено"), on: !s.isPaused,
                               note: s.isPaused ? tr("Doesn’t start by itself.", "Само не начинается.") : tr("Next: \(s.nextWords)", "Следующий раз: \(s.nextWords)")) { on in
                        run { await store.scheduleCall("PATCH", id, "", ["paused": !on]) }
                    }
                    .accessibilityIdentifier("schedule.on")
                    Text(s.text).font(.ui(16)).lineSpacing(3).foregroundStyle(Theme.text)
                        .textSelection(.enabled)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .pageCard()
                    HStack(spacing: 10) {
                        Button { Haptics.tap(); editing = true } label: { Text(tr("Change", "Изменить")).frame(maxWidth: .infinity) }
                            .buttonStyle(QuietButton()).accessibilityIdentifier("schedule.edit")
                        Button { Haptics.tap(); run { await store.scheduleCall("POST", id, "/run") } } label: { Text(tr("Start now", "Начать сейчас")).frame(maxWidth: .infinity) }
                            .buttonStyle(QuietButton()).accessibilityIdentifier("schedule.run")
                    }
                    .disabled(busy)
                    runs(s)
                    Button(role: .destructive) { deleting = true } label: { Text(tr("Delete schedule", "Удалить расписание")).frame(maxWidth: .infinity) }
                        .buttonStyle(QuietButton(ink: .red)).disabled(busy).accessibilityIdentifier("schedule.delete")
                }
                .padding(.horizontal, 20).padding(.vertical, 14)
            }
        }
        .background(Theme.surface)
        .navigationBarTitleDisplayMode(.inline)
        .taskOver($over)
        .panel(isPresented: $editing, width: 560, height: 640, closes: false) { if let s = schedule { ScheduleEditor(store: store, schedule: s) } }
        .confirmationDialog(tr("Delete this schedule?", "Удалить это расписание?"), isPresented: $deleting, titleVisibility: .visible) {
            Button(tr("Delete", "Удалить"), role: .destructive) { run { await store.scheduleCall("DELETE", id) } }
        } message: {
            Text(tr("What it has done stays in the history.", "Всё, что по нему сделано, останется в истории."))
        }
        .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) {
            Button("OK") {}
        } message: {
            Text(error ?? "")
        }
        .onChange(of: schedule == nil) { _, none in if none { gone() } } // deleted, or it was for once
        #if DEBUG
        .onAppear { if UserDefaults.standard.string(forKey: "demoSchedule")?.hasPrefix("edit:") == true { editing = true } }
        #endif
    }

    @ViewBuilder private func runs(_ s: Schedule) -> some View {
        if !s.runs.isEmpty {
            VStack(alignment: .leading, spacing: 10) {
                Text(tr("Runs", "Запуски")).font(.ui(17, .semibold)).foregroundStyle(Theme.text).accessibilityAddTraits(.isHeader)
                ForEach(s.runs) { r in
                    Button { show(s, r) } label: {
                        HStack(alignment: .firstTextBaseline, spacing: 8) {
                            VStack(alignment: .leading, spacing: 2) {
                                Text(TimeStamp.moment(r.date)).font(.ui(15).monospacedDigit()).foregroundStyle(Theme.text)
                                if let d = r.late, r.over == nil {
                                    Text(tr("Was due \(TimeStamp.moment(d))", "По расписанию: \(TimeStamp.moment(d))")).font(.ui(13)).foregroundStyle(Theme.muted)
                                }
                            }
                            Spacer(minLength: 8)
                            Text(words(r)).font(.ui(14)).foregroundStyle(color(r)).multilineTextAlignment(.trailing)
                            if (r.task != nil && r.stage != nil) || r.over != nil { Image(systemName: "chevron.right").font(.ui(11, .semibold)).foregroundStyle(Theme.faint) }
                        }
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .disabled((r.key == nil || r.stage == nil) && r.over == nil)
                    .accessibilityIdentifier("schedule.runrow")
                }
            }
        }
    }

    private func words(_ r: Schedule.Run) -> String {
        if r.over != nil { return tr("Skipped: the last one wasn’t finished", "Пропущен: прошлый не закончен") }
        if r.task == nil { return tr("In the chat", "В чате") }
        switch r.stage {
        case "done": return tr("Done", "Готово")
        case "cancelled": return tr("Cancelled", "Отменена")
        case "needs_you": return tr("Needs you", "Ждёт вас")
        case "running": return tr("In progress", "В работе")
        case "waiting", "new": return tr("Waiting", "В ожидании")
        default: return tr("Deleted", "Удалена")
        }
    }

    private func color(_ r: Schedule.Run) -> Color {
        switch r.stage { case "needs_you": Theme.attention; case "running", "done": Theme.accent; default: Theme.muted }
    }

    /// Its task, from the computer: it may have been finished long ago.
    private func show(_ s: Schedule, _ r: Schedule.Run) {
        guard let key = r.over ?? r.key, over == nil else { return }
        Haptics.tap()
        run {
            do {
                guard let found = try await store.findTask(key) else { return tr("It’s been deleted.", "Она удалена.") }
                let page = TaskOver(store, chat: s.chat, task: found.todo.id)
                page.chat.rows[found.todo.id] = found.todo
                over = page
                return nil
            } catch { return error.localizedDescription }
        }
    }

    private func run(_ what: @escaping () async -> String?) {
        guard !busy else { return }
        busy = true
        Task { error = await what(); busy = false }
    }
}

private struct ScheduleEditor: View {
    let store: AppStore
    let schedule: Schedule
    @Environment(\.dismiss) private var dismiss
    @State private var title: String
    @State private var text: String
    @State private var when: Schedule.When
    @State private var saving = false
    @State private var error: String?

    init(store: AppStore, schedule: Schedule) {
        (self.store, self.schedule) = (store, schedule)
        _title = State(initialValue: schedule.title)
        _text = State(initialValue: schedule.text)
        _when = State(initialValue: .init(schedule))
    }

    private func name(_ k: Schedule.When.Kind) -> String {
        switch k {
        case .daily: tr("Daily", "Каждый день")
        case .weekly: tr("Weekly", "По дням")
        case .monthly: tr("Monthly", "По числам")
        case .once: tr("Once", "Один раз")
        }
    }

    private static func time(_ s: String) -> Date {
        let p = s.split(separator: ":").compactMap { Int($0) }
        return Calendar.current.date(bySettingHour: p.first ?? 9, minute: p.count > 1 ? p[1] : 0, second: 0, of: .now) ?? .now
    }
    private static func time(_ d: Date) -> String {
        let c = Calendar.current.dateComponents([.hour, .minute], from: d)
        return String(format: "%02d:%02d", c.hour ?? 9, c.minute ?? 0)
    }

    private var ready: Bool { !title.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty && !text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty && when.isWhole && !saving }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 18) {
                    ChoiceBar(all: Schedule.When.Kind.allCases, name: name, id: "schedule.kind", picked: when.kind, fill: Theme.raised) { when.kind = $0 }
                    if when.kind == .once {
                        DatePicker(tr("When", "Когда"), selection: $when.once, in: Date.now...).font(.ui(16)).foregroundStyle(Theme.text)
                    } else {
                        if when.kind == .weekly { chips(1...7, $when.days, Schedule.When.day) }
                        if when.kind == .monthly { chips(1...31, $when.dates) { "\($0)" } }
                        times
                    }
                    field(tr("Name", "Название")) { TextField("", text: $title).accessibilityIdentifier("schedule.title") }
                    field(tr("What to do", "Что делать")) { TextField("", text: $text, axis: .vertical).lineLimit(4...).accessibilityIdentifier("schedule.text") }
                }
                .padding(.horizontal, 20).padding(.vertical, 14)
            }
            .scrollDismissesKeyboard(.interactively)
            .background(Theme.surface)
            .navigationTitle(tr("Schedule", "Расписание"))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button(tr("Cancel", "Отмена")) { dismiss() } }
                ToolbarItem(placement: .confirmationAction) { Button(tr("Save", "Сохранить"), action: save).disabled(!ready).accessibilityIdentifier("schedule.save") }
            }
        }
        .tint(Theme.accent)
        .environment(\.locale, Language.shared.locale)
        .panelLook([.large], grabber: .hidden)
        .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) {
            Button("OK") {}
        } message: {
            Text(error ?? "")
        }
    }

    private var times: some View {
        VStack(alignment: .leading, spacing: 8) {
            ForEach(when.times.indices, id: \.self) { i in
                HStack {
                    DatePicker(tr("Time", "Время"), selection: Binding(get: { when.times.indices.contains(i) ? Self.time(when.times[i]) : .now },
                                                                       set: { if when.times.indices.contains(i) { when.times[i] = Self.time($0) } }), displayedComponents: .hourAndMinute)
                        .font(.ui(16)).foregroundStyle(Theme.text)
                    if when.times.count > 1 {
                        Button { when.times.remove(at: i) } label: { Image(systemName: "minus.circle").foregroundStyle(Theme.muted) }
                            .buttonStyle(.plain).accessibilityLabel(tr("Remove", "Убрать"))
                    }
                }
            }
            if when.times.count < 24 {
                Button { when.times.append("18:00") } label: { Label(tr("Another time", "Ещё время"), systemImage: "plus").font(.ui(15)) }
                    .buttonStyle(.plain).foregroundStyle(Theme.accent)
            }
            Text(trc("By the clock of the Mac.", "По часам Мака.")).font(.ui(13)).foregroundStyle(Theme.muted)
        }
    }

    private func chips(_ all: ClosedRange<Int>, _ picked: Binding<Set<Int>>, _ name: @escaping (Int) -> String) -> some View {
        LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: 6), count: 7), spacing: 6) {
            ForEach(all, id: \.self) { n in
                let on = picked.wrappedValue.contains(n)
                Button {
                    Haptics.tap()
                    if on { picked.wrappedValue.remove(n) } else { picked.wrappedValue.insert(n) }
                } label: {
                    Text(name(n)).font(.ui(14, .medium)).lineLimit(1).minimumScaleFactor(0.8)
                        .foregroundStyle(on ? Theme.ground : Theme.text)
                        .frame(maxWidth: .infinity).frame(height: 38)
                        .background(on ? Theme.accent : Theme.raised, in: .rect(cornerRadius: 10, style: .continuous))
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityAddTraits(on ? .isSelected : [])
            }
        }
    }

    private func field<V: View>(_ name: String, @ViewBuilder _ what: () -> V) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(name).font(.ui(14)).foregroundStyle(Theme.muted)
            what().font(.ui(16)).foregroundStyle(Theme.text).pageCard()
        }
    }

    private func save() {
        var body: [String: Any] = [:]
        if title != schedule.title { body["title"] = title }
        if text != schedule.text { body["text"] = text }
        if when != .init(schedule) { body.merge(when.body) { $1 } }
        guard !body.isEmpty else { return dismiss() }
        saving = true
        Task {
            error = await store.scheduleCall("PATCH", schedule.id, "", body)
            saving = false
            if error == nil { dismiss() }
        }
    }
}
