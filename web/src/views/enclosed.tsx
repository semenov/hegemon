import { createContext, type ReactNode, useContext, useEffect, useMemo, useRef, useState } from "react"
import { flushSync } from "react-dom"
import { type Look as Looked, type Shown, why } from "../app.ts"
import { isDocument } from "../model/files.ts"
import { type QuestionPicture } from "../model/inbox.ts"
import { type Kind, kindOf, pictureName, placeOf, sizeWords } from "../model/kinds.ts"
import { tr } from "../model/language.ts"
import { filePath, imagePath, itemPath } from "../model/paths.ts"
import { addressOf, type Shot, shotOf } from "../model/pictures.ts"
import { download } from "../net/files.ts"
import { CallError } from "../net/link.ts"
import { Icon } from "./icons.tsx"
import { byTouch } from "./keyboard.ts"
import { Looking } from "./looking.tsx"
import { IconPress, Press } from "./parts.tsx"
import { Text, Words } from "./prose.tsx"
import { useApp, useWatched } from "./use.ts"

// Pictures and files that a message has or a text leads to. The computer gives only those, by the item they're in, so a text has to know whose it is.

const q = encodeURIComponent
/** The requests for what an item, or a task's report, shows and links to. */
export type From = { picture(src: string): string; file(src: string): string }
export const FromContext = createContext<From | null>(null)

export function FromItem({ chat, item, children }: { chat: string; item: string; children: ReactNode }) {
  return <FromContext value={useMemo(() => ({ picture: src => `${itemPath(chat, "picture", item)}&src=${q(src)}`, file: src => filePath(chat, item, src) }), [chat, item])}>{children}</FromContext>
}
export function FromTask({ task, children }: { task: string; children: ReactNode }) {
  return <FromContext value={useMemo(() => ({ picture: src => `/api/tasks/${q(task)}/picture?src=${q(src)}`, file: src => `/api/tasks/${q(task)}/file?src=${q(src)}` }), [task])}>{children}</FromContext>
}

/** A link to a file on the computer: opens over the page. */
export function FileLink({ src, children }: { src: string; children: ReactNode }) {
  const app = useApp(), from = useContext(FromContext), at = placeOf(src)
  return from ? <button className="file" title={src} onClick={e => { e.stopPropagation(); app.show({ file: from.file(src), name: at.name, line: at.line }) }}>{children}</button> : <span className="file" title={src}>{children}</span>
}

// Pictures

/** The picture, once it's near what's seen; `again` asks once more for one that didn't come. */
function usePicture<E extends HTMLElement = HTMLButtonElement>(path: string): { ref: React.RefObject<E | null>; shot?: Shot; trouble?: string; again(): void } {
  const app = useWatched(useApp()), ref = useRef<E>(null), [shot, set] = useState(() => app.pictures.now(path)), [trouble, fail] = useState<string>(), [near, come] = useState(!!shot), [n, more] = useState(0)
  const lost = useRef(false), online = app.link.state === "online"
  useEffect(() => {
    if (near) return
    const eye = new IntersectionObserver(all => { if (all.some(e => e.isIntersecting)) come(true) }, { root: ref.current!.closest(".feed, .page"), rootMargin: "900px" }) // the margin is only the root's, so it has to be what scrolls
    eye.observe(ref.current!)
    return () => eye.disconnect()
  }, [near])
  useEffect(() => {
    if (!near || shot) return
    let over = false
    app.pictures.get(path).then(s => { if (!over) still(ref.current, () => { fail(undefined); set(s) }) },
      e => { if (!over) { lost.current = e instanceof CallError && e.lost; still(ref.current, () => fail(e instanceof CallError ? why(e) : tr("Such a picture can't be shown here", "Такую картинку здесь не показать"))) } })
    return () => { over = true }
  }, [near, path, n])
  // The connection is back
  useEffect(() => { if (online && lost.current) { lost.current = false; more(x => x + 1) } }, [online])
  return { ref, shot, trouble, again: () => { fail(undefined); more(x => x + 1) } }
}

/** What's above the top of what one reads takes its real size, and what one reads stays in its place. */
function still(e: HTMLElement | null, change: () => void) {
  const room = e?.closest(".feed, .page")
  if (!e || !room) return change()
  const was = e.getBoundingClientRect(), above = was.top < room.getBoundingClientRect().top
  flushSync(change)
  if (above) room.scrollTop += e.getBoundingClientRect().bottom - was.bottom
}

