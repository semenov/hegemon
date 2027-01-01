import { base64, myKey } from "./key.ts"
import type { Dial, Obj } from "./wire.ts"

// The door of the server on this computer (backend/web.go): a WebSocket on 127.0.0.1. The computer sends a number, the browser signs it.

/** The word of a link of `lunokod web`, http://127.0.0.1:47434/#<word>. It's taken out of the address at once, and lives in memory till it's used. */
let ticket = ""
export function takeTicket() {
  const word = location.hash.slice(1)
  if (!/^[0-9a-f]{32,}$/.test(word)) return
  ticket = word
  history.replaceState(null, "", location.pathname)
}

export const door: Dial = ears => {
  const ws = new WebSocket(`ws://${location.host}/door`)
  let over = false, why: "lost" | "out" | "ticket" = "lost"
  const end = () => { if (!over) { over = true; ears.closed(why) } }
  // A connection that neither opens nor fails
  const slow = setTimeout(() => ws.close(), 15_000)

  async function sign(nonce: string) {
    const key = await myKey()
    const words = new TextEncoder().encode(`hegemon-web-v1\n${nonce}\n${location.origin}`)
    const said: Obj = {
      t: "me", key: base64(await crypto.subtle.exportKey("raw", key.publicKey)),
      sign: base64(await crypto.subtle.sign({ name: "ECDSA", hash: "SHA-256" }, key.privateKey, words)),
    }
    if (ticket) said.ticket = ticket
    ws.send(JSON.stringify(said))
  }

  ws.onmessage = e => {
    if (over) return
    const m: Obj = JSON.parse(e.data)
    if (m.t === "who") sign(m.nonce).catch(() => { why = "out"; ws.close() })
    else if (m.t === "welcome") { clearTimeout(slow); ticket = ""; ears.welcome(m as any) }
    else if (m.t === "no") { why = m.why === "ticket" ? "ticket" : "out"; ticket = "" }
    else ears.message(m)
  }
  ws.onclose = () => { clearTimeout(slow); end() }
  return {
    send: m => ws.send(JSON.stringify(m)),
    close: () => { over = true; clearTimeout(slow); ws.close() },
  }
}
