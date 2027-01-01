import { shell } from "../shell.ts"
import "../dictation.css"
import { type ReactNode, useEffect, useLayoutEffect, useRef, useState } from "react"
import type { Dictation } from "../model/dictation.ts"
import { fullStop, said, tr } from "../model/language.ts"
import { goodFor, going, languageName, megabytes, progress, type SpeechAsk, type SpeechModel } from "../model/speech.ts"
import { Typing } from "../model/typing.ts"
import { Icon } from "./icons.tsx"
import { Panel, Press, Sure } from "./parts.tsx"
import { useApp, useNow, useWatched } from "./use.ts"

const still = () => matchMedia("(prefers-reduced-motion: reduce)").matches
const useSpeech = () => useWatched(useApp().voice.speech)
/** Where the sound goes, said before the first time. */
const goes = (here: boolean) => here ? tr("Your voice turns into text on your computer. The sound isn't kept.", "Голос превращается в текст на вашем компьютере. Звук не сохраняется.")
  : tr("What you dictate goes to your computer encrypted, is recognized there and isn't kept.", "Звук уйдёт на ваш компьютер в зашифрованном виде, распознается там и не сохранится.")

/** A question or a word with its buttons. */
function Asked({ title, words, close, children }: { title: string; words: string; close(): void; children: ReactNode }) {
  return <Panel close={close} label={title}><div className="sure"><h2>{title}</h2><p>{words}</p><div className="presses">{children}</div></div></Panel>
}

/** The microphone of a field: pressed, it asks what has to be asked first, then `begin`. Gives the press, and what's to be drawn over the page meanwhile. */
export function useMic(keep: string, begin: () => void): [press: () => void, over: ReactNode] {
  const app = useApp(), voice = useWatched(app.voice), speech = voice.speech, [ask, set] = useState<SpeechAsk>(), [models, choose] = useState(false), asking = useRef(false)
  const online = app.link.state === "online", d = voice.of(keep), close = () => set(undefined), title = tr("Dictation", "Диктовка")
  useEffect(() => { if (online) speech.look() }, [speech, online])
  // Another page: what was said is heard to the end and waits in the field
  useEffect(() => () => voice.of(keep)?.finish(), [voice, keep])
  const press = async () => {
    if (asking.current) return
    asking.current = true
    try { const a = await speech.before(); if (a.is === "go") { close(); begin() } else set(a) } finally { asking.current = false }
  }
  const load = (m: SpeechModel) => { speech.agree(); speech.pick(m.id); speech.load(m.id); set({ is: "loading" }) }
  const other = () => { close(); choose(true) }, no = <Press onClick={close}>{tr("No", "Нет")}</Press>, ok = (f: () => void) => <Press main onClick={f}>{tr("Close", "Закрыть")}</Press>
  const over = <>
    {ask?.is === "consent" && <Asked title={tr("Recognize speech on the computer?", "Распознавать речь на компьютере?")} words={goes(speech.here)} close={close}>{no}<Press main onClick={() => { speech.agree(); press() }}>{tr("Dictate", "Диктовать")}</Press></Asked>}
    {ask?.is === "download" && <Asked title={tr("Download speech recognition to the computer?", "Скачать распознавание речи на компьютер?")} close={close}
      words={(ask.language ? tr(`The model ${ask.model.name} knows your language (${languageName(ask.language, false)}). It runs on the computer: ${megabytes(ask.model.size)} MB, once. `, `Ваш язык (${languageName(ask.language, false)}) знает модель ${ask.model.name}. Она работает на компьютере: ${megabytes(ask.model.size)} МБ, один раз. `)
        : tr(`${megabytes(ask.model.size)} MB, once. Then your devices can dictate through it.`, `${megabytes(ask.model.size)} МБ, один раз. После этого ваши устройства смогут диктовать через него.`) + " ") + goes(speech.here)}>
      {no}<Press onClick={other}>{tr("Other models", "Другие модели")}</Press><Press main onClick={() => load(ask.model)}>{tr("Download", "Скачать")}</Press></Asked>}
    {ask?.is === "away" && <Asked title={title} words={tr("Speech is recognized on the computer, and there's no connection to it now.", "Речь распознаётся на компьютере, а связи с ним сейчас нет.")} close={close}>{ok(close)}</Asked>}
    {ask?.is === "say" && <Asked title={title} words={ask.text} close={close}>{ok(close)}</Asked>}
    {ask?.is === "loading" && <Loading close={close} speak={press} />}
    {models && <Panel wide close={() => choose(false)} label={title}><div className="model-panel"><h2>{title}</h2><div className="models"><SpeechModels /></div><Press onClick={() => choose(false)}>{tr("Done", "Готово")}</Press></div></Panel>}
    {voice.trouble?.keep === keep && <Asked title={title} words={voice.trouble.text} close={() => voice.say()}>{ok(() => voice.say())}</Asked>}
    {voice.tip === keep && <Asked title={tr("So that Safari doesn't ask every time", "Чтобы Safari не спрашивал каждый раз")} close={() => voice.tipRead()}
      words={tr("Safari soon forgets that the microphone is allowed. To have it remember: the button to the left of the address → Website Settings → Microphone → Allow.", "Safari быстро забывает, что микрофон разрешён. Чтобы он запомнил: кнопка слева от адреса → Настройки сайта → Микрофон → Разрешить.")}>{ok(() => voice.tipRead())}</Asked>}
    {d?.stuck && <Stuck of={d} />}
  </>
  return [press, over]
}
/** Closed by an answer only: the sound is still there. */
const Stuck = ({ of: d }: { of: Dictation }) => <Asked title={tr("Dictation", "Диктовка")} close={() => {}} words={(d.stuck!.why ? d.stuck!.why.replace(/\.$/, "") + fullStop() + " " : "") + tr("The recognition stopped. What you said is still here and can be recognized once more.", "Распознавание остановилось. Сказанное сохранилось, его можно распознать ещё раз.")}>
  <Press onClick={() => d.leave()}>{tr("Leave it so", "Оставить как есть")}</Press><Press main onClick={() => d.again()}>{tr("Try again", "Попробовать снова")}</Press></Asked>

