import { tr } from "./language.ts"
import { Watched } from "./watched.ts"

// What's attached to a message that isn't sent yet, as ComposerAttachments.swift: pictures are made smaller and go inside it, files go as they are.

export const PICTURES = 4 // so that they fit a message of 4 MB
export const MOST = 200 << 20 // the computer's own limit (maxFile)
const SIDE = 1568, SMALL = 240, HEAVY = 700_000

export type Picture = { id: string; is: "picture"; name: string; data: string; thumb: string }
export type Enclosed = Picture | { id: string; is: "file"; name: string; file: File }

let n = 0
const drawable = (f: File) => /^image\/(?!svg)/.test(f.type)

/** As a JPEG no larger than this; its transparent parts are white. `soft`: by halves, for a much smaller one: in a single step some browsers leave pixels out, and letters fall apart. */
function drawn(of: ImageBitmap | HTMLCanvasElement, side: number, quality: number, soft = false): string {
  const k = Math.min(1, side / Math.max(of.width, of.height)), c = document.createElement("canvas")
  if (soft && k < 0.5) {
    const half = document.createElement("canvas")
    half.width = Math.ceil(of.width / 2); half.height = Math.ceil(of.height / 2)
    half.getContext("2d")!.drawImage(of, 0, 0, half.width, half.height)
    return drawn(half, side, quality, true)
  }
  c.width = Math.max(1, Math.round(of.width * k)); c.height = Math.max(1, Math.round(of.height * k))
  const g = c.getContext("2d")!
  g.fillStyle = "#fff"; g.fillRect(0, 0, c.width, c.height)
  g.imageSmoothingQuality = "high"
  g.drawImage(of, 0, 0, c.width, c.height)
  const url = c.toDataURL("image/jpeg", quality)
  if (!url.startsWith("data:image/jpeg")) throw new Error("no JPEG here")
  return url.slice(url.indexOf(",") + 1)
}

export async function pictureOf(f: File): Promise<Picture> {
  const of = await createImageBitmap(f)
  try {
    let data = ""
    for (const q of [0.82, 0.7, 0.5]) { data = drawn(of, SIDE, q); if (data.length * 3 / 4 <= HEAVY) break }
    return { id: "e" + ++n, is: "picture", name: f.name, data, thumb: drawn(of, SMALL, 0.8, true) }
  } finally { of.close() }
}

/** By the place one writes in: a chat, a task, a new project. In memory only, so the page doesn't load itself anew while something is here (App). */
export class Enclosures extends Watched {
  private all = new Map<string, Enclosed[]>()
  private taking = new Map<string, number>()

  of(at: string): Enclosed[] { return this.all.get(at) ?? none }
  /** Something is still being read. */
  busy(at: string) { return (this.taking.get(at) ?? 0) > 0 }
  get any() { return this.all.size > 0 || this.taking.size > 0 }

  put(at: string, all: Enclosed[]) { if (all.length) this.all.set(at, all); else this.all.delete(at); this.changed() }
  remove(at: string, id: string) { this.put(at, this.of(at).filter(e => e.id !== id)) }

  /** Of a message that comes back: before what's here. Pictures there's no room for go as files. */
  putBack(at: string, back: Enclosed[]) {
    let room = PICTURES - this.of(at).filter(e => e.is === "picture").length
    const fits = back.map((e): Enclosed => e.is === "file" || room-- > 0 ? e : { id: e.id, is: "file", name: e.name, file: new File([Uint8Array.from(atob(e.data), c => c.charCodeAt(0))], e.name) })
    if (fits.length) this.put(at, [...fits, ...this.of(at)])
  }

  /** What can't be taken is said in words. */
  async take(at: string, files: File[], folders: string[] = []): Promise<string> {
    const big = files.filter(f => f.size > MOST), some = files.filter(f => f.size <= MOST)
    this.taking.set(at, (this.taking.get(at) ?? 0) + 1); this.changed()
    try {
      for (const f of some) {
        // One picture too many goes as a file, and so does one the browser can't read
        const room = this.of(at).filter(e => e.is === "picture").length < PICTURES
        const one: Enclosed = room && drawable(f) && await pictureOf(f).catch(() => undefined) || { id: "e" + ++n, is: "file", name: f.name || "file", file: f }
        this.put(at, [...this.of(at), one])
      }
    } finally {
      const left = this.taking.get(at)! - 1
      if (left) this.taking.set(at, left); else this.taking.delete(at)
      this.changed()
    }
    return folders.length ? tr("A folder can't be attached, only files: ", "Папку прикрепить нельзя, только файлы: ") + folders.join(", ")
      : big.length ? tr(`Files up to ${MOST >> 20} MB: `, `Файлы до ${MOST >> 20} МБ: `) + big.map(f => f.name).join(", ") : ""
  }
}
const none: Enclosed[] = []
