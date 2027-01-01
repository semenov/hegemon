import PhotosUI
import SwiftUI
import UniformTypeIdentifiers

// The composer's plus, and what's attached: pictures, files, secrets.

extension Composer {
    var enclosed: Enclosed {
        get { Enclosed(images: images, files: files, secrets: secrets) }
        nonmutating set { (images, files, secrets) = (newValue.images, newValue.files, newValue.secrets) }
    }

    /// To see it change without comparing the files themselves.
    var enclosedIDs: [UUID] { images.map(\.id) + files.map(\.id) + secrets.map(\.id) }

    var room: Int { max(0, 4 - images.count) }

    /// A picture in the composer: a 64 pt square on the phone; on the Mac, which draws the app
    /// at 77%, 64 pt was too small to see what was picked (the user said), so it's 132 pt
    /// high and keeps its shape (a little cropped past 2:1).
    func thumbSize(_ img: UIImage) -> CGSize {
        #if targetEnvironment(macCatalyst)
        let h: CGFloat = 132
        let aspect = img.size.height > 0 ? img.size.width / img.size.height : 1
        return CGSize(width: (h * min(max(aspect, 0.5), 2)).rounded(), height: h)
        #else
        return CGSize(width: 64, height: 64)
        #endif
    }

    /// Opens the attach panel (latest photos, camera, library, files). The panel and the
    /// pickers hang off the whole composer (see `picking`). On the Mac: the file picker right
    /// away (the user asked; pictures from it go in as pictures, see `addFiles`).
    var plusButton: some View {
        Button {
            Haptics.tap()
            #if targetEnvironment(macCatalyst)
            importing = true
            #else
            attaching = true
            #endif
        } label: {
            Image(systemName: "plus")
                .font(.ui(small ? 17 : 20, .semibold))
                .foregroundStyle(Theme.muted)
                .frame(width: side, height: side)
                .background(Theme.raised, in: Circle())
        }
        .accessibilityIdentifier("composer.plus" + idSuffix)
        #if targetEnvironment(macCatalyst)
        // The plus opens the file picker right away here: a secret is on its right click.
        .contextMenu {
            Button(tr("Files…", "Файлы…"), systemImage: "doc") { importing = true }
            Button(tr("Secret…", "Секрет…"), systemImage: "key") { addingSecret = true }
        }
        #endif
    }

    func secretChip(_ s: SecretAttachment) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Image(systemName: "key.fill").font(.ui(13)).foregroundStyle(Theme.accent).frame(height: 18) // a tall symbol
            Spacer(minLength: 0)
            Text(tr("Secret", "Секрет")).font(.ui(12.5, .medium)).foregroundStyle(Theme.text)
            // Enough to notice that the wrong thing was pasted.
            Text(s.shared ? tr("For all projects", "Для всех проектов") : tr(s.value.count == 1 ? "1 character" : "\(s.value.count) characters", many(s.value.count, "символ", "символа", "символов")))
                .font(.ui(11)).foregroundStyle(Theme.muted).lineLimit(1).minimumScaleFactor(0.75)
        }
        .padding(8)
        .frame(width: 120, height: 64, alignment: .topLeading)
        .background(Theme.raised, in: RoundedRectangle(cornerRadius: 18, style: .continuous))
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("composer.secret")
    }

    func fileChip(_ f: FileAttachment) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Image(systemName: "doc.fill").font(.ui(16)).foregroundStyle(Theme.violet)
            Spacer(minLength: 0)
            Text(f.name).font(.ui(12.5, .medium)).foregroundStyle(Theme.text)
                .lineLimit(2).truncationMode(.middle)
            Text(f.ref.sizeText).font(.ui(11)).foregroundStyle(Theme.muted)
        }
        .padding(8)
        .frame(width: 120, height: 64, alignment: .topLeading)
        .background(Theme.raised, in: RoundedRectangle(cornerRadius: 18, style: .continuous))
    }

    func addFiles(_ urls: [URL]) {
        var added: [FileAttachment] = []
        var pictures: [Attachment] = []
        var tooBig: [String] = []
        var folders: [String] = []
        for url in urls {
            let scoped = url.startAccessingSecurityScopedResource()
            defer { if scoped { url.stopAccessingSecurityScopedResource() } }
            var folder: ObjCBool = false
            if FileManager.default.fileExists(atPath: url.path, isDirectory: &folder), folder.boolValue { folders.append(url.lastPathComponent); continue }
            // The Mac has no photo panel, and what's dropped comes so too: pictures picked as files are sent as pictures.
            if UIDevice.current.userInterfaceIdiom == .pad, (UTType(filenameExtension: url.pathExtension)?.conforms(to: .image) ?? false),
               images.count + pictures.count < 4,
               let img = UIImage(contentsOfFile: url.path), let a = Attachment(image: img) {
                pictures.append(a)
                continue
            }
            let size = (try? url.resourceValues(forKeys: [.fileSizeKey]))?.fileSize ?? 0
            if size > FileAttachment.maxSize { tooBig.append(url.lastPathComponent); continue }
            if let data = try? Data(contentsOf: url) {
                added.append(FileAttachment(name: url.lastPathComponent, data: data))
            }
        }
        withAnimation(.snappy) { files += added; images += pictures }
        if !folders.isEmpty {
            fileError = tr("A folder can't be attached, only files: ", "Папку прикрепить нельзя, только файлы: ") + folders.joined(separator: ", ")
        }
        if !tooBig.isEmpty {
            fileError = tr("Files up to \(FileAttachment.maxSize >> 20) MB: ", "Файлы до \(FileAttachment.maxSize >> 20) МБ: ") + tooBig.joined(separator: ", ")
        }
    }

    static func someAdded(_ n: Int, _ of: Int) -> String {
        tr("Up to 4 pictures in a message: \(n) of \(of) added.", "В сообщении до 4 картинок: добавлено \(n) из \(of).")
    }

    func load() {
        let items = picks
        Task {
            var out: [Attachment] = []
            for p in items {
                if let d = try? await p.loadTransferable(type: Data.self), let ui = UIImage(data: d), let a = Attachment(image: ui) {
                    out.append(a)
                }
            }
            guard !out.isEmpty else { return }
            withAnimation(.snappy) { images += out.prefix(room) }
            picks = []
        }
    }
}
