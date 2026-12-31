package ai.semenov.hegemon

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.SpanStyle

/**
 * Syntax colors for code, carried over from Syntax.swift (change both): a small tokenizer per language family, no grammar. Unknown languages stay
 * plain, since logs and output shouldn't be colored at random.
 */
object Syntax {
    enum class Kind(color: Long) {
        Plain(0xFFE8E6F0), Keyword(0xFFC3A6FF), Type(0xFF6FD6E8), Function(0xFFF2CC85), Text(0xFF7EE3BE), Number(0xFFFF9F85), Comment(0xFF70707F), Attribute(0xFFFF8BC2),
        Property(0xFF9EC3FF), Variable(0xFFF2A6F0), Added(0xFF7EE3A0), Removed(0xFFFF8A8A), Hunk(0xFF9D8CFF);
        val color = Color(color)
        val style = SpanStyle(color = this.color)
    }
    enum class Family { Code, Shell, Json, Yaml, Markup, Css, Sql, Diff, Markdown }

    class Lang(
        val family: Family = Family.Code, val keywords: Set<String> = emptySet(), val constants: Set<String> = setOf("true", "false", "null", "nil"),
        val comments: List<String> = listOf("//"), val block: Pair<String, String>? = "/*" to "*/", val quotes: String = "\"'",
        /** Quotes whose strings may run over lines. */
        val multiline: String = "",
        val triple: Boolean = false, val capitalTypes: Boolean = true, val caseInsensitive: Boolean = false,
        /** Swift's "\\(…)", which may have strings of its own in it. */
        val interpolates: Boolean = false,
    )
    private fun String.set() = split(' ').toSet()

    private val langs = HashMap<String, Lang?>()
    fun lang(name: String): Lang? {
        val n = name.trim().substringBefore(' ').lowercase()
        return synchronized(langs) { langs.getOrPut(n) { find(n) } }
    }