/** Without a model it's violet with a small arrow, the loading round its edge. */
export function MicButton({ press, off, bright }: { press(): void; off?: boolean; /** It's the main thing here: there's nothing to send yet. */ bright?: boolean }) {
  const m = useSpeech().state(), lacks = !!m && m.state !== "ready", name = lacks ? tr("Dictate, needs a download", "Диктовать, нужна загрузка") : tr("Dictate", "Диктовать")
  return <button className={"mic" + (lacks ? " lacks" : bright ? " bright" : "")} disabled={off} aria-label={name} title={name} onClick={press}><Icon of="micFull" size={bright ? 23 : 20} />
    {lacks && <i><Icon of="arrowDown" size={9} /></i>}{going(m) && <Ring of={progress(m)} size={40} wide={2.5} />}</button>
}
function Ring({ of, size, wide }: { of: number; size: number; wide: number }) {
  const r = (size - wide) / 2, all = 2 * Math.PI * r
  return <svg className="ring" width={size} height={size} viewBox={`0 0 ${size} ${size}`} fill="none" strokeWidth={wide} aria-hidden><defs><linearGradient id="aurora" x1="0" y1="0" x2="1" y2="1"><stop stopColor="#5CF2CF" /><stop offset="1" stopColor="#9D8CFF" /></linearGradient></defs>
    <circle cx={size / 2} cy={size / 2} r={r} stroke="var(--raised)" /><circle className="part-of" cx={size / 2} cy={size / 2} r={r} stroke="url(#aurora)" strokeLinecap="round" strokeDasharray={all} strokeDashoffset={all * (1 - Math.max(.01, of))} transform={`rotate(-90 ${size / 2} ${size / 2})`} /></svg>
}

