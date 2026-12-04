import SwiftUI
import UIKit

/// A message's pictures full screen: the thumbnail at once, the picture as sent when it comes
/// from the Mac. Pinch or double-tap to zoom, swipe between pictures, swipe down to close.
struct ImageViewer: View {
    let thumbs: [UIImage]
    @Binding var page: Int
    let load: (Int) async -> UIImage?
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        ZStack(alignment: .topTrailing) {
            Color.black.ignoresSafeArea()
            TabView(selection: $page) {
                ForEach(thumbs.indices, id: \.self) { n in
                    ViewerPage(thumb: thumbs[n], load: { await load(n) }).tag(n)
                }
            }
            .tabViewStyle(.page(indexDisplayMode: thumbs.count > 1 ? .always : .never))
            .ignoresSafeArea()
            Button {
                dismiss()
            } label: {
                // Dark glass with a thin rim: it reads on light pictures as well as dark ones.
                Image(systemName: "xmark")
                    .font(.ui(15, .bold))
                    .foregroundStyle(.white)
                    .frame(width: 38, height: 38)
                    .background(.ultraThinMaterial.opacity(0.9), in: Circle())
                    .background(.black.opacity(0.45), in: Circle())
                    .overlay(Circle().strokeBorder(.white.opacity(0.18)))
                    .environment(\.colorScheme, .dark)
            }
            .padding(.trailing, 16)
            .padding(.top, 6)
        }
    }
}

private struct ViewerPage: View {
    let thumb: UIImage
    let load: () async -> UIImage?
    @State private var full: UIImage?
    @State private var loading = true

    var body: some View {
        ZoomableImage(image: full ?? thumb)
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
    }
}

private struct ZoomableImage: UIViewRepresentable {
    let image: UIImage

    func makeUIView(context: Context) -> ZoomView { ZoomView() }
    func updateUIView(_ view: ZoomView, context: Context) { view.show(image) }
}

/// The picture fitted to the screen and centered; zoom goes up to 5x.
final class ZoomView: UIScrollView, UIScrollViewDelegate {
    private let imageView = UIImageView()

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
