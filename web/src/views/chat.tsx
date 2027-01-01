import { type ReactNode, useEffect } from "react"
import { go, goBack, hrefOf } from "../app.ts"
import type { OpenChat } from "../app.ts"
import { chatName, works } from "../model/items.ts"
import { saidMessage, tr } from "../model/language.ts"
import { standing } from "../model/tasks.ts"
import { Composer } from "./composer.tsx"
import { Feed } from "./feed.tsx"
import { FilesPill } from "./files.tsx"
import { Icon } from "./icons.tsx"
import { changeQueued, mod } from "./keys.tsx"
import { ChatModel } from "./model.tsx"
import { connectionWords, IconPress } from "./parts.tsx"
import { tasksWords } from "./tasks.tsx"
import { useApp, useWatched, useWide } from "./use.ts"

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
  const room = useWide(800), online = app.link.state === "online", mine = app.list?.tasks.rows.filter(t => t.chat === chat.id) ?? []
  const files = !topic && chat.meta.project && <FilesPill project={chat.meta.project} />
  const list = tasks && !topic && <a className="pill" aria-label={tr("Tasks", "Задачи")} href={hrefOf({ at: "todos", chat: chat.id })}>
    <Icon of="list" size={15} color={row?.need_you ? "var(--attention)" : mine.some(t => standing(t) === "running") ? "var(--accent)" : "var(--violet)"} />{room ? <><span>{tr("Tasks", "Задачи")}</span>{n > 0 && <b>{n}</b>}</> : <span>{n ? tasksWords(n) : tr("Tasks", "Задачи")}</span>}</a>
  const look = <IconPress of="search" label={`${tr("Search in the chat", "Поиск по чату")} (${mod("F")})`} onClick={() => go({ at: "search", chat: chat.id, q: "" })} />
  return <main className="pane chat"><div className="chat-in" inert={!!over}>
    {room ? <header>{back && <IconPress of="left" label={tr("Back", "Назад")} onClick={() => goBack({ at: "home" })} />}
      <div className="head-name"><h1 className="cut">{name}</h1>{!online ? <span className="small muted">{connectionWords(app.link.state)}</span> : <span className="line small muted">{title && title !== name && <span className="cut">{title}</span>}{chat.loaded && <ChatModel open={open} />}</span>}</div>
      {look}{files}{list}
    </header> : <header className="middle-head">{back && <IconPress of="left" label={tr("Back", "Назад")} onClick={() => goBack({ at: "home" })} />}
      <div className="head-room">{online && chat.loaded && app.models ? <ChatModel open={open} name={name} /> : <div className="capsule"><h1 className="cut">{name}</h1>{!online && <span className="attention">{connectionWords(app.link.state)}</span>}</div>}</div>{look}
    </header>}
    <Feed open={open} key={chat.id} />
    <Composer key={"c " + chat.id} keep={chat.id} up={() => changeQueued(app)} focus hint={busy ? tr("Queue a message", "Сообщение в очередь") : tr("Message", "Сообщение")} note={!room && (files || list) ? <div className="over-field">{files}{list}</div> : undefined} busy={busy} stop={() => open.act("interrupt")} send={(t, enclosed) => open.send(t, enclosed, { shown: shown() })} />
  </div>{over}</main>
}
