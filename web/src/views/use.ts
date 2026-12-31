import { createContext, useContext, useEffect, useReducer, useState, useSyncExternalStore } from "react"
import type { App, OpenChat } from "../app.ts"
import type { Watched } from "../model/watched.ts"

/** Drawn again whenever it changes. */
export function useWatched<T extends Watched>(w: T): T { useSyncExternalStore(w.watch, w.version); return w }
export function useWatchedAll(all: Watched[]) {
  const [, again] = useReducer((n: number) => n + 1, 0)
  useEffect(() => { const stop = all.map(w => w.watch(again)); return () => stop.forEach(s => s()) }, all) // eslint-disable-line
}

export const AppContext = createContext<App>(null as any)
export const useApp = () => useContext(AppContext)
/** The chat what's drawn belongs to. */
export const ChatContext = createContext<OpenChat | null>(null)
export const useChat = () => useContext(ChatContext)

/** The time, which moves by itself every `step` ms while it's looked at. */
export function useNow(step: number, on = true): number {
  const [now, set] = useState(Date.now)
  useEffect(() => { if (!on) return; const t = setInterval(() => { if (!document.hidden) set(Date.now()) }, step); return () => clearInterval(t) }, [step, on])
  return on ? Math.max(now, Date.now() - step) : Date.now()
}

/** Whether the window is so wide. */
export function useWide(px: number): boolean {
  const q = `(min-width: ${px}px)`
  return useSyncExternalStore(f => { const m = matchMedia(q); m.addEventListener("change", f); return () => m.removeEventListener("change", f) }, () => matchMedia(q).matches)
}

export function useOpenChat(app: App, id: string): OpenChat {
  const c = app.chat(id)
  useEffect(() => c.open(), [c])
  useWatched(c.model)
  return c
}

/** At once, and then every `ms` while the page is looked at and there's a connection; anew for another `of`. */
export function useEvery(ms: number, of: unknown, look: () => void) {
  const app = useWatched(useApp()), online = app.link.state === "online"
  useEffect(() => {
    if (!online) return
    const see = () => { if (!document.hidden) look() }
    look()
    const t = setInterval(see, ms)
    document.addEventListener("visibilitychange", see)
    return () => { clearInterval(t); document.removeEventListener("visibilitychange", see) }
  }, [of, online, ms]) // eslint-disable-line
}
