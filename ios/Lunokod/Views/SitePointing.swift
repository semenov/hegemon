import SwiftUI
import WebKit

// "Show a place" on a site's page: a tap outlines what's under the finger, and the box at the foot sends it to the chat or the task (docs/site.md, Showing a place).

/// Where a word about a page opened from here goes: a chat, or a task of it.
struct SiteTask: Equatable { let chat, task: String }

extension EnvironmentValues {
    /// The task whose page or conversation this is.
    @Entry var siteTask: SiteTask? = nil
}

/// Picks elements of a page. It lies in the web view's own scroll, over the page: that still scrolls and zooms, and no touch gets to the page.
@MainActor @Observable
final class SitePointer: NSObject {
    private(set) var on = false
    /// What's picked, and the picture with it outlined.
    private(set) var place: SitePlace?
    private(set) var picture: Attachment?
    /// Where it is on the screen, for the page to come up from under the box.
    private(set) var spot: CGRect?

    @ObservationIgnored private weak var web: WKWebView?
    @ObservationIgnored private let glass = UIView()
    @ObservationIgnored private let outline = UIView()
    @ObservationIgnored private var watching: [NSKeyValueObservation] = []
    @ObservationIgnored private var asked = 0
    @ObservationIgnored private var finding: Task<Void, Never>?
    @ObservationIgnored private var backs = true
    @ObservationIgnored var onPick: ((SitePlace, Attachment?) -> Void)?
    /// A page in the project's files, not a server.
    @ObservationIgnored var isPage = false

