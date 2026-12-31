import { tr } from "./language.ts"
import { doer, statusOf, type Todo } from "./tasks.ts"

// Taking what a finished task changed out of the project again, and putting it back (docs/task-store.md, Undoing what a task changed). As TaskChanges.kt, TaskUndo.swift.

type Named = { key?: string; name?: string }
/**
 * What would happen, as the computer sees it now. `back`: the changes are out, it's about putting them back. `why`: it can't be done by the computer itself:
 * nothing, changed, open, shared, mixed, gone, many, busy. `kept`: files where others' later work stays; `clash`: files in the way, with "shared" the tasks;
 * `pushed`: it was sent to another repository already; `after`: it's done once this one is over; `next`: tasks that go on from it; `left`: repositories where its work stays on a branch.
 */
export type UndoView = { back: boolean; why?: string; files: number; add: number; del: number; kept: string[]; clash: string[]; pushed: boolean; after?: Named; next: Named[]; left: string[] }

const words = (v: unknown): string[] => Array.isArray(v) ? v.filter(x => typeof x === "string") : [], count = (v: unknown) => typeof v === "number" ? v : 0
export const undoOf = (b: any): UndoView => ({
  back: !!b?.back, why: b?.why || undefined, files: count(b?.files), add: count(b?.add), del: count(b?.del), kept: words(b?.kept), clash: words(b?.clash), pushed: !!b?.pushed,
  after: b?.after ?? undefined, next: Array.isArray(b?.next) ? b.next.filter(Boolean) : [], left: words(b?.left),
})

/** It waits for a merge to end; one the agent is at, or that didn't go, doesn't. */
export const undoWaits = (t: Todo) => !!t.undoing && !t.undoing.agent && !t.undoing.why
/** It has brought something into the project itself, and is over. */
export const canUndo = (t: Todo) => statusOf(t) === "done" && !undoWaits(t) && !!t.work?.parts?.some(p => !p.repo && !p.branch)
export const undoName = (back: boolean) => back ? tr("Bring changes back", "Вернуть изменения") : tr("Undo changes", "Убрать изменения")

export function undoFollow({ next }: UndoView): string {
  const names = next.slice(0, 3).map(n => tr(`${n.key}, “${n.name}”`, `${n.key} «${n.name}»`)).join(", ") + (next.length > 3 ? tr(` and ${next.length - 3} more`, ` и ещё ${next.length - 3}`) : "")
  return next.length === 1 ? tr(`Another task goes on from this one and may need its changes: ${names}.`, `Эту задачу продолжает другая, ей могут быть нужны эти изменения: ${names}.`)
    : tr(`Other tasks go on from this one and may need its changes: ${names}.`, `Эту задачу продолжают другие, им могут быть нужны эти изменения: ${names}.`)
}

/** Why the computer doesn't do it by itself. */
export function undoReason(why: string, back: boolean): string {
  const safe = tr(" Nothing was touched.", " В проекте ничего не тронуто.")
  switch (why) {
    case "nothing": return back ? tr("There's nothing to bring back: the project has it already.", "Возвращать нечего: в проекте всё это уже есть.")
      : tr("There's nothing to undo: none of what this task changed is in the project now.", "Убирать нечего: того, что изменила эта задача, в проекте сейчас нет.")
    case "changed": return tr("The same places have been changed since, so it can't be done cleanly automatically.", "Те же места с тех пор изменили ещё раз, поэтому автоматически это чисто не сделать.") + safe
    case "open": return tr("In the project's folder there are changes in the same places that aren't committed yet, so it can't be done cleanly automatically.", "В папке проекта в тех же местах есть ещё не закоммиченные изменения, поэтому автоматически это чисто не сделать.") + safe
    case "shared": return tr("Its changes are in one commit with those of other tasks, so they can't be told apart automatically.", "Её изменения лежат в одном коммите с изменениями других задач, и автоматически их не разделить.") + safe
    case "mixed": return tr("It worked in the project's folder itself, and some of the commits made meanwhile may not be its own.", "Она работала в самой папке проекта, и часть сделанных за это время коммитов может быть не её.") + safe
    case "busy": return tr("Somebody is in the middle of a merge or a rebase in the project's folder. Once that's over, it can be done here.", "В папке проекта сейчас не закончено слияние или rebase. Когда оно закончится, это можно будет сделать здесь.")
    default: return tr("Not all of its commits can be found in the project, so it can't be done cleanly automatically.", "В проекте нашлись не все её коммиты, поэтому автоматически это чисто не сделать.") + safe
  }
}
/** Only the computer's own state is in the way: nothing for an agent to sort out. */
export const undoNeedsAgent = (why: string) => why !== "nothing" && why !== "busy"

export const agentOffer = (t: Todo) => tr(`${doer(t)} can sort it out in this task's chat: it takes the task up again, and tells you what came of it.`, `С этим может разобраться ${doer(t)} в чате этой задачи: возьмёт её снова в работу и напишет, что получилось.`)
/** What's said to the agent for the person. */
export const agentAsked = (back: boolean) => back ? tr("Bring back into the project what this task changed.", "Верни в проект то, что изменила эта задача.")
  : tr("Undo what this task changed: take it out of the project, and only that.", "Убери из проекта то, что изменила эта задача, и только это.")
