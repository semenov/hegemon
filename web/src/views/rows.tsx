import { memo, type ReactNode, useLayoutEffect, useRef, useState } from "react"
import { type Box, idThere, newsSteps, type Row, rowsOf, saidIn } from "../model/chat.ts"
import { asksChat, type Author, authorWords, type BgTask, bgName, type ChatState, engineTitle, isLetter, isNews, isNudge, isUnknown, type Item, type NewsLine, stateWords, str, timeOf } from "../model/items.ts"
import { sizeWords } from "../model/kinds.ts"
import { many, said, saidMessage, tr, trc } from "../model/language.ts"
import { preview } from "../model/markdown.ts"
import { signedOut, signedOutWords } from "../model/tasks.ts"
import { back, clock, dollars, duration, goesOn, running } from "../model/times.ts"
import { toolInfo } from "../model/tools.ts"
import { filePath, imagePath, smallImagePath } from "../model/paths.ts"
import { canChange, canTakeBack, comesBack, takeBack } from "../queued.ts"
import { go, hrefOf } from "../app.ts"
import { plain } from "../model/markdown.ts"
import { AsideCard } from "./aside.tsx"
import { Answer, AskCard } from "./asks.tsx"
import { SentPicture, Thumbs } from "./enclosed.tsx"
import { Icon, type Sign } from "./icons.tsx"
import { AuthorName, Beacon, copied, IconPress, Press, Sure } from "./parts.tsx"
import { Prose, Text, Typed, Words } from "./prose.tsx"
import { discuss, SaidWords } from "./quotes.tsx"
import { ChatTask } from "./tasks.tsx"
import { ToolCard } from "./tool.tsx"
import { useApp, useChat, useNow, useWatched, useWatchedAll } from "./use.ts"
import { Numbered } from "./lines.tsx"
import { TaskNumber } from "./number.tsx"

/** One row of the feed. It's drawn again when its own words change, not when others come. */
export const FeedRow = memo(function FeedRow({ row }: { row: Row }) {
  useWatchedAll(row)
  const b = row[0], it = b.item
  if (isUnknown(it)) return <Unknown row={row} />
  switch (it.kind) {
    case "user": return isNews(it) ? <News box={b} />
      : isNudge(it) ? <Quiet sign="again">{(it.from === "Tasks" ? tr("From the app", "От приложения") : said(it.from ?? "")) + " · " + said(it.text ?? "")}</Quiet>
        : isLetter(it) ? <Talk box={b} /> : <Bubble it={it} />
    case "text": return <Answer box={b} />
    case "thinking": return <Thinking row={row} />
    case "tool": return <ToolCard box={b} />
    case "ask": return <AskCard box={b} />
    case "notice": return <Notice it={it} />
    case "turn": return <TurnEnd box={b} />
    case "task": return <ChatTask item={it} />
    case "fresh": return <Fresh it={it} />
    case "compact": return <Compact it={it} />
  }
})
/** What's folded into a card, unfolded in its place. */
const Rows = ({ of }: { of: Box[] }) => <div className="inside">{rowsOf(of).map(r => <div key={r[0].id}><FeedRow row={r} /></div>)}</div>

const Quiet = ({ sign, bad, children }: { sign: Sign; bad?: boolean; children: ReactNode }) => <div className={"quiet-line" + (bad ? " bad" : "")}><Icon of={sign} size={13} /><span>{children}</span></div>
const Clock = ({ it }: { it: Item }) => { const at = timeOf(it); return at === undefined ? null : <span className="time">{clock(at)}</span> }

function Unknown({ row }: { row: Row }) {
  const n = row.length
  return <div>{row.map(b => b.text.trim() && <Prose key={b.id} blocks={b.blocks} />)}
    <Quiet sign="unknown">{n === 1 ? tr("This message isn’t supported by this version of the app.", "Это сообщение не поддерживается этой версией приложения.")
      : tr(`${n} messages here aren’t supported by this version of the app.`, many(n, "сообщение", "сообщения", "сообщений") + (n % 10 === 1 && n % 100 !== 11 ? " здесь не поддерживается" : " здесь не поддерживаются") + " этой версией приложения.")}{" "}<button className="link" onClick={() => location.reload()}>{tr("Reload the page", "Обновить страницу")}</button></Quiet></div>
}

