import SwiftUI

// The pictures of a question (hgm-xnf3jq; the user, Dec 31: "questions about the icon came to me just now, and there were no pictures in them"): one that
// stands for a ready answer is over that answer's button, so that one chooses by looking; what belongs to the whole question is between it and the
// buttons. A tap opens it large, and there the answer can be given too.

private let corner = RoundedRectangle(cornerRadius: 14, style: .continuous)

/// Loads them, again once the computer is back.
private struct Loads: ViewModifier {
    let list: [QuestionPicture]
    let entry: String
    let shots: QuestionShots
    var whole = false
    @Environment(AppStore.self) private var store

    private struct Key: Equatable { let ids: [String], online: Bool }

    func body(content: Content) -> some View {
        content.task(id: Key(ids: list.map(\.id), online: store.connection == .online)) { await shots.load(list, of: entry, store, whole: whole) }
    }
}

/// One of them in its place, whole or its top.
private struct Shot: View {
    let picture: QuestionPicture
    let shots: QuestionShots
    var mode = ContentMode.fit

    var body: some View {
        if let s = shots.got[picture.id] {
            Image(uiImage: s.small).resizable().aspectRatio(contentMode: mode)
        } else if shots.failed.contains(picture.id) {
            VStack(spacing: 6) {
                Image(systemName: "photo.badge.exclamationmark").font(.ui(17))
                if let a = picture.alt, !a.isEmpty { Text(a).font(.ui(12)).lineLimit(2) }
            }
            .foregroundStyle(Theme.muted).padding(8).frame(maxWidth: .infinity, maxHeight: .infinity)
        } else {
            ProgressView().tint(Theme.muted).frame(maxWidth: .infinity, maxHeight: .infinity)
        }
    }
}

/// Opens them large, from one to another; with `choose` the answer each stands for can be given there.
private struct Opens: ViewModifier {
    let list: [QuestionPicture]
    let entry: String
    let shots: QuestionShots
    @Binding var viewing: Bool
    @Binding var page: Int
    let ns: Namespace.ID
    var choose: ((String) -> Void)?
    @Environment(AppStore.self) private var store

    func body(content: Content) -> some View {
        content.fullScreenCover(isPresented: $viewing) {
            ImageViewer(thumbs: list.map { shots.got[$0.id]?.small ?? Self.blank($0.size) }, page: $page, load: { n in
                if let s = shots.got[list[n].id] { return await s.whole() }
                return await (try? store.sharpPicture(list[n], of: entry))?.whole()
            }, reply: choose.map { choose in
                (label: { list.indices.contains($0) ? list[$0].reply : nil }, send: { r in
                    viewing = false
                    Task { // the page it's on may go too: one after the other
                        try? await Task.sleep(for: .milliseconds(450))
                        choose(r)
                    }
                })
            })
            .navigationTransition(.zoom(sourceID: page, in: ns))
        }
    }

    /// In the shape of one that hasn't come.
    private static func blank(_ s: CGSize) -> UIImage {
        let k = 60 / max(s.width, s.height)
        return UIGraphicsImageRenderer(size: CGSize(width: max(1, s.width * k), height: max(1, s.height * k))).image { c in
            UIColor(Theme.raised).setFill()
            c.fill(CGRect(origin: .zero, size: s))
        }
    }
}

/// The ready answers of a question, those with a picture under it. Without any it's `Replies`.
struct PictureReplies: View {
    let entry: String
    let pictures: [QuestionPicture]
    let replies: [String]
    var on = true
    let send: (String) -> Void
    @State private var shots = QuestionShots()
    @State private var viewing = false
    @State private var page = 0
    @Namespace private var ns

    private struct Row: Identifiable { let id: Int, of: [Int] }
    private var shown: [QuestionPicture] { replies.compactMap { r in pictures.first { $0.reply == r } } }

    var body: some View {
        let own = shown, plain = replies.filter { r in !own.contains { $0.reply == r } }
        if own.isEmpty { Replies(replies: replies, on: on, send: send) } else {
            VStack(spacing: 14) {
                // As high for its width as the highest of them, within reason.
                let shape = 1 / min(own.count > 3 ? 1.5 : 2.2, max(0.45, own.map { $0.size.height / $0.size.width }.max() ?? 1))
                if own.count == 3, shape < 1.7, own.contains(where: { $0.name.count > 14 }) {
                    ForEach(own.indices, id: \.self) { beside(own[$0], $0, shape) }
                } else {
                    let columns = shape > 1.7 || own.count == 1 ? 1 : own.count == 3 ? 3 : 2
                    Grid(horizontalSpacing: 10, verticalSpacing: 14) {
                        ForEach(rows(own.count, columns)) { row in
                            GridRow { ForEach(row.of, id: \.self) { over(own[$0], $0, shape) } }
                        }
                    }
                    .frame(maxWidth: 640)
                }
                if !plain.isEmpty { Replies(replies: plain, on: on, send: send) }
            }
            .modifier(Loads(list: own, entry: entry, shots: shots))
            .modifier(Opens(list: own, entry: entry, shots: shots, viewing: $viewing, page: $page, ns: ns, choose: on ? send : nil))
        }
    }

    private func rows(_ n: Int, _ k: Int) -> [Row] { stride(from: 0, to: n, by: k).map { a in Row(id: a, of: Array(a..<min(a + k, n))) } }

    private func over(_ p: QuestionPicture, _ n: Int, _ shape: CGFloat) -> some View {
        VStack(spacing: 8) {
            cell(p, n, shape)
            button(p)
        }
    }

    /// Three with long names: side by side their words would stand in a column.
    private func beside(_ p: QuestionPicture, _ n: Int, _ shape: CGFloat) -> some View {
        HStack(spacing: 12) {
            cell(p, n, shape).frame(width: shape < 0.6 ? 104 : 124)
            button(p).fixedSize(horizontal: false, vertical: true)
        }
    }

