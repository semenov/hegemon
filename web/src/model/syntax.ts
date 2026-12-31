// Syntax colors for code, carried over from Syntax.kt and Syntax.swift (change all three): a small tokenizer per language family, no grammar. Unknown
// languages stay plain, since logs and output shouldn't be colored at random.

export type Kind = "plain" | "keyword" | "type" | "function" | "text" | "number" | "comment" | "attribute" | "property" | "variable" | "added" | "removed" | "hunk"
type Family = "code" | "shell" | "json" | "yaml" | "markup" | "css" | "sql" | "diff" | "markdown"
type Given = {
  family?: Family; keywords?: string; constants?: string; comments?: string[]; block?: [string, string] | null; quotes?: string
  /** Quotes whose strings may run over lines. */
  multiline?: string
  triple?: boolean; capitalTypes?: boolean; caseInsensitive?: boolean
  /** Swift's "\\(…)", which may have strings of its own in it. */
  interpolates?: boolean
}
export type Lang = Omit<Required<Given>, "keywords" | "constants"> & { keywords: Set<string>; constants: Set<string> }

const table: [string, Given][] = [
  ["swift", { keywords: "import let var func struct class enum protocol extension actor init deinit self Self super if else guard switch case default for in while repeat return break continue fallthrough throw throws rethrows try catch do defer async await where is as some any private fileprivate internal public open static final lazy weak unowned mutating nonmutating override convenience required inout typealias associatedtype subscript get set willSet didSet nonisolated isolated sending consuming borrowing macro indirect operator precedencegroup", quotes: "\"", multiline: "\"", triple: true, interpolates: true }],
  ["go golang", { keywords: "package import func var const type struct interface map chan go defer if else for range switch case default select return break continue fallthrough goto string int int8 int16 int32 int64 uint uint8 uint16 uint32 uint64 uintptr byte rune float32 float64 complex64 complex128 bool error any make new len cap append copy delete panic recover close", constants: "true false nil iota", quotes: "\"'`", multiline: "`" }],
  ["python py python3", { keywords: "def class return if elif else for while in not and or is import from as with try except finally raise pass break continue lambda yield global nonlocal del assert async await match case self cls print", constants: "True False None", comments: ["#"], block: null, quotes: "\"'", multiline: "\"'", triple: true }],
  ["javascript js jsx typescript ts tsx mjs cjs node", { keywords: "const let var function return if else for while do switch case default break continue new delete typeof instanceof in of class extends super this import export from as default async await yield try catch finally throw void interface type enum implements public private protected readonly static abstract declare namespace keyof satisfies string number boolean unknown never any", constants: "true false null undefined NaN Infinity", quotes: "\"'`", multiline: "`" }],
  ["rust rs", { keywords: "fn let mut const static struct enum trait impl for in while loop if else match return break continue pub crate mod use super self Self as where type unsafe async await move ref dyn box extern i8 i16 i32 i64 i128 isize u8 u16 u32 u64 u128 usize f32 f64 bool char str", constants: "true false None Some Ok Err", quotes: "\"" }],
  ["c h cpp c++ cc hpp cxx objc objective-c m mm objectivec", { keywords: "if else for while do switch case default break continue return goto struct enum union typedef const static extern volatile inline sizeof void int char short long float double signed unsigned bool auto register class public private protected virtual override template typename namespace using new delete this throw try catch operator friend constexpr nullptr include define ifdef ifndef endif pragma import interface implementation end property self super id instancetype nonatomic strong weak readonly assign copy", constants: "true false NULL nullptr nil YES NO" }],
  ["java kotlin kt kts scala dart csharp cs c#", { keywords: "class interface enum object record struct fun fn val var def void int long short byte float double boolean bool char string if else for foreach while do when switch case default return break continue new this super import package using namespace public private protected internal static final abstract open override sealed data companion suspend async await try catch finally throw throws extends implements is as in out lateinit by get set readonly const let late required typeof", constants: "true false null", quotes: "\"'", multiline: "\"", triple: true }],
  ["ruby rb", { keywords: "def end class module if elsif else unless case when while until for in do return yield begin rescue ensure raise require require_relative include extend attr_accessor attr_reader self super then and or not puts lambda proc", constants: "true false nil", comments: ["#"], block: null }],
  ["lua", { keywords: "local function end if then elseif else for in do while repeat until return break and or not", constants: "true false nil", comments: ["--"], block: ["--[[", "]]"] }],
  ["php", { keywords: "function class public private protected static return if else elseif foreach for while as new echo use namespace extends implements try catch throw array fn match", constants: "true false null", comments: ["//", "#"] }],
  ["bash sh zsh shell console shell-session shellsession fish terminal ksh", { family: "shell", keywords: "if then else elif fi for in do done while until case esac function return local export readonly set unset source exit break continue shift eval exec trap", constants: "", comments: ["#"], block: null, capitalTypes: false }],
  ["dockerfile docker", { family: "shell", keywords: "FROM RUN CMD COPY ADD ENV ARG WORKDIR EXPOSE ENTRYPOINT USER VOLUME LABEL AS HEALTHCHECK SHELL", constants: "", comments: ["#"], block: null, capitalTypes: false }],
  ["makefile make mk", { family: "shell", keywords: "ifeq ifneq ifdef ifndef else endif include define endef export", constants: "", comments: ["#"], block: null, capitalTypes: false }],
  ["json jsonc json5 geojson", { family: "json", constants: "true false null", quotes: "\"", capitalTypes: false }],
  ["yaml yml toml ini conf properties env dotenv", { family: "yaml", constants: "true false null yes no on off ~", comments: ["#", ";"], block: null, capitalTypes: false }],
  ["html xml svg plist xhtml vue svelte jsx-html", { family: "markup", constants: "", comments: [], block: ["<!--", "-->"], capitalTypes: false }],
  ["css scss sass less", { family: "css", keywords: "important media import keyframes supports font-face include mixin extend use", constants: "", capitalTypes: false }],
  ["sql postgres postgresql mysql sqlite psql", { family: "sql", keywords: "select from where and or not in is null as join left right inner outer full cross on group by order having limit offset insert into values update set delete create table index view drop alter add column primary key foreign references unique default constraint distinct union all case when then else end exists between like ilike asc desc returning with begin commit rollback transaction integer int bigint text varchar boolean timestamp timestamptz date serial real blob count sum avg min max coalesce if replace pragma", constants: "true false", comments: ["--"], capitalTypes: false, caseInsensitive: true }],
  ["markdown md mdx mdown mkd", { family: "markdown" }],
  ["graphql gql", { keywords: "type query mutation subscription fragment on input enum interface union scalar schema directive extend implements", comments: ["#"], block: null, quotes: "\"", multiline: "\"", triple: true }],
  ["proto protobuf", { keywords: "syntax package import option message enum service rpc returns repeated optional required oneof map reserved stream string bytes bool int32 int64 uint32 uint64 sint32 sint64 fixed32 fixed64 float double" }],
  ["hcl tf terraform", { keywords: "resource data variable output module provider terraform locals for in if for_each count dynamic", comments: ["#", "//"], quotes: "\"" }],
  ["elixir ex exs", { keywords: "def defp defmodule defmacro defstruct do end if else unless case cond with fn when use import alias require raise rescue try after for in and or not", constants: "true false nil", comments: ["#"], block: null, quotes: "\"'", multiline: "\"", triple: true }],
  ["haskell hs", { keywords: "module where import qualified as hiding data newtype type class instance deriving let in case of if then else do forall", constants: "True False", comments: ["--"], block: ["{-", "-}"], quotes: "\"" }],
  ["zig", { keywords: "const var fn pub struct enum union error if else while for switch return break continue defer errdefer try catch orelse comptime inline extern export test unreachable usize isize void bool u8 u16 u32 u64 i32 i64 f32 f64", constants: "true false null undefined", block: null }],
  ["r julia jl", { keywords: "function if else elseif for while repeat in next break return library require end begin let struct mutable module using import const do", constants: "TRUE FALSE NULL NA true false nothing", comments: ["#"], block: null }],
  ["perl pl pm", { keywords: "my our local sub use no package if elsif else unless while until for foreach return last next die print require qw", constants: "", comments: ["#"], block: null }],
  ["powershell ps1 psm1", { keywords: "function param if else elseif foreach for while switch return try catch finally throw begin process end in", constants: "", comments: ["#"], block: ["<#", "#>"], caseInsensitive: true }],
  ["nix", { keywords: "let in with inherit rec if then else assert import", comments: ["#"], quotes: "\"", multiline: "\"" }],
  ["diff patch udiff", { family: "diff" }],
]