function Bubble({ it }: { it: Item }) {
  const open = useChat()!, app = useApp(), agent = engineTitle(open.model.meta.engine), text = it.text ?? "", known = it.from ? saidMessage(text) : text
  // The computer has them by the message's number, which one that isn't there yet hasn't got
  const there = !it.id.startsWith("local-"), chat = open.model.id, pictures = it.images?.map((_, k) => ({ path: imagePath(chat, it.id, k), name: "" })) ?? []
  return <div className={"mine" + (it.state === "sending" ? " sending" : "")}>
    {it.from && (it.by ? <AuthorName of={it.by} here={open.model.meta.project} /> : <span className="author violet"><Icon of="into" size={13} />{said(it.from)}</span>)}
    {it.re && <div className="re clamp2"><Words of={it.re} /></div>}
    {!!it.images?.length && <div className="thumbs">{it.images.map((i, k) => <SentPicture key={k} small={i} path={smallImagePath(chat, idThere(it.id), k)} look={imagePath(chat, it.id, k)} open={there ? from => app.show({ pictures, at: k, from }) : undefined} />)}</div>}
    {it.files?.map((f, k) => <button key={k} disabled={!there} className="bubble attached" onClick={() => app.show({ file: filePath(chat, it.id, f.name), name: f.name })}><Icon of="docFull" size={17} color="var(--violet)" /><span className="of-file"><span className="cut">{f.name}</span>{!!f.size && <small>{sizeWords(f.size)}</small>}</span></button>)}
    {it.secrets?.map((_, k) => <div key={k} className="bubble attached"><Icon of="key" size={17} color="var(--accent)" /><span className="of-file"><span>{tr("Secret", "Секрет")}</span><small>{tr(`Hidden from ${agent}`, `Скрыт от ${agent}`)}</small></span></div>)}
    {text && <div className="bubble">{it.from && known === text ? <Text of={text} /> : <SaidWords of={known} />}</div>}
    {it.state === "sending" ? <span className="time">{app.link.state === "online" ? tr("Sending…", "Отправляется…") : tr("No connection. It will go by itself.", "Нет связи. Отправится само.")}</span>
      : it.state === "queued" ? <Queued it={it} agent={agent} />
        : it.state === "failed" ? <>
          <span className="time bad"><Icon of="alert" size={13} />{it.error ? said(it.error) : tr("Not sent", "Не отправлено")}</span>
          {!open.model.piece && !it.from && /^(local|u)-/.test(it.id) && <NotSent it={it} />}
        </> : <Clock it={it} />}
  </div>
}

/** Once more, or away with it: one that only this page has. */
function NotSent({ it }: { it: Item }) {
  const open = useChat()!, [sure, ask] = useState(false)
  return <div className="presses">{it.id.startsWith("local-") && <button className="soft muted" onClick={() => ask(true)}>{tr("Remove", "Убрать")}</button>}<button className="soft" onClick={() => open.again(it.id)}>{tr("Send again", "Отправить ещё раз")}</button>
    {sure && <Sure title={tr("Remove this message?", "Убрать это сообщение?")} words={tr("It wasn't sent, and it's only on this device.", "Оно не отправлено и есть только на этом устройстве.")} yes={tr("Remove", "Убрать")} no={tr("Cancel", "Отмена")} onYes={() => { ask(false); open.forget(it.id) }} onNo={() => ask(false)} />}</div>
}

/** Back into the box, while the agent hasn't read it. One with a secret, which a browser can't have back, can only be dropped. */
function Queued({ it, agent }: { it: Item; agent: string }) {
  const app = useApp(), open = useChat()!, may = !useWatched(open.model).piece && canTakeBack(it)
  return <span className="queued"><span className="time">{tr(`Queued, ${agent} will read it next`, `В очереди, ${agent} прочтёт следующим`)}</span>
    {may && <button className="link" disabled={comesBack(it)} onClick={() => takeBack(app, open, it, canChange(it))}>{comesBack(it) ? tr("Taking back…", "Забираем…") : canChange(it) ? tr("Take back", "Забрать") : tr("Don't send", "Не отправлять")}</button>}</span>
}

/** Shows it folded to so many lines, and says whether that hides anything. */
export function useClamp(open: boolean, on: unknown): [React.RefObject<HTMLDivElement | null>, boolean] {
  const ref = useRef<HTMLDivElement>(null), [more, set] = useState(false)
  useLayoutEffect(() => { const e = ref.current; if (e && !open) set(e.scrollHeight > e.clientHeight + 2) }, [open, on])
  return [ref, more]
}

