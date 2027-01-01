import SwiftUI
import WidgetKit

// What goes on now and what waits for an answer. The widget asks nobody: it shows the last glance the app or a notification has left (docs/lock-screen.md).

@main struct LunokodWidgets: WidgetBundle {
    var body: some Widget {
        WorkWidget()
        WorkLive()
        DictateControl()
    }
}

struct WorkEntry: TimelineEntry {
    var date = Date.now
    var glances: [(mac: String, glance: Glance)] = []

    /// Of all the computers.
    var working: Int { glances.reduce(0) { $0 + $1.glance.working } }
    var waiting: Int { glances.reduce(0) { $0 + $1.glance.waiting } }
    var tasks: [(mac: String, w: Glance.Work)] { glances.flatMap { g in (g.glance.tasks ?? []).map { (g.mac, $0) } } }
    var asks: [(mac: String, a: Glance.Ask)] { glances.flatMap { g in (g.glance.asks ?? []).map { (g.mac, $0) } } }
    var at: Date? { glances.map(\.glance.at).max().map { Date(timeIntervalSince1970: $0) } }

    static let sample = WorkEntry(glances: [("", Glance(at: Date.now.timeIntervalSince1970, working: 2, waiting: 1,
        tasks: [.init(chat: "", task: "1", project: "shop", title: tr("Faster search", "Быстрый поиск"), step: tr("Checking on the phone", "Проверяю на телефоне")),
                .init(chat: "", task: "2", project: "garden", title: tr("New front page", "Новая главная"), step: tr("Drawing the header", "Рисую шапку"))],
        asks: [.init(entry: "", chat: "", project: "shop", text: tr("Shall the backup run at night?", "Делать копию ночью?"))]))])
}

struct WorkTimeline: TimelineProvider {
    func placeholder(in context: Context) -> WorkEntry { .sample }
    func getSnapshot(in context: Context, completion: @escaping (WorkEntry) -> Void) { completion(context.isPreview ? .sample : WorkEntry(glances: GlanceBoard.all)) }
    func getTimeline(in context: Context, completion: @escaping (Timeline<WorkEntry>) -> Void) {
        completion(Timeline(entries: [WorkEntry(glances: GlanceBoard.all)], policy: .after(.now.addingTimeInterval(1800))))
    }
}

struct WorkWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "work", provider: WorkTimeline()) { WorkWidgetView(e: $0) }
            .configurationDisplayName(tr("Tasks and questions", "Задачи и вопросы"))
            .description(tr("What is being done now and what waits for your answer.", "Что идёт сейчас и что ждёт вашего ответа."))
            .supportedFamilies([.systemSmall, .systemMedium, .systemLarge, .accessoryRectangular, .accessoryCircular, .accessoryInline])
    }
}

struct WorkWidgetView: View {
    @Environment(\.widgetFamily) private var family
    let e: WorkEntry

    var body: some View {
        content
            .containerBackground(for: .widget) { Look.ground }
            .widgetURL(first)
    }

    /// The small ones open one thing: what waits, else what goes on.
    private var first: URL? {
        if let a = e.asks.first { return OpenLink(mac: a.mac, chat: a.a.chat, entry: a.a.entry).url }
        return e.tasks.first.map { OpenLink(mac: $0.mac, chat: $0.w.chat, task: $0.w.task).url }
    }

    @ViewBuilder private var content: some View {
        switch family {
        case .accessoryInline: Text(e.waiting > 0 ? Words.waiting(e.waiting) : e.working > 0 ? Words.working(e.working) : tr("Nothing at work", "Ничего не идёт"))
        case .accessoryCircular:
            ZStack {
                AccessoryWidgetBackground()
                VStack(spacing: 1) {
                    if e.waiting > 0 { Image(systemName: "questionmark").font(.system(size: 13, weight: .bold)) } else { Monogram().frame(width: 15, height: 15) }
                    Text("\(e.waiting > 0 ? e.waiting : e.working)").font(.exo(19, .bold))
                }
            }
        case .accessoryRectangular:
            VStack(alignment: .leading, spacing: 1) {
                Text(line).font(.exo(14, .semibold)).lineLimit(1)
                Text(e.asks.first?.a.text ?? e.tasks.first.map { $0.w.title ?? $0.w.project } ?? "").font(.exo(13)).lineLimit(2)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
        case .systemSmall: small
        default: rows(family == .systemLarge ? 3 : e.asks.isEmpty ? 3 : 2, asks: family == .systemLarge ? 3 : 1)
        }
    }

    private var line: String { [e.working > 0 ? Words.working(e.working) : nil, e.waiting > 0 ? Words.waiting(e.waiting) : nil].compactMap { $0 }.joined(separator: " · ").ifEmpty(tr("Nothing at work", "Ничего не идёт")) }

    private var small: some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack(alignment: .firstTextBaseline, spacing: 5) {
                Text("\(e.working)").font(.exo(30, .bold)).foregroundStyle(e.working > 0 ? Look.mint : Look.muted)
                Text(tr("at work", "в работе")).font(.exo(13, .medium)).foregroundStyle(Look.muted)
            }
            Spacer(minLength: 0)
            if let a = e.asks.first?.a {
                Text(Words.waiting(e.waiting)).font(.exo(13, .semibold)).foregroundStyle(Look.pink)
                Text(a.text).font(.exo(13)).foregroundStyle(Look.text).lineLimit(3)
            } else if let w = e.tasks.first?.w {
                Text(w.title ?? w.project).font(.exo(14, .semibold)).foregroundStyle(Look.text).lineLimit(2)
                Text(w.title == nil ? Words.answering : w.step ?? w.project).font(.exo(12)).foregroundStyle(Look.muted).lineLimit(2)
            } else {
                Text(tr("Nothing waits for you", "Ничего не ждёт вас")).font(.exo(13)).foregroundStyle(Look.muted)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .leading)
    }

    private func rows(_ most: Int, asks: Int) -> some View {
        VStack(alignment: .leading, spacing: 7) {
            HStack(spacing: 6) {
                Monogram().fill(Look.mint).frame(width: 13, height: 13)
                Text(e.working > 0 ? Words.working(e.working) : tr("Nothing at work", "Ничего не идёт")).font(.exo(13, .semibold)).foregroundStyle(e.working > 0 ? Look.mint : Look.muted)
                Spacer(minLength: 4)
                if e.waiting > 0 { Text(Words.waiting(e.waiting)).font(.exo(13, .semibold)).foregroundStyle(Look.pink) }
                else if let at = e.at { Text(at, style: .time).font(.exo(12)).foregroundStyle(Look.muted) }
            }
            ForEach(Array(e.tasks.prefix(most).enumerated()), id: \.offset) { _, t in
                Link(destination: OpenLink(mac: t.mac, chat: t.w.chat, task: t.w.task).url) { WorkRow(w: t.w) }
            }
            ForEach(Array(e.asks.prefix(asks).enumerated()), id: \.offset) { _, a in
                Link(destination: OpenLink(mac: a.mac, chat: a.a.chat, entry: a.a.entry).url) { AskRow(a: a.a, lines: family == .systemLarge ? 3 : e.tasks.count < 2 ? 2 : 1) }
            }
            if e.tasks.isEmpty, e.asks.isEmpty { Text(tr("Nothing waits for you", "Ничего не ждёт вас")).font(.exo(14)).foregroundStyle(Look.muted) }
            Spacer(minLength: 0)
        }
    }
}

private extension String { func ifEmpty(_ s: @autoclosure () -> String) -> String { isEmpty ? s() : self } }