const words = (s: string) => new Set(s.split(" ").filter(Boolean))
const langs = new Map<string, Lang>()
for (const [names, g] of table) {
  const l: Lang = { family: "code", comments: ["//"], block: ["/*", "*/"], quotes: "\"'", multiline: "", triple: false, capitalTypes: true, caseInsensitive: false, interpolates: false, ...g,
    keywords: words(g.keywords ?? ""), constants: words(g.constants ?? "true false null nil") }
  if (l.caseInsensitive) l.keywords = new Set([...l.keywords].map(w => w.toLowerCase()))
  for (const n of names.split(" ")) langs.set(n, l)
}
export const lang = (name: string): Lang | undefined => langs.get(name.trim().split(" ")[0].toLowerCase())

const byName: Record<string, string> = {}, byEnding: Record<string, string> = {}
const all = (to: Record<string, string>, is: string, names: string) => { for (const n of names.split(" ")) to[n] = is }
all(byName, "dockerfile", "dockerfile containerfile"); all(byName, "makefile", "makefile gnumakefile")
all(byName, "bash", ".zshrc .bashrc .profile .zprofile .bash_profile .envrc go.mod procfile justfile"); all(byName, "ruby", "gemfile podfile rakefile fastfile brewfile")
all(byName, "json", "package.resolved .prettierrc .babelrc .eslintrc .swiftformat")
all(byName, "ini", ".gitignore .gitattributes .dockerignore .npmignore .editorconfig .gitmodules codeowners cargo.lock poetry.lock uv.lock")
all(byEnding, "json", "jsonl ndjson webmanifest ipynb code-workspace xcstrings map")
all(byEnding, "html", "entitlements storyboard xib htm xsd xsl csproj props rss xcscheme xcworkspacedata erb ejs hbs astro")
all(byEnding, "ini", "xcconfig cfg service timer socket desktop mod"); all(byEnding, "ts", "mts cts"); all(byEnding, "python", "pyi pyw"); all(byEnding, "kotlin", "gradle groovy")
all(byEnding, "cpp", "hh hxx ino metal glsl wgsl cu"); all(byEnding, "bash", "bats command tool"); all(byEnding, "hcl", "tfvars")

