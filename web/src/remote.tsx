import { createRoot } from "react-dom/client"
import { App } from "./app.ts"
import { startLanguage, tongue } from "./model/language.ts"
import { type Computer, computers, currentOf, pairLink, rename } from "./net/computers.ts"
import { menuWords, shell } from "./shell.ts"
import { RELAY, through } from "./net/relay.ts"
import { newKey } from "./net/seal.ts"
import "./style.css"
import { Root } from "./views/root.tsx"
import { Begin, Never, remote } from "./views/tie.tsx"

// The page for other devices, one for everybody at an address of ours (docs/web-app.md). main.tsx's is the one on the computer itself; this one goes
// through the relay, and has a browser tied like a phone.

// A link to tie by is taken out of the address at once: it isn't to stay in the history. A new one in a page that's open begins the page anew
const isLink = () => /^#(.*&)?relay=/.test(location.hash)
const asked = isLink() ? pairLink(location.hash) ?? undefined : undefined
if (isLink()) history.replaceState(null, "", "#/")
addEventListener("hashchange", () => { if (isLink()) location.reload() })

await startLanguage()
document.documentElement.lang = tongue
shell?.menu(menuWords())
const root = createRoot(document.getElementById("root")!)

async function start() {
  let all: Computer[]
  try { await newKey(); new DecompressionStream("deflate-raw") } catch { return root.render(<Never why="old_browser" />) }
  try { all = await computers() } catch { return root.render(<Never why="not_kept" />) }
  const at = currentOf(all)
  if (asked || !at) return root.render(<Begin all={all} asked={asked} />)
  const app = new App(through(RELAY, at), true)
  app.watch(() => { const name = app.link.welcome?.name; if (name && name !== at.name) { at.name = name; rename(at.id, name).catch(() => {}) } })
  app.start()
  root.render(<Root app={app} remote={remote(at, all)} />)
}
start()
