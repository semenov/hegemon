import SwiftUI

/// In the settings: which model dictation goes by; opens the list of them.
struct SpeechModelRow: View {
    @Environment(AppStore.self) private var store
    @State private var open = false
    private var place: SpeechPlace { .shared }

    var body: some View {
        Button { Haptics.tap(); open = true } label: {
            VStack(alignment: .leading, spacing: 3) {
                HStack(alignment: .firstTextBaseline, spacing: 12) {
                    Text(tr("Dictation", "Диктовка")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                    Spacer(minLength: 8)
                    HStack(spacing: 5) {
                        Text(place.model == SpeechPlace.own ? SpeechWords.own : ComputerVoice.shared.state(store)?.name ?? place.model).lineLimit(1)
                        Image(systemName: "chevron.right").font(.ui(10.5, .semibold))
                    }
                    .font(.ui(14.5, .medium)).foregroundStyle(Theme.accent)
                }
                Text(note).font(.ui(13)).foregroundStyle(Theme.muted)
                    .multilineTextAlignment(.leading).fixedSize(horizontal: false, vertical: true)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 16).padding(.vertical, 12)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("settings.speech")
        .panel(isPresented: $open) { SpeechModelsSheet().environment(store) }
        .onAppear {
            place.look()
            #if DEBUG
            if UserDefaults.standard.string(forKey: "demoPanel") == "speech" { open = true } // with -demoSettings YES
            #endif
        }
    }

    private var note: String {
        if place.place == .computer {
            return ComputerVoice.shared.ready(store) ? tr("Recognized on the computer.", "Распознаётся на компьютере.") : tr("The computer hasn't downloaded it yet.", "Компьютер её ещё не скачал.")
        }
        if place.trouble != nil, ComputerVoice.shared.can(store) { return place.troubleText }
        return VoiceModel.shared.ready ? tr("Recognized on this device, without the network.", "Распознаётся на самом устройстве, без сети.") : tr("Not downloaded yet.", "Ещё не скачана.")
    }
}

enum SpeechWords {
    static let own = "GigaAM v4"
    /// By the system's name for it. `alone`: with a capital, in a list of its own.
    static func language(_ code: String, alone: Bool = true) -> String {
        let l = Language.shared.locale, name = l.localizedString(forLanguageCode: code) ?? code
        return alone ? name.prefix(1).uppercased(with: l) + name.dropFirst() : name
    }
}

/// The speech models to choose from: this device's own and the computer's, each with what it's good for, its languages and its size (the user,
/// Dec 31; docs/dictation.md, Models to choose from).
struct SpeechModelsSheet: View {
    @Environment(AppStore.self) private var store
    @State private var ask: Ask?
    @State private var full: Set<String> = []
    private var place: SpeechPlace { .shared }
    private var computer: ComputerVoice { .shared }
    private var here: VoiceModel { .shared }

    private enum Ask { case load(ComputerVoice.Model), remove(ComputerVoice.Model), loadHere, removeHere }

    private static let own = ComputerVoice.Model(id: SpeechPlace.own, name: SpeechWords.own, about: "For Russian with English words and technical terms in it. The lightest one, runs on the phone too.", aboutRU: "Для русской речи с английскими словами и техническими терминами. Самая лёгкая, работает и на телефоне.", languages: ["ru", "en"], state: "absent", size: 0)

    /// Without a computer's word there's still the one here.
    private var models: [ComputerVoice.Model] {
        let l = computer.models(store)
        return l.contains { $0.id == SpeechPlace.own } ? l : [Self.own] + l
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                Text(tr("Dictation", "Диктовка")).font(.ui(22, .semibold)).foregroundStyle(Theme.text)
                Text(tr("Choose what turns your voice into text. It runs on your own device or computer, the sound goes nowhere else and isn't kept.",
                        "Выберите, что будет превращать голос в текст. Всё работает на ваших устройствах: звук никуда больше не уходит и не сохраняется."))
                    .font(.ui(14.5)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true).padding(.bottom, 4)
                ForEach(models) { card($0) }
                if !computer.chooses(store) {
                    Text(store.connection == .online ? tr("The Lunokod on the computer is older and has no other models.", "Lunokod на компьютере старее, других моделей в нём нет.")
                        : tr("What the other models are doing shows once there's a connection to the computer.", "Что с остальными моделями, будет видно, когда появится связь с компьютером."))
                        .font(.ui(13)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                }
                #if !targetEnvironment(macCatalyst)
                Text(tr("Dictation can begin without opening Lunokod first: choose “Dictate” in the system's Settings, Action Button, Controls, or add it to the Control Center.",
                        "Диктовку можно начать, не заходя в Lunokod: выберите «Диктовать» в «Настройки → Кнопка действия → Элементы управления» или добавьте её в Пункт управления."))
                    .font(.ui(13)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                #endif
            }
            .padding(.horizontal, 22).padding(.top, 28).padding(.bottom, 24)
        }
        .scrollBounceBehavior(.basedOnSize)
        .panelLook()
        .task(id: store.connection == .online && computer.can(store)) { if store.connection == .online, computer.can(store) { computer.watch(store) } }
        .asks(Binding(get: { ask.flatMap { if case .load = $0 { $0 } else if case .loadHere = $0 { $0 } else { nil } } }, set: { ask = $0 }),
              title: { _ in tr("Download the model?", "Скачать модель?") }, yes: tr("Download", "Скачать"), role: nil, note: loadNote) { a in
            if case .load(let m) = a { place.pick(m.id); if m.id == SpeechPlace.own { place.choose(.computer) }; computer.load(store, m.id) }
            else { place.pick(SpeechPlace.own); place.choose(.device); here.load(store) }
        }
        .asks(Binding(get: { ask.flatMap { if case .remove = $0 { $0 } else if case .removeHere = $0 { $0 } else { nil } } }, set: { ask = $0 }),
              title: { _ in tr("Remove the model?", "Удалить модель?") }, yes: tr("Remove", "Удалить"), note: removeNote) { a in
            if case .remove(let m) = a { computer.remove(store, m.id) } else { here.remove() }
        }
    }

    private func loadNote(_ a: Ask) -> String {
        guard case .load(let m) = a else {
            return tr("\(VoiceModel.size / 1_000_000) MB to this device, once.", "\(VoiceModel.size / 1_000_000) МБ на это устройство, один раз.")
        }
        return tr("\(m.name): \(m.size / 1_000_000) MB to the computer, once. ", "\(m.name): \(m.size / 1_000_000) МБ на компьютер, один раз. ") + SpeechPlace.goes
    }

    private func removeNote(_ a: Ask) -> String {
        if case .remove = a { return tr("It's deleted from the computer, for all your devices.", "Она удалится с компьютера, для всех ваших устройств.") }
        return tr("\(VoiceModel.size / 1_000_000) MB come free on this device.", "На этом устройстве освободится \(VoiceModel.size / 1_000_000) МБ.")
    }

    // MARK: A model

    private func there(_ m: ComputerVoice.Model) -> Bool { m.id != SpeechPlace.own || place.chosen == .computer }

    private func card(_ m: ComputerVoice.Model) -> some View {
        let on = place.model == m.id
        return VStack(alignment: .leading, spacing: 9) {
            Button { choose(m) } label: {
                VStack(alignment: .leading, spacing: 9) {
                    HStack(spacing: 10) {
                        Text(m.name).font(.ui(16.5, .semibold)).foregroundStyle(Theme.text)
                        Spacer(minLength: 8)
                        Image(systemName: on ? "checkmark.circle.fill" : "circle").font(.ui(20)).foregroundStyle(on ? Theme.accent : Theme.faint)
                    }
                    Text(m.goodFor).font(.ui(14.5)).foregroundStyle(Theme.text).multilineTextAlignment(.leading).fixedSize(horizontal: false, vertical: true)
                }
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .disabled(there(m) && m.state == "cannot")
            .accessibilityIdentifier("speech.model." + m.id)
            .accessibilityAddTraits(on ? .isSelected : [])
            languages(m)
            Text(fact(m)).font(.ui(13)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
            if there(m), let why = m.why, !why.isEmpty {
                Text(ServerText.show(why)).font(.ui(13)).foregroundStyle(Theme.attention).fixedSize(horizontal: false, vertical: true)
            } else if !there(m), on, place.trouble != nil {
                Text(place.troubleText).font(.ui(13)).foregroundStyle(Theme.attention).fixedSize(horizontal: false, vertical: true)
            }
            if there(m) ? m.going : here.going { bar(there(m) ? m.progress : here.progress) }
            HStack(spacing: 18) {
                actions(m)
                Spacer(minLength: 0)
                if on { choices(m) }
            }
            .padding(.top, 1)
        }
        .padding(16)
        .background(Theme.raised, in: .rect(cornerRadius: 18, style: .continuous))
        .overlay { if on { RoundedRectangle(cornerRadius: 18, style: .continuous).strokeBorder(Theme.accent.opacity(0.55), lineWidth: 1.5) } }
    }

    /// Ready: it's taken. Else the download is asked about first.
    private func choose(_ m: ComputerVoice.Model) {
        Haptics.tap()
        if there(m) {
            if m.state == "ready" || m.going { place.pick(m.id) } else if store.connection == .online { ask = .load(m) }
        } else if here.state == .absent { ask = .loadHere } else { place.pick(m.id) }
    }

    private func languages(_ m: ComputerVoice.Model) -> some View {
        let some = 6, all = full.contains(m.id) || m.languages.count <= some + 1
        let shown = (all ? m.languages : Array(m.languages.prefix(some))).map { SpeechWords.language($0, alone: false) }.joined(separator: ", ")
        let rest = m.languages.count - some
        return Button { if !all { withAnimation(.smooth(duration: 0.2)) { _ = full.insert(m.id) } } } label: {
            (Text(shown.prefix(1).uppercased() + shown.dropFirst()).foregroundStyle(Theme.muted)
                + Text(all ? "" : tr(" and\u{A0}\(rest)\u{A0}more", " и\u{A0}ещё\u{A0}\(rest)")).foregroundStyle(Theme.accent))
                .font(.ui(13)).multilineTextAlignment(.leading).fixedSize(horizontal: false, vertical: true).contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("speech.languages." + m.id)
    }

    /// Where it runs, how large it is, whether it's there.
    private func fact(_ m: ComputerVoice.Model) -> String {
        guard there(m) else {
            let mb = VoiceModel.size / 1_000_000
            return SpeechPlace.here + fullStop + " " + (here.ready ? tr("Downloaded, \(mb) MB.", "Скачана, \(mb) МБ.") : tr("\(mb) MB.", "\(mb) МБ."))
        }
        let mb = m.size / 1_000_000
        return (m.id == SpeechPlace.own ? SpeechPlace.there : tr("Only on the computer", "Только на компьютере")) + fullStop + " "
            + (m.state == "ready" ? tr("Downloaded, \(mb) MB.", "Скачана, \(mb) МБ.") : m.state == "preparing" ? tr("Getting it ready.", "Готовится к работе.") : tr("\(mb) MB.", "\(mb) МБ."))
    }

    private func bar(_ p: Double) -> some View {
        GeometryReader { g in
            Capsule().fill(Theme.surface).overlay(alignment: .leading) { Capsule().fill(Theme.aurora).frame(width: max(5, g.size.width * p)) }
        }
        .frame(height: 5)
        .animation(.linear(duration: 0.4), value: p)
    }

    @ViewBuilder private func actions(_ m: ComputerVoice.Model) -> some View {
        if !there(m) {
            if here.ready { button(tr("Remove", "Удалить"), Theme.red, "remove", m) { ask = .removeHere } }
            else if here.going { button(tr("Stop, \(Int(here.progress * 100)) %", "Остановить, \(Int(here.progress * 100)) %"), Theme.accent, "stop", m) { here.stop() } }
            else { button(tr("Download", "Скачать"), Theme.accent, "load", m) { ask = .loadHere } }
        } else if m.state == "ready" { button(tr("Remove", "Удалить"), Theme.red, "remove", m) { ask = .remove(m) } }
        else if m.state == "loading" { button(tr("Stop, \(Int(m.progress * 100)) %", "Остановить, \(Int(m.progress * 100)) %"), Theme.accent, "stop", m) { computer.remove(store, m.id) } }
        else if m.state == "absent" || m.state == "failed", store.connection == .online {
            button(m.state == "failed" ? tr("Try again", "Попробовать снова") : tr("Download", "Скачать"), Theme.accent, "load", m) { ask = .load(m) }
        }
    }

    private func button(_ s: String, _ c: Color, _ id: String, _ m: ComputerVoice.Model, _ act: @escaping () -> Void) -> some View {
        Button { Haptics.tap(); act() } label: { Text(s).font(.ui(14.5, .medium)).monospacedDigit().foregroundStyle(c).contentShape(Rectangle()) }
            .buttonStyle(.plain).accessibilityIdentifier("speech.\(id).\(m.id)")
    }

    // MARK: What the chosen one can be told

    @ViewBuilder private func choices(_ m: ComputerVoice.Model) -> some View {
        if m.id == SpeechPlace.own {
            #if !targetEnvironment(macCatalyst)
            if place.chosen == .computer || computer.can(store) {
                Menu {
                    Toggle(SpeechPlace.here, isOn: Binding(get: { !there(m) }, set: { _ in Haptics.tap(); place.choose(.device) }))
                    Toggle(SpeechPlace.there, isOn: Binding(get: { there(m) }, set: { _ in Haptics.tap(); if m.state == "ready" { place.choose(.computer) } else { ask = .load(m) } }))
                } label: { value(there(m) ? SpeechPlace.there : SpeechPlace.here) }
                    .accessibilityIdentifier("speech.place")
            }
            #endif
        } else if m.languages.count > 1 {
            let now = place.languages(m.id)
            Menu {
                Toggle(Self.finds, isOn: Binding(get: { now.isEmpty }, set: { _ in Haptics.tap(); place.speak([], to: m.id) }))
                Section(m.several == true ? tr("Or one, or several", "Или один, или несколько") : tr("Or one", "Или один")) {
                    ForEach(sorted(m.languages), id: \.self) { l in
                        Toggle(SpeechWords.language(l), isOn: Binding(get: { now.contains(l) }, set: { on in
                            Haptics.tap()
                            place.speak(!on ? now.filter { $0 != l } : m.several == true ? now + [l] : [l], to: m.id)
                        }))
                    }
                }
            } label: { value(now.isEmpty ? tr("Any language", "Любой язык") : now.map { SpeechWords.language($0) }.joined(separator: ", ")) }
                .menuOrder(.fixed)
                .menuActionDismissBehavior(m.several == true ? .disabled : .automatic)
                .accessibilityIdentifier("speech.language")
        }
    }

    private static var finds: String { tr("Finds the language itself", "Язык определяет сама") }

    /// The phone's own first, then by their names.
    private func sorted(_ l: [String]) -> [String] {
        let own = Language.spoken.filter(l.contains), first = own.enumerated().filter { own.firstIndex(of: $0.element) == $0.offset }.map(\.element)
        return first + l.filter { !first.contains($0) }.sorted { SpeechWords.language($0).localizedCompare(SpeechWords.language($1)) == .orderedAscending }
    }

    private func value(_ s: String) -> some View {
        HStack(spacing: 5) {
            Text(s).lineLimit(1)
            Image(systemName: "chevron.up.chevron.down").font(.ui(10.5, .semibold))
        }
        .font(.ui(14.5, .medium)).foregroundStyle(Theme.accent)
    }
}