    private fun find(name: String): Lang? = when (name) {
        "swift" -> Lang(keywords = "import let var func struct class enum protocol extension actor init deinit self Self super if else guard switch case default for in while repeat return break continue fallthrough throw throws rethrows try catch do defer async await where is as some any private fileprivate internal public open static final lazy weak unowned mutating nonmutating override convenience required inout typealias associatedtype subscript get set willSet didSet nonisolated isolated sending consuming borrowing macro indirect operator precedencegroup".set(), quotes = "\"", multiline = "\"", triple = true, interpolates = true)
        "go", "golang" -> Lang(keywords = "package import func var const type struct interface map chan go defer if else for range switch case default select return break continue fallthrough goto string int int8 int16 int32 int64 uint uint8 uint16 uint32 uint64 uintptr byte rune float32 float64 complex64 complex128 bool error any make new len cap append copy delete panic recover close".set(), constants = "true false nil iota".set(), quotes = "\"'`", multiline = "`")
        "python", "py", "python3" -> Lang(keywords = "def class return if elif else for while in not and or is import from as with try except finally raise pass break continue lambda yield global nonlocal del assert async await match case self cls print".set(), constants = "True False None".set(), comments = listOf("#"), block = null, quotes = "\"'", multiline = "\"'", triple = true)
        "javascript", "js", "jsx", "typescript", "ts", "tsx", "mjs", "cjs", "node" -> Lang(keywords = "const let var function return if else for while do switch case default break continue new delete typeof instanceof in of class extends super this import export from as default async await yield try catch finally throw void interface type enum implements public private protected readonly static abstract declare namespace keyof satisfies string number boolean unknown never any".set(), constants = "true false null undefined NaN Infinity".set(), quotes = "\"'`", multiline = "`")
        "rust", "rs" -> Lang(keywords = "fn let mut const static struct enum trait impl for in while loop if else match return break continue pub crate mod use super self Self as where type unsafe async await move ref dyn box extern i8 i16 i32 i64 i128 isize u8 u16 u32 u64 u128 usize f32 f64 bool char str".set(), constants = "true false None Some Ok Err".set(), quotes = "\"")
        "c", "h", "cpp", "c++", "cc", "hpp", "cxx", "objc", "objective-c", "m", "mm", "objectivec" -> Lang(keywords = "if else for while do switch case default break continue return goto struct enum union typedef const static extern volatile inline sizeof void int char short long float double signed unsigned bool auto register class public private protected virtual override template typename namespace using new delete this throw try catch operator friend constexpr nullptr include define ifdef ifndef endif pragma import interface implementation end property self super id instancetype nonatomic strong weak readonly assign copy".set(), constants = "true false NULL nullptr nil YES NO".set())
        "java", "kotlin", "kt", "kts", "scala", "dart", "csharp", "cs", "c#" -> Lang(keywords = "class interface enum object record struct fun fn val var def void int long short byte float double boolean bool char string if else for foreach while do when switch case default return break continue new this super import package using namespace public private protected internal static final abstract open override sealed data companion suspend async await try catch finally throw throws extends implements is as in out lateinit by get set readonly const let late required typeof".set(), constants = "true false null".set(), quotes = "\"'", multiline = "\"", triple = true)
        "ruby", "rb" -> Lang(keywords = "def end class module if elsif else unless case when while until for in do return yield begin rescue ensure raise require require_relative include extend attr_accessor attr_reader self super then and or not puts lambda proc".set(), constants = "true false nil".set(), comments = listOf("#"), block = null)
        "lua" -> Lang(keywords = "local function end if then elseif else for in do while repeat until return break and or not".set(), constants = "true false nil".set(), comments = listOf("--"), block = "--[[" to "]]")
        "php" -> Lang(keywords = "function class public private protected static return if else elseif foreach for while as new echo use namespace extends implements try catch throw array fn match".set(), constants = "true false null".set(), comments = listOf("//", "#"))
        "bash", "sh", "zsh", "shell", "console", "shell-session", "shellsession", "fish", "terminal", "ksh" -> Lang(family = Family.Shell, keywords = "if then else elif fi for in do done while until case esac function return local export readonly set unset source exit break continue shift eval exec trap".set(), constants = emptySet(), comments = listOf("#"), block = null, capitalTypes = false)
        "dockerfile", "docker" -> Lang(family = Family.Shell, keywords = "FROM RUN CMD COPY ADD ENV ARG WORKDIR EXPOSE ENTRYPOINT USER VOLUME LABEL AS HEALTHCHECK SHELL".set(), constants = emptySet(), comments = listOf("#"), block = null, capitalTypes = false)
        "makefile", "make", "mk" -> Lang(family = Family.Shell, keywords = "ifeq ifneq ifdef ifndef else endif include define endef export".set(), constants = emptySet(), comments = listOf("#"), block = null, capitalTypes = false)
        "json", "jsonc", "json5", "geojson" -> Lang(family = Family.Json, constants = "true false null".set(), quotes = "\"", capitalTypes = false)
        "yaml", "yml", "toml", "ini", "conf", "properties", "env", "dotenv" -> Lang(family = Family.Yaml, constants = "true false null yes no on off ~".set(), comments = listOf("#", ";"), block = null, capitalTypes = false)
        "html", "xml", "svg", "plist", "xhtml", "vue", "svelte", "jsx-html" -> Lang(family = Family.Markup, constants = emptySet(), comments = listOf(), block = "<!--" to "-->", capitalTypes = false)
        "css", "scss", "sass", "less" -> Lang(family = Family.Css, keywords = "important media import keyframes supports font-face include mixin extend use".set(), constants = emptySet(), capitalTypes = false)
        "sql", "postgres", "postgresql", "mysql", "sqlite", "psql" -> Lang(family = Family.Sql, keywords = "select from where and or not in is null as join left right inner outer full cross on group by order having limit offset insert into values update set delete create table index view drop alter add column primary key foreign references unique default constraint distinct union all case when then else end exists between like ilike asc desc returning with begin commit rollback transaction integer int bigint text varchar boolean timestamp timestamptz date serial real blob count sum avg min max coalesce if replace pragma".set(), constants = "true false".set(), comments = listOf("--"), capitalTypes = false, caseInsensitive = true)
        "markdown", "md", "mdx", "mdown", "mkd" -> Lang(family = Family.Markdown)
        "graphql", "gql" -> Lang(keywords = "type query mutation subscription fragment on input enum interface union scalar schema directive extend implements".set(), comments = listOf("#"), block = null, quotes = "\"", multiline = "\"", triple = true)
        "proto", "protobuf" -> Lang(keywords = "syntax package import option message enum service rpc returns repeated optional required oneof map reserved stream string bytes bool int32 int64 uint32 uint64 sint32 sint64 fixed32 fixed64 float double".set())
        "hcl", "tf", "terraform" -> Lang(keywords = "resource data variable output module provider terraform locals for in if for_each count dynamic".set(), comments = listOf("#", "//"), quotes = "\"")
        "elixir", "ex", "exs" -> Lang(keywords = "def defp defmodule defmacro defstruct do end if else unless case cond with fn when use import alias require raise rescue try after for in and or not".set(), constants = "true false nil".set(), comments = listOf("#"), block = null, quotes = "\"'", multiline = "\"", triple = true)
        "haskell", "hs" -> Lang(keywords = "module where import qualified as hiding data newtype type class instance deriving let in case of if then else do forall".set(), constants = "True False".set(), comments = listOf("--"), block = "{-" to "-}", quotes = "\"")
        "zig" -> Lang(keywords = "const var fn pub struct enum union error if else while for switch return break continue defer errdefer try catch orelse comptime inline extern export test unreachable usize isize void bool u8 u16 u32 u64 i32 i64 f32 f64".set(), constants = "true false null undefined".set(), block = null)
        "r", "julia", "jl" -> Lang(keywords = "function if else elseif for while repeat in next break return library require end begin let struct mutable module using import const do".set(), constants = "TRUE FALSE NULL NA true false nothing".set(), comments = listOf("#"), block = null)
        "perl", "pl", "pm" -> Lang(keywords = "my our local sub use no package if elsif else unless while until for foreach return last next die print require qw".set(), constants = emptySet(), comments = listOf("#"), block = null)
        "powershell", "ps1", "psm1" -> Lang(keywords = "function param if else elseif foreach for while switch return try catch finally throw begin process end in".set(), constants = emptySet(), comments = listOf("#"), block = "<#" to "#>", caseInsensitive = true)
        "nix" -> Lang(keywords = "let in with inherit rec if then else assert import".set(), comments = listOf("#"), quotes = "\"", multiline = "\"")
        "diff", "patch", "udiff" -> Lang(family = Family.Diff)
        else -> null
    }

