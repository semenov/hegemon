import SwiftUI

/// Syntax colors for code: a small tokenizer per language family (keywords, strings, comments,
/// numbers, types, calls; commands, flags and $variables in shell; keys in JSON and YAML; tags in
/// markup; lines in diffs). No grammar: it reads well, not perfectly. Unknown languages stay
/// plain, since logs and output shouldn't be colored at random.
enum Syntax {
    enum Kind: CaseIterable { case plain, keyword, type, function, string, number, comment, attribute, property, variable, added, removed, hunk }

    static func color(_ k: Kind) -> Color {
        switch k {
        case .plain: Color(hex: 0xE8E6F0)
        case .keyword: Color(hex: 0xC3A6FF)
        case .type: Color(hex: 0x6FD6E8)
        case .function: Color(hex: 0xF2CC85)
        case .string: Color(hex: 0x7EE3BE)
        case .number: Color(hex: 0xFF9F85)
        case .comment: Color(hex: 0x70707F)
        case .attribute: Color(hex: 0xFF8BC2)
        case .property: Color(hex: 0x9EC3FF)
        case .variable: Color(hex: 0xF2A6F0)
        case .added: Color(hex: 0x7EE3A0)
        case .removed: Color(hex: 0xFF8A8A)
        case .hunk: Color(hex: 0x9D8CFF)
        }
    }

    struct Lang {
        enum Family { case code, shell, json, yaml, markup, css, sql, diff, markdown }
        var family: Family = .code
        var keywords: Set<String> = []
        var constants: Set<String> = ["true", "false", "null", "nil"]
        var lineComments: [String] = ["//"]
        var block: (String, String)? = ("/*", "*/")
        var quotes: Set<Character> = ["\"", "'"]
        /// Quotes whose strings may run over lines (backticks, Python's and Swift's triples).
        var multiline: Set<Character> = []
        var triple = false
        var capitalTypes = true
        var caseInsensitive = false
        /// Swift's "\(…)", which may have strings of its own in it.
        var interpolates = false
    }

    // MARK: Languages

    private static let cFamily: Set<String> = ["if", "else", "for", "while", "do", "switch", "case", "default", "break", "continue", "return", "goto", "struct", "enum", "union", "typedef", "const", "static", "extern", "volatile", "inline", "sizeof", "void", "int", "char", "short", "long", "float", "double", "signed", "unsigned", "bool", "auto", "register", "class", "public", "private", "protected", "virtual", "override", "template", "typename", "namespace", "using", "new", "delete", "this", "throw", "try", "catch", "operator", "friend", "constexpr", "nullptr", "include", "define", "ifdef", "ifndef", "endif", "pragma", "import", "interface", "implementation", "end", "property", "self", "super", "id", "instancetype", "nonatomic", "strong", "weak", "readonly", "assign", "copy"]

