import { type Mic, MicTrouble } from "../model/dictation.ts"
import { tr } from "../model/language.ts"
import { Resampler } from "../model/sound.ts"
import { shell } from "../shell.ts"

const OPENING = 3_000, SILENT = 1_500

/** The browser hasn't been told yet whether we may: it will ask. Not every one says. */
export async function willAsk(): Promise<boolean> {
  try { return (await navigator.permissions.query({ name: "microphone" as PermissionName })).state === "prompt" } catch { return false }
}

/** Safari on an iPhone asks anew after ten minutes without the microphone and after every load, unless its menu for the site says otherwise (docs/web-dictation.md, Safari asks again). A page on the Home Screen has no such menu, other browsers have their own. */
export const forgetsLeave = (agent: string, alone: boolean) => !alone && /iPhone/.test(agent) && /Version\/[\d.]+ .*Safari\//.test(agent) && !/CriOS|FxiOS|EdgiOS|OPiOS|OPT\/|DuckDuckGo|GSA\//.test(agent)

/** A phone's screen that goes dark takes the microphone from the page. The browser lets the lock go with a hidden page: asked for anew. */
function stayAwake(): () => void {
  let over = false, lock: WakeLockSentinel | undefined
  const ask = () => { if (!over && !document.hidden) navigator.wakeLock?.request("screen").then(l => { if (over) l.release().catch(() => {}); else lock = l }, () => {}) }
  ask()
  document.addEventListener("visibilitychange", ask)
  return () => { over = true; document.removeEventListener("visibilitychange", ask); lock?.release().catch(() => {}) }
}

/**
 * The microphone the system has for the usual one, its sound as it is: the browser's cleaning for calls loses quiet speech and lifts what's said in the room (docs/dictation.md).
 * The browser's own recognition isn't used: it sends the voice to a cloud.
 */
export async function openMic(): Promise<Mic> {
  if (!navigator.mediaDevices?.getUserMedia || typeof AudioWorkletNode === "undefined") throw new MicTrouble(tr("This browser doesn't give pages the microphone.", "Этот браузер не даёт страницам микрофон."))
  let stream: MediaStream
  try {
    stream = await navigator.mediaDevices.getUserMedia({ audio: { echoCancellation: false, noiseSuppression: false, autoGainControl: false, channelCount: 1 } })
  } catch (e) {
    const name = e instanceof DOMException ? e.name : "?"
    throw new MicTrouble(name === "NotAllowedError" || name === "SecurityError" ? shell ? tr("Lunokod has no leave to use the microphone. Allow it in the computer's privacy settings.", "У Lunokod нет доступа к микрофону. Разрешите его в настройках конфиденциальности компьютера.") : tr("The browser has no leave to use the microphone. Allow it in the browser's settings for this page, and for the browser itself in the device's privacy settings.", "У браузера нет доступа к микрофону. Разрешите его в настройках браузера для этой страницы, а самому браузеру — в настройках конфиденциальности устройства.")
      : name === "NotFoundError" ? tr("No microphone", "Нет микрофона") : tr("The microphone didn't turn on. Another app may have it: close that one and try once more.", "Микрофон не включился. Возможно, он занят другим приложением: закройте его и попробуйте ещё раз."))
  }
  const track = stream.getAudioTracks()[0], context = new AudioContext(), to = new Resampler(context.sampleRate)
  const awake = stayAwake(), close = () => { awake(); track.stop(); if (context.state !== "closed") context.close().catch(() => {}) }
  let pieces: Uint8Array[] = [], last = performance.now() + OPENING - SILENT
  try {
    await context.audioWorklet.addModule("/mic.js")
    const node = new AudioWorkletNode(context, "mic", { numberOfInputs: 1, numberOfOutputs: 1, channelCount: 1, channelCountMode: "explicit" })
    node.port.onmessage = e => { last = Math.max(last, performance.now()); pieces.push(to.take(e.data)) }
    // To the speakers, though it gives them silence: what leads nowhere isn't run by every browser
    context.createMediaStreamSource(stream).connect(node).connect(context.destination)
    context.resume().catch(() => {})
  } catch { close(); throw new MicTrouble(tr("The microphone didn't turn on. Another app may have it: close that one and try once more.", "Микрофон не включился. Возможно, он занят другим приложением: закройте его и попробуйте ещё раз.")) }
  return {
    take() {
      const out = new Uint8Array(pieces.reduce((n, p) => n + p.length, 0))
      let at = 0
      for (const p of pieces) { out.set(p, at); at += p.length }
      pieces = []
      return out
    },
    get held() { return track.readyState === "live" && track.muted },
    get broken() { return track.readyState === "ended" || !track.muted && performance.now() - last > SILENT },
    close,
  }
}
