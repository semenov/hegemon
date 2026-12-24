import Photos
import SwiftUI
import UIKit

/// The plus button's panel: the latest photos from the library in a strip (tap to pick, the
/// numbers keep the order), and buttons for the camera, the whole library and files.
struct AttachSheet: View {
    enum Action { case add([UIImage]), library, files, camera, secret }

    /// How many more pictures fit in the message.
    let room: Int
    let act: (Action) -> Void

    @State private var assets: [PHAsset] = []
    @State private var status = PHPhotoLibrary.authorizationStatus(for: .readWrite)
    @State private var picked: [String] = []  // asset ids, in the order tapped
    @State private var adding = false
    @State private var height: CGFloat = 360

    private static let tile: CGFloat = 104

    var body: some View {
        VStack(alignment: .leading, spacing: 18) {
            HStack(alignment: .firstTextBaseline) {
                Text(tr("Attach", "Прикрепить")).font(.ui(20, .semibold)).foregroundStyle(Theme.text)
                Spacer()
                if room < 4 {
                    Text(tr("Up to \(room) more", "Ещё до \(room)")).font(.ui(13.5)).foregroundStyle(Theme.faint)
                }
            }
            .padding(.horizontal, 22)

            strip

            VStack(spacing: 10) {
                if picked.isEmpty {
                    HStack(spacing: 10) {
                        action(tr("Files", "Файлы"), icon: "doc") { act(.files) }
                            .accessibilityIdentifier("attach.files")
                        action(tr("Photos", "Фото"), icon: "photo.on.rectangle") { act(.library) }
                            .accessibilityIdentifier("attach.library")
                        if UIImagePickerController.isSourceTypeAvailable(.camera) {
                            action(tr("Camera", "Камера"), icon: "camera") { act(.camera) }
                                .accessibilityIdentifier("attach.camera")
                        }
                        action(tr("Secret", "Секрет"), icon: "key") { act(.secret) }
                            .accessibilityIdentifier("attach.secret")
                    }
                } else {
                    Button(action: add) {
                        HStack(spacing: 8) {
                            if adding { ProgressView().tint(Theme.ground) }
                            Text(tr(picked.count == 1 ? "Add 1 photo" : "Add \(picked.count) photos", "Добавить \(picked.count) фото"))
                        }
                        .font(.ui(16, .semibold))
                        .foregroundStyle(Theme.ground)
                        .frame(maxWidth: .infinity)
                        .frame(height: 50)
                        .background(Theme.aurora, in: .rect(cornerRadius: 15, style: .continuous))
                        .shadow(color: Theme.violet.opacity(0.4), radius: 12, y: 3)
                    }
                    .buttonStyle(.plain)
                    .disabled(adding)
                    .accessibilityIdentifier("attach.add")
                    .transition(.scale(scale: 0.95).combined(with: .opacity))
                }
            }
            .padding(.horizontal, 22)
            .animation(.snappy(duration: 0.25), value: picked.isEmpty)
        }
        .padding(.top, 26)
        .padding(.bottom, 12)
        .macCloseButton()
        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
        .frame(maxHeight: .infinity, alignment: .top)
        .presentationDetents([.height(height)])
        .presentationDragIndicator(.visible)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
        .task { await loadAssets() }
    }

    // MARK: The strip

