import SwiftUI

/// Syntax colors for code: a small tokenizer per language family (keywords, strings, comments,
/// numbers, types, calls; commands, flags and $variables in shell; keys in JSON and YAML; tags in
/// markup; lines in diffs). No grammar: it reads well, not perfectly. Unknown languages stay
/// plain, since logs and output shouldn't be colored at random.
enum Syntax {
    enum Kind { case plain, keyword, type, function, string, number, comment, attribute, property, variable, added, removed, hunk }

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
        enum Family { case code, shell, json, yaml, markup, css, sql, diff }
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
    }

    // MARK: Languages

    private static let cFamily: Set<String> = ["if", "else", "for", "while", "do", "switch", "case", "default", "break", "continue", "return", "goto", "struct", "enum", "union", "typedef", "const", "static", "extern", "volatile", "inline", "sizeof", "void", "int", "char", "short", "long", "float", "double", "signed", "unsigned", "bool", "auto", "register", "class", "public", "private", "protected", "virtual", "override", "template", "typename", "namespace", "using", "new", "delete", "this", "throw", "try", "catch", "operator", "friend", "constexpr", "nullptr", "include", "define", "ifdef", "ifndef", "endif", "pragma", "import", "interface", "implementation", "end", "property", "self", "super", "id", "instancetype", "nonatomic", "strong", "weak", "readonly", "assign", "copy"]

    static func lang(_ name: String) -> Lang? {
        let n = name.lowercased().split(separator: " ").first.map(String.init) ?? ""
        switch n {
        case "swift":
            return Lang(keywords: ["import", "let", "var", "func", "struct", "class", "enum", "protocol", "extension", "actor", "init", "deinit", "self", "Self", "super", "if", "else", "guard", "switch", "case", "default", "for", "in", "while", "repeat", "return", "break", "continue", "fallthrough", "throw", "throws", "rethrows", "try", "catch", "do", "defer", "async", "await", "where", "is", "as", "some", "any", "private", "fileprivate", "internal", "public", "open", "static", "final", "lazy", "weak", "unowned", "mutating", "nonmutating", "override", "convenience", "required", "inout", "typealias", "associatedtype", "subscript", "get", "set", "willSet", "didSet", "nonisolated", "isolated", "sending", "consuming", "borrowing", "macro", "indirect", "operator", "precedencegroup"],
                        quotes: ["\""], multiline: ["\""], triple: true)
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
        case ".zshrc", ".bashrc", ".profile", ".zprofile", ".bash_profile": return lang("bash")
        case ".env": return lang("env")
        case "package.json", "tsconfig.json": return lang("json")
        default: break
        }
        let ext = (name as NSString).pathExtension
        guard !ext.isEmpty else { return nil }
        return lang(ext == "md" ? "" : ext)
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

    private static var uiColors: [Kind: UIColor] = [:]
    private static func uiColor(_ k: Kind) -> UIColor {
        if let c = uiColors[k] { return c }
        let c = UIColor(color(k))
        uiColors[k] = c
        return c
    }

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
        Tokenizer(u: u, lang: lang).run(emit)
        return out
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

            while i < n {
                let c = u[i]
                if c == nl {
                    emit(i, i + 1, .plain)
                    i += 1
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
                // Strings
                if quotes.contains(c) {
                    let stop = stringEnd(i, quote: c)
                    if fam == .shell, c == dq {
                        shellString(i, stop, emit)
                    } else {
                        let k: Kind = fam == .json && nextNonSpace(stop) == colon ? .property
                            : fam == .markup && !inTag ? .plain : .string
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
                if startsNumber, !(Self.isLetter(prev) || Self.isDigit(prev) || (fam == .shell && prev == minus)) {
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
            case .code, .diff:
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
            let multi = multiline.contains(quote) || lang.family == .shell
            let raw = lang.family == .shell && quote == ch("'")
            var j = i + 1
            while j < n {
                let d = u[j]
                if d == backslash, !raw { j += 2; continue }
                if d == quote { return j + 1 }
                if d == nl, !multi { return j }
                j += 1
            }
            return n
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
    var font: UIFont = Fonts.code(13)
    var plain: UIColor = UIColor(Theme.text.opacity(0.92))
    var cursor = false

    final class Cache {
        var key = "", size = CGSize.zero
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
        return v
    }

    func updateUIView(_ v: UITextView, context: Context) {
        let text = cursor ? code + " ▍" : code
        let key = text + "\u{1}" + font.fontName + "\(font.pointSize)" + (lang == nil ? "" : "c")
        guard context.coordinator.key != key else { return }
        context.coordinator.key = key
        if cursor, write(v, context.coordinator) { return }
        (context.coordinator.done, context.coordinator.code) = (0, "")
        let a = Syntax.attributed(text, lang, font: font, plain: plain)
        v.attributedText = a
        let r = a.boundingRect(with: CGSize(width: CGFloat.greatestFiniteMagnitude, height: .greatestFiniteMagnitude),
                               options: [.usesLineFragmentOrigin, .usesFontLeading], context: nil)
        #if DEBUG
        if UserDefaults.standard.string(forKey: "demoAnswer") != nil { Log.probe("code: \(context.coordinator.size) → \(r.size)") }
        #endif
        context.coordinator.size = CGSize(width: ceil(r.width) + 2, height: ceil(r.height))
        v.invalidateIntrinsicContentSize()
    }

    /// Adds what has come to the end. The languages whose lines say little without those above are colored whole each time.
    func write(_ v: UITextView, _ c: Cache) -> Bool {
        guard lang.map({ ![.markup, .css].contains($0.family) }) ?? true, let m = v.textLayoutManager else { return false }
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
