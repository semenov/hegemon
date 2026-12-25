import SwiftUI

/// A folder that's on the computer already becomes a project (docs/places.md; the user picked these screens from tools/places-drafts).
/// On the Mac whose own server it is: the system's window. Anywhere else: the computer's folders, gone through from here.
extension View {
    /// `moved`: that project's folder isn't where it was, the one picked is where it lies now.
    func connectFolder(_ shown: Binding<Bool>, _ store: AppStore, moved: String? = nil, done: @escaping (Connected) -> Void) -> some View {
        modifier(ConnectFolderHere(shown: shown, store: store, moved: moved, done: done))
    }
}

/// The computer on the screen is the very Mac the app runs on.
@MainActor enum ThisMacIs {
    static func on(_ store: AppStore) -> Bool {
        #if targetEnvironment(macCatalyst)
        ThisMac.id != nil && ThisMac.id == store.mac?.id
        #else
        false
        #endif
    }
}

private struct ConnectFolderHere: ViewModifier {
    @Binding var shown: Bool
    let store: AppStore
    let moved: String?
    let done: (Connected) -> Void
    @State private var work = FolderWork()
    @State private var near: Connected?

    private var here: Bool { ThisMacIs.on(store) }

    func body(content: Content) -> some View {
        content
            .sheet(isPresented: Binding(get: { shown && !here }, set: { shown = $0 })) {
                ConnectFolder(moved: moved) { c in shown = false; done(c) }.environment(store)
            }
            #if targetEnvironment(macCatalyst)
            .fileImporter(isPresented: Binding(get: { shown && here }, set: { shown = $0 }), allowedContentTypes: [.folder]) { r in
                guard case .success(let url) = r else { return }
                work.start(url.path) { asking in
                    let c = try await store.connect(url.path, moved: moved, asking: asking)
                    if c.inside != nil || c.holds?.isEmpty == false { near = c } else { done(c) }
                }
            }
            .fileDialogDefaultDirectory(URL(fileURLWithPath: NSHomeDirectory()))
            .folderWork(work)
            .alert(tr("Connected", "Папка подключена"), isPresented: Binding(get: { near != nil }, set: { if !$0 { near = nil } }), presenting: near) { c in
                Button("OK") { done(c) }
            } message: { c in
                Text(FolderWork.nearWord(inside: c.inside, holds: c.holds) ?? "")
            }
            #endif
    }
}

/// One thing done with a folder at a time. Before one that macOS guards it says so and waits for a yes; then for the answer at the computer.
@MainActor @Observable
final class FolderWork {
    struct Guarded: Identifiable {
        let path: String
        let go: () -> Void
        var id: String { path }
        var name: String { (path as NSString).lastPathComponent }
    }
    fileprivate(set) var panel: Guarded?
    /// macOS's question is on the computer's screen.
    private(set) var asking = false
    private(set) var busy: String?
    var error: String?
    @ObservationIgnored private var task: Task<Void, Never>?

    func warn(_ path: String, then go: @escaping () -> Void) { panel = Guarded(path: path, go: go) }

    func start(_ path: String, _ run: @escaping (_ asking: @escaping () -> Void) async throws -> Void) {
        task?.cancel()
        busy = path
        task = Task {
            do {
                try await run {
                    guard !Task.isCancelled else { return }
                    self.asking = true
                    if self.panel == nil { self.panel = Guarded(path: path, go: {}) }
                }
                if !Task.isCancelled { over() }
            } catch {
                guard !Task.isCancelled else { return } // the next one's by now
                let closing = panel != nil
                over()
                if closing { try? await Task.sleep(for: .seconds(0.5)) } // an alert isn't shown over a sheet on its way out
                self.error = error.localizedDescription
            }
        }
    }

    func cancel() { task?.cancel(); over() }
    private func over() { panel = nil; asking = false; busy = nil }

    static func nearWord(inside: String?, holds: [String]?) -> String? {
        if let p = inside {
            return tr("It's inside the project \(p): the two chats may change the same files.", "Папка внутри проекта «\(p)»: два чата смогут менять одни и те же файлы.")
        }
        guard let h = holds, let p = h.first else { return nil }
        return h.count == 1 ? tr("The project \(p) is inside: the two chats may change the same files.", "Внутри лежит проект «\(p)»: два чата смогут менять одни и те же файлы.")
            : tr("\(h.count) projects are inside: their chats and this one may change the same files.", "Внутри \(many(h.count, "проект", "проекта", "проектов")): их чаты и этот смогут менять одни и те же файлы.")
    }
}