/** In the field's place while one dictates: the text as it's heard, and under it what can be done. */
export function Dictating({ of, asking, stopped, send }: { of: Dictation; stopped(): void; /** The browser asks for the microphone. */ asking: boolean; send(): void }) {
  const d = useWatched(of), box = useRef<HTMLDivElement>(null), on = d.phase === "recording", stop = tr("Stop dictation", "Закончить диктовку")
  useNow(250) // the seconds go
  useEffect(() => { box.current?.focus({ preventScroll: true }) }, [d])
  const hint = d.phase === "starting" ? asking ? shell ? tr("Allow the microphone: the system is asking about it", "Разрешите микрофон: система спрашивает о нём") : tr("Allow the microphone: the browser is asking about it", "Разрешите микрофон: браузер спрашивает о нём") : "" // nothing till it hears: a word said before that is lost
    : d.cut ? tr("Goes on by itself once the microphone is free", "Продолжится сама, когда микрофон освободится") : d.waiting ? tr("Speak, the text comes once the computer answers…", "Говорите, текст появится, когда компьютер ответит…")
    : d.preparing ? tr("Speak, the text comes in a moment…", "Говорите, текст появится через пару секунд…") : tr("Speak…", "Говорите…")
  const s = d.seconds, press = (f: () => void) => { if (!d.fresh) f() }
  return <div className="dictating" ref={box} tabIndex={-1} role="group" aria-label={tr("Dictation", "Диктовка")} onKeyDown={e => {
    // As in the field: Enter sends. Esc only stops, the words stay
    if (e.target !== e.currentTarget || e.repeat) return
    if (e.key === "Enter" && on) { e.preventDefault(); press(send) } else if (e.key === "Escape") { e.preventDefault(); d.finish() }
  }}>
    <Words of={d} hint={hint} dim={d.phase === "finishing"} />
    <div className="field-row"><button className="attach" aria-label={tr("Discard dictation", "Отменить диктовку")} title={tr("Discard dictation", "Отменить диктовку")} onClick={() => d.cancel()}><Icon of="cross" size={16} /></button>
      <span className="voice"><Bars of={d} />{d.cut && on ? <b className="attention">{tr("Not recording", "Запись прервана")}</b> : d.waiting ? <b className="attention">{tr("No connection", "Нет связи")}</b>
        : d.phase === "finishing" ? <b className="shimmer">{tr("Finishing", "Заканчиваю")}</b> : on && <b role="timer" aria-label={tr("Listening", "Слушаю")}>{Math.floor(s / 60)}:{String(s % 60).padStart(2, "0")}</b>}</span>
      {on ? <button className="send listening" aria-label={stop} title={stop} onClick={() => press(() => { stopped(); d.finish() })}><i /></button> : <span className="send listening off"><span className="spinner" /></span>}
      <button className="send" disabled={!on} aria-label={tr("Send", "Отправить")} title={tr("Send", "Отправить")} onClick={() => press(send)}><Icon of="arrowUp" size={20} /></button>
    </div></div>
}

const heights = [.55, .85, 1, .8, .5]
/** Five bars that move with the voice, moved past React: sixty times a second. */
function Bars({ of: d }: { of: Dictation }) {
  const ref = useRef<HTMLSpanElement>(null)
  useEffect(() => {
    let id = 0
    const quiet = still(), draw = (ms: number) => {
      const t = quiet ? 0 : ms / 1000;
      [...ref.current?.children ?? []].forEach((b, i) => { (b as HTMLElement).style.height = 4 + 16 * d.level * heights[i] * (.6 + .4 * Math.sin(t * (6 + i * 1.3) + i * 1.7)) + "px" })
      id = requestAnimationFrame(draw)
    }
    id = requestAnimationFrame(draw)
    return () => cancelAnimationFrame(id)
  }, [d])
  return <span className="bars" ref={ref} aria-hidden>{heights.map((_, i) => <i key={i} />)}</span>
}

