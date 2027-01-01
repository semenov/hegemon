import { type FormEvent, useState } from "react"
import type { App } from "../app.ts"
import { said, tr } from "../model/language.ts"
import { choose, type Computer, forget, type PairLink, pairLink } from "../net/computers.ts"
import { Digits } from "../net/digits.ts"
import { shell } from "../shell.ts"
import { browserName, linkOf, Refusal, tie } from "../net/relay.ts"
import type { Remote } from "./root.tsx"
import { CopyLine, IconPress, Press, Sure } from "./parts.tsx"
import { useApp, useWatched } from "./use.ts"

// What only the page for other devices has (remote.tsx): tying this browser to a computer, and the computers it's tied to.

/** Another computer, or none yet: everything is begun anew, what was open belonged to the one before. */
function begin(at: string) { history.replaceState(null, "", "#/"); choose(at); location.reload() }

function trouble(e: unknown): string {
  if (!(e instanceof Refusal)) return tr("It didn't work. Try again.", "Не получилось. Попробуйте ещё раз.")
  switch (e.code) {
    case "wrong_digits": case "pairing_over": return tr("That code is wrong or no longer works. Look at the computer, it may show a new one.", "Код неверный или уже не работает. Посмотрите на компьютер, там может быть новый.")
    case "asleep": return tr("The computer is offline: it's asleep, or Lunokod isn't running on it.", "Компьютер не в сети: он спит, или на нём не запущен Lunokod.")
    case "lost": return tr("Lunokod's server doesn't answer. Check the internet on this device, and the VPN if there is one.", "Сервер Lunokod не отвечает. Проверьте интернет на этом устройстве и VPN, если он включён.")
    case "too_many": return tr("Too many tries. Wait a minute.", "Слишком много попыток. Подождите минуту.")
    case "elsewhere": return tr("This computer is reached through another server, and this page can't use it.", "Связь с этим компьютером идёт через другой сервер, эта страница с ним не работает.")
    case "old_browser": return tr("This browser is too old for the encryption Lunokod uses. Update it, or take another one.", "Этот браузер слишком старый для шифрования Lunokod. Обновите его или возьмите другой.")
    case "not_kept": return tr("This browser can't keep its key. If this is a private window, open the page in an ordinary one.", "Браузер не может сохранить свой ключ. Если это приватное окно, откройте страницу в обычном.")
    case "app_too_old": return tr("This page is older than the computer wants. Load it again.", "Компьютеру нужна страница новее. Загрузите её заново.")
    default: return said(e.message)
  }
}
const same = (a: Uint8Array, b: Uint8Array) => a.length === b.length && a.every((x, i) => x === b[i])

/** Safari and what's made of it forget a page that isn't opened for a week, unless it's an app of its own there. */
const forgets = () => /AppleWebKit\//.test(navigator.userAgent) && !/Chrome\/|Android/.test(navigator.userAgent) && !matchMedia("(display-mode: standalone)").matches

/** What a person runs on the computer first (FirstLaunch.swift has the same). */
const INSTALL = "curl -fsSL https://lunokod.semenov.ai/install | sh"

