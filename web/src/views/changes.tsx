import { useEffect, useMemo } from "react"
import { go, goBack, goInstead, hrefOf, type Route } from "../app.ts"
import { changesOf, OpenedChange, type TaskChanges, type TouchedPart } from "../files.ts"
import type { Enclosed } from "../model/enclosed.ts"
import { splitPath } from "../model/files.ts"
import { sizeWords } from "../model/kinds.ts"
import { many, tr } from "../model/language.ts"
import { diffOf } from "../model/sheet.ts"
import { langOf } from "../model/syntax.ts"
import { statusOf, type Todo, toMerge } from "../model/tasks.ts"
import { CodeView } from "./code.tsx"
import { About, Branch, Keys, Note, NotText, PathRow, StateWord, useFileActs } from "./files.tsx"
import { Icon } from "./icons.tsx"
import { Held } from "./menu.tsx"
import { Empty, IconPress } from "./parts.tsx"
import { Words } from "./prose.tsx"
import { useApp, useOpenChat, useWatched, useWide } from "./use.ts"
import { WritesAbout } from "./writes.tsx"

// What a task changed (docs/files.md; TaskChangesPage.kt): a row on its page, the list of files, and a file with the lines put in and taken out, on a wide window
// before and after beside each other. Lines of it can be written about, to the task.

export const filesWords = (n: number) => tr(n === 1 ? "1 file" : `${n} files`, many(n, "файл", "файла", "файлов"))
export function Counts({ add, del }: { add: number; del: number }) {
  if (!add && !del) return null
  const words = tr(`${add} lines added, ${del} taken out`, `Добавлено строк: ${add}, убрано: ${del}`)
  return <span className="line-counts" role="img" aria-label={words} title={words}>{add > 0 && <span className="git-added">+{add}</span>}{del > 0 && <span className="git-deleted">−{del}</span>}</span>
}
const commitsOf = (t?: Todo) => (t?.work?.parts ?? []).reduce((n, p) => n + (p.commits?.length ?? 0) + (p.more ?? 0), 0)

/** Loaded once, and anew when the task has other commits. */
function useChanges(chat: string, task: string, commits: number): TaskChanges {
  const app = useWatched(useApp()), c = useWatched(changesOf(app, chat, task)), online = app.link.state === "online"
  useEffect(() => { if (online) c.load() }, [c, commits, online])
  return c
}

/** On the task's page. Nothing in git: none. */
export const ChangesCard = ({ t, chat }: { t: Todo; chat: string }) => commitsOf(t) > 0 ? <Card t={t} chat={chat} /> : null
function Card({ t, chat }: { t: Todo; chat: string }) {
  const n = commitsOf(t), c = useChanges(chat, t.id, n)
  if (c.parts && !c.count) return null
  return <a className="card leads changes-card" href={hrefOf({ at: "changes", chat, task: t.id })}><Icon of="plusMinus" size={18} color="var(--violet)" />
    <div><b>{tr("What changed", "Что изменилось")}</b><div className="small muted line">{c.parts ? filesWords(c.count) : tr(n === 1 ? "1 commit" : `${n} commits`, many(n, "коммит", "коммита", "коммитов"))}<Counts add={c.add} del={c.del} /></div></div>
    <Icon of="right" size={12} color="var(--faint)" /></a>
}