function Thinking({ row }: { row: Row }) {
  const [open, set] = useState(false), text = row.map(b => b.words.trim()).filter(Boolean).join("\n\n").replaceAll("`", "").replaceAll("**", "")
  const [ref, more] = useClamp(open, text)
  if (!text) return <div className="thinking"><Icon of="spark" size={13} />{tr("Thought for ", "Думал ") + duration(row.reduce((n, b) => n + (b.item.duration_ms ?? 0), 0))}</div>
  const words = <><Icon of="spark" size={13} /><div ref={ref} className={"typed" + (open ? "" : " clamp3")}>{text}</div></>
  return more || open ? <button className="thinking" aria-expanded={open} onClick={() => set(!open)}>{words}<Icon of={open ? "down" : "right"} size={11} /></button> : <div className="thinking">{words}</div>
}

/** An important notice: a press opens it whole. */
function Important({ it }: { it: Item }) {
  const id = `n/${useChat()!.model.id}/${it.id}`, happened = plain(str(it.input, "happened") ?? ""), pictures = it.input?.pictures
  return <a className="card important" href={hrefOf({ at: "entry", entry: id })}><Icon of="info" size={18} color="var(--accent)" /><div>
    <div className="important-head">{tr("Important", "Важное")}</div><div className="important-words"><Numbered of={plain(it.text ?? "")} /></div>{happened && <div className="important-more clamp3"><Numbered of={happened} /></div>}
    <Thumbs entry={id} of={Array.isArray(pictures) ? pictures : []} /></div><Icon of="right" size={12} color="var(--faint)" /></a>
}

function Notice({ it }: { it: Item }) {
  const words = said(it.text ?? "")
  if (it.state === "important") return <Important it={it} />
  if (it.chat && !it.summary) return <div className="middle"><button className="moved" onClick={() => go({ at: "chat", chat: it.chat! })}><Icon of="out" size={12} /><span className="clamp2">{words}</span><Icon of="right" size={10} color="var(--muted)" /></button></div>
  if (it.chat) return <AsideCard title={words} text={it.summary!} open={() => go({ at: "chat", chat: it.chat! })} />
  return <Quiet sign={it.state === "error" ? "warning" : "info"} bad={it.state === "error"}><Typed of={words} /></Quiet>
}

function TurnEnd({ box }: { box: Box }) {
  const it = box.item, app = useApp(), open = useChat()!, [done, copy] = copied(), [asked, ask] = useState(false)
  const now = useNow(60_000, !!(it.until || it.goes_on))
  if (it.error) {
    const out = signedOut(it.signin, it.error), act = (what: string) => { ask(true); open.act(what).then(ok => { if (!ok) ask(false) }) }
    return <div className="turn-bad">
      <div className="bad line"><Icon of="warning" size={14} /><span>{out ? signedOutWords(out) : said(it.error)}</span></div>
      {it.goes_on ? <><div className="muted">{goesOn(it.goes_on * 1000, !!it.until, now)}</div><button hidden={open.model.piece} className="link" disabled={asked} onClick={() => act("dontgoon")}>{tr("Don't go on", "Не продолжать")}</button></>
        : it.until ? <div className="muted">{back(it.until * 1000, now)}</div> : null}
      {it.cut && <GoOn it={it} off={asked} onClick={() => act("goon")} />}
    </div>
  }
  if (!it.duration_ms) return null
  const at = timeOf(it), words = open.model.discussable ? open.model.lastWords(box) : undefined
  return <div className="turn"><span>{[at !== undefined && clock(at), duration(it.duration_ms), it.cost_usd && it.cost_usd >= 0.00005 && dollars(it.cost_usd)].filter(Boolean).join(" · ")}</span>
    <IconPress of={done ? "check" : "copy"} size={13} label={tr("Copy answer", "Скопировать ответ")} onClick={() => copy(open.model.answer(box))} />
    {words && <IconPress of="talk" size={14} label={tr("Discuss separately", "Обсудить отдельно")} onClick={() => discuss(app, open.model, idThere(words.id), saidIn(words))} />}</div>
}
function GoOn({ it, off, onClick }: { it: Item; off: boolean; onClick(): void }) {
  return useWatched(useChat()!.model).wasCut(it) ? <Press small off={off} onClick={onClick}>{tr("Go on", "Продолжить")}</Press> : null
}

