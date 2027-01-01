import SwiftUI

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

/// Over the list, when the computer's server is from before what this app is made for. One line; a tap shows how to update it.
struct OldComputerNote: View {
    @State private var open = false

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            Button {
                Haptics.tap()
                withAnimation(.snappy) { open.toggle() }
            } label: {
                HStack(spacing: 8) {
                    Text(tr("The computer has an old Lunokod", "На компьютере старый Lunokod")).font(.ui(15, .medium)).foregroundStyle(Theme.text)
                        .fixedSize(horizontal: false, vertical: true)
                    Spacer(minLength: 0)
                    if open { Image(systemName: "chevron.up").font(.ui(11, .semibold)).foregroundStyle(Theme.faint) } else {
                        Text(tr("Update", "Обновить")).font(.ui(14, .medium)).foregroundStyle(Theme.link).fixedSize()
                    }
                }
                .padding(.horizontal, 16).padding(.vertical, 13)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("list.oldComputer")
            if open {
                UpdateComputerNote(why: tr("Chats and tasks work, some other things don't.", "Чаты и задачи работают, кое-что другое нет."))
                    .padding(.horizontal, 16).padding(.bottom, 13)
            }
        }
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