private extension View {
    func folderWork(_ work: FolderWork) -> some View {
        sheet(item: Binding(get: { work.panel }, set: { if $0 == nil { work.cancel() } })) { GuardedPanel(folder: $0, work: work) }
            .alert(tr("Couldn't do that", "Не получилось"), isPresented: Binding(get: { work.error != nil }, set: { if !$0 { work.error = nil } })) {
                Button("OK") {}
            } message: { Text(work.error ?? "") }
    }
}

/// "Go to the computer": before a folder macOS guards, and while its question waits there.
private struct GuardedPanel: View {
    let folder: FolderWork.Guarded
    let work: FolderWork
    @State private var height: CGFloat = 300

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text(work.asking ? tr("Waiting for the answer", "Жду ответа") : tr("Go to the computer", "Подойдите к компьютеру")).font(.ui(21, .bold)).foregroundStyle(Theme.text)
            Text(work.asking ? tr("macOS is asking on the computer's screen whether hegemon may open \(folder.name). Press Allow there.",
                                  "На экране компьютера macOS спрашивает, пустить ли hegemon в папку \(folder.name). Нажмите там «Разрешить».")
                 : tr("macOS guards the folder \(folder.name). It will ask on the computer's screen whether to let hegemon in. Until somebody presses Allow there, the folder won't open.",
                      "Папку \(folder.name) охраняет macOS. Она спросит на экране компьютера, пустить ли туда hegemon. Пока там не нажмут «Разрешить», папка не откроется."))
                .font(.ui(16)).foregroundStyle(Theme.muted).lineSpacing(2).fixedSize(horizontal: false, vertical: true)
            Group {
                if work.asking || work.busy != nil {
                    ProgressView().tint(Theme.accent).frame(maxWidth: .infinity).frame(height: 48)
                } else {
                    Button { Haptics.tap(); folder.go() } label: { Text(tr("Open \(folder.name)", "Открыть \(folder.name)")).lineLimit(1).padding(.horizontal, 12).frame(maxWidth: .infinity) }
                        .buttonStyle(AmberButton())
                        .accessibilityIdentifier("guarded.open")
                }
            }
            .padding(.top, 8)
            Button { work.cancel() } label: {
                Text(tr("Cancel", "Отмена")).font(.ui(16, .medium)).foregroundStyle(Theme.muted).frame(maxWidth: .infinity).frame(height: 40).contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("guarded.cancel")
        }
        .padding(.horizontal, 24).padding(.top, 30).padding(.bottom, 10)
        #if targetEnvironment(macCatalyst)
        .padding(.bottom, 8)
        .frame(width: 520).fixedSize(horizontal: false, vertical: true)
        .presentationSizing(.fitted) // else a page's height, mostly empty
        #else
        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
        .frame(maxHeight: .infinity, alignment: .top)
        #endif
        .presentationDetents([.height(height)])
        .presentationDragIndicator(.visible)
        .presentationBackground(Theme.surface)
        .presentationCornerRadius(28)
    }
}

