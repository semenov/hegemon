import { type ReactNode, useEffect, useRef, useState } from "react"
import { newId, why } from "../app.ts"
import { fullStop, tr } from "../model/language.ts"
import { doer, isUndone, type Todo } from "../model/tasks.ts"
import { dated } from "../model/times.ts"
import { agentAsked, agentOffer, undoFollow, undoName, undoNeedsAgent, undoOf, undoReason, undoWaits, type UndoView } from "../model/undo.ts"
import { Counts, filesWords } from "./changes.tsx"
import { Icon, type Sign } from "./icons.tsx"
import { IconPress, Panel, Press, TaskNumber } from "./parts.tsx"
import { Words } from "./prose.tsx"
import { useApp, useChat } from "./use.ts"

/** What it changed is out of the project, or on its way there, or couldn't be taken out. */
export function Undone({ t, open, drop }: { t: Todo; open(): void; drop(): void }) {
  const u = t.undoing?.agent ? undefined : t.undoing, waits = undoWaits(t)
  if (!u && !isUndone(t)) return null
  const [sign, color, title, note]: [Sign, string, string, string] = waits ? ["hourglass", "var(--violet)", u!.back ? tr("The changes will be back soon", "Изменения скоро вернутся") : tr("The changes will be undone soon", "Изменения скоро уберутся"),
    tr("Another task is being merged. This happens by itself right after it.", "Сейчас вливается другая задача. Это произойдёт само сразу после неё.")]
    : u ? ["warning", "var(--attention)", u.back ? tr("The changes couldn't be brought back", "Не удалось вернуть изменения") : tr("The changes couldn't be undone", "Не удалось убрать изменения"), tr("Nothing in the project was touched.", "В проекте ничего не тронуто.")]
      : ["back", "var(--muted)", tr("Changes undone", "Изменения убраны"), tr("What this task changed isn't in the project now.", "Того, что изменила эта задача, сейчас в проекте нет.") + " " + dated(t.undone!) + fullStop()]
  return <div className="card undone"><Icon of={sign} size={18} color={color} /><div><b>{title}</b><div className="small muted">{note}</div>
    <Press small onClick={waits ? drop : open}>{waits ? tr("Don't do it", "Не нужно") : u ? tr("Why, and what to do", "Почему и что делать") : undoName(true)}</Press></div></div>
}

/** What undoing takes out of the project and what it leaves; or why it can't be done, and who can sort it out. Nothing happens before the button. */
export function UndoPanel({ t, close, done }: { t: Todo; close(): void; done(): void }) {
  const app = useApp(), chat = useChat()!, id = chat.model.id, [v, set] = useState<UndoView>(), [problem, say] = useState(""), [error, fail] = useState(""), [busy, begin] = useState(false), [again, ask] = useState(0)
  const back = v?.back ?? isUndone(t), asked = useRef(newId()) // the same words twice are one request
  useEffect(() => {
    let over = false
    app.link.call("GET", `/api/chats/${id}/undo?todo=${encodeURIComponent(t.id)}`, undefined, { timeout: 60_000 }).then(b => { if (!over) { set(undoOf(b)); say("") } }, e => { if (!over) say(why(e)) })
    return () => { over = true }
  }, [id, t.id, again])
  const act = async (agent: boolean) => {
    begin(true); fail("")
    try { await chat.post("undotodo", { id: t.id, back, ...(agent ? { agent, text: agentAsked(back), client_id: asked.current } : {}) }, { timeout: 40_000 }); done(); close() }
    catch (e) { fail(why(e)); ask(n => n + 1) } // it may stand otherwise now
    begin(false)
  }
  const row = (sign: Sign, color: string, text: string) => <div className="undo-row" style={color === "var(--attention)" ? { color: "var(--text)" } : undefined}><Icon of={sign} size={15} color={color} /><span><Words of={text} /></span></div>
  const next = v && v.next.length > 0 && row("warning", "var(--attention)", undoFollow(v)), muted = "var(--muted)"
  const presses = (yes: string, agent: boolean): ReactNode => <div className="presses"><Press main off={busy} onClick={() => act(agent)}>{yes}</Press></div>
  const closes = <div className="presses"><Press onClick={close}>{tr("Close", "Закрыть")}</Press></div>
  return <Panel close={close} label={undoName(back)}><div className="sure undo">
    <div className="sheet-head"><h2>{undoName(back)}</h2><IconPress of="cross" size={14} label={tr("Close", "Закрыть")} onClick={close} /></div>
    {error && <p className="bad" role="alert">{tr("Couldn't do that", "Не получилось")}: {error}</p>}
    {!v ? problem ? <><p className="muted">{problem}</p>{closes}</> : <div className="wait"><span className="spinner big" /></div>
      : v.why ? <>
        <p>{undoReason(v.why, back)}</p>
        {v.clash.length > 0 && <div className="undo-clash">{v.clash.slice(0, 5).map(x => v.why === "shared" ? <div key={x}><TaskNumber of={x} /></div> : <div key={x} className="folder mono" title={x}><bdi>{x}</bdi></div>)}
          {v.clash.length > 5 && <div className="small faint">{tr(`and ${v.clash.length - 5} more`, `и ещё ${v.clash.length - 5}`)}</div>}</div>}
        {undoNeedsAgent(v.why) ? <><p className="muted small">{agentOffer(t)}</p>{next}{presses(tr(`Have ${doer(t)} do it`, `Поручить ${doer(t)}`), true)}</> : closes}
      </> : <>
        <div><p>{back ? tr("What the task changed will be in the project again.", "То, что изменила задача, снова будет в проекте.") : tr("What the task changed goes out of the project, and only that.", "Из проекта уйдёт то, что изменила задача, и только это.")}</p>
          <div className="small muted line">{filesWords(v.files)}<Counts add={v.add} del={v.del} /></div></div>
        <div className="undo-rows">
          {v.after && row("hourglass", "var(--violet)", tr(`Not at once: ${v.after.key}, “${v.after.name}”, is being merged. It happens by itself right after.`, `Не сразу: сейчас вливается ${v.after.key} «${v.after.name}». Это произойдёт само сразу после неё.`))}
          {next}
          {row("parcel", muted, back ? tr("Nothing is installed or deployed by this.", "Ничего при этом не устанавливается и не выкладывается.")
            : tr("What it did outside the project stays: installed apps, what was deployed to a server, published or sent, and created things.", "Что она сделала вне проекта, останется: установленное, выложенное на сервер, опубликованное, отправленное и созданное."))}
          {v.pushed && row("arrowUp", muted, tr("It was pushed to a remote repository. Nothing changes there until the project is pushed again.", "Это уже отправлено в удалённый репозиторий. Там всё останется как есть, пока проект не отправят снова."))}
          {v.left.length > 0 && row("branch", muted, tr(`Its work in ${v.left.join(", ")} stays there, on a branch.`, `Её работа в ${v.left.join(", ")} останется там, на своей ветке.`))}
          {v.kept.length > 0 && row("people", muted, tr(`Later changes in ${v.kept.length} of these files stay.`, `Более поздние изменения в ${v.kept.length} из этих файлов останутся.`))}
          {row("back", muted, back ? tr("You can undo it again.", "Потом их снова можно убрать.") : tr("You can bring the changes back later.", "Потом изменения можно вернуть."))}
        </div>
        {presses(back ? tr("Bring back", "Вернуть в проект") : tr("Undo changes", "Убрать из проекта"), false)}
      </>}
  </div></Panel>
}