    @ViewBuilder private var strip: some View {
        switch status {
        case .authorized, .limited:
            if assets.isEmpty {
                placeholder(tr("No photos yet", "Фотографий пока нет"), icon: "photo", button: nil)
            } else {
                ScrollView(.horizontal, showsIndicators: false) {
                    LazyHStack(spacing: 6) {
                        ForEach(assets, id: \.localIdentifier) { a in
                            PhotoTile(asset: a, size: Self.tile, number: picked.firstIndex(of: a.localIdentifier).map { $0 + 1 },
                                      full: picked.count >= room) { toggle(a) }
                                // Hold to see the whole picture while the finger is down.
                                .overlay(PeekArea(asset: a) { toggle(a) })
                        }
                    }
                    .padding(.horizontal, 22)
                }
                .frame(height: Self.tile)
                .accessibilityIdentifier("attach.strip")
            }
        case .notDetermined:
            placeholder(tr("Your latest photos show here", "Здесь будут последние фото"), icon: "photo.stack", button: (tr("Show", "Показать"), { Task { await ask() } }))
        default:
            placeholder(tr("Hegemon can't see your photos", "У Hegemon нет доступа к фото"), icon: "eye.slash",
                        button: (tr("Settings", "Настройки"), { if let u = URL(string: UIApplication.openSettingsURLString) { UIApplication.shared.open(u) } }))
        }
    }

    private func placeholder(_ text: String, icon: String, button: (String, () -> Void)?) -> some View {
        HStack(spacing: 12) {
            Image(systemName: icon).font(.ui(20)).foregroundStyle(Theme.violet)
            Text(text).font(.ui(14.5)).foregroundStyle(Theme.muted)
            Spacer(minLength: 0)
            if let button {
                Button(button.0, action: button.1)
                    .font(.ui(14.5, .semibold))
                    .foregroundStyle(Theme.accent)
            }
        }
        .padding(.horizontal, 16)
        .frame(height: Self.tile)
        .background(Theme.raised.opacity(0.6), in: .rect(cornerRadius: 16, style: .continuous))
        .padding(.horizontal, 22)
    }

    private func action(_ title: String, icon: String, _ run: @escaping () -> Void) -> some View {
        Button {
            Haptics.tap()
            run()
        } label: {
            VStack(spacing: 6) {
                Image(systemName: icon).font(.ui(19)).foregroundStyle(Theme.violet).frame(height: 24)
                Text(title).font(.ui(14, .medium)).foregroundStyle(Theme.text)
            }
            .frame(maxWidth: .infinity)
            .frame(height: 66)
            .background(Theme.raised, in: .rect(cornerRadius: 15, style: .continuous))
        }
        .buttonStyle(.plain)
    }

    // MARK: Picking

    private func toggle(_ a: PHAsset) {
        Haptics.tap()
        withAnimation(.snappy(duration: 0.2)) {
            if let i = picked.firstIndex(of: a.localIdentifier) {
                picked.remove(at: i)
            } else if picked.count < room {
                picked.append(a.localIdentifier)
            }
        }
    }

    private func add() {
        let chosen = picked.compactMap { id in assets.first { $0.localIdentifier == id } }
        adding = true
        Task {
            var out: [UIImage] = []
            for a in chosen {
                if let img = await Self.image(a) { out.append(img) }
            }
            adding = false
            act(.add(out))
        }
    }

    private func ask() async {
        status = await PHPhotoLibrary.requestAuthorization(for: .readWrite)
        await loadAssets()
    }

    private func loadAssets() async {
        if status == .notDetermined {
            status = await PHPhotoLibrary.requestAuthorization(for: .readWrite)
        }
        guard status == .authorized || status == .limited else { return }
        let o = PHFetchOptions()
        o.sortDescriptors = [NSSortDescriptor(key: "creationDate", ascending: false)]
        o.fetchLimit = 40
        let r = PHAsset.fetchAssets(with: .image, options: o)
        var list: [PHAsset] = []
        r.enumerateObjects { a, _, _ in list.append(a) }
        assets = list
    }

    /// The picture big enough for `Attachment` (which scales it to 1568 px), from iCloud if need be.
    static func image(_ a: PHAsset) async -> UIImage? {
        await withCheckedContinuation { c in
            let o = PHImageRequestOptions()
            o.deliveryMode = .highQualityFormat
            o.isNetworkAccessAllowed = true
            o.resizeMode = .fast
            PHImageManager.default().requestImage(for: a, targetSize: CGSize(width: 2048, height: 2048),
                                                  contentMode: .aspectFit, options: o) { img, _ in
                c.resume(returning: img)
            }
        }
    }
}

