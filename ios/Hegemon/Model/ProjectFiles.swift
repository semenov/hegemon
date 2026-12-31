import SwiftUI
import UIKit

// A project's files, to look at (docs/files.md, backend/project_files.go): the folders that are open, and what git says of what's in them.

struct FileEntry: Decodable, Equatable, Sendable {
    var name: String
    var dir: Bool?
    var size: Int64?
    /// Git leaves it out.
    var ignored: Bool?
    /// By its name somebody else's code or a build.
    var quiet: Bool?
    /// Keys: shown only when asked for apart.
    var secret: Bool?
    var link: Bool?
    /// A link that leads out of the project.
    var out: Bool?
}

enum FileState: String, Decodable, Sendable {
    case changed, added, deleted, conflict

    var letter: String { switch self { case .changed: "M"; case .added: "A"; case .deleted: "D"; case .conflict: "!" } }
    /// Git's own colors, here and nowhere else in the app (docs/files.md).
    var color: Color {
        switch self {
        case .changed: Theme.yellow
        case .added: Theme.green
        case .deleted: Theme.red
        case .conflict: Theme.attention
        }
    }
    var words: String {
        switch self {
        case .changed: tr("changed", "изменён")
        case .added: tr("new", "новый")
        case .deleted: tr("deleted", "удалён")
        case .conflict: tr("conflict", "конфликт")
        }
    }
}

struct ChangedFile: Decodable, Equatable, Sendable, Identifiable {
    var path: String
    var state: FileState
    var secret: Bool?
    var id: String { path }
}

struct RepoState: Decodable, Equatable, Sendable, Identifiable {
    var path: String
    var branch: String?
    /// When it's on no branch.
    var commit: String?
    var files: [ChangedFile]
    var more: Int?
    var id: String { path }
    var count: Int { files.count + (more ?? 0) }
}

/// A line of the tree.
struct FileRow: Identifiable, Equatable {
    var path: String
    var name: String
    var depth = 0
    var dir = false
    var open = false
    /// It's open, and what's in it is on its way.
    var loading = false
    var size: Int64?
    /// Left out of git, itself or with the folder it's in.
    var ignored = false
    /// Where that begins: the mark is there alone.
    var says = false
    var dim = false
    var secret = false
    var out = false
    var state: FileState?
    /// Changed files in the folder.
    var inside = 0
    /// The folder is a repository of its own.
    var repo: String?
    /// "And 300 more": not a file.
    var more: Int?
    var id: String { more == nil ? path : path + "/*" }
}

/// The path as its folder and its name.
func splitPath(_ p: String) -> (folder: String, name: String) {
    guard let i = p.lastIndex(of: "/") else { return ("", p) }
    return (String(p[..<i]), String(p[p.index(after: i)...]))
}

@MainActor @Observable
final class ProjectFiles {
    let project: String
    @ObservationIgnored private weak var store: AppStore?
    private(set) var folders: [String: [FileEntry]] = [:]
    @ObservationIgnored private var more: [String: Int] = [:]
    private(set) var open: Set<String>
    private(set) var repos: [RepoState] = []
    private(set) var rows: [FileRow] = []
    private(set) var problem: String?
    private(set) var loaded = false
    @ObservationIgnored private var states: [String: FileState] = [:]
    /// How many changed files are in a folder, however deep.
    @ObservationIgnored private var inside: [String: Int] = [:]
    /// Gone files (and folders that were only of such) by the folder they were in.
    @ObservationIgnored private var ghosts: [String: [String: Bool]] = [:]
    @ObservationIgnored private var treeRev = ""
    @ObservationIgnored private var gitRev = ""
    /// One question at a time; one that came meanwhile is asked after it.
    @ObservationIgnored private var asking = false
    @ObservationIgnored private var again = false

    init(project: String, store: AppStore) {
        self.project = project
        self.store = store
        open = Set(UserDefaults.standard.stringArray(forKey: Self.key(project, store)) ?? [])
    }

    /// What's open is remembered on this device, for each computer's project.
    private static func key(_ project: String, _ store: AppStore) -> String { "files.open.\(store.mac?.id ?? "").\(project)" }

    var changed: Int { repos.reduce(0) { $0 + $1.count } }
    func state(_ path: String) -> FileState? { states[path] }

    func toggle(_ path: String) {
        if open.contains(path) { open.remove(path) } else { open.insert(path) }
        if let store { UserDefaults.standard.set(open.sorted(), forKey: Self.key(project, store)) }
        build()
        if open.contains(path) { Task { await loadTree() } }
    }

    /// Opens the folders on the way to a file.
    func reveal(_ path: String) {
        var up = splitPath(path).folder
        while !up.isEmpty { open.insert(up); up = splitPath(up).folder }
        build()
    }

