import SwiftUI
import WebKit

/// Opens what a project shows in a browser: a server of its own on the computer, or a page among its files (docs/site.md).
@MainActor
enum Sites {
    static func opens(_ store: AppStore?) -> Bool { store?.server?.can("sites") == true }

    static func open(_ place: Site.Place, chat: String?, project: String? = nil, task: SiteTask? = nil, store: AppStore) {
        guard let top = MacFiles.topController(), !(top is SiteHost) else { return }
        Haptics.tap()
        hideKeyboard()
        if case .port = place, !opens(store) { return alert(Update.cannot(store.server)) }
        let site = Site(place, chat: chat, project: project, task: task, store: store)
        guard site.here else { return present(site, store) }
        // On this very computer: the browser. A page of ours only if there's something to say first.
        Task {
            do {
                let s = try await site.ask()
                if ["running", "page"].contains(s.state) {
                    try await site.go(by: s, tapped: true)
                    if case .trouble(let why) = site.phase { alert(why) }
                } else { present(site, store) }
            } catch { alert(error.localizedDescription) }
        }
    }

    private static func present(_ site: Site, _ store: AppStore) {
        guard let top = MacFiles.topController() else { return }
        let page = SiteHost(rootView: AnyView(SitePage(site: site).environment(store)))
        page.overrideUserInterfaceStyle = .dark
        page.view.backgroundColor = UIColor(Theme.ground)
        page.modalPresentationStyle = .fullScreen
        site.onBrowser = { [weak page] in page?.dismiss(animated: true) }
        top.present(page, animated: true)
    }

    private static func alert(_ text: String) {
        let a = UIAlertController(title: tr("Couldn't open the site", "Не удалось открыть сайт"), message: text, preferredStyle: .alert)
        a.addAction(UIAlertAction(title: "OK", style: .cancel))
        MacFiles.topController()?.present(a, animated: true)
    }
}

private final class SiteHost: UIHostingController<AnyView> {}

struct SitePage: View {
    let site: Site
    @State private var pointer = SitePointer()
    @Environment(\.dismiss) private var dismiss
    @Environment(\.scenePhase) private var scene

    var body: some View {
        VStack(spacing: 0) {
            bar.background(Theme.ground).zIndex(1) // the page may come up under it (SiteWords)
            ZStack {
                if site.phase == .web, let view = site.view { WebPage(view: view).ignoresSafeArea(edges: .bottom) } else { note.frame(maxWidth: .infinity, maxHeight: .infinity) }
            }
            .overlay(alignment: .bottom) { word }
            .modifier(SiteWords(site: site, pointer: pointer))
        }
        .background(Theme.ground)
        .task { await site.look() }
        .task { await site.watch() }
        .onChange(of: scene) { _, now in
            if now == .background { site.background() } else if now == .active { Task { await site.foreground() } }
        }
        .onChange(of: site.phase) { if site.phase != .web { pointer.stop() } }
        .onDisappear { pointer.stop(); site.close() }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("site.page")
    }

