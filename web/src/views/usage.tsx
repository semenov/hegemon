import { type CSSProperties, type ReactNode, useEffect, useState } from "react"
import { type App, goInstead, hrefOf, type UsageOf } from "../app.ts"
import { type Agent, agentsOf, endsSoon, type Engine, engineName, engines, type Gauge, gaugeColor, gaugeInside, gaugeTag, googleKeeps, isReady, known, type LimitWindow, mainWindow, paying, percent, poolsOf, programName, usageCard, windowColor, windowName, windowTint } from "../model/agents.ts"
import { isLinux, tr, trc } from "../model/language.ts"
import { plain } from "../model/markdown.ts"
import { agentsNow, amount, type Axis, axisName, capName, capSteps, ceilingOf, compact, engineAbout, groupName, installing, isIdle, paceSpan, partsOf, periodName, periods, share, signIn, type TaskPace, usageLabel, usagePath, type UsageReport, type UsageRow, windowBrief, windowReset, windowSoon, windowTitle, windowWords } from "../model/usage.ts"
import { dayMonth, dayTime, type Ms } from "../model/times.ts"
import { Icon } from "./icons.tsx"
import { Choices, CopyLine, Panel, Pick } from "./parts.tsx"
import { useApp, useEvery, useNow, useWatched } from "./use.ts"

// The agents and what they use (UsagePage.kt, UsageView.swift, Agents.swift, PaceCard.swift): does every agent work and will its limits last, and what they go on.

const Waiting = () => <div className="wait small-wait"><span className="spinner big" /></div>
const Fine = ({ children, color }: { children: ReactNode; color?: string }) => <p className="fine" style={{ color }}>{children}</p>
/** `mark`: the percent where the tasks stop. */
const Meter = ({ value, color, thin, mark }: { value: number; color: string; thin?: boolean; mark?: number }) =>
  <div className={"meter" + (thin ? " thin" : "")} aria-hidden>{value > 0 && <i style={{ width: `${Math.min(1, value) * 100}%`, background: color }} />}{mark !== undefined && <b style={{ insetInlineStart: `${mark}%` }} />}</div>

/** How much is used, as a ring with the percent in it; two limits counted apart are two rings, one in the other. */
function Ring({ of: g, size }: { of: Gauge; size: number }) {
  const inside = gaugeInside(g), line = size * 0.085, two = g.parts.length > 1
  const label = `${engineName[g.engine]}: ` + (g.metered ? tr("paid by use", "оплата по расходу") : inside === "—" ? tr("limits not known yet", "лимиты пока неизвестны") : tr(`${inside.slice(0, -1)}% used`, `потрачено ${inside.slice(0, -1)}%`))
  return <svg className="ring" width={size} height={size} style={{ "--s": size } as CSSProperties} viewBox={`0 0 ${size} ${size}`} role="img" aria-label={label}>
    {g.parts.map((p, i) => {
      const r = size / 2 - line / 2 - i * (line + 1.5), n = p.of && known(p.of), c = { cx: size / 2, cy: size / 2, r, fill: "none", strokeWidth: line }
      return <g key={i} transform={`rotate(-90 ${size / 2} ${size / 2})`}><circle {...c} stroke="var(--line)" />{!!n && n > 0 && <circle {...c} stroke={p.color} strokeLinecap="round" pathLength={100} strokeDasharray={`${Math.min(100, Math.max(2, n * 100))} 200`} />}</g>
    })}
    <text x="50%" y="50%" dy=".35em" textAnchor="middle" fontWeight={600} fontSize={size * (two ? 0.23 : 0.27) / (inside.length > 3 ? 1.25 : 1)} fill={gaugeColor(g)}>{inside}</text>
  </svg>
}

