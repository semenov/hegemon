import { tongue } from "./language.ts"

// What a file is, by what's in it: a name may say anything.

export type Kind = { is: "picture"; type: string } | { is: "pdf" } | { is: "text"; text: string; cut: boolean } | { is: "other" }

/** Of a text, so much is shown. */
const MOST = 1 << 20

export function kindOf(name: string, b: Uint8Array): Kind {
  const starts = (at: number, s: string) => b.length >= at + s.length && [...s].every((c, i) => b[at + i] === c.charCodeAt(0))
  if (starts(0, "\x89PNG")) return { is: "picture", type: "image/png" }
  if (starts(0, "\xff\xd8\xff")) return { is: "picture", type: "image/jpeg" }
  if (starts(0, "GIF8")) return { is: "picture", type: "image/gif" }
  if (starts(0, "RIFF") && starts(8, "WEBP")) return { is: "picture", type: "image/webp" }
  if (starts(4, "ftypavif")) return { is: "picture", type: "image/avif" }
  if (starts(4, "ftyphei") || starts(4, "ftypmif1")) return { is: "picture", type: "image/heic" }
  if (starts(0, "%PDF-")) return { is: "pdf" }
  const cut = b.length > MOST
  let text: string
  // `stream`: the last letter may be cut in half
  try { text = new TextDecoder("utf-8", { fatal: true }).decode(cut ? b.subarray(0, MOST) : b, { stream: cut }) } catch { return { is: "other" } }
  if (text.includes("\0")) return { is: "other" }
  if (!cut && /\.svg$/i.test(name) && /<svg[\s>]/i.test(text)) return { is: "picture", type: "image/svg+xml" }
  return { is: "text", text, cut }
}

const ends: Record<string, string> = { "image/png": ".png", "image/jpeg": ".jpg", "image/gif": ".gif", "image/webp": ".webp", "image/avif": ".avif", "image/heic": ".heic", "image/svg+xml": ".svg" }
/** A name to save a picture under: its own, with the ending of what it is now (the computer makes a JPEG of what's large or strange). */
export function pictureName(src: string, type: string): string {
  const last = src.split(/[?#]/)[0].split("/").at(-1) ?? "", end = ends[type] ?? "", stem = last.replace(/\.[A-Za-z0-9]{1,5}$/, "") || "picture"
  return new RegExp(type === "image/jpeg" ? "\\.jpe?g$" : `\\${end || "."}$`, "i").test(last) ? last : stem + end
}

/** The file's own name in a link to it, and the line it points at: "notes/a.md:12", "a.ts#L3". */
export function placeOf(src: string): { name: string; line?: number } {
  let path = src
  try { path = decodeURIComponent(src) } catch { /* a % of its own */ }
  const m = /(?:#L(\d+)(?:-L?\d+)?|:(\d+)(?:-\d+)?(?::\d+)?)$/.exec(path)
  return { name: (m ? path.slice(0, m.index) : path).split("/").at(-1) || path, line: m ? Number(m[1] ?? m[2]) : undefined }
}

export function sizeWords(n: number): string {
  // By thousands, as the system's files and the app
  const [v, unit] = n >= 1e9 ? [n / 1e9, "gigabyte"] : n >= 1e6 ? [n / 1e6, "megabyte"] : n >= 1000 ? [n / 1000, "kilobyte"] : [n, "byte"]
  return new Intl.NumberFormat(tongue, { style: "unit", unit, unitDisplay: unit === "byte" ? "long" : "short", maximumFractionDigits: n >= 1e6 && v < 100 ? 1 : 0 }).format(v)
}

/** Whether what's pasted is meant as files: a table or a text from a program comes with its picture too, and files with their names as text. */
export function meansFiles(files: string[], text: string): boolean {
  const said = text.trim()
  return files.length > 0 && (!said || said.split(/[\r\n]+/).every(l => files.some(f => l.trim() === f || l.trim().endsWith("/" + f))))
}
