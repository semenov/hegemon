import Network
import SwiftUI
import WebKit

/// A site or a page of a project, looked at (docs/site.md): where it is, whether it runs, starting it, the web view.
@MainActor @Observable
final class Site: NSObject {
    enum Place {
        case port(URL)
        /// `src` as it's linked in the chat (in a task's report: `task`), or a path in the project.
        case page(src: String, task: String?)
    }

    struct State: Decodable, Equatable {
        var state: String
        var command, dir, output, page, path: String?
        var agreed: Bool?
        var copy: Int?
    }

    enum Phase: Equatable {
        case looking, web
        /// Not running: with the command that starts it, if it's known.
        case stopped(State)
        case starting
        case failed(State)
        case busy
        case trouble(String)
        /// The chat was asked to start it.
        case asked
    }

    let place: Place, chat: String?, project: String?
    /// The task whose page it was opened from: a word about the site goes to it.
    private let task: SiteTask?
    private(set) var phase = Phase.looking
    private(set) var title = ""
    private(set) var progress = 0.0
    private(set) var back = false
    private(set) var loading = false
    /// Said over the page for a moment: a file it wanted to give, say.
    private(set) var word: String?
    private(set) var view: WKWebView?
    /// On the very computer the site is on: it's given to the browser there.
    let here: Bool
    var onBrowser: (() -> Void)?

    @ObservationIgnored private let store: AppStore
    @ObservationIgnored private var pipe: SitePipe?
    @ObservationIgnored private var data: WKWebsiteDataStore?
    @ObservationIgnored private var watching: [NSKeyValueObservation] = []
    @ObservationIgnored private var refused: (port: Int, why: String)?
    @ObservationIgnored private var away = false
    @ObservationIgnored private var wordTask: Task<Void, Never>?

    init(_ place: Place, chat: String?, project: String? = nil, task: SiteTask? = nil, store: AppStore) {
        (self.place, self.chat, self.project, self.task, self.store) = (place, chat, project, task, store)
        #if targetEnvironment(macCatalyst)
        here = ThisMac.id != nil && ThisMac.id == store.mac?.id
        #else
        here = false
        #endif
    }

    var address: String {
        switch place {
        case .port(let url): "localhost:\(SiteLink.port(url))"
        case .page(let src, _): ((src.components(separatedBy: CharacterSet(charactersIn: "#?")).first ?? src) as NSString).lastPathComponent.removingPercentEncoding ?? src
        }
    }

    // MARK: Whether it runs

    func ask() async throws -> State {
        let q = ChatModel.query
        var path = "/api/site?"
        switch place {
        case .port(let url): path += "chat=\(q(chat ?? ""))&port=\(SiteLink.port(url))"
        case .page(let src, let task):
            path += project.map { "project=\(q($0))" } ?? "chat=\(q(chat ?? ""))"
            path += "&src=\(q(src))" + (task.map { "&task=\(q($0))" } ?? "")
        }
        return try JSONDecoder().decode(State.self, from: try await store.call("GET", path))
    }

    func look() async {
        phase = .looking
        do { try await go(by: ask(), tapped: true) } catch { if !Task.isCancelled { phase = .trouble(error.localizedDescription) } }
    }

    /// `tapped`: the user has just opened it, which starts what they have started before.
    func go(by s: State, tapped: Bool) async throws {
        switch s.state {
        case "running", "page": await show(s)
        case "starting":
            phase = .starting
            try await Task.sleep(for: .seconds(1))
            if phase == .starting { try await go(by: ask(), tapped: false) }
        case "failed": phase = .failed(s)
        case "busy": phase = .busy
        default:
            if tapped, s.agreed == true, let c = s.command { await start(c) } else { phase = .stopped(s) }
        }
    }

    func start(_ command: String) async {
        guard case .port(let url) = place else { return }
        phase = .starting
        do {
            let d = try await store.call("POST", "/api/site", body: ["chat": chat ?? "", "port": SiteLink.port(url), "command": command], timeout: 40)
            try await go(by: JSONDecoder().decode(State.self, from: d), tapped: false)
        } catch { if !Task.isCancelled { phase = .trouble(error.localizedDescription) } }
    }

