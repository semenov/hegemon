import { memo, useState } from "react"
import { bgFailed, exitCode, given, type Item, str } from "../model/items.ts"
import type { Box } from "../model/chat.ts"
import { many, tr } from "../model/language.ts"
import { diff, toolInfo } from "../model/tools.ts"
import { duration, moment, running } from "../model/times.ts"
import { FromItem, PictureStrip } from "./enclosed.tsx"
import { Icon } from "./icons.tsx"
import { Text } from "./prose.tsx"
import { Beacon, Output } from "./parts.tsx"
import { useChat, useNow, useWatched } from "./use.ts"

/** One step of the agent's: what it does in a line, the rest behind a click. As ToolCard.kt. */
export const ToolCard = memo(function ToolCard({ box }: { box: Box }) {
  useWatched(box)
  const [open, set] = useState(false), it = box.item, info = toolInfo(it), chat = useChat()!, agent = it.tool === "Task" || it.tool === "Agent"
  const goes = it.state === "running" || it.state === "streaming" || it.bg?.status === "running"
  const bad = it.state === "error" || it.state === "denied" || !!it.bg && bgFailed(it.bg), plan = it.tool === "TodoWrite"
  return <div className={"tool" + (bad ? " failed" : it.state === "interrupted" ? " stopped" : "")}>
    <button className="tool-head" aria-expanded={open} onClick={() => set(!open)}>
      <span className="tile"><Icon of={info.glyph} size={15} /></span>
      <span className="grow"><span className={"tool-title" + (info.code ? " mono clamp2" : "")}>{info.title}</span>{info.detail && <span className="tool-detail">{info.detail.split("\n")[0]}</span>}</span>
      <Stand it={it} goes={goes} />
    </button>
    {!!it.pictures && <div className="tool-shots"><PictureStrip chat={chat.model.id} item={it.id} n={it.pictures} /></div>}
    {(open || plan) && <div className="tool-body"><FromItem chat={chat.model.id} item={it.id}><Inside it={it} detail={info.detail} /></FromItem>
      {agent && <Steps boxes={chat.model.children(it.tool_id)} all={open} />}</div>}
    {!open && agent && goes && <Steps boxes={chat.model.children(it.tool_id)} />}
  </div>
})

function Stand({ it, goes }: { it: Item; goes: boolean }) {
  const now = useNow(1000, goes), from = moment(it.ts), bg = it.bg
  const ms = goes ? from === undefined || now - from < 3000 ? undefined : now - from : it.duration_ms && it.duration_ms >= 1000 ? it.duration_ms : undefined
  const failed = bg ? bgFailed(bg) : it.state === "error"
  const words = !bg || bg.status === "running" ? "" : bg.status === "killed" || bg.status === "stopped" ? tr("stopped", "остановлено") : bgFailed(bg) ? exitCode(bg) !== undefined ? tr(`exit ${exitCode(bg)}`, `код ${exitCode(bg)}`) : tr("failed", "ошибка") : ""
  return <span className="tool-stand">
    {bg && (words || goes) && <span className={"bg" + (words && failed ? " bad" : "")}>{words || <Icon of="timer" size={12} color="var(--accent)" label={tr("In the background", "В фоне")} />}</span>}
    {ms !== undefined && <span className="figures">{ms < 60_000 ? tr(`${Math.floor(ms / 1000)}s`, `${Math.floor(ms / 1000)} с`) : goes ? running(ms) : duration(ms)}</span>}
    {goes ? <Beacon is="busy" /> : failed ? <Icon of="warningFull" size={13} color="var(--red)" label={tr("Error", "Ошибка")} />
      : (bg ? bg.status === "completed" : it.state === "done") ? <Icon of="check" size={15} color="var(--green)" label={tr("Done", "Готово")} />
        : it.state === "denied" ? <Icon of="handFull" size={13} color="var(--red)" label={tr("Not allowed", "Не разрешено")} /> : <Icon of="stop" size={13} color="var(--muted)" label={tr("Stopped", "Остановлена")} />}
  </span>
}

export function Changes({ old, now }: { old: string; now: string }) {
  const [all, set] = useState(false), lines = diff(old, now), cut = !all && lines.length > 40
  return <div className="output"><pre className="diff">{(cut ? lines.slice(0, 40) : lines).map(([k, l], i) => <span key={i} className={k < 0 ? "gone" : k > 0 ? "new" : ""}>{(k < 0 ? "− " : k > 0 ? "+ " : "  ") + l + "\n"}</span>)}</pre>
    {cut && <button className="more" onClick={() => set(true)}>{tr(`Show all ${lines.length} lines`, `Показать все строки: ${lines.length}`)}</button>}</div>
}

/** What it was given and what came of it. */
export function Inside({ it, detail, asks }: { it: Item; detail?: string; /** Before it's run: only what it is. */ asks?: boolean }) {
  const input = given(it), result = it.result ? <Output of={it.result} max={12} className={it.state === "error" ? "bad" : ""} /> : null
  switch (it.tool) {
    case "Bash": return <><Output of={(asks ? "" : "$ ") + str(input, "command")} max={12} className="command" />{result
      ?? (it.bg?.status === "running" ? <p className="faint">{tr("Runs in the background; its output comes here when it ends.", "Работает в фоне; вывод появится здесь, когда закончится.")}</p> : null)}</>
    case "Edit": return <>{input && <Changes old={str(input, "old_string")} now={str(input, "new_string")} />}{it.state === "error" && result}</>
    case "MultiEdit": return <>{Array.isArray(input?.edits) && input.edits.map((e: any, i: number) => <Changes key={i} old={str(e, "old_string")} now={str(e, "new_string")} />)}{it.state === "error" && result}</>
    case "Write": return <><Output of={str(input, "content")} max={40} last={it.state === "streaming"} />{it.state === "error" && result}</>
    case "ExitPlanMode": return <Text of={str(input, "plan")} />
    case "TodoWrite": return <div className="plan">{(Array.isArray(input?.todos) ? input.todos : []).map((t: any, i: number) => {
      const s = str(t, "status")
      return <div key={i} className={s}><Icon of={s === "completed" ? "checkFull" : s === "in_progress" ? "dotted" : "circle"} size={14} /><span>{s === "in_progress" && str(t, "activeForm") || str(t, "content")}</span></div>
    })}</div>
    case "Task": case "Agent": return <>{str(input, "prompt") && <Output of={str(input, "prompt")} max={6} />}{it.result && <Text of={it.result} />}</>
  }
  return <>{detail && <Output of={detail} max={12} />}{result}</>
}

function Steps({ boxes, all }: { boxes: Box[]; all?: boolean }) {
  const steps = boxes.filter(b => b.item.kind === "tool"), n = steps.length - 6
  if (!steps.length) return null
  return <div className="steps">
    {!all && n > 0 && <div className="faint small">{tr(`${n} earlier steps`, `Шагов раньше: ${n}`)}</div>}
    {(all ? steps : steps.slice(-6)).map(b => <Step key={b.id} box={b} />)}
  </div>
}
function Step({ box }: { box: Box }) {
  const info = toolInfo(useWatched(box).item)
  return <div className="step"><Icon of={info.glyph} size={12} /><span>{info.title}</span></div>
}
export const stepsWords = (n: number) => tr(n === 1 ? "1 step" : `${n} steps`, many(n, "шаг", "шага", "шагов"))
