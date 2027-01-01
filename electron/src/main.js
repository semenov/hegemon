import { app, BrowserWindow, clipboard, ipcMain, Menu, nativeTheme, powerMonitor, screen, session, shell, systemPreferences } from "electron"
import { chmodSync, mkdirSync, readFileSync, writeFileSync } from "node:fs"
import path from "node:path"
import { menu, pageMenu } from "./menu.js"
import { carry, isOurs, PAGE } from "./page.js"

// Lunokod's browser page in a window of its own (docs/electron-app.md). All the page does is in web/; here is what a browser would do around it.

const mac = process.platform === "darwin"
/** Written by build.mjs: the relay, and whether it's a trial, which alone may have its folder elsewhere and be looked into from outside. */
const made = JSON.parse(readFileSync(path.join(import.meta.dirname, "../made.json"), "utf8"))

// The device's key lies in here, in the page's IndexedDB. backend/keys_closed.go closes it to the agents' sandboxes by this name.
const folder = made.trial && process.env.LUNOKOD_ELECTRON || path.join(app.getPath("appData"), "app.lunokod.electron")
mkdirSync(folder, { recursive: true, mode: 0o700 }); chmodSync(folder, 0o700)
app.setPath("userData", folder)
if (!made.trial && ["remote-debugging-port", "remote-debugging-pipe", "remote-debugging-address", "user-data-dir", "load-extension"].some(s => app.commandLine.hasSwitch(s))) app.exit(1)

let win, quits = false, words = kept("menu.json") ?? {}
function kept(name) { try { return JSON.parse(readFileSync(path.join(folder, name), "utf8")) } catch { return undefined } }
function keep(name, what) { try { writeFileSync(path.join(folder, name), JSON.stringify(what), { mode: 0o600 }) } catch { /* the usual ones next time */ } }

if (!app.requestSingleInstanceLock()) app.quit()
else {
  app.enableSandbox()
  carry.declare()
  nativeTheme.themeSource = "dark" // Lunokod is dark everywhere (docs/look.md)
  app.on("second-instance", show)
  app.on("activate", show)
  app.on("before-quit", () => { quits = true; place() })
  app.on("window-all-closed", () => app.quit()) // on a Mac it's only hidden, below
  app.on("web-contents-created", (_, c) => guard(c))
  app.whenReady().then(start)
}

function start() {
  const ses = session.defaultSession
  carry.serve(ses, made.relay)
  leave(ses)
  if (!mac) ses.setSpellCheckerEnabled(false) // elsewhere than on a Mac its words would be fetched from Google
  ipcMain.on("menu", (e, w) => {
    if (!fromPage(e) || !w || typeof w !== "object") return
    words = Object.fromEntries(Object.entries(w).filter(([k, v]) => typeof v === "string" && v.length < 100 && k.length < 20))
    keep("menu.json", words); draw()
  })
  ipcMain.on("front", e => { if (fromPage(e)) show() })
  // A socket still says it's open after a sleep: the page asks at once (net/relay.ts)
  powerMonitor.on("resume", () => win?.webContents.send("awake"))
  draw()
  open()
}
/** Only the page itself, not what it may have within. */
const fromPage = e => !!win && e.sender === win.webContents && e.senderFrame === win.webContents.mainFrame && isOurs(e.senderFrame.url)
const draw = () => Menu.setApplicationMenu(menu(words, { go: to => { show(); win.webContents.send("go", to) }, press: k => { show(); win.webContents.send("press", k) }, trial: made.trial }))