export const endingOf = (path: string) => { const n = path.slice(path.lastIndexOf("/") + 1).toLowerCase(), i = n.lastIndexOf("."); return i < 0 ? "" : n.slice(i + 1) }
export function langOf(path: string): Lang | undefined {
  const name = path.slice(path.lastIndexOf("/") + 1).toLowerCase(), end = endingOf(name)
  if (Object.hasOwn(byName, name)) return lang(byName[name])
  return end ? lang(Object.hasOwn(byEnding, end) ? byEnding[end] : end) : undefined
}

export type Span = { from: number; to: number; kind: Kind }
type Emit = (a: number, b: number, k: Kind) => void

/** Where the text has which color; what's plain isn't named. */
export function spans(s: string, l: Lang): Span[] {
  const out: Span[] = []
  const emit: Emit = (a, b, kind) => {
    const to = Math.min(b, s.length), last = out[out.length - 1]
    if (to <= a || kind === "plain") return
    if (last && last.kind === kind && last.to === a) last.to = to; else out.push({ from: a, to, kind })
  }
  if (l.family === "diff") {
    for (let a = 0; a < s.length;) {
      const b = ends(s, a), has = (p: string) => s.startsWith(p, a)
      emit(a, b, has("+++") || has("---") ? "comment" : has("+") ? "added" : has("-") ? "removed" : has("@@") ? "hunk" : has("diff ") || has("index ") ? "comment" : "plain")
      a = b + 1
    }
  } else if (l.family === "markdown") markdown(s, emit)
  else if (l.family === "markup") {
    // Scripts and styles in a page are in languages of their own
    const piece = (a: number, b: number, l: Lang) => tokens(s.slice(a, b), l, (x, y, k) => emit(x + a, y + a, k))
    let from = 0
    for (const m of s.matchAll(/<(script|style)\b([^>]*)>(.*?)<\/\1\s*>/gis)) {
      const more = m[2].toLowerCase(), a = m.index + m[1].length + m[2].length + 2, b = a + m[3].length
      const is = m[1].toLowerCase() === "style" ? "css" : more.includes("json") ? "json" : more.includes("text/") && !more.includes("javascript") ? "" : "ts"
      if (!is) continue
      piece(from, a, l); piece(a, b, lang(is)!)
      from = b
    }
    piece(from, s.length, l)
  } else tokens(s, l, emit)
  return out
}

