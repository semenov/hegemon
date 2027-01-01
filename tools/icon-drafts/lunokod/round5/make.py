#!/usr/bin/env python3
"""Fifth round for the Lunokod icon: "Колея" (7) and "По дуге" (8) of round4, tuned. python3 make.py [small]. Needs ../round4/make.py.
Each sign is made from numbers: track() and limb(). mono=True gives it in one color."""
import math, os, sys, glob, importlib.util
HERE = os.path.dirname(os.path.abspath(__file__)); sys.dont_write_bytecode = True
_s = importlib.util.spec_from_file_location("r4", HERE + "/../round4/make.py"); r4 = importlib.util.module_from_spec(_s); _s.loader.exec_module(r4)
c, cut, grad, group, uid = r4.c, r4.cut, r4.grad, r4.group, r4.uid
W, M, K, GRAPH, INDIGO = r4.W, r4.M, r4.K, r4.GRAPH, r4.INDIGO
VIOLET, MINT, DEEP = ("#8E7BFF", "#5B45E0"), r4.MINT, "#1E1850"
WHITE = "#FFFFFF"

def track(x, y, r, angle, w, gap, halo, length=1500, bg=GRAPH, moon=W, rails=(M, "#1C8F7B"), round_=False, blocks=None, turn=None):
    """a moon at x, y; two rails of width w with `gap` between them go back from it; turn: radius of the curve the middle of the rails goes by"""
    def draw(mono=False):
        m = WHITE if mono else moon; a, b = (WHITE, WHITE) if mono else rails
        if turn:
            d, f = grad(a, b, x, y, x - 700, y + 500)
            s = "".join(f'<circle cx="{x}" cy="{y+turn}" r="{turn+k*(w+gap)/2}" fill="none" stroke="{f}" stroke-width="{w}"/>' for k in (-1, 1))
            i = uid(); s = f'<clipPath id="{i}"><rect x="-900" y="-900" width="{900+x}" height="2900"/></clipPath><g clip-path="url(#{i})">{s}</g>'
            return bg, d + group(f"rotate({-angle} {x} {y})", cut(s, (x, y, r+halo))).replace('x="0" y="0" width="1024" height="1024"', 'x="-900" y="-900" width="2900" height="2900"').replace('<rect width="1024"', '<rect x="-900" y="-900" width="2900"').replace('height="1024" fill="#fff"', 'height="2900" fill="#fff"') + c(x, y, r, m)
        d, f = grad(a, b, -r, 0, -min(length, 820), 0)
        def rail(k):
            t = k*(w+gap)/2 - w/2
            if blocks:
                n, bl, sp = blocks; x0 = -(r + halo) - 0
                return "".join(f'<rect x="{x0-(i+1)*bl-i*sp:.0f}" y="{t}" width="{bl}" height="{w}" rx="14" fill="{f}"/>' for i in range(n))
            return f'<rect x="{-length}" y="{t}" width="{length}" height="{w}" rx="{w/2 if round_ else 0}" fill="{f}"/>'
        i = uid(); s = rail(-1) + rail(1)
        s = f'<mask id="{i}" maskUnits="userSpaceOnUse" x="-2000" y="-1000" width="3000" height="2000"><rect x="-2000" y="-1000" width="3000" height="2000" fill="#fff"/><circle r="{r+halo}" fill="#000"/></mask><g mask="url(#{i})">{s}</g>'
        return bg, d + group(f"translate({x} {y}) rotate({-angle})", s) + c(x, y, r, m)
    return draw

def limb(cx, cy, R, a, r, gap=0, bg=INDIGO, big=("#FFF9EA", "#C9BCF4"), ball=M, trail=None):
    """a big moon and a ball at angle a (degrees, 0 right, -90 up) `gap` off its edge; trail: [(offset from the edge, width, from, to, opacity)]"""
    def draw(mono=False):
        g_ = max(gap, 34) if mono else gap; q = lambda rr, t: (cx + rr*math.cos(math.radians(t)), cy + rr*math.sin(math.radians(t)))
        bx, by = q(R + g_ + r, a)
        u = q(R, -110); v = q(R*.35, 20); d, f = grad(*((WHITE, WHITE) if mono else big), *u, *v)
        s = ""
        for off, w, t0, t1, op in trail or ():
            rr = R + g_ + off + w/2; p0, p1 = q(rr, t0), q(rr, t1); sw = 1 if t1 > t0 else 0
            d2, f2 = grad(*((WHITE, WHITE) if mono else (ball, ball)), *p0, *p1)
            s += f'<path d="M{p0[0]:.1f} {p0[1]:.1f}A{rr} {rr} 0 0 {sw} {p1[0]:.1f} {p1[1]:.1f}" fill="none" stroke="{WHITE if mono else ball}" stroke-opacity="{1 if mono else op}" stroke-width="{w}" stroke-linecap="round"/>'
        s = cut(s, (bx, by, r + 30)) if s else ""
        return bg, d + (cut(c(cx, cy, R, f), (bx, by, r + 30)) if mono else c(cx, cy, R, f)) + s + c(bx, by, r, WHITE if mono else ball)
    return draw

