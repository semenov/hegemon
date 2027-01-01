import { useState } from "react"
import { go, goInstead, newId, way, why } from "../app.ts"
import { tr } from "../model/language.ts"
import { homeOf } from "../model/lists.ts"
import { Composer } from "./composer.tsx"
import { Icon } from "./icons.tsx"
import { Empty } from "./parts.tsx"
import { SearchField } from "./search.tsx"
import { CrossHead } from "./tasks.tsx"
import { useNoAgent } from "./usage.tsx"
import { useApp, useWatched } from "./use.ts"

/** The same words sent again after a break have the same number: no second task for them. */
const numbers = new Map<string, string>()

/** The projects a task can be given to, those lately used first. */
export function usePlaces(): string[] | undefined {
  const app = useWatched(useApp()), list = app.list
  if (!list || !app.projects) return
  const home = homeOf(list.chats.rows.filter(c => c.project), app.projects, Date.now())
  return [...home.recent, ...home.rest].sort((a, b) => b.active - a.active).map(e => e.folder)
}

/** A new task from the screen of all tasks: which project, and the words (NewTaskSheet.swift). A page and not a window over one: only a page gives way to a phone's keyboard. */
export function NewTask() {
  const app = useApp(), places = usePlaces(), last = "newTaskProject." + (app.link.welcome?.name ?? ""), noAgent = useNoAgent()
  const [order, arrange] = useState<string[]>(), [project, pick] = useState<string>(), [query, look] = useState(""), [error, tell] = useState("")
  // As they are on opening: the rows don't change places under a finger
  if (!order && places) {
    const was = localStorage.getItem(last), first = places.find(p => p === was) ?? places[0]
    arrange(first === undefined ? [] : [first, ...places.filter(p => p !== first)]); pick(first)
  }
  const q = query.trim().toLowerCase(), names = (order ?? []).filter(n => n.toLowerCase().includes(q))
  return <section className="pane side main over-chat new-task-page"><CrossHead title={tr("New task", "Новая задача")} to={{ at: "tasks" }} />
    <div className="page"><div className="page-in">
      <p className="muted">{tr("Say it as in the project's chat: its agent writes the task up and starts it.", "Скажите, как в чате проекта: агент сам оформит задачу и начнёт.")}</p>
      {error && <p className="bad" role="alert">{error}</p>}
      {!order ? <div className="wait"><span className="spinner big" /></div> : !order.length ? <Empty title={tr("No projects yet", "Проектов пока нет")} /> : order.length > 1 && <div className="places" role="radiogroup" aria-label={tr("Project", "Проект")}>
        <h2>{tr("Project", "Проект")}</h2>
        {order.length > 8 && <SearchField id="find-place" value={query} set={look} hint={tr("Find a project", "Найти проект")} step={() => {}} enter={() => { if (names.length) pick(names[0]) }} away={() => look("")} />}
        {names.map(n => <button key={n} role="radio" aria-checked={n === project} onClick={() => pick(n)}><span className="cut">{n}</span>{n === project && <Icon of="check" size={16} color="var(--accent)" />}</button>)}
        {!names.length && <p className="muted">{tr("Nothing found", "Ничего не нашлось")}</p>}
      </div>}
    </div></div>
    {project !== undefined && (noAgent ?? <Composer keep="newtask" hint={tr(`Task for ${project}`, `Задача для ${project}`)} send={async (text, enclosed) => {
      const said = project + "\n" + [text, ...enclosed.map(e => e.id)].join("\n"), id = numbers.get(said) ?? newId()
      numbers.set(said, id); tell("")
      try { localStorage.setItem(last, project) } catch { /* the next time it's picked anew */ }
      // Stays until the computer has it: what it says is wrong is shown over the words
      try { await app.newTask(project, text, enclosed, id); numbers.delete(said) } catch (e) { tell(why(e)); return false }
      if (app.route.at === "newTask") (way.under("#/tasks") ? go : goInstead)({ at: "tasks" })
      return true
    }} />)}
  </section>
}