/** Over the list of projects: a ring for each agent, and whether the limits last. */
export function AgentsCard({ on, now }: { on: boolean; now: Ms }) {
  const app = useApp(), all = agentsOf(app.list?.rest ?? {}, now), c = usageCard(all, now), to = hrefOf({ at: "usage" }), kind = "counts" + (on ? " on" : "")
  if (!c.gauges.length) return all.every(a => a.state === "unknown") ? null : <a className={kind} href={to}><div className="line"><b>{tr("Connect an agent", "Подключите агента")}</b><Icon of="right" size={12} color="var(--faint)" className="at-end" /></div>
    <Fine>{c.out.length ? trc("On your Mac, but can't work yet: ", "Есть на Маке, но пока не работает: ") + c.out.join(", ") : trc("Claude Code, Codex, OpenCode or Antigravity: it does the work on your Mac.", "Claude Code, Codex, OpenCode или Antigravity: он и работает на вашем Маке.")}</Fine></a>
  return <a className={kind} href={to}><div className="card-head"><Icon of="bars" color="var(--accent)" /><b>{tr("Usage", "Расход")}</b><span className="verdict at-end cut" style={{ color: c.verdict.color }}>{c.verdict.text}</span><Icon of="right" size={12} color="var(--faint)" /></div>
    {c.cells.length === 0 ? <div className="rings">{c.gauges.map(g => <span key={g.engine}><Ring of={g} size={42} /><small className="cut">{engineName[g.engine]} {gaugeTag(g)}</small></span>)}</div>
      : <div className={"rings" + (c.cells.length > 2 ? "" : " beside")}>{c.cells.map((x, i) => <span key={i}><Ring of={x.gauge} size={c.cells.length > 2 ? 42 : 48} /><span><b className="cut">{x.title}</b>{x.lines.slice(0, c.cells.length > 2 ? 1 : 2).map((l, i) => <small key={i} className="cut" title={l.text} style={{ color: l.color }}>{l.text}</small>)}</span></span>)}</div>}
  </a>
}

/** Asked for when the page is opened and when `anew` changes; meanwhile what was there last time. */
function useReports(paths: string[], anew: unknown = 0): (UsageReport | undefined)[] {
  const app = useApp(), online = app.link.state === "online", key = paths.join("\n")
  useEffect(() => {
    if (!online) return
    let mine = true
    ;(async () => { for (const p of key.split("\n")) if (!mine || !await app.report(p)) return })()
    return () => { mine = false }
  }, [app, online, key, anew])
  return paths.map(p => app.reports.get(p))
}

/** None can work on this computer, and they've been looked for. */
const noneReady = (app: App, now: Ms) => { const all = app.list && agentsNow(agentsOf(app.list.rest, now)); return !!all?.known && !all.here.some(isReady) }
/** While none can work, whoever installs one or signs in sits in a terminal, perhaps of another computer: so the page looks by itself. */
function Peeking() {
  const app = useApp()
  useEvery(15_000, app, () => app.peekForAgents())
  return null
}
/** In place of the box where one would write to a project: there's nobody to read it yet. Undefined: there is. */
export function useNoAgent(): ReactNode {
  const app = useWatched(useApp()), now = useNow(30_000)
  return noneReady(app, now) ? <div className="composer"><Peeking /><a className="field no-agent" href={hrefOf({ at: "usage" })}><span className="grow"><b>{tr("Connect an agent", "Подключите агента")}</b><span className="muted small">{trc("They do the work on your Mac. One is enough to begin.", "Они работают на вашем Маке. Для начала хватит одного.")}</span></span><Icon of="right" size={14} color="var(--faint)" /></a></div> : undefined
}

// Kept while the page is open: back from one of them, it's as it was left
let lastDays = 7, lastAxis: Axis = "project"

