import SwiftUI

/// How much of an agent's subscription its tasks may use, under the limits on its page (backend/pace.go): at once or evenly over the
/// week, and a ceiling for them. All projects have it together. Only where there's a week or a month to go by.
struct PaceCard: View {
    let engine: Engine
    let windows: [UsageReport.Window]
    @Environment(AppStore.self) private var store
    @State private var error: String?

    private var pace: TaskPace { store.settings?.pace?[engine.tag] ?? TaskPace() }

    /// "week", or "month", or both: what the percent is of.
    private var span: (week: Bool, month: Bool) {
        let days = windows.map { ($0.minutes ?? 0) / (24 * 60) }
        return (days.contains { $0 > 1 && $0 < 28 }, days.contains { $0 >= 28 })
    }
    private var ofSpan: String { span.week ? span.month ? tr("the week and the month", "недели и месяца") : tr("the week", "недели") : tr("the month", "месяца") }

    var body: some View {
        if store.settings?.pace != nil, span.week || span.month {
            VStack(alignment: .leading, spacing: 10) {
                Text(tr("The limit for tasks", "Лимит для задач")).font(.ui(17, .semibold)).foregroundStyle(Theme.text).padding(.horizontal, 4)
                    .accessibilityAddTraits(.isHeader)
                VStack(alignment: .leading, spacing: 18) {
                    even
                    ceiling
                    if let error { Text(error).font(.ui(13)).foregroundStyle(Theme.attention) }
                }
                .padding(16).usageCard()
                note(tr("This is for the tasks of all projects together. Chats never wait, and an urgent task can be started at once on its page.",
                        "Это для задач всех проектов вместе. Чаты не ждут никогда, а срочную задачу можно начать сразу на её странице.")
                     + (engine == .antigravity ? tr(" Gemini and Claude / GPT are counted apart, each by the same rule.", " Gemini и Claude / GPT считаются отдельно, правило у них одно.") : ""))
                    .padding(.horizontal, 4)
            }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("pace")
        }
    }

    private func note(_ s: String) -> some View {
        Text(s).font(.ui(13)).foregroundStyle(Theme.muted).multilineTextAlignment(.leading).fixedSize(horizontal: false, vertical: true)
    }

    private var even: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(tr("When to start them", "Когда начинать")).font(.ui(15, .medium)).foregroundStyle(Theme.text)
            ChoiceBar(all: [false, true], name: { $0 ? tr("Evenly", "Равномерно") : tr("At once", "Сразу") }, id: "pace.even", picked: pace.isEven, fill: Theme.ground) { on in
                save { $0.even = on }
            }
            note(pace.isEven ? tr("The limit is spread out until its reset. When it's being used faster, new tasks wait; those begun are finished.",
                                  "Лимит растягивается до сброса. Если он тратится быстрее, новые задачи ждут, начатые доделываются.")
                 : tr("Tasks go without waiting, until the limit is nearly used up.", "Задачи идут без ожидания, пока лимит почти не кончится."))
        }
    }

    private var ceiling: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(spacing: 8) {
                Text(tr("Ceiling for tasks", "Потолок для задач")).font(.ui(15, .medium)).foregroundStyle(Theme.text)
                Spacer(minLength: 8)
                Menu {
                    Picker("", selection: Binding(get: { pace.ceiling ?? 100 }, set: { n in save { $0.cap = n == 100 ? nil : n } })) {
                        ForEach(Self.steps(with: pace.ceiling), id: \.self) { Text(Self.name($0)).tag($0) }
                    }
                } label: {
                    HStack(spacing: 5) {
                        Text(Self.name(pace.ceiling ?? 100)).font(.ui(15, .medium))
                        Image(systemName: "chevron.up.chevron.down").font(.ui(11, .medium)).accessibilityHidden(true)
                    }
                    .foregroundStyle(Theme.accent).fixedSize()
                    .contentShape(Rectangle().inset(by: -12))
                }
                .accessibilityLabel(tr("Ceiling for tasks", "Потолок для задач"))
                .accessibilityValue(Self.name(pace.ceiling ?? 100))
                .accessibilityIdentifier("pace.cap")
            }
            note(pace.ceiling.map { tr("When \($0)% of \(ofSpan) is used, tasks pause until the reset. The rest is left for chats and whatever else you use it for. All use counts, outside Hegemon too.",
                                       "Когда потрачено \($0)% \(ofSpan), задачи встают на паузу до сброса. Остальное остаётся на чаты и другие дела. Считается весь расход, и вне Hegemon тоже.") }
                 ?? tr("Leaves a part of the limit for chats and whatever else you use it for.", "Оставляет часть лимита на чаты и другие дела."))
        }
    }

    static func steps(with now: Int?) -> [Int] {
        let all = Array(stride(from: 100, through: 10, by: -10))
        guard let now, !all.contains(now) else { return all }
        return (all + [now]).sorted(by: >)
    }

    private static func name(_ n: Int) -> String { n == 100 ? tr("None", "Нет") : "\(n)%" }

    private func save(_ change: (inout TaskPace) -> Void) {
        var p = pace
        change(&p)
        Haptics.tap()
        Task { error = await store.setPace(engine, p) }
    }
}

extension AppStore {
    /// One agent's: the others stay as another device may have set them.
    func setPace(_ engine: Engine, _ p: TaskPace) async -> String? {
        var all = settings?.pace ?? [:]
        all[engine.tag] = p
        return await set(\.pace, .pace, all, sent: [engine.tag: p.body])
    }
}