/** `w`, `h`: known before it comes. `all`: what's looked through once it's open, this one at `at`. */
export function Picture({ path, alt, w, h, all, at = 0, className, high = 440, shape, send }: { path: string; alt?: string; w?: number; h?: number; all?: Looked["pictures"]; at?: number; className?: string; high?: number; shape?: number; send?: (r: string) => void }) {
  const app = useApp(), { ref, shot, trouble, again } = usePicture(path), W = shot?.w ?? w, H = shot?.h ?? h, name = alt || tr("Picture", "Картинка")
  // A long sheet shows its top: fitted into the height nothing in it could be read
  const sheet = !!W && !!H && !className && W / H < 0.4, size = shape ? { aspectRatio: shape } : className ? undefined : sheet ? { width: "min(100%, 420px)", aspectRatio: "0.8" } : W && H ? { width: `min(100%, ${W}px, ${Math.round(high * W / H)}px)`, aspectRatio: `${W} / ${H}` } : { width: "min(100%, 320px)", height: 200 }
  return <button ref={ref} className={"shot " + (className ?? "") + (sheet ? " long" : "")} style={trouble ? undefined : size} title={alt} aria-label={name} data-look={all?.[at].path ?? path}
    onClick={e => { e.stopPropagation(); if (trouble) again(); else app.show({ pictures: all ?? [{ path, name: alt ?? "" }], at, from: e.currentTarget, send }) }}>
    {shot ? <img src={shot.url} alt={alt ?? ""} draggable={false} /> : trouble ? <span className="picture-out"><Icon of="picture" size={17} /><span>{alt && <b>{alt}: </b>}{trouble}</span></span> : <span className="spinner" />}
    {sheet && shot && <span className="long-all">{tr("Show all", "Показать целиком")}</span>}
  </button>
}

/** One of a message's own. The small one that came with the message gives the place its size and is there at once, without a connection too; the sharp one,
 *  `path`, lies over it once it's here, so nothing moves. `open`: none while the computer doesn't have the message. */
export function SentPicture({ small, path, look, open }: { small: string; path: string; /** What it's looked at by. */ look: string; open?: (from: HTMLElement) => void }) {
  const { ref, shot } = usePicture(path), [late] = useState(!shot)
  return <button ref={ref} disabled={!open} data-look={look} onClick={e => open?.(e.currentTarget)}><img src={small.startsWith("data:image/") ? small : "data:image/jpeg;base64," + small} alt={tr("Picture", "Картинка")} draggable={false} />{shot && <img className={"sharp" + (late ? " late" : "")} src={shot.url} alt="" draggable={false} />}</button>
}

/** `![what](path)` alone on its line. */
export function ProsePicture({ src, alt }: { src: string; alt: string }) {
  const from = useContext(FromContext)
  // Nothing is fetched from the web for a text: a picture there would tell its owner that it was read
  if (!from || /^(?!file:)[a-z][a-z0-9+.-]*:/i.test(src)) return <span className="file" title={src}><Icon of="clip" size={13} /> {alt || src.slice(src.lastIndexOf("/") + 1)}</span>
  return <Picture path={from.picture(src)} alt={alt || placeOf(src).name} />
}

/** A step's or a message's own, by their numbers. */
export function PictureStrip({ chat, item, n }: { chat: string; item: string; n: number }) {
  const all = Array.from({ length: n }, (_, i) => ({ path: imagePath(chat, item, i), name: "" }))
  return n === 1 ? <Picture path={all[0].path} high={320} /> : <div className="strip">{all.map((p, i) => <Picture key={i} path={p.path} all={all} at={i} className="tile" />)}</div>
}

// A question's (docs/inbox.md, Its pictures): one that stands for a ready answer is over that answer, the others belong to the whole question

export const entryPicture = (entry: string, p: QuestionPicture, small = false) => `/api/inbox/picture?id=${q(entry)}&p=${q(p.id)}${small ? "&small=1" : ""}`
const whole = (entry: string, all: QuestionPicture[]) => all.map(p => ({ path: entryPicture(entry, p), name: p.alt ?? p.reply ?? "", reply: p.reply }))
export function QuestionPictures({ entry, of }: { entry: string; of?: QuestionPicture[] }) {
  const some = (of ?? []).filter(p => !p.reply && !p.in_text)
  if (!some.length) return null
  return some.length === 1 ? <Picture path={entryPicture(entry, some[0])} alt={some[0].alt} w={some[0].w} h={some[0].h} />
    : <div className="strip">{some.map((p, i) => <Picture key={p.id} path={entryPicture(entry, p, true)} alt={p.alt} all={whole(entry, some)} at={i} className="tile" />)}</div>
}
/** All of a question's, small, in a row: on a card that is itself pressed. */
export function Thumbs({ entry, of }: { entry: string; of?: QuestionPicture[] }) {
  const all = (of ?? []).filter(p => p?.id), more = all.length - 4
  return all.length ? <div className="entry-thumbs">{all.slice(0, 4).map(p => <Thumb key={p.id} path={entryPicture(entry, p, true)} of={p} />)}{more > 0 && <span className="small muted">+{more}</span>}</div> : null
}
function Thumb({ path, of }: { path: string; of: QuestionPicture }) {
  const { ref, shot } = usePicture<HTMLSpanElement>(path), w = of.w ?? shot?.w ?? 1, h = of.h ?? shot?.h ?? 1
  return <span ref={ref} className="thumb" style={{ width: Math.round(Math.min(200, Math.max(60, 84 * w / Math.max(h, 1)))) }}>{shot && <img src={shot.url} alt={of.alt ?? of.reply ?? ""} draggable={false} />}</span>
}
export function ReplyPicture({ entry, of, at, shape, send }: { entry: string; of: QuestionPicture[]; at: number; shape: number; send?: (r: string) => void }) {
  return <Picture path={entryPicture(entry, of[at], true)} alt={of[at].alt || of[at].reply} all={whole(entry, of)} at={at} className="choice" shape={shape} send={send} />
}