const ends = (s: string, from: number) => { const i = s.indexOf("\n", from); return i < 0 ? s.length : i }
const isLetter = (c: string | undefined) => c !== undefined && (c >= "a" && c <= "z" || c >= "A" && c <= "Z" || c === "_" || c >= "\x80")
const isDigit = (c: string | undefined) => c !== undefined && c >= "0" && c <= "9"
const blank = (c: string) => c === " " || c === "\t"

/** Markdown as it's written: headings, lists' marks, quotes, code and links in color. */
function markdown(s: string, emit: Emit) {
  let fence = ""
  for (let a = 0; a < s.length;) {
    const b = ends(s, a), start = a
    let i = a
    while (i < b && blank(s[i])) i++
    const first = i < b ? s[i] : "\n"
    a = b + 1
    if ((first === "`" || first === "~") && i + 2 < b && s[i + 1] === first && s[i + 2] === first && (!fence || fence === first)) { fence = fence ? "" : first; emit(start, b, "comment"); continue }
    if (fence) { emit(start, b, "text"); continue }
    if (first === "#") { emit(start, b, "keyword"); continue }
    if (first === ">") emit(i, ++i, "hunk")
    else if ("*-+".includes(first) && i + 1 < b && s[i + 1] === " ") emit(i, ++i, "text")
    else if (isDigit(first)) {
      let j = i
      while (j < b && isDigit(s[j])) j++
      if (j + 1 < b && s[j] === "." && s[j + 1] === " ") { emit(i, j + 1, "text"); i = j + 1 }
    }
    const next = (c: string, from: number) => { const j = s.indexOf(c, from); return j >= 0 && j < b ? j : -1 }
    while (i < b) {
      const c = s[i]
      if (c === "`") { const j = next("`", i + 1); if (j >= 0) { emit(i, j + 1, "type"); i = j + 1; continue } }
      if (c === "[") {
        const j = next("]", i), k = j >= 0 && s[j + 1] === "(" ? next(")", j) : -1
        if (k >= 0) { emit(i, j + 1, "property"); emit(j + 1, k + 1, "comment"); i = k + 1; continue }
      }
      if (c === "*" && s[i + 1] === "*") { const j = s.indexOf("**", i + 2); if (j >= 0 && j < b - 1) { emit(i, j + 2, "function"); i = j + 2; continue } }
      if (c === "|") emit(i, i + 1, "comment")
      i++
    }
  }
}

const shellStop = " \t\n;|&()<>=\"'`$"
const notCommand = new Set(["in", "function", "local", "export", "readonly", "case", "for", "select", "unset"])