/// A square from the library: tap to pick; a mint number marks the order.
private struct PhotoTile: View {
    let asset: PHAsset
    let size: CGFloat
    let number: Int?
    let full: Bool
    let tap: () -> Void
    @State private var image: UIImage?

    var body: some View {
        Button(action: tap) {
            ZStack(alignment: .topTrailing) {
                Group {
                    if let image {
                        Image(uiImage: image).resizable().scaledToFill()
                    } else {
                        Theme.raised
                    }
                }
                .frame(width: size, height: size)
                .clipped()
                .scaleEffect(number != nil ? 0.92 : 1)
                .opacity(full && number == nil ? 0.45 : 1)

                ZStack {
                    if let number {
                        Circle().fill(Theme.accent)
                        Text("\(number)").font(.ui(13, .bold)).foregroundStyle(Theme.ground)
                    } else {
                        Circle().fill(.black.opacity(0.25))
                        Circle().strokeBorder(.white.opacity(0.9), lineWidth: 1.5)
                    }
                }
                .frame(width: 24, height: 24)
                .padding(7)
            }
            .frame(width: size, height: size)
            .background(Theme.raised)
            .clipShape(.rect(cornerRadius: 14, style: .continuous))
            .overlay {
                if number != nil {
                    RoundedRectangle(cornerRadius: 14, style: .continuous).strokeBorder(Theme.accent, lineWidth: 2)
                }
            }
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("attach.photo")
        .task(id: asset.localIdentifier) {
            let o = PHImageRequestOptions()
            o.deliveryMode = .opportunistic
            o.isNetworkAccessAllowed = true
            let px = size * UIScreen.main.scale
            for await img in Self.thumbs(asset, CGSize(width: px, height: px), o) { image = img }
        }
    }

    private static func thumbs(_ a: PHAsset, _ target: CGSize, _ o: PHImageRequestOptions) -> AsyncStream<UIImage> {
        AsyncStream { cont in
            let id = PHImageManager.default().requestImage(for: a, targetSize: target, contentMode: .aspectFill, options: o) { img, info in
                if let img { cont.yield(img) }
                let degraded = (info?[PHImageResultIsDegradedKey] as? Bool) ?? false
                if !degraded { cont.finish() }
            }
            cont.onTermination = { _ in PHImageManager.default().cancelImageRequest(id) }
        }
    }
}

/// Taps, and a peek: while the finger stays down the whole picture shows over everything,
/// and it goes as soon as the finger lifts (the user wanted it so, not a context menu).
private struct PeekArea: UIViewRepresentable {
    let asset: PHAsset
    let tap: () -> Void