// Over the page

export function Viewer({ of }: { of: Shown }) {
  const app = useApp(), ref = useRef<HTMLDialogElement>(null), close = () => app.show(undefined), leave = useRef<() => void>(undefined), [touch] = useState(byTouch)
  useEffect(() => {
    ref.current?.showModal()
    if (touch) ref.current?.focus() // no button in it is to look picked
    addEventListener("hashchange", close) // the way back of the phone: the page under it is another one
    return () => removeEventListener("hashchange", close)
  }, [])
  return <dialog ref={ref} tabIndex={-1} className={"viewer" + (touch && "pictures" in of ? " touched" : "")} onCancel={e => { e.preventDefault(); (leave.current ?? close)() }}>{"file" in of ? <OneFile key={of.file} of={of} close={close} leave={leave} /> : touch ? <Looking of={of} close={close} leave={leave} /> : <Look of={of} close={close} />}</dialog>
}

function Head({ name, about, save, close, children }: { name: string; about?: string; save?: () => void; close(): void; children?: ReactNode }) {
  return <header><div className="head-name"><b className="cut">{name}</b>{about && <span className="small muted">{about}</span>}</div>{children}
    {save && <IconPress of="save" label={tr("Download", "Скачать")} onClick={save} />}<IconPress of="cross" label={tr("Close", "Закрыть")} onClick={close} /></header>
}

function Look({ of, close }: { of: Looked; close(): void }) {
  const app = useApp(), n = of.pictures.length, [at, go] = useState(of.at), { path, name, reply } = of.pictures[at], [got, set] = useState<{ path: string; shot?: Shot; trouble?: string }>({ path, shot: app.pictures.now(path) }), here = got.path === path ? got : { path }
  useEffect(() => {
    let over = false
    app.pictures.get(path).then(shot => { if (!over) set({ path, shot }) }, e => { if (!over) set({ path, trouble: e instanceof CallError ? why(e) : tr("Such a picture can't be shown here", "Такую картинку здесь не показать") }) })
    return () => { over = true }
  }, [path])
  const turn = (by: number) => go(k => Math.min(n - 1, Math.max(0, k + by)))
  useEffect(() => {
    const key = (e: KeyboardEvent) => { if (e.key === "ArrowLeft") turn(-1); else if (e.key === "ArrowRight") turn(1) }
    addEventListener("keydown", key)
    return () => removeEventListener("keydown", key)
  }, [n])
  const shot = here.shot
  return <><Head name={name || tr("Picture", "Картинка")} about={[n > 1 && `${at + 1} / ${n}`, shot && `${shot.w} × ${shot.h}`].filter(Boolean).join(" · ")} close={close} save={shot && (() => app.save(shot, pictureName(new URLSearchParams(path.split("?")[1]).get("src") ?? name, shot.type)))} />
    {shot ? <Zoom key={path} shot={shot} alt={name} close={close} /> : <div className="viewer-in center">{here.trouble ? <p className="muted">{here.trouble}</p> : <span className="spinner big" />}</div>}
    {reply && of.send && <div className="look-reply"><Press main onClick={() => { close(); of.send!(reply) }}><Words of={reply} /></Press></div>}
    {n > 1 && <><button className="leaf back" disabled={at === 0} aria-label={tr("The picture before", "Предыдущая картинка")} onClick={() => turn(-1)}><Icon of="left" size={20} /></button><button className="leaf next" disabled={at === n - 1} aria-label={tr("The next picture", "Следующая картинка")} onClick={() => turn(1)}><Icon of="right" size={20} /></button></>}</>
}

