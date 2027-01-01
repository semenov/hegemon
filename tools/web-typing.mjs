#!/usr/bin/env node
// How the words of a dictation come on the browser's page (docs/web-dictation.md, How it moves): the real model of this computer, a recording in place of the microphone, the screen taken frame by frame.
//   [STAND=<0 to 9, for several at once>] [BROWSER=<its program>] PLAYWRIGHT=<.../node_modules/playwright-core> tools/web-typing.mjs <dir with relayd, lunokod and one.wav (16 kHz, mono)> <remote | local> [width 390] [delay of the network, ms] [name] [chromium | webkit]
// remote: the page of web.lunokod.app through a relay of its own; local: the computer's own page (no delay there). The frames are <dir>/<name>/*.png (chromium only), what moved is printed.
import { execFile, execFileSync, spawn } from "node:child_process"
import { promisify } from "node:util"
import { mkdirSync, mkdtempSync, writeFileSync, readFileSync, rmSync, openSync } from "node:fs"
import { createServer, connect } from "node:net"
import { createRequire } from "node:module"
// The stand is in /tmp: a socket's path has to be short
const root = new URL("..", import.meta.url).pathname, [dir, which = "remote", width = "390", delay = "0", name = "typing", kind = "chromium"] = process.argv.slice(2)
const playwright = createRequire(import.meta.url)(process.env.PLAYWRIGHT), S = mkdtempSync("/tmp/wt."), shots = `${dir}/${name}`
const P = 19600 + 100 * +(process.env.LUNOKOD_COPY || 0) + 4 * +(process.env.STAND || 0), RELAY = P, SLOW = P + 1, PAGE = P + 2, sleep = ms => new Promise(r => setTimeout(r, ms))
rmSync(shots, { recursive: true, force: true })
for (const d of ["state/chats", "data", "projects/shop"]) mkdirSync(`${S}/${d}`, { recursive: true })
mkdirSync(shots, { recursive: true })
writeFileSync(`${S}/config.json`, JSON.stringify({ relay: `ws://127.0.0.1:${SLOW}`, projects_dir: `${S}/projects`, mac_name: "MacBook Pro" }))
const ID = "c5c5c5c5-1111-4222-8333-444444444444", now = new Date().toISOString().slice(0, 19) + "Z", items = []
for (let i = 0; i < 12; i++) items.push({ id: "u" + i, kind: "user", text: "Вопрос " + i, ts: now, state: "sent" }, { id: "t" + i, kind: "text", text: "Ответ, который занимает в ленте пару строк, чтобы было видно, как она едет вместе с полем, когда оно растёт.", ts: now, state: "done" })
writeFileSync(`${S}/state/chats/${ID}.json`, JSON.stringify({ meta: { id: ID, project: "shop", title: "shop", created: now, updated: now, started: true, prompt_rev: 99 }, items }))
// What goes through comes later, in its order, unevenly: so words come in bunches
const slow = createServer(a => {
  const b = connect(RELAY, "127.0.0.1"), pass = (from, to) => {
    let way = Promise.resolve() // one after another: two timers may ring out of their order
    from.on("data", d => { const due = Date.now() + +delay * (.6 + .8 * Math.random()); way = way.then(async () => { if (due > Date.now()) await sleep(due - Date.now()); if (!to.destroyed) to.write(d) }) })
    from.on("close", () => to.destroy()); from.on("error", () => to.destroy())
  }
  pass(a, b); pass(b, a)
}).listen(SLOW, "127.0.0.1")
const all = [], env = { ...process.env, LUNOKOD_STATE: `${S}/state`, LUNOKOD_CONFIG: `${S}/config.json`, LUNOKOD_SOCKET: `${S}/state/local.sock` }
const run = (cmd, args, more, out) => { const o = openSync(`${S}/${out}.log`, "a"), p = spawn(cmd, args, { env: { ...env, ...more }, stdio: ["ignore", o, o] }); all.push(p); return p }
const lunokod = async (...a) => (await promisify(execFile)(`${dir}/lunokod`, a, { env })).stdout // not in step: the delay is counted in this process
let browser, page
try {
  run(`${dir}/relayd`, [], { PORT: RELAY, DATA_DIR: `${S}/data`, MAIL_FILE: `${S}/letter.txt`, PUBLIC_URL: `http://127.0.0.1:${RELAY}`, WEB_ORIGIN: `http://127.0.0.1:${PAGE}` }, "relay")
  await sleep(700); run(`${dir}/lunokod`, ["serve"], {}, "serve"); await sleep(3000)
  let at
  if (which === "remote") {
    run("python3", ["-u", `${root}tools/web-remote.py`, "serve", PAGE, `ws://127.0.0.1:${SLOW}`], { LUNOKOD_TMP: S }, "page")
    for (let i = 0; i < 300 && !readFileSync(`${S}/page.log`, "utf8").includes(`http://127.0.0.1:${PAGE}/`); i++) await sleep(200)
    at = `http://127.0.0.1:${PAGE}/#` + (await lunokod("pair", "--no-wait")).match(/lunokod:\/\/[^ \n]*/)[0].split(/[?#]/).slice(1).join("&")
  } else at = (await lunokod("web", "--link")).match(/http:\/\/\S+/)[0]
  browser = await playwright[kind].launch({ executablePath: process.env.BROWSER || undefined, args: kind === "chromium" ? ["--autoplay-policy=no-user-gesture-required"] : [] })
  const context = await browser.newContext({ viewport: { width: +width, height: 844 }, deviceScaleFactor: 2, locale: "ru-RU", hasTouch: +width < 500, isMobile: kind === "chromium" && +width < 500 }); page = await context.newPage()
  page.on("pageerror", e => console.log("page:", e.message))
  page.on("websocket", w => { const t = Date.now(); w.on("close", () => console.log(`a connection of the page ended after ${Math.round((Date.now() - t) / 1000)} s`)) })
  await page.addInitScript(wav => {
    MediaDevices.prototype.getUserMedia = async () => {
      const c = new AudioContext(), to = c.createMediaStreamDestination(), s = c.createBufferSource()
      s.buffer = await c.decodeAudioData(Uint8Array.from(atob(wav), x => x.charCodeAt(0)).buffer); s.connect(to); s.start(c.currentTime + .3)
      return to.stream
    }
  }, readFileSync(`${dir}/one.wav`).toString("base64"))
  await page.goto(at)
  if (which === "remote") await page.getByRole("button", { name: "Подключить", exact: true }).click({ timeout: 20000 }).catch(async e => { await page.screenshot({ path: `${shots}/stuck.png` }); throw e })
  await page.getByText("shop").first().click({ timeout: 20000 })
  await page.waitForSelector(".composer textarea"); await sleep(1500)
  // Every frame: where the field's top is, how high the text's box, how far scrolled, and what's in it
  await page.evaluate(() => {
    window.seen = []
    const began = performance.timeOrigin; const look = t => { const f = document.querySelector(".composer .field"), h = document.querySelector(".heard"), feed = document.querySelector(".feed"); seen.push([began + t, f?.getBoundingClientRect().top, h?.clientHeight ?? 0, h?.scrollTop ?? 0, h?.textContent ?? "", feed.scrollHeight - feed.clientHeight - feed.scrollTop, h?.clientWidth ?? 0]); requestAnimationFrame(look) }
    requestAnimationFrame(look)
  })
  const mic = () => page.getByRole("button", { name: "Диктовать", exact: true })
  await mic().click()
  const ask = page.getByRole("dialog").getByRole("button", { name: "Диктовать", exact: true }), hears = page.locator(".dictating .listening:not(.off)")
  await ask.or(hears).first().waitFor({ timeout: 20000 })
  if (await ask.isVisible()) await ask.click()
  await hears.waitFor({ timeout: 20000 })
  const frames = []
  if (kind === "chromium") {
    const cdp = await context.newCDPSession(page)
    cdp.on("Page.screencastFrame", f => { cdp.send("Page.screencastFrameAck", { sessionId: f.sessionId }).catch(() => {}); frames.push([f.metadata.timestamp, f.data]) })
    await cdp.send("Page.startScreencast", { format: "png", everyNthFrame: 1 })
  }
  const length = (readFileSync(`${dir}/one.wav`).length - 44) / 32000
  if (kind === "webkit") for (let i = 0; i < 12; i++) { await sleep(length * 1000 / 12); await page.screenshot({ path: `${shots}/${i}.png` }) }
  else await sleep(length * 1000 + 2500)
  const row = await page.evaluate(() => document.querySelector(".dictating .field-row").getBoundingClientRect().top)
  await page.screenshot({ path: `${shots}/end.png` })
  await page.getByRole("button", { name: "Закончить диктовку" }).click(); await page.waitForSelector(".composer textarea", { timeout: 20000 }); await sleep(600)
  await page.screenshot({ path: `${shots}/after.png` })
  console.log("text:", await page.locator(".composer textarea").inputValue())
  console.log("after Stop:", JSON.stringify(await page.evaluate(() => { const f = document.querySelector(".feed"), t = document.querySelector(".composer textarea"); return { feedFromItsEnd: f.scrollHeight - f.clientHeight - f.scrollTop, fieldFromItsEnd: t.scrollHeight - t.clientHeight - t.scrollTop } })))
  const seen = await page.evaluate(() => seen)
  writeFileSync(`${shots}/seen.json`, JSON.stringify(seen))
  tell(seen); if (frames.length) dims(frames, row, seen)
} catch (e) { console.log(String(e).slice(0, 1500)); process.exitCode = 1; for (const l of ["relay", "serve"]) console.log(l + ":\n" + readFileSync(`${S}/${l}.log`, "utf8").split("\n").slice(-15).join("\n")); await page?.screenshot({ path: `${shots}/stuck.png` }) } finally { await browser?.close(); for (const p of all) p.kill(); slow.close(); await sleep(500); rmSync(S, { recursive: true, force: true }); process.exit() }

function tell(seen) {
  const on = seen.filter(s => s[2]); let gone = 0, last = ""
  for (const s of on) { if (!s[4].startsWith(last) && last && !/^Говорите/.test(last)) gone++, console.log(`   «${last.slice(-40)}» → «${s[4].slice(-60)}»`); last = s[4] }
  console.log(`${on.length} frames of the page; versions of the text that didn't go on the one before: ${gone}; widths of the box: ${[...new Set(on.map(s => s[6]))]}; the feed behind its end by ${Math.round(Math.max(...on.map(s => s[5])))} px at most`)
  for (const [what, i] of [["the box's height", 2], ["the text goes up", 3]]) {
    let run = [], t = 0
    const out = () => { if (run.length) console.log(`   ${what}, px a frame, at ${((t - on[0][0]) / 1000).toFixed(1)}:`, run.join(" ")); run = [] }
    for (let k = 1, calm = 0; k < on.length; k++) { const by = Math.round((on[k][i] - on[k - 1][i]) * 10) / 10; if (by) { if (!run.length) t = on[k][0]; run.push(by); calm = 0 } else if (run.length && ++calm > 6) out() }
    out()
  }
}
/** Letters that were there and went dim, between two pictures with the field still around them. */
function dims(frames, row, seen) {
  for (const [i, f] of frames.entries()) writeFileSync(`${shots}/${String(i).padStart(4, "0")}.png`, Buffer.from(f[1], "base64"))
  const first = readFileSync(`${shots}/0000.png`), W = first.readUInt32BE(16), H = first.readUInt32BE(20), k = W / +width, bad = []
  const raw = execFileSync("ffmpeg", ["-v", "error", "-framerate", "60", "-i", `${shots}/%04d.png`, "-f", "rawvideo", "-pix_fmt", "gray", "-"], { maxBuffer: 2 ** 32 - 1 })
  const moves = seen.filter((s, i) => i && s[2] && (s[1] !== seen[i - 1][1] || s[3] !== seen[i - 1][3])).map(s => s[0]), words = seen.filter(s => s[2] && !/^(Говорите|$)/.test(s[4]))[0][0]
  let still = 0, m = 0, at = 0
  for (let f = 1; f < frames.length; f++) {
    const t = frames[f][0] * 1000
    while (at < seen.length - 1 && seen[at + 1][0] <= t) at++
    while (m < moves.length && moves[m] < t - 60) m++
    if (t < words + 100 || m < moves.length && moves[m] < t + 60) continue
    still++; let n = 0
    for (let p = Math.round((seen[at][1] + 2) * k) * W; p < Math.round((row - 2) * k) * W; p++) { const was = raw[(f - 1) * W * H + p]; if (was > 110 && raw[f * W * H + p] < was - 50) n++ }
    if (n > 6 * k) bad.push([f, n])
  }
  console.log(`${frames.length} pictures ${W}x${H}, ${still} with the field still; letters went dim or away in ${bad.length} of those:`, bad.slice(0, 40).map(b => b.join(":")).join(" "))
}