export function ChangesPage({ route }: { route: Route & { at: "changes" } }) {
  const app = useWatched(useApp()), open = useOpenChat(app, route.chat), t = open.model.task(route.task) ?? app.bygone.get(route.task) ?? app.list?.tasks.rows.find(t => t.id === route.task && t.chat === route.chat)
  const c = useChanges(route.chat, route.task, commitsOf(t)), two = useWide(900), phone = !useWide(800), acts = useFileActs(), all = c.all, { n } = route, at = n === undefined ? undefined : all[n]
  const to = (n: number): Route => ({ at: "changes", chat: route.chat, task: route.task, n })
  const back = <IconPress of="left" label={tr("Back", "Назад")} onClick={() => goBack(!two && n !== undefined ? { ...route, n: undefined } : { at: "task", chat: route.chat, task: route.task })} />
  const turn = two ? go : goInstead // on a phone the arrow leads to the list, whatever file one has come to
  let from = 0
  return <div className="panes">
    {(two || n === undefined) && <section className={"pane" + (two ? " files-list" : phone ? " leaf-page" : "")}>
      <header>{back}<div className="head-name"><h1 className="cut">{tr("What changed", "Что изменилось")}</h1>{!phone && t?.title && <span className="small muted cut"><Words of={t.title} /></span>}</div></header>
      <Held className="entries" acts={acts}>
        {!c.parts ? c.problem ? <p className="muted pad">{c.problem}</p> : <div className="wait"><span className="spinner big" /></div> : <>
          <div className="part-head all-of-it muted">{filesWords(c.count)}<Counts add={c.add} del={c.del} /></div>
          {c.parts.map((p, i) => { const first = from; from += p.files.length; return <PartOf key={i} p={p} t={t} many={c.parts!.length > 1} on={n === undefined ? undefined : n - first} href={k => hrefOf(to(first + k))} /> })}
        </>}
      </Held>
    </section>}
    {at ? <ChangePane key={[at.part.repo, at.part.branch, at.file.path].join("\n")} c={c} say={t && statusOf(t) !== "cancelled" ? (text, enclosed, id) => open.say(route.task, text, false, enclosed, id) : undefined} part={at.part} file={at.file} back={two ? null : back} phone={phone} place={tr(`${n! + 1} of ${all.length}`, `${n! + 1} из ${all.length}`)}
      before={n! > 0 ? () => turn(to(n! - 1)) : undefined} next={n! + 1 < all.length ? () => turn(to(n! + 1)) : undefined} />
      : n !== undefined && !two ? <main className={"pane" + (phone ? " leaf-page" : "")}><header>{back}</header>{c.parts ? <Note>{tr("No such file", "Такого файла нет")}</Note> : <div className="wait"><span className="spinner big" /></div>}</main>
        : two && <main className="pane empty-pane"><Empty title={tr("Choose a file", "Выберите файл")} words={tr("It opens here.", "Он откроется здесь.")} /></main>}
  </div>
}

function PartOf({ p, t, many: several, on, href }: { p: TouchedPart; t?: Todo; many: boolean; on?: number; href(n: number): string }) {
  if (!p.files.length && !p.gone) return null
  const over = t && ["done", "cancelled"].includes(statusOf(t))
  return <section>
    {(several || p.repo) && <div className="part-head"><b className="cut">{p.repo ?? tr("The project itself", "Сам проект")}</b></div>}
    {p.branch && <div className="part-head"><Branch of={p} />{t && <span className="small muted">{over ? tr("Not merged", "Не слито") : toMerge(t) ? tr("To be merged", "Ждут слияния") : tr("Unfinished", "Не закончено")}</span>}</div>}
    {p.files.map((f, i) => <PathRow key={f.path} path={f.path} state={f.state} secret={f.secret} on={i === on} href={href(i)}><Counts add={f.add} del={f.del} /></PathRow>)}
    {p.more > 0 && <p className="muted small pad">{tr(`And ${p.more} more, not shown`, `И ещё ${p.more}, здесь не показаны`)}</p>}
    {p.gone > 0 && <p className="muted small pad">{tr(p.gone === 1 ? "Git no longer has 1 commit of this task: what was in it isn't shown." : `Git no longer has ${p.gone} commits of this task: what was in them isn't shown.`, `В git больше нет ${many(p.gone, "коммита", "коммитов", "коммитов")} этой задачи: что в них было, не показано.`)}</p>}
    {p.cut && <p className="muted small pad">{tr("The task has very many commits: only the last ones are counted.", "У задачи очень много коммитов: учтены только последние.")}</p>}
  </section>
}

