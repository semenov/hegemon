import { type KeyboardEvent, type ReactNode, useEffect, useMemo, useRef, useState } from "react"
import { goBack, hrefOf, PATIENCE, type Route, why } from "../app.ts"
import { filesOf, OpenedFile, type ProjectFiles } from "../files.ts"
import { countOf, type FileRow, type FileState, isDocument, type RepoState, splitPath, stateLetter, stateWords } from "../model/files.ts"
import { sizeWords } from "../model/kinds.ts"
import { many, tr } from "../model/language.ts"
import { sheetOf } from "../model/sheet.ts"
import { endingOf, langOf } from "../model/syntax.ts"
import { CodeView } from "./code.tsx"
import { Icon, type Sign } from "./icons.tsx"
import { type Act, Held, MenuPress } from "./menu.tsx"
import { copied, Empty, IconPress } from "./parts.tsx"
import { Around, Text } from "./prose.tsx"
import { useApp, useEvery, useWatched, useWide } from "./use.ts"
import { Fresh, WritesAbout } from "./writes.tsx"

// A project's files (docs/files.md; FilesPage.kt, FilePage.kt): the branch, the tree with what git says of each, a search by name, and the file itself. Only to look at, and to write about its lines.
// On a phone as FilesPage.swift and FilePage.swift have it, what has changed a page of its own; on a wide window the list with two tabs, and the file beside it.

export const FilesPill = ({ project, small }: { project: string; /** Its sign alone: there are others beside it. */ small?: boolean }) => <a className="pill" href={hrefOf({ at: "files", project })} title={tr("Files", "Файлы")} aria-label={tr("The project's files", "Файлы проекта")}><Icon of="folder" size={15} color="var(--violet)" />{!small && <span className="pill-word">{tr("Files", "Файлы")}</span>}</a>

type At = Route & { at: "files" }

/** The list, and beside it, where there's room, the file. */
export function FilesPage({ route }: { route: At }) {
  const app = useWatched(useApp()), two = useWide(800), files = useWatched(filesOf(app, route.project)), { project, path } = route
  useEvery(4000, files, () => files.look())
  // A file opened from what has changed leaves that list where it is
  useEffect(() => { if (!path) { files.only = route.only ? "changed" : "all"; files.changed() } }, [files, path, route.only])
  const list = files.only === "changed" && (path || route.only) || route.only ? "changed" : "all"
  return <>
    {(two || !path) && <section className={"pane " + (two ? "files-list" : "leaf-page")}>
      <header><IconPress of="left" label={tr("Back", "Назад")} onClick={() => goBack(two || list === "all" ? app.placeOf(project) : { at: "files", project })} /><div className="head-name"><h1 className="cut">{two || list === "all" ? project : tr("Changed", "Изменения")}</h1></div></header>
      {two && <GitHead files={files} list={list} />}
      {list === "changed" ? <Changed files={files} on={path} /> : <Tree files={files} on={path} head={!two} />}
    </section>}
    {path ? <FilePane key={path + !!route.was} files={files} path={path} was={!!route.was} back={!two} />
      : two && <main className="pane empty-pane"><Empty title={tr("Choose a file", "Выберите файл")} words={tr("It opens here.", "Он откроется здесь.")} /></main>}
  </>
}

/** The branch, and the way to what's changed. Nothing in a project without git. */
function GitHead({ files, list }: { files: ProjectFiles; list: "all" | "changed" }) {
  const own = files.git.repos.find(r => !r.path), n = files.git.changed, { project } = files
  if (!own && !n && list === "all") return null
  return <div className="git-head">
    {own && <Branch of={own} />}
    <nav className="tabs"><a className={list === "all" ? "on" : ""} aria-current={list === "all" ? "page" : undefined} href={hrefOf({ at: "files", project })}>{tr("All files", "Все файлы")}</a>
      <a className={list === "changed" ? "on" : ""} aria-current={list === "changed" ? "page" : undefined} href={hrefOf({ at: "files", project, only: true })}>{tr("Changed", "Изменения")} {n > 0 && <b className="git-changed">{n}</b>}</a></nav>
  </div>
}
/** On a phone over the tree, and goes up with it: the branch, and a way to the page with what's changed. */
function GitLine({ files }: { files: ProjectFiles }) {
  const own = files.git.repos.find(r => !r.path), n = files.git.changed
  if (!own && !n) return null
  return <div className="git-line">{own && <Branch of={own} />}
    {n ? <a className="at-end" href={hrefOf({ at: "files", project: files.project, only: true })}>{tr("Changed", "Изменения")} <b className="git-changed">{n}</b></a> : <span className="at-end muted">{tr("No changes", "Изменений нет")}</span>}</div>
}
export const Branch = ({ of }: { of: Pick<RepoState, "branch" | "commit"> }) => {
  const words = of.branch ?? (of.commit ? tr(`commit ${of.commit}`, `коммит ${of.commit}`) : tr("no commits yet", "коммитов ещё нет"))
  return <span className="branch" title={words}><Icon of="branch" size={13} color="var(--violet)" /><span className="cut">{words}</span></span>
}
export const StateLetter = ({ of }: { of: FileState }) => <span className={"letter git-" + of} role="img" aria-label={stateWords(of)} title={stateWords(of)}>{stateLetter[of]}</span>