    private var bar: some View {
        HStack(spacing: 10) {
            circle("xmark", tr("Close", "Закрыть"), "site.close") { dismiss() }.keyboardShortcut(.cancelAction)
            if site.back, site.phase == .web { circle("chevron.left", tr("Back", "Назад"), "site.back") { site.goBack() } }
            VStack(spacing: 1) {
                Text(site.title.isEmpty || site.phase != .web ? site.address : site.title).font(.ui(15.5, .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                if !site.title.isEmpty, site.phase == .web { Text(site.address).font(.code(11)).foregroundStyle(Theme.muted).lineLimit(1).truncationMode(.middle) }
            }
            .frame(maxWidth: .infinity)
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("site.title")
            if site.phase == .web, site.about != nil { point }
            circle("arrow.clockwise", tr("Reload", "Обновить"), "site.reload") { site.reload() }
        }
        .padding(.horizontal, 14).padding(.vertical, 9)
        .overlay(alignment: .bottom) {
            Rectangle().fill(Theme.line).frame(height: 1)
            if site.phase == .web, site.loading {
                GeometryReader { g in Rectangle().fill(Theme.accent).frame(width: g.size.width * site.progress, height: 2) }.frame(height: 2)
                    .animation(.easeOut(duration: 0.2), value: site.progress)
            }
        }
    }

    private var point: some View {
        Button {
            Haptics.tap()
            if pointer.on { pointer.stop() } else if let v = site.view {
                if case .page = site.place { pointer.isPage = true }
                pointer.start(v)
            }
        } label: {
            Image(systemName: "hand.tap").font(.ui(14, .bold)).foregroundStyle(pointer.on ? Theme.ground : Theme.text).frame(width: 36, height: 36)
                .background(pointer.on ? Theme.attention : Theme.raised, in: Circle()).contentShape(Circle().inset(by: -4))
        }
        .buttonStyle(.plain).accessibilityLabel(tr("Show a place", "Показать место")).accessibilityAddTraits(pointer.on ? .isSelected : []).accessibilityIdentifier("site.point")
    }

    private func circle(_ icon: String, _ name: String, _ id: String, _ act: @escaping () -> Void) -> some View {
        Button { Haptics.tap(); act() } label: {
            Image(systemName: icon).font(.ui(14, .bold)).foregroundStyle(Theme.text).frame(width: 36, height: 36).background(Theme.raised, in: Circle())
                .contentShape(Circle().inset(by: -4))
        }
        .buttonStyle(.plain).accessibilityLabel(name).accessibilityIdentifier(id)
    }

    @ViewBuilder private var word: some View {
        if let w = site.word {
            Text(w).font(.ui(14, .medium)).foregroundStyle(Theme.text).multilineTextAlignment(.center)
                .padding(.horizontal, 16).padding(.vertical, 11)
                .background(Theme.raised, in: .rect(cornerRadius: 16, style: .continuous))
                .overlay(RoundedRectangle(cornerRadius: 16, style: .continuous).strokeBorder(Theme.line))
                .padding(24).allowsHitTesting(false).accessibilityIdentifier("site.word")
        }
    }

    @ViewBuilder private var note: some View {
        switch site.phase {
        case .looking, .web: ProgressView().tint(Theme.muted)
        case .starting:
            VStack(spacing: 14) {
                ProgressView().tint(Theme.accent)
                Text(tr("Starting the site on the computer", "Запускаю сайт на компьютере")).font(.ui(16)).foregroundStyle(Theme.muted)
            }
        case .stopped(let s):
            if let c = s.command {
                card("play.circle", tr("The site isn't running", "Сайт сейчас не запущен"),
                     tr("The computer can start it for a look, with this command. It ends by itself when you've stopped looking.",
                        "Компьютер запустит его на время просмотра этой командой. Потом сайт остановится сам."), command: c, dir: s.dir) {
                    big(tr("Start", "Запустить"), "site.start") { await site.start(c) }
                }
            } else {
                card("moon.zzz", tr("The site isn't running", "Сайт сейчас не запущен"),
                     tr("Its server was stopped, and how it's started isn't noted. The chat can put that right.", "Его сервер остановлен, а как он запускается, не записано. Это может сделать чат.")) {
                    big(tr("Ask the chat", "Попросить чат"), "site.ask") { await site.askChat() }
                }
            }
        case .failed(let s):
            card("exclamationmark.triangle", tr("The site didn't start", "Сайт не запустился"), nil, command: s.output ?? "", dir: nil) {
                if let c = s.command { big(tr("Start again", "Запустить ещё раз"), "site.start") { await site.start(c) } }
                Button(tr("Ask the chat", "Попросить чат")) { Haptics.tap(); Task { await site.askChat() } }
                    .buttonStyle(.plain).font(.ui(15, .medium)).foregroundStyle(Theme.link).padding(8).accessibilityIdentifier("site.ask")
            }
        case .busy:
            card("lock", tr("This isn't this project's site", "Это не сайт этого проекта"),
                 tr("Another program on the computer answers at this address. Only what this project's chat and tasks have started opens here.",
                    "По этому адресу на компьютере отвечает другая программа. Здесь открывается только то, что запустили чат и задачи этого проекта.")) {}
        case .trouble(let why):
            card("wifi.exclamationmark", tr("Couldn't open it", "Не удалось открыть"), why) {
                big(tr("Try again", "Попробовать снова"), "site.again") { await site.look() }
            }
        case .asked:
            card("checkmark.circle", tr("The chat is on it", "Чат занимается этим"), tr("When the site opens again, the link comes there.", "Когда сайт снова будет открываться, ссылка придёт туда.")) {
                big(tr("Close", "Закрыть"), "site.done") { dismiss() }
            }
        }
    }

    private func big(_ s: String, _ id: String, _ act: @escaping () async -> Void) -> some View {
        Button { Haptics.tap(); Task { await act() } } label: { Text(s).frame(maxWidth: .infinity) }.buttonStyle(AmberButton()).accessibilityIdentifier(id)
    }

    private func card(_ icon: String, _ title: String, _ text: String?, command: String = "", dir: String? = nil, @ViewBuilder _ buttons: () -> some View) -> some View {
        ScrollView {
            VStack(spacing: 14) {
                Image(systemName: icon).font(.ui(34)).foregroundStyle(Theme.muted)
                Text(title).font(.ui(19, .semibold)).foregroundStyle(Theme.text).accessibilityIdentifier("site.why")
                if let text { Text(text).font(.ui(15)).foregroundStyle(Theme.muted).lineSpacing(3) }
                if !command.isEmpty {
                    VStack(alignment: .leading, spacing: 6) {
                        Text(command).font(.code(13)).foregroundStyle(Theme.text).multilineTextAlignment(.leading).textSelection(.enabled)
                        if let dir { Text(dir).font(.code(11.5)).foregroundStyle(Theme.muted).multilineTextAlignment(.leading) }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading).padding(12)
                    .background(Theme.codeBg, in: .rect(cornerRadius: 12, style: .continuous))
                    .accessibilityIdentifier("site.command")
                }
                buttons().padding(.top, 4)
            }
            .multilineTextAlignment(.center)
            .frame(maxWidth: 420).padding(28).frame(maxWidth: .infinity)
        }
        .scrollBounceBehavior(.basedOnSize)
        .defaultScrollAnchor(.center, for: .alignment)
    }
}

private struct WebPage: UIViewRepresentable {
    let view: WKWebView
    func makeUIView(context: Context) -> WKWebView { view }
    func updateUIView(_ v: WKWebView, context: Context) {}
}