const Ruled = ({ sign, words, bright }: { sign: Sign; words: string; bright?: boolean }) => <div className={"ruled" + (bright ? " bright" : "")}><i /><Icon of={sign} size={13} color="var(--violet)" /><span>{words}</span><i /></div>
function Fresh({ it }: { it: Item }) {
  const n = it.turns ?? 0, at = timeOf(it), task = it.text?.startsWith("Back to the task: ") ? it.text.slice(18) : undefined
  // In a task's own chat it's the same work, gone on with
  if (useChat()!.model.talk) return <div className="anew"><Ruled sign="back" words={[tr("Taken up again", "Снова в работе"), at !== undefined && clock(at)].filter(Boolean).join(", ")} /></div>
  return <div className="anew"><Ruled sign={task ? "back" : "spark"} bright words={task ? tr("Back to a task", "Назад к задаче") : tr("New conversation", "Новый разговор")} />
    <div className="muted small">{task || tr("It starts fresh, it remembers nothing above", "Начинает заново и не помнит того, что выше")}</div>
    {n > 0 && <div className="faint small">{tr("The conversation above: ", "Разговор выше: ") + (it.cost_usd ? dollars(it.cost_usd) + " · " : "") + tr(n === 1 ? "1 answer" : `${n} answers`, many(n, "ответ", "ответа", "ответов"))}</div>}</div>
}
function Compact({ it }: { it: Item }) {
  const [open, set] = useState(false), agent = engineTitle(useChat()!.model.meta.engine), at = (it.text ?? "").indexOf(": "), sizes = at < 0 ? "" : it.text!.slice(at + 2).replace(" tokens", tr(" tokens", " токенов"))
  if (it.auto) return <div className="anew small muted line center"><Icon of="squeeze" size={13} />{[tr("Compacted", "Разговор сжат"), sizes].filter(Boolean).join(" · ")}</div>
  return <div className="card left compact"><div><div className="line strong"><Icon of="squeeze" size={15} color="var(--violet)" />{tr(`What ${agent} remembers`, `Что помнит ${agent}`)}</div>
      {sizes && <div className="faint small">{tr(`Compacted ${sizes}`, "Сжат: " + sizes)}</div>}</div>
    {!it.summary ? <div className="muted">{trc(`${agent} compacted the conversation; its summary isn't on the Mac.`, `${agent} сжал разговор; пересказа на Маке нет.`)}</div> : <>
      {open ? <Text of={it.summary} /> : <div className="muted clamp3"><Numbered of={preview(it.summary)} /></div>}
      <button className="link violet" aria-expanded={open} onClick={() => set(!open)}>{open ? tr("Hide", "Скрыть") : tr("Show the summary", "Показать пересказ")}</button></>}</div>
}

/** The light at the end of the conversation while the agent works. */
export function Working({ state }: { state: ChatState }) {
  const now = useNow(1000), from = state.turn_start ? Date.parse(state.turn_start) : NaN
  const words = stateWords(state) ?? (state.status === "thinking" ? tr("Thinking", "Думает") : state.status === "writing" ? tr("Writing", "Пишет") : state.status === "waiting" ? tr("Waiting for you", "Ждёт вас") : tr("Working", "Работает"))
  return <div className="working"><Beacon is={state.status === "waiting" ? "waiting" : "busy"} /><span className="cut">{words}</span>{!isNaN(from) && <span className="time">{running(Math.max(0, now - from))}</span>}</div>
}
/** The turn is over, the work isn't: a line for each thing left running. */
export function BackgroundLines({ all }: { all: BgTask[] }) {
  const now = useNow(1000)
  return <div className="card background">{all.map((t, i) => <div key={t.task ?? i}><Icon of={t.type === "agent" ? "people" : "timer"} size={14} color="var(--accent)" /><div>
    <div className="line"><span className="cut strong">{bgName(t)}</span>{t.start && <span className="time">{running(Math.max(0, now - t.start))}</span>}</div>
    <div className={"cut small muted" + (t.type === "agent" ? "" : " mono")}>{t.last || (t.type === "agent" ? tr("Started", "Запущен") : tr("No output yet", "Вывода пока нет"))}</div></div></div>)}</div>
}