    func askChat() async {
        guard case .port(let url) = place, let chat else { return }
        guard await Consent.shared.ask(engine(chat)) else { return }
        let was = phase
        phase = .looking
        do {
            let text = tr("\(url.absoluteString) isn't running, so I can't open it. Make it open from my phone again (hegemon site), and send me the link.",
                          "\(url.absoluteString) не запущен, и открыть его я не могу. Сделай так, чтобы он снова открывался с телефона (hegemon site), и пришли ссылку.")
            let place = "site|" + chat
            _ = try await store.call("POST", "/api/chats/\(chat)/messages", body: ["client_id": SameAgain.id(place, text), "text": text])
            SameAgain.arrived(place)
            phase = .asked
        } catch {
            phase = was
            say(error.localizedDescription)
        }
    }

    // MARK: A word about it

    /// Where it goes: to the task, to the chat with the link, or to the project's.
    var about: (chat: String, task: String?)? {
        if let task { return (task.chat, task.task) }
        return (chat ?? store.projects.first { $0.name == project }?.chat).map { ($0, nil) }
    }

    /// Whose agent gets it: asked for consent before.
    var hears: Engine {
        guard let about else { return .claude }
        let model = store.model(about.chat)
        return about.task.flatMap { model?.engine(ofTask: $0) } ?? model?.hears ?? engine(about.chat)
    }

    private func engine(_ chat: String) -> Engine { (store.chats + (store.topics ?? [])).first { $0.id == chat }?.engine ?? .claude }

    /// In a chat it waits there, with "Send again", if it doesn't go through (`Outbox`); a task's comes back into the box.
    func say(_ text: String, _ with: Enclosed) async -> String? {
        guard let about else { return tr("Not connected", "Нет соединения") }
        let (model, new) = store.borrow(about.chat)
        defer { if new { store.close(about.chat) } }
        if let task = about.task { return await model.answerTodo(task, text, with, talk: store.talksOnTasks) }
        model.send(text, images: with.images, files: with.files, secrets: with.secrets)
        return nil
    }

    // MARK: The page

    private func show(_ s: State) async {
        if here {
            let url: URL? = switch place {
            case .port(let u): u
            case .page: s.path.map { URL(fileURLWithPath: $0) }
            }
            guard let url, await UIApplication.shared.open(url) else { return phase = .trouble(tr("This address can't be opened", "Этот адрес не открыть")) }
            onBrowser?()
            return
        }
        guard let mac = store.mac else { return }
        let url: URL?, source: SitePipe.Source
        switch place {
        case .port(let u): (url, source) = (u, .port(chat: chat ?? ""))
        case .page(let src, _):
            let page = s.page ?? ""
            var c = URLComponents()
            (c.scheme, c.host, c.path) = ("http", "localhost", "/" + page)
            c.fragment = src.firstIndex(of: "#").map { String(src[src.index(after: $0)...]) }
            (url, source) = (c.url, .page(chat: project == nil ? chat : nil, project: project, page: page, copy: s.copy))
        }
        guard let url else { return phase = .trouble(tr("This address can't be opened", "Этот адрес не открыть")) }
        do {
            pipe?.close()
            let p = SitePipe(mac: mac, source: source)
            pipe = p
            p.onRefused = { [weak self] port, why in self?.refused = (port, why) }
            let proxy = try await p.open()
            guard pipe === p else { return }
            let key = Self.key(mac.id + "/" + (chat ?? project ?? ""))
            if mac.kind != .demo { SiteData.note(key, of: mac.id) }
            let store = data ?? WKWebsiteDataStore(forIdentifier: key)
            store.proxyConfigurations = [proxy]
            #if DEBUG
            if UserDefaults.standard.bool(forKey: "siteNoProxy") { // refused, as on an iPhone that doesn't ask it (docs/site.md, Trying it)
                store.proxyConfigurations = [ProxyConfiguration(socksv5Proxy: .hostPort(host: "127.0.0.1", port: 1))]
            }
            #endif
            data = store
            let v = view ?? web(store)
            view = v
            refused = nil
            phase = .web
            v.load(URLRequest(url: SiteLink.inside(url)))
        } catch { if !Task.isCancelled { phase = .trouble(error.localizedDescription) } }
    }

