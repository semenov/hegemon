import { type ReactNode, useEffect } from "react"
import { go, hrefOf } from "../app.ts"
import type { OpenChat } from "../app.ts"
import { chatName, works } from "../model/items.ts"
import { saidMessage, tr } from "../model/language.ts"
import { Composer } from "./composer.tsx"
import { Feed } from "./feed.tsx"
import { FilesPill } from "./files.tsx"
import { Icon } from "./icons.tsx"
import { changeQueued, mod } from "./keys.tsx"
import { ChatModel } from "./model.tsx"
import { connectionWords, IconPress } from "./parts.tsx"
import { useApp, useWatched } from "./use.ts"

export function ChatPane({ open, back, tasks, over }: { open: OpenChat; back: boolean; /** Whether there's a button to them: beside a wide chat they're there anyway. */ tasks: boolean; /** What lies over it: it stays as it is meanwhile. */ over?: ReactNode }) {
  const app = useWatched(useApp()), chat = useWatched(open.model), row = app.list?.row(chat.id), name = chat.loaded ? chatName(chat.meta) : row ? chatName(row) : "", n = chat.todos.rows.length
  const busy = works(chat.state), topic = chat.meta.project.startsWith("topic/"), title = !topic && chat.meta.project && chat.meta.title ? saidMessage(chat.meta.title) : ""

  // Read: once it's on the screen and somebody is there
  const unread = !!row?.unread && chat.loaded
  useEffect(() => {
    if (!unread) return
    const read = () => { if (!document.hidden && document.hasFocus()) open.post("read").catch(() => {}) }
    read()
    addEventListener("focus", read); document.addEventListener("visibilitychange", read)
    return () => { removeEventListener("focus", read); document.removeEventListener("visibilitychange", read) }
  }, [unread, open])

  /** The question that's in sight as own words are sent: they're its answer, if anything is. */
  const shown = () => {
    const last = [...chat.boxes].reverse().find(b => chat.open(b)), e = last && document.getElementById("r-" + last.id), feed = e?.closest(".feed")
    if (!e || !feed) return
    const a = e.getBoundingClientRect(), f = feed.getBoundingClientRect()
    return a.bottom > f.top && a.top < f.bottom ? last.id : undefined
  }
  return <main className="pane chat"><div className="chat-in" inert={!!over}>
    <header>{back && <IconPress of="left" label={tr("Back", "Назад")} onClick={() => go({ at: "home" })} />}
      <div className="head-name"><h1 className="cut">{name}</h1>{app.link.state !== "online" ? <span className="small muted">{connectionWords(app.link.state)}</span> : <span className="line small muted">{title && title !== name && <span className="cut">{title}</span>}{chat.loaded && <ChatModel open={open} />}</span>}</div>
      <IconPress of="search" label={`${tr("Search in the chat", "Поиск по чату")} (${mod("F")})`} onClick={() => go({ at: "search", chat: chat.id, q: "" })} />
      {!topic && chat.meta.project && <FilesPill project={chat.meta.project} />}
      {tasks && !topic && <a className="pill" aria-label={tr("Tasks", "Задачи")} href={hrefOf({ at: "todos", chat: chat.id })}><Icon of="list" size={15} color={row?.need_you ? "var(--attention)" : "var(--violet)"} /><span className="pill-most">{tr("Tasks", "Задачи")}</span>{n > 0 && <b>{n}</b>}</a>}
    </header>
    <Feed open={open} key={chat.id} />
    <Composer key={"c " + chat.id} keep={chat.id} up={() => changeQueued(app)} focus hint={busy ? tr("Queue a message", "Сообщение в очередь") : tr("Message", "Сообщение")} busy={busy} stop={() => open.act("interrupt")} send={(t, enclosed) => open.send(t, enclosed, { shown: shown() })} />
  </div>{over}</main>
}