    static func lang(_ name: String) -> Lang? {
        let n = name.lowercased().split(separator: " ").first.map(String.init) ?? ""
        switch n {
        case "swift":
            return Lang(keywords: ["import", "let", "var", "func", "struct", "class", "enum", "protocol", "extension", "actor", "init", "deinit", "self", "Self", "super", "if", "else", "guard", "switch", "case", "default", "for", "in", "while", "repeat", "return", "break", "continue", "fallthrough", "throw", "throws", "rethrows", "try", "catch", "do", "defer", "async", "await", "where", "is", "as", "some", "any", "private", "fileprivate", "internal", "public", "open", "static", "final", "lazy", "weak", "unowned", "mutating", "nonmutating", "override", "convenience", "required", "inout", "typealias", "associatedtype", "subscript", "get", "set", "willSet", "didSet", "nonisolated", "isolated", "sending", "consuming", "borrowing", "macro", "indirect", "operator", "precedencegroup"],
                        quotes: ["\""], multiline: ["\""], triple: true, interpolates: true)
        case "go", "golang":
            return Lang(keywords: ["package", "import", "func", "var", "const", "type", "struct", "interface", "map", "chan", "go", "defer", "if", "else", "for", "range", "switch", "case", "default", "select", "return", "break", "continue", "fallthrough", "goto", "string", "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "byte", "rune", "float32", "float64", "complex64", "complex128", "bool", "error", "any", "make", "new", "len", "cap", "append", "copy", "delete", "panic", "recover", "close"],
                        constants: ["true", "false", "nil", "iota"], quotes: ["\"", "'", "`"], multiline: ["`"])
        case "python", "py", "python3":
            return Lang(keywords: ["def", "class", "return", "if", "elif", "else", "for", "while", "in", "not", "and", "or", "is", "import", "from", "as", "with", "try", "except", "finally", "raise", "pass", "break", "continue", "lambda", "yield", "global", "nonlocal", "del", "assert", "async", "await", "match", "case", "self", "cls", "print"],
                        constants: ["True", "False", "None"], lineComments: ["#"], block: nil,
                        quotes: ["\"", "'"], multiline: ["\"", "'"], triple: true)
        case "javascript", "js", "jsx", "typescript", "ts", "tsx", "mjs", "cjs", "node":
            return Lang(keywords: ["const", "let", "var", "function", "return", "if", "else", "for", "while", "do", "switch", "case", "default", "break", "continue", "new", "delete", "typeof", "instanceof", "in", "of", "class", "extends", "super", "this", "import", "export", "from", "as", "default", "async", "await", "yield", "try", "catch", "finally", "throw", "void", "interface", "type", "enum", "implements", "public", "private", "protected", "readonly", "static", "abstract", "declare", "namespace", "keyof", "satisfies", "string", "number", "boolean", "unknown", "never", "any"],
                        constants: ["true", "false", "null", "undefined", "NaN", "Infinity"],
                        quotes: ["\"", "'", "`"], multiline: ["`"])
        case "rust", "rs":
            return Lang(keywords: ["fn", "let", "mut", "const", "static", "struct", "enum", "trait", "impl", "for", "in", "while", "loop", "if", "else", "match", "return", "break", "continue", "pub", "crate", "mod", "use", "super", "self", "Self", "as", "where", "type", "unsafe", "async", "await", "move", "ref", "dyn", "box", "extern", "i8", "i16", "i32", "i64", "i128", "isize", "u8", "u16", "u32", "u64", "u128", "usize", "f32", "f64", "bool", "char", "str"],
                        constants: ["true", "false", "None", "Some", "Ok", "Err"], quotes: ["\""])
        case "c", "h", "cpp", "c++", "cc", "hpp", "cxx", "objc", "objective-c", "m", "mm", "objectivec":
            return Lang(keywords: cFamily, constants: ["true", "false", "NULL", "nullptr", "nil", "YES", "NO"])
        case "java", "kotlin", "kt", "kts", "scala", "dart", "csharp", "cs", "c#":
            return Lang(keywords: ["class", "interface", "enum", "object", "record", "struct", "fun", "fn", "val", "var", "def", "void", "int", "long", "short", "byte", "float", "double", "boolean", "bool", "char", "string", "if", "else", "for", "foreach", "while", "do", "when", "switch", "case", "default", "return", "break", "continue", "new", "this", "super", "import", "package", "using", "namespace", "public", "private", "protected", "internal", "static", "final", "abstract", "open", "override", "sealed", "data", "companion", "suspend", "async", "await", "try", "catch", "finally", "throw", "throws", "extends", "implements", "is", "as", "in", "out", "lateinit", "by", "get", "set", "readonly", "const", "let", "late", "required", "typeof"],
                        constants: ["true", "false", "null"], quotes: ["\"", "'"], multiline: ["\""], triple: true)
        case "ruby", "rb":
            return Lang(keywords: ["def", "end", "class", "module", "if", "elsif", "else", "unless", "case", "when", "while", "until", "for", "in", "do", "return", "yield", "begin", "rescue", "ensure", "raise", "require", "require_relative", "include", "extend", "attr_accessor", "attr_reader", "self", "super", "then", "and", "or", "not", "puts", "lambda", "proc"],
                        constants: ["true", "false", "nil"], lineComments: ["#"], block: nil)
        case "lua":
            return Lang(keywords: ["local", "function", "end", "if", "then", "elseif", "else", "for", "in", "do", "while", "repeat", "until", "return", "break", "and", "or", "not"],
                        constants: ["true", "false", "nil"], lineComments: ["--"], block: ("--[[", "]]"))
        case "php":
            return Lang(keywords: ["function", "class", "public", "private", "protected", "static", "return", "if", "else", "elseif", "foreach", "for", "while", "as", "new", "echo", "use", "namespace", "extends", "implements", "try", "catch", "throw", "array", "fn", "match"],
                        constants: ["true", "false", "null"], lineComments: ["//", "#"])
        case "bash", "sh", "zsh", "shell", "console", "shell-session", "shellsession", "fish", "terminal", "ksh":
            return Lang(family: .shell, keywords: ["if", "then", "else", "elif", "fi", "for", "in", "do", "done", "while", "until", "case", "esac", "function", "return", "local", "export", "readonly", "set", "unset", "source", "exit", "break", "continue", "shift", "eval", "exec", "trap"],
                        constants: [], lineComments: ["#"], block: nil, capitalTypes: false)
        case "dockerfile", "docker":
            return Lang(family: .shell, keywords: ["FROM", "RUN", "CMD", "COPY", "ADD", "ENV", "ARG", "WORKDIR", "EXPOSE", "ENTRYPOINT", "USER", "VOLUME", "LABEL", "AS", "HEALTHCHECK", "SHELL"],
                        constants: [], lineComments: ["#"], block: nil, capitalTypes: false)
        case "makefile", "make", "mk":
            return Lang(family: .shell, keywords: ["ifeq", "ifneq", "ifdef", "ifndef", "else", "endif", "include", "define", "endef", "export"],
                        constants: [], lineComments: ["#"], block: nil, capitalTypes: false)
        case "json", "jsonc", "json5", "geojson":
            return Lang(family: .json, constants: ["true", "false", "null"], quotes: ["\""], capitalTypes: false)
        case "yaml", "yml", "toml", "ini", "conf", "properties", "env", "dotenv":
            return Lang(family: .yaml, constants: ["true", "false", "null", "yes", "no", "on", "off", "~"], lineComments: ["#", ";"], block: nil, capitalTypes: false)
        case "html", "xml", "svg", "plist", "xhtml", "vue", "svelte", "jsx-html":
            return Lang(family: .markup, constants: [], lineComments: [], block: ("<!--", "-->"), capitalTypes: false)
        case "css", "scss", "sass", "less":
            return Lang(family: .css, keywords: ["important", "media", "import", "keyframes", "supports", "font-face", "include", "mixin", "extend", "use"],
                        constants: [], capitalTypes: false)
        case "sql", "postgres", "postgresql", "mysql", "sqlite", "psql":
            return Lang(family: .sql, keywords: ["select", "from", "where", "and", "or", "not", "in", "is", "null", "as", "join", "left", "right", "inner", "outer", "full", "cross", "on", "group", "by", "order", "having", "limit", "offset", "insert", "into", "values", "update", "set", "delete", "create", "table", "index", "view", "drop", "alter", "add", "column", "primary", "key", "foreign", "references", "unique", "default", "constraint", "distinct", "union", "all", "case", "when", "then", "else", "end", "exists", "between", "like", "ilike", "asc", "desc", "returning", "with", "begin", "commit", "rollback", "transaction", "integer", "int", "bigint", "text", "varchar", "boolean", "timestamp", "timestamptz", "date", "serial", "real", "blob", "count", "sum", "avg", "min", "max", "coalesce", "if", "replace", "pragma"],
                        constants: ["true", "false"], lineComments: ["--"], capitalTypes: false, caseInsensitive: true)
        case "markdown", "md", "mdx", "mdown", "mkd":
            return Lang(family: .markdown)
        case "graphql", "gql":
            return Lang(keywords: ["type", "query", "mutation", "subscription", "fragment", "on", "input", "enum", "interface", "union", "scalar", "schema", "directive", "extend", "implements"], lineComments: ["#"], block: nil, quotes: ["\""], multiline: ["\""], triple: true)
        case "proto", "protobuf":
            return Lang(keywords: ["syntax", "package", "import", "option", "message", "enum", "service", "rpc", "returns", "repeated", "optional", "required", "oneof", "map", "reserved", "stream", "string", "bytes", "bool", "int32", "int64", "uint32", "uint64", "sint32", "sint64", "fixed32", "fixed64", "float", "double"])
        case "hcl", "tf", "terraform":
            return Lang(keywords: ["resource", "data", "variable", "output", "module", "provider", "terraform", "locals", "for", "in", "if", "for_each", "count", "dynamic"], lineComments: ["#", "//"], quotes: ["\""])
        case "elixir", "ex", "exs":
            return Lang(keywords: ["def", "defp", "defmodule", "defmacro", "defstruct", "do", "end", "if", "else", "unless", "case", "cond", "with", "fn", "when", "use", "import", "alias", "require", "raise", "rescue", "try", "after", "for", "in", "and", "or", "not"], constants: ["true", "false", "nil"], lineComments: ["#"], block: nil, quotes: ["\"", "'"], multiline: ["\""], triple: true)
        case "haskell", "hs":
            return Lang(keywords: ["module", "where", "import", "qualified", "as", "hiding", "data", "newtype", "type", "class", "instance", "deriving", "let", "in", "case", "of", "if", "then", "else", "do", "forall"], constants: ["True", "False"], lineComments: ["--"], block: ("{-", "-}"), quotes: ["\""])
        case "zig":
            return Lang(keywords: ["const", "var", "fn", "pub", "struct", "enum", "union", "error", "if", "else", "while", "for", "switch", "return", "break", "continue", "defer", "errdefer", "try", "catch", "orelse", "comptime", "inline", "extern", "export", "test", "unreachable", "usize", "isize", "void", "bool", "u8", "u16", "u32", "u64", "i32", "i64", "f32", "f64"], constants: ["true", "false", "null", "undefined"], block: nil)
        case "r", "julia", "jl":
            return Lang(keywords: ["function", "if", "else", "elseif", "for", "while", "repeat", "in", "next", "break", "return", "library", "require", "end", "begin", "let", "struct", "mutable", "module", "using", "import", "const", "do"], constants: ["TRUE", "FALSE", "NULL", "NA", "true", "false", "nothing"], lineComments: ["#"], block: nil)
        case "perl", "pl", "pm":
            return Lang(keywords: ["my", "our", "local", "sub", "use", "no", "package", "if", "elsif", "else", "unless", "while", "until", "for", "foreach", "return", "last", "next", "die", "print", "require", "qw"], constants: [], lineComments: ["#"], block: nil)
        case "powershell", "ps1", "psm1":
            return Lang(keywords: ["function", "param", "if", "else", "elseif", "foreach", "for", "while", "switch", "return", "try", "catch", "finally", "throw", "begin", "process", "end", "in"], constants: [], lineComments: ["#"], block: ("<#", "#>"), caseInsensitive: true)
        case "nix":
            return Lang(keywords: ["let", "in", "with", "inherit", "rec", "if", "then", "else", "assert", "import"], lineComments: ["#"], quotes: ["\""], multiline: ["\""])
        case "diff", "patch", "udiff":
            return Lang(family: .diff)
        default:
            return nil
        }
    }

    /// The language of a file by its name, for tool cards (Write, Edit).
    static func lang(forPath path: String) -> Lang? {
        let name = (path as NSString).lastPathComponent.lowercased()
        switch name {
        case "dockerfile", "containerfile": return lang("dockerfile")
        case "makefile", "gnumakefile": return lang("makefile")
        case ".zshrc", ".bashrc", ".profile", ".zprofile", ".bash_profile", ".envrc", "go.mod", "procfile", "justfile": return lang("bash")
        case "gemfile", "podfile", "rakefile", "fastfile", "brewfile": return lang("ruby")
        case "package.resolved", ".prettierrc", ".babelrc", ".eslintrc", ".swiftformat": return lang("json")
        case ".gitignore", ".gitattributes", ".dockerignore", ".npmignore", ".editorconfig", ".gitmodules", "codeowners", "cargo.lock", "poetry.lock", "uv.lock": return lang("ini")
        default: break
        }
        if name == ".env" || name.hasPrefix(".env.") { return lang("env") }
        if name.hasPrefix("dockerfile.") { return lang("dockerfile") }
        let ext = (name as NSString).pathExtension
        switch ext {
        case "": return nil
        case "jsonl", "ndjson", "webmanifest", "ipynb", "code-workspace", "xcstrings", "map": return lang("json")
        case "entitlements", "storyboard", "xib", "htm", "xsd", "xsl", "csproj", "props", "rss", "xcscheme", "xcworkspacedata", "erb", "ejs", "hbs", "astro": return lang("html")
        case "xcconfig", "cfg", "service", "timer", "socket", "desktop", "mod": return lang("ini")
        case "mts", "cts": return lang("ts")
        case "pyi", "pyw": return lang("python")
        case "gradle", "groovy": return lang("kotlin")
        case "hh", "hxx", "ino", "metal", "glsl", "wgsl", "cu": return lang("cpp")
        case "bats", "command", "tool": return lang("bash")
        case "tfvars": return lang("hcl")
        default: return lang(ext)
        }
    }

    // MARK: Highlighting

    struct Span { var range: NSRange; var kind: Kind }

    /// The code as an attributed string for a text view: plain text in `plain` with colored spans.
    static func attributed(_ code: String, _ lang: Lang?, font: UIFont, plain: UIColor) -> NSAttributedString {
        let para = NSMutableParagraphStyle()
        para.lineSpacing = 3
        let out = NSMutableAttributedString(string: code, attributes: [.font: font, .foregroundColor: plain, .paragraphStyle: para])
        guard let lang else { return out }
        for sp in spans(code, lang) where sp.kind != .plain {
            out.addAttribute(.foregroundColor, value: uiColor(sp.kind), range: sp.range)
        }
        return out
    }

    /// For short pieces shown in a SwiftUI Text (a diff's lines).
    static func highlight(_ code: String, _ lang: Lang?) -> AttributedString {
        var a = AttributedString(code)
        guard let lang else { return a }
        let spans = spans(code, lang).filter { $0.kind != .plain }
        guard !spans.isEmpty else { return a }
        for sp in spans {
            guard let r = Range(sp.range, in: code),
                  let lo = AttributedString.Index(r.lowerBound, within: a),
                  let hi = AttributedString.Index(r.upperBound, within: a) else { continue }
            a[lo..<hi].foregroundColor = color(sp.kind)
        }
        return a
    }

    /// Made once, whole: a file is colored off the main thread.
    private static let uiColors: [Kind: UIColor] = Dictionary(uniqueKeysWithValues: Kind.allCases.map { ($0, UIColor(color($0))) })
    static func uiColor(_ k: Kind) -> UIColor { uiColors[k] ?? .white }

    static func spans(_ code: String, _ lang: Lang) -> [Span] {
        let u = Array(code.utf16)
        var out: [Span] = []
        func emit(_ a: Int, _ b: Int, _ k: Kind) {
            guard b > a else { return }
            if let last = out.last, last.kind == k, last.range.location + last.range.length == a {
                out[out.count - 1].range.length += b - a
            } else {
                out.append(Span(range: NSRange(location: a, length: b - a), kind: k))
            }
        }
        if lang.family == .diff {
            var a = 0
            while a < u.count {
                var b = a
                while b < u.count, u[b] != nl { b += 1 }
                let line = String(utf16CodeUnits: Array(u[a..<b]), count: b - a)
                let k: Kind = line.hasPrefix("+++") || line.hasPrefix("---") ? .comment
                    : line.hasPrefix("+") ? .added : line.hasPrefix("-") ? .removed
                    : line.hasPrefix("@@") ? .hunk : line.hasPrefix("diff ") || line.hasPrefix("index ") ? .comment : .plain
                emit(a, b, k)
                a = b + 1
            }
            return out
        }
        if lang.family == .markdown {
            markdown(u, emit)
            return out
        }
        // Scripts and styles in a page are in languages of their own.
        if lang.family == .markup, let re = embedded {
            let text = code as NSString
            var from = 0
            func piece(_ r: NSRange, _ l: Lang) {
                guard r.length > 0 else { return }
                Tokenizer(u: Array(u[r.location..<NSMaxRange(r)]), lang: l).run { a, b, k in emit(a + r.location, b + r.location, k) }
            }
            for m in re.matches(in: code, range: NSRange(location: 0, length: text.length)) {
                let tag = text.substring(with: m.range(at: 1)).lowercased(), more = text.substring(with: m.range(at: 2)).lowercased()
                let l = tag == "style" ? Syntax.lang("css") : more.contains("json") ? Syntax.lang("json") : more.contains("text/") && !more.contains("javascript") ? nil : Syntax.lang("ts")
                guard let l else { continue }
                piece(NSRange(location: from, length: m.range(at: 3).location - from), lang)
                piece(m.range(at: 3), l)
                from = NSMaxRange(m.range(at: 3))
            }
            piece(NSRange(location: from, length: text.length - from), lang)
            return out
        }
        Tokenizer(u: u, lang: lang).run(emit)
        return out
    }

    private static let embedded = try? NSRegularExpression(pattern: "<(script|style)\\b([^>]*)>(.*?)</\\1\\s*>", options: [.caseInsensitive, .dotMatchesLineSeparators])

    /// Markdown as it's written: headings, lists' marks, quotes, code and links in color.
    private static func markdown(_ u: [UInt16], _ emit: (Int, Int, Kind) -> Void) {
        let hash = ch("#"), tick = ch("`"), tilde = ch("~"), star = ch("*"), minus = ch("-"), plus = ch("+"), gt = ch(">"), dot = ch("."), bar = ch("|"),
            open = ch("["), close = ch("]"), paren = ch("("), end = ch(")")
        var fence: UInt16?
        var a = 0
        while a < u.count {
            var b = a
            while b < u.count, u[b] != nl { b += 1 }
            var i = a
            while i < b, u[i] == sp || u[i] == tab { i += 1 }
            let first = i < b ? u[i] : nl
            let isFence = (first == tick || first == tilde) && i + 2 < b && u[i + 1] == first && u[i + 2] == first
            defer { a = b + 1 }
            if isFence, fence == nil || fence == first {
                fence = fence == nil ? first : nil
                emit(a, b, .comment)
                continue
            }
            if fence != nil { emit(a, b, .string); continue }
            if first == hash { emit(a, b, .keyword); continue }
            if first == gt { emit(i, i + 1, .hunk); i += 1 }
            else if first == star || first == minus || first == plus, i + 1 < b, u[i + 1] == sp { emit(i, i + 1, .string); i += 1 }
            else if first >= 48, first <= 57 {
                var j = i
                while j < b, u[j] >= 48, u[j] <= 57 { j += 1 }
                if j + 1 < b, u[j] == dot, u[j + 1] == sp { emit(i, j + 1, .string); i = j + 1 }
            }
            while i < b {
                let c = u[i]
                if c == tick, let j = u[(i + 1)..<b].firstIndex(of: tick) { emit(i, j + 1, .type); i = j + 1; continue }
                if c == open, let j = u[i..<b].firstIndex(of: close), j + 1 < b, u[j + 1] == paren, let k = u[j..<b].firstIndex(of: end) {
                    emit(i, j + 1, .property)
                    emit(j + 1, k + 1, .comment)
                    i = k + 1
                    continue
                }
                if c == star, i + 1 < b, u[i + 1] == star {
                    var j = i + 2
                    while j + 1 < b, !(u[j] == star && u[j + 1] == star) { j += 1 }
                    if j + 1 < b { emit(i, j + 2, .function); i = j + 2; continue }
                }
                emit(i, i + 1, c == bar ? .comment : .plain)
                i += 1
            }
        }
    }

    // UTF-16 units the tokenizer looks at.
    private static let nl: UInt16 = 10, sp: UInt16 = 32, tab: UInt16 = 9
    private static func ch(_ c: Character) -> UInt16 { c.utf16.first! }

    private struct Tokenizer {
        let u: [UInt16]
        let lang: Lang
        let keywords: Set<String>
        let constants: Set<String>
        let lineComments: [[UInt16]]
        let block: ([UInt16], [UInt16])?
        let quotes: Set<UInt16>
        let multiline: Set<UInt16>

        init(u: [UInt16], lang: Lang) {
            self.u = u
            self.lang = lang
            keywords = lang.caseInsensitive ? Set(lang.keywords.map { $0.lowercased() }) : lang.keywords
            constants = lang.constants
            lineComments = lang.lineComments.map { Array($0.utf16) }
            block = lang.block.map { (Array($0.0.utf16), Array($0.1.utf16)) }
            var q = Set(lang.quotes.map(ch))
            if [.shell, .yaml, .markup, .css, .sql].contains(lang.family) { q.formUnion([ch("\""), ch("'")]) }
            quotes = q
            multiline = Set(lang.multiline.map(ch))
        }

        static func isLetter(_ c: UInt16) -> Bool { (c >= 65 && c <= 90) || (c >= 97 && c <= 122) || c == 95 || c >= 128 }
        static func isDigit(_ c: UInt16) -> Bool { c >= 48 && c <= 57 }
        static func isHex(_ c: UInt16) -> Bool { isDigit(c) || (c >= 65 && c <= 70) || (c >= 97 && c <= 102) }
        static func isUpper(_ c: UInt16) -> Bool { c >= 65 && c <= 90 }

        func at(_ p: [UInt16], _ i: Int) -> Bool {
            guard i + p.count <= u.count else { return false }
            for k in 0..<p.count where u[i + k] != p[k] { return false }
            return true
        }
        func find(_ p: [UInt16], from: Int) -> Int? {
            var i = from
            while i + p.count <= u.count {
                if u[i] == p[0], at(p, i) { return i }
                i += 1
            }
            return nil
        }
        func nextNonSpace(_ j: Int) -> UInt16? {
            var k = j
            while k < u.count, u[k] == sp || u[k] == tab { k += 1 }
            return k < u.count ? u[k] : nil
        }
        func lineEnd(_ j: Int) -> Int {
            var k = j
            while k < u.count, u[k] != nl { k += 1 }
            return k
        }
        func word(_ a: Int, _ b: Int) -> String { String(utf16CodeUnits: Array(u[a..<b]), count: b - a) }

        func run(_ emit: (Int, Int, Kind) -> Void) {
            let n = u.count
            let fam = lang.family
            let dq = ch("\""), sq = ch("'"), dollar = ch("$"), hash = ch("#"), dot = ch("."), minus = ch("-"),
                slash = ch("/"), tilde = ch("~"), lt = ch("<"), gt = ch(">"), at_ = ch("@"), colon = ch(":"),
                eq = ch("="), lparen = ch("("), lbrace = ch("{"), semi = ch(";"), pct = ch("%")
            let shellBreak = Set("|;&(`".utf16)
            let shellStop = Set(" \t\n;|&()<>=\"'`$".utf16)
            var i = 0
            var commandNext = true, inTag = false, lineStart = true
            var prev: UInt16 = nl
            var ends: [[UInt16]] = [] // the shell's texts (<<EOF) that begin at the next line

            while i < n {
                let c = u[i]
                if c == nl {
                    emit(i, i + 1, .plain)
                    i += 1
                    for word in ends {
                        let stop = heredocEnd(i, word)
                        emit(i, stop, .string)
                        i = stop
                    }
                    ends = []
                    commandNext = true
                    lineStart = true
                    prev = c
                    continue
                }
                if c == sp || c == tab {
                    var j = i
                    while j < n, u[j] == sp || u[j] == tab { j += 1 }
                    emit(i, j, .plain)
                    i = j
                    prev = sp
                    continue
                }
                // Comments
                if let (open, close) = block, fam != .shell, at(open, i) {
                    let stop = find(close, from: i + open.count).map { $0 + close.count } ?? n
                    emit(i, stop, .comment)
                    i = stop
                    continue
                }
                if fam != .css, let lc = lineComments.first(where: { at($0, i) }),
                   !(lc == [hash] && fam == .shell) || prev == sp || prev == tab || prev == nl || prev == semi {
                    let stop = lineEnd(i)
                    emit(i, stop, .comment)
                    i = stop
                    continue
                }
                if fam == .shell, c == lt, i + 1 < n, u[i + 1] == lt, let word = heredoc(i + 2) { ends.append(word) }
                // [a section] of TOML or an .ini
                if fam == .yaml, lineStart, prev == nl, c == ch("["), u[..<lineEnd(i)].last == ch("]") {
                    let stop = lineEnd(i)
                    emit(i, stop, .type)
                    i = stop
                    continue
                }
                // Strings. An apostrophe in a page's words or in YAML's bare ones begins none.
                if quotes.contains(c), fam != .markup || inTag, fam != .yaml || !(Self.isLetter(prev) || Self.isDigit(prev)) {
                    let stop = stringEnd(i, quote: c)
                    if fam == .shell, c == dq {
                        shellString(i, stop, emit)
                    } else {
                        let k: Kind = fam == .json && nextNonSpace(stop) == colon ? .property : .string
                        emit(i, stop, k)
                    }
                    i = stop
                    commandNext = false
                    lineStart = false
                    prev = dq
                    continue
                }
                // Shell variables, $( … )
                if fam == .shell, c == dollar, i + 1 < n {
                    if u[i + 1] == lparen {
                        emit(i, i + 2, .variable)
                        i += 2
                        commandNext = true
                        continue
                    }
                    let stop = variableEnd(i)
                    if stop > i + 1 {
                        emit(i, stop, .variable)
                        i = stop
                        prev = 97
                        continue
                    }
                }
                // Numbers
                let startsNumber = Self.isDigit(c) || (c == dot && i + 1 < n && Self.isDigit(u[i + 1]))
                    || (fam == .css && c == hash && i + 1 < n && Self.isHex(u[i + 1]))
                if startsNumber, fam != .markup || inTag, !(Self.isLetter(prev) || Self.isDigit(prev) || (fam == .shell && prev == minus)) {
                    var j = i + 1
                    while j < n, Self.isLetter(u[j]) && u[j] < 128 || Self.isDigit(u[j]) || u[j] == dot || u[j] == pct { j += 1 }
                    emit(i, j, .number)
                    i = j
                    prev = 48
                    commandNext = false
                    lineStart = false
                    continue
                }
                // Words
                if Self.isLetter(c) || (fam == .css && c == minus)
                    || (fam == .shell && (c == minus || c == dot || c == slash || c == tilde)) {
                    var j = i + 1
                    while j < n {
                        let d = u[j]
                        let ok = Self.isLetter(d) || Self.isDigit(d)
                            || (fam == .css && d == minus)
                            || (fam == .markup && (d == minus || d == colon))
                            || (fam == .yaml && (d == minus || d == dot))
                            || (fam == .shell && !shellStop.contains(d))
                        if !ok { break }
                        j += 1
                    }
                    emit(i, j, kind(i, j, prev: prev, commandNext: &commandNext, inTag: inTag, lineStart: lineStart))
                    i = j
                    prev = 97
                    lineStart = false
                    continue
                }
                // Punctuation
                if fam == .markup {
                    if c == lt { inTag = true }
                    if c == gt { inTag = false }
                }
                if fam == .shell {
                    if shellBreak.contains(c) { commandNext = true }
                    if c == eq { commandNext = false }
                }
                if c == at_, fam == .code || fam == .css {
                    var j = i + 1
                    while j < n, Self.isLetter(u[j]) || Self.isDigit(u[j]) || u[j] == minus { j += 1 }
                    if j > i + 1 {
                        emit(i, j, .attribute)
                        i = j
                        prev = 97
                        continue
                    }
                }
                let k: Kind = fam == .markup && (c == lt || c == gt || (c == slash && inTag)) ? .comment : .plain
                emit(i, i + 1, k)
                if !(c == minus && fam == .yaml) { lineStart = false }
                prev = c
                i += 1
            }
            _ = (sq, lbrace)
        }

        private func kind(_ a: Int, _ b: Int, prev: UInt16, commandNext: inout Bool, inTag: Bool, lineStart: Bool) -> Kind {
            let w = word(a, b)
            let next = nextNonSpace(b)
            let colon = ch(":"), lparen = ch("("), eq = ch("=")
            switch lang.family {
            case .shell:
                if w.hasPrefix("-") { return .attribute }
                if keywords.contains(w) {
                    commandNext = !["in", "function", "local", "export", "readonly", "case", "for", "select", "unset"].contains(w)
                    return .keyword
                }
                if b < u.count, u[b] == eq {
                    commandNext = false
                    return .variable
                }
                if commandNext {
                    commandNext = false
                    return .function
                }
                return .plain
            case .json:
                return constants.contains(w) ? .number : .plain
            case .yaml:
                if next == colon || next == eq { return lineStart || prev == sp || prev == ch("-") ? .property : .plain }
                return constants.contains(w.lowercased()) ? .number : .plain
            case .markup:
                if prev == ch("<") || prev == ch("/") { return inTag ? .keyword : .plain }
                return inTag ? .attribute : .plain
            case .css:
                if next == colon, !w.hasPrefix("-") || w.hasPrefix("--") { return .property }
                if prev == ch(".") || prev == ch("#") { return .type }
                if keywords.contains(w) { return .keyword }
                return next == lparen ? .function : .plain
            case .sql:
                let l = w.lowercased()
                if keywords.contains(l) { return .keyword }
                if constants.contains(l) { return .number }
                return next == lparen ? .function : .plain
            case .code, .diff, .markdown:
                if keywords.contains(w) { return .keyword }
                if constants.contains(w) { return .number }
                if prev == ch("@") || prev == ch("#") { return .attribute }
                let upper = Self.isUpper(u[a]) && lang.capitalTypes
                if next == lparen { return upper && prev != ch(".") ? .type : .function }
                if upper, b - a > 1 { return .type }
                return .plain
            }
        }

        /// Past the closing quote, or to the line's end (the text's, for strings that may run on).
        private func stringEnd(_ i: Int, quote: UInt16) -> Int {
            let n = u.count
            let backslash = ch("\\")
            if lang.triple, i + 2 < n, u[i + 1] == quote, u[i + 2] == quote {
                return find([quote, quote, quote], from: i + 3).map { $0 + 3 } ?? n
            }
            // Where three quotes are for many lines, one is for a line: a stray one mustn't color the rest of the file.
            let multi = !lang.triple && multiline.contains(quote) || lang.family == .shell
            let raw = lang.family == .shell && quote == ch("'")
            var j = i + 1
            while j < n {
                let d = u[j]
                if d == backslash, lang.interpolates, j + 1 < n, u[j + 1] == ch("(") { j = pastParens(j + 1); continue }
                if d == backslash, !raw { j += 2; continue }
                if d == quote { return j + 1 }
                if d == nl, !multi { return j }
                j += 1
            }
            return n
        }

        /// Past the bracket that closes the one at i, on the same line; strings in there are skipped.
        private func pastParens(_ i: Int) -> Int {
            var j = i, deep = 0
            while j < u.count, u[j] != nl {
                if u[j] == ch("(") { deep += 1 }
                if u[j] == ch(")") { deep -= 1; if deep == 0 { return j + 1 } }
                if u[j] == ch("\""), j > i { j = stringEnd(j, quote: u[j]); continue }
                j += 1
            }
            return j
        }

        /// The word after << that ends the text, nil for <<< and the like.
        private func heredoc(_ from: Int) -> [UInt16]? {
            var i = from
            if i < u.count, u[i] == ch("-") || u[i] == ch("~") { i += 1 }
            while i < u.count, u[i] == sp { i += 1 }
            if i < u.count, u[i] == ch("'") || u[i] == ch("\"") || u[i] == ch("\\") { i += 1 }
            var j = i
            while j < u.count, Self.isLetter(u[j]) || Self.isDigit(u[j]) { j += 1 }
            return j > i && Self.isLetter(u[i]) ? Array(u[i..<j]) : nil
        }

        /// The end of the line that's that word alone.
        private func heredocEnd(_ from: Int, _ word: [UInt16]) -> Int {
            var a = from
            while a < u.count {
                let b = lineEnd(a)
                var i = a
                while i < b, u[i] == tab || u[i] == sp { i += 1 }
                if at(word, i), i + word.count == b { return b }
                a = b + 1
            }
            return u.count
        }

        private func variableEnd(_ i: Int) -> Int {
            let n = u.count
            var j = i + 1
            guard j < n else { return j }
            if u[j] == ch("{") {
                while j < n, u[j] != ch("}") { j += 1 }
                return min(j + 1, n)
            }
            if Set("?#@*!$0123456789".utf16).contains(u[j]) { return j + 1 }
            while j < n, Self.isLetter(u[j]) || Self.isDigit(u[j]) { j += 1 }
            return j
        }

        /// A double-quoted shell string, its $variables in their own color.
        private func shellString(_ a: Int, _ b: Int, _ emit: (Int, Int, Kind) -> Void) {
            var i = a, from = a
            while i < b {
                if u[i] == ch("\\") { i += 2; continue }
                if u[i] == ch("$") {
                    let stop = min(variableEnd(i), b)
                    if stop > i + 1 {
                        emit(from, i, .string)
                        emit(i, stop, .variable)
                        i = stop
                        from = i
                        continue
                    }
                }
                i += 1
            }
            emit(from, b, .string)
        }
    }
}

/// Code in a text view: colored, not wrapped (the scroll view around it scrolls sideways),
/// selectable. A UITextView because SwiftUI's AttributedString is ~10x slower to build, and
/// code that streams in is colored again on every frame.
struct CodeText: UIViewRepresentable {
    let code: String
    let lang: Syntax.Lang?
    var font: UIFont = Fonts.block(13)
    var plain: UIColor = UIColor(Theme.text.opacity(0.92))
    var cursor = false
    /// Colored and measured before.
    var ready: Ready?