    /// What a page keeps (its sign-in, say) is kept for each project apart: all of them are localhost.
    private static func key(_ s: String) -> UUID {
        var h: [UInt64] = [14_695_981_039_346_656_037, 1_099_511_628_211]
        for (i, b) in s.utf8.enumerated() { h[i & 1] = (h[i & 1] ^ UInt64(b)) &* 1_099_511_628_211 &+ h[1 - i & 1] }
        return withUnsafeBytes(of: (h[0], h[1])) { UUID(uuid: $0.loadUnaligned(as: uuid_t.self)) }
    }

    private func web(_ store: WKWebsiteDataStore) -> WKWebView {
        let c = WKWebViewConfiguration()
        c.websiteDataStore = store
        c.allowsInlineMediaPlayback = true
        if case .page = place { c.setURLSchemeHandler(SitePlain { [weak self] in self?.pipe }, forURLScheme: SitePlain.scheme) }
        let v = WKWebView(frame: .zero, configuration: c)
        v.navigationDelegate = self
        v.uiDelegate = self
        v.allowsBackForwardNavigationGestures = true
        #if DEBUG
        v.isInspectable = true
        #endif
        watching = [
            v.observe(\.title) { [weak self] v, _ in MainActor.assumeIsolated { self?.title = v.title ?? "" } },
            v.observe(\.estimatedProgress) { [weak self] v, _ in MainActor.assumeIsolated { self?.progress = v.estimatedProgress } },
            v.observe(\.canGoBack) { [weak self] v, _ in MainActor.assumeIsolated { self?.back = v.canGoBack } },
            v.observe(\.isLoading) { [weak self] v, _ in MainActor.assumeIsolated { self?.loading = v.isLoading } },
        ]
        return v
    }

    func reload() {
        guard phase == .web, let view else { return Task { await look() }.forget() }
        if view.url == nil || view.url?.absoluteString == "about:blank" { Task { await look() } } else { view.reload() }
    }

    func goBack() { view?.goBack() }

    /// Every minute while it's on the screen: so the computer knows that it's looked at.
    func watch() async {
        while !Task.isCancelled {
            try? await Task.sleep(for: .seconds(60))
            if phase == .web, case .port = place, !away { _ = try? await ask() }
        }
    }

    func background() { away = true }

    /// iOS takes the proxy's socket away in the background: it's opened anew, and the page goes on where it was.
    func foreground() async {
        guard away else { return }
        away = false
        guard phase == .web, let pipe, let data, let proxy = try? await pipe.open() else { return }
        data.proxyConfigurations = [proxy]
    }

    func close() {
        pipe?.close()
        pipe = nil
        view?.stopLoading()
    }

    private func say(_ s: String) {
        word = s
        wordTask?.cancel()
        wordTask = Task { try? await Task.sleep(for: .seconds(5)); if !Task.isCancelled { word = nil } }
    }

    private func failed(_ error: Error) {
        let e = error as NSError
        if e.domain == NSURLErrorDomain, e.code == NSURLErrorCancelled { return }
        if e.domain == "WebKitErrorDomain", e.code == 102 { return } // a download that was turned down, a link that opened elsewhere
        Log.add("site: \(ours: e.domain) \(e.code), \(refused.map { "\($0.port) \($0.why)" as LogWords } ?? "-")")
        // The proxy wasn't asked, or didn't do: a page from the files has a way without it (SitePlain).
        if refused == nil, case .page = place, let view, let asked = e.userInfo[NSURLErrorFailingURLErrorKey] as? URL, let url = SitePlain.url(asked) {
            Log.add("site: the page goes without the proxy")
            view.load(URLRequest(url: url))
            return
        }
        switch refused?.why {
        case "stopped": Task { await look() }
        case "refused": phase = .busy
        case "lost": phase = .trouble(RelayConnection.RelayError.connectionLost.localizedDescription)
        default: phase = .trouble(e.localizedDescription)
        }
        refused = nil
    }
}

private extension Task {
    func forget() {}
}