L = [("7", "исходный", track(654, 370, 222, 45, 118, 48, 38)),
     ("7а", "луна больше, полосы во всю её ширину", track(622, 402, 262, 45, 226, 72, 40, rails=(M, "#2FB597"))),
     ("7б", "положе, как подъём", track(640, 420, 236, 22, 150, 64, 40, rails=(M, "#24A088"))),
     ("7в", "круче вверх", track(590, 366, 244, 66, 160, 66, 40, rails=(M, "#2FB597"))),
     ("7г", "фиолетовый фон", track(640, 384, 240, 45, 150, 64, 40, bg=VIOLET, rails=(DEEP, DEEP))),
     ("7д", "след с поворотом, синий фон", track(652, 372, 230, 16, 140, 60, 40, turn=560, bg=INDIGO, rails=(M, "#24A088")))]
R_ = [("8", "исходный", limb(300, 1010, 590, -58, 136, 12)),
     ("8а", "луна больше и положе, шар крупнее", limb(430, 1330, 800, -72, 168)),
     ("8б", "след одной дугой", limb(330, 1060, 610, -60, 150, 0, trail=[(105, 90, -140, -60, .5)])),
     ("8в", "едет в гору слева", limb(800, 1010, 620, -128, 156)),
     ("8г", "фиолетовый фон", limb(300, 1040, 620, -58, 156, 0, bg=VIOLET, big=(DEEP, DEEP), ball=W)),
     ("8д", "вместе с колеёй", limb(330, 1090, 600, -58, 170, 0, trail=[(40, 86, -150, -58, 1), (186, 86, -150, -58, 1)]))]
ROWS = list(zip(L, R_)); ALL = L + R_
REAL = {"7": r4.track, "8": r4.limb}   # the two as they were
def app(d, size): return f'<span class="app" style="width:{size}px;height:{size}px">{r4.svg(*(REAL.get(d[0]) or d[2])(), size)}</span>'
def mono(d, size): return f'<span class="app" style="width:{size}px;height:{size}px">{r4.svg(("#000", "#000"), d[2](True)[1], size)}</span>'
BEST = ("7а", "7г", "7д", "8а", "8б", "8д")
def sheet():
    cell = lambda d: f'''<div class="card{" old" if d[0] in REAL else ""}"><h2><b>{d[0]}</b>{d[1]}</h2><div class="r">{app(d, 318)}<div class="s">{app(d, 208)}<div class="t">{app(d, 100)}{mono(d, 100)}</div></div></div></div>'''
    cards = "".join(cell(a) + cell(b) for a, b in ROWS)
    N = r4.near(); best = [d for d in ALL if d[0] in BEST]
    css = '''<style>body{width:1360px;padding:22px 24px}.g{display:grid;grid-template-columns:1fr 1fr;gap:12px}.card{background:#212125;border-radius:32px;padding:10px 50px 0;height:398px}.old{background:none;outline:2px dashed #55555E;outline-offset:-2px}
h2{font-size:25px;font-weight:500;height:54px;white-space:nowrap;color:#D5D5DC}h2 b{color:#5CF2CF;margin-right:14px;font-size:38px;font-weight:700}.r{display:flex;justify-content:space-between}.s{width:208px;display:flex;flex-direction:column;justify-content:space-between}.t{display:flex;justify-content:space-between}
.home{margin-top:12px;border-radius:32px;padding:22px 50px 0;display:grid;grid-template-columns:repeat(5,208px);justify-content:space-between;height:276px;overflow:hidden}i{display:block;font-style:normal;font-size:26px;text-align:center;height:34px}
.home.two{height:522px}.dark{background:linear-gradient(135deg,#0d1424,#2a1f45 60%,#0e0e14)}.light{background:linear-gradient(135deg,#dfe9f5,#f6e9e4 60%,#e6e2f3);color:#333}</style>'''
    # one row on each wallpaper: the best with neighbours between
    row = lambda k: "".join(f'<div>{app(d, 208)}<i>{d[0] or "&nbsp;"}</i></div>' for d in k)
    a, b = [best[0], N[0], best[2], N[2], best[5]], [best[1], N[3], best[3], N[4], best[4]]
    home = lambda cl: f'<div class="home two {cl}">{row(a)}{row(b)}</div>'
    H = len(ROWS)*410 - 12 + 2*534 + 44
    r4.shoot(f'{css}<div class="g">{cards}</div>{home("light")}{home("dark")}', HERE + "/sheet.png", 1360, H)
    for f in glob.glob(glob.escape(HERE) + "/*.svg"): os.remove(f)
    lat = str.maketrans("абвгде", "abvgde")
    for d in ALL:
        if d[0] in REAL: continue
        open(f"{HERE}/{d[0].translate(lat)}.svg", "w").write(r4.svg(*d[2]()))
        open(f"{HERE}/{d[0].translate(lat)}-mono.svg", "w").write(r4.svg(("#000", "#000"), d[2](True)[1]))

if __name__ == "__main__":
    if sys.argv[1:] == ["small"]:
        out = ""
        for part in (L, R_):
            for s in (60, 40, 29): out += f'<div style="padding:6px;display:flex;gap:10px">{"".join(app(d, s) for d in part)}{"".join(mono(d, s) for d in part) if s != 60 else ""}</div>'
        r4.shoot(out, os.environ["LUNOKOD_TMP"] + "/small5.png", 720, 350, 2)
    else:
        sheet()
