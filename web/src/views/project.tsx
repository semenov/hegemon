import { type FormEvent, useEffect, useState } from "react"
import { type App, go, type Named } from "../app.ts"
import { engineTitle } from "../model/items.ts"
import { sizeWords } from "../model/kinds.ts"
import { tr } from "../model/language.ts"
import { freeName, projectAbout, slugOf } from "../model/lists.ts"
import { Icon, type Sign } from "./icons.tsx"
import { Panel, Press } from "./parts.tsx"
import { useApp } from "./use.ts"

// "About the project", chat or not, and another name for it or for a topic (ProjectSheet.swift). Neither deletes anything: that's for the apps (docs/web-app.md).

export const Doing = ({ of, name, note, opens, press, off, danger }: { of: Sign; name: string; note: string; opens?: boolean; press(): void; off?: boolean; danger?: boolean }) =>
  <button className={"plate-row" + (danger ? " bad" : "")} disabled={off} onClick={press}><Icon of={of} size={20} /><span className="grow"><b>{name}</b><small>{note}</small></span>{opens && <Icon of="upDown" size={15} color="var(--muted)" />}</button>
/** The quiet ones in a row at a panel's end. */
export const Quiet = ({ all }: { all: { of: Sign; name: string; press(): void }[] }) => <div className="quiet-acts">{all.map(a => <button key={a.name} onClick={a.press}><Icon of={a.of} size={16} /><span className="cut">{a.name}</span></button>)}</div>

export const isConnected = (app: App, project?: string) => !!app.projects?.find(p => p.name === project)?.connected
export const renameNote = (app: App, project: string, chat: boolean) => isConnected(app, project) ? tr("Only in Lunokod, not the folder", "Только в Lunokod, не саму папку")
  : chat ? tr("Its folder too; the conversation goes on", "Вместе с папкой; разговор продолжится") : tr("Its folder in your projects", "Папку среди ваших проектов")

export const Asked = ({ of }: { of: NonNullable<App["asks"]> }) => { const app = useApp(), close = () => app.ask(undefined); return "rename" in of ? <Rename of={of.rename} close={close} /> : <About name={of.about} close={close} /> }

function Rename({ of, close }: { of: Named; close(): void }) {
  const app = useApp(), [text, set] = useState(of.name), [busy, work] = useState(false), [wrong, say] = useState<string>(), word = tr("Rename", "Переименовать"), free = !of.project || isConnected(app, of.project)
  const to = of.project ? free ? freeName(text) : slugOf(text) : text.trim() || undefined, agent = engineTitle(app.list?.row(of.chat ?? "")?.engine)
  const go = async (e?: FormEvent) => {
    e?.preventDefault()
    if (!to || busy) return
    if (to === of.name) return close()
    work(true)
    const e2 = await app.rename(of, to)
    if (e2) { say(e2); work(false) } else close()
  }
  const words = !of.project ? "" : free ? tr("Only the name in Lunokod changes. The folder keeps its own and stays where it is.", "Поменяется только имя в Lunokod. Папка останется со своим именем и на своём месте.")
    : of.chat ? tr(`The folder in your projects gets the new name, and ${agent} goes on with the conversation there.`, `Папка среди ваших проектов получит новое имя, и ${agent} продолжит разговор там.`) : tr("The folder in your projects gets the new name.", "Папка среди ваших проектов получит новое имя.")
  return <Panel alert label={word} close={close}><form className="sure why" onSubmit={go}><h2>{word}</h2>{words && <p>{words}</p>}
    <input className="reason" value={text} onChange={e => { set(e.target.value); say(undefined) }} onFocus={e => e.target.select()} autoFocus aria-label={tr("Name", "Название")} autoComplete="off" spellCheck={!of.project} autoCapitalize={of.project ? "none" : "sentences"} enterKeyHint="done" />
    {!free && to && to !== text.trim() && <p className="small">{to}</p>}
    {wrong && <p className="attention" role="alert">{wrong}</p>}
    <div className="presses"><Press onClick={close}>{tr("Cancel", "Отмена")}</Press><Press main off={!to || busy} onClick={go}>{word}</Press></div></form></Panel>
}

type Folder = { path: string; bytes?: number; git?: boolean; changed?: number; unpushed?: number; no_remote?: boolean }
/** "~/Dev/name · 12 MB · git, 2 uncommitted" */
const folderWords = (f: Folder) => [f.path, f.bytes ? sizeWords(f.bytes) : "", f.git ? "git" + (f.changed ? tr(`, ${f.changed} uncommitted`, `, не закоммичено: ${f.changed}`) : "") + (f.no_remote ? tr(", no copy on a server", ", без копии на сервере") : f.unpushed ? tr(`, ${f.unpushed} unpushed`, `, не отправлено: ${f.unpushed}`) : "") : ""].filter(Boolean).join(" · ")

function About({ name, close }: { name: string; close(): void }) {
  const app = useApp(), p = app.projects?.find(p => p.name === name), c = app.list?.of(name), pinned = !!(c ?? p)?.pinned, archived = !!(c ?? p)?.archived, [folder, know] = useState<Folder>(), about = projectAbout(p)
  useEffect(() => { let on = true; app.link.call("GET", `/api/projects/${encodeURIComponent(name)}/folder`).then(f => { if (on && typeof f?.path === "string") know(f) }, () => {}); return () => { on = false } }, [name])
  const place = { chat: c, folder: name }, to = (r: Parameters<typeof go>[0]) => { close(); go(r) }
  return <Panel close={close} label={name}><div className="session project-info">
    <div><h2 className="line"><span className="cut">{name}</span>{pinned && <Icon of="pin" size={13} color="var(--faint)" label={tr("Pinned", "Закреплён")} />}{archived && <Icon of="archive" size={14} color="var(--faint)" label={tr("Archived", "Архив")} />}</h2><p className="small faint where-it-is">{folder ? folderWords(folder) : p?.path ?? "\u00a0"}</p></div>
    <p className={about ? undefined : "muted"}>{about || tr("No description yet", "Описания пока нет")}</p>
    <Press main onClick={() => to(c ? { at: "chat", chat: c.id } : { at: "new", project: name })}>{c ? tr("Open the chat", "Открыть чат") : tr("Start a chat", "Начать чат")}</Press>
    <div className="plate raised doings">
      <Doing of="folder" name={tr("Files", "Файлы")} note={tr("Its folders, code and what has changed", "Папки, код и что изменилось")} press={() => to({ at: "files", project: name })} />
      <Doing of="pin" name={pinned ? tr("Unpin", "Открепить") : tr("Pin", "Закрепить")} note={pinned ? tr("Back to Recent only while it's in use", "Останется наверху, только пока в работе") : tr("Stays at the top of Recent", "Всегда наверху списка")} press={() => app.place(place, { pinned: !pinned })} />
      <Doing of="pencil" name={tr("Rename", "Переименовать")} note={renameNote(app, name, !!c)} press={() => app.ask({ rename: { name, project: name, chat: c?.id } })} />
    </div>
    <Quiet all={[{ of: "archive", name: archived ? tr("Unarchive", "Вернуть из архива") : tr("Archive", "В архив"), press: () => { app.place(place, { archived: !archived }); if (!archived) close() } }]} />
  </div></Panel>
}