/** What a long press on a file has. */
export function useFileActs(): (path: string) => Act[] {
  const app = useApp()
  return path => [{ name: tr("Copy the path", "Скопировать путь"), of: "copy", go: () => { navigator.clipboard?.writeText(path).then(() => app.tell(tr("Copied", "Скопировано")), () => {}) } }]
}

function Tree({ files, on, head }: { files: ProjectFiles; on?: string; head: boolean }) {
  const app = useApp(), acts = useFileActs(), { project } = files, [q, set] = useState(""), [found, find] = useState<{ q: string; files: { path: string; secret?: boolean }[]; more: boolean }>(), [no, say] = useState(""), ask = q.trim()
  useEffect(() => {
    if (!ask) { find(undefined); say(""); return }
    let over = false
    const t = setTimeout(() => files.find(ask).then(f => { if (!over) { find({ q: ask, ...f }); say("") } }, e => { if (!over) say(why(e)) }), 200)
    return () => { over = true; clearTimeout(t) }
  }, [ask, files])
  // Arrows, as in any tree
  const keys = (e: KeyboardEvent<HTMLElement>) => {
    const all = [...e.currentTarget.querySelectorAll<HTMLElement>(".entry")], i = all.indexOf(document.activeElement as HTMLElement), here = all[i]
    if (e.key === "ArrowDown" || e.key === "ArrowUp") { e.preventDefault(); all[Math.max(0, Math.min(all.length - 1, i + (e.key === "ArrowDown" ? 1 : -1)))]?.focus() }
    else if (here && (e.key === "ArrowRight" && here.ariaExpanded === "false" || e.key === "ArrowLeft" && here.ariaExpanded === "true")) here.click()
  }
  const hint = (s: string) => <p className="muted pad">{s}</p>
  return <>
    <label className="find"><Icon of="search" size={15} color="var(--muted)" /><input type="search" value={q} onChange={e => set(e.target.value)} placeholder={tr("Find a file by name", "Найти файл по имени")} aria-label={tr("Find a file by name", "Найти файл по имени")} onKeyDown={e => { if (e.key === "Escape") set("") }} />{q && <button aria-label={tr("Clear", "Очистить")} onClick={() => set("")}><Icon of="crossFull" size={17} color="var(--muted)" /></button>}</label>
    <Held className="entries" onKeyDown={keys} acts={acts}>
      {head && !ask && <GitLine files={files} />}
      {ask ? no ? hint(no) : !found ? <Wait /> : <>
        {!found.files.length && hint(tr("No such file", "Такого файла нет"))}
        {found.files.map(f => <PathRow key={f.path} path={f.path} state={files.git.states.get(f.path)} secret={f.secret} on={f.path === on} href={hrefOf({ at: "files", project, path: f.path, was: files.git.states.get(f.path) === "deleted" })} />)}
        {found.more && hint(tr("There are more: add a word", "Есть ещё: добавьте слово"))}
      </> : files.rows.length ? files.rows.map(r => <TreeRow key={r.path} r={r} project={project} on={r.path === on} toggle={() => files.toggle(r.path)} />)
        : files.problem ? hint(files.problem) : !files.loaded || app.link.state !== "online" ? <Wait /> : hint(tr("The folder is empty", "Папка пуста"))}
    </Held>
  </>
}
const Wait = () => <div className="wait"><span className="spinner big" /></div>