/** Fitted to the window; a click shows it in its own size around that place, another one fits it again. */
function Zoom({ shot, alt, close, look }: { shot: Shot; alt: string; close(): void; /** Where one touches: over the page of the file. */ look?: (from: HTMLElement) => void }) {
  const [large, set] = useState(false), room = useRef<HTMLDivElement>(null)
  const press = (e: React.MouseEvent<HTMLImageElement>) => {
    const r = e.currentTarget.getBoundingClientRect(), x = (e.clientX - r.left) / r.width, y = (e.clientY - r.top) / r.height, img = e.currentTarget
    flushSync(() => set(!large))
    const b = room.current!
    if (!large) { b.scrollLeft = x * img.offsetWidth - b.clientWidth / 2; b.scrollTop = y * img.offsetHeight - b.clientHeight / 2 }
  }
  return <div ref={room} className={"viewer-in" + (large ? " large" : " center")} onClick={e => { if (e.target === e.currentTarget) close() }}><img src={shot.url} alt={alt} onClick={look ? e => look(e.currentTarget) : press} style={large ? { width: Math.max(shot.w, (room.current?.clientWidth ?? 0) * 1.5) } : undefined} /></div>
}

type Come = { name: string; bytes: Uint8Array; kind: Kind; shot?: Shot; url?: string }
function OneFile({ of, close, leave }: { of: Extract<Shown, { file: string }>; close(): void; leave: { current?: () => void } }) {
  const app = useApp(), [f, set] = useState<Come>(), [trouble, fail] = useState(""), [n, again] = useState(0), [look, looks] = useState<Looked>()
  useEffect(() => {
    let over = false, url: string | undefined
    fail("")
    download(app.link, of.file).then(async ({ name, bytes }) => {
      let kind = kindOf(name, bytes), shot: Shot | undefined
      if (kind.is === "picture") try { shot = await shotOf(bytes, kind.type) } catch { kind = { is: "other" } }
      // Only a PDF ever gets an address of its own to open: a page or a drawing out of a project would run as ours
      url = shot?.url ?? (kind.is === "pdf" ? addressOf(bytes, "application/pdf").url : undefined)
      if (over) drop(); else set({ name, bytes, kind, shot, url })
    }).catch(e => { if (!over) fail(e instanceof CallError ? why(e) : tr("The file came damaged. Try again.", "Файл скачался с ошибкой. Попробуйте ещё раз.")) })
    // The tab it was opened in may still be reading it
    const drop = () => { const u = url; if (u?.startsWith("blob:")) setTimeout(() => URL.revokeObjectURL(u), 10 * 60_000) }
    return () => { over = true; drop() }
  }, [of.file, n])
  const save = f && (() => app.save(new Blob([f.bytes as BlobPart]), f.name)), k = f?.kind
  return <><Head name={f?.name ?? of.name} about={f && sizeWords(f.bytes.length)} save={save} close={close} />
    {!f ? <div className="viewer-in center">{trouble ? <div className="empty"><p>{trouble}</p><div className="presses center after"><Press onClick={() => again(n + 1)}>{tr("Try again", "Попробовать снова")}</Press></div></div> : <span className="spinner big" />}</div>
      : f.shot ? <><Zoom shot={f.shot} alt={f.name} close={close} look={byTouch() ? from => looks({ pictures: [{ path: "", name: f.name, shot: f.shot }], at: 0, from }) : undefined} />{look && <Looking of={look} close={() => { leave.current = undefined; looks(undefined) }} leave={leave} />}</>
        : k?.is === "text" ? <TextFile name={f.name} text={k.text} cut={k.cut} line={of.line} />
          : <div className="viewer-in center"><div className="empty"><Icon of="doc" size={44} color="var(--violet)" /><h2>{f.name}</h2><p>{k?.is === "pdf" ? "PDF" : tr("It can't be shown here, only downloaded.", "Здесь его не показать, только скачать.")}</p>
            <div className="presses center after">{f.url && <a className="press main" href={f.url} target="_blank" rel="noopener">{tr("Open", "Открыть")}</a>}<button className={"press" + (f.url ? "" : " main")} onClick={save}>{tr("Download", "Скачать")}</button></div></div></div>}</>
}

function TextFile({ name, text, cut, line }: { name: string; text: string; cut: boolean; line?: number }) {
  const mark = useRef<HTMLSpanElement>(null), doc = isDocument(name) && !line && text.length < 300_000
  useEffect(() => { mark.current?.scrollIntoView({ block: "center" }) }, [])
  const lines = line ? text.split("\n") : []
  return <div className="viewer-in text"><div className="page-in">
    {!text ? <p className="muted">{tr("The file is empty", "Файл пустой")}</p> : doc ? <Text of={text} />
      : <pre>{line && line <= lines.length ? <>{lines.slice(0, line - 1).join("\n") + (line > 1 ? "\n" : "")}<span ref={mark} className="marked">{lines[line - 1] || " "}</span>{"\n" + lines.slice(line).join("\n")}</> : text}</pre>}
    {cut && <p className="muted small">{tr("This is the beginning. Download the file to see all of it.", "Это начало. Чтобы увидеть всё, скачайте файл.")}</p>}</div></div>
}