    fun forPath(path: String): Lang? {
        val name = path.substringAfterLast('/').lowercase()
        when (name) {
            "dockerfile", "containerfile" -> return lang("dockerfile")
            "makefile", "gnumakefile" -> return lang("makefile")
            ".zshrc", ".bashrc", ".profile", ".zprofile", ".bash_profile", ".envrc", "go.mod", "procfile", "justfile" -> return lang("bash")
            "gemfile", "podfile", "rakefile", "fastfile", "brewfile" -> return lang("ruby")
            "package.resolved", ".prettierrc", ".babelrc", ".eslintrc", ".swiftformat" -> return lang("json")
            ".gitignore", ".gitattributes", ".dockerignore", ".npmignore", ".editorconfig", ".gitmodules", "codeowners", "cargo.lock", "poetry.lock", "uv.lock" -> return lang("ini")
        }
        return when (val ext = name.substringAfterLast('.', "")) {
            "" -> null
            "jsonl", "ndjson", "webmanifest", "ipynb", "code-workspace", "xcstrings", "map" -> lang("json")
            "entitlements", "storyboard", "xib", "htm", "xsd", "xsl", "csproj", "props", "rss", "xcscheme", "xcworkspacedata", "erb", "ejs", "hbs", "astro" -> lang("html")
            "xcconfig", "cfg", "service", "timer", "socket", "desktop", "mod" -> lang("ini")
            "mts", "cts" -> lang("ts")
            "pyi", "pyw" -> lang("python")
            "gradle", "groovy" -> lang("kotlin")
            "hh", "hxx", "ino", "metal", "glsl", "wgsl", "cu" -> lang("cpp")
            "bats", "command", "tool" -> lang("bash")
            "tfvars" -> lang("hcl")
            else -> lang(ext)
        }
    }

    class Span(val from: Int, var to: Int, val kind: Kind)

    fun colored(code: String, lang: Lang?): AnnotatedString =
        if (lang == null) AnnotatedString(code) else AnnotatedString(code, spans(code, lang).filter { it.kind != Kind.Plain }.map { AnnotatedString.Range(it.kind.style, it.from, it.to) })