/** Letters that aren't all there yet are painted paler by the browser's highlights (dictation.css), from unseen up: the text itself is laid out once, whole, so no letter of it ever moves. A browser without them shows the words at once. */
const SHADES = 12
const shades = typeof Highlight === "undefined" || !CSS.highlights ? [] : Array.from({ length: SHADES }, (_, i) => { const h = new Highlight(); CSS.highlights.set("coming-" + i, h); return h })
/** The words, typed out letter by letter: they come in bunches, and one takes about the time until the next. Around them, dimmer, what the field had. */
function Words({ of: d, hint, dim }: { of: Dictation; hint: string; dim: boolean }) {
  const words = d.splice.fit(d.heard), box = useRef<HTMLDivElement>(null), inside = useRef<HTMLDivElement>(null), said = useRef<HTMLSpanElement>(null)
  const [typing] = useState(() => new Typing(words)) // begun in the middle, all of it is there
  // `high`: the text's height as it's shown, one number for the box and for the text in it. `top`: where we have scrolled to; elsewhere it was the person, who reads above
  const s = useRef({ high: 0, speed: 0, top: 0, follows: true, frame: 0, last: 0, painted: [] as [Highlight, Range][] }).current

  const paint = (now: number) => {
    for (const [h, r] of s.painted) h.delete(r)
    s.painted = []
    const text = said.current?.firstChild
    if (!(text instanceof Text) || !typing.runs(now)) return
    const add = (shade: number, from: number, to: number) => { if (!shades[shade]) return; const r = new Range(); r.setStart(text, from); r.setEnd(text, to); shades[shade].add(r); s.painted.push([shades[shade], r]) }
    for (let i = typing.solid(now); i < text.length; i++) {
      const shade = Math.floor(typing.seen(i, now) * SHADES)
      if (!shade) return add(0, i, text.length)
      if (shade < SHADES) add(shade, i, i + 1)
    }
  }
  /** Whether it's still on its way. */
  const place = (dt: number) => {
    const e = box.current!, whole = inside.current!.offsetHeight, most = parseFloat(getComputedStyle(e).maxHeight), exact = (x: number) => Math.round(x * devicePixelRatio) / devicePixelRatio
    if (!s.high || !s.follows || still()) { s.high = whole; s.speed = 0 } else {
      // A spring that doesn't swing, as on the phones
      const w = 19.5, x = s.high - whole, by = (s.speed + w * x) * dt, fade = Math.exp(-w * dt)
      s.high = whole + (x + by) * fade; s.speed = (s.speed - w * by) * fade
      if (Math.abs(s.high - whole) < 0.3 && Math.abs(s.speed) < 10) { s.high = whole; s.speed = 0 }
    }
    e.style.height = exact(Math.min(s.high, most)) + "px"
    e.style.overflowY = whole > most ? "auto" : "hidden" // no bar while the box grows
    if (s.follows) { e.scrollTop = exact(Math.max(0, s.high - most)); s.top = e.scrollTop }
    return s.high !== whole
  }
  const step = (ms: number) => {
    const dt = s.last ? Math.min(0.05, Math.max(0, ms - s.last) / 1000) : 0.016
    s.frame = 0; s.last = ms
    paint(ms / 1000)
    if (place(dt) || typing.runs(ms / 1000)) s.frame = requestAnimationFrame(step); else s.last = 0
  }
  const kick = () => { if (!s.frame) s.frame = requestAnimationFrame(step) }
  // Before the new words are on the screen: they'd be seen whole for a frame
  useLayoutEffect(() => { const now = performance.now() / 1000; typing.take(words, now, still()); paint(now); kick() }, [words])
  useLayoutEffect(() => {
    place(0)
    const size = new ResizeObserver(kick)
    size.observe(inside.current!); addEventListener("resize", kick)
    return () => { size.disconnect(); removeEventListener("resize", kick); cancelAnimationFrame(s.frame); s.frame = 0; for (const [h, r] of s.painted) h.delete(r); s.painted = [] }
  }, [])
  const onScroll = () => {
    const e = box.current!
    if (Math.abs(e.scrollTop - s.top) < 1.5) return
    s.top = e.scrollTop; s.follows = e.scrollHeight - e.clientHeight - e.scrollTop < 6
  }
  const { before, gapBefore, after, gapAfter } = d.splice, lead = (before + gapBefore).trim() && before + gapBefore, tail = (gapAfter + after).trim() && gapAfter + after
  return <div className={"heard" + (dim ? " dim" : "")} ref={box} aria-live="polite" onScroll={onScroll}><div ref={inside}>
    <span className="muted">{lead.length > 300 ? "…" + lead.slice(-300) : lead}</span>
    {words ? <span ref={said} key="said">{words}</span> : <span className="faint" key="hint">{hint}</span>}
    <span className="muted">{tail.length > 90 ? tail.slice(0, 90) + "…" : tail}</span>
  </div></div>
}

