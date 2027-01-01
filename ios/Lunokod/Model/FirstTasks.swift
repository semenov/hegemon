import Foundation

/// What somebody new could give for a first task, over the empty box of a new chat (docs/few-projects.md, Hints for somebody new).
/// By the names of the files in the project's folder, right here: no agent is asked, so nothing of anybody's limits goes on it.
enum FirstTasks {
    static let count = 3

    /// For a project that isn't there yet, or has nothing in it.
    static var general: [String] {
        [tr("Build a page with a 5-minute timer", "Сделай страницу с таймером на 5 минут"),
         tr("Make a page that splits a restaurant bill between friends", "Сделай страницу, которая делит счёт в кафе на компанию"),
         tr("Make cards for learning English words: tap one and it turns over", "Сделай карточки с английскими словами: нажал, и карточка перевернулась")]
    }

    /// For a folder with something in it; nil: what's in it couldn't be learned.
    static func of(_ files: [FileEntry]?) -> [String] {
        let files = (files ?? []).filter { !$0.name.hasPrefix(".") && $0.ignored != true && $0.quiet != true && $0.secret != true && $0.out != true }
        let what = tr("Tell me what this project is and what could be done next", "Расскажи, что это за проект и что в нём можно сделать дальше")
        let some = [tr("Suggest three small improvements here and make the simplest one", "Предложи три небольших улучшения и сделай самое простое"),
                    tr("Write a short README: what is here and what it's for", "Напиши короткий README: что здесь лежит и зачем")]
        let kinds = kinds(files)
        // One of each kind, then the second ones.
        let fitting = (0..<2).flatMap { i in kinds.compactMap { $0.count > i ? $0[i] : nil } }
        return Array(([what] + fitting + some).prefix(count))
    }

    private static func kinds(_ files: [FileEntry]) -> [[String]] {
        let names = files.filter { $0.dir != true }.map(\.name), folders = Set(files.filter { $0.dir == true }.map { $0.name.lowercased() })
        func ending(_ e: Set<String>) -> [String] { names.filter { e.contains(($0 as NSString).pathExtension.lowercased()) } }
        let readme = names.contains { $0.lowercased().hasPrefix("readme") }
        let site = !ending(["html", "htm"]).isEmpty || names.contains { n in ["astro.config.", "next.config.", "nuxt.config.", "svelte.config.", "gatsby-config.", "hugo."].contains { n.hasPrefix($0) } }
        let code = !ending(["go", "py", "js", "ts", "tsx", "swift", "rs", "java", "kt", "kts", "gradle", "c", "cpp", "cs", "rb", "php", "sh", "lua", "sln"]).isEmpty
            || !Set(names).isDisjoint(with: ["package.json", "go.mod", "Cargo.toml", "pyproject.toml", "Gemfile", "composer.json", "Makefile", "Dockerfile"])
            || folders.contains { $0.hasSuffix(".xcodeproj") } || !folders.isDisjoint(with: ["src", "backend", "frontend"])
        var out: [[String]] = []
        if site {
            out.append([tr("Check how the site looks on a phone and fix what gets in the way", "Проверь, как сайт выглядит на телефоне, и исправь, что мешает"),
                        tr("Find mistakes in the site's texts and fix them", "Найди ошибки в текстах сайта и исправь их")])
        }
        if code {
            out.append([readme ? tr("Check whether what the README says still holds, and fix what's out of date", "Проверь, всё ли в README ещё верно, и поправь устаревшее")
                               : tr("Write a README: what this project is and how to run it", "Напиши README: что это за проект и как его запустить"),
                        tr("Find a small bug, fix it and tell me what it was", "Найди небольшую ошибку, исправь её и расскажи, в чём было дело")])
        }
        if let table = ending(["csv", "tsv", "xlsx", "xls", "numbers"]).first {
            out.append([short(table).map { tr("Make a page with charts from \($0)", "Сделай страницу с графиками по файлу \($0)") }
                ?? tr("Make a page with charts from the table that's here", "Сделай страницу с графиками по таблице, которая здесь лежит")])
        }
        guard !site, !code else { return out } // there the texts and pictures are parts of it
        let ours = ["readme", "claude", "agents", "gemini", "license", "changelog"]
        if let text = ending(["docx", "doc", "pdf", "md", "txt", "tex", "rtf", "odt", "pages"]).first(where: { n in !ours.contains { n.lowercased().hasPrefix($0) } }) {
            out.append([short(text).map { tr("Read \($0) and sum it up on one page", "Прочитай \($0) и перескажи на одну страницу") }
                ?? tr("Read the document that's here and sum it up on one page", "Прочитай документ, который здесь лежит, и перескажи на одну страницу")])
        }
        if ending(["jpg", "jpeg", "png", "heic", "webp"]).count > 2 {
            out.append([tr("Make a page with the pictures from this folder", "Сделай страницу с картинками из этой папки")])
        }
        return out
    }

    /// A name that fits a sentence.
    private static func short(_ name: String) -> String? { name.count <= 32 && !name.contains(where: \.isNewline) ? name : nil }
}

extension AppStore {
    private static let overKey = "firstTasks.over"

    /// Examples are for who hasn't had a task done yet, on the only computer there is. The list has finished tasks for a week only: hence
    /// it's kept once seen, and somebody with several chats, on a new device after a quiet week, isn't taken for new.
    var wantsFirstTasks: Bool {
        guard listLoaded, let mac = mac?.id, Computers.shared.all.count < 2 else { return false }
        return chats.count { !$0.isPlanning } < 3 && !Self.taskDone(allTasks) && !(UserDefaults.standard.stringArray(forKey: Self.overKey) ?? []).contains(mac)
    }

    static func taskDone(_ tasks: [TaskRow]) -> Bool { tasks.contains { $0.todo.standing == .done } }

    /// The list has come: with a finished task in it, there are no more examples, for good.
    func lookForDone(_ tasks: [TaskRow]) {
        guard let mac = mac?.id, Self.taskDone(tasks) else { return }
        let over = UserDefaults.standard.stringArray(forKey: Self.overKey) ?? []
        if !over.contains(mac) { UserDefaults.standard.set(over + [mac], forKey: Self.overKey) }
    }

    /// What lies in the project's folder; nil if that can't be learned.
    func topFiles(_ project: String) async -> [FileEntry]? {
        struct Answer: Decodable { struct Folder: Decodable { var gone: Bool?; var entries: [FileEntry]? }; var folders: [Folder]? }
        guard let data = try? await call("GET", projectPath(project) + "/files", timeout: 15),
              let folder = (try? Coding.decoder.decode(Answer.self, from: data))?.folders?.first, folder.gone != true else { return nil }
        return folder.entries
    }
}