function open() {
  win = new BrowserWindow({
    ...where(), minWidth: 380, minHeight: 480, title: "Lunokod", backgroundColor: "#161618", show: false, autoHideMenuBar: true,
    ...(mac ? {} : { icon: path.join(import.meta.dirname, "../page/icon-512.png") }),
    webPreferences: {
      preload: path.join(import.meta.dirname, "preload.cjs"), sandbox: true, contextIsolation: true, nodeIntegration: false, webviewTag: false, navigateOnDragDrop: false,
      backgroundThrottling: false, // closed or behind others it goes on hearing of news
      devTools: !!made.trial,
    },
  })
  if (where.full) win.maximize()
  win.once("ready-to-show", () => win.show())
  // The page puts there how many wait for the person: "(3) Lunokod"
  win.on("page-title-updated", (e, title) => { e.preventDefault(); app.setBadgeCount(Number(/^\((\d+)\)/.exec(title)?.[1] ?? 0)) })
  let later
  for (const what of ["resize", "move"]) win.on(what, () => { clearTimeout(later); later = setTimeout(place, 500) })
  win.on("close", e => {
    place()
    if (!mac || quits) return
    // As every Mac app that tells of news: it stays, and the Dock brings the window back
    e.preventDefault()
    if (win.isFullScreen()) { win.once("leave-full-screen", () => win.hide()); win.setFullScreen(false) } else win.hide()
  })
  win.on("closed", () => { win = undefined })
  win.webContents.on("render-process-gone", (_, d) => { if (d.reason !== "clean-exit" && !quits) setTimeout(() => win?.webContents.reload(), 1000) })
  win.webContents.on("context-menu", (_, p) => pageMenu(p, words, win, clipboard)?.popup({ window: win }))
  win.loadURL(PAGE + "/")
}
function show() {
  if (!win) return app.isReady() && !quits ? open() : undefined
  if (win.isMinimized()) win.restore()
  win.show(); win.focus()
}

/** Where the window stood, if that's still on a screen. */
function where() {
  const w = kept("window.json"), b = w?.bounds
  where.full = !!w?.full
  if (!b || ![b.x, b.y, b.width, b.height].every(Number.isFinite)) return { width: 1280, height: 860 }
  const seen = screen.getAllDisplays().some(({ workArea: a }) => b.x + b.width > a.x + 80 && b.x < a.x + a.width - 80 && b.y >= a.y - 10 && b.y < a.y + a.height - 40)
  return seen ? { x: b.x, y: b.y, width: b.width, height: b.height } : { width: b.width, height: b.height }
}
function place() { if (win && !win.isDestroyed()) keep("window.json", { bounds: win.getNormalBounds(), full: win.isMaximized() }) }

/** Nothing but the page opens in the window; what leads out goes to the browser. */
function guard(c) {
  const out = url => { try { if (["https:", "http:", "mailto:"].includes(new URL(url).protocol)) made.trial ? console.log("out:", url) : shell.openExternal(url) } catch { /* no address */ } }
  c.on("will-frame-navigate", e => { if (e.isMainFrame && !isOurs(e.url)) { e.preventDefault(); out(e.url) } else if (!e.isMainFrame && !/^(chrome-extension|blob):/.test(e.url)) e.preventDefault() })
  c.on("will-attach-webview", e => e.preventDefault())
  c.setWindowOpenHandler(({ url }) => {
    // A PDF out of a message: views/enclosed.tsx makes such an address for a PDF alone. Chromium shows it itself
    if (url.startsWith(`blob:${PAGE}/`) && c === win?.webContents) return { action: "allow", overrideBrowserWindowOptions: { width: 900, height: 1000, title: "PDF", autoHideMenuBar: true, webPreferences: { preload: undefined, plugins: true, sandbox: true, contextIsolation: true, nodeIntegration: false, devTools: false } } }
    out(url)
    return { action: "deny" }
  })
}

/** What the page may have of the computer: notifications, the microphone, the screen kept on meanwhile, writing to the clipboard, and its store kept. */
function leave(ses) {
  const may = ["notifications", "screen-wake-lock", "clipboard-sanitized-write", "persistent-storage"], page = c => !!win && c === win.webContents
  ses.setPermissionCheckHandler((c, what, from, d) => (!c || page(c)) && isOurs(from + "/") && d.isMainFrame !== false && (may.includes(what) || what === "media" && d.mediaType !== "video"))
  ses.setPermissionRequestHandler(async (c, what, answer, d) => {
    if (!page(c) || !d.isMainFrame || !isOurs(d.requestingUrl)) return answer(false)
    if (what !== "media") return answer(may.includes(what))
    if (d.mediaTypes?.length !== 1 || d.mediaTypes[0] !== "audio") return answer(false)
    answer(mac ? await systemPreferences.askForMediaAccess("microphone").catch(() => false) : true)
  })
}