/** The model on its way to the computer. It can be left: the loading goes on there, and the microphone brings it back. */
function Loading({ close, speak }: { close(): void; speak(): void }) {
  const speech = useSpeech(), m = speech.state(), s = m?.state, failed = s === "failed" || s === "cannot", ready = s === "ready", all = megabytes(m?.size ?? 0), now = Math.max(useNow(1000), speech.lastByte)
  const left = speech.speed > 20_000 && m ? (m.size - (m.done ?? 0)) / speech.speed : undefined
  const title = s === "loading" ? tr("Downloading speech recognition", "Скачиваю распознавание речи") : s === "preparing" ? tr("Getting it ready", "Готовлю к работе") : ready ? tr("Ready", "Всё готово") : failed ? tr("It didn't work out", "Не получилось") : tr("Speech recognition", "Распознавание речи")
  return <Panel close={close} label={title}><div className="sure coming"><div className={"orb" + (going(m) ? " goes" : "")}><Ring of={progress(m)} size={132} wide={6} /><Icon of={ready ? "check" : "mic"} size={46} color={ready ? "var(--accent)" : "var(--violet)"} /></div><h2>{title}</h2>
    <p>{s === "loading" ? tr("The computer downloads it. You can close this window, it goes on there.", "Скачивает компьютер. Это окно можно закрыть, загрузка там продолжится.") : s === "preparing" ? tr("A few seconds more.", "Ещё несколько секунд.") : ready ? goes(speech.here) : failed ? said(m?.why ?? "") : ""}</p>
    {going(m) && <><Bar of={m!} /><div className="counts-of"><span>{tr(`${s === "preparing" ? all : megabytes(m!.done ?? 0)} of ${all} MB`, `${s === "preparing" ? all : megabytes(m!.done ?? 0)} из ${all} МБ`)}</span>
      <span>{s !== "loading" ? "" : now - speech.lastByte > 8_000 ? tr("Waiting for the network", "Жду сеть") : left === undefined ? "" : left < 60 ? tr("less than a minute", "меньше минуты") : tr(`about ${Math.floor(left / 60) + 1} min`, `около ${Math.floor(left / 60) + 1} мин`)}</span></div></>}
    <div className="presses">{s === "loading" && speech.here && <Press onClick={() => { speech.remove(m!.id); close() }}>{tr("Stop the download", "Остановить загрузку")}</Press>}
      <Press onClick={close}>{tr("Close", "Закрыть")}</Press>
      {ready ? <Press main onClick={speak}>{tr("Dictate", "Диктовать")}</Press> : (s === "failed" || s === "absent") && <Press main onClick={() => speech.load()}>{tr("Try again", "Попробовать снова")}</Press>}</div></div></Panel>
}
const Bar = ({ of }: { of: SpeechModel }) => <div className="load-bar" role="progressbar" aria-valuenow={Math.round(progress(of) * 100)}><i style={{ width: Math.max(2, progress(of) * 100) + "%" }} /></div>