    fun spans(s: String, lang: Lang): List<Span> {
        val out = ArrayList<Span>()
        fun emit(a: Int, b: Int, k: Kind) {
            val to = minOf(b, s.length)
            if (to <= a) return
            val last = out.lastOrNull()
            if (last != null && last.kind == k && last.to == a) last.to = to else out += Span(a, to, k)
        }
        when (lang.family) {
            Family.Diff -> {
                var a = 0
                while (a < s.length) {
                    val b = s.indexOf('\n', a).let { if (it < 0) s.length else it }
                    fun has(p: String) = s.startsWith(p, a)
                    emit(a, b, if (has("+++") || has("---")) Kind.Comment else if (has("+")) Kind.Added else if (has("-")) Kind.Removed else if (has("@@")) Kind.Hunk
                        else if (has("diff ") || has("index ")) Kind.Comment else Kind.Plain)
                    a = b + 1
                }
            }
            Family.Markdown -> markdown(s, ::emit)
            // Scripts and styles in a page are in languages of their own.
            Family.Markup -> {
                fun piece(a: Int, b: Int, l: Lang) = Tokenizer(s.substring(a, b), l).run { x, y, k -> emit(x + a, y + a, k) }
                var from = 0
                for (m in embedded.findAll(s)) {
                    val more = m.groupValues[2].lowercase(); val inner = m.groups[3]!!.range
                    val l = if (m.groupValues[1].lowercase() == "style") lang("css") else if ("json" in more) lang("json") else if ("text/" in more && "javascript" !in more) null else lang("ts")
                    if (l == null) continue
                    piece(from, inner.first, lang)
                    piece(inner.first, inner.last + 1, l)
                    from = inner.last + 1
                }
                piece(from, s.length, lang)
            }
            else -> Tokenizer(s, lang).run(::emit)
        }
        return out
    }

    private val embedded = Regex("<(script|style)\\b([^>]*)>(.*?)</\\1\\s*>", setOf(RegexOption.IGNORE_CASE, RegexOption.DOT_MATCHES_ALL))

    /** Markdown as it's written: headings, lists' marks, quotes, code and links in color. */
    private fun markdown(s: String, emit: (Int, Int, Kind) -> Unit) {
        var fence: Char? = null; var a = 0
        while (a < s.length) {
            val b = s.indexOf('\n', a).let { if (it < 0) s.length else it }
            var i = a
            while (i < b && (s[i] == ' ' || s[i] == '\t')) i++
            val first = if (i < b) s[i] else '\n'
            val start = a
            a = b + 1
            if ((first == '`' || first == '~') && i + 2 < b && s[i + 1] == first && s[i + 2] == first && (fence == null || fence == first)) {
                fence = if (fence == null) first else null
                emit(start, b, Kind.Comment)
                continue
            }
            if (fence != null) { emit(start, b, Kind.Text); continue }
            if (first == '#') { emit(start, b, Kind.Keyword); continue }
            if (first == '>') { emit(i, i + 1, Kind.Hunk); i++ }
            else if (first in "*-+" && i + 1 < b && s[i + 1] == ' ') { emit(i, i + 1, Kind.Text); i++ }
            else if (first in '0'..'9') {
                var j = i
                while (j < b && s[j] in '0'..'9') j++
                if (j + 1 < b && s[j] == '.' && s[j + 1] == ' ') { emit(i, j + 1, Kind.Text); i = j + 1 }
            }
            fun next(c: Char, from: Int) = s.indexOf(c, from).takeIf { it in 0..<b }
            while (i < b) {
                val c = s[i]
                if (c == '`') { val j = next('`', i + 1); if (j != null) { emit(i, j + 1, Kind.Type); i = j + 1; continue } }
                if (c == '[') {
                    val j = next(']', i); val k = if (j != null && j + 1 < b && s[j + 1] == '(') next(')', j) else null
                    if (j != null && k != null) { emit(i, j + 1, Kind.Property); emit(j + 1, k + 1, Kind.Comment); i = k + 1; continue }
                }
                if (c == '*' && i + 1 < b && s[i + 1] == '*') { val j = s.indexOf("**", i + 2); if (j in 0..<b - 1) { emit(i, j + 2, Kind.Function); i = j + 2; continue } }
                emit(i, i + 1, if (c == '|') Kind.Comment else Kind.Plain)
                i++
            }
        }
    }

