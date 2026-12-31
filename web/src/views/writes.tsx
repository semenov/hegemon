import { type ReactNode, useEffect, useRef, useState } from "react"
import { newId, why } from "../app.ts"
import type { Enclosed } from "../model/enclosed.ts"
import { Composer } from "./composer.tsx"
import { Icon, type Sign } from "./icons.tsx"
import { useApp, useWatched } from "./use.ts"

/** Said for a moment over the foot of a page. */
export const Fresh = ({ of, children }: { of: Sign; children: ReactNode }) => <div className="fresh-at"><div className="fresh" role="status"><Icon of={of} size={14} color="var(--accent)" />{children}</div></div>

/**
 * At the foot of a page with code: the box, once lines are picked there to write about, or something unsent is left from before. One stays on the page after
 * sending, and `went` says where it is. `send` gets a number: the same words again, after an answer that was lost, have the same one.
 */
export function WritesAbout({ at, hint, went, send }: { at: string; hint: string; went: string; send(text: string, enclosed: Enclosed[], id: string): Promise<unknown> }) {
  const app = useApp(), d = useWatched(app.drafts).of(at), all = useWatched(app.enclosed), [said, tell] = useState(0), last = useRef({ text: "", id: "" })
  useEffect(() => { if (!said) return; const t = setTimeout(() => tell(0), 2500); return () => clearTimeout(t) }, [said])
  const go = async (text: string, enclosed: Enclosed[]) => {
    const key = [text, ...enclosed.map(e => e.id)].join("\n")
    if (last.current.text !== key) last.current = { text: key, id: newId() }
    try { await send(text, enclosed, last.current.id); last.current = { text: "", id: "" }; tell(Date.now()); return true } catch (e) { app.tell(why(e)); return false }
  }
  return <>{said > 0 && <Fresh of="check">{went}</Fresh>}{(d.quotes.length > 0 || !!d.words || all.of(at).length > 0 || all.busy(at)) && <Composer key={at} keep={at} hint={hint} send={go} />}</>
}