function TreeRow({ r, project, on, toggle }: { r: FileRow; project: string; on: boolean; toggle(): void }) {
  const indent = { "--deep": Math.min(r.depth, 12) } as object
  if (r.more) return <p className="muted small entry entry-more" style={indent}>{tr(`And ${r.more} more, not shown`, `И ещё ${r.more}, здесь не показаны`)}</p>
  const inside: ReactNode = <>
    <span className="turn-to">{r.loading ? <span className="spinner" /> : r.dir && !r.out && <Icon of={r.open ? "down" : "right"} size={11} color="var(--faint)" />}</span>
    <Icon of={r.out ? "open" : r.dir ? r.repo !== undefined ? "parcel" : r.open ? "folder" : "folderFull" : signOf(r.name, r.secret)} size={15} color={r.dir && !r.dim ? "var(--violet)" : "var(--muted)"} />
    <span className={"entry-name cut" + (r.state ? " git-" + r.state : "")}>{r.name}</span>
    {r.repo && <span className="branch small muted"><Icon of="branch" size={11} /><span className="cut">{r.repo}</span></span>}
    {r.says && <span className="left-out" title={tr("left out of git", "исключено из git")}>gitignore</span>}
    {r.out ? <span className="time">{tr("outside", "вне проекта")}</span> : r.dir ? r.inside > 0 && !r.state && <span className="inside-n" title={tr(`Changed inside: ${r.inside}`, `Изменено внутри: ${r.inside}`)}><i />{r.inside}</span>
      : r.size !== undefined && r.state !== "deleted" && <span className="time size">{sizeWords(r.size)}</span>}
    {r.state && <StateLetter of={r.state} />}
  </>
  const is = "entry in-tree" + (r.dir ? " dir" : "") + (r.dim ? " dim" : "") + (on ? " on" : "")
  if (r.out) return <div className={is} style={indent} title={r.path}>{inside}</div>
  return r.dir ? <button className={is} style={indent} title={r.path} data-hold={r.path} aria-expanded={r.open} onClick={toggle}>{inside}</button>
    : <a className={is} style={indent} title={r.path} data-hold={r.path} aria-current={on ? "page" : undefined} href={hrefOf({ at: "files", project, path: r.path, was: r.state === "deleted" })}>{inside}</a>
}

const signs: [Sign, string][] = [
  ["photo", "png jpg jpeg gif webp heic svg ico icns tif tiff bmp avif"], ["doc", "md markdown txt rtf doc docx log pdf"], ["braces", "json yaml yml toml ini xml plist csv tsv lock conf cfg xcconfig"],
  ["archive", "zip gz tar tgz xz bz2 7z dmg jar rar apk"], ["terminal", "sh bash zsh fish command ps1"], ["film", "mp4 mov m4v webm avi mkv"], ["wave", "mp3 wav m4a aac ogg flac caf"], ["letters", "ttf otf woff woff2"],
]
const signOf = (name: string, secret?: boolean): Sign => secret ? "key" : signs.find(([, all]) => all.split(" ").includes(endingOf(name)))?.[0] ?? (langOf(name) ? "code" : "page")

/** A file outside the tree: its name, and under it the folder. */
export function PathRow({ path, under = "", state, secret, on, href, children }: { path: string; under?: string; state?: FileState; secret?: boolean; on?: boolean; href: string; children?: ReactNode }) {
  const [all, name] = splitPath(path), folder = under && (all + "/").startsWith(under + "/") ? all.slice(under.length + 1) : all
  return <a className={"entry path" + (on ? " on" : "")} aria-current={on ? "page" : undefined} href={href} title={path} data-hold={path}>
    <Icon of={signOf(name, secret)} size={15} color="var(--muted)" />
    <span className="entry-name"><span className={"cut" + (state ? " git-" + state : "")}>{name}</span>{folder && <span className="folder"><bdi>{folder}</bdi></span>}</span>
    {children}{state && <StateLetter of={state} />}
  </a>
}

/** Only what's changed since the last commit, each repository by itself. */
function Changed({ files, on }: { files: ProjectFiles; on?: string }) {
  const { repos, changed } = files.git, { project } = files
  return <Held className="entries" acts={useFileActs()}>
    {repos.filter(countOf).map(r => <section key={r.path}>
      {repos.length > 1 && <div className="part-head"><b className="cut">{r.path || project}</b><Branch of={r} /></div>}
      {r.files.map(f => <PathRow key={f.path} path={f.path} under={r.path} state={f.state} secret={f.secret} on={f.path === on} href={hrefOf({ at: "files", project, path: f.path, was: f.state === "deleted" })} />)}
      {!!r.more && <p className="muted small pad">{tr(`And ${r.more} more, not shown`, `И ещё ${r.more}, здесь не показаны`)}</p>}
    </section>)}
    {!changed && <p className="muted pad">{tr("Nothing has changed since the last commit", "С последнего коммита ничего не изменилось")}</p>}
  </Held>
}