/** Digits or a link in a field. `asked`: a link the page was opened with: anybody could have sent it, so it's asked about first. */
function Tie({ all, asked, over }: { all: Computer[]; asked?: PairLink; over?(): void }) {
  const [typed, set] = useState(""), [link, show] = useState(asked), [busy, work] = useState(false), [bad, say] = useState("")
  const other = (l: PairLink) => { const c = all.find(c => c.id === l.id); return !!c && !same(c.key, l.key) }
  async function go(what: () => Promise<PairLink>) {
    work(true); say("")
    try {
      const l = await what()
      if (l !== link && other(l)) { show(l); return work(false) }
      const c = await tie(l, browserName(navigator.userAgent, navigator.maxTouchPoints))
      navigator.storage?.persist?.().catch(() => {}) // so that it isn't forgotten for want of room
      begin(c.id)
    } catch (e) { say(trouble(e)); work(false) }
  }
  function enter(e: FormEvent) {
    e.preventDefault()
    const l = pairLink(typed), d = Digits.of(typed)
    if (l) go(async () => l)
    else if (d) go(() => linkOf(d))
    else say(tr("That isn't a code: it has nine digits.", "Это не код: в нём девять цифр."))
  }
  if (link) {
    const strange = other(link), name = link.name
    return <><h1>{tr(`Connect to ${name}?`, `Подключиться к ${name}?`)}</h1>
      <p className={strange ? "attention" : "muted"}>{strange ? tr(`This link has another key than ${name} had when you connected it. It may lead to somebody else's computer.`, `Ключ в этой ссылке не тот, что был у ${name} при подключении. Она может вести на чужой компьютер.`)
        : tr("Connect only if you made this link yourself just now.", "Подключайтесь, только если вы сами только что получили эту ссылку.")}</p>
      {bad && <p className="bad" role="alert">{bad}</p>}
      <div className="presses center"><Press off={busy} onClick={() => { if (asked && over) return over(); show(undefined); say("") }}>{tr("Cancel", "Отмена")}</Press><Press main={!strange} danger={strange} off={busy} onClick={() => go(async () => link)}>{busy ? tr("Connecting…", "Подключаюсь…") : tr("Connect", "Подключить")}</Press></div></>
  }
  return <>
    <p className="muted">{tr("Run this command on the computer", "Выполните команду на компьютере")}</p>
    <pre className="command">~/.local/bin/lunokod pair</pre>
    <form className="digits" onSubmit={enter}>
      <label htmlFor="digits">{tr("Type the digits it shows, or paste its link", "Введите цифры, которые она покажет, или вставьте её ссылку")}</label>
      <input id="digits" value={typed} onChange={e => { set(e.target.value); say("") }} placeholder="000 000 000" inputMode="numeric" autoComplete="off" spellCheck={false} autoFocus disabled={busy} aria-invalid={!!bad} aria-describedby="bad" />
      <p id="bad" className="bad" role="alert">{bad}</p>
      <div className="presses center">{over && <Press off={busy} onClick={over}>{tr("Cancel", "Отмена")}</Press>}<button className="press main" disabled={busy || !typed.trim()}>{busy ? tr("Connecting…", "Подключаюсь…") : tr("Connect", "Подключить")}</button></div>
    </form>
    <div className="not-yet"><b>{tr("No Lunokod on the computer yet?", "Lunokod на компьютере ещё нет?")}</b><p className="small muted">{tr("Run this in its terminal, on a Mac or Linux. It installs Lunokod and shows the digits.", "Выполните это в его терминале, на Маке или Linux. Команда установит Lunokod и покажет цифры.")}</p><CopyLine line={INSTALL} /></div>
    {forgets() && <p className="small attention">{tr("Safari forgets a page that isn't opened for a week. To stay connected, add this page to the Home Screen (on a Mac: to the Dock) and connect there.", "Safari забывает страницу, которую не открывали неделю. Чтобы остаться на связи, добавьте её на экран «Домой» (на Маке: в Dock) и подключите уже там.")}</p>}
    <p className="small muted">{shell ? tr("The chats go through Lunokod's server encrypted: it can't read them.", "Чаты идут через сервер Lunokod зашифрованными: прочитать их он не может.") : tr("The chats go through Lunokod's server encrypted: it can't read them. But the page itself comes from there too: whoever managed to replace it could see the chats of those who open it. The apps don't have this risk.", "Чаты идут через сервер Lunokod зашифрованными: прочитать их он не может. Но и сама страница приходит оттуда: тот, кто сумел бы её подменить, увидел бы чаты тех, кто её откроет. У приложений такого риска нет.")}</p>
  </>
}
const Face = () => <img src="/icon.svg" width={64} height={64} alt="" />

/** Nothing is open yet: the first computer, or a link in the address. */
export function Begin({ all, asked }: { all: Computer[]; asked?: PairLink }) {
  return <div className="door tie"><Face />{!asked && <h1>{shell ? tr("Connect this device", "Подключите это устройство") : tr("Connect this browser", "Подключите этот браузер")}</h1>}<Tie all={all} asked={asked} over={all.length ? () => location.reload() : undefined} /></div>
}
/** It won't work here at all. */
export const Never = ({ why }: { why: string }) => <div className="door tie"><Face /><h1>Lunokod</h1><p className="muted">{trouble(new Refusal(why))}</p></div>

const Others = ({ all, of }: { all: Computer[]; of: Computer }) => <>{all.filter(c => c.id !== of.id).map(c => <button key={c.id} className="card leads" onClick={() => begin(c.id)}><div className="cut">{c.name}</div><span className="accent">{tr("Open", "Открыть")}</span></button>)}</>