export function UsagePage() {
  const app = useWatched(useApp()), now = useNow(30_000), online = app.link.state === "online", [days, setDays] = useState(lastDays), [axis, setAxis] = useState(lastAxis)
  // Some limits are measured only every few hours by themselves; and one may be back from signing in elsewhere
  useEffect(() => {
    if (!online) return
    const look = () => { if (!document.hidden) app.lookForAgents() }
    look(); document.addEventListener("visibilitychange", look)
    return () => document.removeEventListener("visibilitychange", look)
  }, [app, online])
  const [report] = useReports([usagePath(axis, days)], app.looking)
  if (!app.list) return <Waiting />
  const all = agentsNow(agentsOf(app.list.rest, now)), open = (axis: Axis, name: string) => hrefOf({ at: "usageOf", axis, name, days })
  return <>
    <Overview all={all} now={now} open={p => open("pool", p)} />
    {app.noReports ? null : !report ? all.known && <Waiting /> : (report.total.n > 0 || all.here.some(isReady)) && <section className="group">
      <div className="line"><h2 className="grow">{tr("What it goes on", "На что уходит")}</h2><Pick all={periods} picked={days} name={periodName} label={tr("Period", "Период")} pick={d => setDays(lastDays = d)} /></div>
      <Choices all={["project", "task", "model"] as Axis[]} picked={axis} name={axisName} pick={a => setAxis(lastAxis = a)} />
      <div className="plate">{report.total.n === 0 ? <div className="plate-row muted">{tr("Nothing in this time", "За это время ничего")}</div> : <>
        <div className="plate-row muted small total"><span className="grow">{tr("Total", "Всего")}</span>{compact(report.total, "total") + tr(" tokens", " токенов")}</div>
        <Rows key={axis + days} axis={axis} first={report} path={o => usagePath(axis, days, "", "", o)} to={n => open(axis, n)} />
        <a className="plate-row small" href={open("", "")}><b className="grow">{tr("More details", "Подробнее")}</b><Icon of="right" size={12} color="var(--faint)" /></a></>}</div>
    </section>}
  </>
}

// The agents

function Overview({ all, now, open }: { all: ReturnType<typeof agentsNow>; now: Ms; open(pool: string): string }) {
  const app = useApp(), [adding, add] = useState(false), again = app.looking ? <span className="spinner at-end" /> : <button className="accent strong at-end" onClick={() => app.lookForAgents()}>{tr("Check again", "Проверить снова")}</button>
  const itself = <><Peeking /><p className="muted small">{tr("Once an agent is installed and signed in, this page notices it by itself.", "Когда вы установите агента и войдёте в аккаунт, страница заметит это сама.")}</p></>
  if (!all.known) return <Waiting />
  if (!all.here.length) return <section className="group"><h2>{tr("Connect an agent", "Подключите агента")}</h2><p className="muted small">{trc("They do the work on your Mac. One is enough to begin.", "Они работают на вашем Маке. Для начала хватит одного.")}</p>{all.absent.map(a => <div className="plate" key={a.engine}><AgentCard of={a} /></div>)}{itself}<div className="line small under">{again}</div></section>
  return <section className="group"><h2 style={{ color: all.verdict.color }}>{all.verdict.text}</h2>
    <div className="plate">{all.here.map(a => isReady(a) ? <AgentRow key={a.engine} of={a} now={now} to={open(a.pools[0]?.[0].pool ?? poolsOf[a.engine][0])} /> : <AgentCard key={a.engine} of={a} />)}</div>
    <div className="line small under">{all.absent.length > 0 && <button className="accent strong" onClick={() => add(true)}>{tr("Add an agent", "Добавить агента")}</button>}
      {again}</div>
    {!all.here.some(isReady) && itself}
    {adding && <Panel close={() => add(false)} wide label={tr("Add an agent", "Добавить агента")}><div className="model-panel"><h2>{tr("Add an agent", "Добавить агента")}</h2><div className="models">{all.absent.map(a => <div className="plate raised" key={a.engine}><AgentCard of={a} /></div>)}</div></div></Panel>}
  </section>
}