/** The speech models, each with what it's good for, its languages and its size: on the settings' page and in a panel over a chat (SpeechModels.swift). */
export function SpeechModels() {
  const app = useWatched(useApp()), speech = useSpeech(), online = app.link.state === "online", [loading, load] = useState<SpeechModel>(), [removing, remove] = useState<SpeechModel>()
  useEffect(() => { if (online) speech.look() }, [speech, online])
  if (!speech.models) return <div className="wait"><span className="spinner big" /></div>
  return <div className="speech-models"><p className="fine">{tr("Choose what turns your voice into text. It runs on your own computer, the sound goes nowhere else and isn't kept.", "Выберите, что будет превращать голос в текст. Всё работает на вашем компьютере: звук никуда больше не уходит и не сохраняется.")}</p>
    {speech.models.map(m => <Card key={m.id} of={m} load={() => load(m)} remove={() => remove(m)} />)}
    {loading && <Sure title={tr("Download the model?", "Скачать модель?")} words={tr(`${loading.name}: ${megabytes(loading.size)} MB to the computer, once. `, `${loading.name}: ${megabytes(loading.size)} МБ на компьютер, один раз. `) + goes(speech.here)} yes={tr("Download", "Скачать")} no={tr("No", "Нет")} main
      onYes={() => { speech.agree(); speech.pick(loading.id); speech.load(loading.id); load(undefined) }} onNo={() => load(undefined)} />}
    {removing && <Sure title={tr("Remove the model?", "Удалить модель?")} words={tr("It's deleted from the computer, for all your devices.", "Она удалится с компьютера, для всех ваших устройств.")} yes={tr("Remove", "Удалить")} no={tr("No", "Нет")} onYes={() => { speech.remove(removing.id); remove(undefined) }} onNo={() => remove(undefined)} />}
  </div>
}
function Card({ of: m, load, remove }: { of: SpeechModel; load(): void; remove(): void }) {
  const speech = useSpeech(), on = speech.model === m.id, [full, open] = useState(false), [speaking, speak] = useState(false), some = 6, rest = m.languages.length - some, whole = full || rest <= 1, ready = m.state === "ready", l = speech.languages(m.id), names = (whole ? m.languages : m.languages.slice(0, some)).map((x, i) => languageName(x, !i)).join(", ")
  return <div className={"plate speech-model" + (on ? " on" : "")}>
    <button className="head" role="radio" aria-checked={on} disabled={m.state === "cannot"} onClick={() => ready || going(m) ? speech.pick(m.id) : load()}><b>{m.name}</b><Icon of={on ? "checkFull" : "circle"} size={on ? 22 : 24} color={on ? "var(--accent)" : "var(--faint)"} /></button>
    <p>{goodFor(m)}</p>
    <p className="fine">{names.charAt(0).toLocaleUpperCase() + names.slice(1)}{!whole && <button className="accent" onClick={() => open(true)}>{tr(` and\u00A0${rest}\u00A0more`, ` и\u00A0ещё\u00A0${rest}`)}</button>}</p>
    <p className="fine">{ready ? tr(`Downloaded, ${megabytes(m.size)} MB.`, `Скачана, ${megabytes(m.size)} МБ.`) : m.state === "preparing" ? tr("Getting it ready.", "Готовится к работе.") : tr(`${megabytes(m.size)} MB.`, `${megabytes(m.size)} МБ.`)}</p>
    {m.why && <p className="fine attention">{said(m.why)}</p>}{going(m) && <Bar of={m} />}
    <div className="presses">{ready ? speech.here && <Press small danger onClick={remove}>{tr("Remove", "Удалить")}</Press> : m.state === "loading" ? speech.here && <Press small onClick={() => speech.remove(m.id)}>{tr(`Stop, ${Math.floor(progress(m) * 100)} %`, `Остановить, ${Math.floor(progress(m) * 100)} %`)}</Press>
      : (m.state === "absent" || m.state === "failed") && <Press small onClick={load}>{m.state === "failed" ? tr("Try again", "Попробовать снова") : tr("Download", "Скачать")}</Press>}
      {on && m.id !== "gigaam-v4" && m.languages.length > 1 && <Press small onClick={() => speak(true)}>{l.length ? l.map(x => languageName(x)).join(", ") : tr("Any language", "Любой язык")}</Press>}</div>
    {speaking && <Panel close={() => speak(false)} label={m.name}><div className="model-panel"><div className="models"><div className="plate raised"><Tongue words={tr("Finds the language itself", "Язык определяет сама")} on={!l.length} pick={() => { speech.speak([], m.id); speak(false) }} /></div>
      <section><h3>{m.several ? tr("Or one, or several", "Или один, или несколько") : tr("Or one", "Или один")}</h3><div className="plate raised">{speech.sorted(m).map(x => <Tongue key={x} words={languageName(x)} on={l.includes(x)} pick={() => { const has = l.includes(x); speech.speak(m.several ? has ? l.filter(y => y !== x) : [...l, x] : has ? [] : [x], m.id); if (!m.several) speak(false) }} />)}</div></section></div>
      <Press onClick={() => speak(false)}>{tr("Done", "Готово")}</Press></div></Panel>}
  </div>
}
const Tongue = ({ words, on, pick }: { words: string; on: boolean; pick(): void }) => <button className="plate-row" aria-pressed={on} onClick={pick}><b className="grow">{words}</b>{on && <Icon of="check" size={15} color="var(--accent)" />}</button>