/// The computer's folders: a tap opens one, the button below connects the open one.
struct ConnectFolder: View {
    var moved: String?
    let done: (Connected) -> Void
    @Environment(AppStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    @State private var work = FolderWork()
    @State private var found: [Place] = []
    @State private var home: FolderList?
    @State private var failed: String?
    @State private var tries = 0
    @State private var stack: [Page] = []

    private struct Page: Equatable {
        let list: FolderList
        /// The person has agreed to macOS's question: what's below is opened without another.
        let open: Bool
    }

    var body: some View {
        VStack(spacing: 0) {
            header
            ScrollView {
                VStack(alignment: .leading, spacing: 10) {
                    if let p = stack.last { inside(p) } else { start }
                }
                .padding(.horizontal, 16).padding(.top, 8).padding(.bottom, 24)
                .readable(620)
            }
            .id(stack.last?.list.path ?? "") // each folder from its top
            .scrollBounceBehavior(.basedOnSize)
        }
        .safeAreaInset(edge: .bottom, spacing: 0) { if let l = stack.last?.list { footer(l) } }
        .background(Theme.ground)
        .presentationBackground(Theme.ground)
        .presentationCornerRadius(28)
        .folderWork(work)
        .task(id: tries) {
            failed = nil
            do { home = try await store.folders("~") } catch { failed = error.localizedDescription }
        }
        .task { if moved == nil { found = (try? await store.places()) ?? [] } }
        .onDisappear { work.cancel() }
    }

    private var header: some View {
        HStack(spacing: 13) {
            Button {
                Haptics.tap()
                if stack.isEmpty { dismiss() } else { withAnimation(.snappy) { _ = stack.removeLast() } }
            } label: {
                Image(systemName: stack.isEmpty ? "xmark" : "chevron.left").font(.ui(15, .semibold)).foregroundStyle(Theme.text)
                    .frame(width: 42, height: 42).background(Theme.raised, in: Circle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(stack.isEmpty ? tr("Close", "Закрыть") : tr("Back", "Назад"))
            .accessibilityIdentifier("folders.back")
            VStack(alignment: .leading, spacing: 2) {
                Text(stack.last?.list.name ?? moved.map { tr("Where is “\($0)” now?", "Где теперь «\($0)»?") } ?? tr("Connect a folder", "Подключить папку"))
                    .font(.ui(19, .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                    .accessibilityIdentifier("folders.title")
                Text(stack.last?.list.path ?? store.mac?.name ?? "").font(.ui(14)).foregroundStyle(Theme.muted).lineLimit(1).truncationMode(.middle)
            }
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 16).padding(.top, 18).padding(.bottom, 10)
        .readable(620)
    }

    @ViewBuilder private var start: some View {
        if !found.isEmpty {
            title(tr("You worked with agents here", "Здесь вы уже работали с агентами"))
            card(Array(found.prefix(6))) { p in
                row(p.name, [p.path, p.by].filter { !$0.isEmpty }.joined(separator: " · "), Theme.violet, path: p.path, guarded: p.guarded == true) { open(p.path, guarded: p.guarded == true) }
            }
            .padding(.bottom, 10)
        }
        if let home {
            title(tr("Folders on the computer", "Папки на компьютере"))
            entries(home, open: false)
            Button { open("/", guarded: false) } label: {
                HStack(spacing: 8) {
                    Text(tr("Elsewhere on the disk", "В другом месте на диске"))
                    if work.busy == "/" { ProgressView().controlSize(.small).tint(Theme.muted) }
                }
                .font(.ui(15, .medium)).foregroundStyle(Theme.violet).padding(.horizontal, 6).frame(minHeight: 44).contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("folders.disk")
        } else if let failed {
            Text(failed).font(.ui(15)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true).padding(.top, 20)
            Button { tries += 1 } label: { Text(tr("Try again", "Попробовать снова")).padding(.horizontal, 18) }.buttonStyle(QuietButton())
        } else {
            ProgressView().tint(Theme.accent).frame(maxWidth: .infinity).padding(.top, 60)
        }
    }

    @ViewBuilder private func inside(_ p: Page) -> some View {
        if p.list.folders.isEmpty {
            Text(tr("No folders inside", "Папок внутри нет")).font(.ui(15.5)).foregroundStyle(Theme.muted).frame(maxWidth: .infinity).padding(.top, 60)
        } else {
            entries(p.list, open: p.open)
        }
    }

    @ViewBuilder private func entries(_ l: FolderList, open agreed: Bool) -> some View {
        card(l.folders) { f in
            let note = f.project != nil ? tr("already on the list", "уже в списке") : f.root == true ? tr("all in it are on the list already", "все папки в ней уже в списке") : f.git == true ? "git" : ""
            row(f.name, note, f.project != nil ? Theme.faint : Theme.link, path: f.path, guarded: f.guarded == true) { open(f.path, guarded: f.guarded == true, agreed: agreed) }
        }
        if let n = l.more, n > 0 {
            Text(tr("\(n) more not shown", "Ещё \(n) не показано")).font(.ui(14)).foregroundStyle(Theme.muted).padding(.horizontal, 6)
        }
    }

    private func title(_ s: String) -> some View {
        Text(s).font(.ui(15)).foregroundStyle(Theme.muted).padding(.horizontal, 6)
    }

    private func card<T: Identifiable, V: View>(_ all: [T], @ViewBuilder _ row: @escaping (T) -> V) -> some View {
        LazyVStack(spacing: 0) {
            ForEach(all) { x in
                if x.id != all.first?.id { Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 54) }
                row(x)
            }
        }
        .background(Theme.surface, in: .rect(cornerRadius: 18, style: .continuous))
    }

    private func row(_ name: String, _ note: String, _ color: Color, path: String, guarded: Bool, _ act: @escaping () -> Void) -> some View {
        Button { Haptics.tap(); act() } label: {
            HStack(spacing: 14) {
                Image(systemName: "folder").font(.ui(18)).foregroundStyle(color).frame(width: 26)
                VStack(alignment: .leading, spacing: 2) {
                    Text(name).font(.ui(17, .medium)).foregroundStyle(Theme.text).lineLimit(1)
                    if !note.isEmpty { Text(note).font(.ui(14)).foregroundStyle(Theme.muted).lineLimit(1).truncationMode(.middle) }
                }
                Spacer(minLength: 0)
                if work.busy == path { ProgressView().controlSize(.small).tint(Theme.muted) }
                else { Image(systemName: guarded ? "lock" : "chevron.right").font(.ui(13, .semibold)).foregroundStyle(guarded ? Theme.muted : Theme.faint) }
            }
            .padding(.horizontal, 14).padding(.vertical, 10).frame(minHeight: 52).contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("folder." + name)
    }

    @ViewBuilder private func footer(_ l: FolderList) -> some View {
        VStack(spacing: 10) {
            if l.why == nil {
                let mine = l.project != nil && moved == nil
                Button {
                    Haptics.tap()
                    work.start("*") { asking in done(try await store.connect(l.path, moved: moved, asking: asking)) }
                } label: {
                    Group {
                        if work.busy == "*" { ProgressView().tint(Theme.ground) }
                        else {
                            Text(mine ? tr("Open the project", "Открыть проект") : moved != nil ? tr("The project is here", "Проект лежит здесь") : tr("Connect “\(l.name)”", "Подключить «\(l.name)»")).lineLimit(1).truncationMode(.middle)
                        }
                    }
                    .padding(.horizontal, 14).frame(maxWidth: .infinity)
                }
                .buttonStyle(AmberButton())
                .disabled(work.busy != nil)
                .accessibilityIdentifier("folders.connect")
                if let near = l.project == nil && moved == nil ? FolderWork.nearWord(inside: l.inside, holds: l.holds) : nil { hint(near) }
                else if !l.folders.isEmpty, !mine { hint(tr("Need one inside? Open it", "Нужна папка внутри? Откройте её")) }
            } else if l.path != "/" {
                hint(ServerText.show(l.why ?? ""))
            }
        }
        .padding(.horizontal, 16).padding(.top, 12).padding(.bottom, 12)
        .readable(620)
        .background(Theme.ground)
    }

    private func hint(_ s: String) -> some View {
        Text(s).font(.ui(14.5)).foregroundStyle(Theme.muted).multilineTextAlignment(.center).fixedSize(horizontal: false, vertical: true)
            .accessibilityIdentifier("folders.hint")
    }

    private func open(_ path: String, guarded: Bool, agreed: Bool = false) {
        guard guarded, !agreed else { return go(path, agreed: agreed) }
        work.warn(path) { go(path, agreed: true) }
    }

    private func go(_ path: String, agreed: Bool) {
        work.start(path) { asking in
            let l = try await store.folders(path, open: agreed, asking: asking)
            try Task.checkCancellation()
            if l.guarded == true, !agreed { return askFirst(path) }
            withAnimation(.snappy) { stack.append(Page(list: l, open: agreed)) }
        }
    }

    /// Guarded, though the list didn't say so.
    private func askFirst(_ path: String) {
        Task { work.warn(path) { go(path, agreed: true) } } // once the one that found out is over
    }
}

/// "The folder isn't there": where it is now, or why it's closed. Nothing while all is well with it.
struct FolderTrouble: View {
    let project: String
    var closed: String?
    @Environment(AppStore.self) private var store
    @State private var finding = false

    var body: some View {
        let p = store.projects.first { $0.name == project }
        if let p, let folder = p.folder {
            VStack(alignment: .leading, spacing: 8) {
                Text(folder == "gone" ? tr("The folder isn't there", "Папка не найдена") : tr("macOS doesn't let hegemon into the folder", "macOS не пускает hegemon в папку"))
                    .font(.ui(16, .semibold)).foregroundStyle(Theme.text)
                Text(folder == "gone" ? tr("It was at \(p.path ?? ""). If it was moved, show where it is now: the chat and the tasks go on there.", "Она лежала в \(p.path ?? ""). Если её перенесли, покажите, где она теперь: чат и задачи продолжатся там.")
                     : closed.map(ServerText.show) ?? tr("Allow it on the computer: System Settings, Privacy & Security, Files and Folders.", "Разрешите это на компьютере: Системные настройки, «Конфиденциальность и безопасность», «Файлы и папки»."))
                    .font(.ui(14)).foregroundStyle(Theme.muted).fixedSize(horizontal: false, vertical: true)
                if folder == "gone", p.connected {
                    Button { Haptics.tap(); finding = true } label: { Text(tr("Show where it is", "Показать, где она")).frame(maxWidth: .infinity) }
                        .buttonStyle(QuietButton())
                        .padding(.top, 4)
                        .accessibilityIdentifier("project.find")
                }
            }
            .padding(16).frame(maxWidth: .infinity, alignment: .leading)
            .overlay { RoundedRectangle(cornerRadius: 18, style: .continuous).strokeBorder(Theme.attention.opacity(0.5), lineWidth: 1) }
            .connectFolder($finding, store, moved: project) { _ in Haptics.done() }
        }
    }
}

/// The first launch's last step: what the person works on, from the agents' own records.
struct FoldersPage: View {
    @Environment(AppStore.self) private var store
    @State private var work = FolderWork()
    @State private var places = FirstLaunch.shared.offer
    @State private var ticked: Set<String> = Set(FirstLaunch.shared.offer.filter { ($0.last ?? .distantPast) > .now - 30 * 86400 }.prefix(8).map(\.id))
    @State private var connected: Set<String> = []
    @State private var failed: [String: String] = [:]
    @State private var all = false
    @State private var other = false

    private var chosen: [Place] { places.filter { ticked.contains($0.id) && !connected.contains($0.id) } }
    private let few = 8

    var body: some View {
        let n = chosen.count, busy = work.busy != nil
        LaunchPage(width: 560) {
            Beacon(mode: busy ? .working : .unread, size: 14)
            VStack(alignment: .leading, spacing: 10) {
                Text(tr("What are you working on?", "Над чем вы работаете?")).font(.ui(28, .bold)).foregroundStyle(Theme.text)
                Text(tr("Your agents know these folders. Tick the ones you need: they become projects, and stay where they are.",
                        "Эти папки знают ваши агенты. Отметьте нужные: они станут проектами, а сами останутся на месте."))
                    .font(.ui(16.5)).foregroundStyle(Theme.muted).lineSpacing(2)
            }
            .fixedSize(horizontal: false, vertical: true)
            VStack(spacing: 0) {
                ForEach(all ? places : Array(places.prefix(few))) { p in
                    if p.id != places.first?.id { Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 54) }
                    row(p)
                }
                if !all, places.count > few {
                    Rectangle().fill(Theme.line).frame(height: 1).padding(.leading, 54)
                    Button { withAnimation(.snappy) { all = true } } label: {
                        Text(tr("\(places.count - few) more", "Ещё \(places.count - few)")).font(.ui(15, .medium)).foregroundStyle(Theme.muted)
                            .padding(.leading, 54).frame(maxWidth: .infinity, minHeight: 48, alignment: .leading).contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                }
            }
            .background(Theme.surface, in: .rect(cornerRadius: 18, style: .continuous))
            .disabled(busy)
            Button { Haptics.tap(); other = true } label: {
                Label(tr("Another folder…", "Другая папка…"), systemImage: "folder.badge.plus").font(.ui(16.5, .medium)).foregroundStyle(Theme.violet)
                    .frame(minHeight: 40).contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .disabled(busy)
            .accessibilityIdentifier("launch.otherFolder")
            VStack(spacing: 6) {
                if n > 0 || busy {
                    Button { Haptics.tap(); connect() } label: {
                        Group {
                            if busy { ProgressView().tint(Theme.ground) }
                            else { Text(tr("Connect \(n) " + (n == 1 ? "project" : "projects"), "Подключить " + many(n, "проект", "проекта", "проектов"))) }
                        }
                        .frame(maxWidth: .infinity)
                    }
                    .buttonStyle(AmberButton()).disabled(busy)
                    .accessibilityIdentifier("launch.connect")
                }
                if n == 0, !busy, !connected.isEmpty {
                    Button { FirstLaunch.shared.end() } label: { Text(tr("Done", "Готово")).frame(maxWidth: .infinity) }
                        .buttonStyle(AmberButton())
                        .accessibilityIdentifier("launch.later")
                } else {
                    Button { work.cancel(); FirstLaunch.shared.end() } label: {
                        Text(tr("Later", "Позже")).font(.ui(16, .medium)).foregroundStyle(Theme.muted).frame(maxWidth: .infinity, minHeight: 44).contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("launch.later")
                }
            }
        }
        .folderWork(work)
        .connectFolder($other, store) { c in
            if !places.contains(where: { $0.path == c.path }) { withAnimation(.snappy) { places.insert(Place(name: c.name, path: c.path), at: 0) } }
            connected.insert(c.path)
        }
    }

    private func row(_ p: Place) -> some View {
        let done = connected.contains(p.id), on = done || ticked.contains(p.id)
        return Button {
            Haptics.tap()
            if ticked.remove(p.id) == nil { ticked.insert(p.id) }
        } label: {
            HStack(alignment: .top, spacing: 14) {
                RoundedRectangle(cornerRadius: 6, style: .continuous)
                    .fill(on ? Theme.accent : .clear)
                    .overlay { RoundedRectangle(cornerRadius: 6, style: .continuous).strokeBorder(on ? .clear : Theme.faint, lineWidth: 1.5) }
                    .overlay { if on { Image(systemName: "checkmark").font(.ui(12, .bold)).foregroundStyle(Theme.ground) } }
                    .frame(width: 24, height: 24).padding(.top, 1).opacity(done ? 0.5 : 1)
                VStack(alignment: .leading, spacing: 3) {
                    Text(p.name).font(.ui(17, .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                    Text(p.path).font(.ui(14)).foregroundStyle(Theme.muted).lineLimit(1).truncationMode(.middle)
                    if let e = failed[p.id] { Text(e).foregroundStyle(Theme.red).font(.ui(14)).fixedSize(horizontal: false, vertical: true) }
                    else { Text(note(p, done)).font(.ui(14)).foregroundStyle(Theme.muted) }
                }
                .multilineTextAlignment(.leading)
                Spacer(minLength: 0)
                if work.busy == p.id { ProgressView().controlSize(.small).tint(Theme.muted) }
            }
            .padding(.horizontal, 16).padding(.vertical, 12).contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .disabled(done)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("place." + p.name)
    }

    private func note(_ p: Place, _ done: Bool) -> String {
        if done { return tr("connected", "подключена") }
        return [p.by, p.last.map(Self.day) ?? "", p.guarded == true ? tr("macOS will ask", "macOS спросит") : ""].filter { !$0.isEmpty }.joined(separator: " · ")
    }

    private static func day(_ d: Date) -> String {
        let c = Calendar.current
        if c.isDateInToday(d) { return tr("today", "сегодня") }
        if c.isDateInYesterday(d) { return tr("yesterday", "вчера") }
        return Language.shared.dates(d > .now - 300 * 86400 ? "dMMM" : "MMMyyyy").string(from: d)
    }

    /// One after another, the guarded ones last: their questions are answered at the computer.
    private func connect() {
        failed = [:]
        next(chosen.sorted { $0.guarded != true && $1.guarded == true })
    }

    private func next(_ left: [Place]) {
        guard let p = left.first else {
            if failed.isEmpty { FirstLaunch.shared.end() }
            return
        }
        work.start(p.id) { asking in
            do {
                _ = try await store.connect(p.path, asking: asking)
                connected.insert(p.id)
            } catch {
                try Task.checkCancellation()
                failed[p.id] = error.localizedDescription
                ticked.remove(p.id)
            }
            Task { next(Array(left.dropFirst())) } // once this one is over
        }
    }
}