    struct Ready: @unchecked Sendable {
        let text: NSAttributedString, size: CGSize
        /// Long code in a document, in parts that are there only near the screen: 400 lines took 100 ms as one text.
        let parts: [Part]
        struct Part: Identifiable { let id: Int, text: NSAttributedString, height: CGFloat }
        private static let long = 60

        init(whole text: NSAttributedString, size: CGSize) { (self.text, self.size, parts) = (text, size, []) }

        init(_ code: String, _ lang: Syntax.Lang?, font: UIFont = Fonts.block(13), plain: UIColor = UIColor(Theme.text.opacity(0.92)), cut: Bool = false) {
            text = Syntax.attributed(code, lang, font: font, plain: plain)
            func measured(_ s: NSAttributedString) -> CGSize {
                s.boundingRect(with: CGSize(width: CGFloat.greatestFiniteMagnitude, height: .greatestFiniteMagnitude),
                               options: [.usesLineFragmentOrigin, .usesFontLeading], context: nil).size
            }
            let ns = code as NSString
            var out: [Part] = [], at = 0, wide: CGFloat = 0, tall: CGFloat = 0
            if cut, code.utf8.reduce(0, { $1 == 10 ? $0 + 1 : $0 }) > Self.long {
                let one = NSAttributedString(string: "\nx", attributes: text.attributes(at: 0, effectiveRange: nil)), x = measured(one.attributedSubstring(from: NSRange(location: 1, length: 1))).height
                while at < ns.length {
                    var end = at, n = 0
                    while n < Self.long / 2, end < ns.length {
                        let nl = ns.range(of: "\n", range: NSRange(location: end, length: ns.length - end))
                        end = nl.location == NSNotFound ? ns.length : nl.location + 1
                        n += 1
                    }
                    // Without the last break; its height with the line that follows, less that line: the space between them is in it.
                    let s = NSMutableAttributedString(attributedString: text.attributedSubstring(from: NSRange(location: at, length: end - at - (end < ns.length || ns.hasSuffix("\n") ? 1 : 0))))
                    let shown = NSAttributedString(attributedString: s)
                    s.append(one)
                    let m = measured(s)
                    out.append(Part(id: out.count, text: shown, height: m.height - x))
                    (at, wide, tall) = (end, max(wide, m.width), tall + m.height - x)
                }
                size = CGSize(width: ceil(wide) + 2, height: ceil(tall))
            } else {
                let r = measured(text)
                size = CGSize(width: ceil(r.width) + 2, height: ceil(r.height))
            }
            parts = out
        }
    }

