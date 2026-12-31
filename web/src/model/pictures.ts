import { bytesOf } from "../net/files.ts"

// Pictures that came from the computer, by the request that brings them: kept while the page is open, the longest unseen go.

/** `w`, `h`: its size in pixels. An SVG is a `data:` address, which has nothing of this page's; the others are `blob:`. */
export type Shot = { url: string; w: number; h: number; type: string; blob: Blob }

export function addressOf(bytes: Uint8Array, type: string): { url: string; blob: Blob } {
  const blob = new Blob([bytes as BlobPart], { type })
  if (type !== "image/svg+xml") return { url: URL.createObjectURL(blob), blob }
  return { url: "data:image/svg+xml;charset=utf-8," + encodeURIComponent(new TextDecoder().decode(bytes)), blob }
}

export async function shotOf(bytes: Uint8Array, type: string): Promise<Shot> {
  const { url, blob } = addressOf(bytes, type), img = new Image()
  img.src = url
  try { await img.decode() } catch (e) { URL.revokeObjectURL(url); throw e }
  return { url, blob, type, w: img.naturalWidth || 300, h: img.naturalHeight || 150 }
}

const MOST = 80

export class Pictures {
  private ask: (path: string) => Promise<any>
  private had = new Map<string, Shot>()
  private coming = new Map<string, Promise<Shot>>()
  constructor(ask: (path: string) => Promise<any>) { this.ask = ask }

  now(path: string): Shot | undefined {
    const s = this.had.get(path)
    if (s) { this.had.delete(path); this.had.set(path, s) }
    return s
  }
  get(path: string): Promise<Shot> {
    const s = this.now(path)
    if (s) return Promise.resolve(s)
    let p = this.coming.get(path)
    if (!p) {
      p = this.ask(path).then(b => shotOf(bytesOf(b.data ?? ""), b.media_type ?? "image/jpeg")).then(s => {
        this.had.set(path, s)
        for (const [k, old] of this.had) { if (this.had.size <= MOST) break; this.had.delete(k); URL.revokeObjectURL(old.url) }
        return s
      }).finally(() => this.coming.delete(path))
      this.coming.set(path, p)
    }
    return p
  }
}
