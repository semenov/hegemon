import "../settings.css"
import { type ReactNode, useEffect, useState } from "react"
import { type App, go, goInstead, hrefOf, type Route, why } from "../app.ts"
import { agentsOf, engineName, googleKeeps, isReady, running } from "../model/agents.ts"
import { chooseTongue, chosenTongue, firstOf, fullStop, said, tongue, tongueName, tr, trc } from "../model/language.ts"
import { effortName, levelOf, modelLabel, modelNote, modelOf, type ModelPick } from "../model/models.ts"
import { dayMonth, moment } from "../model/times.ts"
import { tongues } from "../model/words.ts"
import { SpeechModels } from "./dictating.tsx"
import { Icon, type Sign } from "./icons.tsx"
import { ModelPanel } from "./model.tsx"
import { mod } from "./keys.tsx"
import { connectionWords, IconPress, Panel, Sure } from "./parts.tsx"
import { shell } from "../shell.ts"
import { useApp, useNow, useWatched, useWide } from "./use.ts"

const Section = ({ title, children }: { title: string; children: ReactNode }) => <section className="group named"><h2>{title}</h2><div className="plate">{children}</div></section>
const Says = ({ name, children }: { name: string; children: ReactNode }) => <div className="plate-row"><b className="grow">{name}</b><span className="muted">{children}</span></div>
const More = ({ bright }: { bright?: boolean }) => <Icon of="right" size={bright ? 11 : 12} color={bright ? "var(--accent)" : "var(--faint)"} />
const Opens = ({ name, value, to }: { name: string; value?: string; to: string }) => <a className="plate-row" href={to}><b className="grow">{name}</b>{value && <span className="muted cut">{value}</span>}<More /></a>
/** Out of the page, in a tab of its own. */
const Leads = ({ name, words, to }: { name: string; words?: string; to: string }) => <a className="plate-row" href={to} target="_blank" rel="noreferrer noopener"><span className="grow"><b>{name}</b>{words && <small>{words}</small>}</span><More /></a>
/** A setting's first line: its name and what's chosen, which opens the others. What that means stands under it, as wide as the row. */
const Chosen = ({ name, value, sign }: { name: string; value: string; sign: ReactNode }) => <span className="chosen"><b>{name}</b><span>{value}{sign}</span></span>

// The app's words for what one comes to from elsewhere too
const POLICY = "https://lunokod.semenov.ai/privacy?lang=", PROBLEMS = "https://github.com/semenov/lunokod/issues"

/** On a phone the settings are sheets over the list, as the app's: the large title, a cross, and those opened from them over them. */
export function SettingsSheets({ at }: { at: Route["at"] }) {
  const inner = at === "devices" ? <Sheet key="devices" title={tr("Devices", "Устройства")} to={{ at: "settings" }} top><DevicesPage /></Sheet> : at === "dictation" && <Sheet key="dictation" title={tr("Dictation", "Диктовка")} to={{ at: "settings" }} top><DictationPage /></Sheet>
  return <><Sheet title={tr("Settings", "Настройки")} to={{ at: "home" }} top={!inner}><SettingsPage /></Sheet>{inner}</>
}
export const inSheets = (at: Route["at"]) => at === "settings" || at === "devices" || at === "dictation"
/** Closed, it gives its place in the history to what's under it: "back" doesn't open it again. */
function Sheet({ title, to, top, children }: { title: string; to: Route; /** What the app has to say is seen here: under a window it would be hidden. */ top: boolean; children: ReactNode }) {
  const app = useApp(), close = () => goInstead(to)
  return <Panel close={close} label={title}><div className="page full-sheet"><div className="page-in"><div className="sheet-head"><h1>{title}</h1><IconPress of="cross" size={14} label={tr("Close", "Закрыть")} onClick={close} /></div>{children}</div></div>
    {top && app.notice && <div className="notice" role="status">{app.notice}</div>}</Panel>
}