extension Site: WKNavigationDelegate, WKUIDelegate {
    func webView(_ v: WKWebView, decidePolicyFor action: WKNavigationAction) async -> WKNavigationActionPolicy {
        guard let url = action.request.url else { return .cancel }
        switch url.scheme?.lowercased() {
        case "about", "blob", "data": return .allow
        case SitePlain.scheme: if case .page = place { return .allow } else { return .cancel }
        case "http", "https":
            guard let own = SiteLink.of(url.absoluteString).map(SiteLink.inside) else {
                // The page stays what it is: another site's link opens in the browser. In a frame, a map or a video, it's a part of the page.
                if action.targetFrame?.isMainFrame ?? true, action.navigationType == .linkActivated { await UIApplication.shared.open(url); return .cancel }
                return .allow
            }
            if own.host() != url.host(), action.targetFrame?.isMainFrame ?? true { // 127.0.0.1 is this device's own; localhost goes to the computer
                v.load(URLRequest(url: own))
                return .cancel
            }
            return .allow
        case "mailto", "tel", "sms":
            if action.navigationType == .linkActivated { await UIApplication.shared.open(url) }
            return .cancel
        default: return .cancel // not our own hegemon://, nor other apps
        }
    }

    func webView(_ v: WKWebView, decidePolicyFor r: WKNavigationResponse) async -> WKNavigationResponsePolicy {
        if r.canShowMIMEType { return .allow }
        say(tr("The page gives a file to download. That works only in the browser on the computer.", "Страница даёт скачать файл. Это работает только в браузере на компьютере."))
        return .cancel
    }

    func webView(_ v: WKWebView, didFailProvisionalNavigation n: WKNavigation!, withError e: Error) { failed(e) }
    func webView(_ v: WKWebView, didStartProvisionalNavigation n: WKNavigation!) { refused = nil }
    func webViewWebContentProcessDidTerminate(_ v: WKWebView) { v.reload() }

    /// A certificate a local server made for itself: the way to it is sealed by us, and it's the project's own port.
    func webView(_ v: WKWebView, respondTo c: URLAuthenticationChallenge) async -> (URLSession.AuthChallengeDisposition, URLCredential?) {
        guard c.protectionSpace.authenticationMethod == NSURLAuthenticationMethodServerTrust, SiteLink.isOurs(c.protectionSpace.host),
              let trust = c.protectionSpace.serverTrust else { return (.performDefaultHandling, nil) }
        return (.useCredential, URLCredential(trust: trust))
    }

    /// target="_blank": here, for the project's own.
    func webView(_ v: WKWebView, createWebViewWith c: WKWebViewConfiguration, for a: WKNavigationAction, windowFeatures: WKWindowFeatures) -> WKWebView? {
        if let url = a.request.url {
            if let own = SiteLink.of(url.absoluteString) { v.load(URLRequest(url: SiteLink.inside(own))) } else if ["http", "https"].contains(url.scheme) { UIApplication.shared.open(url) }
        }
        return nil
    }

    func webView(_ v: WKWebView, runJavaScriptAlertPanelWithMessage m: String, initiatedByFrame f: WKFrameInfo) async {
        _ = await panel(m, cancel: false)
    }
    func webView(_ v: WKWebView, runJavaScriptConfirmPanelWithMessage m: String, initiatedByFrame f: WKFrameInfo) async -> Bool {
        await panel(m, cancel: true) != nil
    }
    func webView(_ v: WKWebView, runJavaScriptTextInputPanelWithPrompt p: String, defaultText: String?, initiatedByFrame f: WKFrameInfo) async -> String? {
        await panel(p, cancel: true, text: defaultText ?? "")
    }

    /// The words are the page's, so its address stands over them.
    private func panel(_ message: String, cancel: Bool, text: String? = nil) async -> String? {
        guard let top = MacFiles.topController() else { return nil }
        return await withCheckedContinuation { done in
            let a = UIAlertController(title: address, message: message, preferredStyle: .alert)
            if let text { a.addTextField { $0.text = text } }
            if cancel { a.addAction(UIAlertAction(title: tr("Cancel", "Отмена"), style: .cancel) { _ in done.resume(returning: nil) }) }
            a.addAction(UIAlertAction(title: "OK", style: .default) { _ in done.resume(returning: a.textFields?.first?.text ?? "") })
            top.present(a, animated: true)
        }
    }
}
