#!/usr/bin/env python3
"""Looks through an HTML presentation (docs/architecture.html) as an iPhone and a Mac show it: a picture of every slide, and what's cut off
or lies over something else. Needs Playwright with its browsers:

    uv run --with playwright python tools/check-slides.py docs/architecture.html <folder for the pictures>
"""
import pathlib
import sys
from concurrent.futures import ProcessPoolExecutor

from playwright.sync_api import sync_playwright

SIZES = {  # name: (engine, width, height, scale, touch)
    "phone": ("webkit", 393, 852, 2, True),
    "small": ("webkit", 320, 568, 2, True),
    "ipad": ("webkit", 820, 1180, 1, True),
    "mac": ("chromium", 1440, 900, 1, False),
    "wide": ("chromium", 1920, 1000, 1, False),
    "low": ("chromium", 1280, 640, 1, False),
}

LOOK = r"""() => {
  const out = [], name = e => e.tagName.toLowerCase() + (e.className && e.className.baseVal === undefined ? '.' + e.className : '') + ' «' + e.textContent.trim().slice(0, 40) + '»'
  const W = document.documentElement.clientWidth, slides = getComputedStyle(document.getElementById('nav')).display !== 'none'
  if (document.documentElement.scrollWidth > W) out.push('the page is wider than the screen: ' + document.documentElement.scrollWidth)
  document.querySelectorAll('section').forEach((s, i) => {
    const say = t => out.push((i + 1) + ': ' + t), S = s.getBoundingClientRect()
    if (slides && s.scrollHeight > s.clientHeight + 1) say('higher than the screen by ' + (s.scrollHeight - s.clientHeight))
    let low = 0
    s.querySelectorAll('*').forEach(e => {
      const r = e.getBoundingClientRect()
      if (!r.width || e.closest('svg')) return
      low = Math.max(low, r.bottom)
      if (r.right > S.right + 1 || r.left < S.left - 1) say('sticks out at the side: ' + name(e))
      if (e.scrollWidth > e.clientWidth + 1 && getComputedStyle(e).display !== 'inline') say('its text is wider than it: ' + name(e))
    })
    if (slides && low > S.bottom - 8) say('too near the bottom: ' + Math.round(S.bottom - low))
    const boxes = [...s.querySelectorAll('.box, pre, .card, .ar, h2, .lead, .note, tr, li')]
    for (const a of boxes) for (const b of boxes) {
      if (a === b || a.contains(b) || b.contains(a) || !(a.compareDocumentPosition(b) & 4)) continue
      const p = a.getBoundingClientRect(), q = b.getBoundingClientRect()
      if (Math.min(p.right, q.right) - Math.max(p.left, q.left) > 1.5 && Math.min(p.bottom, q.bottom) - Math.max(p.top, q.top) > 1.5) say('over each other: ' + name(a) + ' and ' + name(b))
    }
  })
  return out
}"""


def check(size):
    """One size, in a process of its own."""
    engine, w, h, scale, touch = SIZES[size]
    with sync_playwright() as p:
        browser = getattr(p, engine).launch()
        ctx = browser.new_context(viewport={"width": w, "height": h}, device_scale_factor=scale, has_touch=touch, reduced_motion="reduce")
        page, asked = ctx.new_page(), []
        page.on("request", lambda r: asked.append(r.url) if not r.url.startswith(("file:", "data:")) else None)
        page.goto(PAGE.as_uri())
        page.evaluate("document.fonts.ready.then(() => 1)")
        found = page.evaluate(LOOK) + ["asks the network for " + u for u in asked]
        n = page.locator("section").count()
        for i in range(n):
            page.locator("section").nth(i).screenshot(path=FOLDER / f"{size}-{i + 1:02}.png")
        browser.close()
    return f"{size} {w}x{h}: {n} slides, {len(found)} problems", found


PAGE, FOLDER = pathlib.Path(sys.argv[1]).resolve(), pathlib.Path(sys.argv[2])

if __name__ == "__main__":
    FOLDER.mkdir(parents=True, exist_ok=True)
    bad = 0
    with ProcessPoolExecutor(3) as pool:
        for line, found in pool.map(check, SIZES):
            print(line, *("  " + f for f in found), sep="\n", flush=True)
            bad += len(found)
    sys.exit(1 if bad else 0)