// What isn't written to the person: agents among themselves, and the app's news of the tasks to the chat. One quiet card each, unfolded in its place

const asked = /^Question from task ((?:hgm|t)-\w+) of (.*)$/
function Talk({ box }: { box: Box }) {
  const chat = useWatched(useChat()!.model), [open, set] = useState(false), it = box.item, x = asksChat(it) ? chat.exchange(box) : undefined
  const m = x && asked.exec(it.from ?? ""), agent = engineTitle(chat.meta.engine), from = it.from ?? ""
  return <div className="card talk">
    <button aria-expanded={open} onClick={() => set(!open)}>
      <div className="line">{it.by ? <AuthorName of={it.by} name={false} round /> : <Icon of={x ? "both" : "into"} size={13} color="var(--violet)" />}
        <span className="talk-title">{m ? <>{tr("Task ", "Задача ")}<TaskNumber of={m[1]} still />{m[2] !== chat.meta.project && tr(` of ${m[2]}`, ` («${m[2]}»)`)}{tr(" asked the chat", " спросила чат")}</> : <span className="violet">{said(from)}</span>}</span>
        <Icon of={open ? "down" : "right"} size={12} color="var(--faint)" /></div>
      {!open && <div className="muted clamp2"><Numbered of={preview(box.text)} /></div>}
      <div className="small muted">{!x ? it.state === "queued" ? tr(`Queued, ${agent} will read it next`, `В очереди, ${agent} прочтёт следующим`) : <Clock it={it} />
        : x.stand === "answering" ? <span className="shimmer">{tr("The chat is answering it", "Чат отвечает ей")}</span>
          : x.stand === "answered" ? "✓ " + tr("The chat answered it", "Чат ей ответил") + (x.over ? " · " + clock(x.over) : "")
            : x.stand === "silent" ? tr("The chat didn't answer it", "Чат ей не ответил") : tr("Answered along with your message, below", "Ответ вместе с ответом вам, ниже")}</div>
    </button>
    {open && <div className="talk-body"><div className="small muted">{x ? tr("The agents talk here: nothing is asked of you", "Это разговор агентов: от вас ничего не нужно")
      : from.startsWith("The command ") || from === "News of the commands" ? tr("The app says how the task's command goes", "Приложение сообщает, как идёт команда задачи")
        : from.startsWith("Message from ") || from === "Messages from programs" ? tr("Written by a program, not by you", "Написала программа, а не вы") : tr("Written by another agent, not by you", "Написал другой агент, а не вы")}</div>
      <Text of={box.text} />{x && <Rows of={x.inside} />}</div>}
  </div>
}

function News({ box }: { box: Box }) {
  const app = useApp(), chat = useWatched(useChat()!.model), [open, set] = useState(false), it = box.item, x = chat.newsTurn(box), general = !chat.meta.project
  const n = it.news ?? [], steps = newsSteps(x), last = steps.at(-1), more = steps.length - 1, by: Author = { kind: general ? "hq" : "chat" }, manager = authorWords(by)
  const title = n.some(l => l.what === "given" || l.what === "apart") ? tr("News from the projects", "Новости из проектов") : n.length === 1 && n[0].key ? tr("News of a task", "Новость задачи") : tr("News of the tasks", "Новости задач")
  return <div className="card talk">
    <button aria-expanded={open} onClick={() => set(!open)}>
      <div className="line">{it.by ? <AuthorName of={it.by} here={chat.meta.project} round /> : <Icon of="list" size={13} color="var(--muted)" />}<span className="talk-title muted cut">{title}</span><Clock it={it} /><Icon of={open ? "down" : "right"} size={12} color="var(--faint)" /></div>
      {!it.news && !open && <div className="clamp3"><Numbered of={preview(box.text)} /></div>}
      {!open && x.lines.slice(0, 3).map((l, i) => <NewsRow key={i} l={l} />)}
      {!open && x.lines.length > 3 && <div className="small muted">{tr(`and ${x.lines.length - 3} more`, `и ещё ${x.lines.length - 3}`)}</div>}
      {x.working ? <div className="small muted shimmer">{tr(`${manager} is on it`, `${manager} занимается этим`)}</div>
        : last && !open && <div className="small muted line"><Icon of="into" size={12} /><span className="clamp2">{manager + ": " + toolInfo(last.item).title + (more > 0 ? tr(` and ${more} more`, ` и ещё ${more}`) : "")}</span></div>}
    </button>
    {open && <div className="talk-body"><div className="small muted">{tr("The app told the chat of this by itself", "Приложение само сообщило об этом чату")}</div>
      {it.news ? n.map((l, i) => <div key={i} className="news-one">{l.key ? <button className="opens" onClick={() => app.openTask(l.key!)}><NewsRow l={l} /><Icon of="right" size={11} color="var(--faint)" /></button> : <NewsRow l={l} />}{l.text && <Text of={l.text} />}</div>) : <Text of={box.text} />}
      {x.inside.length > 0 && <><div className="small violet strong">{general ? tr("What the general chat did", "Что сделал общий чат") : tr("What the project chat did", "Что сделал чат проекта")}</div><Rows of={x.inside} /></>}</div>}
  </div>
}

