import ActivityKit
import SwiftUI
import WidgetKit

/// The work under way, on the lock screen and in the Dynamic Island. What came with the push is opened here, on the phone.
struct WorkLive: Widget {
    var body: some WidgetConfiguration {
        ActivityConfiguration(for: WorkAttributes.self) { c in
            LockScreen(mac: c.attributes.mac, got: c.attributes.glance(c.state), stale: c.isStale)
                .activityBackgroundTint(Look.ground.opacity(0.85))
                .activitySystemActionForegroundColor(Look.mint)
        } dynamicIsland: { c in
            let g = try? c.attributes.glance(c.state).get(), asks = (g?.waiting ?? 0) > 0, mac = c.attributes.mac
            return DynamicIsland {
                DynamicIslandExpandedRegion(.leading) {
                    HStack(spacing: 6) {
                        Monogram().fill(Look.mint).frame(width: 14, height: 14)
                        Text(g.map { Words.working($0.working) } ?? "Lunokod").font(.exo(13, .semibold)).foregroundStyle(Look.mint).lineLimit(1)
                    }
                    .padding(.leading, 4)
                }
                DynamicIslandExpandedRegion(.trailing) {
                    if asks, let g { Text(Words.waiting(g.waiting)).font(.exo(13, .semibold)).foregroundStyle(Look.pink).lineLimit(1).padding(.trailing, 4) }
                }
                DynamicIslandExpandedRegion(.bottom) { Rows(mac: mac, g: g).padding(.horizontal, 4) }
            } compactLeading: {
                Monogram().fill(Look.mint).frame(width: 15, height: 15).padding(.leading, 2)
            } compactTrailing: {
                Count(g: g)
            } minimal: {
                Count(g: g)
            }
            .widgetURL(g.flatMap { link($0, mac) })
            .keylineTint(asks ? Look.pink : Look.mint)
        }
    }

    private struct Count: View {
        let g: Glance?
        var body: some View {
            if let g, g.waiting > 0 {
                HStack(spacing: 2) { Image(systemName: "questionmark").font(.system(size: 11, weight: .bold)); Text("\(g.waiting)").font(.exo(15, .bold)) }.foregroundStyle(Look.pink)
            } else { Text("\(g?.working ?? 0)").font(.exo(15, .bold)).foregroundStyle(Look.mint) }
        }
    }
}

private func link(_ g: Glance, _ mac: String) -> URL? {
    if let a = g.asks?.first { return OpenLink(mac: mac, chat: a.chat, entry: a.entry).url }
    return g.tasks?.first.map { OpenLink(mac: mac, chat: $0.chat, task: $0.task).url }
}

private struct Rows: View {
    let mac: String
    let g: Glance?
    var body: some View {
        // Chats that are answering aren't the work this is about.
        let tasks = (g?.tasks ?? []).filter { $0.task != nil }
        VStack(alignment: .leading, spacing: 6) {
            ForEach(Array(tasks.prefix(g?.asks?.isEmpty == false ? 1 : 2)), id: \.self) { w in
                Link(destination: OpenLink(mac: mac, chat: w.chat, task: w.task).url) { WorkRow(w: w, lines: tasks.count == 1 ? 2 : 1) }
            }
            if let a = g?.asks?.first { Link(destination: OpenLink(mac: mac, chat: a.chat, entry: a.entry).url) { AskRow(a: a, lines: 2) } }
            if let g, g.working == 0, g.asks?.isEmpty != false { Text(tr("All the work is done", "Вся работа сделана")).font(.exo(14)).foregroundStyle(Look.text) }
        }
    }
}

private struct LockScreen: View {
    let mac: String
    let got: Result<Glance, Unopened.Why>
    let stale: Bool
    private var g: Glance? { try? got.get() }

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(spacing: 6) {
                Monogram().fill(stale ? Look.muted : Look.mint).frame(width: 14, height: 14)
                if stale, let g { // the computer hasn't said a word for long
                    Text(tr("No news since ", "Нет вестей с ") + Date(timeIntervalSince1970: g.at).formatted(date: .omitted, time: .shortened)).font(.exo(14, .semibold)).foregroundStyle(Look.muted)
                } else {
                    Text(g.map { $0.working > 0 ? Words.working($0.working) : "Lunokod" } ?? tr("Work is under way", "Идёт работа")).font(.exo(14, .semibold)).foregroundStyle(Look.mint)
                }
                Spacer(minLength: 6)
                if let g, g.waiting > 0 { Text(Words.waiting(g.waiting)).font(.exo(14, .semibold)).foregroundStyle(Look.pink) }
                else if let s = g?.since, g?.working ?? 0 > 0, !stale {
                    Text(Date(timeIntervalSince1970: s), style: .timer).font(.exo(13, .medium)).monospacedDigit().foregroundStyle(Look.muted).multilineTextAlignment(.trailing).frame(maxWidth: 80, alignment: .trailing)
                }
            }
            Rows(mac: mac, g: g)
            // Not for reading, but for a screenshot: this is the only place where it can be seen.
            if case .failure(let why) = got { Text(verbatim: why.text).font(.exo(11)).foregroundStyle(Look.muted) }
        }
        .padding(.horizontal, 16).padding(.vertical, 13)
        .widgetURL(g.flatMap { link($0, mac) })
    }
}