    private fun letter(c: Char) = c in 'a'..'z' || c in 'A'..'Z' || c == '_' || c.code >= 128
    private fun digit(c: Char) = c in '0'..'9'
    private const val SHELL_STOP = " \t\n;|&()<>=\"'`$"
    private val notCommand = setOf("in", "function", "local", "export", "readonly", "case", "for", "select", "unset")

    private class Tokenizer(val u: String, val lang: Lang) {
        val fam = lang.family
        val n = u.length
        val keywords = if (lang.caseInsensitive) lang.keywords.mapTo(HashSet()) { it.lowercase() } else lang.keywords
        val quotes = if (fam == Family.Shell || fam == Family.Yaml || fam == Family.Markup || fam == Family.Css || fam == Family.Sql) lang.quotes + "\"'" else lang.quotes
        var commandNext = true

        fun after(j: Int): Char? { var k = j; while (k < n && (u[k] == ' ' || u[k] == '\t')) k++; return u.getOrNull(k) }
        fun lineEnd(j: Int) = u.indexOf('\n', j).let { if (it < 0) n else it }

        fun run(emit: (Int, Int, Kind) -> Unit) {
            var i = 0; var inTag = false; var lineStart = true; var prev = '\n'
            val ends = ArrayList<String>() // the shell's texts (<<EOF) that begin at the next line
            while (i < n) {
                val c = u[i]
                if (c == '\n') {
                    emit(i, i + 1, Kind.Plain); i++
                    for (w in ends) { val stop = heredocEnd(i, w); emit(i, stop, Kind.Text); i = stop }
                    ends.clear(); commandNext = true; lineStart = true; prev = c
                    continue
                }
                if (c == ' ' || c == '\t') { val a = i; while (i < n && (u[i] == ' ' || u[i] == '\t')) i++; emit(a, i, Kind.Plain); prev = ' '; continue }
                val block = lang.block
                if (block != null && fam != Family.Shell && u.startsWith(block.first, i)) {
                    val stop = u.indexOf(block.second, i + block.first.length).let { if (it < 0) n else it + block.second.length }
                    emit(i, stop, Kind.Comment); i = stop
                    continue
                }
                val line = if (fam == Family.Css) null else lang.comments.firstOrNull { u.startsWith(it, i) }
                if (line != null && (line != "#" || fam != Family.Shell || prev in " \t\n;")) { val stop = lineEnd(i); emit(i, stop, Kind.Comment); i = stop; continue }
                if (fam == Family.Shell && c == '<' && u.getOrNull(i + 1) == '<') heredoc(i + 2)?.let(ends::add)
                // [a section] of TOML or an .ini
                if (fam == Family.Yaml && lineStart && prev == '\n' && c == '[' && u[lineEnd(i) - 1] == ']') { val stop = lineEnd(i); emit(i, stop, Kind.Type); i = stop; continue }
                // An apostrophe in a page's words or in YAML's bare ones begins no string.
                if (c in quotes && (fam != Family.Markup || inTag) && (fam != Family.Yaml || !letter(prev) && !digit(prev))) {
                    val stop = stringEnd(i, c)
                    if (fam == Family.Shell && c == '"') shellString(i, stop, emit) else emit(i, stop, if (fam == Family.Json && after(stop) == ':') Kind.Property else Kind.Text)
                    i = stop; commandNext = false; lineStart = false; prev = '"'
                    continue
                }
                if (fam == Family.Shell && c == '$' && i + 1 < n) {
                    if (u[i + 1] == '(') { emit(i, i + 2, Kind.Variable); i += 2; commandNext = true; continue }
                    val stop = variableEnd(i)
                    if (stop > i + 1) { emit(i, stop, Kind.Variable); i = stop; prev = 'a'; continue }
                }
                val next = u.getOrNull(i + 1)
                val number = digit(c) || c == '.' && next != null && digit(next) || fam == Family.Css && c == '#' && next != null && (digit(next) || next in 'a'..'f' || next in 'A'..'F')
                if (number && (fam != Family.Markup || inTag) && !letter(prev) && !digit(prev) && !(fam == Family.Shell && prev == '-')) {
                    var j = i + 1
                    while (j < n && (letter(u[j]) && u[j].code < 128 || digit(u[j]) || u[j] == '.' || u[j] == '%')) j++
                    emit(i, j, Kind.Number); i = j; prev = '0'; commandNext = false; lineStart = false
                    continue
                }
                if (letter(c) || fam == Family.Css && c == '-' || fam == Family.Shell && c in "-./~") {
                    var j = i + 1
                    while (j < n) {
                        val d = u[j]
                        if (!(letter(d) || digit(d) || fam == Family.Css && d == '-' || fam == Family.Markup && (d == '-' || d == ':') || fam == Family.Yaml && (d == '-' || d == '.')
                                || fam == Family.Shell && d !in SHELL_STOP)) break
                        j++
                    }
                    emit(i, j, kind(i, j, prev, inTag, lineStart)); i = j; prev = 'a'; lineStart = false
                    continue
                }
                if (fam == Family.Markup) { if (c == '<') inTag = true; if (c == '>') inTag = false }
                if (fam == Family.Shell) { if (c in "|;&(`") commandNext = true; if (c == '=') commandNext = false }
                if (c == '@' && (fam == Family.Code || fam == Family.Css)) {
                    var j = i + 1
                    while (j < n && (letter(u[j]) || digit(u[j]) || u[j] == '-')) j++
                    if (j > i + 1) { emit(i, j, Kind.Attribute); i = j; prev = 'a'; continue }
                }
                emit(i, i + 1, if (fam == Family.Markup && (c == '<' || c == '>' || c == '/' && inTag)) Kind.Comment else Kind.Plain)
                if (!(c == '-' && fam == Family.Yaml)) lineStart = false
                prev = c
                i++
            }
        }