function AgentRow({ of: a, now, to }: { of: Agent; now: Ms; to: string }) {
  const idle = (p: LimitWindow[]) => !p.length ? tr("Limits are known after its next answer", "Лимиты станут известны после следующего ответа") : p.some(w => w.state === "over") ? tr("Has reset, not measured since", "Сбросился, нового замера нет") : tr("Not being used", "Не тратится")
  const share = (w: LimitWindow) => <span className="share"><span className="muted">{windowName(w)}</span> <b>{percent(w.used)}</b></span>
  const shown = a.pools.map(p => ({ p, w: isIdle(p) ? undefined : mainWindow(p) })), one = shown.length === 1 ? shown[0].w : undefined, ends = endsSoon(a, now), day = ends ? dayMonth(ends, true) : ""
  return <a className="plate-row agent" href={to}><div className="line"><span className="dot online" role="img" aria-label={tr("Connected", "Подключён")} /><b>{programName(a.engine)}</b>{a.plan && <span className="muted small">{a.plan}</span>}<span className="grow" />{one && share(one)}<Icon of="right" size={12} color="var(--faint)" /></div>
    {ends && <Fine color="var(--attention)">{tr(`Sign in again soon: this one ends by ${day}`, `Скоро нужен новый вход: этот закончится не позже ${day}`)}</Fine>}
    {a.metered ? <Fine>{tr("Paid by use, with an API key", "Оплата по расходу, по ключу API")}</Fine> : !shown.length && <Fine>{idle([])}</Fine>}
    {shown.map(({ p, w }) => <div className="pool" key={p[0].pool}>
      {shown.length > 1 && <div className="line small muted"><span className="strong grow">{groupName(p[0].pool)}</span>{w ? share(w) : idle(p)}</div>}
      {w ? <><Meter value={w.used} color={windowColor(w)} mark={w.cap} /><Fine color={windowTint(w)}>{windowWords(w, now)}</Fine>
        {p.length > 1 && <Fine>{p.filter(x => x !== w).map((x, i) => <span key={i}>{i > 0 && " · "}<span style={{ color: windowTint(x) }}>{windowBrief(x, now)}</span></span>)}</Fine>}</> : shown.length === 1 && <Fine>{idle(p)}</Fine>}
    </div>)}
  </a>
}

const Command = ({ words, line }: { words: string; line: string }) => <><p className="muted small">{words}</p><CopyLine line={line} /></>
/** An agent that can't work yet, and what to do in a terminal there: the page itself neither installs nor signs in. */
function AgentCard({ of: a }: { of: Agent }) {
  const e: Engine = a.engine, linux = isLinux(), quiet = (s: string) => <p className="muted small">{s}</p>, [command, page] = installing[e]
  const [word, color] = a.state === "signed_out" ? [tr("Sign in needed", "Нужен вход"), "var(--attention)"] : a.state === "no_plan" ? [tr("No subscription", "Нет подписки"), "var(--attention)"] : a.state === "closed" ? [tr("Closed", "Доступ закрыт"), "var(--red)"]
    : a.state === "absent" ? [tr("Not installed", "Не установлен"), "var(--muted)"] : [tr("Not known", "Неизвестно"), "var(--muted)"]
  return <div className="plate-row agent"><div className="line"><b className="grow">{programName(e)}</b><span className="small strong" style={{ color }}>{word}</span></div>
    {a.state === "signed_out" ? <Command words={linux ? tr("Sign in: run this in a terminal on the computer.", "Войдите: выполните это в терминале на компьютере.") : tr("Sign in: run this in Terminal on the Mac.", "Войдите: выполните это в Терминале на Маке.")} line={signIn(a, linux)} />
      : a.state === "no_plan" ? quiet(tr("Signed in, but without the OpenCode Go subscription, which Lunokod works through.", "Вход есть, но нет подписки OpenCode Go, через которую работает Lunokod."))
      : a.state === "closed" ? quiet(tr("Google has closed Antigravity to this account. Its words are in the chat where it happened.", "Google закрыл этому аккаунту доступ к Antigravity. Его слова есть в том чате, где это случилось."))
      : a.state === "absent" ? <>{quiet(engineAbout(e))}<Command words={linux ? tr("Install: run this in a terminal on the computer.", "Установите: выполните это в терминале на компьютере.") : tr("Install: run this in Terminal on the Mac.", "Установите: выполните это в Терминале на Маке.")} line={command} />
        <a className="link small" href={page} target="_blank" rel="noreferrer noopener">{tr("How to install", "Как установить")}</a>{e === "antigravity" && quiet(googleKeeps())}</>
      : quiet(tr("It hasn't answered yet.", "Пока не ответил."))}
  </div>
}