    /// Those open whose folders above are open too.
    private var seen: [String] {
        [""] + open.filter { p in
            var up = splitPath(p).folder
            while !up.isEmpty { if !open.contains(up) { return false }; up = splitPath(up).folder }
            return true
        }.sorted()
    }

    func loadTree() async {
        guard let store else { return }
        if asking { again = true; return }
        asking = true
        defer { asking = false }
        repeat {
            again = false
            struct Answer: Decodable {
                struct Folder: Decodable { let path: String; let gone: Bool?; let entries: [FileEntry]; let more: Int? }
                let rev: String; let same: Bool?; let folders: [Folder]?
            }
            let ask = seen.prefix(300)
            do {
                let q = ask.map { "path=" + ChatModel.query($0) }.joined(separator: "&") + "&rev=" + treeRev
                let data = try await store.call("GET", store.projectPath(project) + "/files?" + q, timeout: 30)
                let a = try JSONDecoder().decode(Answer.self, from: data)
                problem = nil
                treeRev = a.rev
                if a.same != true {
                    var f: [String: [FileEntry]] = [:]
                    more = [:]
                    for x in a.folders ?? [] where x.gone != true { f[x.path] = x.entries; more[x.path] = x.more }
                    folders = f
                    build()
                }
                loaded = true
            } catch {
                if Task.isCancelled { return }
                problem = error.localizedDescription
            }
        } while again
    }

    func loadChanges() async {
        guard let store else { return }
        struct Answer: Decodable { let rev: String; let same: Bool?; let wait: Bool?; let repos: [RepoState]? }
        guard let data = try? await store.call("GET", store.projectPath(project) + "/changes?rev=" + gitRev, timeout: 30),
              let a = try? JSONDecoder().decode(Answer.self, from: data) else { return }
        gitRev = a.rev
        guard a.same != true, !(a.wait == true && a.repos == nil) else { return }
        repos = a.repos ?? []
        (states, inside, ghosts) = ([:], [:], [:])
        for f in repos.flatMap(\.files) {
            states[f.path] = f.state
            var (up, name) = splitPath(f.path), dir = false
            while true {
                if f.state == .deleted { if ghosts[up]?[name] != true { ghosts[up, default: [:]][name] = dir } }
                if up.isEmpty { break }
                inside[up, default: 0] += 1
                (up, name) = splitPath(up)
                dir = true
            }
        }
        build()
    }

    /// While a page of the files is on the screen: agents change them meanwhile.
    func watch() async {
        while !Task.isCancelled {
            if UIApplication.shared.applicationState != .background, store?.connection == .online {
                async let a: () = loadTree()
                async let b: () = loadChanges()
                _ = await (a, b)
            }
            try? await Task.sleep(for: .seconds(4))
        }
    }

    // MARK: The lines

    private func build() {
        var out: [FileRow] = []
        let branches = Dictionary(repos.filter { !$0.path.isEmpty }.map { ($0.path, $0.branch ?? $0.commit ?? "") }, uniquingKeysWith: { a, _ in a })
        func add(_ folder: String, _ depth: Int, ignored: Bool, dim: Bool) {
            var all = folders[folder] ?? []
            // What's gone from the disk stands where it was.
            if folders[folder] != nil || depth > 0, let g = ghosts[folder] {
                let have = Set(all.map(\.name))
                let gone = g.filter { !have.contains($0.key) }
                if !gone.isEmpty {
                    all += gone.map { FileEntry(name: $0.key, dir: $0.value) }
                    all.sort { a, b in
                        if (a.dir == true) != (b.dir == true) { return a.dir == true }
                        let (x, y) = (a.name.lowercased(), b.name.lowercased())
                        return x == y ? a.name < b.name : x < y
                    }
                }
            }
            for e in all {
                let path = folder.isEmpty ? e.name : folder + "/" + e.name
                var r = FileRow(path: path, name: e.name, depth: depth, dir: e.dir == true)
                r.size = e.size
                r.ignored = ignored || e.ignored == true
                r.says = !ignored && e.ignored == true
                r.dim = dim || r.ignored || e.quiet == true
                r.secret = e.secret == true
                r.out = e.out == true
                r.state = states[path]
                r.inside = r.dir ? inside[path] ?? 0 : 0
                r.repo = branches[path]
                let gone = r.dir && ghosts[folder]?[e.name] == true && !(folders[folder]?.contains { $0.name == e.name } ?? false)
                if gone { r.state = .deleted }
                r.open = r.dir && open.contains(path)
                r.loading = r.open && folders[path] == nil && !gone
                out.append(r)
                if r.open { add(path, depth + 1, ignored: r.ignored && r.repo == nil, dim: r.dim) }
            }
            if let n = more[folder] {
                out.append(FileRow(path: folder, name: "", depth: depth, dim: true, more: n))
            }
        }
        add("", 0, ignored: false, dim: false)
        if out != rows { rows = out }
    }
}