        fun kind(a: Int, b: Int, prev: Char, inTag: Boolean, lineStart: Boolean): Kind {
            val w = u.substring(a, b); val next = after(b)
            return when (fam) {
                Family.Shell -> when {
                    w.startsWith("-") -> Kind.Attribute
                    w in keywords -> { commandNext = w !in notCommand; Kind.Keyword }
                    u.getOrNull(b) == '=' -> { commandNext = false; Kind.Variable }
                    commandNext -> { commandNext = false; Kind.Function }
                    else -> Kind.Plain
                }
                Family.Json -> if (w in lang.constants) Kind.Number else Kind.Plain
                Family.Yaml -> if (next == ':' || next == '=') (if (lineStart || prev == ' ' || prev == '-') Kind.Property else Kind.Plain) else if (w.lowercase() in lang.constants) Kind.Number else Kind.Plain
                Family.Markup -> if (prev == '<' || prev == '/') (if (inTag) Kind.Keyword else Kind.Plain) else if (inTag) Kind.Attribute else Kind.Plain
                Family.Css -> if (next == ':' && (!w.startsWith("-") || w.startsWith("--"))) Kind.Property else if (prev == '.' || prev == '#') Kind.Type else if (w in keywords) Kind.Keyword
                    else if (next == '(') Kind.Function else Kind.Plain
                Family.Sql -> if (w.lowercase() in keywords) Kind.Keyword else if (w.lowercase() in lang.constants) Kind.Number else if (next == '(') Kind.Function else Kind.Plain
                else -> {
                    val upper = u[a] in 'A'..'Z' && lang.capitalTypes
                    if ((if (lang.caseInsensitive) w.lowercase() else w) in keywords) Kind.Keyword else if (w in lang.constants) Kind.Number else if (prev == '@' || prev == '#') Kind.Attribute
                    else if (next == '(') (if (upper && prev != '.') Kind.Type else Kind.Function) else if (upper && b - a > 1) Kind.Type else Kind.Plain
                }
            }
        }

        /** Past the closing quote, or to the line's end (the text's, for strings that may run on). */
        fun stringEnd(i: Int, q: Char): Int {
            if (lang.triple && u.getOrNull(i + 1) == q && u.getOrNull(i + 2) == q) return u.indexOf("$q$q$q", i + 3).let { if (it < 0) n else it + 3 }
            // Where three quotes are for many lines, one is for a line: a stray one mustn't color the rest.
            val multi = !lang.triple && q in lang.multiline || fam == Family.Shell; val raw = fam == Family.Shell && q == '\''
            var j = i + 1
            while (j < n) {
                val d = u[j]
                if (d == '\\' && lang.interpolates && u.getOrNull(j + 1) == '(') { j = pastParens(j + 1); continue }
                if (d == '\\' && !raw) { j += 2; continue }
                if (d == q) return j + 1
                if (d == '\n' && !multi) return j
                j++
            }
            return n
        }