/** Off the computer's list, if it can be told, and out of this browser in any case. */
async function leave(app: App, c: Computer) {
  if (app.link.state === "online") await app.link.call("POST", "/api/unpair", {}, { repeat: false, timeout: 5000 }).catch(() => {}) // it hangs up at once
  await forget(c.id)
  history.replaceState(null, "", "#/")
  location.reload()
}
function Leave({ app, of }: { app: App; of: Computer }) {
  const [sure, ask] = useState(false), on = app.link.state === "online"
  return <><Press danger onClick={() => ask(true)}>{shell ? tr("Disconnect this device", "Отключить это устройство") : tr("Disconnect this browser", "Отключить этот браузер")}</Press>
    {sure && <Sure title={shell ? tr("Disconnect this device?", "Отключить это устройство?") : tr("Disconnect this browser?", "Отключить этот браузер?")} yes={tr("Disconnect", "Отключить")} no={tr("Cancel", "Отмена")} onNo={() => ask(false)} onYes={() => { ask(false); leave(app, of) }}
      words={on ? tr("The chats stay on the computer. To see them here again, connect with a new code.", "Чаты останутся на компьютере. Чтобы снова видеть их здесь, подключитесь по новому коду.")
        : shell ? tr("The computer can't be told now: this device forgets its key, but stays in the computer's list until you take it off there.", "Сообщить компьютеру сейчас нельзя: устройство забудет свой ключ, но останется в списке компьютера, пока вы его там не уберёте.")
        : tr("The computer can't be told now: this browser forgets its key, but stays in the computer's list of devices until you take it off there.", "Сообщить компьютеру сейчас нельзя: браузер забудет свой ключ, но останется в списке устройств компьютера, пока вы его там не уберёте.")} />}</>
}

/** The screens root.tsx shows in place of its own when the page isn't on the computer itself. */
export const remote = (of: Computer, all: Computer[]): Remote => ({
  out: () => <div className="door tie"><Face /><h1>{shell ? tr("This device isn't connected any more", "Это устройство больше не подключено") : tr("This browser isn't connected any more", "Этот браузер больше не подключён")}</h1><p className="muted">{tr(`${of.name} doesn't let it in. Connect with a new code.`, `${of.name} его не пускает. Подключитесь по новому коду.`)}</p><Tie all={all} /><Others all={all} of={of} /></div>,
  away: app => <div className="door tie"><Face /><h1>{of.name}</h1><p className="muted" role="status">{trouble(new Refusal(app.link.asleep ? "asleep" : "lost"))} {tr("The page connects by itself.", "Страница подключится сама.")}</p>
    <div className="presses center"><Press onClick={() => app.link.hurry()}>{tr("Try again", "Попробовать снова")}</Press><Leave app={app} of={of} /></div><Others all={all} of={of} /></div>,
  page: back => <ComputerPage of={of} all={all} back={back} />,
})

function ComputerPage({ of, all, back }: { of: Computer; all: Computer[]; back?: () => void }) {
  const app = useWatched(useApp()), [more, add] = useState(false), s = app.link.state
  return <main className="pane side main"><header>{back && <IconPress of="left" label={tr("Back", "Назад")} onClick={back} />}<div className="head-name"><h1 className="cut">{app.link.welcome?.name ?? of.name}</h1></div></header>
    <div className="page"><div className="page-in"><p className="line muted"><span className={"dot " + s} />{s === "online" ? tr("Connected", "На связи") : trouble(new Refusal(app.link.asleep ? "asleep" : "lost"))}</p>
      <p className="muted">{shell ? tr("This window is one of the computer's devices. It can be taken off here, or in the app: Settings, Devices.", "Это окно — одно из устройств компьютера. Убрать его можно здесь или в приложении: «Настройки», «Устройства».") : tr("This browser is one of the computer's devices. It can be taken off here, or in the app: Settings, Devices.", "Этот браузер — одно из устройств компьютера. Убрать его можно здесь или в приложении: «Настройки», «Устройства».")}</p>
      <div className="presses"><Leave app={app} of={of} /></div>
      <h2>{tr("Another computer", "Другой компьютер")}</h2><Others all={all} of={of} />
      {more ? <div className="tie in"><Tie all={all} over={() => add(false)} /></div> : <div className="presses"><Press onClick={() => add(true)}>{tr("Add a computer", "Добавить компьютер")}</Press></div>}
    </div></div></main>
}