// What it goes on

/** The largest five, and all of them when asked. What belongs to none of them is always there, last and apart. `path`: of the rows from that one on. */
function Rows({ axis, first, path, to }: { axis: Axis; first: UsageReport; path(offset: number): string; to?(name: string): string }) {
  const app = useApp(), [all, show] = useState(false), [pages, add] = useState<UsageReport[]>([]), [asking, ask] = useState(false), seen = new Set<string>(["@none"])
  const rows = [first, ...pages].flatMap(p => p.rows).filter(r => !seen.has(r.name) && seen.add(r.name)), none = first.rows.find(r => r.name === "@none"), total = first.total.values.total ?? 0
  const more = async () => { if (!all) return show(true); ask(true); const p = await app.report(path(rows.length)); if (p) add([...pages, p]); ask(false) }
  const row = (r: UsageRow) => {
    const x = r.values.total ?? 0, color = r.name === "@none" ? "var(--muted)" : axis === "project" ? "var(--violet)" : ""
    const inside = <><div className="line small"><span className="grow clamp2" style={{ color: color || undefined }}>{plain(usageLabel(axis, r.name, app.list, app.models))}</span><span className="muted number-cell">{compact(r, "total")}</span><b className="number-cell part">{share(x, total)}</b></div><Meter thin value={total ? x / total : 0} color={color || "rgb(92 242 207 / .75)"} /></>
    return to ? <a className="plate-row usage-row" key={r.name} href={to(r.name)}>{inside}</a> : <div className="plate-row usage-row" key={r.name}>{inside}</div>
  }
  return <div className="usage-rows">{(all ? rows : rows.slice(0, 5)).map(row)}
    {(all ? (pages.at(-1) ?? first).more : rows.length > 5) && <button className="plate-row accent strong small" disabled={asking} onClick={more}>{all ? tr("Show more", "Показать ещё") : tr("Show all", "Показать все")}</button>}
    {none && row(none)}</div>
}

// A page deeper

export function usageOfTitle(app: App, r: UsageOf): string {
  const e = r.axis === "pool" ? paying(r.name) : undefined
  return !r.axis ? tr("Usage in detail", "Расход подробно") : e ? programName(e) : plain(usageLabel(r.axis, r.name, app.list, app.models))
}
/** One subscription, project, task or model; with an empty axis everything there is. */
export function UsageOfPage({ of: r }: { of: UsageOf }) {
  const app = useWatched(useApp()), now = useNow(30_000), parts = partsOf(r.axis), got = useReports(parts.map(p => usagePath(p, r.days, r.axis, r.name))), any = got[0]
  const engine = r.axis === "pool" ? paying(r.name) : undefined, agent = engine && app.list && agentsOf(app.list.rest, now)[engines.indexOf(engine)]
  return <>{agent && <Pool of={agent} pool={r.name} now={now} turn={name => goInstead({ ...r, name })} />}
    {app.noReports ? null : !any ? <Waiting /> : <>
      <section className="group"><div className="line"><h2 className="grow">{agent ? tr("What it goes on", "На что уходит") : tr("Usage", "Расход")}</h2><Pick all={periods} picked={periods.includes(r.days) ? r.days : 0} name={periodName} label={tr("Period", "Период")} pick={days => goInstead({ ...r, days })} /></div>
        {any.total.n === 0 ? <p className="muted small">{tr("Nothing went through Lunokod in this time", "Через Lunokod за это время ничего не шло")}</p> : <Sums of={any} whole={!r.axis} />}</section>
      {any.total.n > 0 && parts.map((axis, i) => got[i] && <section className="group" key={axis}><h2 className="lesser">{axisName(axis)}</h2><div className="plate"><Rows axis={axis} first={got[i]!} path={o => usagePath(axis, r.days, r.axis, r.name, o)} /></div></section>)}</>}
  </>
}