// One file

const linesWords = (n: number) => tr(n === 1 ? "1 line" : `${n} lines`, many(n, "строка", "строки", "строк"))
export const Note = ({ children }: { children: ReactNode }) => <div className="wait"><p className="about muted">{children}</p></div>
/** What the browser doesn't get at all (docs/web-app.md, Who may come in). */
export const Keys = () => <div className="wait"><div className="empty"><Icon of="key" size={28} color="var(--muted)" /><p>{tr("There may be keys or passwords in this file", "В этом файле могут быть ключи или пароли")}</p><p>{tr("It isn't shown in a browser, only in the app.", "В браузере он не показывается, только в приложении.")}</p></div></div>
/** What can't be shown as text: its sign, and what it is. */
export const NotText = ({ name, children }: { name: string; children: ReactNode }) => <div className="wait"><div className="empty"><Icon of={signOf(name)} size={30} color="var(--muted)" /><p>{children}</p></div></div>
/** Under a phone's head: where the file is, and what's said of it. */
export const About = ({ folder, children }: { folder: string; children: ReactNode }) => <div className="about-file"><span className="folder"><bdi>{folder}</bdi></span>{children}</div>
export const StateWord = ({ of }: { of: FileState }) => <span className={"badge git-" + of}>{stateWords(of)}</span>

/** The text for the clipboard, whole: of a long file the rest is fetched first, and Safari lets that be copied only as a promise. */
async function copyWhole(f: OpenedFile) {
  if (!f.next) return navigator.clipboard.writeText(f.text)
  const text = f.whole().then(t => { if (t === undefined) throw new Error(); return new Blob([t], { type: "text/plain" }) })
  return navigator.clipboard.write([new ClipboardItem({ "text/plain": text })])
}
/** What the page has already, as a file for other programs. */
function fileOf(f: OpenedFile): File | undefined {
  if (f.picture) { const [head, data] = f.picture.split(","); return new File([Uint8Array.from(atob(data), c => c.charCodeAt(0))], f.name, { type: head.slice(5, head.indexOf(";")) }) }
  return f.part?.kind === "text" && !f.next && f.text ? new File([f.text], f.name, { type: "text/plain" }) : undefined
}