    final class Cache: NSObject, UITextViewDelegate {
        var key = "", size = CGSize.zero
        var replyBox: String?

        func textView(_ v: UITextView, editMenuForTextIn range: NSRange, suggestedActions: [UIMenuElement]) -> UIMenu? {
            guard let replyBox, range.length > 0, let s = v.text else { return nil }
            var all = suggestedActions
            all.insert(replyAction(replyBox, Quote(code: (s as NSString).substring(with: range).trimmingCharacters(in: .newlines)), v), at: min(1, all.count))
            return UIMenu(children: all)
        }
        /// While the code is written: how much of it is done, whole lines that end outside a comment and a string. What comes after them
        /// is colored without them, and the text view keeps them. Once it's all there, it's colored as a whole.
        var done = 0, code = ""
    }
    func makeCoordinator() -> Cache { Cache() }

    func makeUIView(context: Context) -> UITextView {
        let v = UITextView()
        v.isEditable = false
        v.isSelectable = true
        v.isScrollEnabled = false
        v.backgroundColor = .clear
        v.textContainerInset = .zero
        v.textContainer.lineFragmentPadding = 0
        v.textContainer.widthTracksTextView = false
        v.textContainer.size = CGSize(width: CGFloat.greatestFiniteMagnitude, height: CGFloat.greatestFiniteMagnitude)
        v.textContainer.lineBreakMode = .byClipping
        v.tintColor = UIColor(Theme.accent)
        v.delegate = context.coordinator
        return v
    }

