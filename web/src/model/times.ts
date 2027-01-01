import { capital, decimal, tongue, tr } from "./language.ts"

// Times in words, as in the other apps (Times.kt). All of them unix ms.

export type Ms = number

/** An RFC 3339 time; undefined for none (0001-01-01). */
export function moment(s?: string | null): Ms | undefined {
  const t = s ? Date.parse(s) : NaN
  return t > 0 ? t : undefined
}

const formats = new Map<string, Intl.DateTimeFormat>()
export function format(o: Intl.DateTimeFormatOptions, at: Ms): string {
  // The user's region in the interface's language: whether the day has 24 hours or twice 12
  const region = typeof navigator === "undefined" ? undefined : navigator.language.split("-").find((p, i) => i > 0 && /^[A-Z]{2}$/.test(p))
  const locale = tongue.includes("-") || !region ? tongue : `${tongue}-${region}`
  const key = locale + JSON.stringify(o)
  let f = formats.get(key)
  if (!f) formats.set(key, f = new Intl.DateTimeFormat(locale, o))
  return f.format(at)
}

const midnight = (at: Ms) => { const d = new Date(at); return Date.UTC(d.getFullYear(), d.getMonth(), d.getDate()) }
const days = (at: Ms, now: Ms) => Math.round((midnight(now) - midnight(at)) / 86400_000)
export const sameDay = (a: Ms, b: Ms) => midnight(a) === midnight(b)

/** "05:15" or "5:15", as the system itself writes it in this language and region, and the app with it: asked for a bare "numeric" hour, Safari drops the zero. */
const hour = (): "numeric" | "2-digit" => format({ timeStyle: "short" }, new Date(2026, 0, 1, 5, 5).getTime()).startsWith("0") ? "2-digit" : "numeric"
export const clock = (at: Ms) => format({ timeStyle: "short" }, at)

/** "Yesterday", "Wednesday", "Wed, 3 December". */
export function dayLabel(at: Ms, now = Date.now()): string {
  const n = days(at, now)
  if (n === 0) return tr("Today", "Сегодня")
  if (n === 1) return tr("Yesterday", "Вчера")
  const year = new Date(at).getFullYear() === new Date(now).getFullYear()
  return capital(format(n > 1 && n < 7 ? { weekday: "long" } : year ? { weekday: "short", day: "numeric", month: "long" } : { day: "numeric", month: "long", year: "numeric" }, at))
}

/** A time that may be days ago: "14:05", "Yesterday, 14:05". */
export const dated = (at: Ms, now = Date.now()) => sameDay(at, now) ? clock(at) : `${dayLabel(at, now)}, ${clock(at)}`

/** "3 Dec", and with a long month "3 December". */
export const dayMonth = (at: Ms, long = false) => format({ day: "numeric", month: long ? "long" : "short" }, at)
/** "14:05", "3 Dec, 14:05". */
export const dayTime = (at: Ms, now = Date.now()) => sameDay(at, now) ? clock(at) : `${dayMonth(at)}, ${clock(at)}`

/** "now", "5m", "3h", then the day. */
export function ago(at: Ms, now = Date.now()): string {
  const s = Math.floor((now - at) / 1000)
  if (s < 60) return tr("now", "сейчас")
  if (s < 3600) return tr(`${Math.floor(s / 60)}m`, `${Math.floor(s / 60)} мин`)
  if (s < 86400) return tr(`${Math.floor(s / 3600)}h`, `${Math.floor(s / 3600)} ч`)
  return format(s < 6 * 86400 ? { weekday: "short" } : { day: "numeric", month: "short" }, at)
}

/** How long an answer or a step took: "3.4s", "2m 5s". */
export function duration(ms: Ms): string {
  const s = Math.floor(ms / 1000), m = Math.floor(s / 60), r = s % 60
  if (ms < 10_000) { const t = decimal((ms / 1000).toFixed(1)); return tr(`${t}s`, `${t} с`) }
  return s < 60 ? tr(`${s}s`, `${s} с`) : tr(`${m}m ${r}s`, `${m} мин ${r} с`)
}

/** Of what goes on now, in whole seconds: "45s", "12m 3s", "3h 12m". */
export function running(ms: Ms): string {
  const s = Math.floor(Math.max(0, ms) / 1000), h = Math.floor(s / 3600), m = Math.floor(s / 60) % 60
  return s >= 3600 ? tr(`${h}h ${m}m`, `${h} ч ${m} мин`) : s < 60 ? tr(`${s}s`, `${s} с`) : duration(ms)
}

const count = (h: number) => h < 9.95 ? h.toFixed(1).replace(/\.0$/, "") : `${Math.round(h)}`
const hours = (h: number) => { const t = decimal(count(h)); return tr(`${t}h`, `${t} ч`) }

/** "38m", "1.4h": a time as long as a task. */
export function span(ms: Ms): string {
  const m = ms / 60000, n = Math.round(m)
  return m < 1 ? tr("<1m", "<1 мин") : m < 99.5 ? tr(`${n}m`, `${n} мин`) : hours(m / 60)
}

/** "5–20m", "30m–2h", of minutes. */
export function range(low: number, high: number): string {
  const dash = "\u2060–\u2060", all = `${low}${dash}${high}`
  if (high < 90) return tr(`${all}m`, `${all} мин`)
  return (low < 60 ? tr(`${low}m`, `${low} мин`) : decimal(count(low / 60))) + dash + hours(high / 60)
}

export function inTime(at: Ms, now: Ms): string {
  const m = Math.floor((at - now) / 60000), h = Math.floor(m / 60), r = m % 60
  return m < 1 ? "" : m < 60 ? tr(` · in ${m} min`, ` · через ${m} мин`) : tr(` · in ${h} h ${r} min`, ` · через ${h} ч ${r} мин`)
}
export const far = (at: Ms, now: Ms) => format(at - now < 6 * 86400_000 ? { weekday: "long", hour: hour(), minute: "2-digit" } : { day: "numeric", month: "long", hour: hour(), minute: "2-digit" }, at)

/** When a used-up limit is back. */
export function back(at: Ms, now: Ms): string {
  if (at <= now) return tr("It has reset: send the message again", "Лимит уже обновился: отправьте сообщение ещё раз")
  return at - now >= 86400_000 ? tr("Resets ", "Обновится: ") + far(at, now) : tr("Resets at ", "Обновится в ") + clock(at) + inTime(at, now)
}

/** Under an answer that a limit broke off: when the chat goes on by itself. */
export function goesOn(at: Ms, known: boolean, now: Ms): string {
  if (at <= now) return tr("Goes on by itself any moment now", "Сейчас продолжу сам")
  const long = at - now >= 86400_000
  return (!known ? tr("When the limit resets isn't known. It tries again by itself at ", "Когда обновится лимит, неизвестно. Попробую сам в ")
    : long ? tr("Goes on by itself: ", "Продолжу сам: ") : tr("Goes on by itself at ", "Продолжу сам в ")) + (long ? far(at, now) : clock(at) + inTime(at, now))
}

/** The day begins at five: at midnight the evening's work is still today's. */
export function dayStart(now: Ms): Ms {
  const five = new Date(now)
  five.setHours(5, 0, 0, 0)
  if (five.getTime() > now) five.setDate(five.getDate() - 1)
  return five.getTime()
}

export const dollars = (c: number) => "$" + c.toFixed(c >= 0.01 ? 2 : 4)
