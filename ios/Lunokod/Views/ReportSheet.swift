import SwiftUI

/// "Report a problem", from the settings and from the first screen, where there's no computer yet. All that goes is a tap away, word for word.
struct ReportSheet: View {
    static var title: String { tr("Report a problem", "Сообщить о проблеме") }

    @Environment(AppStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    @AppStorage("report.words") private var words = "" // stays if the sheet is closed, or it can't be sent
    @AppStorage("report.mail") private var mail = ""
    @State private var salt = UUID()
    @State private var attached: String? // nil while the computer's log is on its way
    @State private var looking = false
    @State private var sending = false
    @State private var sent = false
    @State private var failed: ProblemReport.Failed?
    @State private var copied = false
    @FocusState private var typing: Field?
    private enum Field { case words, mail }

    private var written: Bool { !words.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty }
    private var mailFits: Bool {
        let m = mail.trimmingCharacters(in: .whitespaces)
        return m.isEmpty || m.contains("@") && m.split(separator: "@").last?.contains(".") == true
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                Text(Self.title).font(.ui(22, .semibold)).foregroundStyle(Theme.text).besideCross()
                if sent { done } else { form }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 22).padding(.top, 28).padding(.bottom, 24)
        }
        .scrollBounceBehavior(.basedOnSize)
        .scrollDismissesKeyboard(.interactively)
        .panelLook()
        .task { await collect() }
    }

    private var form: some View {
        Group {
            VStack(spacing: 10) {
                TextField("", text: $words, prompt: Text(tr("What happened, and what did you expect?", "Что случилось и чего вы ожидали?")).foregroundStyle(Theme.faint), axis: .vertical)
                    .font(.ui(16)).foregroundStyle(Theme.text).lineLimit(5...12)
                    .focused($typing, equals: .words)
                    .padding(14).background(Theme.raised, in: .rect(cornerRadius: 14, style: .continuous))
                    .contentShape(Rectangle()).onTapGesture { typing = .words }
                    .accessibilityLabel(tr("What happened", "Что случилось"))
                    .accessibilityIdentifier("report.words")
                TextField("", text: $mail, prompt: Text(tr("Email for an answer, if you want one", "Почта для ответа, если он нужен")).foregroundStyle(Theme.faint))
                    .font(.ui(16)).foregroundStyle(Theme.text)
                    .keyboardType(.emailAddress).textContentType(.emailAddress).textInputAutocapitalization(.never).autocorrectionDisabled()
                    .focused($typing, equals: .mail)
                    .padding(14).background(Theme.raised, in: .rect(cornerRadius: 14, style: .continuous))
                    .contentShape(Rectangle()).onTapGesture { typing = .mail }
                    .accessibilityLabel(tr("Email for an answer", "Почта для ответа"))
                    .accessibilityIdentifier("report.mail")
            }
            VStack(alignment: .leading, spacing: 8) {
                Button { Haptics.tap(); typing = nil; looking = true } label: {
                    HStack(spacing: 12) {
                        Text(tr("What goes with it", "Что ещё уйдёт")).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text)
                        Spacer(minLength: 8)
                        if attached == nil { ProgressView().tint(Theme.accent) } else { Image(systemName: "chevron.right").font(.ui(12, .semibold)).foregroundStyle(Theme.faint) }
                    }
                    .padding(.horizontal, 16).frame(minHeight: 50)
                    .background(Theme.raised, in: .rect(cornerRadius: 14, style: .continuous))
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain).disabled(attached == nil)
                .accessibilityIdentifier("report.attached")
                .panel(isPresented: $looking, width: 760) { AttachedPage(text: attached ?? "") }
                Text(tr("Versions, the kind of device and the logs of the app and the computer. No names, paths or messages from chats are in them. The report comes to Lunokod's makers by email.",
                        "Версии, вид устройства и журналы приложения и компьютера. В них нет имён, путей и сообщений из чатов. Всё придёт разработчикам Lunokod письмом."))
                    .font(.ui(13)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true).padding(.horizontal, 4)
            }
            if let failed {
                Text(failed.text).font(.ui(14)).foregroundStyle(Theme.red).fixedSize(horizontal: false, vertical: true)
                    .accessibilityIdentifier("report.failed")
            }
            Button(action: send) {
                Text(sending ? tr("Sending…", "Отправляю…") : tr("Send", "Отправить")).frame(maxWidth: .infinity)
            }
            .buttonStyle(AmberButton()).disabled(!written || !mailFits || sending || attached == nil)
            .accessibilityIdentifier("report.send")
            if failed != nil {
                Button {
                    UIPasteboard.general.string = report.whole
                    Haptics.done()
                    copied = true
                } label: {
                    Text(copied ? tr("Copied", "Скопировано") : tr("Copy it all", "Скопировать всё")).frame(maxWidth: .infinity)
                }
                .buttonStyle(QuietButton())
                .accessibilityIdentifier("report.copy")
            }
        }
    }

    private var done: some View {
        Group {
            Label(tr("Sent, thank you", "Отправлено, спасибо"), systemImage: "checkmark.circle.fill").font(.ui(18, .semibold)).foregroundStyle(Theme.green)
                .accessibilityIdentifier("report.sent")
            Button { dismiss() } label: { Text(tr("Done", "Готово")).frame(maxWidth: .infinity) }.buttonStyle(QuietButton())
        }
    }

    private var report: ProblemReport { ProblemReport(words: words, mail: mail, attached: attached ?? "", salt: salt) }

    /// Once, on opening: what's shown is what goes. A computer that doesn't answer isn't waited for long.
    private func collect() async {
        guard attached == nil else { return }
        attached = ProblemReport.attached(store, computerLog: await ProblemReport.computerLog(store))
    }

    private func send() {
        guard !sending else { return }
        typing = nil
        sending = true
        failed = nil
        copied = false
        let r = report
        Task {
            do throws(ProblemReport.Failed) {
                try await r.send()
                Haptics.done()
                words = ""
                withAnimation(.snappy) { sent = true }
            } catch { failed = error }
            sending = false
        }
    }
}

/// Word for word what goes with the report.
private struct AttachedPage: View {
    let lines: [String]
    init(text: String) { lines = text.components(separatedBy: "\n") }

    var body: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: 3) {
                Text(tr("What goes with it", "Что ещё уйдёт")).font(.ui(22, .semibold)).foregroundStyle(Theme.text).besideCross().padding(.bottom, 12)
                ForEach(lines.indices, id: \.self) { i in
                    Text(verbatim: lines[i].isEmpty ? " " : lines[i]).font(.code(11.5)).foregroundStyle(lines[i].hasPrefix("===") ? Theme.accent : Theme.muted)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 22).padding(.top, 28).padding(.bottom, 24)
        }
        .panelLook()
        .accessibilityIdentifier("report.all")
    }
}
