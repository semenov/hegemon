import { useRef } from "react"
import { goBack, newId, type Route, why } from "../app.ts"
import { engineTitle } from "../model/items.ts"
import { tr } from "../model/language.ts"
import { preview } from "../model/markdown.ts"
import { Composer } from "./composer.tsx"
import { useNoAgent } from "./usage.tsx"
import { Icon } from "./icons.tsx"
import { IconPress } from "./parts.tsx"
import { useApp, useWatched, useWide } from "./use.ts"
import { Numbered } from "./lines.tsx"

/** The message a topic is about: above its first question, and where it's begun. As the app's AsideCard. */
export function AsideCard({ title, text, open }: { title: string; text: string; open?(): void }) {
  const inside = <><div className="line violet">{title}{open && <Icon of="right" size={10} color="var(--muted)" />}</div>{text && <div className="muted aside-words"><Numbered of={preview(text)} /></div>}</>
  return open ? <button className="aside" onClick={open}>{inside}</button> : <div className="aside">{inside}</div>
}

/** "Discuss separately": a topic that isn't there yet, begun by its first message. */
export function AsideChat({ route }: { route: Route & { at: "aside" } }) {
  const app = useWatched(useApp()), room = useWide(800), noAgent = useNoAgent(), a = app.asideOf(route.chat, route.item), name = tr("Discuss separately", "Обсудить отдельно")
  const from = a?.from ?? app.list?.row(route.chat)?.project ?? "", agent = engineTitle(app.list?.row(route.chat)?.engine), number = useRef({ of: "", id: "" })
  const back = <IconPress of="left" label={tr("Back", "Назад")} onClick={() => goBack({ at: "chat", chat: route.chat })} />
  return <main className="pane chat"><header className={room ? undefined : "middle-head"}>{back}{room ? <div className="head-name"><h1 className="cut">{name}</h1></div> : <><div className="head-room"><div className="capsule"><h1 className="cut">{name}</h1></div></div><span className="icon-press" /></>}</header>
    <div className="feed aside-room"><div className="aside-in"><h2>{name}</h2>
      <p className="muted">{tr(`${agent} gets this message and what was said around it. The chat of ${from} goes on and hears nothing of this.`, `${agent} получит это сообщение и то, что было вокруг. Чат «${from}» продолжит своё и ничего об этом не узнает.`)}</p>
      {a && <AsideCard title={tr(`From ${from}`, `Из ${from}`)} text={a.part ?? a.text} />}</div></div>
    {noAgent ?? <Composer keep={"aside " + route.item} focus hint={tr("Message", "Сообщение")} send={async (text, enclosed) => {
      // Sent again after a break it has the same number: no second topic for it
      const of = [text, ...enclosed.map(e => e.id)].join("\n")
      if (number.current.of !== of) number.current = { of, id: newId() }
      try { await app.beginTopic(route.chat, route.item, a?.part, text, enclosed, number.current.id); return true } catch (e) { app.tell(why(e)); return false }
    }} />}
  </main>
}
