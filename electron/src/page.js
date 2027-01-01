import { protocol } from "electron"
import { readFileSync } from "node:fs"
import { readFile } from "node:fs/promises"
import path from "node:path"

// The page lies in the app and is never loaded from the net: whoever got into web.lunokod.app would change nothing here. It has an address of its own,
// under which Chromium keeps the key and what's chosen; a change of it would untie everybody.

const SCHEME = "app"
export const PAGE = SCHEME + "://lunokod"
export const isOurs = url => typeof url === "string" && url.startsWith(PAGE + "/")

const KINDS = { ".html": "text/html; charset=utf-8", ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".png": "image/png", ".woff2": "font/woff2", ".json": "application/json", ".txt": "text/plain; charset=utf-8", ".webmanifest": "application/manifest+json" }
const site = path.join(import.meta.dirname, "../page")

export const carry = {
  /** Before the app is ready. */
  declare() { protocol.registerSchemesAsPrivileged([{ scheme: SCHEME, privileges: { standard: true, secure: true, supportFetchAPI: true, codeCache: true } }]) },

  serve(ses, relay) {
    // Those of web/host/nginx.conf, the policy among them: build.mjs takes them from there
    const headers = JSON.parse(readFileSync(path.join(import.meta.dirname, "../headers.json"), "utf8"))
    ses.protocol.handle(SCHEME, async r => {
      const u = new URL(r.url), at = path.normalize(path.join(site, decodeURIComponent(u.pathname === "/" ? "/index.html" : u.pathname)))
      if (u.host !== "lunokod" || r.method !== "GET" || !at.startsWith(site + path.sep)) return new Response(null, { status: 404, headers })
      try { return new Response(await readFile(at), { headers: { ...headers, "Content-Type": KINDS[path.extname(at)] ?? "application/octet-stream" } }) } catch { return new Response(null, { status: 404, headers }) }
    })

    const ours = new URL(relay), http = (ours.protocol === "wss:" ? "https:" : "http:"), toRelay = url => { const u = new URL(url); return u.host === ours.host && [ours.protocol, http].includes(u.protocol) }
    // The page's policy says the same; this holds for all that runs in the app, Chromium's own errands too
    ses.webRequest.onBeforeRequest((d, go) => go({ cancel: !(/^(app|blob|data|devtools|chrome|chrome-extension):/.test(d.url) || toRelay(d.url)) }))
    // The relay lets in one page of the web by its Origin (relay/web.go), and the apps, which say none. This is an app
    ses.webRequest.onBeforeSendHeaders((d, go) => {
      const h = { ...d.requestHeaders }
      if (toRelay(d.url)) for (const k of Object.keys(h)) if (k.toLowerCase() === "origin") delete h[k]
      go({ requestHeaders: h })
    })
    // And Chromium wants the relay's word that this page may read the answer
    ses.webRequest.onHeadersReceived((d, go) => {
      if (!toRelay(d.url) || !/^http/.test(d.url)) return go({})
      const h = Object.fromEntries(Object.entries(d.responseHeaders ?? {}).filter(([k]) => !/^access-control-/i.test(k)))
      h["Access-Control-Allow-Origin"] = [PAGE]
      if (d.method !== "OPTIONS") return go({ responseHeaders: h })
      go({ responseHeaders: { ...h, "Access-Control-Allow-Methods": ["GET, PUT, DELETE"], "Access-Control-Allow-Headers": ["Authorization"], "Access-Control-Max-Age": ["7200"] }, statusLine: "HTTP/1.1 204 No Content" })
    })
  },
}
