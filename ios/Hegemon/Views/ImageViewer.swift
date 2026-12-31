import SwiftUI
import UIKit
import Photos

/// A message's pictures full screen: the thumbnail at once, the picture as sent when it comes
/// from the Mac. Pinch or double-tap to zoom, swipe between pictures, swipe down or up to close.
struct ImageViewer: View {
    let thumbs: [UIImage]
    @Binding var page: Int
    let load: (Int) async -> UIImage?
    /// Of a question: the ready answer a picture stands for, given right here.
    var reply: (label: (Int) -> String?, send: (String) -> Void)?
    @Environment(\.dismiss) private var dismiss
    /// The close button steps aside while the picture is being pulled down to close.
    @State private var pulling = false
    /// How far the picture is pushed up (negative). Down is the system's zoom transition's own
    /// gesture; it has none for up (the user asked, Dec 20).
    @State private var lift: CGFloat = 0
    @State private var saved: Set<Int> = []
    @State private var saving = false
    @State private var saveError: String?

    var body: some View {
        ZStack(alignment: .topTrailing) {
            Color.black.ignoresSafeArea()
            TabView(selection: $page) {
                ForEach(thumbs.indices, id: \.self) { n in
                    ViewerPage(thumb: thumbs[n], load: { await load(n) }, onPull: { p in
                        withAnimation(.easeOut(duration: 0.15)) { pulling = p }
                    }, onLift: { y in
                        lift = y
                    }, onLifted: { close in
                        // Back to the middle while the transition takes it to its thumbnail.
                        withAnimation(.spring(duration: 0.35, bounce: 0)) {
                            lift = 0
                            if !close { pulling = false }
                        }
                        if close { dismiss() }
                    })
                    .scaleEffect(1 + max(lift, -400) / 2000)
                    .offset(y: lift)
                    .tag(n)
                }
            }
            .tabViewStyle(.page(indexDisplayMode: thumbs.count > 1 ? .always : .never))
            .ignoresSafeArea()
            HStack(spacing: 12) {
                Button {
                    Task { await save() }
                } label: {
                    Group {
                        if saving {
                            ProgressView().tint(.white)
                        } else {
                            Image(systemName: saved.contains(page) ? "checkmark" : "square.and.arrow.down")
                                .font(.ui(15, .bold))
                                .foregroundStyle(saved.contains(page) ? Theme.accent : .white)
                                .offset(y: saved.contains(page) ? 0 : -1)
                        }
                    }
                    .modifier(GlassCircle())
                }
                .accessibilityIdentifier("viewer.save")
                Button {
                    dismiss()
                } label: {
                    Image(systemName: "xmark")
                        .font(.ui(15, .bold))
                        .foregroundStyle(.white)
                        .modifier(GlassCircle())
                }
                .accessibilityIdentifier("viewer.close")
            }
            .buttonStyle(.plain)
            .padding(.trailing, 16)
            .padding(.top, 6)
            .opacity(pulling ? 0 : 1)
        }
        .overlay(alignment: .bottom) {
            if let reply, let r = reply.label(page) {
                Button { Haptics.send(); reply.send(r) } label: { Text(r).padding(.horizontal, 26).frame(minWidth: 180) }
                    .buttonStyle(AmberButton())
                    .padding(.horizontal, 24).padding(.bottom, thumbs.count > 1 ? 44 : 16)
                    .opacity(pulling ? 0 : 1)
                    .accessibilityIdentifier("viewer.reply")
            }
        }
        .alert(tr("Couldn't save", "Не удалось сохранить"), isPresented: Binding(get: { saveError != nil }, set: { if !$0 { saveError = nil } })) {
            Button("OK", role: .cancel) {}
        } message: {
            Text(saveError ?? "")
        }
    }

    /// Saves the picture shown to the photo library, as sent: never the small one in its place.
    private func save() async {
        let n = page
        guard thumbs.indices.contains(n), !saving, !saved.contains(n) else { return }
        saving = true
        defer { saving = false }
        let status = await PHPhotoLibrary.requestAuthorization(for: .addOnly)
        guard status == .authorized || status == .limited else {
            saveError = tr("Lunokod can't add to your photos. Allow it in Settings › Privacy › Photos.", "Lunokod не может добавлять фото. Разрешите это в «Настройки › Конфиденциальность › Фото».")
            return
        }
        guard let image = await load(n) else {
            saveError = tr("The picture hasn't come whole. Try again when there's a connection.", "Картинка не загрузилась целиком. Попробуйте ещё раз, когда будет связь.")
            return
        }
        do {
            try await PHPhotoLibrary.shared().performChanges {
                PHAssetChangeRequest.creationRequestForAsset(from: image)
            }
            Haptics.tap()
            withAnimation(.easeOut(duration: 0.2)) { _ = saved.insert(n) }
        } catch {
            saveError = error.localizedDescription
        }
    }
}

/// Dark glass with a thin rim: it reads on light pictures as well as dark ones.
private struct GlassCircle: ViewModifier {
    func body(content: Content) -> some View {
        content
            .frame(width: 38, height: 38)
            .background(.ultraThinMaterial.opacity(0.9), in: Circle())
            .background(.black.opacity(0.45), in: Circle())
            .overlay(Circle().strokeBorder(.white.opacity(0.18)))
            .environment(\.colorScheme, .dark)
    }
}

private struct ViewerPage: View {
    let thumb: UIImage
    let load: () async -> UIImage?
    let onPull: (Bool) -> Void
    let onLift: (CGFloat) -> Void
    let onLifted: (Bool) -> Void
    @State private var full: UIImage?
    @State private var loading = true