    func updateUIView(_ v: UITextView, context: Context) {
        context.coordinator.replyBox = context.environment.replyBox
        let text = cursor ? code + " ▍" : code
        let key = text + "\u{1}" + font.fontName + "\(font.pointSize)" + (lang == nil ? "" : "c")
        guard context.coordinator.key != key else { return }
        context.coordinator.key = key
        if cursor, write(v, context.coordinator) { return }
        (context.coordinator.done, context.coordinator.code) = (0, "")
        let r = ready ?? Ready(text, lang, font: font, plain: plain)
        v.attributedText = r.text
        v.mark(context.environment.searchWords)
        #if DEBUG
        if UserDefaults.standard.string(forKey: "demoAnswer") != nil { Log.probe("code: \(context.coordinator.size) → \(r.size)") }
        #endif
        context.coordinator.size = r.size
        v.invalidateIntrinsicContentSize()
    }

    /// Adds what has come to the end. The languages whose lines say little without those above are colored whole each time.
    func write(_ v: UITextView, _ c: Cache) -> Bool {
        guard lang.map({ ![.markup, .css, .markdown].contains($0.family) }) ?? true, let m = v.textLayoutManager else { return false }
        let new = code as NSString
        // Only what was added to: the lines done are the same.
        if c.done > 0, !new.hasPrefix((c.code as NSString).substring(to: c.done)) || v.textStorage.length < c.done { (c.done, c.code) = (0, "") }
        let rest = new.substring(from: c.done), tail = Syntax.attributed(rest + " ▍", lang, font: font, plain: plain)
        if c.done == 0 { v.attributedText = tail } else {
            v.textStorage.beginEditing()
            v.textStorage.replaceCharacters(in: NSRange(location: c.done, length: v.textStorage.length - c.done), with: tail)
            v.textStorage.endEditing()
        }
        // The view cuts the container to its own height, and then nothing below the first line is laid out.
        let room = CGSize(width: 1e7, height: 1e7)
        if v.textContainer.size != room { v.textContainer.heightTracksTextView = false; v.textContainer.size = room }
        m.ensureLayout(for: m.documentRange)
        let used = m.usageBoundsForTextContainer
        c.size = CGSize(width: ceil(used.maxX) + 2, height: ceil(used.height))
        v.invalidateIntrinsicContentSize()
        c.code = code
        let end = (rest as NSString).range(of: "\n", options: .backwards)
        if end.location != NSNotFound, end.location + 1 < (rest as NSString).length,
           !(lang.map { Syntax.spans(rest, $0) } ?? []).contains(where: { [.comment, .string].contains($0.kind) && NSLocationInRange(end.location, $0.range) }) {
            c.done += end.location + 1
        }
        return true
    }

    func sizeThatFits(_ proposal: ProposedViewSize, uiView v: UITextView, context: Context) -> CGSize? {
        context.coordinator.size
    }
}