/** The browser's language as the app calls the system's. */
function browsers(): string { const t = firstOf(navigator.languages); return t === "ru" ? tr("Russian", "русский") : t === "en" ? tr("English", "английский") : tongueName[t] }
function LanguageRow() {
  const now = chosenTongue() ?? "", name = (t: string) => t ? tongueName[t as keyof typeof tongueName] : shell ? tr("System", "Как в системе") : tr("As in the browser", "Как в браузере"), title = tr("Language", "Язык")
  return <label className="plate-row setting"><Chosen name={title} value={name(now)} sign={<Icon of="upDown" size={13} />} />
    <small>{now ? tr("On this device only. The agents answer in the language you write in.", "Только на этом устройстве. Агенты отвечают на языке, на котором пишете вы.") : shell ? tr(`As in the system, now ${browsers()}.`, `Как в системе, сейчас ${browsers()}.`) : tr(`As in this browser, now ${browsers()}.`, `Как в этом браузере, сейчас ${browsers()}.`)}</small>
    <select aria-label={title} value={now} onChange={e => chooseTongue(tongues.find(x => x === e.target.value))}>{["", ...tongues].map(t => <option key={t} value={t}>{name(t)}</option>)}</select></label>
}
/** How the page reaches the computer: the one given by the computer itself is open only on it (docs/web-calls.md). */
const way = (app: App) => app.link.state !== "online" ? tr("None now", "Сейчас нет") : app.remote ? tr("Through Lunokod's server", "Через сервер Lunokod") : trc("On this Mac", "На этом Маке")
const agentsWord = (ready: string[]) => !ready.length ? tr("None connected", "Не подключены") : ready.length < 3 ? ready.join(", ") : tr(`${ready.length} connected`, `Подключено: ${ready.length}`)

function Switch({ name, words, note, on, set }: { name: string; words: string; note?: string; on: boolean; set(on: boolean): void }) {
  return <label className="plate-row switch"><span className="grow"><b>{name}</b><small>{words}</small>{note && <small className="bright">{note}</small>}</span><input type="checkbox" role="switch" checked={on} onChange={e => set(e.target.checked)} /></label>
}

/** What SettingsSheet.swift has, without what a browser isn't let do: tying devices, the email, installing agents (docs/web-app.md). */
export function SettingsPage() {
  const app = useWatched(useApp()), s = app.settings, rest = app.list?.rest, now = useNow(60_000), [leaving, leave] = useState(false)
  const speech = useWatched(app.voice.speech), online = app.link.state === "online", model = speech.state(), [tied, count] = useState<number>()
  useEffect(() => { if (online) speech.look() }, [speech, online])
  useEffect(() => { if (online) app.link.call("GET", "/api/devices").then(b => count(b?.devices?.length), () => {}) }, [app, online])
  if (!s || !rest) return <div className="wait"><span className="spinner big" /></div>
  const version = app.link.welcome?.version || tr("From the sources", "Из исходников"), ready = agentsOf(rest, now).filter(isReady).map(a => engineName[a.engine]), sleep = rest.sleep, name = app.link.welcome?.name ?? ""
  return <>
    <Section title={tr("App", "Приложение")}>
      <LanguageRow />
      <a className="plate-row setting" href={hrefOf({ at: "dictation" })}><Chosen name={tr("Dictation", "Диктовка")} value={model?.name ?? ""} sign={<More bright />} />
        {model && <small>{model.state === "ready" ? tr("Recognized on the computer.", "Распознаётся на компьютере.") : tr("The computer hasn't downloaded it yet.", "Компьютер её ещё не скачал.")}</small>}</a>
      <button className="plate-row for-keys" onClick={() => app.showKeys(true)}><b className="grow">{tr("Keyboard shortcuts", "Сочетания клавиш")}</b><span className="muted">{mod("/")}</span></button>
      <Leads name={tr("Report a problem", "Сообщить о проблеме")} words={tr("On GitHub, where everybody sees it. From the app it goes to Lunokod's makers alone.", "На GitHub, где это видят все. Из приложения оно придёт только разработчикам Lunokod.")} to={PROBLEMS} />
      <Leads name={tr("Privacy", "Конфиденциальность")} to={POLICY + tongue} />
    </Section>
    <NewChats />
    <Section title={tr("Notifications", "Уведомления")}>
      <InBrowser />
      <Switch name={tr("When it's done", "Когда готово")} words={tr("An answer is ready, a task is done. Off: only when an agent waits for you or the work stopped.", "Ответ готов, задача сделана. Если выключить: только когда агент ждёт вас или работа остановилась.")} on={!!s.push_done} set={push_done => app.set({ push_done })} />
    </Section>
    <Section title={trc("Mac", "Мак")}>
      <div className="plate-row"><b className="grow cut">{name}</b><span style={{ color: app.link.state === "online" ? "var(--green)" : "var(--muted)" }}>{connectionWords(app.link.state)}</span></div>
      <Says name={tr("Connection", "Связь")}>{way(app)}</Says>
      <Says name={tr("Lunokod's version", "Версия Lunokod")}>{version}</Says>
      {sleep && <Switch name={sleep.laptop ? tr("Don't sleep while plugged in", "Не засыпать на зарядке") : tr("Don't fall asleep", "Не засыпать")}
        words={trc("The Mac can always be reached from your phone; its display still goes off.", "Мак всегда доступен с телефона, экран при этом гаснет.") + (sleep.laptop ? tr(" On battery or with the lid closed it sleeps as usual.", " От батареи и с закрытой крышкой он засыпает как обычно.") : "")}
        note={sleep.off ? trc("Sleep on the Mac is already off right now, without Lunokod: it stays awake whatever is chosen here.", "Сейчас сон на Маке уже отключён без Lunokod: он не заснёт, что бы здесь ни было выбрано.") : undefined} on={!!s.stay_awake} set={stay_awake => app.set({ stay_awake })} />}
      <Opens name={tr("Agents and usage", "Агенты и расход")} value={agentsWord(ready)} to={hrefOf({ at: "usage" })} />
      <Opens name={tr("Devices", "Устройства")} value={tied ? `${tied}` : undefined} to={hrefOf({ at: "devices" })} />
      <button className="plate-row" onClick={() => app.remote ? go({ at: "computer" }) : leave(true)}><b className="bad">{shell ? tr("Disconnect this device", "Отключить это устройство") : tr("Disconnect this browser", "Отключить этот браузер")}</b></button>
    </Section>
    {leaving && <Sure title={tr("Disconnect this browser?", "Отключить этот браузер?")} words={tr("The chats stay on the computer. To open them here again, run “~/.local/bin/lunokod web” in its Terminal.", "Чаты останутся на компьютере. Чтобы снова открыть их здесь, выполните «~/.local/bin/lunokod web» в его Терминале.")}
      yes={tr("Disconnect", "Отключить")} no={tr("Cancel", "Отмена")} onYes={() => { leave(false); app.leave() }} onNo={() => leave(false)} />}
  </>
}