function FilePane({ files, path, was, back }: { files: ProjectFiles; path: string; was: boolean; back: boolean }) {
  const app = useWatched(useApp()), { project } = files, chat = app.list?.of(project)?.id, box = `files:${project}`, f = useWatched(useMemo(() => new OpenedFile(app, project, path, was), [app, project, path, was])), part = f.part, state = was ? "deleted" : files.git.states.get(path)
  const [source, see] = useState(false), reads = isDocument(path) && !source, [folder, name] = splitPath(path)
  useEvery(3000, f, () => f.load())
  // A commit under the same text: its marks are others
  const before = useRef(state)
  useEffect(() => { if (before.current !== state) { before.current = state; if (f.part?.kind === "text") f.load(true) } }, [state, f])
  const lines = useMemo(() => part?.kind === "text" && !reads ? sheetOf(f.text, langOf(path), part.marks) : undefined, [f.text, part, reads, path])
  const [fresh, tell] = useState(false)
  useEffect(() => { if (!f.updates) return; tell(true); const t = setTimeout(() => tell(false), 2500); return () => clearTimeout(t) }, [f.updates])
  const [done, copy] = copied(), [donePath, copyPath] = copied(), more = f.next ? () => { f.loadNext() } : undefined
  const body = () => {
    switch (part?.kind) {
      case undefined: return f.problem ? <Note>{f.problem}</Note> : <Wait />
      case "text": return !f.text && !f.next ? <Note>{tr("The file is empty", "Файл пустой")}</Note> : lines ? <CodeView lines={lines} more={more} write={chat ? { box, path } : undefined} /> : <Document f={f} more={more} />
      case "picture": return f.picture ? <div className="page picture"><img src={f.picture} alt={name} /></div> : <Note>{tr("The picture can't be shown", "Картинку не показать")}</Note>
      case "secret": return <Keys />
      default: { const end = endingOf(path), kind = end ? end.toUpperCase() : tr("a program or data", "программа или данные"), size = sizeWords(part?.size ?? 0); return <NotText name={name}>{tr(`It isn't text: ${kind}, ${size}`, `Это не текст: ${kind}, ${size}`)}</NotText> }
    }
  }
  const size = part && [lines && !f.next && linesWords(lines.length), sizeWords(part.size)].filter(Boolean).join(" · "), turn = isDocument(path) && part?.kind === "text" && <IconPress of={source ? "doc" : "code"} size={back ? 25 : 18} label={source ? tr("As a document", "Как документ") : tr("Source text", "Исходный текст")} onClick={() => see(!source)} />
  const say = (done: Promise<unknown>) => { done.then(() => app.tell(tr("Copied", "Скопировано")), () => app.tell(tr("Couldn't do that", "Не получилось"))) }
  const acts = (): Act[] => {
    const all: Act[] = [], own = fileOf(f)
    if (part?.kind === "text" && f.text) all.push({ name: tr("Copy the text", "Копировать текст"), of: "copy", go: () => say(copyWhole(f)) })
    all.push({ name: tr("Copy the path", "Скопировать путь"), of: "chain", go: () => say(navigator.clipboard.writeText(path)) })
    if (own && navigator.canShare?.({ files: [own] })) all.push({ name: tr("Share", "Поделиться"), of: "share", go: () => { navigator.share({ files: [own] }).catch(() => { /* closed */ }) } })
    return all
  }
  return <main className={"pane file-pane" + (back ? " leaf-page" : "")}>
    {back ? <><header><IconPress of="left" label={tr("Back", "Назад")} onClick={() => goBack({ at: "files", project, only: files.only === "changed" })} /><h1 className="cut">{name}</h1><div className="head-acts glass">{turn}<MenuPress acts={acts} /></div></header>
      <About folder={folder || project}>{size && <span className="size">{size}</span>}{state && <StateWord of={state} />}</About></> : <header>
      <div className="head-name"><h1 className="cut">{name}</h1><span className="path-line"><span className="folder"><bdi>{folder || project}</bdi></span>
        {size && <span className="faint">{size}</span>}</span></div>
      {state && <StateWord of={state} />}
      {turn}
      {part?.kind === "text" && !!f.text && <IconPress of={done ? "check" : "copy"} label={done ? tr("Copied", "Скопировано") : tr("Copy the text", "Копировать текст")} onClick={async () => { const t = await f.whole(); if (t !== undefined) copy(t) }} />}
      <IconPress of={donePath ? "check" : "clip"} label={donePath ? tr("Copied", "Скопировано") : tr("Copy the path", "Скопировать путь")} onClick={() => copyPath(path)} />
    </header>}
    {body()}
    {fresh && <Fresh of="again">{tr("The file has changed: updated", "Файл изменился: показан новый")}</Fresh>}
    {chat && <WritesAbout at={box} hint={tr("Message to the project's chat", "Сообщение в чат проекта")} went={tr("It's in the project's chat", "Сообщение в чате проекта")}
      send={async (text, enclosed, id) => app.link.call("POST", `/api/chats/${chat}/messages`, { text, client_id: id, ...await app.pack(enclosed) }, { timeout: PATIENCE })} />}
  </main>
}

/** Markdown as an answer looks; the links in it lead to the project's other files. */
function Document({ f, more }: { f: OpenedFile; more?: () => void }) {
  const end = useRef<HTMLDivElement>(null), around = useMemo(() => ({
    href: (src: string) => { const to = f.near(src); return to && to !== f.path ? hrefOf({ at: "files", project: f.project, path: to }) : undefined },
    picture: (src: string, alt: string) => /^[a-z][a-z0-9+.-]*:/i.test(src) ? <span className="file" title={src}>{alt || src}</span> : <Picture project={f.project} path={f.near(src)} alt={alt} />,
  }), [f])
  useEffect(() => {
    if (!more) return
    const o = new IntersectionObserver(all => { if (all.some(x => x.isIntersecting)) more() }, { rootMargin: "2500px" })
    o.observe(end.current!)
    return () => o.disconnect()
  }, [f.text, !more]) // eslint-disable-line
  return <div className="page" tabIndex={0}><div className="page-in document"><Around value={around}><Text of={f.text} /></Around><div ref={end} /></div></div>
}
function Picture({ project, path, alt }: { project: string; path: string; alt: string }) {
  const app = useApp(), f = useWatched(useMemo(() => new OpenedFile(app, project, path), [app, project, path]))
  useEffect(() => { if (path) f.load() }, [f, path])
  return f.picture ? <img className="in-text" src={f.picture} alt={alt} /> : <span className="file" title={path}><Icon of="photo" size={13} /> {alt || splitPath(path)[1]}</span>
}