function tokens(u: string, l: Lang, emit: Emit) {
  const fam = l.family, n = u.length, shell = fam === "shell", yaml = fam === "yaml", markup = fam === "markup", css = fam === "css"
  const quotes = shell || yaml || markup || css || fam === "sql" ? l.quotes + "\"'" : l.quotes
  let commandNext = true, i = 0, inTag = false, lineStart = true, prev = "\n"
  let texts: string[] = [] // the shell's texts (<<EOF) that begin at the next line

  const after = (j: number): string | undefined => { while (j < n && blank(u[j])) j++; return u[j] }

  /** Past the closing quote, or to the line's end (the text's, for strings that may run on). */
  const stringEnd = (i: number, q: string): number => {
    if (l.triple && u[i + 1] === q && u[i + 2] === q) { const e = u.indexOf(q + q + q, i + 3); return e < 0 ? n : e + 3 }
    // Where three quotes are for many lines, one is for a line: a stray one mustn't color the rest
    const multi = !l.triple && l.multiline.includes(q) || shell, raw = shell && q === "'"
    let j = i + 1
    while (j < n) {
      const d = u[j]
      if (d === "\\" && l.interpolates && u[j + 1] === "(") { j = pastParens(j + 1); continue }
      if (d === "\\" && !raw) { j += 2; continue }
      if (d === q) return j + 1
      if (d === "\n" && !multi) return j
      j++
    }
    return n
  }
  /** Past the bracket that closes the one at i, on the same line; strings in there are skipped. */
  const pastParens = (j: number): number => {
    let deep = 0
    while (j < n && u[j] !== "\n") {
      if (u[j] === "(") deep++
      if (u[j] === ")" && --deep === 0) return j + 1
      if (u[j] === '"') { j = stringEnd(j, '"'); continue }
      j++
    }
    return j
  }
  /** The word after << that ends the text, none for <<< and the like. */
  const heredoc = (i: number): string => {
    if (u[i] === "-" || u[i] === "~") i++
    while (u[i] === " ") i++
    if (i < n && "'\"\\".includes(u[i])) i++
    let j = i
    while (isLetter(u[j]) || isDigit(u[j])) j++
    return j > i && isLetter(u[i]) ? u.slice(i, j) : ""
  }
  const heredocEnd = (a: number, word: string): number => {
    while (a < n) { const b = ends(u, a); if (u.slice(a, b).replace(/^[ \t]+/, "") === word) return b; a = b + 1 }
    return n
  }
  const variableEnd = (i: number): number => {
    let j = i + 1
    if (j >= n) return j
    if (u[j] === "{") { while (j < n && u[j] !== "}") j++; return Math.min(j + 1, n) }
    if ("?#@*!$0123456789".includes(u[j])) return j + 1
    while (isLetter(u[j]) || isDigit(u[j])) j++
    return j
  }
  const shellString = (a: number, b: number) => {
    let i = a, from = a
    while (i < b) {
      if (u[i] === "\\") { i += 2; continue }
      if (u[i] === "$") { const stop = Math.min(variableEnd(i), b); if (stop > i + 1) { emit(from, i, "text"); emit(i, stop, "variable"); i = from = stop; continue } }
      i++
    }
    emit(from, b, "text")
  }
  const kind = (a: number, b: number): Kind => {
    const w = u.slice(a, b), next = after(b)
    switch (fam) {
      case "shell":
        if (w.startsWith("-")) return "attribute"
        if (l.keywords.has(w)) { commandNext = !notCommand.has(w); return "keyword" }
        if (u[b] === "=") { commandNext = false; return "variable" }
        if (commandNext) { commandNext = false; return "function" }
        return "plain"
      case "json": return l.constants.has(w) ? "number" : "plain"
      case "yaml": return next === ":" || next === "=" ? lineStart || prev === " " || prev === "-" ? "property" : "plain" : l.constants.has(w.toLowerCase()) ? "number" : "plain"
      case "markup": return prev === "<" || prev === "/" ? inTag ? "keyword" : "plain" : inTag ? "attribute" : "plain"
      case "css": return next === ":" && (!w.startsWith("-") || w.startsWith("--")) ? "property" : prev === "." || prev === "#" ? "type" : l.keywords.has(w) ? "keyword" : next === "(" ? "function" : "plain"
      case "sql": return l.keywords.has(w.toLowerCase()) ? "keyword" : l.constants.has(w.toLowerCase()) ? "number" : next === "(" ? "function" : "plain"
    }
    const upper = u[a] >= "A" && u[a] <= "Z" && l.capitalTypes
    return l.keywords.has(l.caseInsensitive ? w.toLowerCase() : w) ? "keyword" : l.constants.has(w) ? "number" : prev === "@" || prev === "#" ? "attribute"
      : next === "(" ? upper && prev !== "." ? "type" : "function" : upper && b - a > 1 ? "type" : "plain"
  }

  while (i < n) {
    const c = u[i]
    if (c === "\n") {
      i++
      for (const w of texts) { const stop = heredocEnd(i, w); emit(i, stop, "text"); i = stop }
      texts = []; commandNext = true; lineStart = true; prev = c
      continue
    }
    if (blank(c)) { while (i < n && blank(u[i])) i++; prev = " "; continue }
    if (l.block && !shell && u.startsWith(l.block[0], i)) {
      const e = u.indexOf(l.block[1], i + l.block[0].length), stop = e < 0 ? n : e + l.block[1].length
      emit(i, stop, "comment"); i = stop
      continue
    }
    const line = css ? undefined : l.comments.find(m => u.startsWith(m, i))
    if (line && (line !== "#" || !shell || " \t\n;".includes(prev))) { const stop = ends(u, i); emit(i, stop, "comment"); i = stop; continue }
    if (shell && c === "<" && u[i + 1] === "<") { const w = heredoc(i + 2); if (w) texts.push(w) }
    // [a section] of TOML or an .ini
    if (yaml && lineStart && prev === "\n" && c === "[" && u[ends(u, i) - 1] === "]") { const stop = ends(u, i); emit(i, stop, "type"); i = stop; continue }
    // An apostrophe in a page's words or in YAML's bare ones begins no string
    if (quotes.includes(c) && (!markup || inTag) && (!yaml || !isLetter(prev) && !isDigit(prev))) {
      const stop = stringEnd(i, c)
      if (shell && c === '"') shellString(i, stop); else emit(i, stop, fam === "json" && after(stop) === ":" ? "property" : "text")
      i = stop; commandNext = false; lineStart = false; prev = '"'
      continue
    }
    if (shell && c === "$" && i + 1 < n) {
      if (u[i + 1] === "(") { emit(i, i + 2, "variable"); i += 2; commandNext = true; continue }
      const stop = variableEnd(i)
      if (stop > i + 1) { emit(i, stop, "variable"); i = stop; prev = "a"; continue }
    }
    const next = u[i + 1], number = isDigit(c) || c === "." && isDigit(next) || css && c === "#" && next !== undefined && /[0-9a-fA-F]/.test(next)
    if (number && (!markup || inTag) && !isLetter(prev) && !isDigit(prev) && !(shell && prev === "-")) {
      let j = i + 1
      while (j < n && (isLetter(u[j]) && u[j] < "\x80" || isDigit(u[j]) || u[j] === "." || u[j] === "%")) j++
      emit(i, j, "number"); i = j; prev = "0"; commandNext = false; lineStart = false
      continue
    }
    if (isLetter(c) || css && c === "-" || shell && "-./~".includes(c)) {
      let j = i + 1
      while (j < n) {
        const d = u[j]
        if (!(isLetter(d) || isDigit(d) || css && d === "-" || markup && (d === "-" || d === ":") || yaml && (d === "-" || d === ".") || shell && !shellStop.includes(d))) break
        j++
      }
      emit(i, j, kind(i, j)); i = j; prev = "a"; lineStart = false
      continue
    }
    if (markup) { if (c === "<") inTag = true; if (c === ">") inTag = false }
    if (shell) { if ("|;&(`".includes(c)) commandNext = true; if (c === "=") commandNext = false }
    if (c === "@" && (fam === "code" || css)) {
      let j = i + 1
      while (isLetter(u[j]) || isDigit(u[j]) || u[j] === "-") j++
      if (j > i + 1) { emit(i, j, "attribute"); i = j; prev = "a"; continue }
    }
    if (markup && (c === "<" || c === ">" || c === "/" && inTag)) emit(i, i + 1, "comment")
    if (!(c === "-" && yaml)) lineStart = false
    prev = c
    i++
  }
}
