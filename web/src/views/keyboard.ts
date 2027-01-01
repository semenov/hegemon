import { useEffect } from "react"

/** A phone's or a tablet's screen: what one types on comes up over the page. */
export const byTouch = () => matchMedia("(pointer: coarse)").matches
/** Where one writes low on the page, right over the keyboard: a message, the search of the main screen (`low`). */
const isLow = (e: unknown): e is HTMLTextAreaElement | HTMLInputElement => e instanceof HTMLTextAreaElement || e instanceof HTMLInputElement && e.classList.contains("low")
/** The keyboard away, if it's there: what stood in the field stays. */
export const hideKeyboard = () => { const e = document.activeElement; if (byTouch() && isLow(e)) e.blur() }

/**
 * The page over the keyboard, as in the app: its head stays, the feed gives way. Safari doesn't make the page lower, whatever `interactive-widget` says; it moves all of it
 * up, its head out of sight, so that the field is seen, by where the field stood at the very moment it got the focus. So a tap gives it the focus from here, with the page
 * already as high as what will be seen of it, by what it was the last time: then there's nothing to move. Before that is drawn the page is high again, and gives way
 * together with the keyboard. `seen` says how high it really is only once the keyboard has come. Where Safari has moved it all the same, the page goes along.
 */
export function useKeyboard() {
  useEffect(() => {
    const seen = visualViewport, page = document.getElementById("root"), root = document.documentElement
    if (!seen || !page || !byTouch()) return
    const key = () => "keyboard " + root.clientWidth, types = () => isLow(document.activeElement) && page.contains(document.activeElement)
    let late: ReturnType<typeof setTimeout> | undefined, going: ReturnType<typeof setTimeout> | undefined
    const high = (h?: number) => { page.classList.toggle("over-keyboard", h !== undefined); page.style.height = h === undefined ? "" : h + "px" }
    const set = () => {
      const up = seen.scale < 1.02 && root.clientHeight - seen.height > 80
      if (up) { clearTimeout(late); if (types()) localStorage.setItem(key(), `${Math.round(root.clientHeight - seen.height)}`); high(seen.height) }
      else if (!late || !types()) { clearTimeout(late); late = undefined; high() }
      if (scrollY && !up) scrollTo(0, 0)
      clearTimeout(going)
      const along = () => { page.style.translate = up && seen.offsetTop > 0.5 ? `0 ${seen.offsetTop}px` : "" }
      if (up && !page.style.translate) going = setTimeout(along, 300); else along() // Safari is still moving it, and says at once where it will be
    }
    const come = (before = false) => {
      if (!before && !types() || page.style.height) return
      high(root.clientHeight - (+(localStorage.getItem(key()) ?? 0) || Math.round(root.clientHeight * 0.48)))
      late = setTimeout(() => { late = undefined; set() }, 900) // none has come: there's a real one
    }
    const soon = () => { setTimeout(() => come()) } // by then the tap has put the cursor where it was
    let from: Touch | undefined, at = 0
    const down = (e: TouchEvent) => { from = e.touches.length === 1 ? e.touches[0] : undefined; at = e.timeStamp }
    const tap = (e: TouchEvent) => {
      const t = e.changedTouches[0], field = e.target
      if (!isLow(field) || !page.contains(field) || types() || page.style.height || !from || !t) return
      if (e.timeStamp - at > 300 || Math.hypot(t.clientX - from.clientX, t.clientY - from.clientY) > 10) return // held, or moved: Safari's own
      e.preventDefault()
      const was = page.clientHeight
      page.style.transition = "none"
      come(true); field.getBoundingClientRect(); field.focus({ preventScroll: true })
      // Safari draws nothing while it brings the keyboard up: a motion begun now would be over unseen. It begins with the first word of the keyboard
      const will = page.style.height
      requestAnimationFrame(() => { if (page.style.height === will) { page.style.height = was + "px"; page.getBoundingClientRect() } page.style.transition = "" })
      const go = () => { clearTimeout(wait); seen.removeEventListener("resize", go); if (page.style.height === was + "px") high(+will.slice(0, -2)) }, wait = setTimeout(go, 400)
      seen.addEventListener("resize", go)
    }
    set()
    seen.addEventListener("resize", set); seen.addEventListener("scroll", set); addEventListener("scroll", set); addEventListener("focusin", soon); addEventListener("focusout", set)
    addEventListener("touchstart", down, { passive: true }); addEventListener("touchend", tap, { passive: false })
    return () => { clearTimeout(late); clearTimeout(going); removeEventListener("touchstart", down); removeEventListener("touchend", tap); seen.removeEventListener("resize", set); seen.removeEventListener("scroll", set); removeEventListener("scroll", set); removeEventListener("focusin", soon); removeEventListener("focusout", set) }
  }, [])
}