    private func cell(_ p: QuestionPicture, _ n: Int, _ shape: CGFloat) -> some View {
        Button {
            Haptics.tap()
            page = n
            viewing = true
        } label: {
            Color.clear.aspectRatio(shape, contentMode: .fit)
                .overlay { Shot(picture: p, shots: shots) }
                .background(Theme.codeBg)
                .clipShape(corner)
                .overlay(corner.strokeBorder(Theme.line))
                .contentShape(corner)
        }
        .buttonStyle(.plain)
        .matchedTransitionSource(id: n, in: ns) { $0.clipShape(corner) }
        .accessibilityLabel(p.name)
        .accessibilityAddTraits(.isImage)
        .accessibilityIdentifier("question.picture")
    }

    private func button(_ p: QuestionPicture) -> some View {
        let r = p.reply ?? ""
        return Button { Haptics.send(); send(r) } label: { CardReply(text: r, on: on) }
            .buttonStyle(.plain)
            .allowsHitTesting(on)
            .accessibilityRemoveTraits(on ? [] : .isButton)
            .accessibilityIdentifier("reply.\(r)")
    }
}

/// What belongs to the whole question: one as wide as the text, a long sheet its top; several side by side.
struct SharedPictures: View {
    let entry: String
    let list: [QuestionPicture]
    @State private var shots = QuestionShots()
    @State private var viewing = false
    @State private var page = 0
    @Namespace private var ns

    var body: some View {
        if !list.isEmpty {
            Group {
                if list.count == 1 { one(list[0]) } else {
                    ScrollView(.horizontal, showsIndicators: false) {
                        HStack(spacing: 8) {
                            ForEach(list.indices, id: \.self) { n in
                                let s = list[n].size
                                opens(n) { Shot(picture: list[n], shots: shots, mode: .fill).frame(width: min(max(200 * s.width / s.height, 90), 300), height: 200, alignment: .top) }
                            }
                        }
                    }
                }
            }
            .modifier(Loads(list: list, entry: entry, shots: shots, whole: list.count == 1))
            .modifier(Opens(list: list, entry: entry, shots: shots, viewing: $viewing, page: $page, ns: ns))
        }
    }

    @ViewBuilder private func one(_ p: QuestionPicture) -> some View {
        let s = p.size, wide = s.width / s.height
        if wide < 0.4 { // a sheet: fitted into the height nothing in it could be read
            opens(0) {
                Color.clear.aspectRatio(0.8, contentMode: .fit)
                    .overlay(alignment: .top) { Shot(picture: p, shots: shots).aspectRatio(shots.got[p.id] == nil ? 0.8 : wide, contentMode: .fill) }
                    .overlay(alignment: .bottom) {
                        LinearGradient(colors: [.clear, Theme.codeBg.opacity(0.9)], startPoint: .top, endPoint: .bottom).frame(height: 90)
                            .overlay(alignment: .bottom) {
                                Label(tr("Show all", "Показать целиком"), systemImage: "arrow.up.left.and.arrow.down.right")
                                    .font(.ui(13.5, .medium)).foregroundStyle(Theme.text)
                                    .padding(.horizontal, 12).padding(.vertical, 7)
                                    .background(Theme.raised, in: Capsule())
                                    .padding(.bottom, 10)
                            }
                    }
            }
            .frame(maxWidth: 460)
            .frame(maxWidth: .infinity, alignment: .leading)
        } else {
            opens(0) { Color.clear.aspectRatio(wide, contentMode: .fit).overlay { Shot(picture: p, shots: shots) } }
                .frame(maxWidth: s.width, maxHeight: 440, alignment: .leading)
                .frame(maxWidth: .infinity, alignment: .leading)
        }
    }

    private func opens<V: View>(_ n: Int, @ViewBuilder _ content: () -> V) -> some View {
        let v = content()
        return Button {
            Haptics.tap()
            page = n
            viewing = true
        } label: {
            v.background(Theme.codeBg).clipShape(corner).overlay(corner.strokeBorder(Theme.line)).contentShape(corner)
        }
        .buttonStyle(.plain)
        .matchedTransitionSource(id: n, in: ns) { $0.clipShape(corner) }
        .accessibilityLabel(list[n].name)
        .accessibilityAddTraits(.isImage)
        .accessibilityIdentifier("question.picture")
    }
}

/// In a list: small, only to be seen. The row opens the question.
struct PictureThumbs: View {
    let entry: String
    let list: [QuestionPicture]
    var height: CGFloat = 84
    @State private var shots = QuestionShots()
    private static let most = 4
    private static let shape = RoundedRectangle(cornerRadius: 10, style: .continuous)

    var body: some View {
        if !list.isEmpty {
            let some = Array(list.prefix(Self.most))
            HStack(spacing: 8) {
                ForEach(some.indices, id: \.self) { n in
                    let p = some[n], w = height * p.size.width / p.size.height
                    Color.clear.frame(minWidth: 40, idealWidth: min(max(w, 60), 200), maxWidth: min(max(w, 60), 200)).frame(height: height)
                        .overlay(alignment: .top) { Shot(picture: p, shots: shots, mode: .fill) }
                        .background(Theme.codeBg)
                        .clipShape(Self.shape)
                        .overlay(Self.shape.strokeBorder(Theme.line))
                }
                if list.count > some.count { Text("+\(list.count - some.count)").font(.ui(13.5, .medium)).foregroundStyle(Theme.muted) }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .modifier(Loads(list: some, entry: entry, shots: shots))
            .allowsHitTesting(false)
            .accessibilityHidden(true)
        }
    }
}
