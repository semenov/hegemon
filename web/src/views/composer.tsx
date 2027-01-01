import { type ReactNode, useEffect, useLayoutEffect, useRef, useState } from "react"
import { commandsFor, litOf, moved } from "../model/commands.ts"
import type { Enclosed } from "../model/enclosed.ts"
import { meansFiles, sizeWords } from "../model/kinds.ts"
import { tr } from "../model/language.ts"
import { joinQuotes } from "../model/quote.ts"
import { Dictating, MicButton, useMic } from "./dictating.tsx"
import { atRest } from "./fits.ts"
import { Icon } from "./icons.tsx"
import { byTouch, hideKeyboard } from "./keyboard.ts"
import { QuotesOver } from "./quotes.tsx"
import { useApp, useWatched } from "./use.ts"

/** What answers, by its name; a press opens the choice. */
export type ComposerModel = { name: string; level: string; choose(): void }

/** Where one writes. What's written is kept under `keep` till it's sent: also when the page loads anew. What's attached, while the page is there. */
export function Composer({ keep, hint, brief, busy, stop, send, focus, note, up, model, commands }: { keep: string; hint: string; /** The same in fewer words, where the model leaves no room. */ brief?: string; /** On a phone; a wide chat has it in its head. */ model?: ComposerModel; /** The project whose commands are offered after "/". */ commands?: string; busy?: boolean; stop?(): void; send(s: string, enclosed: Enclosed[]): void | Promise<boolean>; focus?: boolean; note?: ReactNode; /** The arrow up while nothing is written. */ up?(): boolean }) {
  const app = useApp(), drafts = useWatched(app.drafts), { quotes, words: text } = drafts.of(keep), set = (words: string) => drafts.put(keep, { ...drafts.of(keep), words }), ref = useRef<HTMLTextAreaElement>(null), box = useRef<HTMLDivElement>(null), pick = useRef<HTMLInputElement>(null)
  const [coarse] = useState(byTouch), [focused, focusOn] = useState(false), [goes, going] = useState(false), [over, hold] = useState(false)
  const all = useWatched(app.enclosed), enclosed = all.of(keep), reading = all.busy(keep)
  const voice = useWatched(app.voice), talk = voice.of(keep), cursor = useRef<number>(undefined), touched = useRef(false)
  /** Typing on a phone: the field across, the buttons in a row of their own, smaller. */
  const open = coarse && focused && !talk
  /** As high as its words; what doesn't fit into the one row beside the buttons stands across the whole field, with them below. Asked always of the row beside them, whatever it is now: so it never goes there and back. */
  const fit = () => {
    const e = ref.current
    if (!e) return
    // Measured with its row held open: a field that is low for a moment lets the feed above grow, and that one loses its end. Without a scroll bar: it would take of the width
    const row = e.parentElement!
    row.style.minHeight = "50vh"; e.style.overflow = "hidden"; e.style.height = "0"
    row.classList.remove("tall")
    const its = getComputedStyle(e), px = parseFloat
    if (open || e.value && e.scrollHeight - px(its.paddingTop) - px(its.paddingBottom) > 1.9 * px(its.fontSize)) row.classList.add("tall") // one line is 1.25 of it, two are 2.5
    const high = e.scrollHeight
    e.style.height = high + "px"; e.style.overflow = row.style.minHeight = ""
  }
  const said = text.trim(), some = !!said || enclosed.length > 0
  const [rest, settle] = useState({ name: model?.name ?? "", hint }), name = model?.name ?? "", second = !!busy || some || quotes.length > 0
  /** The model's name and the words of the empty field, as much of them as there's room for. */
  const ease = () => {
    const row = ref.current?.parentElement
    if (!row) return
    const now = name ? atRest(row, name, brief ? [hint, brief] : [hint], text, second ? 3 : 2) : { name: "", hint }
    if (now.name !== rest.name || now.hint !== rest.hint) settle(now)
  }
  const again = useRef(ease)
  again.current = ease
  useLayoutEffect(ease, [name, hint, brief, text, second, talk])
  useEffect(() => { let here = true; document.fonts?.ready.then(() => { if (here) again.current() }); return () => { here = false } }, [])
  useLayoutEffect(() => {
    const e = ref.current
    if (!e) return
    fit()
    // Back from a dictation, after its words
    if (cursor.current !== undefined) { if (!coarse) e.focus({ preventScroll: true }); e.setSelectionRange(cursor.current, cursor.current); if (cursor.current === e.value.length) e.scrollTop = e.scrollHeight; touched.current = true; cursor.current = undefined }
  }, [text, talk, open, rest.name])
  // The window made narrower, a phone turned
  useEffect(() => {
    const row = ref.current?.parentElement
    if (!row) return
    let wide = row.clientWidth
    const size = new ResizeObserver(() => { if (row.clientWidth !== wide) { wide = row.clientWidth; again.current(); fit() } })
    size.observe(row)
    return () => size.disconnect()
  }, [talk, open])
  useEffect(() => { if (talk) focusOn(false) }, [talk]) // the field is gone, and doesn't say so
  useEffect(() => voice.field(keep, at => { cursor.current = at }), [voice, keep])
  const [speak, asks] = useMic(keep, () => { const e = ref.current; voice.begin(keep, text, touched.current ? e?.selectionStart : undefined, touched.current ? e?.selectionEnd : undefined) })
  useEffect(() => { if (focus && !coarse) ref.current?.focus({ preventScroll: true }) }, [focus, keep])

  // Something was put into it from elsewhere; under a page that lies over it, once that's gone
  useEffect(() => {
    const e = ref.current
    if (!e || drafts.wanted !== keep) return // while one dictates there's no box
    e.focus({ preventScroll: !coarse }) // a phone's browser moves the page so that the box isn't under the keyboard, unless it's told not to
    if (document.activeElement === e) { drafts.wanted = ""; e.setSelectionRange(e.value.length, e.value.length) }
  })

  const locked = useRef(goes)
  locked.current = goes
  const latest = useRef(send)
  latest.current = send
  const take = (files: File[], folders?: string[]) => {
    if (locked.current) return
    all.take(keep, files, folders).then(trouble => { if (trouble) app.tell(trouble) })
    if (!coarse) ref.current?.focus({ preventScroll: true })
  }
  // Dropped anywhere on the pane this belongs to
  useEffect(() => {
    const pane = box.current!.closest<HTMLElement>(".pane")
    if (!pane) return
    const has = (e: DragEvent) => !!e.dataTransfer?.types.includes("Files")
    const on = (e: DragEvent) => { if (has(e)) { e.preventDefault(); e.dataTransfer!.dropEffect = "copy"; hold(true) } }
    const off = (e: DragEvent) => { if (!pane.contains(e.relatedTarget as Node | null)) hold(false) }
    const drop = (e: DragEvent) => {
      hold(false)
      if (!has(e)) return
      e.preventDefault()
      const files: File[] = [], folders: string[] = []
      for (const i of e.dataTransfer!.items) {
        const entry = i.kind === "file" ? i.webkitGetAsEntry() : null, f = i.kind === "file" ? i.getAsFile() : null
        if (entry?.isDirectory) folders.push(entry.name); else if (f) files.push(f)
      }
      take(files, folders)
    }
    pane.addEventListener("dragover", on); pane.addEventListener("dragleave", off); pane.addEventListener("drop", drop)
    return () => { pane.removeEventListener("dragover", on); pane.removeEventListener("dragleave", off); pane.removeEventListener("drop", drop) }
  }, [keep])

  /** By what the draft has now: what was dictated comes to it just before, and the box may be off the screen by then. */
  const press = async () => {
    const enclosed = all.of(keep), { quotes, words } = drafts.of(keep), said = words.trim()
    if (!said && !enclosed.length || locked.current || all.busy(keep)) return
    if (coarse) ref.current?.blur() // as in the app: the answer is to be seen
    const way = latest.current(joinQuotes(quotes, said), enclosed), clear = () => { drafts.put(keep, { quotes: [], words: "" }); all.put(keep, []) }
    if (!way) return clear()
    going(true)
    const ok = await way
    going(false)
    if (ok) clear()
  }
  // As Composer.swift has it: nothing to send and nobody writes, and the microphone is alone at the edge. With only a picture it stays there, and Send comes in on its
  // other side: Send never comes to where the microphone just was. If it wasn't alone as the picture came, it stays on the left
  // A field in use shows Send only under a finger: with a mouse the cursor is always in it
  const stops = !!busy && !some && !quotes.length && !!stop, sends = focused || stops || some || quotes.length > 0
  const alone = useRef(true), stood = useRef(""), stands = [enclosed.length > 0, busy, focused].join()
  if (!enclosed.length && stood.current !== stands) alone.current = !(busy || focused)
  stood.current = stands
  // The commands after "/"; one that's picked waits in the field for what's to be said to it
  const slash = commands !== undefined && !talk && /^\/\S*$/.test(text), fits = slash ? commandsFor(app.commands.get(commands!) ?? [], text) : [], [chosen, light] = useState<string>(), lit = litOf(fits, chosen)
  useEffect(() => { if (slash) app.lookForCommands(commands!) }, [slash, commands, app])
  const put = (c: string) => { set(`/${c} `); light(undefined); ref.current?.focus({ preventScroll: true }) }
  const last = enclosed.length > 0 && !said && !open && alone.current
  const mic = <MicButton key="mic" press={speak} off={goes} bright={!open && (!some || last)} />
  const arrow = stops ? <button key="send" className="send stop" aria-label={tr("Stop", "Остановить")} title={tr("Stop", "Остановить")} onClick={stop}><i /></button>
    : sends && <button key="send" className={"send" + (last ? " second" : "")} disabled={!some || goes || reading} aria-label={tr("Send", "Отправить")} title={tr("Send", "Отправить")} onClick={press}><Icon of="arrowUp" size={20} /></button>
  return <div className="composer" ref={box}>{note}<div className={"field" + (over ? " over" : "") + (open ? " typing" : "") + (talk ? " talks" : "")}>
    {fits.length > 0 && <div className="commands" role="listbox" aria-label={tr("Commands", "Команды")} onMouseDown={e => e.preventDefault()}>{fits.map((c, i) => <button key={c.name} role="option" aria-selected={!coarse && i === lit} ref={i === lit && !coarse ? e => e?.scrollIntoView({ block: "nearest" }) : undefined} onClick={() => put(c.name)}><b>/{c.name}</b>{c.description && <span className="cut">{c.description}</span>}</button>)}</div>}
    {quotes.length > 0 && <QuotesOver all={quotes} remove={goes ? undefined : i => { drafts.put(keep, { quotes: quotes.filter((_, k) => k !== i), words: text }); if (!coarse) ref.current?.focus({ preventScroll: true }) }} />}
    {(enclosed.length > 0 || reading) && <div className="enclosed">
      {enclosed.map(e => <div key={e.id} className={e.is === "picture" ? "pic" : "file"} title={e.name}>
        {e.is === "picture" ? <img src={"data:image/jpeg;base64," + e.data} alt={e.name} draggable={false} /> : <><Icon of="doc" size={17} color="var(--violet)" /><span className="clamp2">{e.name}</span><span className="faint">{sizeWords(e.file.size)}</span></>}
        {!goes && <button className="off-it" aria-label={(e.is === "picture" ? tr("Remove the picture", "Убрать картинку") : tr("Remove the file", "Убрать файл")) + ": " + e.name} onClick={() => all.remove(keep, e.id)}><Icon of="cross" size={11} /></button>}
      </div>)}
      {reading && <div className="wait"><span className="spinner" /></div>}
    </div>}
    {talk ? <Dictating of={talk} asking={voice.asking} stopped={() => { alone.current = false }} send={() => talk.finish(press)} /> : <div className="field-row" onFocus={e => { const row = e.currentTarget; if (coarse) setTimeout(() => focusOn(row.contains(document.activeElement))) }}
      onBlur={e => { const row = e.currentTarget, to = e.relatedTarget as Node | null; if (!row.contains(to) && !row.contains(document.activeElement)) focusOn(false) }} // in another window it's still the field's
      onMouseDown={e => { if (!(e.target instanceof HTMLTextAreaElement)) e.preventDefault() }}>{/* a button takes no focus: without it they'd change places under the finger */}
      <input ref={pick} type="file" multiple hidden onChange={e => { take([...e.target.files ?? []]); e.target.value = "" }} />
      <button className="attach" disabled={goes} aria-label={tr("Attach", "Прикрепить")} title={tr("Attach", "Прикрепить")} onClick={() => pick.current?.click()}><Icon of="plus" size={22} /></button>
      <textarea ref={ref} rows={1} value={text} placeholder={over ? tr("Drop the files here", "Отпустите файлы здесь") : model ? rest.hint : hint} aria-label={hint} readOnly={goes} onFocus={() => { touched.current = true }} onChange={e => set(e.target.value)} onPaste={e => {
        const files = [...e.clipboardData.files]
        if (meansFiles(files.map(f => f.name), e.clipboardData.getData("text/plain"))) { e.preventDefault(); take(files) }
      }} onKeyDown={e => {
        if (fits.length && !e.altKey && !e.shiftKey && !e.nativeEvent.isComposing) {
          if (e.key === "ArrowUp" || e.key === "ArrowDown") { e.preventDefault(); return light(moved(fits, chosen, e.key === "ArrowUp" ? -1 : 1)) }
          if (e.key === "Tab" || e.key === "Enter" && !coarse && "/" + fits[lit].name !== text) { e.preventDefault(); return put(fits[lit].name) }
        }
        if (e.key === "ArrowUp" && !e.altKey && !e.shiftKey && !text && !goes && up?.()) return e.preventDefault()
        // Enter that ends a word of an input method isn't one to send; on a phone it's a new line
        if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing && e.keyCode !== 229 && !coarse) { e.preventDefault(); press() }
      }} />
      {model && <button className="what-runs" aria-label={tr("Agent and model", "Агент и модель") + ": " + [model.name, model.level].filter(Boolean).join(" · ")} onClick={() => { hideKeyboard(); model.choose() }}><span className="cut brief">{rest.name}</span><span className="cut whole">{model.name}</span><Icon of="down" size={10} />{model.level && <span className="level">· {model.level}</span>}</button>}
      {last ? [arrow, mic] : [mic, arrow]}
    </div>}
  </div>{asks}</div>
}