/** One file, and from it to the next: a result is looked through without going back to the list each time. */
function ChangePane({ c, say, part, file, back, phone, place, before, next }: { c: TaskChanges; /** To the task: a comment. */ say?(text: string, enclosed: Enclosed[], id: string): Promise<unknown>; part: TouchedPart; file: OpenedChange["file"]; back: React.ReactNode; phone: boolean; place: string; before?: () => void; next?: () => void }) {
  const app = useWatched(useApp()), columns = useWide(1200), box = `changes:${c.chat} ${c.task}`, o = useWatched(useMemo(() => new OpenedChange(c, part, file), [c, file.path, part.repo, part.branch])), online = app.link.state === "online", [folder, name] = splitPath(file.path)
  useEffect(() => { if (online) o.load() }, [o, online])
  const later = tr("Later, after other work on this file", "Позже, после чужих изменений в этом файле")
  const lines = useMemo(() => o.text ? diffOf(o.text, langOf(file.path), later) : undefined, [o.text, file.path, later]), is = o.change
  const runs = is?.runs === undefined ? "" : is.runs ? tr("It may be run as a program now", "Теперь его можно запускать как программу") : tr("It may no longer be run as a program", "Его больше нельзя запускать как программу")
  const sizes = [file.state === "added" ? undefined : is?.was ?? 0, file.state === "deleted" ? undefined : is?.size ?? 0].filter(x => x !== undefined).map(sizeWords).join(" → ")
  const notText = <NotText name={name}>{tr(`It isn't text: ${sizes}`, `Это не текст: ${sizes}`)}</NotText>
  const body = () => {
    switch (is?.kind) {
      case undefined: return o.problem ? <Note>{o.problem}</Note> : <div className="wait"><span className="spinner big" /></div>
      case "text": return !lines ? <Note>{runs || tr("The file is empty", "Файл пустой")}</Note>
        // One that's only new, or only gone, has nothing to stand beside it
        : <>{runs && <p className="runs muted small">{runs}</p>}<CodeView lines={lines} two={columns && file.state === "changed"} more={o.next ? () => { o.loadNext() } : undefined} write={say && { box, path: [part.repo, file.path].filter(Boolean).join("/") }} /></>
      case "picture": return o.old === undefined ? <div className="wait"><span className="spinner big" /></div> : !o.old && !o.now ? notText : <div className="page"><div className="sides">
        {o.old && <figure>{o.now && <figcaption>{tr("Before", "Было")}</figcaption>}<img src={o.old} alt={tr("Before", "Было")} /></figure>}
        {o.now && <figure>{o.old && <figcaption>{tr("Now", "Стало")}</figcaption>}<img src={o.now} alt={tr("Now", "Стало")} /></figure>}</div></div>
      case "secret": return <Keys />
      case "big": return <Note>{tr(`The file is too big to compare: ${sizes}`, `Файл слишком большой, чтобы сравнить: ${sizes}`)}</Note>
      default: return notText
    }
  }
  const step = (of: "up" | "down", label: string, to?: () => void) => <button className="icon-press" aria-label={label} title={label} disabled={!to} onClick={to}><Icon of={of} size={phone ? 19 : 18} color={to ? undefined : "var(--faint)"} /></button>
  const where = [part.repo, folder].filter(Boolean).join("/"), steps = <>{step("up", tr("The file before", "Предыдущий файл"), before)}{step("down", tr("The next file", "Следующий файл"), next)}</>
  return <main className={"pane file-pane" + (phone ? " leaf-page" : "")}>
    {phone ? <><header>{back}<h1 className="cut">{name}</h1>{(before || next) && <div className="head-acts glass">{steps}</div>}</header>
      <About folder={where || file.path}><span className="size faint">{place}</span><Counts add={file.add} del={file.del} /><StateWord of={file.state} /></About></> : <header>{back}<div className="head-name"><h1 className="cut">{name}</h1><span className="path-line"><span className="folder"><bdi>{where}</bdi></span><span className="faint">{place}</span></span></div>
      <Counts add={file.add} del={file.del} /><StateWord of={file.state} />{steps}</header>}
    {body()}
    {say && <WritesAbout at={box} hint={tr("Write a comment", "Написать комментарий")} went={tr("The task has it", "Передано в задачу")} send={say} />}
  </main>
}
