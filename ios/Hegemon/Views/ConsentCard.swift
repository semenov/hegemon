import SwiftUI

/// Before the first words to an agent: what its company gets, and Agree (Model/Consent.swift). Also in "Share", so nothing of the app's is used here.
struct ConsentCard: View {
    let agent: String
    let answer: (Bool) -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            Text(ConsentWords.title(agent)).font(.ui(24, .bold)).foregroundStyle(Theme.text).padding(.trailing, 36)
                .accessibilityAddTraits(.isHeader)
                .accessibilityIdentifier("consent.title")
            Text(ConsentWords.whose(agent)).font(.ui(16)).foregroundStyle(Theme.text)
            VStack(alignment: .leading, spacing: 8) {
                ForEach(ConsentWords.what, id: \.self) { s in
                    HStack(alignment: .firstTextBaseline, spacing: 10) {
                        Circle().fill(Theme.accent).frame(width: 5, height: 5).offset(y: -3)
                        Text(s).font(.ui(16)).foregroundStyle(Theme.text)
                    }
                }
            }
            ForEach(ConsentWords.more(agent), id: \.self) { Text($0).font(.ui(14)).foregroundStyle(Theme.muted) }
            Text(tr("Asked once. You can take it back in Settings, “Data for agents”.", "Спрашиваем один раз. Отозвать можно в настройках, «Данные для агентов»."))
                .font(.ui(14)).foregroundStyle(Theme.muted)
            if let policy = ConsentWords.policy {
                Link(tr("Privacy policy", "Политика конфиденциальности"), destination: policy).font(.ui(14)).foregroundStyle(Theme.link)
            }
            VStack(spacing: 4) {
                Button { answer(true) } label: { Text(tr("Agree", "Согласен")).frame(maxWidth: .infinity) }
                    .buttonStyle(AmberButton())
                    .accessibilityIdentifier("consent.agree")
                Button { answer(false) } label: {
                    Text(tr("Not now", "Не сейчас")).font(.ui(15.5, .medium)).foregroundStyle(Theme.muted)
                        .frame(maxWidth: .infinity, minHeight: 44).contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("consent.later")
            }
            .padding(.top, 4)
        }
        .lineSpacing(2)
        .multilineTextAlignment(.leading)
        .fixedSize(horizontal: false, vertical: true)
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, 22).padding(.top, 30).padding(.bottom, 10)
    }
}