export const DictationPage = () => <SpeechModels />

/** This browser's own switch. The browser asks for its permission only once it's pressed. */
function InBrowser() {
  const { notes } = useApp()
  useWatched(notes)
  if (!notes.can) return null
  return <Switch name={shell ? tr("On this computer", "На этом компьютере") : tr("In this browser", "В этом браузере")} on={notes.on} set={on => notes.set(on)}
    words={shell ? tr("Questions, answers and finished tasks, also with the window closed, until you quit Lunokod.", "Вопросы, ответы и готовые задачи, в том числе с закрытым окном, пока вы не вышли из Lunokod.") : tr("Questions, answers and finished tasks, while this page is open, even in the background.", "Вопросы, ответы и готовые задачи, пока эта страница открыта, хотя бы в фоне.")}
    note={notes.refused ? tr("The browser forbids them for this page: allow notifications in its settings for this site.", "Браузер запретил их этой странице: разрешите уведомления в его настройках для этого сайта.")
      : notes.tooOld ? tr("Update the computer", "Обновите компьютер")
      : notes.on && shell ? tr("If none appear, allow Lunokod's notifications in the computer's own settings.", "Если они не появляются, разрешите уведомления Lunokod в настройках самого компьютера.")
      : notes.on ? tr("If none appear, allow this browser's notifications in the computer's own settings.", "Если они не появляются, разрешите уведомления браузера в настройках самого компьютера.") : undefined} />
}