    override init() {
        super.init()
        glass.addGestureRecognizer(UITapGestureRecognizer(target: self, action: #selector(tapped)))
        glass.accessibilityIdentifier = "site.glass"
        outline.isUserInteractionEnabled = false
        outline.layer.borderWidth = 2.5
        outline.layer.cornerRadius = 5
        outline.layer.borderColor = Self.color.cgColor
        outline.backgroundColor = Self.color.withAlphaComponent(0.14)
    }

    private static let color = UIColor(Theme.attention)

    func start(_ v: WKWebView) {
        guard !on else { return }
        (on, web, backs) = (true, v, v.allowsBackForwardNavigationGestures)
        v.allowsBackForwardNavigationGestures = false
        v.endEditing(true)
        let s = v.scrollView
        s.addSubview(glass)
        lay()
        watching = [
            s.observe(\.contentOffset) { [weak self] _, _ in MainActor.assumeIsolated { self?.moved() } },
            s.observe(\.bounds) { [weak self] _, _ in MainActor.assumeIsolated { self?.lay() } },
            s.observe(\.zoomScale) { [weak self] _, _ in MainActor.assumeIsolated { self?.moved() } },
            v.observe(\.isLoading) { [weak self] v, _ in MainActor.assumeIsolated { if v.isLoading { self?.forget() } } },
        ]
    }

    func stop() {
        guard on else { return }
        on = false
        watching = []
        forget()
        glass.removeFromSuperview()
        web?.allowsBackForwardNavigationGestures = backs
    }

    /// Nothing is picked any more.
    func forget() {
        asked += 1
        finding?.cancel()
        outline.removeFromSuperview()
        (place, picture, spot) = (nil, nil, nil)
    }

    private func lay() {
        guard let s = web?.scrollView else { return }
        if glass.frame != s.bounds { glass.frame = s.bounds }
    }

    @objc private func tapped(_ g: UITapGestureRecognizer) {
        guard let web else { return }
        Haptics.tap()
        hideKeyboard()
        pick(g.location(in: web))
    }

    func pick(_ p: CGPoint) {
        guard on, let web else { return }
        asked += 1
        let n = asked, zoom = web.scrollView.zoomScale, from = web.scrollView.contentOffset
        Task {
            let got = try? await web.callAsyncJavaScript(SiteScript.pick, arguments: ["x": (p.x + from.x) / zoom, "y": (p.y + from.y) / zoom], in: nil, contentWorld: .defaultClient) as? [String: Any]
            guard n == asked, on, let got, let whole = Self.box(got), let selector = got["selector"] as? String, let html = got["html"] as? String else { return }
            let size = web.bounds.size, now = web.scrollView.contentOffset, box = whole.offsetBy(dx: -now.x / zoom, dy: -now.y / zoom)
            let new = SitePlace(address: SitePlace.address((got["url"] as? String).flatMap(URL.init(string:)), page: isPage), selector: selector, html: html, box: box, screen: size,
                                scale: (got["scale"] as? NSNumber)?.doubleValue ?? 1, width: (got["width"] as? NSNumber)?.doubleValue ?? size.width)
            // The picture before the box and the keyboard come: as it was when they tapped.
            let image = try? await web.takeSnapshot(configuration: nil)
            guard n == asked, on else { return }
            place = new
            picture = image.flatMap { Attachment(image: Self.outlined($0, new.box, zoom, size)) }
            show(whole)
            onPick?(new, picture)
        }
    }

    private static func box(_ d: [String: Any]) -> CGRect? {
        let n = ["x", "y", "w", "h"].compactMap { (d[$0] as? NSNumber)?.doubleValue }
        return n.count == 4 ? CGRect(x: n[0], y: n[1], width: n[2], height: n[3]) : nil
    }

    /// `box` from the page's beginning, in its points.
    private func show(_ box: CGRect) {
        guard let web else { return }
        let s = web.scrollView, z = s.zoomScale
        let there = CGRect(x: box.minX * z, y: box.minY * z, width: box.width * z, height: box.height * z)
        let new = outline.superview == nil
        UIView.performWithoutAnimation {
            outline.frame = there.insetBy(dx: -3, dy: -3)
            if new { s.addSubview(outline) } else { s.bringSubviewToFront(outline) }
        }
        spot = there.offsetBy(dx: -s.contentOffset.x, dy: -s.contentOffset.y)
    }

    /// The outline goes with the page by itself. What stands still in it, or in a size of its own after a zoom, is found again once it's quiet.
    private func moved() {
        lay()
        guard place != nil else { return }
        finding?.cancel()
        finding = Task {
            try? await Task.sleep(for: .milliseconds(120))
            guard !Task.isCancelled, let web, place != nil else { return }
            let got = try? await web.callAsyncJavaScript(SiteScript.find, arguments: [:], in: nil, contentWorld: .defaultClient) as? [String: Any]
            guard !Task.isCancelled, place != nil else { return }
            if let b = got.flatMap(Self.box) { show(b) } else { outline.removeFromSuperview() }
        }
    }

    private static func outlined(_ image: UIImage, _ box: CGRect, _ zoom: CGFloat, _ size: CGSize) -> UIImage {
        guard size.width > 0 else { return image }
        let k = image.size.width / size.width * zoom
        let f = UIGraphicsImageRendererFormat()
        f.scale = image.scale
        return UIGraphicsImageRenderer(size: image.size, format: f).image { _ in
            image.draw(at: .zero)
            let r = CGRect(x: box.minX * k, y: box.minY * k, width: box.width * k, height: box.height * k).insetBy(dx: -3, dy: -3)
            let line = UIBezierPath(roundedRect: r.intersection(CGRect(origin: .zero, size: image.size).insetBy(dx: 2, dy: 2)), cornerRadius: 5)
            line.lineWidth = 3
            color.setStroke()
            line.stroke()
        }
    }
}

/// The page's foot while places are shown: what to do, then the box.
struct SiteWords: ViewModifier {
    let site: Site
    let pointer: SitePointer
    @State private var said = false
    @State private var error: String?
    @State private var high: CGFloat = 0
    /// The picture of the place in the box: another place takes it away.
    @State private var shot: UUID?
    /// The box is up: a place is picked, or words that didn't go are back in it.
    @State private var writes = false

    private var key: String { Composer.draftKey(Computers.shared.current.mac?.id, box) }
    private var box: String { "site:" + (site.about?.task ?? site.about?.chat ?? "") }

    func body(content: Content) -> some View {
        GeometryReader { g in
            content.offset(y: -lift(g.size.height)).animation(.smooth(duration: 0.25), value: lift(g.size.height))
        }
        .overlay(alignment: .bottom) {
            if writes, let to = site.about {
                Composer(project: site.project ?? "", agent: site.hears, chatID: to.chat, busy: false, onSend: { text, images, files, secrets in
                    send(text, Enclosed(images: images, files: files, secrets: secrets))
                }, draftID: box, placeholderText: tr("What's wrong here", "Что здесь не так"), onEmpty: { pointer.forget(); withAnimation(.snappy) { writes = false } })
                    .readable()
                    .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { high = $0 }
                    .transition(.move(edge: .bottom).combined(with: .opacity))
            } else if said {
                PageNote(text: site.about?.task == nil ? tr("It's in the chat", "Сообщение в чате") : tr("The task has it", "Передано в задачу"), icon: "checkmark").accessibilityIdentifier("about.sent")
            } else if pointer.on {
                PageNote(text: tr("Tap the place you mean", "Коснитесь нужного места"), icon: "hand.tap").accessibilityIdentifier("site.hint")
            }
        }
        .ignoresSafeArea(.keyboard, edges: .bottom)
        .onAppear {
            pointer.onPick = picked
            if !Quote.split(Drafts.text(key) ?? "").quotes.isEmpty { writes = true } // it didn't go the last time
        }
        .onChange(of: pointer.on) { _, on in if !on { leave() } }
        .onChange(of: pointer.place == nil) { _, none in if none, writes { leave() } }
        .onDisappear { leave() }
        .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { error != nil }, set: { if !$0 { error = nil } })) { Button("OK") {} } message: { Text(error ?? "") }
    }

