import { createContext, Fragment, memo, type ReactNode, useContext, useMemo } from "react"
import { tr } from "../model/language.ts"
import { lang } from "../model/syntax.ts"
import { type Block, inline, type Link, marks, parse, type Run, safeHref } from "../model/markdown.ts"
import { Colored } from "./code.tsx"
import { FileLink, ProsePicture } from "./enclosed.tsx"
import { Icon } from "./icons.tsx"
import { copied } from "./parts.tsx"
import { useApp } from "./use.ts"

/** Where a text is that's a file of a project's itself: what the links and pictures in it lead to. */
export const Around = createContext<{ href(src: string): string | undefined; picture(src: string, alt: string): ReactNode } | null>(null)

function To({ link, children }: { link: Link; children: ReactNode }) {
  const app = useApp(), around = useContext(Around)
  switch (link.to) {
    case "web": case "site": {
      const href = safeHref(link.url)
      // Of the computer with the projects, not of the one with this page
      if (href && link.to === "site" && app.remote) return <button className="link" onClick={e => { e.stopPropagation(); app.tell(tr("This site is on the computer: it opens there or in the app.", "Этот сайт на компьютере: он открывается там или в приложении.")) }}>{children}</button>
      return href ? <a href={href} target="_blank" rel="noreferrer noopener">{children}</a> : <>{children}</>
    }
    case "task": return <button className="number inline" onClick={e => { e.stopPropagation(); app.openTask(link.key) }}>◆ {children}</button>
    case "project": return <button className="link" onClick={e => { e.stopPropagation(); app.openProject(link.name) }}>{children}</button>
    case "file": { const href = around?.href(link.src); return href ? <a href={href}>{children}</a> : <FileLink src={link.src}>{children}</FileLink> }
  }
}

export function Runs({ of }: { of: Run[] }) {
  return of.map((r, i) => {
    let it: ReactNode = r.text
    if (r.code) it = <code>{it}</code>
    if (r.bold) it = <strong>{it}</strong>
    if (r.italic) it = <em>{it}</em>
    if (r.strike) it = <s>{it}</s>
    return <Fragment key={i}>{r.link ? <To link={r.link}>{it}</To> : it}</Fragment>
  })
}
/** A line of Markdown. */
export const Words = memo(function Words({ of }: { of: string }) { return <Runs of={useMemo(() => inline(of), [of])} /> })
/** What isn't Markdown: only links and tasks' numbers are found in it. */
export const Typed = memo(function Typed({ of }: { of: string }) { return <Runs of={useMemo(() => marks(of), [of])} /> })

function Code({ of }: { of: Block & { is: "code" } }) {
  const [done, copy] = copied()
  return <div className="code" data-lang={of.lang}>
    <div className="code-head"><span>{of.lang || tr("code", "код")}</span><button className={"quiet" + (done ? " done" : "")} onClick={() => copy(of.code)}><Icon of={done ? "check" : "copy"} size={13} />{done ? tr("Copied", "Скопировано") : tr("Copy", "Скопировать")}</button></div>
    <pre><Colored text={of.code} lang={lang(of.lang ?? "")} /></pre>
  </div>
}

const One = memo(function One({ b }: { b: Block }) {
  const around = useContext(Around)
  switch (b.is) {
    case "p": return <p><Words of={b.words} /></p>
    case "h": return <div className={"h h" + Math.min(b.level, 4)} role="heading" aria-level={Math.min(b.level + 1, 6)}><Words of={b.words} /></div>
    case "li": return <div className="li" style={{ marginInlineStart: `calc(${b.indent * 21} * var(--i))` }}><span className={"marker" + (b.marker === "•" ? " bullet" : "")}>{b.marker}</span><div><Words of={b.words} /></div></div>
    case "quote": return <blockquote><Prose blocks={b.inner} /></blockquote>
    case "code": return <Code of={b} />
    case "rule": return <hr />
    case "table": return <div className="table"><table>
      <thead><tr>{b.rows[0]?.map((c, i) => <th key={i}><Words of={c} /></th>)}</tr></thead>
      <tbody>{b.rows.slice(1).map((r, i) => <tr key={i}>{r.map((c, j) => <td key={j}><Words of={c} /></td>)}</tr>)}</tbody>
    </table></div>
    case "picture": return around ? around.picture(b.src, b.alt) : <ProsePicture src={b.src} alt={b.alt} />
  }
})

const gap = (b: Block, prev?: Block) => !prev ? 0 : b.is === "h" ? 18 : prev.is === "h" ? 8 : b.is === "li" && prev.is === "li" ? 6 : 12
export const Prose = memo(function Prose({ blocks }: { blocks: Block[] }) {
  return <div className="prose">{blocks.map((b, i) => <div key={i} style={{ marginTop: gap(b, blocks[i - 1]) }}><One b={b} /></div>)}</div>
})
export const Text = memo(function Text({ of }: { of: string }) { return <Prose blocks={useMemo(() => parse(of), [of])} /> })
