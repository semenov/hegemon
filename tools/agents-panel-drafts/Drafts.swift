// The other drafts of the agents' panel over the list (drafts.png: columns, which is in the app, rings, lines,
// strip), as functions of AgentsPanel (ios/Hegemon/Views/Agents.swift). To bring one back, put it there in
// place of `columns`.

    private func rings(_ gs: [AgentGauge]) -> some View {
        card(HStack(spacing: 0) {
            ForEach(gs) { g in
                VStack(spacing: 4) {
                    LimitRing(fiveHour: g.worst?.used, size: 40)
                    Text(g.engine.name).font(.ui(12.5 * k)).foregroundStyle(Theme.muted).lineLimit(1).minimumScaleFactor(0.75)
                }
                .frame(maxWidth: .infinity)
            }
        }
        .padding(.vertical, 12).padding(.horizontal, 6))
    }

    private func lines(_ gs: [AgentGauge], _ now: Date) -> some View {
        card(VStack(alignment: .leading, spacing: 7) {
            title(tr("Limits used", "Занято лимитов"))
            ForEach(gs) { g in
                HStack(spacing: 10) {
                    Text(g.engine.name).font(.ui(14 * k)).foregroundStyle(Theme.text).frame(width: 92 * k, alignment: .leading)
                    bars(g)
                    number(g, 14).frame(width: 48 * k, alignment: .trailing)
                }
            }
        }
        .padding(.horizontal, 16).padding(.vertical, 12))
    }

    private func strip(_ gs: [AgentGauge]) -> some View {
        HStack(spacing: 6) {
            ForEach(gs) { g in
                HStack(spacing: 5) {
                    Text(g.engine.name).foregroundStyle(Theme.muted)
                    Text(g.text).foregroundStyle(g.color)
                }
                .font(.ui(12.5 * k, .medium).monospacedDigit()).lineLimit(1).minimumScaleFactor(0.6)
                .padding(.horizontal, 9).frame(height: 30)
                .background(Theme.raised, in: Capsule())
            }
            Spacer(minLength: 0)
        }
    }