    /// How far the page comes up so that the place isn't under the box; its upper edge stays in sight.
    private func lift(_ height: CGFloat) -> CGFloat {
        guard writes, let s = pointer.spot else { return 0 }
        return max(0, min(s.maxY + 14 - (height - high), s.minY - 14))
    }

    /// One place at a time: a second tap means that the first one missed. The words stay.
    private func picked(_ p: SitePlace, _ picture: Attachment?) {
        let kept = Drafts.enclosed(key)
        Drafts.keep(Quote.join([p.quote], Quote.split(Drafts.text(key) ?? "").words), for: key)
        Drafts.keep(Enclosed(images: kept.images.filter { $0.id != shot } + [picture].compactMap { $0 }, files: kept.files, secrets: kept.secrets), for: key)
        shot = picture?.id
        NotificationCenter.default.post(name: Drafts.changed, object: key)
        said = false
        withAnimation(.snappy) { writes = true }
    }

    /// No place any more: only the words are kept for the next one.
    private func leave() {
        guard writes else { return }
        let kept = Drafts.enclosed(key)
        Drafts.keep(Quote.split(Drafts.text(key) ?? "").words, for: key)
        Drafts.keep(Enclosed(images: kept.images.filter { $0.id != shot }, files: kept.files, secrets: kept.secrets), for: key)
        NotificationCenter.default.post(name: Drafts.changed, object: key)
        hideKeyboard()
        withAnimation(.snappy) { writes = false }
    }

    private func send(_ text: String, _ with: Enclosed) {
        withAnimation(.snappy) { writes = false }
        let key = key
        Task {
            // Once it's sent the page is a page again, as before.
            pointer.stop()
            if let e = await Drafts.send(text, with, from: key, by: { await site.say(text, with) }) {
                error = e
                withAnimation(.snappy) { writes = true } // it's back in the box
                return
            }
            shot = nil
            withAnimation { said = true }
            try? await Task.sleep(for: .seconds(2.5))
            withAnimation { said = false }
        }
    }
}
