import { shortModel } from "../model/models.ts"

const pen = document.createElement("canvas").getContext("2d")
/** As wide as it's drawn: letters of the app's size `n`, times what the page's rows of buttons grow by. */
const wide = (words: string, n: number, weight: number, family: string, by: number) => { if (!pen) return 0; pen.font = `${weight} ${n * by}px ${family}`; return Math.ceil(pen.measureText(words).width) + 1 }

/**
 * What of the model's name and of the field's words fits into the row at rest (Composer.swift, modelAtRest). The words give way first, then the name
 * ("DeepSeek Flash" → "Flash"); what's written only has the name give way.
 */
export function atRest(row: HTMLElement, name: string, hints: string[], text: string, buttons: number): { name: string; hint: string } {
  const its = getComputedStyle(row), by = parseFloat(getComputedStyle(row.querySelector("textarea")!).fontSize) / 17, press = parseFloat(its.getPropertyValue("--press")) || 44
  const room = row.clientWidth - (press + 8) * buttons - 8, least = 72, closed = (n: string) => 32 + wide(n, 15, 500, its.fontFamily, by), short = shortModel(name)
  for (const n of [name, short]) for (const h of text ? [text] : hints) if (Math.max(least, wide(h, 17, 400, its.fontFamily, by)) + 8 + closed(n) <= room) return { name: n, hint: text ? hints[0] : h }
  return { name: short, hint: hints.at(-1)! }
}
