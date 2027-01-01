import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react"
import type { OpenChat } from "../app.ts"
import type { Line } from "../model/chat.ts"
import { works } from "../model/items.ts"
import { many, tr } from "../model/language.ts"
import { clock, dayLabel } from "../model/times.ts"
import { Icon } from "./icons.tsx"
import { byTouch, hideKeyboard } from "./keyboard.ts"
import { BackgroundLines, FeedRow, Working } from "./rows.tsx"
import { useWatched } from "./use.ts"

const FIRST = 120

/**
 * The conversation. It follows its end while the person is there, softly as the words come; once they scroll up, or something comes that they don't
 * wait for, nothing moves.
 */
export function Feed({ open, reply = open.model.id, none }: { open: OpenChat; /** The box that what's selected goes to. */ reply?: string; /** Said where there's nothing. */ none?: string }) {
  const chat = useWatched(open.model), box = useRef<HTMLDivElement>(null), inside = useRef<HTMLDivElement>(null)
  const [shown, show] = useState(FIRST), [away, setAway] = useState(false)
  const s = useRef({ follow: true, top: 0, asked: chat.unasked, high: 0, frame: 0, last: 0, from: undefined as { id: string; y: number } | undefined, mine: "" }).current
  const lines = useMemo(() => chat.lines, [chat.version()]), some = lines.length > shown ? lines.slice(-shown) : lines

  // One loop for the words and the scrolling, only while there's something to move
  const step = (now: number) => {
    const e = box.current
    s.frame = 0
    if (!e) return
    const dt = Math.min(0.05, s.last ? (now - s.last) / 1000 : 0.016)
    s.last = now
    chat.reveal(dt)
    const end = e.scrollHeight - e.clientHeight, left = end - e.scrollTop
    let more = chat.writing
    if (s.follow && left > 0.5) {
      const by = left > e.clientHeight * 1.5 || matchMedia("(prefers-reduced-motion: reduce)").matches ? left : Math.max(1, left * (1 - Math.exp(-dt / 0.12)))
      e.scrollTop += by; s.top = e.scrollTop
      more ||= left - by > 0.5
    }
    if (more) s.frame = requestAnimationFrame(step); else s.last = 0
  }
  const kick = () => { if (!s.frame) s.frame = requestAnimationFrame(step) }

  useEffect(() => {
    const seen = () => { chat.seen = !document.hidden; kick() }
    seen()
    document.addEventListener("visibilitychange", seen)
    // Lower, when the box below grows or the keyboard comes: what's above them goes up with them, in the same frame. Who reads above with a mouse sees nothing move
    const size = new ResizeObserver(() => {
      const e = box.current
      if (!e?.clientHeight) return // under another screen (stack.tsx)
      const by = s.high - e.clientHeight
      if (s.high && by && (s.follow || byTouch())) { e.scrollTop = Math.max(0, s.top + by); s.top = e.scrollTop }
      s.high = e.clientHeight
      kick()
    })
    size.observe(inside.current!); size.observe(box.current!)
    return () => { document.removeEventListener("visibilitychange", seen); size.disconnect(); cancelAnimationFrame(s.frame); s.frame = 0; chat.seen = false }
  }, [chat])

  // Opened: at its end from the first moment
  const loaded = chat.loaded
  useLayoutEffect(() => { const e = box.current!; if (loaded && s.follow) { e.scrollTop = e.scrollHeight; s.top = e.scrollTop } }, [loaded])
  // More came in above: what one reads stays where it is
  useLayoutEffect(() => {
    const e = box.current!, was = s.from
    if (was) {
      const now = document.getElementById(was.id)
      if (now) { const by = now.getBoundingClientRect().top - was.y; if (Math.abs(by) > 0.5) { e.scrollTop += by; s.top = e.scrollTop } }
      s.from = undefined
    }
    const last = lines.at(-1), mine = last?.is === "row" && last.row[0].item.state === "sending" ? last.key : ""
    if (chat.unasked !== s.asked) { s.asked = chat.unasked; if (s.follow && e.scrollHeight - e.clientHeight - e.scrollTop > 4) { s.follow = false; setAway(true) } }
    if (mine && mine !== s.mine) { s.mine = mine; s.follow = true; setAway(false) }
    kick()
  })

  const hold = () => {
    const top = box.current?.getBoundingClientRect().top
    if (top === undefined) return
    for (const c of inside.current!.children) { const y = c.getBoundingClientRect(); if (y.bottom > top && c.id && !c.id.startsWith("r- ")) { s.from = { id: c.id, y: y.top }; return } }
  }
  const above = () => {
    if (lines.length > shown) { hold(); show(shown + FIRST) }
    else if (chat.unfolded && chat.earlier > 0 && !chat.fetching) open.earlier(hold)
  }
  const onScroll = () => {
    const e = box.current!, left = e.scrollHeight - e.clientHeight - e.scrollTop
    if (e.scrollTop < s.top - 1 && left > 4) s.follow = false
    else if (left < 60) s.follow = true
    s.top = e.scrollTop
    setAway(!s.follow && left > 60)
    if (e.scrollTop < 600) above()
  }
  const earlier = () => {
    s.follow = false
    if (!chat.unfolded) { hold(); chat.unfolded = true; show(shown + FIRST); chat.changed() } else open.earlier(hold)
  }

  return <div className="feed-room">
    <div className="feed" ref={box} onScroll={onScroll} onWheel={e => { if (e.deltaY < 0) s.follow = false }} onClick={hideKeyboard} tabIndex={-1} data-reply={reply || undefined}>
      <div className="feed-in" ref={inside}>
        {!loaded ? <div className="wait">{open.refused ? <p className="muted">{open.refused}</p> : <span className="spinner big" />}</div> : some.map(l => <LineView key={l.key} l={l} busy={chat.fetching} earlier={earlier} />)}
        {loaded && none && !lines.length && !works(chat.state) && <div className="wait"><p className="muted">{none}</p></div>}
        {loaded && works(chat.state) && <div style={{ marginTop: 18 }}><Working state={chat.state} /></div>}
        {loaded && !!chat.state.background?.length && <div style={{ marginTop: 18 }}><BackgroundLines all={chat.state.background} /></div>}
      </div>
    </div>
    {away && <button className="to-end" aria-label={tr("To the end of the chat", "В конец чата")} title={tr("To the end of the chat", "В конец чата")} onClick={() => { s.follow = true; setAway(false); kick() }}><Icon of="arrowDown" size={18} /></button>}
  </div>
}

/** `pre`: what its id begins with; a chat and a piece of it may be on the page together. `lit`: it's what was looked for. */
export function LineView({ l, busy, earlier, pre = "r-", lit }: { l: Line; busy?: boolean; earlier?(): void; pre?: string; lit?: boolean }) {
  const style = { paddingTop: l.room }
  switch (l.is) {
    case "earlier": return <div id="r- earlier" className="middle" style={style}><button className="earlier" disabled={busy} onClick={earlier}>{busy ? <span className="spinner" /> : <Icon of="up" size={13} />}{tr(`Earlier conversation · ${l.count} messages`, "Разговор раньше · " + many(l.count, "сообщение", "сообщения", "сообщений"))}</button></div>
    case "day": return <div id={pre + l.key} className="middle day" style={style}>{dayLabel(l.at)}</div>
    case "time": return <div id={pre + l.key} className="time" style={style}>{clock(l.at)}</div>
    case "row": return <div id={pre + l.key} style={style}>{lit ? <div className="lit"><FeedRow row={l.row} /></div> : <FeedRow row={l.row} />}</div>
  }
}