function NewsRow({ l }: { l: NewsLine }) {
  const [sign, color] = look(l), what = happened(l)
  return <div className="news-row"><Icon of={sign} size={12} color={color} /><span className="clamp2">{l.title ? <>{(l.project ? l.project + ": " : "") + l.title}{what && <span className="muted"> · {what}</span>}</> : what}</span></div>
}
function look(l: NewsLine): [Sign, string] {
  switch (l.what === "given" ? l.how ?? "" : l.what) {
    case "done": return ["check", "var(--accent)"]
    case "asks": case "talked": case "blocked": case "paused": return ["alert", "var(--attention)"]
    case "failed": case "gone": case "halted": return ["warning", "var(--red)"]
    case "started": case "goes on": case "joined": case "restored": case "let go": return ["play", "var(--accent)"]
    case "stopped": case "held": return ["pause", "var(--muted)"]
    case "cancelled": return ["cross", "var(--muted)"]
    case "undone": return ["back", "var(--muted)"]
    case "returned": return ["forth", "var(--accent)"]
    case "waits": case "limit": case "apart": case "late": case "quiet": case "holds": case "due": return ["hourglass", "var(--muted)"]
    case "said": case "refused": return ["terminal", "var(--muted)"]
    default: return ["dot", "var(--muted)"]
  }
}
/** What happened, after the task's title. */
function happened(l: NewsLine): string | undefined {
  switch (l.what) {
    case "added": return tr("new on the list", "новая в списке")
    case "started": return tr("started", "началась")
    case "goes on": return tr("goes on", "продолжается")
    case "joined": return tr("started, along with another", "началась вместе с другой")
    case "left": return tr("back on the list", "вернулась в список")
    case "answered": return tr("you answered in it", "вы ответили в ней")
    case "done": return tr("done", "готова")
    case "asks": case "talked": return tr("needs you", "ждёт вас")
    case "failed": return tr("didn't go through", "не получилась")
    case "holds": return tr("holds up others", "задерживает другие")
    case "stopped": return trc("stopped", "остановлена")
    case "quiet": return tr("its command has gone quiet", "её команда замолчала")
    case "cancelled": return tr("cancelled", "отменена")
    case "restored": return tr("to be done after all", "снова в работе")
    case "undone": return tr("its changes undone", "изменения убраны")
    case "returned": return tr("its changes are back", "изменения возвращены")
    case "waits": return tr("waits", "ждёт")
    case "others": return tr("in touch with another project", "на связи с другим проектом")
    case "held": return tr("The tasks are on hold", "Задачи на паузе")
    case "let go": return tr("The tasks go on", "Задачи идут дальше")
    case "halted": return tr("The tasks stopped", "Задачи остановились")
    case "limit": return tr("The tasks wait for a limit", "Задачи ждут лимита")
    case "apart": return tr("nothing yet", "пока нет вестей")
    case "due": return tr("was put off till now", "отложено до этого времени")
    case "given": switch (l.how) {
      case "done": return tr("done", "готова")
      case "asks": return tr("asks something", "спрашивает")
      case "blocked": case "held": case "paused": return tr("needs you", "ждёт вас")
      case "cancelled": return tr("cancelled", "отменена")
      case "late": return tr("nothing yet", "пока нет вестей")
      case undefined: case "": return
      default: return tr("didn't go through", "не получилась")
    }
  }
}