        /** Past the bracket that closes the one at i, on the same line; strings in there are skipped. */
        fun pastParens(i: Int): Int {
            var j = i; var deep = 0
            while (j < n && u[j] != '\n') {
                if (u[j] == '(') deep++
                if (u[j] == ')' && --deep == 0) return j + 1
                if (u[j] == '"') { j = stringEnd(j, '"'); continue }
                j++
            }
            return j
        }

        /** The word after << that ends the text, null for <<< and the like. */
        fun heredoc(from: Int): String? {
            var i = from
            if (i < n && u[i] in "-~") i++
            while (i < n && u[i] == ' ') i++
            if (i < n && u[i] in "'\"\\") i++
            var j = i
            while (j < n && (letter(u[j]) || digit(u[j]))) j++
            return if (j > i && letter(u[i])) u.substring(i, j) else null
        }

        fun heredocEnd(from: Int, word: String): Int {
            var a = from
            while (a < n) { val b = lineEnd(a); if (u.substring(a, b).trimStart(' ', '\t') == word) return b; a = b + 1 }
            return n
        }

        fun variableEnd(i: Int): Int {
            var j = i + 1
            if (j >= n) return j
            if (u[j] == '{') { while (j < n && u[j] != '}') j++; return minOf(j + 1, n) }
            if (u[j] in "?#@*!$0123456789") return j + 1
            while (j < n && (letter(u[j]) || digit(u[j]))) j++
            return j
        }

        fun shellString(a: Int, b: Int, emit: (Int, Int, Kind) -> Unit) {
            var i = a; var from = a
            while (i < b) {
                if (u[i] == '\\') { i += 2; continue }
                if (u[i] == '$') { val stop = minOf(variableEnd(i), b); if (stop > i + 1) { emit(from, i, Kind.Text); emit(i, stop, Kind.Variable); i = stop; from = i; continue } }
                i++
            }
            emit(from, b, Kind.Text)
        }
    }
}

/**
 * Code cut into pieces of some forty lines, each a text of its own: one that's being written draws only its last piece anew, whatever its length.
 */
class CodePieces(private val lang: Syntax.Lang?) {
    private var text = ""
    private var from = 0
    private val done = ArrayList<AnnotatedString>()

    /** The pieces of code that has grown at its end. */
    fun grow(code: String): List<AnnotatedString> {
        if (!code.startsWith(text)) { done.clear(); from = 0 }
        text = code
        while (true) {
            var end = from; var lines = 0
            while (lines < LINES) { val nl = code.indexOf('\n', end); if (nl < 0) break; end = nl + 1; lines++ }
            if (lines < LINES || end >= code.length) break
            // The pieces are colored each by itself, so none ends inside a comment or a string of many lines, unless that goes on and on
            val spans = lang?.let { Syntax.spans(code.substring(from), it) }.orEmpty()
            var cut = end - from
            while (cut < MOST && spans.any { (it.kind == Syntax.Kind.Comment || it.kind == Syntax.Kind.Text) && cut - 1 in it.from..<it.to }) {
                val nl = code.indexOf('\n', from + cut); if (nl < 0 || nl + 1 >= code.length) { cut = -1; break }; cut = nl + 1 - from
            }
            if (cut < 0) break
            done += Syntax.colored(code.substring(from, from + cut - 1), lang)
            from += cut
        }
        return done + Syntax.colored(code.substring(from), lang)
    }

    companion object {
        private const val LINES = 40
        private const val MOST = 8000

        fun whole(code: String, lang: Syntax.Lang?): List<AnnotatedString> {
            val all = Syntax.colored(code, lang); val out = ArrayList<AnnotatedString>(); var a = 0
            while (true) {
                var end = a; var lines = 0
                while (lines < LINES) { val nl = code.indexOf('\n', end); if (nl < 0) break; end = nl + 1; lines++ }
                if (lines < LINES || end >= code.length) { out += all.subSequence(a, code.length); return out }
                out += all.subSequence(a, end - 1)
                a = end
            }
        }
    }
}
