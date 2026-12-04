import Photos
import SwiftUI
import UIKit

/// The plus button's panel: the latest photos from the library in a strip (tap to pick, the
/// numbers keep the order), and buttons for the camera, the whole library and files.
struct AttachSheet: View {
    enum Action { case add([UIImage]), library, files, camera }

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
                Text("Attach").font(.ui(20, .semibold)).foregroundStyle(Theme.text)
                Spacer()
                if room < 4 {
                    Text("Up to \(room) more").font(.ui(13.5)).foregroundStyle(Theme.faint)
                }
            }
            .padding(.horizontal, 22)

            strip

            VStack(spacing: 10) {
                if picked.isEmpty {
                    HStack(spacing: 10) {
                        action("Files", icon: "doc") { act(.files) }
                            .accessibilityIdentifier("attach.files")
                        action("Photos", icon: "photo.on.rectangle") { act(.library) }
                            .accessibilityIdentifier("attach.library")
                        if UIImagePickerController.isSourceTypeAvailable(.camera) {
                            action("Camera", icon: "camera") { act(.camera) }
                                .accessibilityIdentifier("attach.camera")
                        }
                    }
                } else {
                    Button(action: add) {
                        HStack(spacing: 8) {
                            if adding { ProgressView().tint(Theme.ground) }
                            Text(picked.count == 1 ? "Add 1 photo" : "Add \(picked.count) photos")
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
                placeholder("No photos yet", icon: "photo", button: nil)
            } else {
                ScrollView(.horizontal, showsIndicators: false) {
                    LazyHStack(spacing: 6) {
                        ForEach(assets, id: \.localIdentifier) { a in
                            PhotoTile(asset: a, size: Self.tile, number: picked.firstIndex(of: a.localIdentifier).map { $0 + 1 },
                                      full: picked.count >= room) { toggle(a) }
                                // Press and hold: the whole picture, no menu; tapping it picks it.
                                .overlay(PeekArea(preview: { PhotoPreview(asset: a) }, tap: { toggle(a) },
                                                  commit: { if !picked.contains(a.localIdentifier) { toggle(a) } }))
                        }
                    }
                    .padding(.horizontal, 22)
                }
                .frame(height: Self.tile)
                .accessibilityIdentifier("attach.strip")
            }
        case .notDetermined:
            placeholder("Your latest photos show here", icon: "photo.stack", button: ("Show", { Task { await ask() } }))
        default:
            placeholder("Tower can't see your photos", icon: "eye.slash",
                        button: ("Settings", { if let u = URL(string: UIApplication.openSettingsURLString) { UIApplication.shared.open(u) } }))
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
                Image(systemName: icon).font(.ui(19)).foregroundStyle(Theme.violet)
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

    static func thumbs(_ a: PHAsset, _ target: CGSize, _ o: PHImageRequestOptions) -> AsyncStream<UIImage> {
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

/// Press and hold a photo in the strip: the whole picture, as big as the screen allows.
private struct PhotoPreview: View {
    let asset: PHAsset
    @State private var image: UIImage?

    var body: some View {
        let screen = UIScreen.main.bounds.size
        let w = CGFloat(max(1, asset.pixelWidth)), h = CGFloat(max(1, asset.pixelHeight))
        // Fit the screen, leaving room for the menu under it.
        let scale = min(screen.width / w, screen.height * 0.62 / h)
        let size = CGSize(width: (w * scale).rounded(), height: (h * scale).rounded())
        ZStack {
            Theme.raised
            if let image { Image(uiImage: image).resizable().scaledToFill() }
        }
        .frame(width: size.width, height: size.height)
        .clipped()
        .task {
            let o = PHImageRequestOptions()
            o.deliveryMode = .opportunistic
            o.isNetworkAccessAllowed = true
            let px = CGSize(width: size.width * UIScreen.main.scale, height: size.height * UIScreen.main.scale)
            for await img in PhotoTile.thumbs(asset, px, o) { image = img }
        }
    }
}

/// Taps, and a press-and-hold that shows `preview` the system way but without a menu under it
/// (a SwiftUI context menu always has one). Tapping the preview calls `commit`.
private struct PeekArea<P: View>: UIViewRepresentable {
    let preview: () -> P
    let tap: () -> Void
    let commit: () -> Void

    func makeUIView(context: Context) -> UIView {
        let v = UIView()
        v.backgroundColor = .clear
        v.addInteraction(UIContextMenuInteraction(delegate: context.coordinator))
        v.addGestureRecognizer(UITapGestureRecognizer(target: context.coordinator, action: #selector(Coordinator.tapped)))
        return v
    }
    func updateUIView(_ v: UIView, context: Context) { context.coordinator.peek = self }
    func makeCoordinator() -> Coordinator { Coordinator(self) }

    final class Coordinator: NSObject, UIContextMenuInteractionDelegate {
        var peek: PeekArea
        init(_ p: PeekArea) { peek = p }
        @objc func tapped() { peek.tap() }

        func contextMenuInteraction(_ i: UIContextMenuInteraction, configurationForMenuAtLocation _: CGPoint) -> UIContextMenuConfiguration? {
            let content = peek.preview
            return UIContextMenuConfiguration(identifier: nil, previewProvider: {
                let host = UIHostingController(rootView: content())
                host.view.backgroundColor = .clear
                host.preferredContentSize = host.sizeThatFits(in: UIScreen.main.bounds.size)
                return host
            }, actionProvider: nil)
        }
        func contextMenuInteraction(_ i: UIContextMenuInteraction, previewForHighlightingMenuWithConfiguration _: UIContextMenuConfiguration) -> UITargetedPreview? {
            guard let v = i.view else { return nil }
            let p = UIPreviewParameters()
            p.visiblePath = UIBezierPath(roundedRect: v.bounds, cornerRadius: 14)
            p.backgroundColor = .clear
            return UITargetedPreview(view: v, parameters: p)
        }
        func contextMenuInteraction(_ i: UIContextMenuInteraction, willPerformPreviewActionForMenuWith _: UIContextMenuConfiguration, animator: UIContextMenuInteractionCommitAnimating) {
            animator.preferredCommitStyle = .dismiss
            let commit = peek.commit
            animator.addCompletion { commit() }
        }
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