    func makeUIView(context: Context) -> UIView {
        let v = UIView()
        v.backgroundColor = .clear
        let hold = UILongPressGestureRecognizer(target: context.coordinator, action: #selector(Coordinator.held(_:)))
        hold.minimumPressDuration = 0.25
        let tap = UITapGestureRecognizer(target: context.coordinator, action: #selector(Coordinator.tapped))
        tap.require(toFail: hold)
        v.addGestureRecognizer(hold)
        v.addGestureRecognizer(tap)
        return v
    }
    func updateUIView(_ v: UIView, context: Context) { context.coordinator.peek = self }
    func makeCoordinator() -> Coordinator { Coordinator(self) }

    @MainActor final class Coordinator: NSObject {
        var peek: PeekArea
        private var overlay: PeekOverlay?
        init(_ p: PeekArea) { peek = p }

        @objc func tapped() { peek.tap() }

        @objc func held(_ g: UILongPressGestureRecognizer) {
            switch g.state {
            case .began:
                guard let from = g.view, let window = from.window else { return }
                Haptics.tap()
                let o = PeekOverlay(asset: peek.asset, from: from.convert(from.bounds, to: window), in: window)
                overlay = o
                o.show()
            case .ended, .cancelled, .failed:
                overlay?.hide()
                overlay = nil
            default: break
            }
        }
    }
}

/// The picture grown from its tile to fit the screen over a dimmed background, and back.
@MainActor private final class PeekOverlay {
    private let dim = UIView()
    private let image = UIImageView()
    private let from: CGRect
    private let to: CGRect
    private var request: PHImageRequestID?

    init(asset: PHAsset, from: CGRect, in window: UIWindow) {
        self.from = from
        let b = window.bounds.inset(by: window.safeAreaInsets).insetBy(dx: 16, dy: 16)
        let w = CGFloat(max(1, asset.pixelWidth)), h = CGFloat(max(1, asset.pixelHeight))
        let scale = min(b.width / w, b.height / h)
        let size = CGSize(width: (w * scale).rounded(), height: (h * scale).rounded())
        to = CGRect(x: b.midX - size.width / 2, y: b.midY - size.height / 2, width: size.width, height: size.height)

        dim.frame = window.bounds
        dim.backgroundColor = UIColor.black.withAlphaComponent(0.6)
        dim.alpha = 0
        dim.isUserInteractionEnabled = false
        image.frame = from
        image.contentMode = .scaleAspectFill
        image.clipsToBounds = true
        image.layer.cornerRadius = 14
        image.layer.cornerCurve = .continuous
        image.backgroundColor = UIColor(Theme.raised)
        window.addSubview(dim)
        window.addSubview(image)

        let o = PHImageRequestOptions()
        o.deliveryMode = .opportunistic
        o.isNetworkAccessAllowed = true
        let px = CGSize(width: size.width * window.screen.scale, height: size.height * window.screen.scale)
        request = PHImageManager.default().requestImage(for: asset, targetSize: px, contentMode: .aspectFit, options: o) { [weak self] img, _ in
            guard let img else { return }
            DispatchQueue.main.async { self?.image.image = img }
        }
    }

    func show() {
        UIViewPropertyAnimator(duration: 0.35, dampingRatio: 0.85) {
            self.dim.alpha = 1
            self.image.frame = self.to
            self.image.layer.cornerRadius = 20
        }.startAnimation()
    }

    func hide() {
        if let request { PHImageManager.default().cancelImageRequest(request) }
        let a = UIViewPropertyAnimator(duration: 0.25, dampingRatio: 1) {
            self.dim.alpha = 0
            self.image.frame = self.from
            self.image.layer.cornerRadius = 14
        }
        a.addCompletion { _ in
            UIView.animate(withDuration: 0.1, animations: { self.image.alpha = 0 }) { _ in
                self.dim.removeFromSuperview()
                self.image.removeFromSuperview()
            }
        }
        a.startAnimation()
    }
}

/// The camera, for a picture to attach.
struct CameraPicker: UIViewControllerRepresentable {
    let done: (UIImage?) -> Void

    func makeUIViewController(context: Context) -> UIImagePickerController {
        let p = UIImagePickerController()
        p.sourceType = .camera
        p.delegate = context.coordinator
        return p
    }
    func updateUIViewController(_ vc: UIImagePickerController, context: Context) {}
    func makeCoordinator() -> Coordinator { Coordinator(done: done) }

    final class Coordinator: NSObject, UIImagePickerControllerDelegate, UINavigationControllerDelegate {
        let done: (UIImage?) -> Void
        init(done: @escaping (UIImage?) -> Void) { self.done = done }
        func imagePickerController(_ picker: UIImagePickerController, didFinishPickingMediaWithInfo info: [UIImagePickerController.InfoKey: Any]) {
            done(info[.originalImage] as? UIImage)
        }
        func imagePickerControllerDidCancel(_ picker: UIImagePickerController) { done(nil) }
    }
}