/** The agent and the model of new chats, one choice: every model belongs to an agent. */
function NewChats() {
  const app = useWatched(useApp()), s = app.settings!, start = app.list!.rest.start, all = app.models ?? [], [choosing, choose] = useState(false), wide = useWide(800)
  // Nothing chosen: what the computer takes then, Claude where there is one
  const chosen = s.model && s.model !== "default" ? s.model : "", now: ModelPick = { model: chosen || (start?.model ?? ""), effort: s.effort || (chosen ? "" : start?.effort ?? "") }, engine = running(now.model), level = levelOf(all, now)
  const none = modelOf(all, ""), about = none && modelNote(none)
  const name = [now.model ? modelLabel(all, now.model) : tr("Default", "По умолчанию") + (about ? tr(`, now ${about}`, `, сейчас ${about}`) : ""), level && effortName(level)].filter(Boolean).join(" · ")
  return <Section title={tr("New chats", "Новые чаты")}>
    <button className="plate-row setting" disabled={!app.models} onClick={() => choose(true)}><Chosen name={tr("Agent and model", "Агент и модель")} value={engineName[engine]} sign={<More bright />} /><span className="model-name">{name}</span>
      {start?.why && <small className="attention">{said(start.why) + fullStop() + (start.model === now.model ? "" : tr(" New chats start on ", " Новые чаты пока начинаются на ") + (running(start.model) === engine ? modelLabel(all, start.model) : engineName[running(start.model)]) + fullStop())}</small>}
      <small>{wide ? tr("New projects start with it. In a chat already begun, change it at the top of the chat.", "С ней начинаются новые проекты. В начатом чате она меняется вверху чата.")
        : tr("New projects start with it. In a chat already begun, change it beside the message box.", "С ней начинаются новые проекты. В начатом чате она меняется рядом с полем ввода.")}</small>
      {engine === "antigravity" && <small>{googleKeeps()}</small>}</button>
    {choosing && <ModelPanel now={now} close={() => choose(false)} set={p => app.set({ model: p.model || "default", effort: p.effort })} />}
  </Section>
}

type Device = { id: string; name: string; kind?: string; added?: string; last_seen?: string; online?: boolean; me?: boolean; app?: string; old?: boolean }
const signs: Record<string, Sign> = { ipad: "tablet", tablet: "tablet", mac: "laptop", linux: "laptop", browser: "globe" }
function here(d: Device): string {
  if (d.me) return tr("This device", "Это устройство")
  if (d.online) return tr("Connected now", "Сейчас на связи")
  const day = (s?: string) => { const at = moment(s); return at && at > 0 ? dayMonth(at) : "" }, seen = day(d.last_seen), added = tr(`added ${day(d.added)}`, `добавлено ${day(d.added)}`)
  return seen ? tr(`Last here ${seen}, ${added}`, `Последний раз ${seen}, ${added}`) : added
}

/** Only to be looked at: who comes in is decided in the apps, which are tied with a code, and by `lunokod web` on the computer. */
export function DevicesPage() {
  const app = useWatched(useApp()), [got, set] = useState<{ computer: string; devices: Device[] }>(), [error, fail] = useState(""), beat = useNow(10_000), online = app.link.state === "online"
  useEffect(() => { if (online) app.link.call("GET", "/api/devices").then(b => { set(b); fail("") }, e => fail(why(e))) }, [app, online, beat])
  if (!got) return error ? <p className="muted">{error}</p> : <div className="wait"><span className="spinner big" /></div>
  return <><p className="muted">{tr(`Connected to ${got.computer}. Each sees all the chats and can give the agents work.`, `Подключены к компьютеру ${got.computer}. Каждое видит все чаты и может давать агентам работу.`)}</p>
    <div className="plate">{got.devices.map(d => <div className="plate-row" key={d.id}><Icon of={signs[d.kind ?? ""] ?? "phone"} size={22} color="var(--muted)" /><span className="grow"><b className="cut">{d.name}</b><small style={{ color: d.me || d.online ? "var(--green)" : undefined }}>{here(d)}</small>
      {d.old && d.app && <small>{tr(`Lunokod ${d.app}: update the app there`, `Lunokod ${d.app}: обновите там приложение`)}</small>}</span></div>)}</div>
    <p className="fine">{shell ? tr("Devices are added, renamed and removed in the app on a phone.", "Добавить, переименовать или убрать устройство можно в приложении на телефоне.") : tr("Devices are added, renamed and removed in the app on a phone or a computer, not in a browser.", "Добавить, переименовать или убрать устройство можно в приложении на телефоне или компьютере, но не в браузере.")}</p></>
}