/** A subscription's agent, its limits, and how much of them the tasks may use. */
function Pool({ of: a, pool, now, turn }: { of: Agent; pool: string; now: Ms; turn(pool: string): void }) {
  const app = useApp(), name = app.link.welcome?.name ?? "", windows = a.pools.find(p => p[0].pool === pool) ?? [], pools = poolsOf[a.engine].filter(p => !p.endsWith("others") || a.pools.some(x => x[0].pool === p)), title = engineName[a.engine]
  const there = isReady(a) && <p className="muted small">{[tr(`Connected on ${name}`, `Подключён на ${name}`), a.plan].filter(Boolean).join(" · ")}</p>
  if (pool === "OpenRouter") return <>{there}<p className="muted small">{tr("What was paid there until Dec 31. Lunokod doesn't use OpenRouter any more.", "Это оплачено до 31 декабря. Больше Lunokod через OpenRouter не работает.")}</p></>
  if (a.metered) return <>{there}<p className="muted small">{tr("Works with an API key and is paid by use: there are no limits to show.", "Работает по ключу API с оплатой по расходу: лимитов нет.")}</p></>
  return <>{there}{pools.length > 1 && <Choices all={pools} picked={pool} name={groupName} pick={turn} />}
    <section className="group"><div className="plate padded">{windows.map((w, i) => <LimitBar key={i} of={w} now={now} />)}
      {!windows.length && <div><b>{tr("Limit", "Лимит")}</b><Fine>{tr(`Known after ${title}'s next answer`, `Станет известно после следующего ответа ${title}`)}</Fine></div>}</div>
      <Fine>{tr("The percent comes from the provider and counts use outside Lunokod too. The forecast takes the average pace since the last reset. Below are only Lunokod's tokens; models use the limit up at different rates.",
        "Процент сообщает сам сервис, в нём и расход вне Lunokod. Прогноз считается по среднему темпу с последнего сброса. Ниже только токены Lunokod; разные модели тратят лимит с разной скоростью.")}</Fine></section>
    <PaceCard engine={a.engine} windows={windows} /></>
}

/** A window of a limit: how much is used, will it last, when it resets. */
function LimitBar({ of: w, now }: { of: LimitWindow; now: Ms }) {
  const used = known(w), words = windowWords(w, now), reset = windowReset(w, now)
  return <div className="limit"><div className="line"><b className="grow">{windowTitle(w)}</b><span className="muted small">{used === undefined ? "—" : percent(used) + tr(" used", " потрачено")}</span></div>
    <Meter value={used ?? 0} color={windowColor(w)} mark={w.cap} />
    {words && <Fine color={windowTint(w)}>{words + windowSoon(w, now)}</Fine>}{reset && <Fine>{reset}</Fine>}
    {w.cap !== undefined && w.state !== "stops" && w.state !== "capped" && <Fine>{tr(`The mark is the ceiling for tasks, ${w.cap}%`, `Отметка: потолок для задач, ${w.cap}%`)}</Fine>}</div>
}