// MARK: - One file

struct FilePart: Decodable, Sendable {
    var name: String
    var kind: String?
    var type: String?
    var size: Int64
    var rev: String
    var same: Bool?
    var changed: Bool?
    var text: String?
    var next: Int64?
    var data: String?
    var marks: [LineMark]?
}

struct LineMark: Decodable, Equatable, Sendable {
    var from: Int
    var lines: Int?
    var state: FileState
}

/// A file as it's opened: the text in parts as it's scrolled, a picture whole, anything else as a file.
@MainActor @Observable
final class OpenedFile {
    let path: String
    let project: String
    /// Gone from the disk: as in the last commit.
    let was: Bool
    private(set) var part: FilePart?
    private(set) var text = ""
    private(set) var next: Int64?
    private(set) var marks: [LineMark] = []
    private(set) var problem: String?
    private(set) var picture: UIImage?
    /// The same as it came, for one shown small in a document.
    private(set) var packed: Data?
    /// When it changed under the reader's eyes.
    private(set) var changedAt: Date?
    /// The one with keys, asked for.
    private(set) var unlocked = false
    @ObservationIgnored private var busy = false
    @ObservationIgnored private weak var store: AppStore?

    init(path: String, was: Bool = false, project: String, store: AppStore) {
        (self.path, self.was, self.project, self.store) = (path, was, project, store)
    }

    private var query: String { "path=" + ChatModel.query(path) + (unlocked ? "&open=1" : "") + (was ? "&was=1" : "") }

    private func ask(_ more: String) async throws -> FilePart {
        guard let store else { throw AppStore.StoreError.server(tr("Not connected", "Нет соединения")) }
        let data = try await store.call("GET", store.projectPath(project) + "/file?" + query + more, timeout: 60)
        return try await Task.detached { try JSONDecoder().decode(FilePart.self, from: data) }.value
    }

    func unlock() async {
        unlocked = true
        part = nil
        await load()
    }

    /// The first time, and then whether it's as it was; `whole`: also when it is (the commit under it is another, and so the lines' marks).
    func load(whole: Bool = false) async {
        guard !busy else { return }
        busy = true
        defer { busy = false }
        do {
            var p = try await ask(part == nil || whole ? "" : "&since=" + (part?.rev ?? ""))
            problem = nil
            if p.same == true { return }
            // As much as was here, so the place that's read stays.
            var t = p.text ?? "", n = p.next
            while p.kind == "text", t.utf16.count < text.utf16.count, let from = n {
                let more = try await ask("&from=\(from)&rev=" + p.rev)
                if more.changed == true { return } // again, at the next look
                t += more.text ?? ""
                n = more.next
            }
            if let d = p.data {
                let bytes = Data(base64Encoded: d)
                picture = await Task.detached { bytes.flatMap { UIImage(data: $0) } }.value
                packed = picture == nil ? nil : bytes
                if picture == nil { p.kind = "binary" }
                p.data = nil
            }
            p.text = nil
            if part != nil, part?.rev != p.rev, part?.kind != "secret" { changedAt = .now }
            (part, text, next, marks) = (p, t, n, p.marks ?? [])
        } catch {
            if !Task.isCancelled { problem = error.localizedDescription }
        }
    }

    func loadNext() async {
        guard !busy, let from = next, let rev = part?.rev else { return }
        busy = true
        do {
            let p = try await ask("&from=\(from)&rev=" + rev)
            busy = false
            if p.changed == true { await load(); return }
            text += p.text ?? ""
            next = p.next
        } catch {
            busy = false
        }
    }

    /// The file itself, to open in another program or to share. A text that's here whole doesn't go through the relay.
    func file() async throws -> URL {
        guard let store else { throw AppStore.StoreError.server(tr("Not connected", "Нет соединения")) }
        if part?.kind == "text", next == nil {
            let dir = FileManager.default.temporaryDirectory.appendingPathComponent("files/" + UUID().uuidString)
            try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
            let out = dir.appendingPathComponent(splitPath(path).name)
            try Data(text.utf8).write(to: out)
            return out
        }
        return try await store.passedFile(store.projectPath(project) + "/raw?" + query)
    }

    func watch() async {
        while !Task.isCancelled {
            if UIApplication.shared.applicationState != .background, store?.connection == .online { await load() }
            try? await Task.sleep(for: .seconds(part == nil ? 2 : 3))
        }
    }
}

extension AppStore {
    /// API 11 (docs/versions.md).
    var showsFiles: Bool { server?.can("files") == true }
}