    var body: some View {
        ZoomableImage(image: full ?? thumb, onPull: onPull, onLift: onLift, onLifted: onLifted)
            .ignoresSafeArea()
            .overlay(alignment: .bottom) {
                if loading {
                    ProgressView().tint(.white).padding(.bottom, 60)
                }
            }
            .task {
                full = await load()
                loading = false
            }
            .onDisappear { full = nil } // unpacked it's big: only what's looked at
    }
}

private struct ZoomableImage: UIViewRepresentable {
    let image: UIImage
    let onPull: (Bool) -> Void
    let onLift: (CGFloat) -> Void
    let onLifted: (Bool) -> Void

    func makeUIView(context: Context) -> ZoomView { ZoomView() }
    func updateUIView(_ view: ZoomView, context: Context) {
        view.onPull = onPull
        view.onLift = onLift
        view.onLifted = onLifted
        view.show(image)
    }
}

/// The picture fitted to the screen and centered; zoom goes up to 5x.
final class ZoomView: UIScrollView, UIScrollViewDelegate, UIGestureRecognizerDelegate {
    private let imageView = UIImageView()
    /// Told when a downward pull starts (true) and when it ends without closing (false). The
    /// system's zoom transition does the closing; this recognizer only watches alongside it.
    var onPull: (Bool) -> Void = { _ in }
    /// The picture is being pushed up: how far, then whether it was let go far or fast enough to close.
    var onLift: (CGFloat) -> Void = { _ in }
    var onLifted: (Bool) -> Void = { _ in }
    private lazy var lift = UIPanGestureRecognizer(target: self, action: #selector(lifted(_:)))
    private lazy var pull = UIPanGestureRecognizer(target: self, action: #selector(pulled(_:)))

    override init(frame: CGRect) {
        super.init(frame: frame)
        delegate = self
        minimumZoomScale = 1
        maximumZoomScale = 5
        showsVerticalScrollIndicator = false
        showsHorizontalScrollIndicator = false
        contentInsetAdjustmentBehavior = .never
        decelerationRate = .fast
        imageView.contentMode = .scaleAspectFit
        addSubview(imageView)
        let double = UITapGestureRecognizer(target: self, action: #selector(doubleTap(_:)))
        double.numberOfTapsRequired = 2
        addGestureRecognizer(double)
        pull.delegate = self
        pull.cancelsTouchesInView = false
        addGestureRecognizer(pull)
        lift.delegate = self
        lift.maximumNumberOfTouches = 1 // two fingers pinch
        addGestureRecognizer(lift)
    }

    required init?(coder: NSCoder) { fatalError() }

    func show(_ image: UIImage) {
        guard imageView.image !== image else { return }
        // The full picture replaces its thumbnail: the same shape, so the fit stays.
        imageView.image = image
        setNeedsLayout()
    }

    override func layoutSubviews() {
        super.layoutSubviews()
        guard zoomScale == 1, let image = imageView.image, image.size.width > 0, image.size.height > 0 else { return }
        let s = min(bounds.width / image.size.width, bounds.height / image.size.height)
        let fit = CGSize(width: image.size.width * s, height: image.size.height * s)
        if imageView.frame.size != fit {
            imageView.frame = CGRect(origin: .zero, size: fit)
            contentSize = fit
        }
        center()
    }

    private func center() {
        let x = max(0, (bounds.width - contentSize.width) / 2)
        let y = max(0, (bounds.height - contentSize.height) / 2)
        contentInset = UIEdgeInsets(top: y, left: x, bottom: y, right: x)
    }

    override func gestureRecognizerShouldBegin(_ g: UIGestureRecognizer) -> Bool {
        guard g === pull || g === lift, let pan = g as? UIPanGestureRecognizer else { return super.gestureRecognizerShouldBegin(g) }
        // Only a vertical drag on the picture as fitted: zoomed in, a drag pans the picture.
        let v = pan.velocity(in: nil)
        return zoomScale <= minimumZoomScale + 0.01 && (g === pull ? v.y > 0 : v.y < 0) && abs(v.y) > abs(v.x)
    }

    func gestureRecognizer(_ g: UIGestureRecognizer, shouldRecognizeSimultaneouslyWith other: UIGestureRecognizer) -> Bool {
        g === pull || other === pull
    }

    /// In the window's coordinates: the picture itself moves with the finger.
    @objc private func lifted(_ g: UIPanGestureRecognizer) {
        let y = min(0, g.translation(in: nil).y)
        switch g.state {
        case .began:
            onPull(true)
            onLift(y)
        case .changed:
            onLift(y)
        case .ended:
            let v = g.velocity(in: nil).y
            onLifted(v < 200 && (y < -120 || (y < -20 && v < -700))) // not when it was on its way back
        case .cancelled, .failed:
            onLifted(false)
        default:
            break
        }
    }

    @objc private func pulled(_ g: UIPanGestureRecognizer) {
        switch g.state {
        case .began:
            onPull(true)
        case .ended, .cancelled, .failed:
            // If the pull closed the viewer, it is gone by now; if not, the button comes back.
            DispatchQueue.main.asyncAfter(deadline: .now() + 0.45) { [weak self] in
                guard let self, self.window != nil else { return }
                self.onPull(false)
            }
        default:
            break
        }
    }

    func viewForZooming(in scrollView: UIScrollView) -> UIView? { imageView }
    func scrollViewDidZoom(_ scrollView: UIScrollView) { center() }

    @objc private func doubleTap(_ g: UITapGestureRecognizer) {
        if zoomScale > 1 {
            setZoomScale(1, animated: true)
        } else {
            let p = g.location(in: imageView)
            let w = bounds.width / 3, h = bounds.height / 3
            zoom(to: CGRect(x: p.x - w / 2, y: p.y - h / 2, width: w, height: h), animated: true)
        }
    }
}