/** At once or evenly over the week, and a ceiling. All projects have it together. Only where there's a week or a month to go by. */
function PaceCard({ engine, windows }: { engine: Engine; windows: LimitWindow[] }) {
  const app = useApp(), all = app.settings?.pace, of = paceSpan(windows)
  if (!all || !of) return null
  const p: TaskPace = all[engine] ?? {}, cap = ceilingOf(p), set = (to: TaskPace) => app.set({ pace: { [engine]: { even: !!to.even, cap: ceilingOf(to) ?? 0 } } }), ceiling = tr("Ceiling for tasks", "Потолок для задач")
  return <section className="group"><h2>{tr("The limit for tasks", "Лимит для задач")}</h2><div className="plate padded">
    <div className="limit"><b>{tr("When to start them", "Когда начинать")}</b><Choices all={[false, true]} picked={!!p.even} name={e => e ? tr("Evenly", "Равномерно") : tr("At once", "Сразу")} label={tr("When to start them", "Когда начинать")} pick={even => set({ ...p, even })} />
      <Fine>{p.even ? tr("The limit is spread out until its reset. When it's being used faster, new tasks wait; those begun are finished.", "Лимит растягивается до сброса. Если он тратится быстрее, новые задачи ждут, начатые доделываются.")
        : tr("Tasks go without waiting, until the limit is nearly used up.", "Задачи идут без ожидания, пока лимит почти не кончится.")}</Fine></div>
    <div className="limit"><div className="line"><b className="grow">{ceiling}</b><Pick all={capSteps(cap)} picked={cap ?? 100} name={capName} label={ceiling} pick={n => set({ ...p, cap: n })} /></div>
      <Fine>{cap ? tr(`When ${cap}% of ${of} is used, tasks pause until the reset. The rest is left for chats and whatever else you use it for. All use counts, outside Lunokod too.`,
        `Когда потрачено ${cap}% ${of}, задачи встают на паузу до сброса. Остальное остаётся на чаты и другие дела. Считается весь расход, и вне Lunokod тоже.`)
        : tr("Leaves a part of the limit for chats and whatever else you use it for.", "Оставляет часть лимита на чаты и другие дела.")}</Fine></div></div>
    <Fine>{tr("This is for the tasks of all projects together. Chats never wait, and an urgent task can be started at once on its page.", "Это для задач всех проектов вместе. Чаты не ждут никогда, а срочную задачу можно начать сразу на её странице.")
      + (engine === "antigravity" ? tr(" Gemini and Claude / GPT are counted apart, each by the same rule.", " Gemini и Claude / GPT считаются отдельно, правило у них одно.") : "")}</Fine></section>
}

/** What the tokens are made of, and the money where it's known. */
function Sums({ of: r, whole }: { of: UsageReport; whole: boolean }) {
  const v = r.total.values, input = v.input ?? 0, cache = Math.min(input, (v.read ?? 0) + (v.write ?? 0)), service = r.service?.values.total ?? 0
  const line = (name: string, value: string) => <div className="line small"><span className="muted grow">{name}</span><span className="number-cell">{value}</span></div>
  return <div className="plate padded sums">{line(tr("Tokens", "Токенов"), compact(r.total, "total"))}{line(tr("Read anew", "Прочитано заново"), amount(input - cache))}{line(tr("Read from the cache or saved there", "Из кэша и в кэш"), amount(cache))}{line(tr("Written by the model", "Написано моделью"), compact(r.total, "output"))}
    {service > 0 && line(tr("Lunokod's own calls", "Служебные вызовы Lunokod"), amount(service))}{(v.estimate ?? 0) > 0 && line(tr("Claude at API prices", "Claude по ценам API"), compact(r.total, "estimate"))}{(v.usd ?? 0) > 0 && line(tr("Paid through OpenRouter", "Оплачено через OpenRouter"), compact(r.total, "usd"))}
    {whole && r.since > 0 && line(tr("Counted since", "Учёт ведётся с"), dayTime(r.since))}
    {r.total.known.total !== r.total.n && <Fine color="var(--yellow)">{tr("Some calls have no token counts", "Для части вызовов нет числа токенов")}</Fine>}{r.gap && <Fine color="var(--yellow)">{tr("Some records are missing", "Часть записей потеряна")}</Fine>}</div>
}
